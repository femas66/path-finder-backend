# Activity Diagram — Path Finder Backend

## UC01 — Registrasi Akun Mahasiswa

```mermaid
flowchart TD
    subgraph MHS["Mahasiswa"]
        S(["Mulai"])
        A1["Mengisi formulir registrasi (nama, email, password, konfirmasi password)"]
        A2["Menerima pesan kesalahan"]
        A3["Menerima konfirmasi akun berhasil dibuat"]
    end

    subgraph SYS["Sistem"]
        P1{"Role diizinkan (bukan mitra) & input valid?"}
        P2{"Password dan konfirmasi cocok?"}
        P3{"Email sudah terdaftar?"}
        P4["Hash password (bcrypt)"]
        P5["Simpan akun mahasiswa ke database"]
        E(["Selesai"])
    end

    S --> A1 --> P1
    P1 -->|"Tidak"| A2 --> E
    P1 -->|"Ya"| P2
    P2 -->|"Tidak"| A2
    P2 -->|"Ya"| P3
    P3 -->|"Ya"| A2
    P3 -->|"Tidak"| P4 --> P5 --> A3 --> E
```

---

## UC02 — Login

```mermaid
flowchart TD
    subgraph USR["Pengguna (Mahasiswa / Mitra / Admin)"]
        S(["Mulai"])
        A1["Memasukkan email dan password"]
        A2["Menerima pesan email atau password salah"]
        A3["Menerima JWT token dan data akun"]
    end

    subgraph SYS["Sistem"]
        P1{"Format input valid?"}
        P2{"Akun ditemukan berdasarkan email?"}
        P3{"Hash password cocok?"}
        P4["Generate JWT token sesuai role"]
        E(["Selesai"])
    end

    S --> A1 --> P1
    P1 -->|"Tidak"| A2 --> E
    P1 -->|"Ya"| P2
    P2 -->|"Tidak"| A2
    P2 -->|"Ya"| P3
    P3 -->|"Tidak"| A2
    P3 -->|"Ya"| P4 --> A3 --> E
```

---

## UC03 — Lupa & Reset Password

```mermaid
flowchart TD
    subgraph USR["Pengguna (Mahasiswa / Mitra / Admin)"]
        S(["Mulai"])
        A1["Mengajukan lupa password dengan email"]
        A2["Menerima pesan kesalahan / tunggu cooldown"]
        A3["Memasukkan email dan kode OTP 6 digit"]
        A4["Memasukkan password baru"]
        A5["Menerima konfirmasi password berhasil diubah"]
    end

    subgraph SYS["Sistem"]
        P1{"Email terdaftar?"}
        P2{"Cooldown 60 detik sudah lewat?"}
        P3["Hapus OTP lama & simpan OTP 6 digit baru (berlaku 15 menit)"]
        P4{"OTP ditemukan & belum kedaluwarsa?"}
        P5{"Kode OTP cocok?"}
        P6["Tambah percobaan gagal (hapus OTP jika >= 5 kali)"]
        P7["Hash password baru & perbarui password user"]
        P8["Hapus record OTP dari database"]
        E(["Selesai"])
    end

    subgraph MAIL["Layanan Email (SMTP)"]
        M1["Kirim kode OTP ke email pengguna secara asinkron"]
    end

    S --> A1 --> P1
    P1 -->|"Tidak"| A2 --> E
    P1 -->|"Ya"| P2
    P2 -->|"Tidak"| A2
    P2 -->|"Ya"| P3 --> M1 --> A3 --> P4
    P4 -->|"Tidak"| A2
    P4 -->|"Ya"| P5
    P5 -->|"Tidak"| P6 --> A2
    P5 -->|"Ya"| A4 --> P7 --> P8 --> A5 --> E
```

---

## UC04 — Kelola Token Notifikasi FCM

```mermaid
flowchart TD
    subgraph USR["Pengguna (Mahasiswa / Mitra / Admin)"]
        S(["Mulai"])
        A1{"Aksi yang dilakukan?"}
        A2["Mengirim permintaan simpan/perbarui FCM token"]
        A3["Mengirim permintaan hapus FCM token"]
        A4["Menerima pesan kesalahan"]
        A5["Menerima konfirmasi berhasil"]
    end

    subgraph SYS["Sistem"]
        P1{"Token valid & user ditemukan?"}
        P2["Kosongkan FCM token yang sama pada akun lain"]
        P3["Simpan FCM token pada akun pengguna"]
        P4{"User ditemukan?"}
        P5["Kosongkan FCM token pada akun pengguna"]
        E(["Selesai"])
    end

    S --> A1
    A1 -->|"Simpan / Perbarui"| A2 --> P1
    P1 -->|"Tidak"| A4 --> E
    P1 -->|"Ya"| P2 --> P3 --> A5 --> E
    A1 -->|"Hapus"| A3 --> P4
    P4 -->|"Tidak"| A4
    P4 -->|"Ya"| P5 --> A5
```

