# Robustness Diagram — Path Finder Backend

## UC01 — Registrasi Akun Mahasiswa

```mermaid
flowchart LR
    A["«actor» Mahasiswa"]:::actor
    B1["«boundary» Form / Endpoint Registrasi"]:::boundary
    B2["«boundary» Respons Registrasi"]:::boundary
    C1(["«control» Validasi Input & Role"]):::control
    C2(["«control» Cek Email & Hash Password"]):::control
    C3(["«control» Simpan Akun Mahasiswa"]):::control
    E1[("«entity» User")]:::entity

    A --> B1
    B1 --> C1
    C1 --> C2
    C1 --> B2
    C2 <--> E1
    C2 --> C3
    C2 --> B2
    C3 --> E1
    C3 --> B2
    B2 --> A

    classDef actor fill:#fef3c7,stroke:#d97706,color:#1f2937
    classDef boundary fill:#dbeafe,stroke:#2563eb,color:#1f2937
    classDef control fill:#dcfce7,stroke:#16a34a,color:#1f2937
    classDef entity fill:#ffedd5,stroke:#ea580c,color:#1f2937
```

---

## UC02 — Login

```mermaid
flowchart LR
    A["«actor» Pengguna"]:::actor
    B1["«boundary» Form / Endpoint Login"]:::boundary
    B2["«boundary» Respons Autentikasi"]:::boundary
    C1(["«control» Validasi Kredensial"]):::control
    C2(["«control» Verifikasi Hash Password"]):::control
    C3(["«control» Generator Token JWT"]):::control
    E1[("«entity» User")]:::entity

    A --> B1
    B1 --> C1
    C1 <--> E1
    C1 --> C2
    C1 --> B2
    C2 --> C3
    C2 --> B2
    C3 --> B2
    B2 --> A

    classDef actor fill:#fef3c7,stroke:#d97706,color:#1f2937
    classDef boundary fill:#dbeafe,stroke:#2563eb,color:#1f2937
    classDef control fill:#dcfce7,stroke:#16a34a,color:#1f2937
    classDef entity fill:#ffedd5,stroke:#ea580c,color:#1f2937
```

---

## UC03 — Lupa & Reset Password

```mermaid
flowchart LR
    A["«actor» Pengguna"]:::actor
    B1["«boundary» Endpoint Lupa Password"]:::boundary
    B2["«boundary» Endpoint Verifikasi OTP"]:::boundary
    B3["«boundary» Endpoint Reset Password"]:::boundary
    B4["«boundary» Gateway Email SMTP"]:::boundary
    C1(["«control» Proses Permintaan & Cooldown OTP"]):::control
    C2(["«control» Verifikasi OTP & Batas Percobaan"]):::control
    C3(["«control» Pembaruan Password Baru"]):::control
    E1[("«entity» User")]:::entity
    E2[("«entity» PasswordReset")]:::entity

    A <--> B1
    A <--> B2
    A <--> B3
    B1 <--> C1
    C1 <--> E1
    C1 <--> E2
    C1 --> B4
    B2 <--> C2
    C2 <--> E2
    B3 <--> C3
    C3 <--> E2
    C3 <--> E1

    classDef actor fill:#fef3c7,stroke:#d97706,color:#1f2937
    classDef boundary fill:#dbeafe,stroke:#2563eb,color:#1f2937
    classDef control fill:#dcfce7,stroke:#16a34a,color:#1f2937
    classDef entity fill:#ffedd5,stroke:#ea580c,color:#1f2937
```

---

## UC04 — Kelola Token Notifikasi FCM

```mermaid
flowchart LR
    A["«actor» Pengguna"]:::actor
    B1["«boundary» Endpoint Kelola FCM Token"]:::boundary
    C1(["«control» Autentikasi JWT"]):::control
    C2(["«control» Simpan & Sinkronisasi Token Perangkat"]):::control
    C3(["«control» Hapus Token FCM"]):::control
    E1[("«entity» User")]:::entity

    A <--> B1
    B1 <--> C1
    C1 --> C2
    C1 --> C3
    C2 <--> E1
    C2 --> B1
    C3 <--> E1
    C3 --> B1

    classDef actor fill:#fef3c7,stroke:#d97706,color:#1f2937
    classDef boundary fill:#dbeafe,stroke:#2563eb,color:#1f2937
    classDef control fill:#dcfce7,stroke:#16a34a,color:#1f2937
    classDef entity fill:#ffedd5,stroke:#ea580c,color:#1f2937
```

