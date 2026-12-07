# Admin Statistics, 6-Digit Mitra Invitation, & Mitra Onboarding Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Mengimplementasikan sistem undangan mitra dengan kode 6 digit sekali pakai, sesi onboarding profil awal perusahaan mitra, pembatasan registrasi publik khusus mahasiswa, serta endpoint statistik dashboard admin pada `path-finder-backend`.

**Architecture:** Mengikuti pola modular Clean Architecture eksisting (`entity -> model & converter -> repository -> usecase -> http controller -> route & bootstrap`). Fitur undangan/onboarding mitra dan fitur statistik admin dipisah ke modul domain masing-masing agar `user_usecase.go` tetap ramping, dengan transaksi atomik untuk konsumsi kode 6 digit dan query agregasi PostgreSQL langsung untuk statistik admin.

**Tech Stack:** Go 1.27.3, GORM (PostgreSQL), Fiber v3, Logrus, Go-Playground Validator v10, Viper, JWT v5, Testify.

**Spec:** `docs/superpowers/specs/2026-12-07-admin-stats-mitra-invitation-design.md`

## Global Constraints
- Kode harus minim komentar (pertahankan komentar/docstring yang sudah ada, hanya tambahkan komentar untuk hal non-obvious).
- Semua respons HTTP memakai amplop `model.WebResponse[T]`.
- Kode undangan harus tepat 6 digit angka (`000000`–`999999`), dihasilkan dengan `crypto/rand`, bersifat sekali pakai, dan diproteksi `RateLimiter` (`10` req/menit per IP) pada endpoint guest `verify` dan `claim`.
- Registrasi publik (`/api/auth/register` dan `/api/users/register`) hanya mengizinkan role `mahasiswa`.
- Seluruh unit dan integration test ditempatkan di folder `test/`, dan setiap rute baru wajib terdaftar di `internal/apidocs/openapi.json` dengan `operationId` unik (`TestOpenAPIDocumentation` harus lulus).
- Saat mengekstrak `CreatedBy` pada `MitraInvitation`, gunakan `*string` dengan `OnDelete:SET NULL` agar pembersihan tabel `users` pada test eksisting maupun penghapusan akun admin tidak memicu error foreign key `RESTRICT`.

## Review Focus
- Klaim konkuren/ganda atas kode undangan 6 digit yang sama: hanya 1 request boleh berhasil (`201`) dan sisanya harus ditolak (`400` `"Kode undangan sudah digunakan"`).
- Klaim gagal karena email sudah terdaftar (`409 Conflict`): kode undangan harus tetap berstatus `active` dan tidak hangus.
- Input kode dengan spasi atau angka nol di depan (`" 012345 "`), format bukan 6 digit angka (`"12345"`, `"12A456"`), maupun kode kedaluwarsa/dicabut: harus dinormalisasi sebelum validasi dan ditolak konsisten (`400`).
- Onboarding profil awal mitra dengan konflik alias (`name` vs `nama_perusahaan` berbeda) atau field wajib berisi spasi saja (`"   "`): harus ditolak `400`, dan `is_profile_completed` harus tetap `false` pada `/api/auth/login` maupun `/api/auth/me` sampai onboarding selesai.
- Statistik admin pada database kosong (pembagian nol pada `internship_absorption_rate` / `acceptance_rate`), rentang bulan yang memiliki bulan tanpa aktivitas (`0`), dan parameter `months` di luar `1..24`: JSON slice tidak boleh `null`, bulan kosong tetap terisi `0`, dan `months` tidak valid ditolak `400`.

---

### Task 1: Shared JWT Signing Helper & Pembatasan Registrasi Publik Khusus Mahasiswa

**Files:**
- Modify: `internal/authconfig/jwt.go`
- Modify: `internal/model/user_model.go:5-11`
- Modify: `internal/usecase/user_usecase.go:64-180`
- Modify: `test/auth_security_test.go:24-60`

**Interfaces:**
- Consumes: `entity.User`, `*viper.Viper`
- Produces: `authconfig.GenerateToken(config *viper.Viper, user *entity.User) (string, error)` (dipakai bersama oleh `UserUseCase.Login` dan `MitraInvitationUseCase.Claim`)

- [ ] **Step 1: Perbarui dan tambahkan failing tests di `test/auth_security_test.go`**

