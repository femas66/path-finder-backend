# Sequence Diagram — Path Finder Backend

## UC01 — Registrasi Akun Mahasiswa

```mermaid
sequenceDiagram
    autonumber
    actor MHS as Mahasiswa
    participant C as UserController
    participant UC as UserUseCase
    participant R as UserRepository
    participant DB as PostgreSQL

    MHS->>C: POST /api/users/register (name, email, password, confirm_password)
    C->>UC: Register(ctx, request)
    alt Role mitra / input tidak valid / password tidak cocok
        UC-->>C: 400 Bad Request
        C-->>MHS: 400 Pesan validasi
    else Input valid
        UC->>UC: Hash password (bcrypt)
        UC->>R: CountByEmail(tx, email)
        R->>DB: SELECT COUNT(*) FROM users WHERE email = ?
        DB-->>R: total
        R-->>UC: total
        alt Email sudah terdaftar
            UC-->>C: 409 Conflict (email sudah terdaftar)
            C-->>MHS: 409 Email sudah terdaftar
        else Email belum terdaftar
            UC->>R: Create(tx, user)
            R->>DB: INSERT INTO users (role = 'mahasiswa')
            DB-->>R: OK
            R-->>UC: OK
            UC-->>C: UserResponse
            C-->>MHS: 201 Created (Registrasi berhasil)
        end
    end
```

---

## UC02 — Login

```mermaid
sequenceDiagram
    autonumber
    actor USR as Pengguna
    participant C as UserController
    participant UC as UserUseCase
    participant R as UserRepository
    participant DB as PostgreSQL

    USR->>C: POST /api/users/login (email, password)
    C->>UC: Login(ctx, request)
    UC->>R: FindByEmail(db, email)
    R->>DB: SELECT * FROM users WHERE email = ?
    DB-->>R: user / not found
    R-->>UC: user / err
    alt User tidak ditemukan atau hash password tidak cocok
        UC-->>C: 401 Unauthorized (email atau password salah)
        C-->>USR: 401 Email atau password salah
    else Kredensial valid
        UC->>UC: Generate JWT token (user_id, email, role)
        UC-->>C: LoginResponse (token, user)
        C-->>USR: 200 OK (Login berhasil)
    end
```

---

## UC03 — Lupa & Reset Password

```mermaid
sequenceDiagram
    autonumber
    actor USR as Pengguna
    participant C as UserController
    participant UC as UserUseCase
    participant UR as UserRepository
    participant PR as PasswordResetRepository
    participant DB as PostgreSQL
    participant MAIL as MailService (SMTP)

    USR->>C: POST /api/users/forgot-password (email)
    C->>UC: ForgotPassword(ctx, request)
    UC->>UR: FindByEmail(db, email)
    UR->>DB: SELECT * FROM users WHERE email = ?
    DB-->>UR: user / not found
    UR-->>UC: user / err
    alt Email tidak ditemukan
        UC-->>C: 404 Not Found
        C-->>USR: 404 Email tidak ditemukan
    else Email ditemukan
        UC->>PR: FindLatestByEmail(db, email)
        PR->>DB: SELECT * FROM password_resets ORDER BY created_at DESC LIMIT 1
        DB-->>PR: existingReset
        PR-->>UC: existingReset
        alt Cooldown 60 detik masih aktif
            UC-->>C: 429 Too Many Requests
            C-->>USR: 429 Harap tunggu cooldown
        else Diizinkan membuat OTP baru
            UC->>PR: DeleteByEmail(db, email)
            UC->>PR: Create(db, passwordReset 6 digit, 15 menit)
            PR->>DB: INSERT INTO password_resets
            UC--)MAIL: SendEmailAsync(email, kode OTP)
            UC-->>C: ForgotPasswordResponse
            C-->>USR: 200 OK (Kode OTP dikirim)
        end
    end

    USR->>C: POST /api/users/verify-reset-code (email, code)
    C->>UC: VerifyResetCode(ctx, request)
    UC->>PR: FindLatestByEmail(db, email)
    PR->>DB: SELECT * FROM password_resets
    DB-->>PR: reset
    PR-->>UC: reset
    alt OTP tidak ditemukan / kedaluwarsa / salah
        opt Kode salah
            UC->>PR: Increment attempts (hapus jika >= 5)
        end
        UC-->>C: 400 Bad Request
        C-->>USR: 400 Kode verifikasi tidak valid
    else OTP valid
        UC-->>C: VerifyResetCodeResponse (valid = true)
        C-->>USR: 200 OK (Kode valid)
    end

    USR->>C: POST /api/users/reset-password (email, code, password)
    C->>UC: ResetPassword(ctx, request)
    UC->>PR: Validasi ulang OTP (ada, belum expired, cocok)
    UC->>UC: Hash password baru (bcrypt)
    UC->>UR: Update(db, user)
    UR->>DB: UPDATE users SET password = ?
    UC->>PR: DeleteByEmail(db, email)
    PR->>DB: DELETE FROM password_resets WHERE email = ?
    UC-->>C: nil
    C-->>USR: 200 OK (Password berhasil direset)
```

