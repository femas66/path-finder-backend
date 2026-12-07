# Spesifikasi Desain: Statistik Admin, Kode Undangan Mitra 6 Digit, & Onboarding Profil Awal

**Tanggal**: 2026-12-07  
**Status**: Menunggu Tinjauan (Pending Review)  
**Target Sub-proyek**: `path-finder-backend` (Golang Fiber + PostgreSQL + GORM)

---

## 1. Latar Belakang & Tujuan

Website admin membutuhkan halaman statistik untuk memantau aktivitas mahasiswa, mitra, lowongan, lamaran, dan keterserapan magang. Selain itu, alur pendaftaran akun `mitra` diubah agar lebih terkontrol:

1. **Undangan Eksklusif 6 Digit Sekali Pakai**: Admin membuat kode undangan 6 digit angka (`000000`–`999999`). Registrasi publik (`/api/auth/register` dan `/api/users/register`) dibatasi hanya untuk role `mahasiswa`.
2. **Validasi & Klaim Kode Undangan**: Calon mitra mengecek validitas kode undangan 6 digit, lalu mengklaim kode tersebut dengan mengisi email dan password. Setelah diklaim, kode langsung hangus (`used`) secara atomik sehingga tidak dapat digunakan ulang, dan backend langsung mengembalikan JWT token.
3. **Sesi Update Profil Awal Mitra**: Setelah klaim kode berhasil (atau jika mitra login kembali sebelum profil awal selesai), mitra diarahkan ke sesi pengisian profil perusahaan awal (nama perusahaan, alamat, bidang industri, deskripsi, kontak, website, logo) sebelum flag `is_profile_completed` menjadi `true`.
4. **Statistik Dashboard Admin**: Admin mendapatkan data ringkasan KPI, distribusi kategori lowongan dan status lamaran, daftar mitra teraktif, serta tren bulanan untuk ditampilkan di website role `admin`.

---

## 2. Model Data & Perubahan Skema Database

### 2.1 Entitas Baru: `MitraInvitation`
File: `internal/entity/mitra_invitation_entity.go`  
Tabel: `mitra_invitations`

```go
package entity

import "time"

const (
	InvitationStatusActive  = "active"
	InvitationStatusUsed    = "used"
	InvitationStatusRevoked = "revoked"
	InvitationStatusExpired = "expired"
)

type MitraInvitation struct {
	ID        string     `gorm:"column:id;primaryKey"`
	Code      string     `gorm:"column:code;type:varchar(6);uniqueIndex;not null"`
	Note      string     `gorm:"column:note;type:varchar(255)"`
	Status    string     `gorm:"column:status;type:varchar(20);not null;default:'active';index"`
	CreatedBy *string    `gorm:"column:created_by;index"`
	Creator   *User      `gorm:"foreignKey:CreatedBy;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`
	UsedBy    *string    `gorm:"column:used_by;index"`
	UsedUser  *User      `gorm:"foreignKey:UsedBy;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`
	ExpiredAt time.Time  `gorm:"column:expired_at;not null;index"`
	UsedAt    *time.Time `gorm:"column:used_at"`
	CreatedAt time.Time  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time  `gorm:"column:updated_at;autoCreateTime;autoUpdateTime"`
}

func (m *MitraInvitation) TableName() string {
	return "mitra_invitations"
}

