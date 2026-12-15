# Conceptual Data Model (CDM) — Path Finder Backend

Dokumen ini menyajikan **Conceptual Data Model (CDM)** untuk sistem **Path Finder Backend**. CDM merepresentasikan struktur data pada tingkat konseptual bisnis (*DBMS-independent*), berfokus pada entitas domain, atribut logis, identitas utama (*Primary Identifier*), relasi antar entitas, kardinalitas, serta aturan bisnis (*business rules*) yang berlaku pada sistem.

> **Referensi Terkait:**
> - Diagram ERD: [ERD.md](./ERD.md)
> - Physical Data Model (PostgreSQL): [PDM.md](./PDM.md)

---

## 1. Gambaran Umum Entitas Konseptual

Sistem Path Finder memodelkan **6 entitas konseptual utama**:

1. **USER** — Aktor pengguna platform yang terbagi ke dalam tiga peran: `Admin`, `Mitra` (perusahaan penyedia magang), dan `Mahasiswa` (pencari magang).
2. **STORY** — Narasi cerita diri milik mahasiswa yang menggambarkan minat, keahlian, dan pengalaman untuk diproses oleh sistem rekomendasi magang berbasis ML.
3. **JOB** — Lowongan magang, baik yang dipublikasikan langsung oleh mitra di platform maupun yang berasal dari katalog sumber eksternal.
4. **APPLICATION** — Lamaran magang yang diajukan mahasiswa terhadap suatu lowongan milik mitra beserta status seleksinya.
5. **MITRA_INVITATION** — Kode undangan 6 digit yang diterbitkan admin untuk proses pendaftaran (*onboarding*) akun mitra.
6. **PASSWORD_RESET** — Permintaan kode verifikasi (OTP) sementara untuk pemulihan kata sandi akun pengguna.

---

## 2. Diagram CDM

> Pada CDM, relasi antar entitas digambarkan melalui **garis hubungan bisnis** dan **kardinalitas**, tanpa menampilkan kolom *foreign key* teknis maupun detail tipe data spesifik DBMS.

```mermaid
erDiagram
    USER {
        Identifier id PK "Identitas unik pengguna"
        String nim "Nomor Induk Mahasiswa (khusus Mahasiswa)"
        String name "Nama lengkap / nama perusahaan"
        String email UK "Alamat email akun (unik)"
        String password "Kata sandi terenkripsi"
        Enum role "admin | mitra | mahasiswa"
        URL profile_picture "Foto profil / logo perusahaan"
        String location "Lokasi domisili / kota"
        Text address "Alamat perusahaan (khusus Mitra)"
        String industry "Bidang industri (khusus Mitra)"
        Text description "Deskripsi perusahaan (khusus Mitra)"
        String phone "Nomor telepon (khusus Mitra)"
        URL website "Website perusahaan (khusus Mitra)"
        Boolean is_profile_completed "Status kelengkapan profil onboarding"
        URL cv "Tautan CV (khusus Mahasiswa)"
        URL portfolio_url "Tautan portofolio (khusus Mahasiswa)"
        String fcm_token "Token notifikasi perangkat"
        DateTime created_at "Waktu pendaftaran"
        DateTime updated_at "Waktu pembaruan profil"
    }

    STORY {
        Identifier id PK "Identitas unik cerita"
        Text content "Narasi cerita diri mahasiswa (50-2000 karakter)"
        Integer word_count "Jumlah kata dalam cerita"
        Enum analysis_status "pending | done"
        DateTime created_at "Waktu dibuat"
        DateTime updated_at "Waktu diperbarui"
    }

    JOB {
        Identifier id PK "Identitas unik lowongan"
        Enum status "aktif | ditutup"
        String title "Judul posisi magang"
        Enum category "8 kategori posisi magang valid"
        String company "Nama perusahaan penyelenggara"
        Text description "Deskripsi pekerjaan & kualifikasi"
        String location "Lokasi penempatan"
        String work_type "Skema kerja (WFO/WFH/Hybrid, dll.)"
        Enum source "mitra | Glints | Dealls | Jobstreet | LinkedIn"
        URL source_url "Tautan sumber lowongan"
        StringArray required_skills "Daftar keahlian wajib"
        StringArray optional_skills "Daftar keahlian opsional"
        DateTime created_at "Waktu publikasi"
        DateTime updated_at "Waktu pembaruan"
    }

    APPLICATION {
        Identifier id PK "Identitas unik lamaran"
        Enum status "pending | accepted | rejected"
        DateTime created_at "Waktu pengajuan lamaran"
        DateTime updated_at "Waktu pembaruan keputusan"
    }

    MITRA_INVITATION {
        Identifier id PK "Identitas unik undangan"
        String code UK "Kode undangan 6 digit numerik"
        String note "Catatan / nama calon mitra"
        Enum status "active | used | revoked | expired (efektif)"
        DateTime expired_at "Batas waktu berlaku undangan"
        DateTime used_at "Waktu undangan diklaim"
        DateTime created_at "Waktu undangan diterbitkan"
        DateTime updated_at "Waktu pembaruan status"
    }

    PASSWORD_RESET {
        Identifier id PK "Identitas unik permintaan reset"
        String code "Kode OTP 6 digit"
        Integer attempts "Jumlah percobaan verifikasi"
        DateTime expired_at "Batas waktu berlaku OTP"
        DateTime created_at "Waktu permintaan dibuat"
    }

    USER ||--o{ STORY : "menulis"
    USER |o--o{ JOB : "mempublikasikan"
    USER ||--o{ APPLICATION : "mengajukan"
    JOB ||--o{ APPLICATION : "menerima"
    USER |o--o{ MITRA_INVITATION : "menerbitkan"
    USER |o--o| MITRA_INVITATION : "mengklaim"
    USER ||--o{ PASSWORD_RESET : "meminta_reset"
```