```go
// Pada TestPublicRegistrationRoleValidation, ubah kondisi valid hanya untuk "" dan "mahasiswa":
if role == "" || role == "mahasiswa" {
	require.NoError(t, err)
} else {
	require.Error(t, err)
}

func TestPublicRegistrationRejectsMitra(t *testing.T) {
	logger := config.NewLogger()
	userUseCase := usecase.NewUserUseCase(nil, logger, config.NewValidator(), nil, nil, nil, nil)
	app := config.NewFiber(viper.New())
	routes := route.RouteConfig{App: app, UserController: controller.NewUserController(userUseCase, logger)}
	routes.SetupGuestRoute()

	for _, path := range []string{"/api/users/register", "/api/auth/register"} {
		t.Run(path, func(t *testing.T) {
			body := []byte(`{"name":"Public Mitra","email":"mitra@example.com","password":"password123","confirm_password":"password123","role":"mitra"}`)
			req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			resp, err := app.Test(req)
			require.NoError(t, err)
			defer resp.Body.Close()
			require.Equal(t, http.StatusBadRequest, resp.StatusCode)
		})
	}
}
```

- [ ] **Step 2: Jalankan test untuk memverifikasi kegagalan (RED)**

Run: `go test -v ./test -run "TestPublicRegistration|TestLoginRejectsMissingSecret"`
Expected: FAIL (`TestPublicRegistrationRoleValidation/role=mitra` dan `TestPublicRegistrationRejectsMitra` gagal karena `mitra` masih diizinkan).

- [ ] **Step 3: Implementasikan `authconfig.GenerateToken` dan batasi registrasi publik**

1. Di `internal/authconfig/jwt.go`, tambahkan `GenerateToken(config *viper.Viper, user *entity.User) (string, error)` yang memvalidasi `JWTSecret(config)`, membaca `jwt.expire` (default `86400`), dan menandatangani HS256 `jwt.MapClaims` (`user_id`, `name`, `email`, `role`, `exp`, `iat`).
2. Di `internal/model/user_model.go`, ubah tag `RegisterUserRequest.Role` menjadi `validate:"omitempty,oneof=mahasiswa"`.
3. Di `internal/usecase/user_usecase.go`:
   - Pada `Register`: tolak `entity.RoleMitra` dengan `fiber.NewError(fiber.StatusBadRequest, "pendaftaran mitra hanya dapat dilakukan menggunakan kode undangan")`, dan hanya izinkan `""` / `entity.RoleMahasiswa`.
   - Pada `Login`: ganti blok pembuatan token JWT dengan pemanggilan `authconfig.GenerateToken(u.Viper, user)` (tetap memetakan missing secret ke `500` `"konfigurasi autentikasi tidak tersedia"`).

- [ ] **Step 4: Jalankan test untuk memverifikasi lulus (GREEN)**

