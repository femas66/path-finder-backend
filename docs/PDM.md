# Physical Data Model (PDM) — Path Finder Backend

Dokumen ini menyajikan **Physical Data Model (PDM)** untuk proyek **Path Finder Backend** yang spesifik terhadap implementasi fisik pada **PostgreSQL 16** melalui **GORM** (`internal/entity/` dan `internal/config/app.go`).

> **Referensi Terkait:**
> - Diagram ERD: [ERD.md](./ERD.md)
> - Conceptual Data Model: [CDM.md](./CDM.md)

---

## 1. Spesifikasi Lingkungan Database Fisik

| Parameter | Nilai Implementasi | Sumber |
| --- | --- | --- |
| **DBMS** | PostgreSQL 16 (`postgres:16-alpine`) | `docker-compose.yml` |
| **Driver ORM** | `gorm.io/driver/postgres` (`pgx/v5`) | `internal/config/gorm.go` |
| **Nama Database Default** | `path_finder_db` | `config.json`, `docker-compose.yml` |
| **Timezone Sesi** | `Asia/Jakarta` | `internal/config/gorm.go` |
| **Connection Pool** | `idle=10`, `max=100`, `lifetime=300s` | `config.json`, `internal/config/gorm.go` |
| **Strategi Migrasi** | `db.AutoMigrate(...)` + Raw SQL Partial Unique Index | `internal/config/app.go` |
| **Strategi Primary Key** | String UUID v4 (`text`) di-generate di layer aplikasi | `internal/usecase/*.go` |

---

## 2. Diagram PDM (PostgreSQL 16)

> **Keterangan Relasi Fisik:**
> - **Garis penuh (`--`)**: *Foreign Key Constraint* fisik yang benar-benar terbentuk di PostgreSQL.
> - **Garis putus-putus (`..`)**: Kolom referensi logis (memiliki index/kolom penghubung, tetapi **belum** memiliki `FOREIGN KEY` constraint fisik di PostgreSQL).

```mermaid
erDiagram
    users {
        text id PK "PRIMARY KEY"
        text nim "INDEX idx_users_nim"
        text name "NOT NULL"
        text email UK "UNIQUE NOT NULL (uni_users_email)"
        text password "NOT NULL"
        text role "NOT NULL DEFAULT 'mahasiswa'"
        text profile_picture "NULLABLE / default ''"
        text location "NULLABLE / default ''"
        text address "type:text"
        varchar(150) industry "type:varchar(150)"
        text description "type:text"
        varchar(30) phone "type:varchar(30)"
        varchar(255) website "type:varchar(255)"
        boolean is_profile_completed "NOT NULL DEFAULT false"
        text cv "NULLABLE / default ''"
        text portfolio_url "NULLABLE / default ''"
        text fcm_token "NULLABLE / default ''"
        timestamptz created_at "autoCreateTime"
        timestamptz updated_at "autoUpdateTime"
    }

    stories {
        text id PK "PRIMARY KEY"
        text user_id FK "NOT NULL INDEX idx_stories_user_id (logical)"
        text content "NOT NULL type:text"
        bigint word_count "NOT NULL DEFAULT 0"
        text analysis_status "NOT NULL DEFAULT 'pending'"
        timestamptz created_at "autoCreateTime"
        timestamptz updated_at "autoUpdateTime"
    }

    jobs {
        text id PK "PRIMARY KEY"
        text mitra_id FK "NULLABLE INDEX idx_jobs_mitra_id (logical)"
        text status "NOT NULL DEFAULT 'aktif' INDEX idx_jobs_status"
        text title "NOT NULL"
        text category "NOT NULL INDEX idx_jobs_category"
        text company "NULLABLE / default ''"
        text description "type:text"
        text location "NULLABLE / default ''"
        text work_type "NULLABLE / default ''"
        text source "NULLABLE / default ''"
        text source_url "NULLABLE / default ''"
        text required_skills "type:text (JSON serializer)"
        text optional_skills "type:text (JSON serializer)"
        timestamptz created_at "autoCreateTime"
        timestamptz updated_at "autoUpdateTime"
    }

    applications {
        text id PK "PRIMARY KEY"
        text job_id FK "NOT NULL INDEX idx_applications_job_id"
        text mahasiswa_id FK "NOT NULL INDEX idx_applications_mahasiswa_id + PARTIAL UNIQUE"
        text status "NOT NULL DEFAULT 'pending' INDEX idx_applications_status"
        timestamptz created_at "autoCreateTime"
        timestamptz updated_at "autoUpdateTime"
    }

    mitra_invitations {
        text id PK "PRIMARY KEY"
        varchar(6) code UK "NOT NULL UNIQUE INDEX idx_mitra_invitations_code"
        varchar(255) note "type:varchar(255)"
        varchar(20) status "NOT NULL DEFAULT 'active' INDEX idx_mitra_invitations_status"
        text created_by FK "NULLABLE INDEX idx_mitra_invitations_created_by"
        text used_by FK "NULLABLE INDEX idx_mitra_invitations_used_by"
        timestamptz expired_at "NOT NULL INDEX idx_mitra_invitations_expired_at"
        timestamptz used_at "NULLABLE"
        timestamptz created_at "autoCreateTime"
        timestamptz updated_at "autoUpdateTime"
    }

    password_resets {
        text id PK "PRIMARY KEY"
        text email FK "NOT NULL INDEX idx_password_resets_email (logical)"
        text code "NOT NULL"
        bigint attempts "DEFAULT 0"
        timestamptz expired_at "NOT NULL"
        timestamptz created_at "autoCreateTime"
    }

    users ||--o{ applications : "fk_applications_mahasiswa (CASCADE/CASCADE)"
    jobs ||--o{ applications : "fk_applications_job (CASCADE/CASCADE)"
    users |o--o{ mitra_invitations : "fk_mitra_invitations_creator (CASCADE/SET NULL)"
    users |o--o| mitra_invitations : "fk_mitra_invitations_used_user (CASCADE/SET NULL)"
    users ||..o{ stories : "logical: stories.user_id -> users.id"
    users |o..o{ jobs : "logical: jobs.mitra_id -> users.id"
    users ||..o{ password_resets : "logical: password_resets.email -> users.email"
```