---

## UC05 — Lihat Katalog & Detail Lowongan

```mermaid
flowchart TD
    subgraph USR["Pengguna (Mahasiswa / Mitra / Admin)"]
        S(["Mulai"])
        A1["Membuka katalog lowongan (opsional: pencarian, kategori, status, halaman)"]
        A2["Melihat daftar lowongan"]
        A3{"Ingin melihat detail lowongan?"}
        A4["Memilih salah satu lowongan"]
        A5["Melihat detail lowongan"]
        A6["Menerima pesan kesalahan"]
    end

    subgraph SYS["Sistem"]
        P1{"Parameter & kategori valid?"}
        P2["Ambil daftar lowongan & metadata pagination"]
        P3{"Lowongan ditemukan?"}
        P4["Ambil detail lowongan"]
        E(["Selesai"])
    end

    S --> A1 --> P1
    P1 -->|"Tidak"| A6 --> E
    P1 -->|"Ya"| P2 --> A2 --> A3
    A3 -->|"Tidak"| E
    A3 -->|"Ya"| A4 --> P3
    P3 -->|"Tidak"| A6
    P3 -->|"Ya"| P4 --> A5 --> E
```

---

## UC06 — Kelola Profil Mahasiswa

```mermaid
flowchart TD
    subgraph MHS["Mahasiswa"]
        S(["Mulai"])
        A1["Membuka halaman profil mahasiswa"]
        A2["Melihat data profil saat ini"]
        A3{"Ingin memperbarui profil?"}
        A4["Mengisi pembaruan (lokasi, foto profil, CV, link portofolio)"]
        A5["Menerima pesan kesalahan"]
        A6["Melihat profil yang diperbarui"]
    end

    subgraph SYS["Sistem"]
        P1["Ambil data profil mahasiswa dari database"]
        P2{"Input valid & tidak ada konflik alias field?"}
        P3{"Akun ditemukan & ber-role mahasiswa?"}
        P4["Simpan pembaruan profil ke database"]
        E(["Selesai"])
    end

    S --> A1 --> P1 --> A2 --> A3
    A3 -->|"Tidak"| E
    A3 -->|"Ya"| A4 --> P2
    P2 -->|"Tidak"| A5 --> E
    P2 -->|"Ya"| P3
    P3 -->|"Tidak"| A5
    P3 -->|"Ya"| P4 --> A6 --> E
```

---

## UC07 — Kelola Cerita Diri

```mermaid
flowchart TD
    subgraph MHS["Mahasiswa"]
        S(["Mulai"])
        A1["Membuka halaman cerita diri"]
        A2{"Aksi cerita diri?"}
        A3["Mengirim teks cerita diri baru"]
        A4["Mengirim pembaruan teks cerita diri"]
        A5["Menerima pesan kesalahan"]
        A6["Melihat data cerita diri tersimpan"]
    end

    subgraph SYS["Sistem"]
        P1["Ambil cerita diri terbaru jika ada"]
        P2["Trim spasi & escape HTML konten"]
        P3{"Panjang cerita 50-2000 karakter?"}
        P4["Hitung jumlah kata & simpan cerita baru (status 'pending')"]
        P5["Trim spasi & escape HTML konten"]
        P6{"Panjang 50-2000 karakter & cerita milik user ditemukan?"}
        P7["Hitung jumlah kata & perbarui cerita (status 'pending')"]
        E(["Selesai"])
    end

    S --> A1 --> P1 --> A2
    A2 -->|"Lihat saja"| E
    A2 -->|"Buat baru"| A3 --> P2 --> P3
    P3 -->|"Tidak"| A5 --> E
    P3 -->|"Ya"| P4 --> A6 --> E
    A2 -->|"Perbarui"| A4 --> P5 --> P6
    P6 -->|"Tidak"| A5
    P6 -->|"Ya"| P7 --> A6
```

---

## UC08 — Dapatkan Rekomendasi Magang