Run: `go test -v ./test -run "TestPublicRegistration|TestAuth|TestLoginRejectsMissingSecret"`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/authconfig/jwt.go internal/model/user_model.go internal/usecase/user_usecase.go test/auth_security_test.go
git commit -m "feat(auth): extract shared JWT generator and restrict public registration to mahasiswa"
```

---

### Task 2: Entities, Models, & Converters (`MitraInvitation` + Profil Perusahaan `User`)

**Files:**
- Create: `internal/entity/mitra_invitation_entity.go`
- Modify: `internal/entity/user_entity.go`
- Create: `internal/model/mitra_invitation_model.go`
- Create: `internal/model/converter/mitra_invitation_converter.go`
- Modify: `internal/model/user_model.go`
- Modify: `internal/model/converter/user_converter.go`
- Create: `test/mitra_invitation_converter_test.go`

**Interfaces:**
- Consumes: `entity.User`
- Produces:
  - `entity.MitraInvitation` (konstanta `InvitationStatusActive`, `InvitationStatusUsed`, `InvitationStatusRevoked`, `InvitationStatusExpired`, method `EffectiveStatus(now time.Time) string`)
  - Extended `entity.User` (`Address`, `Industry`, `Description`, `Phone`, `Website`, `IsProfileCompleted`)
  - `model.CreateMitraInvitationRequest`, `model.ListMitraInvitationRequest`, `model.MitraInvitationResponse`, `model.VerifyMitraInvitationRequest`, `model.VerifyMitraInvitationResponse`, `model.ClaimMitraInvitationRequest`, `model.ClaimMitraInvitationResponse`
  - `model.OnboardingMitraProfileRequest`, extended `model.UpdateMitraProfileRequest`, extended `model.UserResponse`
  - `converter.MitraInvitationToResponse(inv *entity.MitraInvitation, now time.Time) *model.MitraInvitationResponse`
  - `converter.MitraInvitationsToResponses(invs []entity.MitraInvitation, now time.Time) []model.MitraInvitationResponse`

- [ ] **Step 1: Tulis unit test converter dan model di `test/mitra_invitation_converter_test.go`**

Uji:
- `MitraInvitation.EffectiveStatus(now)` mengembalikan `expired` bila `Status == "active"` dan `now.After(ExpiredAt)`, serta mempertahankan `used` meskipun `now.After(ExpiredAt)`.
- `MitraInvitationToResponse` dan `MitraInvitationsToResponses` memetakan semua field termasuk `*string` `CreatedBy`/`UsedBy` dan `*time.Time` `UsedAt` (dan mengembalikan slice kosong non-nil untuk input kosong).
- `UserToResponse` memetakan `Address`, `Industry`, `Description`, `Phone`, `Website`, dan `IsProfileCompleted`.
- `OnboardingMitraProfileRequest` mendukung alias bahasa Indonesia (`nama_perusahaan`, `alamat`, `bidang_industri`, `deskripsi`, `no_telepon`, `foto_profile`, `lokasi`) maupun bahasa Inggris (`name`, `address`, `industry`, `description`, `phone`, `website`, `profile_picture`, `location`).

- [ ] **Step 2: Jalankan test untuk memverifikasi kegagalan kompilasi (RED)**

Run: `go test -v ./test -run "TestMitraInvitationConverter|TestUserConverter"`
Expected: FAIL (`undefined: entity.MitraInvitation`)

- [ ] **Step 3: Implementasikan entitas, DTO model, dan converter**

1. Buat `internal/entity/mitra_invitation_entity.go` sesuai skema pada Spec §2.1 (`CreatedBy *string` dengan `OnDelete:SET NULL`, `UsedBy *string` dengan `OnDelete:SET NULL`).
2. Perbarui `internal/entity/user_entity.go` dengan field `Address`, `Industry`, `Description`, `Phone`, `Website`, `IsProfileCompleted`.
3. Buat `internal/model/mitra_invitation_model.go` dan `internal/model/converter/mitra_invitation_converter.go` sesuai Spec §3.2.
4. Perbarui `internal/model/user_model.go` dan `internal/model/converter/user_converter.go` sesuai Spec §3.1 (`UserResponse`, `OnboardingMitraProfileRequest`, serta perluasan `UpdateMitraProfileRequest` dengan getter alias + helper deteksi konflik alias yang dipakai bersama).

- [ ] **Step 4: Jalankan test converter (GREEN)**

Run: `go test -v ./test -run "TestMitraInvitationConverter|TestUserConverter"`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/entity/mitra_invitation_entity.go internal/entity/user_entity.go internal/model/mitra_invitation_model.go internal/model/converter/mitra_invitation_converter.go internal/model/user_model.go internal/model/converter/user_converter.go test/mitra_invitation_converter_test.go
git commit -m "feat(mitra): add invitation and extended company profile entities models converters"
```

---

### Task 3: MitraInvitation Repository

**Files:**
- Create: `internal/repository/mitra_invitation_repository.go`
- Create: `test/mitra_invitation_repository_test.go`

**Interfaces:**
- Consumes: `entity.MitraInvitation`, `model.ListMitraInvitationRequest`, `*gorm.DB`, `*logrus.Logger`
- Produces:
  - `repository.ErrInvitationNotConsumable`, `repository.ErrInvitationNotRevocable`
  - `repository.NewMitraInvitationRepository(log *logrus.Logger) *MitraInvitationRepository`
  - `Create(db *gorm.DB, invitation *entity.MitraInvitation) error`
  - `FindByID(db *gorm.DB, invitation *entity.MitraInvitation, id string) error`
  - `FindByCode(db *gorm.DB, invitation *entity.MitraInvitation, code string) error`
  - `FindByCodeForUpdate(db *gorm.DB, invitation *entity.MitraInvitation, code string) error`
  - `List(db *gorm.DB, invitations *[]entity.MitraInvitation, req *model.ListMitraInvitationRequest, now time.Time) (int64, error)`
  - `MarkUsed(db *gorm.DB, id string, userID string, now time.Time) error`
  - `Revoke(db *gorm.DB, id string, now time.Time) error`

- [ ] **Step 1: Tulis test repository di `test/mitra_invitation_repository_test.go`**

Uji:
- `Create` & `FindByCode` menyimpan dan mengambil undangan; `code` duplikat ditolak oleh constraint DB.
- `List` memfilter `status` (`active` mengecualikan yang lewat `expired_at`, `expired` mengambil `status='active' AND expired_at <= now`, `used`, `revoked`) dan `search` (`code` atau `note` dengan escape karakter LIKE).
- `MarkUsed` berhasil tepat sekali saat `status = 'active'` dan `expired_at > now`, lalu panggilan kedua mengembalikan `repository.ErrInvitationNotConsumable`.
- `Revoke` hanya mengubah undangan yang masih aktif & belum expired, selain itu mengembalikan `repository.ErrInvitationNotRevocable`.