func (m *MitraInvitation) EffectiveStatus(now time.Time) string {
	if m.Status == InvitationStatusActive && now.After(m.ExpiredAt) {
		return InvitationStatusExpired
	}
	return m.Status
}
```

**Catatan desain kode:**
- `Code` memakai `uniqueIndex` global pada tabel `mitra_invitations` agar setiap kode 6 digit merujuk ke tepat satu catatan undangan. Ini memungkinkan backend memberikan umpan balik yang akurat saat validasi (`sudah digunakan`, `dibatalkan`, atau `kedaluwarsa`).
- Pembuatan kode memakai `crypto/rand` (6 digit numerik, mempertahankan nol di depan seperti `048291`) dengan mekanisme retry hingga 10 kali jika terjadi tabrakan indeks unik.

### 2.2 Perluasan Entitas `User`
File: `internal/entity/user_entity.go`  
Tabel: `users`

Tambahan kolom (semua aman untuk `AutoMigrate` terhadap baris pengguna yang sudah ada):
- `Address string` (`gorm:"column:address;type:text"`)
- `Industry string` (`gorm:"column:industry;type:varchar(150)"`)
- `Description string` (`gorm:"column:description;type:text"`)
- `Phone string` (`gorm:"column:phone;type:varchar(30)"`)
- `Website string` (`gorm:"column:website;type:varchar(255)"`)
- `IsProfileCompleted bool` (`gorm:"column:is_profile_completed;not null;default:false"`)

**Sinkronisasi `Location` dan `Address`:**
- Saat profil mitra diperbarui melalui onboarding atau update profil, jika `address` diisi dan `location` tidak dikirim eksplisit, `user.Location` diset mengikuti `address` (atau dipertahankan bila sudah terisi dan `location` dikirim eksplisit) sehingga aplikasi mobile yang masih membaca `location` tetap menampilkan lokasi perusahaan dengan benar.

---

## 3. Model DTO, Validasi, & Converter

### 3.1 Pembaruan `UserResponse`, `RegisterUserRequest`, & Profil Mitra
File: `internal/model/user_model.go` dan `internal/model/converter/user_converter.go`

1. **`RegisterUserRequest`**:
   - Ubah tag validasi `Role` menjadi `validate:"omitempty,oneof=mahasiswa"`.
   - Di `UserUseCase.Register`, bila `request.Role == entity.RoleMitra`, kembalikan `400 Bad Request` dengan pesan `"pendaftaran mitra hanya dapat dilakukan menggunakan kode undangan"`.

2. **`UserResponse`**:
   Tambahkan field berikut:
   ```go
   Address            string `json:"address,omitempty"`
   Industry           string `json:"industry,omitempty"`
   Description        string `json:"description,omitempty"`
   Phone              string `json:"phone,omitempty"`
   Website            string `json:"website,omitempty"`
   IsProfileCompleted bool   `json:"is_profile_completed"`
   ```
   `is_profile_completed` sengaja tidak memakai `omitempty` agar klien web/mobile selalu menerima nilai boolean eksplisit pada respons login, `/api/auth/me`, klaim undangan, dan update profil.

3. **`OnboardingMitraProfileRequest`** (untuk `PUT/PATCH /api/mitra/profile/onboarding`):
   Mendukung alias bahasa Indonesia dan Inggris seperti pola `UpdateMitraProfileRequest` (jika kedua alias dikirim bersamaan dengan nilai berbeda, ditolak dengan `400 Bad Request`):
   - **Wajib terisi setelah resolusi alias:**
     - `Name` / `NamaMitra` / `NamaPerusahaan` (`min=2,max=150`)
     - `Address` / `Alamat` (`min=5,max=500`)
     - `Industry` / `BidangIndustri` (`min=2,max=150`)
   - **Opsional:**
     - `Description` / `Deskripsi` (`omitempty,max=2000`)
     - `Phone` / `NoTelepon` (`omitempty,min=6,max=30`)
     - `Website` (`omitempty,http_url,max=255`)
     - `ProfilePicture` / `FotoProfile` (`omitempty,http_url,max=500`)
     - `Location` / `Lokasi` (`omitempty,max=255`)

4. **`UpdateMitraProfileRequest`** (untuk `PUT/PATCH /api/mitra/profile` & `/api/perusahaan/profile`):
   - Diperluas secara aditif dengan field opsional `Address`/`Alamat`, `Industry`/`BidangIndustri`, `Description`/`Deskripsi`, `Phone`/`NoTelepon`, dan `Website` sehingga pembaruan parsial lama tetap kompatibel 100%.

### 3.2 Model Undangan Mitra
File: `internal/model/mitra_invitation_model.go` & `internal/model/converter/mitra_invitation_converter.go`

- **`CreateMitraInvitationRequest`**:
  - `Note string` (`json:"note" validate:"omitempty,max=255"`)
  - `ExpiresInDays int` (`json:"expires_in_days" validate:"omitempty,min=1,max=365"`) — default `7` jika `0`.
- **`ListMitraInvitationRequest`**:
  - `Page int`, `Size int`, `Status string` (`validate:"omitempty,oneof=active used revoked expired"`), `Search string` (`validate:"omitempty,max=100"`).
- **`MitraInvitationResponse`**:
  - `ID`, `Code`, `Note` (`omitempty`), `Status` (memakai `EffectiveStatus(time.Now())`), `CreatedBy` (`omitempty`), `UsedBy` (`omitempty`), `ExpiredAt`, `UsedAt` (`omitempty`), `CreatedAt`, `UpdatedAt`.
- **`VerifyMitraInvitationRequest`**:
  - `Code string` (`json:"code" validate:"required,len=6,numeric"`).
- **`VerifyMitraInvitationResponse`**:
  - `Valid bool` (`json:"valid"`), `Code string` (`json:"code"`), `Note string` (`json:"note,omitempty"`), `ExpiredAt time.Time` (`json:"expired_at"`).
- **`ClaimMitraInvitationRequest`**:
  - `Code string` (`json:"code" validate:"required,len=6,numeric"`)
  - `Email string` (`json:"email" validate:"required,email,max=100"`)
  - `Password string` (`json:"password" validate:"required,min=6,max=100"`)
  - `ConfirmPassword string` (`json:"confirm_password" validate:"required,eqfield=Password"`)
- **`ClaimMitraInvitationResponse`**:
  - `Token string` (`json:"token"`)
  - `User UserResponse` (`json:"user"`)
  - `NextStep string` (`json:"next_step"`) — bernilai `"onboarding_profile"`.

### 3.3 Model Statistik Admin
File: `internal/model/admin_statistics_model.go`

```go
type AdminStatisticsSummary struct {
	TotalMahasiswa              int64   `json:"total_mahasiswa"`
	TotalMitra                  int64   `json:"total_mitra"`
	TotalAdmin                  int64   `json:"total_admin"`
	TotalJobs                   int64   `json:"total_jobs"`
	ActiveJobs                  int64   `json:"active_jobs"`
	ClosedJobs                  int64   `json:"closed_jobs"`
	TotalApplications           int64   `json:"total_applications"`
	PendingApplications         int64   `json:"pending_applications"`
	AcceptedApplications        int64   `json:"accepted_applications"`
	RejectedApplications        int64   `json:"rejected_applications"`
	MahasiswaWithStory          int64   `json:"mahasiswa_with_story"`
	MahasiswaWithoutStory       int64   `json:"mahasiswa_without_story"`
	MahasiswaAcceptedInternship int64   `json:"mahasiswa_accepted_internship"`
	InternshipAbsorptionRate    float64 `json:"internship_absorption_rate"`
	TotalInvitations            int64   `json:"total_invitations"`
	ActiveInvitations           int64   `json:"active_invitations"`
	UsedInvitations             int64   `json:"used_invitations"`
	RevokedInvitations          int64   `json:"revoked_invitations"`
	ExpiredInvitations          int64   `json:"expired_invitations"`
}

