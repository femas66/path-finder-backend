# Entity Relationship Diagram (ERD) — Path Finder Backend

Dokumen ini mendokumentasikan struktur basis data aktual pada proyek **Path Finder Backend** berdasarkan definisi entitas GORM di `internal/entity/` dan konfigurasi migrasi di `internal/config/app.go`.

- **DBMS:** PostgreSQL 16 (`TimeZone=Asia/Jakarta`)
- **ORM / Migrasi:** GORM (`AutoMigrate`)
- **Total Tabel:** 6 tabel (`users`, `stories`, `jobs`, `applications`, `mitra_invitations`, `password_resets`)

---

## 1. Diagram ERD

> **Keterangan Garis Relasi:**
> - **Garis penuh (`--`)**: Relasi dengan *Foreign Key Constraint* fisik di PostgreSQL.
> - **Garis putus-putus (`..`)**: Relasi logis di level aplikasi/query (tanpa *Foreign Key Constraint* fisik di PostgreSQL).

```mermaid
erDiagram
    users {
        text id PK "UUID v4"
        text nim "Index; khusus mahasiswa"
        text name "NOT NULL"
        text email UK "NOT NULL; unik"
        text password "NOT NULL; bcrypt hash"
        text role "NOT NULL; default 'mahasiswa' (admin|mitra|mahasiswa)"
        text profile_picture "URL foto profil"
        text location "Lokasi user/mitra"
        text address "Alamat perusahaan (mitra)"
        varchar(150) industry "Bidang industri (mitra)"
        text description "Deskripsi perusahaan (mitra)"
        varchar(30) phone "Nomor telepon (mitra)"
        varchar(255) website "URL website (mitra)"
        boolean is_profile_completed "NOT NULL; default false"
        text cv "URL CV (mahasiswa)"
        text portfolio_url "URL portofolio (mahasiswa)"
        text fcm_token "Token FCM untuk push notification"
        timestamptz created_at "Auto create time"
        timestamptz updated_at "Auto update time"
    }

    stories {
        text id PK "UUID v4"
        text user_id FK "NOT NULL; Index -> users.id (logis)"
        text content "NOT NULL; 50-2000 karakter"
        bigint word_count "NOT NULL; default 0"
        text analysis_status "NOT NULL; default 'pending' (pending|done)"
        timestamptz created_at "Auto create time"
        timestamptz updated_at "Auto update time"
    }

    jobs {
        text id PK "UUID v4 / ID katalog"
        text mitra_id FK "Nullable; Index -> users.id (logis)"
        text status "NOT NULL; Index; default 'aktif' (aktif|ditutup)"
        text title "NOT NULL"
        text category "NOT NULL; Index; 8 kategori posisi"
        text company "Nama perusahaan"
        text description "Deskripsi lowongan"
        text location "Lokasi kerja"
        text work_type "Tipe kerja (WFO/WFH/Hybrid, dll.)"
        text source "Sumber (mitra|Glints|Dealls|Jobstreet|LinkedIn)"
        text source_url "URL sumber lowongan"
        text required_skills "JSON array string"
        text optional_skills "JSON array string"
        timestamptz created_at "Auto create time"
        timestamptz updated_at "Auto update time"
    }

    applications {
        text id PK "UUID v4"
        text job_id FK "NOT NULL; Index -> jobs.id"
        text mahasiswa_id FK "NOT NULL; Index -> users.id"
        text status "NOT NULL; Index; default 'pending' (pending|accepted|rejected)"
        timestamptz created_at "Auto create time"
        timestamptz updated_at "Auto update time"
    }

    mitra_invitations {
        text id PK "UUID v4"
        varchar(6) code UK "NOT NULL; Unique Index; 6 digit"
        varchar(255) note "Catatan / nama calon mitra"
        varchar(20) status "NOT NULL; Index; default 'active' (active|used|revoked)"
        text created_by FK "Nullable; Index -> users.id (admin)"
        text used_by FK "Nullable; Index -> users.id (mitra)"
        timestamptz expired_at "NOT NULL; Index"
        timestamptz used_at "Nullable; waktu klaim"
        timestamptz created_at "Auto create time"
        timestamptz updated_at "Auto update time"
    }

    password_resets {
        text id PK "UUID v4"
        text email FK "NOT NULL; Index -> users.email (logis)"
        text code "NOT NULL; 6 digit OTP"
        bigint attempts "Default 0"
        timestamptz expired_at "NOT NULL; masa berlaku 15 menit"
        timestamptz created_at "Auto create time"
    }

    users ||..o{ stories : "menulis (mahasiswa)"
    users |o..o{ jobs : "membuat (mitra)"
    users ||--o{ applications : "melamar (mahasiswa)"
    jobs ||--o{ applications : "menerima lamaran"
    users |o--o{ mitra_invitations : "membuat undangan (admin)"
    users |o--o| mitra_invitations : "mengklaim undangan (mitra)"
    users ||..o{ password_resets : "meminta reset password"
```