---

## UC04 — Kelola Token Notifikasi FCM

```mermaid
sequenceDiagram
    autonumber
    actor USR as Pengguna
    participant MW as AuthMiddleware
    participant C as UserController
    participant UC as UserUseCase
    participant R as UserRepository
    participant DB as PostgreSQL

    alt Simpan / Perbarui FCM Token
        USR->>MW: PATCH /api/users/fcm-token (Bearer JWT, fcm_token)
        MW->>C: Lolos autentikasi (user_id)
        C->>UC: UpdateFCMToken(ctx, userID, request)
        UC->>R: FindById(db, userID)
        R->>DB: SELECT * FROM users WHERE id = ?
        DB-->>R: user
        R-->>UC: user
        UC->>DB: UPDATE users SET fcm_token = '' WHERE fcm_token = ? AND id <> ?
        UC->>R: Update(db, user.fcm_token = token)
        R->>DB: UPDATE users SET fcm_token = ? WHERE id = ?
        DB-->>R: OK
        UC-->>C: nil
        C-->>USR: 200 OK (FCM token diperbarui)
    else Hapus FCM Token
        USR->>MW: DELETE /api/users/fcm-token (Bearer JWT)
        MW->>C: Lolos autentikasi (user_id)
        C->>UC: DeleteFCMToken(ctx, userID)
        UC->>R: FindById(db, userID)
        R->>DB: SELECT * FROM users WHERE id = ?
        DB-->>R: user
        R-->>UC: user
        UC->>R: Update(db, user.fcm_token = '')
        R->>DB: UPDATE users SET fcm_token = '' WHERE id = ?
        DB-->>R: OK
        UC-->>C: nil
        C-->>USR: 200 OK (FCM token dihapus)
    end
```

---

## UC05 — Lihat Katalog & Detail Lowongan

```mermaid
sequenceDiagram
    autonumber
    actor USR as Pengguna
    participant MW as AuthMiddleware
    participant C as JobController
    participant UC as JobUseCase
    participant R as JobRepository
    participant DB as PostgreSQL

    USR->>MW: GET /api/jobs?search=&category=&status=&page=&size=
    MW->>C: Lolos autentikasi
    C->>UC: List(ctx, request, nil)
    alt Parameter atau kategori tidak valid
        UC-->>C: 400 Bad Request
        C-->>USR: 400 Parameter tidak valid
    else Parameter valid
        UC->>R: List(db, jobs, request, nil)
        R->>DB: SELECT * FROM jobs (+ COUNT total)
        DB-->>R: jobs, total
        R-->>UC: jobs, total
        UC-->>C: []JobResponse, PageMetadata
        C-->>USR: 200 OK (Daftar lowongan & paging)
    end

    opt Melihat detail lowongan
        USR->>MW: GET /api/jobs/:id
        MW->>C: Lolos autentikasi
        C->>UC: Get(ctx, id, nil)
        UC->>R: FindById(db, job, id)
        R->>DB: SELECT * FROM jobs WHERE id = ?
        DB-->>R: job / not found
        R-->>UC: job / err
        alt Lowongan ditemukan
            UC-->>C: JobResponse
            C-->>USR: 200 OK (Detail lowongan)
        else Tidak ditemukan
            UC-->>C: 404 Not Found
            C-->>USR: 404 Lowongan tidak ditemukan
        end
    end
```

---

## UC06 — Kelola Profil Mahasiswa