---

## 3. Spesifikasi Fisik Per Tabel

### 3.1. `users`

**Entitas Go:** `entity.User` (`internal/entity/user_entity.go`)

| Nama Kolom | Tipe PostgreSQL | Nullability | Default | Constraint / Index | Format & Catatan Fisik |
| --- | --- | --- | --- | --- | --- |
| `id` | `text` | `NOT NULL` | - | `PRIMARY KEY` | UUID v4 string (`36` char) |
| `nim` | `text` | `NULL` | - | `INDEX (idx_users_nim)` | String kosong `''` untuk non-mahasiswa |
| `name` | `text` | `NOT NULL` | - | - | Nama user / nama perusahaan mitra |
| `email` | `text` | `NOT NULL` | - | `UNIQUE (uni_users_email)` | Disimpan lowercase pada klaim mitra |
| `password` | `text` | `NOT NULL` | - | - | Bcrypt hash (`bcrypt.DefaultCost`) |
| `role` | `text` | `NOT NULL` | `'mahasiswa'` | - | `'admin'`, `'mitra'`, `'mahasiswa'` |
| `profile_picture` | `text` | `NULL` | - | - | URL gambar profil |
| `location` | `text` | `NULL` | - | - | Lokasi teks bebas |
| `address` | `text` | `NULL` | - | - | Alamat mitra (`gorm:"type:text"`) |
| `industry` | `varchar(150)` | `NULL` | - | - | Industri mitra |
| `description` | `text` | `NULL` | - | - | Deskripsi mitra (`gorm:"type:text"`) |
| `phone` | `varchar(30)` | `NULL` | - | - | Telepon mitra |
| `website` | `varchar(255)` | `NULL` | - | - | URL website mitra |
| `is_profile_completed` | `boolean` | `NOT NULL` | `false` | - | Flag penyelesaian onboarding mitra |
| `cv` | `text` | `NULL` | - | - | URL berkas CV mahasiswa |
| `portfolio_url` | `text` | `NULL` | - | - | URL portofolio mahasiswa |
| `fcm_token` | `text` | `NULL` | - | - | Firebase Cloud Messaging registration token |
| `created_at` | `timestamptz` | `NULL` | - | - | Diisi otomatis oleh GORM (`autoCreateTime`) |
| `updated_at` | `timestamptz` | `NULL` | - | - | Diisi & diperbarui otomatis oleh GORM |

---

### 3.2. `stories`

**Entitas Go:** `entity.Story` (`internal/entity/story_entity.go`)