type JobCategoryStat struct {
	Category string `json:"category"`
	Total    int64  `json:"total"`
	Active   int64  `json:"active"`
	Closed   int64  `json:"closed"`
}

type ApplicationStatusStat struct {
	Pending        int64   `json:"pending"`
	Accepted       int64   `json:"accepted"`
	Rejected       int64   `json:"rejected"`
	AcceptanceRate float64 `json:"acceptance_rate"`
}

type TopCompanyStat struct {
	MitraID              string `json:"mitra_id"`
	CompanyName          string `json:"company_name"`
	TotalJobs            int64  `json:"total_jobs"`
	TotalApplications    int64  `json:"total_applications"`
	AcceptedApplications int64  `json:"accepted_applications"`
}

type MonthlyTrendStat struct {
	Month                string `json:"month"`
	NewMahasiswa         int64  `json:"new_mahasiswa"`
	NewMitra             int64  `json:"new_mitra"`
	NewJobs              int64  `json:"new_jobs"`
	NewApplications      int64  `json:"new_applications"`
	AcceptedApplications int64  `json:"accepted_applications"`
}

type AdminStatisticsResponse struct {
	Months              int                    `json:"months"`
	Summary             AdminStatisticsSummary `json:"summary"`
	JobCategories       []JobCategoryStat      `json:"job_categories"`
	ApplicationStatuses ApplicationStatusStat  `json:"application_statuses"`
	TopCompanies        []TopCompanyStat       `json:"top_companies"`
	MonthlyTrends       []MonthlyTrendStat     `json:"monthly_trends"`
}
```

---

## 4. Spesifikasi Endpoint & Aturan Bisnis

Semua respons mengikuti amplop standar `model.WebResponse[T]`.

### 4.1 Admin — Kelola Kode Undangan (`AuthMiddleware` + `AdminMiddleware`)

1. **`POST /api/admin/mitra-invitations`** (`201 Created`)
   - Membuat kode undangan 6 digit angka baru dengan `status = "active"` dan `expired_at = now + expires_in_days * 24h` (default 7 hari).
   - Validasi input gagal -> `400 Bad Request`.
2. **`GET /api/admin/mitra-invitations`** (`200 OK`)
   - Query opsional: `page` (default `1`), `size` (default `10`, maks `100`), `status` (`active|used|revoked|expired`), `search` (mencocokkan `code` atau `note`).
   - Query `status=active` hanya mengembalikan kode `status = 'active'` yang `expired_at > NOW()`; query `status=expired` mengembalikan kode `status = 'active'` yang `expired_at <= NOW()`.
   - Mengembalikan list `MitraInvitationResponse` + `Paging`.
3. **`PATCH /api/admin/mitra-invitations/:id/revoke`** (`200 OK`)
   - Mencari undangan berdasarkan `:id` (`404 Not Found` bila tidak ada).
   - Hanya undangan berstatus efektif `active` yang dapat dicabut menjadi `revoked`, dan mengembalikan `MitraInvitationResponse` terbaru (`status: "revoked"`).
   - Bila sudah `used`, `revoked`, atau `expired`, ditolak dengan `400 Bad Request` dan pesan spesifik.

### 4.2 Guest / Calon Mitra — Verifikasi & Klaim Kode (`RateLimiter` 10 req/menit per IP)

1. **`POST /api/mitra/invitations/verify`** (`200 OK`)
   - Menormalisasi `code` dengan `strings.TrimSpace` lalu memvalidasi bahwa `code` tepat 6 digit angka (`400 Bad Request` jika format tidak sesuai).
   - Cari undangan berdasarkan `code`:
     - Tidak ditemukan -> `400 Bad Request`: `"Kode undangan tidak ditemukan atau tidak valid"`
     - `status == "used"` -> `400 Bad Request`: `"Kode undangan sudah digunakan"`
     - `status == "revoked"` -> `400 Bad Request`: `"Kode undangan telah dibatalkan oleh admin"`
     - `now.After(expired_at)` -> `400 Bad Request`: `"Kode undangan telah kedaluwarsa"`
   - Jika valid -> `200 OK` dengan `VerifyMitraInvitationResponse{Valid: true, Code: ..., Note: ..., ExpiredAt: ...}`.
   - Endpoint ini bersifat read-only (tidak mengubah status undangan).

2. **`POST /api/mitra/invitations/claim`** (`201 Created`)
   - Menormalisasi `code` dengan `strings.TrimSpace` dan `email` dengan `strings.TrimSpace` + `strings.ToLower`.
   - Validasi `code` (6 digit angka), `email`, `password` (min 6), dan `confirm_password` (`eqfield=Password`).
   - Berjalan di dalam `DB.Transaction`:
     1. Kunci baris undangan (`clause.Locking{Strength: "UPDATE"}`) berdasarkan `code`. Jika tidak ada/sudah `used`/`revoked`/kedaluwarsa, kembalikan `400 Bad Request` dengan pesan status yang sesuai.
     2. Cek apakah `email` sudah terdaftar di `users`. Jika sudah ada, kembalikan `409 Conflict` (`"email sudah terdaftar"`) — transaksi di-rollback sehingga kode undangan tetap `active`.
     3. Hash password dengan `bcrypt.DefaultCost`. Tentukan `Name` awal user dari `strings.TrimSpace(invitation.Note)` jika ada, atau bagian lokal email sebelum `@` agar kolom `users.name NOT NULL` terpenuhi sampai sesi update profil awal diisi.
     4. Simpan `User` baru dengan `Role = entity.RoleMitra` dan `IsProfileCompleted = false`.
     5. Update atomik `mitra_invitations` (`WHERE id = ? AND status = 'active' AND expired_at > ?`) menjadi `status = 'used'`, `used_by = &user.ID`, `used_at = &now`. Pastikan `RowsAffected == 1`.
   - Setelah commit, buat JWT token memakai helper bersama `authconfig.GenerateToken(viperConfig, user)` (yang juga dipakai ulang oleh `UserUseCase.Login` agar tidak terjadi duplikasi logika klaim JWT).
   - Mengembalikan `201 Created` dengan `ClaimMitraInvitationResponse` (`token`, `user`, `next_step: "onboarding_profile"`).

### 4.3 Mitra — Update Profil Awal (`AuthMiddleware` + `MitraMiddleware`)

1. **`PUT /api/mitra/profile/onboarding`** & **`PATCH /api/mitra/profile/onboarding`** (`200 OK`)
   - Memastikan user ditemukan dan memiliki `role == entity.RoleMitra`.
   - Mengecek konflik alias (`name`/`nama_mitra`/`nama_perusahaan`, `address`/`alamat`, `industry`/`bidang_industri`, `description`/`deskripsi`, `phone`/`no_telepon`, `profile_picture`/`foto_profile`, `location`/`lokasi`).
   - Memvalidasi bahwa `name`, `address`, dan `industry` (hasil resolusi alias) tidak kosong serta memenuhi batas panjang/format (`http_url` untuk `website` dan `profile_picture`).
   - Memperbarui profil perusahaan, menyinkronkan `location`, dan menyetel `is_profile_completed = true`.
   - Mengembalikan `UserResponse` terbaru.

2. **`PUT /api/mitra/profile`**, **`PATCH /api/mitra/profile`**, **`PUT /api/perusahaan/profile`**, **`PATCH /api/perusahaan/profile`** (`200 OK`)
   - Tetap mendukung pembaruan parsial untuk profil mitra sesudah onboarding dan ikut menerima field opsional `address`, `industry`, `description`, `phone`, serta `website`. Jika setelah update kolom wajib (`name`, `address`, `industry`) seluruhnya terisi, `is_profile_completed` otomatis diset `true` tanpa mematahkan pembaruan parsial yang hanya mengubah nama/lokasi/logo saja.

### 4.4 Admin — Statistik Dashboard (`AuthMiddleware` + `AdminMiddleware`)

- **`GET /api/admin/statistics`** (`200 OK`)
  - Query opsional: `months` (default `6`). Jika parameter `months` diberikan dan bukan bilangan bulat antara `1` sampai `24`, kembalikan `400 Bad Request` (`"months harus bilangan bulat antara 1 sampai 24"`).
  - Query agregasi di `AdminStatisticsRepository` (langsung pada PostgreSQL):
    - Hitung total user per role (`mahasiswa`, `mitra`, `admin`).
    - Hitung total lowongan (`total`, `aktif`, `ditutup`).
    - Hitung total lamaran (`total`, `pending`, `accepted`, `rejected`).
    - Hitung `mahasiswa_with_story` (`COUNT(DISTINCT stories.user_id)` untuk user role `mahasiswa`) dan `mahasiswa_without_story = total_mahasiswa - mahasiswa_with_story`.
    - Hitung `mahasiswa_accepted_internship` (`COUNT(DISTINCT applications.mahasiswa_id)` dengan `status = 'accepted'`) dan `internship_absorption_rate` (`round((accepted / total_mahasiswa) * 100, 2)` bila `total_mahasiswa > 0`, else `0`).
    - Hitung statistik `mitra_invitations` (`total`, `active` efektif belum expired, `used`, `revoked`, `expired` efektif).
    - Agregasi `job_categories` (`GROUP BY category`, urut `total DESC, category ASC`).
    - Agregasi `top_companies` (join `users` role `mitra` dengan `jobs` milik mitra dan `applications` terkait, batas 5 teratas diurutkan `total_applications DESC, total_jobs DESC, company_name ASC`).
    - Agregasi `monthly_trends` dengan `DATE_TRUNC('month', created_at AT TIME ZONE 'Asia/Jakarta')` untuk `months` bulan terakhir; di layer Go slot tiap bulan (`YYYY-MM`) diisi berurutan dari bulan terlama hingga bulan berjalan sehingga bulan tanpa aktivitas tetap muncul dengan nilai `0`.
  - Seluruh slice pada JSON diinisialisasi non-nil (`[]JobCategoryStat{}`, `[]TopCompanyStat{}`, `[]MonthlyTrendStat{}`) agar tidak menghasilkan `null` di JSON.

---

## 5. Arsitektur Komponen & Perubahan File

| Komponen | File Baru / Diubah | Tanggung Jawab |
|---|---|---|
| Auth Helper | `internal/authconfig/jwt.go` | Tambah `GenerateToken` bersama untuk `Login` dan `Claim`. |
| Entities | `internal/entity/mitra_invitation_entity.go`, `internal/entity/user_entity.go` | Entitas `MitraInvitation` + kolom perusahaan & `IsProfileCompleted` pada `User`. |
| Models & Converters | `internal/model/mitra_invitation_model.go`, `internal/model/admin_statistics_model.go`, `internal/model/user_model.go`, `internal/model/converter/mitra_invitation_converter.go`, `internal/model/converter/user_converter.go` | DTO request/response, resolusi alias, konversi entitas. |
| Repositories | `internal/repository/mitra_invitation_repository.go`, `internal/repository/admin_statistics_repository.go` | CRUD undangan, atomic claim/lock, agregasi SQL statistik admin. |
| UseCases | `internal/usecase/mitra_invitation_usecase.go`, `internal/usecase/admin_statistics_usecase.go`, `internal/usecase/user_usecase.go` | Logika generate/list/revoke/verify/claim undangan, onboarding profil mitra, agregasi statistik, pembatasan register publik. |
| Controllers | `internal/delivery/http/mitra_invitation_controller.go`, `internal/delivery/http/admin_statistics_controller.go`, `internal/delivery/http/user_controller.go` | Parsing & validasi input HTTP, query parameter, pengembalian `WebResponse`. |
| Routing & Wiring | `internal/delivery/http/route/route.go`, `internal/config/app.go` | AutoMigrate entitas baru, inisialisasi dependency, registrasi rute guest/admin/mitra + rate limiter. |
| API Docs | `internal/apidocs/openapi.json` | Sinkronisasi seluruh endpoint dan skema baru agar `TestOpenAPIDocumentation` tetap lulus. |

---

## 6. Rencana Pengujian (`test/`)

1. **`test/admin_mitra_invitation_test.go`**:
   - Admin berhasil generate kode 6 digit angka (`status: active`), list dengan filter/pagination, dan revoke kode aktif.
   - Non-admin (`mahasiswa`, `mitra`, unauthenticated) ditolak (`403` / `401`) pada endpoint `/api/admin/mitra-invitations*`.
   - `verify` mengembalikan `valid: true` untuk kode aktif dan `400` dengan pesan jelas untuk kode tidak ditemukan, sudah dipakai (`used`), dicabut (`revoked`), atau kedaluwarsa (`expired`).
   - `claim` gagal `409` jika email sudah terdaftar tanpa menghanguskan kode undangan.
   - `claim` berhasil membuat akun `mitra` (`is_profile_completed: false`), mengembalikan JWT token, dan langsung menandai kode sebagai `used`.
   - Klaim kedua (maupun klaim paralel/konkuren) menggunakan kode yang sama ditolak (`400`) sehingga kode benar-benar hanya dapat dipakai 1 kali.
   - Rate limiter pada `/api/mitra/invitations/verify` & `/claim` mengembalikan `429` saat melebihi batas.
2. **`test/mitra_onboarding_test.go`**:
   - Mitra hasil klaim kode wajib mengisi `name`/`nama_perusahaan`, `address`/`alamat`, `industry`/`bidang_industri` di `PUT/PATCH /api/mitra/profile/onboarding` (`400` jika kurang atau alias konflik), setelah sukses `is_profile_completed` menjadi `true` dan `location` ikut tersinkron.
   - Non-mitra ditolak (`403`) di `/api/mitra/profile/onboarding`.
   - Login ulang dan `GET /api/auth/me` menampilkan `is_profile_completed` dan field profil perusahaan secara akurat.
3. **`test/admin_statistics_test.go`**:
   - Verifikasi seluruh metrik `summary`, `job_categories`, `application_statuses`, `top_companies`, dan `monthly_trends` (termasuk bulan bernilai `0` dan parameter `months=3`, serta penolakan `months=0` / `months=99` dengan `400`).
   - Verifikasi isolasi role: hanya `admin` yang bisa mengakses `GET /api/admin/statistics` (`403` untuk `mitra` & `mahasiswa`, `401` tanpa token).
4. **Pembaruan Test Eksisting**:
   - `test/auth_security_test.go` (`TestPublicRegistrationRoleValidation` & test baru penolakan `role: "mitra"` pada registrasi publik).
   - `test/openapi_test.go` memastikan seluruh rute baru terdaftar lengkap pada `internal/apidocs/openapi.json` dengan `operationId` unik.
   - Menjalankan `go test ./...` secara penuh untuk memastikan nol regresi.