- [ ] **Step 2: Jalankan test untuk memverifikasi kegagalan (RED)**

Run: `go test -v ./test -run TestMitraInvitationRepository`
Expected: FAIL (`undefined: repository.NewMitraInvitationRepository`)

- [ ] **Step 3: Implementasikan `MitraInvitationRepository`**

Implementasikan di `internal/repository/mitra_invitation_repository.go` mengikuti pola `JobRepository`/`ApplicationRepository`:
- `FindByCodeForUpdate` memakai `clause.Locking{Strength: "UPDATE"}`.
- `MarkUsed` memakai conditional update `Where("id = ? AND status = ? AND expired_at > ?", id, entity.InvitationStatusActive, now)` dan memeriksa `RowsAffected == 0` -> `ErrInvitationNotConsumable`.
- `Revoke` memakai conditional update `Where("id = ? AND status = ? AND expired_at > ?", id, entity.InvitationStatusActive, now)` -> `ErrInvitationNotRevocable`.

- [ ] **Step 4: Jalankan test repository (GREEN)**

Run: `go test -v ./test -run TestMitraInvitationRepository`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/repository/mitra_invitation_repository.go test/mitra_invitation_repository_test.go
git commit -m "feat(mitra): implement mitra invitation repository with atomic state transitions"
```

---

### Task 4: MitraInvitation UseCase (Generate, List, Revoke, Verify, Claim)

**Files:**
- Create: `internal/usecase/mitra_invitation_usecase.go`
- Create: `test/mitra_invitation_usecase_test.go`

**Interfaces:**
- Consumes: `authconfig.GenerateToken`, `repository.MitraInvitationRepository`, `repository.UserRepository`, `entity.MitraInvitation`, `entity.User`, `model.*`
- Produces:
  - `usecase.NewMitraInvitationUseCase(db *gorm.DB, log *logrus.Logger, validate *validator.Validate, viper *viper.Viper, invitationRepo *repository.MitraInvitationRepository, userRepo *repository.UserRepository) *MitraInvitationUseCase`
  - `Create(ctx context.Context, adminID string, req *model.CreateMitraInvitationRequest) (*model.MitraInvitationResponse, error)`
  - `List(ctx context.Context, req *model.ListMitraInvitationRequest) ([]model.MitraInvitationResponse, *model.PageMetadata, error)`
  - `Revoke(ctx context.Context, id string) (*model.MitraInvitationResponse, error)`
  - `Verify(ctx context.Context, req *model.VerifyMitraInvitationRequest) (*model.VerifyMitraInvitationResponse, error)`
  - `Claim(ctx context.Context, req *model.ClaimMitraInvitationRequest) (*model.ClaimMitraInvitationResponse, error)`

- [ ] **Step 1: Tulis unit test komprehensif di `test/mitra_invitation_usecase_test.go`**

Skenario wajib (termasuk Review Focus items 1–3):
1. `Create`: menghasilkan kode tepat 6 digit angka (`^[0-9]{6}$`), default `expired_at` ~7 hari ke depan, atau sesuai `expires_in_days` (mis. `30`), dan menolak `expires_in_days > 365` (`400`).
2. `List`: pagination dan filter `status` bekerja benar termasuk `expired`.
3. `Revoke`: mencabut kode aktif menjadi `revoked`; kode tidak ada -> `404`; kode `used`/`revoked`/`expired` -> `400`.
4. `Verify`: menormalisasi spasi (`" 012345 "`), menerima kode aktif (`valid: true`), menolak format invalid (`"12345"`, `"12A456"` -> `400`), tidak ditemukan (`400`), `used` (`400` `"Kode undangan sudah digunakan"`), `revoked` (`400` `"Kode undangan telah dibatalkan oleh admin"`), dan kedaluwarsa (`400` `"Kode undangan telah kedaluwarsa"`).
5. `Claim` gagal email duplikat (`409 Conflict`): kode undangan HARUS tetap berstatus `active` dan bisa diklaim ulang dengan email baru.
6. `Claim` berhasil: membuat user `role: "mitra"`, `is_profile_completed: false`, mengembalikan token JWT valid + `next_step: "onboarding_profile"`, dan menandai kode sebagai `used`.
7. `Claim` konkuren (5 goroutine dengan `sync.WaitGroup` memakai kode yang sama dan email berbeda): tepat 1 berhasil (`ClaimMitraInvitationResponse` valid), 4 lainnya gagal dengan error `400`, dan di DB hanya 1 user mitra yang tercipta.

- [ ] **Step 2: Jalankan test untuk memverifikasi kegagalan (RED)**

Run: `go test -v ./test -run TestMitraInvitationUseCase`
Expected: FAIL (`undefined: usecase.NewMitraInvitationUseCase`)

- [ ] **Step 3: Implementasikan `MitraInvitationUseCase`**

Di `internal/usecase/mitra_invitation_usecase.go`:
- Helper internal `generateSixDigitCode()` memakai `crypto/rand` (`000000`–`999999`) dengan retry hingga 10 kali saat `Create` terkena unique violation `23505`.
- Helper internal `validateActiveInvitation(inv *entity.MitraInvitation, now time.Time) error` dipakai bersama oleh `Verify` dan `Claim` agar pesan error `used`/`revoked`/`expired` konsisten.
- Normalisasi `req.Code = strings.TrimSpace(req.Code)` dan `req.Email = strings.ToLower(strings.TrimSpace(req.Email))` sebelum validasi struct.
- Pada `Claim`: jalankan di `DB.Transaction` dengan urutan `FindByCodeForUpdate` -> `validateActiveInvitation` -> cek email unik (`409` sebelum konsumsi kode) -> buat `entity.User` (`Name` dari `strings.TrimSpace(inv.Note)` bila ada, else email local-part) -> `MarkUsed` -> commit -> `authconfig.GenerateToken`.

- [ ] **Step 4: Jalankan test usecase (GREEN)**

Run: `go test -v ./test -run TestMitraInvitationUseCase`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/usecase/mitra_invitation_usecase.go test/mitra_invitation_usecase_test.go
git commit -m "feat(mitra): implement invitation usecase with atomic claim and concurrency tests"
```

