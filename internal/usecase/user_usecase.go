package usecase

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"haji-koding/path-finder/internal/authconfig"
	"haji-koding/path-finder/internal/entity"
	"haji-koding/path-finder/internal/model"
	"haji-koding/path-finder/internal/model/converter"
	"haji-koding/path-finder/internal/repository"
	"haji-koding/path-finder/internal/service"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserUseCase struct {
	DB                      *gorm.DB
	Log                     *logrus.Logger
	Validate                *validator.Validate
	Viper                   *viper.Viper
	UserRepository          *repository.UserRepository
	PasswordResetRepository *repository.PasswordResetRepository
	MailService             service.MailService
	FCMService              service.FCMService
}

func NewUserUseCase(
	db *gorm.DB,
	logger *logrus.Logger,
	validate *validator.Validate,
	viperConfig *viper.Viper,
	userRepo *repository.UserRepository,
	passwordResetRepo *repository.PasswordResetRepository,
	mailService service.MailService,
	fcmService ...service.FCMService,
) *UserUseCase {
	uc := &UserUseCase{
		DB:                      db,
		Log:                     logger,
		Validate:                validate,
		Viper:                   viperConfig,
		UserRepository:          userRepo,
		PasswordResetRepository: passwordResetRepo,
		MailService:             mailService,
	}
	if len(fcmService) > 0 {
		uc.FCMService = fcmService[0]
	}
	return uc
}