```mermaid
sequenceDiagram
    autonumber
    actor MHS as Mahasiswa
    participant MW as Auth & MahasiswaMiddleware
    participant C as UserController
    participant UC as UserUseCase
    participant R as UserRepository
    participant DB as PostgreSQL

    MHS->>MW: GET /api/mahasiswa/profile (Bearer JWT)
    MW->>C: Lolos autentikasi & role mahasiswa
    C->>UC: Current(ctx, userID)
    UC->>R: FindById(db, userID)
    R->>DB: SELECT * FROM users WHERE id = ?
    DB-->>R: user
    R-->>UC: user
    UC-->>C: UserResponse
    C-->>MHS: 200 OK (Data profil mahasiswa)

    opt Memperbarui profil mahasiswa
        MHS->>MW: PUT/PATCH /api/mahasiswa/profile (location, profile_picture, cv, portfolio_url)
        MW->>C: Lolos autentikasi & role mahasiswa
        C->>UC: UpdateMahasiswaProfile(ctx, userID, request)
        alt Input tidak valid atau konflik alias field
            UC-->>C: 400 Bad Request
            C-->>MHS: 400 Pesan validasi
        else Input valid
            UC->>R: FindById(db, userID)
            R->>DB: SELECT * FROM users WHERE id = ?
            DB-->>R: user
            R-->>UC: user
            UC->>R: Update(db, user)
            R->>DB: UPDATE users SET location, profile_picture, cv, portfolio_url
            DB-->>R: OK
            R-->>UC: OK
            UC-->>C: UserResponse
            C-->>MHS: 200 OK (Profil diperbarui)
        end
    end
```

---

## UC07 — Kelola Cerita Diri

```mermaid
sequenceDiagram
    autonumber
    actor MHS as Mahasiswa
    participant MW as Auth & MahasiswaMiddleware
    participant C as StoryController
    participant UC as StoryUseCase
    participant R as StoryRepository
    participant DB as PostgreSQL

    alt Lihat cerita diri terbaru
        MHS->>MW: GET /api/stories/me
        MW->>C: Lolos autentikasi & role mahasiswa
        C->>UC: Current(ctx, userID)
        UC->>R: FindLatestByUserID(db, userID)
        R->>DB: SELECT * FROM stories WHERE user_id = ? ORDER BY created_at DESC LIMIT 1
        DB-->>R: story / not found
        R-->>UC: story / err
        alt Cerita ditemukan
            UC-->>C: StoryResponse
            C-->>MHS: 200 OK (Data cerita diri)
        else Belum pernah mengirim cerita
            UC-->>C: 404 Not Found
            C-->>MHS: 404 Cerita belum pernah dikirim
        end
    else Buat cerita diri baru
        MHS->>MW: POST /api/stories (content)
        MW->>C: Lolos autentikasi & role mahasiswa
        C->>UC: Create(ctx, userID, request)
        UC->>UC: Trim, escape HTML & validasi 50-2000 karakter
        alt Tidak valid
            UC-->>C: 400 Bad Request
            C-->>MHS: 400 Cerita minimal 50 & maksimal 2000 karakter
        else Valid
            UC->>R: Create(db, story status = 'pending')
            R->>DB: INSERT INTO stories
            DB-->>R: OK
            UC-->>C: StoryResponse
            C-->>MHS: 201 Created (Cerita tersimpan)
        end
    else Perbarui cerita diri
        MHS->>MW: PUT/PATCH /api/stories/:id (content)
        MW->>C: Lolos autentikasi & role mahasiswa
        C->>UC: Update(ctx, userID, storyID, request)
        UC->>UC: Trim, escape HTML & validasi 50-2000 karakter
        UC->>R: FindByIDAndUserID / FindLatestByUserID
        R->>DB: SELECT * FROM stories WHERE ...
        DB-->>R: story / not found
        alt Tidak valid atau cerita tidak ditemukan
            UC-->>C: 400 / 404 Error
            C-->>MHS: 400 / 404 Pesan kesalahan
        else Ditemukan & valid
            UC->>R: Update(db, story status = 'pending')
            R->>DB: UPDATE stories SET content, word_count, analysis_status
            DB-->>R: OK
            UC-->>C: StoryResponse
            C-->>MHS: 200 OK (Cerita diperbarui)
        end
    end
```

---

## UC08 — Dapatkan Rekomendasi Magang