| Nama Kolom | Tipe PostgreSQL | Nullability | Default | Constraint / Index | Format & Catatan Fisik |
| --- | --- | --- | --- | --- | --- |
| `id` | `text` | `NOT NULL` | - | `PRIMARY KEY` | UUID v4 string |
| `user_id` | `text` | `NOT NULL` | - | `INDEX (idx_stories_user_id)` | Referensi logis ke `users.id` (tanpa FK DB) |
| `content` | `text` | `NOT NULL` | - | - | HTML-escaped string, 50–2000 karakter |
| `word_count` | `bigint` | `NOT NULL` | `0` | - | Go `int` dipetakan ke `bigint` di PostgreSQL |
| `analysis_status` | `text` | `NOT NULL` | `'pending'` | - | `'pending'` atau `'done'` |
| `created_at` | `timestamptz` | `NULL` | - | - | Diisi otomatis oleh GORM |
| `updated_at` | `timestamptz` | `NULL` | - | - | Diisi & diperbarui otomatis oleh GORM |

---

### 3.3. `jobs`

**Entitas Go:** `entity.Job` (`internal/entity/job_entity.go`)

| Nama Kolom | Tipe PostgreSQL | Nullability | Default | Constraint / Index | Format & Catatan Fisik |
| --- | --- | --- | --- | --- | --- |
| `id` | `text` | `NOT NULL` | - | `PRIMARY KEY` | UUID v4 (mitra) atau ID eksternal |
| `mitra_id` | `text` | `NULL` | `NULL` | `INDEX (idx_jobs_mitra_id)` | Pointer Go `*string`; referensi logis ke `users.id` (tanpa FK DB) |
| `status` | `text` | `NOT NULL` | `'aktif'` | `INDEX (idx_jobs_status)` | `'aktif'` atau `'ditutup'` |
| `title` | `text` | `NOT NULL` | - | - | Judul lowongan |
| `category` | `text` | `NOT NULL` | - | `INDEX (idx_jobs_category)` | Salah satu dari 8 nilai `entity.Positions` |
| `company` | `text` | `NULL` | - | - | Nama perusahaan (disinkronkan dengan `users.name` untuk lowongan mitra) |
| `description` | `text` | `NULL` | - | - | HTML-escaped text (`gorm:"type:text"`) |
| `location` | `text` | `NULL` | - | - | Lokasi kerja |
| `work_type` | `text` | `NULL` | - | - | Tipe kerja |
| `source` | `text` | `NULL` | - | - | `'mitra'`, `'Glints'`, `'Dealls'`, `'Jobstreet'`, `'LinkedIn'` |
| `source_url` | `text` | `NULL` | - | - | URL http/https atau kosong untuk `mitra` |
| `required_skills` | `text` | `NULL` | - | - | Disimpan sebagai JSON array string (`serializer:json`) |
| `optional_skills` | `text` | `NULL` | - | - | Disimpan sebagai JSON array string (`serializer:json`) |
| `created_at` | `timestamptz` | `NULL` | - | - | Diisi otomatis oleh GORM |
| `updated_at` | `timestamptz` | `NULL` | - | - | Diisi & diperbarui otomatis oleh GORM |

---

### 3.4. `applications`

**Entitas Go:** `entity.Application` (`internal/entity/application_entity.go`)

| Nama Kolom | Tipe PostgreSQL | Nullability | Default | Constraint / Index | Format & Catatan Fisik |
| --- | --- | --- | --- | --- | --- |
| `id` | `text` | `NOT NULL` | - | `PRIMARY KEY` | UUID v4 string |
| `job_id` | `text` | `NOT NULL` | - | `INDEX (idx_applications_job_id)`, `FK (fk_applications_job)` | `REFERENCES jobs(id) ON UPDATE CASCADE ON DELETE CASCADE` |
| `mahasiswa_id` | `text` | `NOT NULL` | - | `INDEX (idx_applications_mahasiswa_id)`, `FK (fk_applications_mahasiswa)`, **Partial Unique Index** | `REFERENCES users(id) ON UPDATE CASCADE ON DELETE CASCADE` |
| `status` | `text` | `NOT NULL` | `'pending'` | `INDEX (idx_applications_status)` | `'pending'`, `'accepted'`, `'rejected'` |
| `created_at` | `timestamptz` | `NULL` | - | - | Diisi otomatis oleh GORM |
| `updated_at` | `timestamptz` | `NULL` | - | - | Diisi & diperbarui otomatis oleh GORM |