---

## UC05 — Lihat Katalog & Detail Lowongan

```mermaid
flowchart LR
    A["«actor» Pengguna"]:::actor
    B1["«boundary» Halaman / Endpoint Katalog Lowongan"]:::boundary
    B2["«boundary» Halaman / Endpoint Detail Lowongan"]:::boundary
    C1(["«control» Autentikasi JWT"]):::control
    C2(["«control» Filter, Pencarian & Pagination Lowongan"]):::control
    C3(["«control» Ambil Detail Lowongan"]):::control
    E1[("«entity» Job")]:::entity

    A <--> B1
    A <--> B2
    B1 <--> C1
    B2 <--> C1
    C1 --> C2
    C1 --> C3
    C2 <--> E1
    C2 --> B1
    C3 <--> E1
    C3 --> B2

    classDef actor fill:#fef3c7,stroke:#d97706,color:#1f2937
    classDef boundary fill:#dbeafe,stroke:#2563eb,color:#1f2937
    classDef control fill:#dcfce7,stroke:#16a34a,color:#1f2937
    classDef entity fill:#ffedd5,stroke:#ea580c,color:#1f2937
```

---

## UC06 — Kelola Profil Mahasiswa

```mermaid
flowchart LR
    A["«actor» Mahasiswa"]:::actor
    B1["«boundary» Halaman / Endpoint Profil Mahasiswa"]:::boundary
    C1(["«control» Autentikasi & Otorisasi Mahasiswa"]):::control
    C2(["«control» Ambil Data Profil"]):::control
    C3(["«control» Validasi & Perbarui Profil Mahasiswa"]):::control
    E1[("«entity» User")]:::entity

    A <--> B1
    B1 <--> C1
    C1 --> C2
    C1 --> C3
    C2 <--> E1
    C2 --> B1
    C3 <--> E1
    C3 --> B1

    classDef actor fill:#fef3c7,stroke:#d97706,color:#1f2937
    classDef boundary fill:#dbeafe,stroke:#2563eb,color:#1f2937
    classDef control fill:#dcfce7,stroke:#16a34a,color:#1f2937
    classDef entity fill:#ffedd5,stroke:#ea580c,color:#1f2937
```

---

## UC07 — Kelola Cerita Diri

```mermaid
flowchart LR
    A["«actor» Mahasiswa"]:::actor
    B1["«boundary» Halaman / Endpoint Cerita Diri"]:::boundary
    C1(["«control» Autentikasi & Otorisasi Mahasiswa"]):::control
    C2(["«control» Ambil Cerita Terbaru"]):::control
    C3(["«control» Sanitasi & Validasi Cerita (50-2000 Karakter)"]):::control
    C4(["«control» Simpan / Perbarui Cerita & Hitung Kata"]):::control
    E1[("«entity» Story")]:::entity

    A <--> B1
    B1 <--> C1
    C1 --> C2
    C1 --> C3
    C2 <--> E1
    C2 --> B1
    C3 --> C4
    C3 --> B1
    C4 <--> E1
    C4 --> B1

    classDef actor fill:#fef3c7,stroke:#d97706,color:#1f2937
    classDef boundary fill:#dbeafe,stroke:#2563eb,color:#1f2937
    classDef control fill:#dcfce7,stroke:#16a34a,color:#1f2937
    classDef entity fill:#ffedd5,stroke:#ea580c,color:#1f2937
```

---

## UC08 — Dapatkan Rekomendasi Magang

```mermaid
flowchart LR
    A["«actor» Mahasiswa"]:::actor
    B1["«boundary» Halaman / Endpoint Rekomendasi Magang"]:::boundary
    B2["«boundary» Gateway ML Service"]:::boundary
    C1(["«control» Autentikasi & Validasi Consent RFC3339"]):::control
    C2(["«control» Penyusunan Narasi & Kontrak Katalog ML"]):::control
    C3(["«control» Pemrosesan & Pemformatan Hasil Rekomendasi"]):::control
    E1[("«entity» Story")]:::entity
    E2[("«entity» Job")]:::entity

    A <--> B1
    B1 <--> C1
    C1 --> C2
    C2 <--> E1
    C2 <--> E2
    C2 --> C3
    C2 --> B1
    C3 <--> B2
    C3 --> B1

    classDef actor fill:#fef3c7,stroke:#d97706,color:#1f2937
    classDef boundary fill:#dbeafe,stroke:#2563eb,color:#1f2937
    classDef control fill:#dcfce7,stroke:#16a34a,color:#1f2937
    classDef entity fill:#ffedd5,stroke:#ea580c,color:#1f2937
```

