# Behavior Diagram (State Machine) — Path Finder Backend

## 1. Siklus Hidup Lamaran Magang (`Application`)

```mermaid
stateDiagram-v2
    [*] --> Pending : Mahasiswa melamar lowongan mitra (profil lengkap & tanpa lamaran aktif)
    Pending --> Accepted : Mitra menerima lamaran (kirim push notif FCM)
    Pending --> Rejected : Mitra menolak lamaran (kirim push notif FCM)
    Accepted --> [*] : Status final (mahasiswa terkunci)
    Rejected --> [*] : Status final (mahasiswa dapat melamar lagi)
```

---

## 2. Siklus Hidup Kode Undangan Mitra (`MitraInvitation`)

```mermaid
stateDiagram-v2
    [*] --> Active : Admin menerbitkan kode 6 digit unik (default 7 hari)
    Active --> Used : Calon mitra klaim kode secara atomik (FOR UPDATE)
    Active --> Revoked : Admin membatalkan kode undangan
    Active --> Expired : Waktu melewati expired_at (EffectiveStatus)
    Used --> [*]
    Revoked --> [*]
    Expired --> [*]
```

---

## 3. Siklus Hidup Lowongan Magang (`Job`)

```mermaid
stateDiagram-v2
    [*] --> Aktif : Mitra membuat lowongan baru (source = 'mitra')
    Aktif --> Ditutup : Mitra menutup lowongan
    Ditutup --> Aktif : Mitra mengaktifkan kembali lowongan
    Aktif --> Dihapus : Mitra menghapus lowongan [pelamar aktif = 0]
    Ditutup --> Dihapus : Mitra menghapus lowongan [pelamar aktif = 0]
    Dihapus --> [*]
```

---

## 4. Siklus Hidup Akun & Lamaran Mahasiswa (`User — Mahasiswa`)

```mermaid
stateDiagram-v2
    state "Terdaftar (Profil Belum Lengkap)" as BelumLengkap
    state "Profil Lengkap (Siap Melamar)" as ProfilLengkap
    state "Memiliki Lamaran Pending" as SedangMelamar
    state "Diterima Magang" as DiterimaMagang
    state "Akun Dihapus" as Dihapus

    [*] --> BelumLengkap : Registrasi publik / dibuat Admin (password default NIM)
    BelumLengkap --> ProfilLengkap : Melengkapi foto profil, CV & link portofolio
    ProfilLengkap --> SedangMelamar : Mengajukan lamaran pada lowongan mitra
    SedangMelamar --> ProfilLengkap : Lamaran ditolak (rejected)
    SedangMelamar --> DiterimaMagang : Lamaran diterima (accepted)
    BelumLengkap --> Dihapus : Dihapus oleh Admin
    ProfilLengkap --> Dihapus : Dihapus oleh Admin
    DiterimaMagang --> [*]
    Dihapus --> [*]
```

---

## 5. Siklus Hidup Akun & Onboarding Mitra (`User — Mitra`)

```mermaid
stateDiagram-v2
    state "Akun Baru (Belum Onboarding)" as BelumOnboarding
    state "Profil Perusahaan Lengkap" as ProfilLengkap

    [*] --> BelumOnboarding : Klaim kode undangan berhasil (is_profile_completed = false)
    BelumOnboarding --> ProfilLengkap : Melengkapi onboarding (nama, alamat, bidang industri)
    ProfilLengkap --> ProfilLengkap : Memperbarui data profil perusahaan
    ProfilLengkap --> [*]
```

---

## 6. Siklus Hidup Cerita Diri (`Story`)

```mermaid
stateDiagram-v2
    state "Pending (Siap Dianalisis)" as Pending
    state "Diproses ML Service" as DiprosesML
    state "Done (Rekomendasi Dihasilkan)" as Done

    [*] --> Pending : Mahasiswa mengirim cerita diri (50-2000 karakter)
    Pending --> Pending : Mahasiswa memperbarui teks cerita (word_count dihitung ulang)
    Pending --> DiprosesML : Mahasiswa meminta rekomendasi (consent_at RFC3339)
    DiprosesML --> Done : ML Service mengembalikan daftar rekomendasi
    Done --> Pending : Mahasiswa memperbarui teks cerita
    Done --> [*]
```

---

## 7. Siklus Hidup Kode Reset Password (`PasswordReset` / OTP)

```mermaid
stateDiagram-v2
    state "OTP Aktif (Berlaku 15 Menit)" as Aktif
    state "OTP Terverifikasi" as Terverifikasi
    state "Password Berhasil Direset" as SelesaiReset
    state "OTP Dibatalkan" as Dibatalkan
    state "OTP Kedaluwarsa" as Kedaluwarsa
    state "Diganti OTP Baru" as DigantiBaru

    [*] --> Aktif : Permintaan lupa password (kirim email SMTP asinkron)
    Aktif --> Aktif : Kode salah & percobaan kurang dari 5 (attempts + 1)
    Aktif --> Dibatalkan : Percobaan salah mencapai 5 kali (record dihapus)
    Aktif --> Kedaluwarsa : Melewati 15 menit (record dihapus)
    Aktif --> DigantiBaru : Permintaan ulang setelah cooldown 60 detik
    Aktif --> Terverifikasi : Kode OTP cocok & masih berlaku
    Terverifikasi --> SelesaiReset : Password baru disimpan & record OTP dihapus
    Dibatalkan --> [*]
    Kedaluwarsa --> [*]
    DigantiBaru --> [*]
    SelesaiReset --> [*]
```

---

## 8. Siklus Hidup Sesi Autentikasi & Token FCM (`Auth JWT & FCM`)

```mermaid
stateDiagram-v2
    state "Tamu (Belum Autentikasi)" as Tamu
    state "Terautentikasi (JWT Aktif)" as Terautentikasi
    state "Perangkat Terdaftar FCM" as FCMTerdaftar

    [*] --> Tamu
    Tamu --> Terautentikasi : Login / Klaim Undangan Mitra (terima JWT)
    Terautentikasi --> FCMTerdaftar : PATCH fcm-token (lepas token dari akun lain & simpan)
    FCMTerdaftar --> Terautentikasi : DELETE fcm-token (hapus token perangkat)
    Terautentikasi --> Tamu : Logout / JWT kedaluwarsa
    FCMTerdaftar --> Tamu : Logout / JWT kedaluwarsa
```