---

### 3.5. `mitra_invitations`

**Entitas Go:** `entity.MitraInvitation` (`internal/entity/mitra_invitation_entity.go`)

| Nama Kolom | Tipe PostgreSQL | Nullability | Default | Constraint / Index | Format & Catatan Fisik |
| --- | --- | --- | --- | --- | --- |
| `id` | `text` | `NOT NULL` | - | `PRIMARY KEY` | UUID v4 string |
| `code` | `varchar(6)` | `NOT NULL` | - | `UNIQUE INDEX (idx_mitra_invitations_code)` | 6 digit numerik (`000000`–`999999`) |
| `note` | `varchar(255)` | `NULL` | - | - | Catatan / nama calon mitra |
| `status` | `varchar(20)` | `NOT NULL` | `'active'` | `INDEX (idx_mitra_invitations_status)` | `'active'`, `'used'`, `'revoked'` (`'expired'` dievaluasi dinamis) |
| `created_by` | `text` | `NULL` | `NULL` | `INDEX (idx_mitra_invitations_created_by)`, `FK (fk_mitra_invitations_creator)` | `REFERENCES users(id) ON UPDATE CASCADE ON DELETE SET NULL` |
| `used_by` | `text` | `NULL` | `NULL` | `INDEX (idx_mitra_invitations_used_by)`, `FK (fk_mitra_invitations_used_user)` | `REFERENCES users(id) ON UPDATE CASCADE ON DELETE SET NULL` |
| `expired_at` | `timestamptz` | `NOT NULL` | - | `INDEX (idx_mitra_invitations_expired_at)` | Default `+7 hari` dari waktu dibuat |
| `used_at` | `timestamptz` | `NULL` | `NULL` | - | Timestamp saat klaim berhasil |
| `created_at` | `timestamptz` | `NULL` | - | - | Diisi otomatis oleh GORM |
| `updated_at` | `timestamptz` | `NULL` | - | - | Diisi & diperbarui otomatis oleh GORM |

---

### 3.6. `password_resets`

**Entitas Go:** `entity.PasswordReset` (`internal/entity/password_reset_entity.go`)

| Nama Kolom | Tipe PostgreSQL | Nullability | Default | Constraint / Index | Format & Catatan Fisik |
| --- | --- | --- | --- | --- | --- |
| `id` | `text` | `NOT NULL` | - | `PRIMARY KEY` | UUID v4 string |
| `email` | `text` | `NOT NULL` | - | `INDEX (idx_password_resets_email)` | Referensi logis ke `users.email` (tanpa FK DB) |
| `code` | `text` | `NOT NULL` | - | - | Kode OTP 6 digit |
| `attempts` | `bigint` | `NULL` | `0` | - | Penghitung percobaan verifikasi |
| `expired_at` | `timestamptz` | `NOT NULL` | - | - | Timestamp `+15 menit` dari pembuatan |
| `created_at` | `timestamptz` | `NULL` | - | - | Diisi otomatis oleh GORM |

---

## 4. Daftar Index & Constraint Fisik

### 4.1. Foreign Key Constraints Fisik

| Nama Constraint (Konvensi GORM) | Tabel Asal | Kolom | Referensi | `ON UPDATE` | `ON DELETE` |
| --- | --- | --- | --- | --- | --- |
| `fk_applications_job` | `applications` | `job_id` | `jobs(id)` | `CASCADE` | `CASCADE` |
| `fk_applications_mahasiswa` | `applications` | `mahasiswa_id` | `users(id)` | `CASCADE` | `CASCADE` |
| `fk_mitra_invitations_creator` | `mitra_invitations` | `created_by` | `users(id)` | `CASCADE` | `SET NULL` |
| `fk_mitra_invitations_used_user` | `mitra_invitations` | `used_by` | `users(id)` | `CASCADE` | `SET NULL` |

### 4.2. Unique & B-Tree Indexes