---

## UC09 — Lamar Lowongan Magang

```mermaid
flowchart LR
    A["«actor» Mahasiswa"]:::actor
    B1["«boundary» Halaman / Endpoint Lamar Lowongan"]:::boundary
    C1(["«control» Autentikasi & Cek Kelengkapan Profil"]):::control
    C2(["«control» Validasi Lowongan Milik Mitra"]):::control
    C3(["«control» Cek Lamaran Aktif & Transaksi Simpan Lamaran"]):::control
    E1[("«entity» User")]:::entity
    E2[("«entity» Job")]:::entity
    E3[("«entity» Application")]:::entity

    A <--> B1
    B1 <--> C1
    C1 <--> E1
    C1 --> C2
    C2 <--> E2
    C2 --> C3
    C2 --> B1
    C3 <--> E3
    C3 --> B1

    classDef actor fill:#fef3c7,stroke:#d97706,color:#1f2937
    classDef boundary fill:#dbeafe,stroke:#2563eb,color:#1f2937
    classDef control fill:#dcfce7,stroke:#16a34a,color:#1f2937
    classDef entity fill:#ffedd5,stroke:#ea580c,color:#1f2937
```

---

## UC10 — Lihat Riwayat & Status Lamaran

```mermaid
flowchart LR
    A["«actor» Mahasiswa"]:::actor
    B1["«boundary» Halaman / Endpoint Riwayat Lamaran"]:::boundary
    C1(["«control» Autentikasi & Otorisasi Mahasiswa"]):::control
    C2(["«control» Ambil Riwayat & Status Lamaran"]):::control
    E1[("«entity» Application")]:::entity
    E2[("«entity» Job")]:::entity

    A <--> B1
    B1 <--> C1
    C1 --> C2
    C2 <--> E1
    C2 <--> E2
    C2 --> B1

    classDef actor fill:#fef3c7,stroke:#d97706,color:#1f2937
    classDef boundary fill:#dbeafe,stroke:#2563eb,color:#1f2937
    classDef control fill:#dcfce7,stroke:#16a34a,color:#1f2937
    classDef entity fill:#ffedd5,stroke:#ea580c,color:#1f2937
```

---

## UC11 — Verifikasi Kode Undangan Mitra

```mermaid
flowchart LR
    A["«actor» Calon Mitra"]:::actor
    B1["«boundary» Form / Endpoint Verifikasi Kode Undangan"]:::boundary
    C1(["«control» Rate Limiter & Validasi Format 6 Digit"]):::control
    C2(["«control» Verifikasi Status Efektif Undangan"]):::control
    E1[("«entity» MitraInvitation")]:::entity

    A <--> B1
    B1 <--> C1
    C1 --> C2
    C2 <--> E1
    C2 --> B1

    classDef actor fill:#fef3c7,stroke:#d97706,color:#1f2937
    classDef boundary fill:#dbeafe,stroke:#2563eb,color:#1f2937
    classDef control fill:#dcfce7,stroke:#16a34a,color:#1f2937
    classDef entity fill:#ffedd5,stroke:#ea580c,color:#1f2937
```

---

## UC12 — Klaim Kode Undangan Mitra

```mermaid
flowchart LR
    A["«actor» Calon Mitra"]:::actor
    B1["«boundary» Form / Endpoint Klaim Undangan Mitra"]:::boundary
    C1(["«control» Rate Limiter & Validasi Input"]):::control
    C2(["«control» Transaksi Atomik Klaim & Row Lock Kode"]):::control
    C3(["«control» Buat Akun Mitra & Generator JWT"]):::control
    E1[("«entity» MitraInvitation")]:::entity
    E2[("«entity» User")]:::entity

    A <--> B1
    B1 <--> C1
    C1 --> C2
    C2 <--> E1
    C2 --> C3
    C2 --> B1
    C3 <--> E2
    C3 --> E1
    C3 --> B1

    classDef actor fill:#fef3c7,stroke:#d97706,color:#1f2937
    classDef boundary fill:#dbeafe,stroke:#2563eb,color:#1f2937
    classDef control fill:#dcfce7,stroke:#16a34a,color:#1f2937
    classDef entity fill:#ffedd5,stroke:#ea580c,color:#1f2937
```