```mermaid
sequenceDiagram
    autonumber
    actor MHS as Mahasiswa
    participant MW as Auth & MahasiswaMiddleware
    participant C as RecommendationController
    participant UC as RecommendationUseCase
    participant SR as StoryRepository
    participant JR as JobRepository
    participant DB as PostgreSQL
    participant ML as MLService

    MHS->>MW: POST /api/recommendations (consent_at)
    MW->>C: Lolos autentikasi & role mahasiswa
    C->>UC: Recommend(ctx, studentID, request)
    alt Format consent_at bukan RFC3339
        UC-->>C: 400 Bad Request
        C-->>MHS: 400 consent_at must be RFC3339
    else Format consent_at valid
        UC->>SR: FindLatestByUserID(db, studentID)
        SR->>DB: SELECT * FROM stories WHERE user_id = ? ORDER BY created_at DESC LIMIT 1
        DB-->>SR: story / not found
        SR-->>UC: story / err
        alt Cerita diri belum ada
            UC-->>C: 404 Not Found
            C-->>MHS: 404 Story not found
        else Cerita diri ditemukan
            UC->>JR: FindActive(db, jobs)
            JR->>DB: SELECT * FROM jobs WHERE status = 'aktif'
            DB-->>JR: activeJobs
            JR-->>UC: activeJobs
            UC->>UC: Validasi kontrak katalog ML (maks 200 lowongan)
            alt Katalog tidak kompatibel dengan kontrak ML
                UC-->>C: 422 Unprocessable Entity
                C-->>MHS: 422 Catalog incompatible with ML contract
            else Katalog valid
                UC->>ML: Recommend(ctx, candidate narrative + catalog jobs)
                ML-->>UC: RecommendationResponse (ranked jobs)
                UC-->>C: RecommendationResponse
                C-->>MHS: 200 OK (Daftar rekomendasi magang)
            end
        end
    end
```

---

## UC09 — Lamar Lowongan Magang

```mermaid
sequenceDiagram
    autonumber
    actor MHS as Mahasiswa
    participant MW as Auth & MahasiswaMiddleware
    participant C as ApplicationController
    participant UC as ApplicationUseCase
    participant UR as UserRepository
    participant JR as JobRepository
    participant AR as ApplicationRepository
    participant DB as PostgreSQL

    MHS->>MW: POST /api/jobs/:id/apply
    MW->>C: Lolos autentikasi & role mahasiswa
    C->>UC: Apply(ctx, mahasiswaID, request)
    UC->>UR: FindById(db, mahasiswaID)
    UR->>DB: SELECT * FROM users WHERE id = ?
    DB-->>UR: user
    UR-->>UC: user
    alt Profil belum lengkap (foto profil / CV / portofolio kosong)
        UC-->>C: 400 Bad Request
        C-->>MHS: 400 Profil belum lengkap
    else Profil lengkap
        UC->>JR: FindById(db, jobID)
        JR->>DB: SELECT * FROM jobs WHERE id = ?
        DB-->>JR: job / not found
        JR-->>UC: job / err
        alt Lowongan tidak ditemukan atau bukan milik mitra
            UC-->>C: 404 / 400 Error
            C-->>MHS: 404 / 400 Lowongan tidak dapat dilamar langsung
        else Lowongan valid milik mitra
            UC->>AR: FindActiveByMahasiswaID(tx, mahasiswaID)
            AR->>DB: SELECT * FROM applications WHERE mahasiswa_id = ? AND status IN ('pending','accepted')
            DB-->>AR: activeApp / not found
            AR-->>UC: activeApp / err
            alt Masih memiliki lamaran pending atau accepted
                UC-->>C: 400 Bad Request
                C-->>MHS: 400 Sudah memiliki lamaran aktif / diterima
            else Tidak ada lamaran aktif
                UC->>AR: Create(tx, application status = 'pending')
                AR->>DB: INSERT INTO applications (COMMIT)
                DB-->>AR: OK
                AR-->>UC: OK
                UC-->>C: ApplicationResponse
                C-->>MHS: 201 Created (Lamaran berhasil diajukan)
            end
        end
    end
```

---

## UC10 — Lihat Riwayat & Status Lamaran

```mermaid
sequenceDiagram
    autonumber
    actor MHS as Mahasiswa
    participant MW as Auth & MahasiswaMiddleware
    participant C as ApplicationController
    participant UC as ApplicationUseCase
    participant AR as ApplicationRepository
    participant DB as PostgreSQL

    MHS->>MW: GET /api/mahasiswa/applications
    MW->>C: Lolos autentikasi & role mahasiswa
    C->>UC: ListByMahasiswa(ctx, mahasiswaID)
    UC->>AR: ListByMahasiswaID(db, apps, mahasiswaID)
    AR->>DB: SELECT * FROM applications JOIN jobs WHERE mahasiswa_id = ?
    DB-->>AR: applications
    AR-->>UC: applications
    UC-->>C: []ApplicationResponse
    C-->>MHS: 200 OK (Daftar riwayat & status lamaran)
```

---

## UC11 — Verifikasi Kode Undangan Mitra