```mermaid
flowchart TD
    subgraph MHS["Mahasiswa"]
        S(["Mulai"])
        A1["Meminta rekomendasi dengan menyertakan consent_at (RFC3339)"]
        A2["Menerima pesan kesalahan"]
        A3["Melihat daftar rekomendasi lowongan magang"]
    end

    subgraph SYS["Sistem"]
        P1{"Format consent_at valid (RFC3339)?"}
        P2{"Cerita diri terbaru ditemukan?"}
        P3["Ambil daftar lowongan berstatus aktif"]
        P4{"Katalog valid sesuai kontrak ML (maks 200 lowongan)?"}
        P5["Kirim narasi cerita diri & katalog lowongan ke ML Service"]
        P6["Format hasil rekomendasi"]
        E(["Selesai"])
    end

    subgraph ML["ML Service"]
        M1["Analisis cerita diri & hitung skor kecocokan lowongan"]
    end

    S --> A1 --> P1
    P1 -->|"Tidak"| A2 --> E
    P1 -->|"Ya"| P2
    P2 -->|"Tidak"| A2
    P2 -->|"Ya"| P3 --> P4
    P4 -->|"Tidak"| A2
    P4 -->|"Ya"| P5 --> M1 --> P6 --> A3 --> E
```

---

## UC09 — Lamar Lowongan Magang

```mermaid
flowchart TD
    subgraph MHS["Mahasiswa"]
        S(["Mulai"])
        A1["Memilih lowongan dan mengajukan lamaran"]
        A2["Menerima pesan kesalahan"]
        A3["Menerima konfirmasi lamaran berstatus 'pending'"]
    end

    subgraph SYS["Sistem"]
        P1{"Profil lengkap (foto profil, CV, portofolio terisi)?"}
        P2{"Lowongan ditemukan & milik mitra?"}
        P3{"Mahasiswa memiliki lamaran aktif (pending / accepted)?"}
        P4["Simpan lamaran baru berstatus 'pending' dalam transaksi DB"]
        E(["Selesai"])
    end

    S --> A1 --> P1
    P1 -->|"Tidak"| A2 --> E
    P1 -->|"Ya"| P2
    P2 -->|"Tidak"| A2
    P2 -->|"Ya"| P3
    P3 -->|"Ya"| A2
    P3 -->|"Tidak"| P4 --> A3 --> E
```

---

## UC10 — Lihat Riwayat & Status Lamaran

```mermaid
flowchart TD
    subgraph MHS["Mahasiswa"]
        S(["Mulai"])
        A1["Membuka halaman riwayat lamaran"]
        A2["Melihat daftar lamaran beserta status (pending / accepted / rejected)"]
    end

    subgraph SYS["Sistem"]
        P1["Ambil daftar lamaran milik mahasiswa beserta detail lowongan"]
        P2["Format respons daftar lamaran"]
        E(["Selesai"])
    end

    S --> A1 --> P1 --> P2 --> A2 --> E
```

---

## UC11 — Verifikasi Kode Undangan Mitra

```mermaid
flowchart TD
    subgraph MTR["Calon Mitra"]
        S(["Mulai"])
        A1["Memasukkan kode undangan 6 digit"]
        A2["Menerima pesan kode tidak valid / digunakan / dibatalkan / kedaluwarsa"]
        A3["Menerima konfirmasi kode valid beserta catatan & masa berlaku"]
    end

    subgraph SYS["Sistem"]
        P1{"Format kode 6 digit valid?"}
        P2{"Kode ditemukan di database?"}
        P3{"Status efektif masih 'active'?"}
        E(["Selesai"])
    end

    S --> A1 --> P1
    P1 -->|"Tidak"| A2 --> E
    P1 -->|"Ya"| P2
    P2 -->|"Tidak"| A2
    P2 -->|"Ya"| P3
    P3 -->|"Tidak"| A2
    P3 -->|"Ya"| A3 --> E
```

---

## UC12 — Klaim Kode Undangan Mitra

```mermaid
flowchart TD
    subgraph MTR["Calon Mitra"]
        S(["Mulai"])
        A1["Mengirim kode undangan 6 digit, email, dan password"]
        A2["Menerima pesan kesalahan"]
        A3["Menerima JWT token & diarahkan ke onboarding profil"]
    end

    subgraph SYS["Sistem"]
        P1{"Input valid?"}
        P2["Hash password (bcrypt) & mulai transaksi DB (row lock kode)"]
        P3{"Kode undangan ditemukan & berstatus 'active'?"}
        P4{"Email belum terdaftar?"}
        P5["Buat akun mitra (is_profile_completed = false)"]
        P6["Tandai kode undangan 'used' & commit transaksi"]
        P7["Generate JWT token"]
        E(["Selesai"])
    end

    S --> A1 --> P1
    P1 -->|"Tidak"| A2 --> E
    P1 -->|"Ya"| P2 --> P3
    P3 -->|"Tidak"| A2
    P3 -->|"Ya"| P4
    P4 -->|"Tidak"| A2
    P4 -->|"Ya"| P5 --> P6 --> P7 --> A3 --> E
```