---

### Task 5: MitraInvitation HTTP Controller, Routes, Bootstrap, & E2E Integration Test

**Files:**
- Create: `internal/delivery/http/mitra_invitation_controller.go`
- Modify: `internal/delivery/http/route/route.go`
- Modify: `internal/config/app.go`
- Create: `test/admin_mitra_invitation_test.go`

**Interfaces:**
- Consumes: `*usecase.MitraInvitationUseCase`, `*logrus.Logger`, `middleware.NewRateLimiter`
- Produces:
  - `*http.MitraInvitationController` (`Create`, `List`, `Revoke`, `Verify`, `Claim`)
  - Routes:
    - Guest (dengan `limiterMiddleware := middleware.NewRateLimiter(10, 1*time.Minute)`): `POST /api/mitra/invitations/verify`, `POST /api/mitra/invitations/claim`
    - Admin (`AuthMiddleware` + `AdminMiddleware`): `POST /api/admin/mitra-invitations`, `GET /api/admin/mitra-invitations`, `PATCH /api/admin/mitra-invitations/:id/revoke`

- [ ] **Step 1: Tulis E2E integration test di `test/admin_mitra_invitation_test.go`**

Skenario HTTP end-to-end:
- Tanpa token (`401`) dan role non-admin (`403`) ditolak pada semua endpoint `/api/admin/mitra-invitations*`.
- Admin `POST /api/admin/mitra-invitations` -> `201 Created`, lalu `GET /api/admin/mitra-invitations?status=active` -> muncul di daftar.
- Guest `POST /api/mitra/invitations/verify` -> `200 OK` (`valid: true`).
- Guest `POST /api/mitra/invitations/claim` dengan email duplikat -> `409 Conflict`, kode masih valid saat diverifikasi ulang.
- Guest `POST /api/mitra/invitations/claim` valid -> `201 Created` dengan `token` JWT dan `user.is_profile_completed == false`.
- Guest `POST /api/mitra/invitations/verify` & `claim` ulang dengan kode yang sama -> `400 Bad Request`.
- Admin `PATCH /api/admin/mitra-invitations/:id/revoke` pada kode aktif -> `200 OK` (`status: revoked`), pada kode `used` -> `400 Bad Request`.
- Rate limiter pada `verify` mengembalikan `429 Too Many Requests` pada request ke-11 dalam 1 menit.

- [ ] **Step 2: Jalankan test untuk memverifikasi kegagalan (RED)**

Run: `go test -v ./test -run TestAdminMitraInvitation`
Expected: FAIL (`undefined: MitraInvitationController` / 404 routes)

- [ ] **Step 3: Implementasikan controller, route, dan wiring di `app.go`**

