"""Real offline HTTP smoke. Uses configured trusted local model artifacts."""
import copy
import http.client
import json
import logging
import sys
import threading
from time import perf_counter
from unittest.mock import patch

import service


def benchmark_catalog(model, request, data):
    data["jobs"] = [dict(data["jobs"][i % 4], job_id=f"bench-{i:03d}",
                         description="Pengembangan dan pengujian REST API bersama tim backend. " * 2)
                    for i in range(200)]
    counts = {"jobs": 0, "queries": 0}
    encoder = model.matcher.embedder
    encode = encoder.encode

    def counted(text, *, is_query):
        counts["queries" if is_query else "jobs"] += 1
        return encode(text, is_query=is_query)

    def measure(name, expected, expected_queries=1):
        counts.update(jobs=0, queries=0)
        start = perf_counter()
        status, result = request("POST", "/recommend", data)
        elapsed = perf_counter() - start
        assert status == 200 and result["status"] == "ok", (status, result)
        assert len(result["items"]) == 3
        assert counts == {"jobs": expected, "queries": expected_queries}, (name, counts)
        print(json.dumps({"scenario": name, "seconds": round(elapsed, 3), **counts}), flush=True)
        return result["items"]

    with patch.object(encoder, "encode", side_effect=counted):
        cold = measure("cold_200", 200)
        assert measure("warm_200", 0) == cold
        with patch.object(service.RequestEncoder, "encode", autospec=True,
                          side_effect=lambda scoped, text, *, is_query: scoped.encoder.encode(text, is_query=is_query)):
            assert measure("warm_repeated_candidate_200", 0, 200) == cold
        data["jobs"][0]["description"] += " Memelihara API produksi."
        edited = measure("edit_one_200", 1)
        model.matcher._job_vectors.clear()  # Reproduce the previous full invalidation after an edit.
        assert measure("edit_full_invalidation_200", 200) == edited
        data["jobs"].pop()
        data["jobs"].append(dict(data["jobs"][0], job_id="bench-new"))
        measure("replace_one_200", 1)


def benchmark_cv(ner, request, data):
    description = "Pemeliharaan layanan backend dan pengujian integrasi sistem. "
    data["jobs"] = [dict(data["jobs"][i % 4], job_id=f"cv-{i:03d}",
                         description=(description * 60)[:3000]) for i in range(200)]
    data["candidate"]["narrative"] = (
        "Saya menguasai Python dan Git untuk mengembangkan aplikasi backend bersama tim."
    )
    extract = ner.extract
    ner_times = []
    skills = []

    def measured_extract(*args, **kwargs):
        start = perf_counter()
        result = extract(*args, **kwargs)
        ner_times.append(perf_counter() - start)
        skills[:] = result.hard_skills
        return result

    def measure(name):
        ner_times.clear()
        start = perf_counter()
        status, result = request("POST", "/recommend", data)
        elapsed = perf_counter() - start
        assert status == 200 and len(result["items"]) == 3, (status, result)
        assert len(ner_times) == 1
        print(json.dumps({"scenario": name, "cv_chars": len(data["candidate"].get("cv_text", "")),
                          "seconds": round(elapsed, 3), "ner_seconds": round(ner_times[0], 3)}), flush=True)

    with patch.object(ner, "extract", side_effect=measured_extract):
        measure("warmup_200")
        measure("warm_200_without_cv")
        assert "SQL" not in skills
        filler = "Saya membantu tim dalam dokumentasi dan koordinasi pekerjaan. "
        tail = " Saya menguasai SQL dan menggunakannya untuk analisis data."
        data["candidate"]["cv_text"] = (filler * 2000)[:99974 - len(tail)] + tail
        measure("warm_200_with_cv")
        assert "SQL" in skills, "NER must retain the skill at the end of the CV"
        print("CV tail skill retained: SQL", flush=True)


def main():
    logging.disable(logging.CRITICAL)
    model = service.load_model()
    state = service.State("local-smoke-only", model)
    server = service.Server(("127.0.0.1", 0), state)
    thread = threading.Thread(target=server.serve_forever)
    thread.start()
    def request(method, path, data=None):
        connection = http.client.HTTPConnection(*server.server_address, timeout=120)
        connection.request(method, path, json.dumps(data) if data is not None else None,
                           {"Authorization": "Bearer local-smoke-only", "Content-Type": "application/json"})
        response = connection.getresponse()
        result = response.status, json.loads(response.read())
        connection.close()
        return result
    try:
        assert request("GET", "/readyz") == (200, {"ready": True})
        data = {"candidate": {"student_id": "service-smoke", "narrative":
                "Saya menguasai Python, SQL, dan Git serta mampu bekerja sama dalam tim untuk membangun aplikasi backend.",
                "consent_at": "2026-11-26T00:00:00Z"}, "jobs": [
            {"job_id": f"smoke-{i}", "title": "Python Intern", "category": "Backend Developer Intern",
             "required_skills": skills, "source": "LinkedIn", "source_url": f"https://example.test/{i}",
             "collected_at": "2026-11-26T00:00:00Z"}
            for i, skills in enumerate((["Python", "SQL"], ["Java"], ["Git"], ["React"]))]}
        status, result = request("POST", "/recommend", data)
        assert status == 200, (status, result)
        assert result["status"] == "ok" and result["top_k"] == 3
        assert [item["rank"] for item in result["items"]] == [1, 2, 3]
        assert f"ranker:{service.RANKER}" in result["model_version"]
        for item in result["items"]:
            assert type(item["matching_score"]) is int and 0 <= item["matching_score"] <= 100
            assert type(item["readiness_score"]) is int and 0 <= item["readiness_score"] <= 100
        if "--catalog-200" in sys.argv:
            benchmark_catalog(model, request, copy.deepcopy(data))
        if "--cv" in sys.argv:
            benchmark_cv(state.model.ner.inner, request, copy.deepcopy(data))
        data["jobs"][0]["description"] = "Updated Python SQL backend role"
        assert request("POST", "/recommend", data)[0] == 200
        data["jobs"] = []
        assert request("POST", "/recommend", data)[1]["items"] == []
        data["candidate"] = {"student_id": "service-smoke", "narrative": ""}
        assert request("POST", "/recommend", data)[1]["status"] == "profil_tidak_lengkap"
        print(json.dumps({"check": "passed", "response": result}))
    finally:
        server.shutdown()
        server.server_close()
        thread.join()


if __name__ == "__main__":
    main()