---

## UC13 — Onboarding & Kelola Profil Mitra

```mermaid
flowchart TD
    subgraph MTR["Mitra"]
        S(["Mulai"])
        A1{"Mode pengelolaan profil?"}
        A2["Mengisi form onboarding (wajib: nama perusahaan, alamat, bidang industri)"]
        A3["Mengisi pembaruan profil perusahaan"]
        A4["Menerima pesan kesalahan"]
        A5["Melihat profil perusahaan tersimpan"]
    end

    subgraph SYS["Sistem"]
        P1{"Validasi field, panjang karakter & konflik alias lulus?"}
        P2{"Data inti wajib terisi (khusus onboarding)?"}
        P3["Sinkronkan lokasi dari alamat jika lokasi kosong"]
        P4["Perbarui field profil & set is_profile_completed = true jika data inti lengkap"]
        P5["Simpan profil mitra ke database"]
        E(["Selesai"])
    end

    S --> A1
    A1 -->|"Onboarding awal"| A2 --> P1
    A1 -->|"Perbarui profil"| A3 --> P1
    P1 -->|"Tidak"| A4 --> E
    P1 -->|"Ya"| P2
    P2 -->|"Tidak"| A4
    P2 -->|"Ya"| P3 --> P4 --> P5 --> A5 --> E
```

---

## UC14 — Kelola Lowongan Magang

```mermaid
flowchart TD
    subgraph MTR["Mitra"]
        S(["Mulai"])
        A1{"Pilih aksi manajemen lowongan"}
        A2["Mengisi form tambah lowongan"]
        A3["Mengisi form ubah lowongan / status (aktif / ditutup)"]
        A4["Memilih hapus lowongan"]
        A5["Melihat daftar / detail lowongan milik sendiri"]
        A6["Menerima pesan kesalahan"]
        A7["Menerima konfirmasi operasi berhasil"]
    end

    subgraph SYS["Sistem"]
        P1["Ambil daftar / detail lowongan milik mitra"]
        P2{"Input, kategori & URL valid?"}
        P3["Normalisasi skill & simpan lowongan baru (source = 'mitra')"]
        P4{"Input valid & lowongan milik mitra ditemukan?"}
        P5["Perbarui data lowongan di database"]
        P6{"Lowongan milik mitra ditemukan?"}
        P7{"Jumlah pelamar aktif (pending / accepted) = 0?"}
        P8["Hapus lowongan dari database"]
        E(["Selesai"])
    end

    S --> A1
    A1 -->|"Lihat"| P1 --> A5 --> E
    A1 -->|"Tambah"| A2 --> P2
    P2 -->|"Tidak"| A6 --> E
    P2 -->|"Ya"| P3 --> A7 --> E
    A1 -->|"Ubah"| A3 --> P4
    P4 -->|"Tidak"| A6
    P4 -->|"Ya"| P5 --> A7
    A1 -->|"Hapus"| A4 --> P6
    P6 -->|"Tidak"| A6
    P6 -->|"Ya"| P7
    P7 -->|"Tidak"| A6
    P7 -->|"Ya"| P8 --> A7
```

---

## UC15 — Lihat Daftar Pelamar

```mermaid
flowchart TD
    subgraph MTR["Mitra"]
        S(["Mulai"])
        A1["Membuka halaman daftar pelamar (opsional filter job_id & pagination)"]
        A2["Melihat daftar pelamar beserta profil mahasiswa & status lamaran"]
    end

    subgraph SYS["Sistem"]
        P1["Normalisasi parameter pagination (page, size)"]
        P2["Ambil daftar lamaran pada lowongan milik mitra beserta relasi"]
        P3["Format daftar pelamar & metadata halaman"]
        E(["Selesai"])
    end

    S --> A1 --> P1 --> P2 --> P3 --> A2 --> E
```

---

## UC16 — Keputusan Seleksi Lamaran

```mermaid
flowchart TD
    subgraph MTR["Mitra"]
        S(["Mulai"])
        A1["Memilih lamaran dan menetapkan keputusan ('accepted' atau 'rejected')"]
        A2["Menerima pesan kesalahan"]
        A3["Menerima konfirmasi status lamaran diperbarui"]
    end

    subgraph SYS["Sistem"]
        P1{"Status keputusan valid ('accepted' / 'rejected')?"}
        P2{"Lamaran ditemukan & milik lowongan mitra?"}
        P3{"Status lamaran saat ini masih 'pending'?"}
        P4["Perbarui status lamaran secara final di database"]
        P5{"Mahasiswa memiliki FCM token?"}
        E(["Selesai"])
    end

    subgraph FCM["Firebase Cloud Messaging (FCM)"]
        F1["Kirim push notification hasil seleksi secara asinkron"]
    end

    S --> A1 --> P1
    P1 -->|"Tidak"| A2 --> E
    P1 -->|"Ya"| P2
    P2 -->|"Tidak"| A2
    P2 -->|"Ya"| P3
    P3 -->|"Tidak"| A2
    P3 -->|"Ya"| P4 --> P5
    P5 -->|"Ya"| F1 --> A3 --> E
    P5 -->|"Tidak"| A3
```