1. Buat `internal/delivery/http/mitra_invitation_controller.go`:
   - `Create`: body `CreateMitraInvitationRequest` (izinkan body kosong `{}` untuk default) + ambil `user_id` dari `ctx.Locals("user_id")`.
   - `List`: parsing `page`, `size`, `status`, `search` (tolak `page`/`size` non-positif atau `size > 100` dengan `400`, mengikuti pola `JobController.list`).
   - `Revoke`, `Verify`, `Claim`: delegasikan ke `UseCase` dan kembalikan `model.WebResponse`.
2. Di `internal/delivery/http/route/route.go`: tambahkan `MitraInvitationController *http.MitraInvitationController` di `RouteConfig`, daftarkan rute guest (rate-limited) di `SetupGuestRoute()` dan rute admin di `SetupAuthRoute()`.
3. Di `internal/config/app.go`: tambahkan `&entity.MitraInvitation{}` di `AutoMigrate`, inisialisasi `mitraInvitationRepository`, `mitraInvitationUseCase`, `mitraInvitationController`, dan masukkan ke `RouteConfig`.

- [ ] **Step 4: Jalankan test integrasi dan test keamanan/registrasi (GREEN)**

Run: `go test -v ./test -run "TestAdminMitraInvitation|TestUserRegistrationAndLogin|TestRoleMiddlewareAndLogin"`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/delivery/http/mitra_invitation_controller.go internal/delivery/http/route/route.go internal/config/app.go test/admin_mitra_invitation_test.go
git commit -m "feat(mitra): wire invitation controller, routes, rate limiting, and E2E tests"
```

---

### Task 6: Sesi Update Profil Awal Mitra (`onboarding`) & Perluasan Profil Mitra

**Files:**
- Modify: `internal/usecase/user_usecase.go` (tambah `OnboardingMitraProfile`, perbarui `UpdateMitraProfile`)
- Modify: `internal/delivery/http/user_controller.go` (tambah `OnboardingMitraProfile`)
- Modify: `internal/delivery/http/route/route.go` (daftarkan `PUT/PATCH /api/mitra/profile/onboarding`)
- Create: `test/mitra_onboarding_test.go`

**Interfaces:**
- Consumes: `model.OnboardingMitraProfileRequest`, `model.UpdateMitraProfileRequest`
- Produces:
  - `UserUseCase.OnboardingMitraProfile(ctx context.Context, userID string, request *model.OnboardingMitraProfileRequest) (*model.UserResponse, error)`
  - `UserController.OnboardingMitraProfile(ctx fiber.Ctx) error`
  - Routes: `PUT /api/mitra/profile/onboarding`, `PATCH /api/mitra/profile/onboarding`

- [ ] **Step 1: Tulis E2E test onboarding mitra di `test/mitra_onboarding_test.go`**

Skenario wajib (termasuk Review Focus item 4):
1. Mitra baru hasil `POST /api/mitra/invitations/claim` melakukan login ulang dan `GET /api/auth/me`: memastikan `is_profile_completed == false`.
2. Non-mitra (`mahasiswa` dan `admin`) memanggil `PUT /api/mitra/profile/onboarding` -> `403 Forbidden`.
3. Mitra mengirim konflik alias (`name` berbeda dengan `nama_perusahaan`) atau field wajib berisi spasi saja (`"   "`) -> `400 Bad Request`.
4. Mitra mengirim onboarding lengkap (`nama_perusahaan`, `alamat`, `bidang_industri`, `deskripsi`, `no_telepon`, `website`, `foto_profile`) via `PUT/PATCH /api/mitra/profile/onboarding` -> `200 OK`, `is_profile_completed == true`, `location` ikut terisi otomatis dari `alamat` bila `location` tidak dikirim, dan `GET /api/auth/me` merefleksikan semua field tersebut.
5. `PUT/PATCH /api/mitra/profile` parsial tetap berjalan sesuai `test/profile_update_test.go` dan juga menerima field opsional baru (`address`, `industry`, `description`, `phone`, `website`).

- [ ] **Step 2: Jalankan test untuk memverifikasi kegagalan (RED)**

Run: `go test -v ./test -run TestMitraOnboarding`
Expected: FAIL (`404` / method undefined)

- [ ] **Step 3: Implementasikan `OnboardingMitraProfile` & perluas `UpdateMitraProfile`**

1. Di `internal/usecase/user_usecase.go`:
   - Ekstrak helper validasi konflik alias & pengisian field perusahaan agar tidak ada duplikasi antara `OnboardingMitraProfile` dan `UpdateMitraProfile`.
   - `OnboardingMitraProfile`: wajib memastikan `name`, `address`, `industry` hasil trim tidak kosong (`400 Bad Request` bila kosong/terlalu pendek), menyinkronkan `user.Location` bila `location` tidak dikirim dan `user.Location == ""`, serta menyetel `user.IsProfileCompleted = true`.
   - `UpdateMitraProfile`: tetap mendukung partial update termasuk field perusahaan baru, dan jika setelah update `user.Name != "" && user.Address != "" && user.Industry != ""`, set `user.IsProfileCompleted = true`.
2. Di `internal/delivery/http/user_controller.go` & `internal/delivery/http/route/route.go`:
   - Tambahkan `OnboardingMitraProfile` pada `UserController` dan daftarkan `PUT` + `PATCH` `/api/mitra/profile/onboarding` di grup `AuthMiddleware` + `MitraMiddleware`.

- [ ] **Step 4: Jalankan test onboarding dan test profil eksisting (GREEN)**

Run: `go test -v ./test -run "TestMitraOnboarding|TestProfileUpdate"`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/usecase/user_usecase.go internal/delivery/http/user_controller.go internal/delivery/http/route/route.go test/mitra_onboarding_test.go
git commit -m "feat(mitra): add initial company profile onboarding endpoint and extend mitra profile"
```