---

## 2. Ringkasan Relasi Antar Tabel

| Tabel Induk | Tabel Anak | Kolom Relasi | Kardinalitas | Jenis Relasi | Aturan Referensial (`ON UPDATE` / `ON DELETE`) |
| --- | --- | --- | --- | --- | --- |
| `users` | `applications` | `applications.mahasiswa_id` → `users.id` | `1 : N` | **FK Fisik (DB)** | `ON UPDATE CASCADE`, `ON DELETE CASCADE` |
| `jobs` | `applications` | `applications.job_id` → `jobs.id` | `1 : N` | **FK Fisik (DB)** | `ON UPDATE CASCADE`, `ON DELETE CASCADE` |
| `users` | `mitra_invitations` | `mitra_invitations.created_by` → `users.id` | `0..1 : N` | **FK Fisik (DB)** | `ON UPDATE CASCADE`, `ON DELETE SET NULL` |
| `users` | `mitra_invitations` | `mitra_invitations.used_by` → `users.id` | `0..1 : 0..1` | **FK Fisik (DB)** | `ON UPDATE CASCADE`, `ON DELETE SET NULL` |
| `users` | `stories` | `stories.user_id` → `users.id` | `1 : N` | Relasi Logis | Tidak ada constraint DB (dijaga di layer aplikasi) |
| `users` | `jobs` | `jobs.mitra_id` → `users.id` | `0..1 : N` | Relasi Logis | Tidak ada constraint DB (`NULL` untuk lowongan eksternal) |
| `users` | `password_resets` | `password_resets.email` → `users.email` | `1 : N` | Relasi Logis | Tidak ada constraint DB (relasi via kolom `email`) |

---

## 3. Detail Struktur Tabel (Data Dictionary)

### 3.1. Tabel `users`

**Sumber:** `internal/entity/user_entity.go`

Menyimpan seluruh akun pengguna dengan pendekatan *Single Table Inheritance* untuk tiga peran (`admin`, `mitra`, `mahasiswa`).

| Kolom | Tipe Data (PostgreSQL) | Constraint / Index | Default | Keterangan |
| --- | --- | --- | --- | --- |
| `id` | `text` | `PRIMARY KEY` | - | Identifier unik (UUID v4) |
| `nim` | `text` | `INDEX` | `''` | Nomor Induk Mahasiswa (khusus `mahasiswa`, keunikan divalidasi di aplikasi) |
| `name` | `text` | `NOT NULL` | - | Nama lengkap pengguna atau nama perusahaan mitra |
| `email` | `text` | `UNIQUE`, `NOT NULL` | - | Alamat email akun |
| `password` | `text` | `NOT NULL` | - | Hash kata sandi (bcrypt) |
| `role` | `text` | `NOT NULL` | `'mahasiswa'` | Peran pengguna: `admin`, `mitra`, `mahasiswa` |
| `profile_picture` | `text` | - | `''` | URL foto profil / logo perusahaan |
| `location` | `text` | - | `''` | Lokasi domisili / kota perusahaan |
| `address` | `text` | - | `''` | Alamat lengkap perusahaan (khusus `mitra`) |
| `industry` | `varchar(150)` | - | `''` | Bidang industri perusahaan (khusus `mitra`) |
| `description` | `text` | - | `''` | Deskripsi profil perusahaan (khusus `mitra`) |
| `phone` | `varchar(30)` | - | `''` | Nomor telepon perusahaan (khusus `mitra`) |
| `website` | `varchar(255)` | - | `''` | Situs web perusahaan (khusus `mitra`) |
| `is_profile_completed` | `boolean` | `NOT NULL` | `false` | Penanda kelengkapan profil onboarding mitra |
| `cv` | `text` | - | `''` | URL berkas CV (khusus `mahasiswa`, wajib saat melamar) |
| `portfolio_url` | `text` | - | `''` | URL portofolio (khusus `mahasiswa`, wajib saat melamar) |
| `fcm_token` | `text` | - | `''` | Token perangkat Firebase Cloud Messaging untuk push notification |
| `created_at` | `timestamptz` | - | `autoCreateTime` | Waktu pembuatan record |
| `updated_at` | `timestamptz` | - | `autoUpdateTime` | Waktu pembaruan terakhir |

---

### 3.2. Tabel `stories`

**Sumber:** `internal/entity/story_entity.go`

Menyimpan cerita diri (narasi minat, pengalaman, dan keahlian) milik mahasiswa yang digunakan sebagai input layanan rekomendasi ML.