---

## 3. Spesialisasi Peran pada Entitas `USER`

Secara konseptual, entitas `USER` menerapkan pola *single-entity role specialization* dengan tiga peran domain yang memiliki atribut dan kapabilitas relasi berbeda:

```mermaid
flowchart TD
    U["USER (Atribut Umum: id, name, email, password, role, profile_picture, location)"]
    A["Admin (Menerbitkan MITRA_INVITATION, mengelola data Mahasiswa & statistik)"]
    M["Mitra (Atribut khusus: address, industry, description, phone, website, is_profile_completed; mengklaim MITRA_INVITATION & mempublikasikan JOB)"]
    S["Mahasiswa (Atribut khusus: nim, cv, portfolio_url, fcm_token; menulis STORY & mengajukan APPLICATION)"]

    U --> A
    U --> M
    U --> S
```

---

## 4. Spesifikasi Entitas & Atribut Konseptual

### 4.1. `USER`
- **Primary Identifier (PI):** `id`
- **Alternate Identifier (AI):** `email` (unik secara global), `nim` (unik untuk peran `mahasiswa` pada level bisnis)
- **Atribut Wajib:** `id`, `name`, `email`, `password`, `role`, `is_profile_completed`, `created_at`, `updated_at`
- **Atribut Opsional / Spesifik Peran:**
  - Umum: `profile_picture`, `location`, `fcm_token`
  - Khusus `Mahasiswa`: `nim`, `cv`, `portfolio_url`
  - Khusus `Mitra`: `address`, `industry`, `description`, `phone`, `website`
- **Domain Nilai `role`:** `admin`, `mitra`, `mahasiswa`

### 4.2. `STORY`
- **Primary Identifier (PI):** `id`
- **Atribut Wajib:** `id`, `content`, `word_count`, `analysis_status`, `created_at`, `updated_at`
- **Domain Nilai `analysis_status`:** `pending`, `done`
- **Batasan Konseptual:** Panjang `content` berada pada rentang 50 hingga 2000 karakter; `word_count` diturunkan secara otomatis dari `content`.

### 4.3. `JOB`
- **Primary Identifier (PI):** `id`
- **Atribut Wajib:** `id`, `status`, `title`, `category`, `created_at`, `updated_at`
- **Atribut Opsional:** `company`, `description`, `location`, `work_type`, `source`, `source_url`, `required_skills`, `optional_skills`
- **Domain Nilai `status`:** `aktif`, `ditutup`
- **Domain Nilai `source`:** `mitra`, `Glints`, `Dealls`, `Jobstreet`, `LinkedIn`
- **Domain Nilai `category`:**
  - `Software Engineer Intern`
  - `Backend Developer Intern`
  - `Mobile Developer Intern`
  - `Frontend Developer Intern`
  - `Data Analyst Intern`
  - `UI/UX Designer Intern`
  - `QA Engineer Intern`
  - `Network & IT Support Intern`

### 4.4. `APPLICATION`
- **Primary Identifier (PI):** `id`
- **Atribut Wajib:** `id`, `status`, `created_at`, `updated_at`
- **Domain Nilai `status`:** `pending`, `accepted`, `rejected`