---

## UC17 — Lihat Dashboard & Statistik Sistem

```mermaid
flowchart TD
    subgraph ADM["Admin"]
        S(["Mulai"])
        A1["Membuka dashboard / statistik sistem (opsional parameter months 1-24)"]
        A2["Menerima pesan kesalahan parameter"]
        A3["Melihat ringkasan metrik, kategori, perusahaan teratas & tren bulanan"]
    end

    subgraph SYS["Sistem"]
        P1{"Parameter months valid (1-24, default 6)?"}
        P2["Agregasi ringkasan sistem & rasio penyerapan magang"]
        P3["Agregasi kategori lowongan, perusahaan teratas & rasio penerimaan"]
        P4["Agregasi tren bulanan (zona waktu WIB)"]
        E(["Selesai"])
    end

    S --> A1 --> P1
    P1 -->|"Tidak"| A2 --> E
    P1 -->|"Ya"| P2 --> P3 --> P4 --> A3 --> E
```

---

## UC18 — Kelola Data Mahasiswa

```mermaid
flowchart TD
    subgraph ADM["Admin"]
        S(["Mulai"])
        A1{"Pilih aksi kelola mahasiswa"}
        A2["Cari / pilih detail mahasiswa"]
        A3["Mengisi form tambah mahasiswa (NIM, nama, email, dll.)"]
        A4["Mengisi form ubah data mahasiswa"]
        A5["Memilih hapus data mahasiswa"]
        A6["Menerima pesan kesalahan"]
        A7["Menerima hasil operasi berhasil"]
    end

    subgraph SYS["Sistem"]
        P1["Ambil daftar (pagination & pencarian) / detail mahasiswa"]
        P2{"Input valid & email/NIM belum digunakan?"}
        P3["Hash NIM sebagai password default & simpan mahasiswa"]
        P4{"Data mahasiswa ditemukan & email/NIM baru unik?"}
        P5["Perbarui data mahasiswa di database"]
        P6{"Data mahasiswa ditemukan?"}
        P7["Hapus data mahasiswa dari database"]
        E(["Selesai"])
    end

    S --> A1
    A1 -->|"Cari / Lihat"| A2 --> P1 --> A7 --> E
    A1 -->|"Tambah"| A3 --> P2
    P2 -->|"Tidak"| A6 --> E
    P2 -->|"Ya"| P3 --> A7
    A1 -->|"Ubah"| A4 --> P4
    P4 -->|"Tidak"| A6
    P4 -->|"Ya"| P5 --> A7
    A1 -->|"Hapus"| A5 --> P6
    P6 -->|"Tidak"| A6
    P6 -->|"Ya"| P7 --> A7
```

---

## UC19 — Kelola Kode Undangan Mitra

```mermaid
flowchart TD
    subgraph ADM["Admin"]
        S(["Mulai"])
        A1{"Pilih aksi kode undangan mitra"}
        A2["Mengisi catatan & masa berlaku (default 7 hari)"]
        A3["Melihat daftar kode undangan (filter status & pencarian)"]
        A4["Memilih batalkan (revoke) kode undangan"]
        A5["Menerima pesan kesalahan"]
        A6["Menerima hasil operasi berhasil"]
    end

    subgraph SYS["Sistem"]
        P1{"Input valid?"}
        P2["Generate kode unik 6 digit (maks 10 percobaan) & simpan berstatus 'active'"]
        P3["Ambil daftar kode undangan & hitung status efektif"]
        P4{"Undangan ditemukan & berstatus 'active'?"}
        P5["Ubah status undangan menjadi 'revoked'"]
        E(["Selesai"])
    end

    S --> A1
    A1 -->|"Buat baru"| A2 --> P1
    P1 -->|"Tidak"| A5 --> E
    P1 -->|"Ya"| P2 --> A6 --> E
    A1 -->|"Lihat daftar"| A3 --> P3 --> A6
    A1 -->|"Batalkan (Revoke)"| A4 --> P4
    P4 -->|"Tidak"| A5
    P4 -->|"Ya"| P5 --> A6
```