| Kolom | Tipe Data (PostgreSQL) | Constraint / Index | Default | Keterangan |
| --- | --- | --- | --- | --- |
| `id` | `text` | `PRIMARY KEY` | - | Identifier unik (UUID v4) |
| `user_id` | `text` | `NOT NULL`, `INDEX` | - | Referensi logis ke `users.id` |
| `content` | `text` | `NOT NULL` | - | Isi cerita diri (tervalidasi 50–2000 karakter) |
| `word_count` | `bigint` | `NOT NULL` | `0` | Jumlah kata yang dihitung otomatis dari `content` |
| `analysis_status` | `text` | `NOT NULL` | `'pending'` | Status analisis ML: `pending`, `done` |
| `created_at` | `timestamptz` | - | `autoCreateTime` | Waktu pembuatan record |
| `updated_at` | `timestamptz` | - | `autoUpdateTime` | Waktu pembaruan terakhir |

---

### 3.3. Tabel `jobs`

**Sumber:** `internal/entity/job_entity.go`

Menyimpan katalog lowongan magang, baik yang dibuat langsung oleh `mitra` di platform maupun yang berasal dari sumber katalog eksternal.

| Kolom | Tipe Data (PostgreSQL) | Constraint / Index | Default | Keterangan |
| --- | --- | --- | --- | --- |
| `id` | `text` | `PRIMARY KEY` | - | Identifier unik lowongan |
| `mitra_id` | `text` | `NULLABLE`, `INDEX` | `NULL` | Referensi logis ke `users.id` (role `mitra`); `NULL` jika dari sumber eksternal |
| `status` | `text` | `NOT NULL`, `INDEX` | `'aktif'` | Status lowongan: `aktif`, `ditutup` |
| `title` | `text` | `NOT NULL` | - | Judul lowongan magang |
| `category` | `text` | `NOT NULL`, `INDEX` | - | Kategori posisi magang (lihat daftar nilai valid di bawah) |
| `company` | `text` | - | `''` | Nama perusahaan penyelenggara |
| `description` | `text` | - | `''` | Deskripsi detail lowongan |
| `location` | `text` | - | `''` | Lokasi penempatan magang |
| `work_type` | `text` | - | `''` | Tipe kerja (mis. `WFO`, `WFH`, `Hybrid`) |
| `source` | `text` | - | `''` | Sumber lowongan (`mitra`, `Glints`, `Dealls`, `Jobstreet`, `LinkedIn`) |
| `source_url` | `text` | - | `''` | URL halaman lowongan sumber (opsional untuk `mitra`, wajib untuk eksternal) |
| `required_skills` | `text` | - | `''` | Serialisasi JSON `[]string` daftar keahlian wajib |
| `optional_skills` | `text` | - | `''` | Serialisasi JSON `[]string` daftar keahlian tambahan |
| `created_at` | `timestamptz` | - | `autoCreateTime` | Waktu pembuatan record |
| `updated_at` | `timestamptz` | - | `autoUpdateTime` | Waktu pembaruan terakhir |

**Nilai valid `category` (`entity.Positions`):**
1. `Software Engineer Intern`
2. `Backend Developer Intern`
3. `Mobile Developer Intern`
4. `Frontend Developer Intern`
5. `Data Analyst Intern`
6. `UI/UX Designer Intern`
7. `QA Engineer Intern`
8. `Network & IT Support Intern`

---

### 3.4. Tabel `applications`

**Sumber:** `internal/entity/application_entity.go`

Menyimpan data pendaftaran/lamaran magang dari `mahasiswa` ke lowongan yang dimiliki oleh `mitra`.

| Kolom | Tipe Data (PostgreSQL) | Constraint / Index | Default | Keterangan |
| --- | --- | --- | --- | --- |
| `id` | `text` | `PRIMARY KEY` | - | Identifier unik lamaran (UUID v4) |
| `job_id` | `text` | `NOT NULL`, `INDEX`, `FK → jobs.id` | - | Lowongan yang dilamar (`ON UPDATE CASCADE`, `ON DELETE CASCADE`) |
| `mahasiswa_id` | `text` | `NOT NULL`, `INDEX`, `FK → users.id` | - | Pelamar dengan role `mahasiswa` (`ON UPDATE CASCADE`, `ON DELETE CASCADE`) |
| `status` | `text` | `NOT NULL`, `INDEX` | `'pending'` | Status seleksi: `pending`, `accepted`, `rejected` |
| `created_at` | `timestamptz` | - | `autoCreateTime` | Waktu pengiriman lamaran |
| `updated_at` | `timestamptz` | - | `autoUpdateTime` | Waktu pembaruan status terakhir |