---

### Task 7: Admin Statistics Model, Repository, & UseCase

**Files:**
- Create: `internal/model/admin_statistics_model.go`
- Create: `internal/repository/admin_statistics_repository.go`
- Create: `internal/usecase/admin_statistics_usecase.go`
- Create: `test/admin_statistics_usecase_test.go`

**Interfaces:**
- Consumes: `entity.User`, `entity.Job`, `entity.Application`, `entity.Story`, `entity.MitraInvitation`, `*gorm.DB`, `*logrus.Logger`
- Produces:
  - `model.AdminStatisticsSummary`, `model.JobCategoryStat`, `model.ApplicationStatusStat`, `model.TopCompanyStat`, `model.MonthlyTrendStat`, `model.AdminStatisticsResponse`
  - `repository.NewAdminStatisticsRepository(log *logrus.Logger) *AdminStatisticsRepository`
  - `usecase.NewAdminStatisticsUseCase(db *gorm.DB, log *logrus.Logger, statsRepo *repository.AdminStatisticsRepository) *AdminStatisticsUseCase`
  - `GetStatistics(ctx context.Context, months int) (*model.AdminStatisticsResponse, error)`

- [ ] **Step 1: Tulis unit test statistik admin di `test/admin_statistics_usecase_test.go`**

Skenario wajib (termasuk Review Focus item 5):
1. **Database kosong:** seluruh counter bernilai `0`, `internship_absorption_rate == 0`, `acceptance_rate == 0`, seluruh slice (`JobCategories`, `TopCompanies`, `MonthlyTrends`) non-nil, dan `MonthlyTrends` tetap berisi `months` entri bernilai `0`.
2. **Dataset lengkap:** seed mahasiswa (dengan/tanpa story), mitra, admin, lowongan (`aktif`/`ditutup`, beda kategori), lamaran (`pending`/`accepted`/`rejected`, termasuk 1 mahasiswa punya 2 riwayat lamaran dengan 1 `accepted` -> distinct `mahasiswa_accepted_internship`), dan undangan mitra (`active`, `used`, `revoked`, dan `active` dengan `expired_at` di masa lalu -> dihitung di `expired_invitations`), tersebar di beberapa bulan. Verifikasi setiap angka `summary`, `job_categories`, `application_statuses`, `top_companies` (maks 5, terurut), dan `monthly_trends` (urutan terlama -> terbaru, bulan kosong terisi `0`).
3. **Parameter `months` tidak valid:** `months < 0` atau `months > 24` -> `400 Bad Request`; `months == 0` default ke `6`.

- [ ] **Step 2: Jalankan test untuk memverifikasi kegagalan (RED)**

Run: `go test -v ./test -run TestAdminStatisticsUseCase`
Expected: FAIL (`undefined: usecase.NewAdminStatisticsUseCase`)

- [ ] **Step 3: Implementasikan model, repository SQL agregasi, dan usecase statistik admin**

1. Buat `internal/model/admin_statistics_model.go` sesuai Spec §3.3.
2. Buat `internal/repository/admin_statistics_repository.go` dengan query SQL agregasi PostgreSQL (menggunakan `COUNT`/`FILTER`/`COALESCE`/`DATE_TRUNC('month', created_at AT TIME ZONE 'Asia/Jakarta')` dan `TO_CHAR(..., 'YYYY-MM')`).
3. Buat `internal/usecase/admin_statistics_usecase.go` yang memvalidasi `months` (`0` -> `6`, `<0` atau `>24` -> `400`), memanggil agregasi repository, menghitung `internship_absorption_rate` & `acceptance_rate` (dibulatkan 2 desimal dengan guard pembagi `0`), dan menyusun deret bulan kontinyu `YYYY-MM` dalam zona `Asia/Jakarta` selama `months` bulan terakhir.