| Nama Index / Constraint | Tabel | Kolom | Tipe | Kondisi / Keterangan |
| --- | --- | --- | --- | --- |
| `uni_users_email` | `users` | `(email)` | `UNIQUE` | Menjamin email unik secara global |
| `idx_users_nim` | `users` | `(nim)` | `B-Tree` | Pencarian & pengecekan duplikasi NIM mahasiswa |
| `idx_stories_user_id` | `stories` | `(user_id)` | `B-Tree` | Query cerita per mahasiswa & statistik admin |
| `idx_jobs_mitra_id` | `jobs` | `(mitra_id)` | `B-Tree` | Isolasi tenant lowongan milik mitra |
| `idx_jobs_status` | `jobs` | `(status)` | `B-Tree` | Filter katalog lowongan aktif/ditutup |
| `idx_jobs_category` | `jobs` | `(category)` | `B-Tree` | Filter & agregasi statistik kategori posisi |
| `idx_applications_job_id` | `applications` | `(job_id)` | `B-Tree` | Join & daftar pelamar per lowongan |
| `idx_applications_mahasiswa_id` | `applications` | `(mahasiswa_id)` | `B-Tree` | Riwayat lamaran per mahasiswa |
| `idx_applications_status` | `applications` | `(status)` | `B-Tree` | Filter & agregasi status lamaran |
| `idx_unique_active_application` | `applications` | `(mahasiswa_id)` | **Partial Unique** | `WHERE status IN ('pending', 'accepted')` — anti-TOCTOU concurrency guard |
| `idx_mitra_invitations_code` | `mitra_invitations` | `(code)` | `UNIQUE B-Tree` | Lookup cepat & unik kode undangan 6 digit |
| `idx_mitra_invitations_status` | `mitra_invitations` | `(status)` | `B-Tree` | Filter daftar undangan berdasarkan status |
| `idx_mitra_invitations_created_by` | `mitra_invitations` | `(created_by)` | `B-Tree` | Referensi admin pembuat |
| `idx_mitra_invitations_used_by` | `mitra_invitations` | `(used_by)` | `B-Tree` | Referensi mitra pengklaim |
| `idx_mitra_invitations_expired_at` | `mitra_invitations` | `(expired_at)` | `B-Tree` | Evaluasi status `active` vs `expired` |
| `idx_password_resets_email` | `password_resets` | `(email)` | `B-Tree` | Lookup & penghapusan OTP per email |

---

## 5. DDL PostgreSQL Representatif

Skrip DDL berikut merupakan representasi fisik PostgreSQL yang ekuivalen dengan hasil `AutoMigrate` dan eksekusi indeks di `internal/config/app.go`:

```sql
-- 1. Tabel users
CREATE TABLE users (
    id                   TEXT PRIMARY KEY,
    nim                  TEXT,
    name                 TEXT NOT NULL,
    email                TEXT NOT NULL,
    password             TEXT NOT NULL,
    role                 TEXT NOT NULL DEFAULT 'mahasiswa',
    profile_picture      TEXT,
    location             TEXT,
    address              TEXT,
    industry             VARCHAR(150),
    description          TEXT,
    phone                VARCHAR(30),
    website              VARCHAR(255),
    is_profile_completed BOOLEAN NOT NULL DEFAULT FALSE,
    cv                   TEXT,
    portfolio_url        TEXT,
    fcm_token            TEXT,
    created_at           TIMESTAMPTZ,
    updated_at           TIMESTAMPTZ,
    CONSTRAINT uni_users_email UNIQUE (email)
);
CREATE INDEX idx_users_nim ON users (nim);

-- 2. Tabel stories
CREATE TABLE stories (
    id              TEXT PRIMARY KEY,
    user_id         TEXT NOT NULL,
    content         TEXT NOT NULL,
    word_count      BIGINT NOT NULL DEFAULT 0,
    analysis_status TEXT NOT NULL DEFAULT 'pending',
    created_at      TIMESTAMPTZ,
    updated_at      TIMESTAMPTZ
);
CREATE INDEX idx_stories_user_id ON stories (user_id);

-- 3. Tabel jobs
CREATE TABLE jobs (
    id              TEXT PRIMARY KEY,
    mitra_id        TEXT,
    status          TEXT NOT NULL DEFAULT 'aktif',
    title           TEXT NOT NULL,
    category        TEXT NOT NULL,
    company         TEXT,
    description     TEXT,
    location        TEXT,
    work_type       TEXT,
    source          TEXT,
    source_url      TEXT,
    required_skills TEXT,
    optional_skills TEXT,
    created_at      TIMESTAMPTZ,
    updated_at      TIMESTAMPTZ
);
CREATE INDEX idx_jobs_mitra_id ON jobs (mitra_id);
CREATE INDEX idx_jobs_status   ON jobs (status);
CREATE INDEX idx_jobs_category ON jobs (category);

-- 4. Tabel applications
CREATE TABLE applications (
    id           TEXT PRIMARY KEY,
    job_id       TEXT NOT NULL,
    mahasiswa_id TEXT NOT NULL,
    status       TEXT NOT NULL DEFAULT 'pending',
    created_at   TIMESTAMPTZ,
    updated_at   TIMESTAMPTZ,
    CONSTRAINT fk_applications_job
        FOREIGN KEY (job_id) REFERENCES jobs (id)
        ON UPDATE CASCADE ON DELETE CASCADE,
    CONSTRAINT fk_applications_mahasiswa
        FOREIGN KEY (mahasiswa_id) REFERENCES users (id)
        ON UPDATE CASCADE ON DELETE CASCADE
);
CREATE INDEX idx_applications_job_id       ON applications (job_id);
CREATE INDEX idx_applications_mahasiswa_id ON applications (mahasiswa_id);
CREATE INDEX idx_applications_status       ON applications (status);
CREATE UNIQUE INDEX IF NOT EXISTS idx_unique_active_application
    ON applications (mahasiswa_id)
    WHERE status IN ('pending', 'accepted');

-- 5. Tabel mitra_invitations
CREATE TABLE mitra_invitations (
    id         TEXT PRIMARY KEY,
    code       VARCHAR(6) NOT NULL,
    note       VARCHAR(255),
    status     VARCHAR(20) NOT NULL DEFAULT 'active',
    created_by TEXT,
    used_by    TEXT,
    expired_at TIMESTAMPTZ NOT NULL,
    used_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    CONSTRAINT fk_mitra_invitations_creator
        FOREIGN KEY (created_by) REFERENCES users (id)
        ON UPDATE CASCADE ON DELETE SET NULL,
    CONSTRAINT fk_mitra_invitations_used_user
        FOREIGN KEY (used_by) REFERENCES users (id)
        ON UPDATE CASCADE ON DELETE SET NULL
);
CREATE UNIQUE INDEX idx_mitra_invitations_code ON mitra_invitations (code);
CREATE INDEX idx_mitra_invitations_status      ON mitra_invitations (status);
CREATE INDEX idx_mitra_invitations_created_by  ON mitra_invitations (created_by);
CREATE INDEX idx_mitra_invitations_used_by     ON mitra_invitations (used_by);
CREATE INDEX idx_mitra_invitations_expired_at  ON mitra_invitations (expired_at);

-- 6. Tabel password_resets
CREATE TABLE password_resets (
    id         TEXT PRIMARY KEY,
    email      TEXT NOT NULL,
    code       TEXT NOT NULL,
    attempts   BIGINT DEFAULT 0,
    expired_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ
);
CREATE INDEX idx_password_resets_email ON password_resets (email);
```

---

## 6. Catatan Teknis Concurrency & Konsistensi Fisik

1. **Row-Level Locking (`SELECT ... FOR UPDATE`):**
   Pada proses klaim undangan mitra (`MitraInvitationRepository.FindByCodeForUpdate`), baris `mitra_invitations` dikunci menggunakan `FOR UPDATE` di dalam transaksi DB untuk mencegah satu kode undangan diklaim bersamaan oleh dua request.
2. **Proteksi Race Condition Lamaran Aktif:**
   Selain pengecekan aplikasi di dalam transaksi (`ApplicationUseCase.Apply`), PostgreSQL menegakkan integritas melalui *partial unique index* `idx_unique_active_application` (menangkap PostgreSQL error code `23505`).
3. **Update Bersyarat (Optimistic Predicate):**
   - `ApplicationRepository.UpdateStatus` menyertakan `WHERE id = ? AND status = 'pending'` agar keputusan final tidak tertimpa.
   - `JobRepository.UpdateOwned` dan `DeleteOwned` menyertakan `WHERE id = ? AND mitra_id = ?` (ditambah `RETURNING` clause saat update) untuk menjamin isolasi kepemilikan mitra.
4. **Serialisasi JSON pada Kolom `text`:**
   Kolom `jobs.required_skills` dan `jobs.optional_skills` bertipe `text` (bukan `jsonb`) menggunakan GORM `serializer:json`, dan saat update berbasis `map[string]any` di-encode secara manual menggunakan `json.Marshal`.