---

### 3.5. Tabel `mitra_invitations`

**Sumber:** `internal/entity/mitra_invitation_entity.go`

Menyimpan kode undangan 6 digit yang dibuat oleh `admin` untuk proses pendaftaran/onboarding akun `mitra`.

| Kolom | Tipe Data (PostgreSQL) | Constraint / Index | Default | Keterangan |
| --- | --- | --- | --- | --- |
| `id` | `text` | `PRIMARY KEY` | - | Identifier unik undangan (UUID v4) |
| `code` | `varchar(6)` | `UNIQUE INDEX`, `NOT NULL` | - | Kode undangan acak 6 digit numerik |
| `note` | `varchar(255)` | - | `''` | Catatan atau nama perusahaan tujuan undangan |
| `status` | `varchar(20)` | `NOT NULL`, `INDEX` | `'active'` | Status tersimpan: `active`, `used`, `revoked` (status efektif `expired` dihitung saat runtime) |
| `created_by` | `text` | `NULLABLE`, `INDEX`, `FK → users.id` | `NULL` | Admin pembuat undangan (`ON UPDATE CASCADE`, `ON DELETE SET NULL`) |
| `used_by` | `text` | `NULLABLE`, `INDEX`, `FK → users.id` | `NULL` | Akun mitra yang mengklaim undangan (`ON UPDATE CASCADE`, `ON DELETE SET NULL`) |
| `expired_at` | `timestamptz` | `NOT NULL`, `INDEX` | - | Batas waktu kedaluwarsa undangan (default 7 hari) |
| `used_at` | `timestamptz` | `NULLABLE` | `NULL` | Waktu undangan diklaim oleh mitra |
| `created_at` | `timestamptz` | - | `autoCreateTime` | Waktu pembuatan record |
| `updated_at` | `timestamptz` | - | `autoUpdateTime` | Waktu pembaruan terakhir |

---

### 3.6. Tabel `password_resets`

**Sumber:** `internal/entity/password_reset_entity.go`

Menyimpan kode OTP sementara untuk alur lupa kata sandi (*forgot password*).

| Kolom | Tipe Data (PostgreSQL) | Constraint / Index | Default | Keterangan |
| --- | --- | --- | --- | --- |
| `id` | `text` | `PRIMARY KEY` | - | Identifier unik permintaan reset (UUID v4) |
| `email` | `text` | `NOT NULL`, `INDEX` | - | Email akun target (relasi logis ke `users.email`) |
| `code` | `text` | `NOT NULL` | - | Kode OTP 6 digit |
| `attempts` | `bigint` | - | `0` | Jumlah percobaan verifikasi OTP |
| `expired_at` | `timestamptz` | `NOT NULL` | - | Waktu kedaluwarsa OTP (15 menit sejak dibuat) |
| `created_at` | `timestamptz` | - | `autoCreateTime` | Waktu pembuatan OTP (digunakan juga untuk cooldown 60 detik) |

---

## 4. Index Khusus & Aturan Integritas Data

1. **Partial Unique Index pada `applications`** (`internal/config/app.go`):
   ```sql
   CREATE UNIQUE INDEX IF NOT EXISTS idx_unique_active_application
   ON applications (mahasiswa_id)
   WHERE status IN ('pending', 'accepted');
   ```
   Menjamin pada level database bahwa satu mahasiswa hanya dapat memiliki maksimal **1 lamaran aktif** (`pending` atau `accepted`) dalam satu waktu sekaligus mencegah *race condition* (TOCTOU).

2. **Pendaftaran Langsung Khusus Lowongan Mitra:**
   Mahasiswa hanya dapat melamar ke lowongan pada tabel `jobs` yang memiliki `mitra_id IS NOT NULL`, serta wajib melengkapi `profile_picture`, `cv`, dan `portfolio_url` pada tabel `users`.

3. **Proteksi Hapus Lowongan:**
   Lowongan (`jobs`) tidak dapat dihapus oleh mitra apabila masih memiliki lamaran pada tabel `applications` dengan status `pending` atau `accepted`.

4. **Status Efektif `mitra_invitations`:**
   Status `expired` tidak selalu ditulis ulang ke kolom `status`; record dengan `status = 'active'` dan `expired_at <= NOW()` dievaluasi sebagai `expired` melalui method `EffectiveStatus(now)` dan filter query SQL.

5. **Posisi Layanan ML (`ml-service`):**
   Layanan rekomendasi ML bersifat *stateless* dan tidak memiliki tabel database terpisah. Backend mengambil data `stories` terbaru milik mahasiswa serta daftar `jobs` berstatus `aktif`, lalu mengirimkannya via HTTP ke `ml-service`.