- [ ] **Step 4: Jalankan test statistik usecase (GREEN)**

Run: `go test -v ./test -run TestAdminStatisticsUseCase`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/model/admin_statistics_model.go internal/repository/admin_statistics_repository.go internal/usecase/admin_statistics_usecase.go test/admin_statistics_usecase_test.go
git commit -m "feat(admin): implement admin statistics repository and usecase"
```

---

### Task 8: Admin Statistics HTTP Endpoint, OpenAPI Sync, & Full Suite Verification

**Files:**
- Create: `internal/delivery/http/admin_statistics_controller.go`
- Modify: `internal/delivery/http/route/route.go`
- Modify: `internal/config/app.go`
- Modify: `internal/apidocs/openapi.json`
- Create: `test/admin_statistics_test.go`

**Interfaces:**
- Consumes: `*usecase.AdminStatisticsUseCase`, `*logrus.Logger`
- Produces: `*http.AdminStatisticsController`, rute `GET /api/admin/statistics`, entri lengkap `openapi.json`

- [ ] **Step 1: Tulis HTTP integration test di `test/admin_statistics_test.go`**

Uji:
- Tanpa token (`401`) dan role `mitra`/`mahasiswa` (`403`) ditolak pada `GET /api/admin/statistics`.
- Query `months=abc` atau `months=0` atau `months=25` -> `400 Bad Request`.
- Admin memanggil `GET /api/admin/statistics` dan `GET /api/admin/statistics?months=3` -> `200 OK`, struktur JSON lengkap (termasuk slice kosong non-null dan 3 entri pada `monthly_trends`).

- [ ] **Step 2: Jalankan test untuk memverifikasi kegagalan (RED)**

Run: `go test -v ./test -run TestAdminStatistics$`
Expected: FAIL (`undefined: AdminStatisticsController` / `404`)

- [ ] **Step 3: Implementasikan `AdminStatisticsController`, registrasi rute, dan wiring di `app.go`**

1. Buat `internal/delivery/http/admin_statistics_controller.go`: parsing query `months` (jika ada di query string dan gagal `strconv.Atoi` atau `<= 0` atau `> 24` -> kembalikan `400 Bad Request` `"months harus bilangan bulat antara 1 sampai 24"`, jika tidak ada di query string -> default `6`), panggil `UseCase.GetStatistics`, kembalikan `200 OK` dengan `model.WebResponse[*model.AdminStatisticsResponse]`.
2. Di `internal/delivery/http/route/route.go`: tambahkan `AdminStatisticsController *http.AdminStatisticsController` di `RouteConfig`, daftarkan `GET /api/admin/statistics` di bawah `AuthMiddleware` + `AdminMiddleware`.
3. Di `internal/config/app.go`: inisialisasi `adminStatisticsRepository`, `adminStatisticsUseCase`, `adminStatisticsController`, dan masukkan ke `RouteConfig`.

- [ ] **Step 4: Sinkronkan `internal/apidocs/openapi.json`**

Tambahkan seluruh rute & skema baru pada `internal/apidocs/openapi.json` dengan `operationId` unik:
- `POST /api/admin/mitra-invitations`
- `GET /api/admin/mitra-invitations`
- `PATCH /api/admin/mitra-invitations/{id}/revoke`
- `GET /api/admin/statistics`
- `POST /api/mitra/invitations/verify`
- `POST /api/mitra/invitations/claim`
- `PUT /api/mitra/profile/onboarding` dan `PATCH /api/mitra/profile/onboarding`
- Perbarui skema `UserResponse`, `RegisterUserRequest` (hanya `mahasiswa`), serta `UpdateMitraProfileRequest` / `OnboardingMitraProfileRequest`.

- [ ] **Step 5: Jalankan seluruh test suite dan verifikasi OpenAPI + build**

Run:
```bash
go build ./cmd/web/...
go test -v ./test/...
go test ./...
```
Expected: semua test termasuk `TestOpenAPIDocumentation`, `TestAdminMitraInvitationIntegration`, `TestMitraOnboarding`, dan `TestAdminStatistics` PASS tanpa error.

- [ ] **Step 6: Commit**

```bash
git add internal/delivery/http/admin_statistics_controller.go internal/delivery/http/route/route.go internal/config/app.go internal/apidocs/openapi.json test/admin_statistics_test.go
git commit -m "feat(admin): add statistics endpoint and synchronize OpenAPI documentation"
```