---

## UC13 — Onboarding & Kelola Profil Mitra

```mermaid
flowchart LR
    A["«actor» Mitra"]:::actor
    B1["«boundary» Form / Endpoint Onboarding Profil Mitra"]:::boundary
    B2["«boundary» Halaman / Endpoint Profil Mitra"]:::boundary
    C1(["«control» Autentikasi & Otorisasi Mitra"]):::control
    C2(["«control» Validasi Field & Konflik Alias"]):::control
    C3(["«control» Sinkronisasi Lokasi & Simpan Profil Mitra"]):::control
    E1[("«entity» User")]:::entity

    A <--> B1
    A <--> B2
    B1 <--> C1
    B2 <--> C1
    C1 --> C2
    C2 --> C3
    C2 --> B1
    C2 --> B2
    C3 <--> E1
    C3 --> B1
    C3 --> B2

    classDef actor fill:#fef3c7,stroke:#d97706,color:#1f2937
    classDef boundary fill:#dbeafe,stroke:#2563eb,color:#1f2937
    classDef control fill:#dcfce7,stroke:#16a34a,color:#1f2937
    classDef entity fill:#ffedd5,stroke:#ea580c,color:#1f2937
```

---

## UC14 — Kelola Lowongan Magang

```mermaid
flowchart LR
    A["«actor» Mitra"]:::actor
    B1["«boundary» Halaman / Endpoint Manajemen Lowongan"]:::boundary
    C1(["«control» Autentikasi & Otorisasi Mitra"]):::control
    C2(["«control» Lihat / Buat / Ubah Lowongan Milik Mitra"]):::control
    C3(["«control» Validasi Pelamar Aktif & Hapus Lowongan"]):::control
    E1[("«entity» Job")]:::entity
    E2[("«entity» Application")]:::entity

    A <--> B1
    B1 <--> C1
    C1 --> C2
    C1 --> C3
    C2 <--> E1
    C2 --> B1
    C3 <--> E1
    C3 <--> E2
    C3 --> B1

    classDef actor fill:#fef3c7,stroke:#d97706,color:#1f2937
    classDef boundary fill:#dbeafe,stroke:#2563eb,color:#1f2937
    classDef control fill:#dcfce7,stroke:#16a34a,color:#1f2937
    classDef entity fill:#ffedd5,stroke:#ea580c,color:#1f2937
```

---

## UC15 — Lihat Daftar Pelamar

```mermaid
flowchart LR
    A["«actor» Mitra"]:::actor
    B1["«boundary» Halaman / Endpoint Daftar Pelamar"]:::boundary
    C1(["«control» Autentikasi & Otorisasi Mitra"]):::control
    C2(["«control» Filter Lowongan & Pagination Pelamar"]):::control
    E1[("«entity» Application")]:::entity
    E2[("«entity» Job")]:::entity
    E3[("«entity» User")]:::entity

    A <--> B1
    B1 <--> C1
    C1 --> C2
    C2 <--> E1
    C2 <--> E2
    C2 <--> E3
    C2 --> B1

    classDef actor fill:#fef3c7,stroke:#d97706,color:#1f2937
    classDef boundary fill:#dbeafe,stroke:#2563eb,color:#1f2937
    classDef control fill:#dcfce7,stroke:#16a34a,color:#1f2937
    classDef entity fill:#ffedd5,stroke:#ea580c,color:#1f2937
```

---

## UC16 — Keputusan Seleksi Lamaran