```mermaid
sequenceDiagram
    autonumber
    actor MTR as Calon Mitra
    participant RL as RateLimiter
    participant C as MitraInvitationController
    participant UC as MitraInvitationUseCase
    participant IR as MitraInvitationRepository
    participant DB as PostgreSQL

    MTR->>RL: POST /api/mitra/invitations/verify (code)
    RL->>C: Lolos batas 10 req/menit
    C->>UC: Verify(ctx, request)
    UC->>IR: FindByCode(db, code)
    IR->>DB: SELECT * FROM mitra_invitations WHERE code = ?
    DB-->>IR: invitation / not found
    IR-->>UC: invitation / err
    alt Kode tidak ditemukan atau status efektif bukan 'active'
        UC-->>C: 400 Bad Request
        C-->>MTR: 400 Kode tidak valid / digunakan / dibatalkan / kedaluwarsa
    else Kode aktif & valid
        UC-->>C: VerifyMitraInvitationResponse (valid = true, note, expired_at)
        C-->>MTR: 200 OK (Kode undangan valid)
    end
```

---

## UC12 — Klaim Kode Undangan Mitra

```mermaid
sequenceDiagram
    autonumber
    actor MTR as Calon Mitra
    participant RL as RateLimiter
    participant C as MitraInvitationController
    participant UC as MitraInvitationUseCase
    participant IR as MitraInvitationRepository
    participant UR as UserRepository
    participant DB as PostgreSQL

    MTR->>RL: POST /api/mitra/invitations/claim (code, email, password)
    RL->>C: Lolos batas 10 req/menit
    C->>UC: Claim(ctx, request)
    UC->>UC: Validasi input & hash password (bcrypt)
    UC->>IR: FindByCodeForUpdate(tx, code)
    IR->>DB: SELECT * FROM mitra_invitations WHERE code = ? FOR UPDATE
    DB-->>IR: invitation / not found
    IR-->>UC: invitation / err
    alt Kode tidak ditemukan atau tidak berstatus 'active'
        UC-->>C: 400 Bad Request (ROLLBACK)
        C-->>MTR: 400 Kode undangan tidak dapat digunakan
    else Kode aktif
        UC->>UR: CountByEmail(tx, email)
        UR->>DB: SELECT COUNT(*) FROM users WHERE email = ?
        DB-->>UR: total
        UR-->>UC: total
        alt Email sudah terdaftar
            UC-->>C: 409 Conflict (ROLLBACK)
            C-->>MTR: 409 Email sudah terdaftar
        else Email tersedia
            UC->>UR: Create(tx, user role = 'mitra', is_profile_completed = false)
            UR->>DB: INSERT INTO users
            UC->>IR: MarkUsed(tx, invID, userID, now)
            IR->>DB: UPDATE mitra_invitations SET status = 'used', used_by = ? (COMMIT)
            UC->>UC: Generate JWT token
            UC-->>C: ClaimMitraInvitationResponse (token, user, next_step = 'onboarding_profile')
            C-->>MTR: 201 Created (Akun mitra dibuat)
        end
    end
```

---

## UC13 — Onboarding & Kelola Profil Mitra

```mermaid
sequenceDiagram
    autonumber
    actor MTR as Mitra
    participant MW as Auth & MitraMiddleware
    participant C as UserController
    participant UC as UserUseCase
    participant UR as UserRepository
    participant DB as PostgreSQL

    alt Onboarding Profil Awal
        MTR->>MW: PUT/PATCH /api/mitra/profile/onboarding (name, address, industry, ...)
        MW->>C: Lolos autentikasi & role mitra
        C->>UC: OnboardingMitraProfile(ctx, userID, request)
        UC->>UC: Validasi field wajib inti, panjang karakter & konflik alias
        alt Tidak valid
            UC-->>C: 400 Bad Request
            C-->>MTR: 400 Pesan validasi
        else Valid
            UC->>UR: FindById(db, userID)
            UR->>DB: SELECT * FROM users WHERE id = ?
            DB-->>UR: user
            UC->>UC: Sinkronisasi location dari address & set is_profile_completed = true
            UC->>UR: Update(db, user)
            UR->>DB: UPDATE users SET profile fields, is_profile_completed = true
            DB-->>UR: OK
            UC-->>C: UserResponse
            C-->>MTR: 200 OK (Onboarding profil selesai)
        end
    else Perbarui Profil Mitra
        MTR->>MW: PUT/PATCH /api/mitra/profile (field opsional)
        MW->>C: Lolos autentikasi & role mitra
        C->>UC: UpdateMitraProfile(ctx, userID, request)
        UC->>UC: Validasi field & konflik alias
        UC->>UR: FindById(db, userID)
        UR->>DB: SELECT * FROM users WHERE id = ?
        DB-->>UR: user
        UC->>UR: Update(db, user)
        UR->>DB: UPDATE users SET profile fields
        DB-->>UR: OK
        UC-->>C: UserResponse
        C-->>MTR: 200 OK (Profil mitra diperbarui)
    end
```

