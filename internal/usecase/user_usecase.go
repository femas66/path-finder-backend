package usecase

import (
	"context"
	"errors"
	"haji-koding/path-finder/internal/authconfig"
	"haji-koding/path-finder/internal/entity"
	"haji-koding/path-finder/internal/model"
	"haji-koding/path-finder/internal/model/converter"
	"haji-koding/path-finder/internal/repository"
	"haji-koding/path-finder/internal/service"
	"math"
	"strings"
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
	DB             *gorm.DB
	Log            *logrus.Logger
	Validate       *validator.Validate
	Viper          *viper.Viper
	UserRepository *repository.UserRepository
	FCMService     service.FCMService
}

func NewUserUseCase(
	db *gorm.DB,
	logger *logrus.Logger,
	validate *validator.Validate,
	viperConfig *viper.Viper,
	userRepo *repository.UserRepository,
	fcmService ...service.FCMService,
) *UserUseCase {
	uc := &UserUseCase{
		DB:             db,
		Log:            logger,
		Validate:       validate,
		Viper:          viperConfig,
		UserRepository: userRepo,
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

func (u *UserUseCase) AdminListUsers(ctx context.Context, request *model.SearchAdminUsersRequest) ([]*model.UserResponse, *model.PageMetadata, error) {
	if request == nil {
		request = &model.SearchAdminUsersRequest{}
	}
	request.Role = strings.ToLower(strings.TrimSpace(request.Role))
	request.Search = strings.TrimSpace(request.Search)

	if err := u.Validate.Struct(request); err != nil {
		u.Log.Warnf("Invalid admin list users request: %v", err)
		return nil, nil, fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	if request.Page <= 0 {
		request.Page = 1
	}
	if request.Size <= 0 {
		request.Size = 10
	}
	if request.Size > 100 {
		request.Size = 100
	}
	if request.Page > 100000 || request.Page-1 > int(^uint(0)>>1)/request.Size {
		return nil, nil, fiber.NewError(fiber.StatusBadRequest, "page terlalu besar")
	}

	var users []entity.User
	total, err := u.UserRepository.FindAllUsers(u.DB.WithContext(ctx), &users, request.Page, request.Size, request.Search, request.Role)
	if err != nil {
		u.Log.Errorf("Failed to list users: %v", err)
		return nil, nil, fiber.NewError(fiber.StatusInternalServerError, "gagal mengambil daftar pengguna")
	}

	totalPage := int64(math.Ceil(float64(total) / float64(request.Size)))
	paging := &model.PageMetadata{
		Page:      request.Page,
		Size:      request.Size,
		TotalItem: total,
		TotalPage: totalPage,
	}

	return converter.UsersToResponses(users), paging, nil
}

func (u *UserUseCase) AdminGetUser(ctx context.Context, id string) (*model.UserResponse, error) {
	user := new(entity.User)
	if err := u.UserRepository.FindById(u.DB.WithContext(ctx), user, id); err != nil {
		u.Log.Warnf("User not found with id %s: %v", id, err)
		return nil, fiber.NewError(fiber.StatusNotFound, "pengguna tidak ditemukan")
	}

	return converter.UserToResponse(user), nil
}

func (u *UserUseCase) AdminUpdateUserPassword(ctx context.Context, id string, request *model.AdminUpdatePasswordRequest) (*model.UserResponse, error) {
	if request == nil {
		return nil, fiber.NewError(fiber.StatusBadRequest, "permintaan tidak valid")
	}
	if err := u.Validate.Struct(request); err != nil {
		u.Log.Warnf("Invalid admin update password request: %v", err)
		return nil, fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	if request.Password != request.ConfirmPassword {
		return nil, fiber.NewError(fiber.StatusBadRequest, "konfirmasi password tidak cocok")
	}

	user := new(entity.User)
	if err := u.UserRepository.FindById(u.DB.WithContext(ctx), user, id); err != nil {
		u.Log.Warnf("User not found with id %s: %v", id, err)
		return nil, fiber.NewError(fiber.StatusNotFound, "pengguna tidak ditemukan")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		u.Log.Errorf("Failed to hash password for user %s: %v", id, err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "gagal mengenkripsi password")
	}

	user.Password = string(hashedPassword)
	if err := u.UserRepository.Update(u.DB.WithContext(ctx), user); err != nil {
		u.Log.Errorf("Failed to update password for user %s: %v", id, err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "gagal memperbarui password pengguna")
	}

	return converter.UserToResponse(user), nil
}
