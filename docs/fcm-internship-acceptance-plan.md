# Dokumen Spesifikasi Teknis: Notifikasi FCM Penerimaan Magang Mahasiswa

## 1. Ringkasan Fitur
Ketika mitra menerima lamaran magang mahasiswa (`status` diubah menjadi `accepted`), backend secara otomatis mengirim push notification via Firebase Cloud Messaging (FCM) ke perangkat mobile mahasiswa bersangkutan.

---

## 2. Analisis Kondisi Saat Ini (As-Is)
- **FCM Service (`path-finder-backend/internal/service/fcm_service.go`)**: Sudah tersedia dengan method `SendToToken`, `SendToTokens`, `SendToTopic`, dan fallback simulator mode.
- **FCM Token Mahasiswa (`path-finder-backend/internal/entity/user_entity.go`)**: Kolom `fcm_token` sudah ada di tabel `users`. Endpoint update token ada di `PATCH /api/users/fcm-token`.
- **Status Update (`path-finder-backend/internal/usecase/application_usecase.go`)**: Method `UpdateStatus` mengupdate status ke database (`accepted` / `rejected`), tetapi belum menyuntikkan (inject) atau memanggil `FCMService`.

---

## 3. Alur Kerja Fitur (To-Be Workflow)

```
[Mitra Client]
      │
      ▼ PATCH /api/mitra/applications/:id/status (status: "accepted")
[ApplicationController]
      │
      ▼ UpdateStatus()
[ApplicationUseCase]
      ├─► Validasi request & kepemilikan lowongan (Job.MitraID)
      ├─► Cek status awal == "pending"
      ├─► Update status di DB -> "accepted"
      ├─► Cek status baru:
      │     └─ Jika status == "accepted":
      │           ├─ Ambil data Mahasiswa (termasuk fcm_token) & Job (Judul/Perusahaan)
      │           └─ Jika fcm_token != "":
      │                 └─ Panggil FCMService.SendToToken() secara asynchronous (goroutine)
      └─► Return HTTP 200 Response ke Mitra
```

---

## 4. Rincian Teknis Implementasi

### 4.1. Payload Notifikasi FCM
- **Title**: `Selamat! Lamaran Magang Diterima 🎉`
- **Body**: `Lamaran Anda untuk posisi {Job.Title} di {Mitra.Company/Job.Mitra} telah diterima.`
- **Data (Custom Key-Value)**:
  ```json
  {
    "type": "APPLICATION_ACCEPTED",
    "application_id": "{application_id}",
    "job_id": "{job_id}",
    "click_action": "FLUTTER_NOTIFICATION_CLICK"
  }
  ```

### 4.2. Perubahan Komponen Backend

1. **`internal/usecase/application_usecase.go`**:
   - Tambahkan field `FCMService service.FCMService` ke struct `ApplicationUseCase`.
   - Update konstruktor `NewApplicationUseCase` untuk menerima `fcmService service.FCMService`.
   - Di dalam method `UpdateStatus`, jika status baru bernilai `entity.ApplicationStatusAccepted`, trigger notifikasi:
     - Gunakan `context.WithoutCancel(ctx)` atau `context.Background()` dengan timeout dalam goroutine agar tidak memblokir respon HTTP mitra jika pengiriman FCM lambat.
     - Tambahkan log monitoring jika token kosong atau pengiriman gagal/berhasil.

2. **`internal/config/app.go`**:
   - Oper dependency `fcmService` saat inisialisasi `NewApplicationUseCase(...)`.

3. **`internal/repository/application_repository.go` & Entity Relations**:
   - Pastikan relasi `Mahasiswa` (User) dan `Job` ter-load dengan benar (mengambil `fcm_token` dan nama posisi lowongan) melalui query `FindByIDWithRelations`.

4. **Unit Test & Mocking**:
   - Update `internal/usecase/application_usecase_test.go` (atau buat file tes) dengan mock `FCMService` untuk memastikan:
     - Notifikasi terpanggil saat status `accepted`.
     - Notifikasi TIDAK terpanggil saat status `rejected`.
     - Notifikasi tidak menyebabkan error saat `fcm_token` kosong.

---

## 5. Rencana Pengujian (Testing Matrix)

| Skenario | Ekspektasi |
| :--- | :--- |
| Mitra menerima lamaran & Mahasiswa punya FCM token valid | Status jadi `accepted`, FCM berhasil dikirim ke token mahasiswa |
| Mitra menerima lamaran & Mahasiswa belum punya FCM token (`""`) | Status tetap jadi `accepted`, log warning tercatat, tidak ada error di HTTP response |
| Mitra menolak lamaran (`rejected`) | Status jadi `rejected`, FCM tidak dikirim |
| Server FCM offline / error | Status DB tetap `accepted`, kegagalan FCM hanya masuk error log (non-blocking) |

---

## 6. Daftar Tugas (Checklist)
- [ ] Update struct dan konstruktor `ApplicationUseCase` untuk injeksi `FCMService`.
- [ ] Wire `fcmService` di `app.go`.
- [ ] Buat helper / method privat pengiriman notifikasi FCM di `ApplicationUseCase`.
- [ ] Panggil fungsi kirim notifikasi saat status `accepted` pada `UpdateStatus`.
- [ ] Tambahkan unit test untuk skenario perubahan status lamaran dan pengiriman FCM.