func (u *UserUseCase) Register(ctx context.Context, request *model.RegisterUserRequest) (*model.UserResponse, error) {
	if request != nil && request.Role == entity.RoleMitra {
		return nil, fiber.NewError(fiber.StatusBadRequest, "pendaftaran mitra hanya dapat dilakukan menggunakan kode undangan")
	}

	if err := u.Validate.Struct(request); err != nil {
		u.Log.Warnf("Invalid register request: %v", err)
		return nil, fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	if request.Password != request.ConfirmPassword {
		return nil, fiber.NewError(fiber.StatusBadRequest, "konfirmasi password tidak cocok")
	}

	role := entity.RoleMahasiswa
	if request.Role != "" {
		if request.Role != entity.RoleMahasiswa {
			return nil, fiber.NewError(fiber.StatusBadRequest, "role tidak diizinkan untuk registrasi publik")
		}
		role = request.Role
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		u.Log.Warnf("Failed to hash password: %v", err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "gagal mengenkripsi password")
	}

	tx := u.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	total, err := u.UserRepository.CountByEmail(tx, request.Email)
	if err != nil {
		u.Log.Warnf("Failed to count user by email: %v", err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "terjadi kesalahan pada server")
	}

	if total > 0 {
		u.Log.Warnf("Email already registered: %s", request.Email)
		return nil, fiber.NewError(fiber.StatusConflict, "email sudah terdaftar")
	}

	user := &entity.User{
		ID:       uuid.New().String(),
		Name:     request.Name,
		Email:    request.Email,
		Password: string(hashedPassword),
		Role:     role,
	}

	if err := u.UserRepository.Create(tx, user); err != nil {
		var pgErr *pgconn.PgError
		if (errors.As(err, &pgErr) && pgErr.Code == "23505") || strings.Contains(err.Error(), "23505") {
			return nil, fiber.NewError(fiber.StatusConflict, "email sudah terdaftar")
		}
		u.Log.Warnf("Failed to create user: %v", err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "gagal menyimpan data user")
	}

	if err := tx.Commit().Error; err != nil {
		var pgErr *pgconn.PgError
		if (errors.As(err, &pgErr) && pgErr.Code == "23505") || strings.Contains(err.Error(), "23505") {
			return nil, fiber.NewError(fiber.StatusConflict, "email sudah terdaftar")
		}
		u.Log.Warnf("Failed to commit transaction: %v", err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "gagal memproses transaksi")
	}

	return converter.UserToResponse(user), nil
}

func (u *UserUseCase) Login(ctx context.Context, request *model.LoginUserRequest) (*model.LoginResponse, error) {
	if err := u.Validate.Struct(request); err != nil {
		u.Log.Warnf("Invalid login request: %v", err)
		return nil, fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	if _, err := authconfig.JWTSecret(u.Viper); err != nil {
		u.Log.Error(err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "konfigurasi autentikasi tidak tersedia")
	}

	user := new(entity.User)
	err := u.UserRepository.FindByEmail(u.DB.WithContext(ctx), user, request.Email)
	if err != nil {
		u.Log.Warnf("User not found for email %s: %v", request.Email, err)
		return nil, fiber.NewError(fiber.StatusUnauthorized, "email atau password salah")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.Password))
	if err != nil {
		u.Log.Warnf("Password mismatch for email %s", request.Email)
		return nil, fiber.NewError(fiber.StatusUnauthorized, "email atau password salah")
	}

	tokenString, err := authconfig.GenerateToken(u.Viper, user)
	if err != nil {
		if errors.Is(err, authconfig.ErrMissingJWTSecret) {
			u.Log.Error(err)
			return nil, fiber.NewError(fiber.StatusInternalServerError, "konfigurasi autentikasi tidak tersedia")
		}
		u.Log.Warnf("Failed to generate JWT token: %v", err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "gagal membuat token autentikasi")
	}

	return converter.UserToLoginResponse(user, tokenString), nil
}

func (u *UserUseCase) ForgotPassword(ctx context.Context, request *model.ForgotPasswordRequest) (*model.ForgotPasswordResponse, error) {
	if err := u.Validate.Struct(request); err != nil {
		u.Log.Warnf("Invalid forgot password request: %v", err)
		return nil, fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	user := new(entity.User)
	err := u.UserRepository.FindByEmail(u.DB.WithContext(ctx), user, request.Email)
	if err != nil {
		u.Log.Warnf("User not found for email %s: %v", request.Email, err)
		return nil, fiber.NewError(fiber.StatusNotFound, "email tidak ditemukan")
	}

	// Cek apakah ada permintaan OTP yang baru saja dibuat untuk email ini (cooldown 60 detik)
	existingReset := new(entity.PasswordReset)
	if err := u.PasswordResetRepository.FindLatestByEmail(u.DB.WithContext(ctx), existingReset, request.Email); err == nil {
		if time.Since(existingReset.CreatedAt) < 60*time.Second {
			remainingSeconds := int(60 - time.Since(existingReset.CreatedAt).Seconds())
			u.Log.Warnf("Forgot password cooldown active for %s (%d seconds remaining)", request.Email, remainingSeconds)
			return nil, fiber.NewError(fiber.StatusTooManyRequests, fmt.Sprintf("Harap tunggu %d detik sebelum meminta kode baru lagi", remainingSeconds))
		}
	}

	// Hapus kode reset lama untuk email ini jika ada
	_ = u.PasswordResetRepository.DeleteByEmail(u.DB.WithContext(ctx), request.Email)

	// Buat 6-digit kode OTP
	code, err := generateRandomCode(6)
	if err != nil {
		u.Log.Errorf("Failed to generate OTP code: %v", err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "gagal membuat kode verifikasi")
	}

	passwordReset := &entity.PasswordReset{
		ID:        uuid.New().String(),
		Email:     request.Email,
		Code:      code,
		Attempts:  0,
		ExpiredAt: time.Now().Add(15 * time.Minute),
	}

	if err := u.PasswordResetRepository.Create(u.DB.WithContext(ctx), passwordReset); err != nil {
		u.Log.Errorf("Failed to save password reset code: %v", err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "gagal menyimpan kode verifikasi")
	}

	// Kirim email secara asynchronous agar waktu respons API sangat cepat (< 10ms)
	emailSubject := "Kode Verifikasi Lupa Password - Path Finder"
	emailBody := fmt.Sprintf(`
		<div style="font-family: Arial, sans-serif; padding: 20px;">
			<h2>Kode Verifikasi Lupa Password</h2>
			<p>Halo <strong>%s</strong>,</p>
			<p>Kami menerima permintaan untuk mereset password akun Anda. Berikut adalah kode verifikasi Anda:</p>
			<div style="font-size: 24px; font-weight: bold; letter-spacing: 5px; color: #2563eb; padding: 10px 0;">
				%s
			</div>
			<p>Kode ini berlaku selama <strong>15 menit</strong>. Jangan bagikan kode ini kepada siapa pun.</p>
			<p>Jika Anda tidak merasa meminta reset password, abaikan email ini.</p>
		</div>
	`, user.Name, code)

	u.MailService.SendEmailAsync(request.Email, emailSubject, emailBody)

	return converter.UserToForgotPasswordResponse(request.Email), nil
}

func (u *UserUseCase) VerifyResetCode(ctx context.Context, request *model.VerifyResetCodeRequest) (*model.VerifyResetCodeResponse, error) {
	if err := u.Validate.Struct(request); err != nil {
		u.Log.Warnf("Invalid verify reset code request: %v", err)
		return nil, fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	reset := new(entity.PasswordReset)
	err := u.PasswordResetRepository.FindLatestByEmail(u.DB.WithContext(ctx), reset, request.Email)
	if err != nil {
		u.Log.Warnf("Reset code not found for email %s: %v", request.Email, err)
		return nil, fiber.NewError(fiber.StatusBadRequest, "kode verifikasi tidak ditemukan atau tidak valid")
	}

	if time.Now().After(reset.ExpiredAt) {
		_ = u.PasswordResetRepository.DeleteByEmail(u.DB.WithContext(ctx), request.Email)
		return nil, fiber.NewError(fiber.StatusBadRequest, "kode verifikasi telah kedaluwarsa")
	}

	if reset.Code != request.Code {
		reset.Attempts++
		if reset.Attempts >= 5 {
			_ = u.PasswordResetRepository.DeleteByEmail(u.DB.WithContext(ctx), request.Email)
			u.Log.Warnf("Too many failed attempts for email %s, reset code invalidated", request.Email)
			return nil, fiber.NewError(fiber.StatusBadRequest, "terlalu banyak percobaan kode yang salah, kode telah dibatalkan")
		}
		_ = u.PasswordResetRepository.Update(u.DB.WithContext(ctx), reset)
		return nil, fiber.NewError(fiber.StatusBadRequest, "kode verifikasi salah")
	}

	return &model.VerifyResetCodeResponse{
		Email: request.Email,
		Valid: true,
	}, nil
}

func (u *UserUseCase) ResetPassword(ctx context.Context, request *model.ResetPasswordRequest) error {
	if err := u.Validate.Struct(request); err != nil {
		u.Log.Warnf("Invalid reset password request: %v", err)
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	reset := new(entity.PasswordReset)
	err := u.PasswordResetRepository.FindLatestByEmail(u.DB.WithContext(ctx), reset, request.Email)
	if err != nil {
		u.Log.Warnf("Invalid reset code during password reset for email %s: %v", request.Email, err)
		return fiber.NewError(fiber.StatusBadRequest, "kode verifikasi tidak valid atau salah")
	}

	if time.Now().After(reset.ExpiredAt) {
		_ = u.PasswordResetRepository.DeleteByEmail(u.DB.WithContext(ctx), request.Email)
		return fiber.NewError(fiber.StatusBadRequest, "kode verifikasi telah kedaluwarsa")
	}

	if reset.Code != request.Code {
		reset.Attempts++
		if reset.Attempts >= 5 {
			_ = u.PasswordResetRepository.DeleteByEmail(u.DB.WithContext(ctx), request.Email)
			u.Log.Warnf("Too many failed attempts during reset password for %s, reset code invalidated", request.Email)
			return fiber.NewError(fiber.StatusBadRequest, "terlalu banyak percobaan kode yang salah, kode telah dibatalkan")
		}
		_ = u.PasswordResetRepository.Update(u.DB.WithContext(ctx), reset)
		return fiber.NewError(fiber.StatusBadRequest, "kode verifikasi salah")
	}

	user := new(entity.User)
	err = u.UserRepository.FindByEmail(u.DB.WithContext(ctx), user, request.Email)
	if err != nil {
		u.Log.Warnf("User not found for email %s: %v", request.Email, err)
		return fiber.NewError(fiber.StatusNotFound, "user tidak ditemukan")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		u.Log.Errorf("Failed to hash password: %v", err)
		return fiber.NewError(fiber.StatusInternalServerError, "gagal memproses password baru")
	}

	user.Password = string(hashedPassword)
	if err := u.UserRepository.Update(u.DB.WithContext(ctx), user); err != nil {
		u.Log.Errorf("Failed to update user password: %v", err)
		return fiber.NewError(fiber.StatusInternalServerError, "gagal memperbarui password")
	}

	// Hapus semua record password_resets untuk email ini
	_ = u.PasswordResetRepository.DeleteByEmail(u.DB.WithContext(ctx), request.Email)

	return nil
}

func (u *UserUseCase) Current(ctx context.Context, userID string) (*model.UserResponse, error) {
	user := new(entity.User)
	if err := u.UserRepository.FindById(u.DB.WithContext(ctx), user, userID); err != nil {
		u.Log.Warnf("User not found with id %s: %v", userID, err)
		return nil, fiber.NewError(fiber.StatusNotFound, "user tidak ditemukan")
	}

	return converter.UserToResponse(user), nil
}

type mitraProfileInput interface {
	GetName() string
	GetAddress() string
	GetIndustry() string
	GetDescription() string
	GetPhone() string
	GetWebsite() string
	GetLocation() string
	GetProfilePicture() string
	ValidateAliasConflicts() error
}

func (u *UserUseCase) applyMitraProfileUpdate(
	ctx context.Context,
	userID string,
	input mitraProfileInput,
	requireCore bool,
	syncLocation bool,
) (*model.UserResponse, error) {
	if err := u.Validate.Struct(input); err != nil {
		u.Log.Warnf("Invalid mitra profile request: %v", err)
		return nil, fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	if err := input.ValidateAliasConflicts(); err != nil {
		return nil, fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	name := strings.TrimSpace(input.GetName())
	address := strings.TrimSpace(input.GetAddress())
	industry := strings.TrimSpace(input.GetIndustry())
	description := strings.TrimSpace(input.GetDescription())
	phone := strings.TrimSpace(input.GetPhone())
	website := strings.TrimSpace(input.GetWebsite())
	location := strings.TrimSpace(input.GetLocation())
	profilePicture := strings.TrimSpace(input.GetProfilePicture())

	if requireCore {
		if name == "" {
			return nil, fiber.NewError(fiber.StatusBadRequest, "parameter 'name' atau 'nama_perusahaan' wajib diisi")
		}
		if address == "" {
			return nil, fiber.NewError(fiber.StatusBadRequest, "parameter 'address' atau 'alamat' wajib diisi")
		}
		if industry == "" {
			return nil, fiber.NewError(fiber.StatusBadRequest, "parameter 'industry' atau 'bidang_industri' wajib diisi")
		}
	}

	if input.GetName() != "" && utf8.RuneCountInString(name) < 2 {
		return nil, fiber.NewError(fiber.StatusBadRequest, "nama perusahaan minimal 2 karakter")
	}
	if input.GetAddress() != "" && utf8.RuneCountInString(address) < 5 {
		return nil, fiber.NewError(fiber.StatusBadRequest, "alamat perusahaan minimal 5 karakter")
	}
	if input.GetIndustry() != "" && utf8.RuneCountInString(industry) < 2 {
		return nil, fiber.NewError(fiber.StatusBadRequest, "bidang industri minimal 2 karakter")
	}
	if input.GetPhone() != "" && utf8.RuneCountInString(phone) < 6 {
		return nil, fiber.NewError(fiber.StatusBadRequest, "nomor telepon minimal 6 karakter")
	}

	user := new(entity.User)
	if err := u.UserRepository.FindById(u.DB.WithContext(ctx), user, userID); err != nil {
		u.Log.Warnf("User not found with id %s: %v", userID, err)
		return nil, fiber.NewError(fiber.StatusNotFound, "user tidak ditemukan")
	}

	// Pastikan hanya role mitra yang dapat update
	if user.Role != entity.RoleMitra {
		return nil, fiber.NewError(fiber.StatusForbidden, "hanya role mitra yang dapat memperbarui profil mitra")
	}

	if name != "" {
		user.Name = name
	}
	if address != "" {
		user.Address = address
	}
	if industry != "" {
		user.Industry = industry
	}
	if description != "" {
		user.Description = description
	}
	if phone != "" {
		user.Phone = phone
	}
	if website != "" {
		user.Website = website
	}
	if location != "" {
		user.Location = location
	}
	if profilePicture != "" {
		user.ProfilePicture = profilePicture
	}

	if syncLocation && location == "" && user.Location == "" && user.Address != "" {
		user.Location = user.Address
	}

	if requireCore || (user.Name != "" && user.Address != "" && user.Industry != "") {
		user.IsProfileCompleted = true
	}

	if err := u.UserRepository.Update(u.DB.WithContext(ctx), user); err != nil {
		u.Log.Errorf("Failed to update mitra profile for user %s: %v", userID, err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "gagal memperbarui profil mitra")
	}

	return converter.UserToResponse(user), nil
}

// OnboardingMitraProfile completes the initial company profile for a newly claimed mitra account.
func (u *UserUseCase) OnboardingMitraProfile(ctx context.Context, userID string, request *model.OnboardingMitraProfileRequest) (*model.UserResponse, error) {
	if request == nil {
		return nil, fiber.NewError(fiber.StatusBadRequest, "permintaan tidak valid")
	}
	return u.applyMitraProfileUpdate(ctx, userID, request, true, true)
}

func (u *UserUseCase) UpdateMitraProfile(ctx context.Context, userID string, request *model.UpdateMitraProfileRequest) (*model.UserResponse, error) {
	if request == nil {
		return nil, fiber.NewError(fiber.StatusBadRequest, "permintaan tidak valid")
	}
	return u.applyMitraProfileUpdate(ctx, userID, request, false, false)
}

func (u *UserUseCase) UpdateCompanyProfile(ctx context.Context, userID string, request *model.UpdateCompanyProfileRequest) (*model.UserResponse, error) {
	return u.UpdateMitraProfile(ctx, userID, request)
}

func (u *UserUseCase) UpdateMahasiswaProfile(ctx context.Context, userID string, request *model.UpdateMahasiswaProfileRequest) (*model.UserResponse, error) {
	if err := u.Validate.Struct(request); err != nil {
		u.Log.Warnf("Invalid update mahasiswa profile request: %v", err)
		return nil, fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	// Validasi konflik alias jika kedua versi parameter dikirim bersamaan dengan nilai berbeda
	if request.Location != "" && request.Lokasi != "" && request.Location != request.Lokasi {
		return nil, fiber.NewError(fiber.StatusBadRequest, "parameter 'location' dan 'lokasi' dikirim bersamaan dengan nilai berbeda")
	}
	if request.ProfilePicture != "" && request.FotoProfile != "" && request.ProfilePicture != request.FotoProfile {
		return nil, fiber.NewError(fiber.StatusBadRequest, "parameter 'profile_picture' dan 'foto_profile' dikirim bersamaan dengan nilai berbeda")
	}
	if request.PortfolioURL != "" && request.LinkPortofolio != "" && request.PortfolioURL != request.LinkPortofolio {
		return nil, fiber.NewError(fiber.StatusBadRequest, "parameter 'portfolio_url' dan 'link_portofolio' dikirim bersamaan dengan nilai berbeda")
	}

	user := new(entity.User)
	if err := u.UserRepository.FindById(u.DB.WithContext(ctx), user, userID); err != nil {
		u.Log.Warnf("User not found with id %s: %v", userID, err)
		return nil, fiber.NewError(fiber.StatusNotFound, "user tidak ditemukan")
	}

	// Pastikan hanya role mahasiswa yang dapat update
	if user.Role != entity.RoleMahasiswa {
		return nil, fiber.NewError(fiber.StatusForbidden, "hanya role mahasiswa yang dapat memperbarui profil mahasiswa")
	}

	if loc := request.GetLocation(); loc != "" {
		user.Location = loc
	}
	if pic := request.GetProfilePicture(); pic != "" {
		user.ProfilePicture = pic
	}
	if cv := request.GetCV(); cv != "" {
		user.CV = cv
	}
	if port := request.GetPortfolioURL(); port != "" {
		user.PortfolioURL = port
	}

	if err := u.UserRepository.Update(u.DB.WithContext(ctx), user); err != nil {
		u.Log.Errorf("Failed to update mahasiswa profile for user %s: %v", userID, err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "gagal memperbarui profil mahasiswa")
	}

	return converter.UserToResponse(user), nil
}

func (u *UserUseCase) UpdateFCMToken(ctx context.Context, userID string, request *model.UpdateFCMTokenRequest) error {
	if err := u.Validate.Struct(request); err != nil {
		u.Log.Warnf("Invalid update FCM token request: %v", err)
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	user := new(entity.User)
	if err := u.UserRepository.FindById(u.DB.WithContext(ctx), user, userID); err != nil {
		u.Log.Warnf("User not found with id %s: %v", userID, err)
		return fiber.NewError(fiber.StatusNotFound, "user tidak ditemukan")
	}

	// Pastikan token perangkat tidak lagi tertaut ke akun lain pada perangkat bersama.
	if err := u.DB.WithContext(ctx).Model(&entity.User{}).
		Where("fcm_token = ? AND id <> ?", request.FCMToken, userID).
		Update("fcm_token", "").Error; err != nil {
		u.Log.Warnf("Failed to clear previous owner of FCM token: %v", err)
	}

	user.FCMToken = request.FCMToken
	if err := u.UserRepository.Update(u.DB.WithContext(ctx), user); err != nil {
		u.Log.Errorf("Failed to update FCM token for user %s: %v", userID, err)
		return fiber.NewError(fiber.StatusInternalServerError, "gagal memperbarui FCM token")
	}

	u.Log.Infof("FCM token berhasil diperbarui untuk user %s", userID)
	return nil
}

func (u *UserUseCase) DeleteFCMToken(ctx context.Context, userID string) error {
	user := new(entity.User)
	if err := u.UserRepository.FindById(u.DB.WithContext(ctx), user, userID); err != nil {
		u.Log.Warnf("User not found with id %s: %v", userID, err)
		return fiber.NewError(fiber.StatusNotFound, "user tidak ditemukan")
	}

	user.FCMToken = ""
	if err := u.UserRepository.Update(u.DB.WithContext(ctx), user); err != nil {
		u.Log.Errorf("Failed to delete FCM token for user %s: %v", userID, err)
		return fiber.NewError(fiber.StatusInternalServerError, "gagal menghapus FCM token")
	}

	u.Log.Infof("FCM token berhasil dihapus untuk user %s", userID)
	return nil
}

func generateRandomCode(length int) (string, error) {
	const digits = "0123456789"
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	for i := range b {
		b[i] = digits[b[i]%byte(len(digits))]
	}
	return string(b), nil
}