```mermaid
flowchart LR
    A["«actor» Mitra"]:::actor
    B1["«boundary» Halaman / Endpoint Keputusan Seleksi"]:::boundary
    B2["«boundary» Gateway Firebase (FCM)"]:::boundary
    C1(["«control» Autentikasi & Verifikasi Kepemilikan Lowongan"]):::control
    C2(["«control» Validasi Status Pending & Simpan Keputusan Final"]):::control
    C3(["«control» Pengiriman Push Notification Asinkron"]):::control
    E1[("«entity» Application")]:::entity
    E2[("«entity» Job")]:::entity
    E3[("«entity» User")]:::entity

    A <--> B1
    B1 <--> C1
    C1 <--> E1
    C1 <--> E2
    C1 --> C2
    C2 <--> E1
    C2 --> C3
    C2 --> B1
    C3 <--> E3
    C3 --> B2

    classDef actor fill:#fef3c7,stroke:#d97706,color:#1f2937
    classDef boundary fill:#dbeafe,stroke:#2563eb,color:#1f2937
    classDef control fill:#dcfce7,stroke:#16a34a,color:#1f2937
    classDef entity fill:#ffedd5,stroke:#ea580c,color:#1f2937
```

---

## UC17 — Lihat Dashboard & Statistik Sistem

```mermaid
flowchart LR
    A["«actor» Admin"]:::actor
    B1["«boundary» Halaman / Endpoint Statistik & Dashboard Admin"]:::boundary
    C1(["«control» Autentikasi & Validasi Rentang Bulan (1-24)"]):::control
    C2(["«control» Agregasi Ringkasan, Kategori, Top Mitra & Tren WIB"]):::control
    E1[("«entity» User")]:::entity
    E2[("«entity» Job")]:::entity
    E3[("«entity» Application")]:::entity
    E4[("«entity» Story")]:::entity
    E5[("«entity» MitraInvitation")]:::entity

    A <--> B1
    B1 <--> C1
    C1 --> C2
    C2 <--> E1
    C2 <--> E2
    C2 <--> E3
    C2 <--> E4
    C2 <--> E5
    C2 --> B1

    classDef actor fill:#fef3c7,stroke:#d97706,color:#1f2937
    classDef boundary fill:#dbeafe,stroke:#2563eb,color:#1f2937
    classDef control fill:#dcfce7,stroke:#16a34a,color:#1f2937
    classDef entity fill:#ffedd5,stroke:#ea580c,color:#1f2937
```

---

## UC18 — Kelola Data Mahasiswa

```mermaid
flowchart LR
    A["«actor» Admin"]:::actor
    B1["«boundary» Halaman / Endpoint Kelola Mahasiswa"]:::boundary
    C1(["«control» Autentikasi & Otorisasi Admin"]):::control
    C2(["«control» Cari & Lihat Detail Mahasiswa"]):::control
    C3(["«control» Validasi Email/NIM, Hash Default & CRUD Mahasiswa"]):::control
    E1[("«entity» User")]:::entity

    A <--> B1
    B1 <--> C1
    C1 --> C2
    C1 --> C3
    C2 <--> E1
    C2 --> B1
    C3 <--> E1
    C3 --> B1

    classDef actor fill:#fef3c7,stroke:#d97706,color:#1f2937
    classDef boundary fill:#dbeafe,stroke:#2563eb,color:#1f2937
    classDef control fill:#dcfce7,stroke:#16a34a,color:#1f2937
    classDef entity fill:#ffedd5,stroke:#ea580c,color:#1f2937
```

---

## UC19 — Kelola Kode Undangan Mitra

```mermaid
flowchart LR
    A["«actor» Admin"]:::actor
    B1["«boundary» Halaman / Endpoint Kelola Undangan Mitra"]:::boundary
    C1(["«control» Autentikasi & Otorisasi Admin"]):::control
    C2(["«control» Generator Kode 6 Digit Unik"]):::control
    C3(["«control» Daftar & Pembatalan (Revoke) Undangan"]):::control
    E1[("«entity» MitraInvitation")]:::entity

    A <--> B1
    B1 <--> C1
    C1 --> C2
    C1 --> C3
    C2 <--> E1
    C2 --> B1
    C3 <--> E1
    C3 --> B1

    classDef actor fill:#fef3c7,stroke:#d97706,color:#1f2937
    classDef boundary fill:#dbeafe,stroke:#2563eb,color:#1f2937
    classDef control fill:#dcfce7,stroke:#16a34a,color:#1f2937
    classDef entity fill:#ffedd5,stroke:#ea580c,color:#1f2937
```