---

## UC14 — Kelola Lowongan Magang

```mermaid
sequenceDiagram
    autonumber
    actor MTR as Mitra
    participant MW as Auth & MitraMiddleware
    participant C as JobController
    participant UC as JobUseCase
    participant JR as JobRepository
    participant DB as PostgreSQL

    alt Lihat Daftar / Detail Lowongan Sendiri
        MTR->>MW: GET /api/mitra/jobs atau /api/mitra/jobs/:id
        MW->>C: Lolos autentikasi & role mitra
        C->>UC: List / Get (mitraID)
        UC->>JR: List / FindOwned(db, mitraID)
        JR->>DB: SELECT * FROM jobs WHERE mitra_id = ?
        DB-->>JR: jobs
        UC-->>C: JobResponse / []JobResponse
        C-->>MTR: 200 OK
    else Tambah Lowongan Baru
        MTR->>MW: POST /api/mitra/jobs (title, category, description, ...)
        MW->>C: Lolos autentikasi & role mitra
        C->>UC: Create(ctx, mitraID, request)
        UC->>UC: Validasi field, kategori, URL & normalisasi skill
        alt Tidak valid
            UC-->>C: 400 Bad Request
            C-->>MTR: 400 Pesan validasi
        else Valid
            UC->>JR: Create(db, job source = 'mitra')
            JR->>DB: INSERT INTO jobs
            DB-->>JR: OK
            UC-->>C: JobResponse
            C-->>MTR: 201 Created (Lowongan ditambahkan)
        end
    else Ubah Lowongan
        MTR->>MW: PUT/PATCH /api/mitra/jobs/:id (field perubahan / status)
        MW->>C: Lolos autentikasi & role mitra
        C->>UC: Update(ctx, id, mitraID, request)
        UC->>JR: FindOwned(db, id, mitraID)
        JR->>DB: SELECT * FROM jobs WHERE id = ? AND mitra_id = ?
        DB-->>JR: job / not found
        alt Tidak valid atau tidak ditemukan
            UC-->>C: 400 / 404 Error
            C-->>MTR: 400 / 404 Pesan kesalahan
        else Ditemukan & valid
            UC->>JR: UpdateOwned(db, id, mitraID, updates)
            JR->>DB: UPDATE jobs SET ... WHERE id = ? AND mitra_id = ?
            DB-->>JR: OK
            UC-->>C: JobResponse
            C-->>MTR: 200 OK (Lowongan diperbarui)
        end
    else Hapus Lowongan
        MTR->>MW: DELETE /api/mitra/jobs/:id
        MW->>C: Lolos autentikasi & role mitra
        C->>UC: Delete(ctx, id, mitraID)
        UC->>JR: FindOwned(db, id, mitraID)
        UC->>JR: CountActiveApplications(db, id)
        JR->>DB: SELECT COUNT(*) FROM applications WHERE job_id = ? AND status IN ('pending','accepted')
        DB-->>JR: count
        alt Masih ada pelamar aktif / diterima (count > 0)
            UC-->>C: 400 Bad Request
            C-->>MTR: 400 Lowongan tidak dapat dihapus
        else Tidak ada pelamar aktif (count = 0)
            UC->>JR: DeleteOwned(db, id, mitraID)
            JR->>DB: DELETE FROM jobs WHERE id = ? AND mitra_id = ?
            DB-->>JR: OK
            UC-->>C: nil
            C-->>MTR: 200 OK (Lowongan dihapus)
        end
    end
```

---

## UC15 — Lihat Daftar Pelamar

```mermaid
sequenceDiagram
    autonumber
    actor MTR as Mitra
    participant MW as Auth & MitraMiddleware
    participant C as ApplicationController
    participant UC as ApplicationUseCase
    participant AR as ApplicationRepository
    participant DB as PostgreSQL

    MTR->>MW: GET /api/mitra/applications?job_id=&page=&size=
    MW->>C: Lolos autentikasi & role mitra
    C->>UC: ListByMitra(ctx, mitraID, jobID, page, size)
    UC->>AR: ListByMitraID(db, apps, mitraID, jobID, page, size)
    AR->>DB: SELECT applications JOIN jobs JOIN users WHERE jobs.mitra_id = ?
    DB-->>AR: applications, paging
    AR-->>UC: applications, paging
    UC-->>C: []ApplicationResponse, PageMetadata
    C-->>MTR: 200 OK (Daftar pelamar & metadata halaman)
```