### 4.5. `MITRA_INVITATION`
- **Primary Identifier (PI):** `id`
- **Alternate Identifier (AI):** `code` (6 digit numerik, unik)
- **Atribut Wajib:** `id`, `code`, `status`, `expired_at`, `created_at`, `updated_at`
- **Atribut Opsional:** `note`, `used_at`
- **Domain Nilai `status`:** `active`, `used`, `revoked`, serta status efektif `expired` (apabila masih `active` tetapi melewati `expired_at`).

### 4.6. `PASSWORD_RESET`
- **Primary Identifier (PI):** `id`
- **Atribut Wajib:** `id`, `code`, `attempts`, `expired_at`, `created_at`
- **Batasan Konseptual:** `code` berupa OTP 6 digit dengan masa berlaku 15 menit.

---

## 5. Matriks Relasi & Kardinalitas Bisnis

| No | Relasi | Entitas 1 | Partisipasi & Kardinalitas | Entitas 2 | Makna Bisnis |
| --- | --- | --- | --- | --- | --- |
| 1 | `menulis` | `USER` (Mahasiswa) | `1..1` — `0..*` | `STORY` | Satu mahasiswa dapat menulis nol atau banyak cerita diri; setiap cerita dimiliki tepat satu pengguna. |
| 2 | `mempublikasikan` | `USER` (Mitra) | `0..1` — `0..*` | `JOB` | Satu mitra dapat mempublikasikan nol atau banyak lowongan; satu lowongan dimiliki oleh nol (sumber eksternal) atau tepat satu mitra. |
| 3 | `mengajukan` | `USER` (Mahasiswa) | `1..1` — `0..*` | `APPLICATION` | Satu mahasiswa dapat memiliki riwayat nol atau banyak lamaran; setiap lamaran diajukan oleh tepat satu mahasiswa. |
| 4 | `menerima` | `JOB` | `1..1` — `0..*` | `APPLICATION` | Satu lowongan dapat menerima nol atau banyak lamaran; setiap lamaran ditujukan untuk tepat satu lowongan. |
| 5 | `menerbitkan` | `USER` (Admin) | `0..1` — `0..*` | `MITRA_INVITATION` | Satu admin dapat menerbitkan banyak kode undangan; jejak pembuat bersifat opsional jika akun admin dihapus. |
| 6 | `mengklaim` | `USER` (Mitra) | `0..1` — `0..1` | `MITRA_INVITATION` | Satu kode undangan maksimal diklaim oleh satu akun mitra baru saat registrasi onboarding. |
| 7 | `meminta_reset` | `USER` | `1..1` — `0..*` | `PASSWORD_RESET` | Satu pengguna dapat mengajukan permintaan reset kata sandi berdasarkan alamat email miliknya. |

---

## 6. Aturan Bisnis Utama (Business Rules)

1. **Registrasi Berbasis Peran:**
   - Registrasi publik hanya diperbolehkan untuk peran `mahasiswa`.
   - Registrasi `mitra` wajib melalui mekanisme klaim kode `MITRA_INVITATION` yang masih berstatus aktif dan belum kedaluwarsa.
2. **Aturan Kelengkapan Profil & Lamaran Tunggal Aktif:**
   - Mahasiswa wajib melengkapi `profile_picture`, `cv`, dan `portfolio_url` sebelum dapat mengajukan `APPLICATION`.
   - Mahasiswa hanya dapat melamar pada `JOB` yang dimiliki oleh `mitra` (bukan lowongan katalog eksternal).
   - Satu mahasiswa hanya boleh memiliki **maksimal 1 lamaran aktif** (status `pending` atau `accepted`) pada satu waktu. Jika lamaran ditolak (`rejected`), mahasiswa dapat melamar kembali ke lowongan lain.
3. **Aturan Penghapusan Lowongan:**
   - Mitra tidak dapat menghapus `JOB` yang masih memiliki `APPLICATION` berstatus `pending` atau `accepted`.
4. **Finalitas Keputusan Lamaran:**
   - Status `APPLICATION` hanya dapat diubah dari `pending` menjadi `accepted` atau `rejected` oleh mitra pemilik lowongan; keputusan bersifat final.
5. **Penggunaan Narasi untuk Rekomendasi ML:**
   - Sistem rekomendasi menggunakan `STORY` terbaru milik mahasiswa dan mencocokkannya dengan seluruh `JOB` yang berstatus `aktif`.
6. **Keamanan Reset Kata Sandi:**
   - Permintaan OTP memiliki *cooldown* 60 detik per email, masa berlaku 15 menit, dan kode lama dihapus saat permintaan baru diterbitkan.