---

## UC16 — Keputusan Seleksi Lamaran

```mermaid
sequenceDiagram
    autonumber
    actor MTR as Mitra
    participant MW as Auth & MitraMiddleware
    participant C as ApplicationController
    participant UC as ApplicationUseCase
    participant AR as ApplicationRepository
    participant DB as PostgreSQL
    participant FCM as FCMService

    MTR->>MW: PATCH/PUT /api/mitra/applications/:id/status (status = 'accepted' / 'rejected')
    MW->>C: Lolos autentikasi & role mitra
    C->>UC: UpdateStatus(ctx, mitraID, applicationID, request)
    alt Status bukan 'accepted' atau 'rejected'
        UC-->>C: 400 Bad Request
        C-->>MTR: 400 Status lamaran tidak valid
    else Status valid
        UC->>AR: FindByIDWithRelations(db, applicationID)
        AR->>DB: SELECT application JOIN job JOIN mahasiswa WHERE id = ?
        DB-->>AR: app / not found
        AR-->>UC: app / err
        alt Tidak ditemukan / bukan milik mitra / status bukan 'pending'
            UC-->>C: 404 / 403 / 400 Error
            C-->>MTR: 404 / 403 / 400 Pesan kesalahan
        else Valid & masih 'pending'
            UC->>AR: UpdateStatus(db, applicationID, status)
            AR->>DB: UPDATE applications SET status = ? WHERE id = ? AND status = 'pending'
            DB-->>AR: OK
            AR-->>UC: OK
            opt Mahasiswa memiliki FCM token
                UC--)FCM: SendToToken(ctx, fcmToken, NotificationPayload) secara asinkron
            end
            UC-->>C: ApplicationResponse
            C-->>MTR: 200 OK (Status lamaran diperbarui)
        end
    end
```

---

## UC17 — Lihat Dashboard & Statistik Sistem

```mermaid
sequenceDiagram
    autonumber
    actor ADM as Admin
    participant MW as Auth & AdminMiddleware
    participant C as AdminStatisticsController
    participant UC as AdminStatisticsUseCase
    participant SR as AdminStatisticsRepository
    participant DB as PostgreSQL

    ADM->>MW: GET /api/admin/statistics?months=6
    MW->>C: Lolos autentikasi & role admin
    C->>UC: GetStatistics(ctx, months)
    alt Parameter months di luar rentang 1-24
        UC-->>C: 400 Bad Request
        C-->>ADM: 400 months harus antara 1 sampai 24
    else Parameter valid
        UC->>SR: GetSummary(ctx, db, now)
        SR->>DB: Agregasi jumlah user, lowongan, lamaran, cerita & undangan
        DB-->>SR: summary
        UC->>SR: GetJobCategories(ctx, db)
        SR->>DB: Agregasi kategori lowongan
        DB-->>SR: jobCategories
        UC->>SR: GetTopCompanies(ctx, db)
        SR->>DB: Agregasi perusahaan teratas
        DB-->>SR: topCompanies
        UC->>SR: GetMonthlyTrendMap(ctx, db, startMonth)
        SR->>DB: Agregasi tren bulanan (WIB)
        DB-->>SR: trendMap
        UC->>UC: Hitung rasio penyerapan magang & acceptance rate
        UC-->>C: AdminStatisticsResponse
        C-->>ADM: 200 OK (Data statistik sistem)
    end
```

---

## UC18 — Kelola Data Mahasiswa

```mermaid
sequenceDiagram
    autonumber
    actor ADM as Admin
    participant MW as Auth & AdminMiddleware
    participant C as AdminMahasiswaController
    participant UC as MahasiswaUseCase
    participant UR as UserRepository
    participant DB as PostgreSQL

    alt Cari / Lihat Detail Mahasiswa
        ADM->>MW: GET /api/admin/mahasiswa atau /api/admin/mahasiswa/:id
        MW->>C: Lolos autentikasi & role admin
        C->>UC: Search / Get
        UC->>UR: FindAllMahasiswa / FindMahasiswaByID
        UR->>DB: SELECT * FROM users WHERE role = 'mahasiswa'
        DB-->>UR: users / user
        UC-->>C: MahasiswaResponse / []MahasiswaResponse
        C-->>ADM: 200 OK
    else Tambah Mahasiswa
        ADM->>MW: POST /api/admin/mahasiswa (nim, name, email, ...)
        MW->>C: Lolos autentikasi & role admin
        C->>UC: Create(ctx, request)
        UC->>UR: CountByEmail & CountByNIM
        UR->>DB: SELECT COUNT(*) FROM users WHERE email = ? / nim = ?
        DB-->>UR: count
        alt Email atau NIM sudah terdaftar
            UC-->>C: 409 Conflict
            C-->>ADM: 409 Email atau NIM sudah terdaftar
        else Email & NIM unik
            UC->>UC: Hash NIM sebagai password default (bcrypt)
            UC->>UR: Create(db, user role = 'mahasiswa')
            UR->>DB: INSERT INTO users
            DB-->>UR: OK
            UC-->>C: MahasiswaResponse
            C-->>ADM: 201 Created (Mahasiswa ditambahkan)
        end
    else Ubah Data Mahasiswa
        ADM->>MW: PUT/PATCH /api/admin/mahasiswa/:id
        MW->>C: Lolos autentikasi & role admin
        C->>UC: Update(ctx, id, request)
        UC->>UR: FindMahasiswaByID & cek keunikan email/NIM baru
        UR->>DB: SELECT & UPDATE users WHERE id = ?
        DB-->>UR: OK / conflict / not found
        alt Berhasil
            UC-->>C: MahasiswaResponse
            C-->>ADM: 200 OK (Data mahasiswa diperbarui)
        else Gagal
            UC-->>C: 400 / 404 / 409 Error
            C-->>ADM: 400 / 404 / 409 Pesan kesalahan
        end
    else Hapus Data Mahasiswa
        ADM->>MW: DELETE /api/admin/mahasiswa/:id
        MW->>C: Lolos autentikasi & role admin
        C->>UC: Delete(ctx, id)
        UC->>UR: FindMahasiswaByID(db, id)
        alt Tidak ditemukan
            UC-->>C: 404 Not Found
            C-->>ADM: 404 Data mahasiswa tidak ditemukan
        else Ditemukan
            UC->>UR: Delete(db, user)
            UR->>DB: DELETE FROM users WHERE id = ?
            DB-->>UR: OK
            UC-->>C: nil
            C-->>ADM: 200 OK (Data mahasiswa dihapus)
        end
    end
```

---

## UC19 — Kelola Kode Undangan Mitra

```mermaid
sequenceDiagram
    autonumber
    actor ADM as Admin
    participant MW as Auth & AdminMiddleware
    participant C as MitraInvitationController
    participant UC as MitraInvitationUseCase
    participant IR as MitraInvitationRepository
    participant DB as PostgreSQL

    alt Buat Kode Undangan Mitra
        ADM->>MW: POST /api/admin/mitra-invitations (note, expires_in_days)
        MW->>C: Lolos autentikasi & role admin
        C->>UC: Create(ctx, adminID, request)
        UC->>UC: Validasi & generate kode acak 6 digit unik (maks 10 percobaan)
        UC->>IR: Create(db, invitation status = 'active')
        IR->>DB: INSERT INTO mitra_invitations
        DB-->>IR: OK
        UC-->>C: MitraInvitationResponse
        C-->>ADM: 201 Created (Kode undangan diterbitkan)
    else Lihat Daftar Kode Undangan
        ADM->>MW: GET /api/admin/mitra-invitations?status=&search=&page=&size=
        MW->>C: Lolos autentikasi & role admin
        C->>UC: List(ctx, request)
        UC->>IR: List(db, invitations, request, now)
        IR->>DB: SELECT * FROM mitra_invitations (+ COUNT)
        DB-->>IR: invitations, total
        UC-->>C: []MitraInvitationResponse, PageMetadata
        C-->>ADM: 200 OK (Daftar kode undangan)
    else Batalkan (Revoke) Kode Undangan
        ADM->>MW: PATCH /api/admin/mitra-invitations/:id/revoke
        MW->>C: Lolos autentikasi & role admin
        C->>UC: Revoke(ctx, id)
        UC->>IR: FindByID(db, id)
        IR->>DB: SELECT * FROM mitra_invitations WHERE id = ?
        DB-->>IR: invitation / not found
        alt Tidak ditemukan atau status bukan 'active'
            UC-->>C: 404 / 400 Error
            C-->>ADM: 404 / 400 Kode tidak dapat dibatalkan
        else Masih berstatus 'active'
            UC->>IR: Revoke(db, id, now)
            IR->>DB: UPDATE mitra_invitations SET status = 'revoked' WHERE id = ?
            DB-->>IR: OK
            UC-->>C: MitraInvitationResponse
            C-->>ADM: 200 OK (Kode undangan dibatalkan)
        end
    end
```
