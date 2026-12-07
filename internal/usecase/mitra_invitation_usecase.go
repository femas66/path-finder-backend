package usecase

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"haji-koding/path-finder/internal/authconfig"
	"haji-koding/path-finder/internal/entity"
	"haji-koding/path-finder/internal/model"
	"haji-koding/path-finder/internal/model/converter"
	"haji-koding/path-finder/internal/repository"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	defaultInvitationExpiryDays = 7
	maxCodeGenerationAttempts   = 10
	claimNextStepOnboarding     = "onboarding_profile"
)

// MitraInvitationUseCase orchestrates admin invitation management and mitra onboarding claims.
type MitraInvitationUseCase struct {
	DB             *gorm.DB
	Log            *logrus.Logger
	Validate       *validator.Validate
	Viper          *viper.Viper
	InvitationRepo *repository.MitraInvitationRepository
	UserRepo       *repository.UserRepository
}

// NewMitraInvitationUseCase constructs a MitraInvitationUseCase with its required dependencies.
func NewMitraInvitationUseCase(
	db *gorm.DB,
	log *logrus.Logger,
	validate *validator.Validate,
	viper *viper.Viper,
	invitationRepo *repository.MitraInvitationRepository,
	userRepo *repository.UserRepository,
) *MitraInvitationUseCase {
	return &MitraInvitationUseCase{
		DB:             db,
		Log:            log,
		Validate:       validate,
		Viper:          viper,
		InvitationRepo: invitationRepo,
		UserRepo:       userRepo,
	}
}

func generateSixDigitCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return true
	}
	return strings.Contains(err.Error(), "23505")
}

func validateActiveInvitation(inv *entity.MitraInvitation, now time.Time) error {
	switch inv.EffectiveStatus(now) {
	case entity.InvitationStatusActive:
		return nil
	case entity.InvitationStatusUsed:
		return fiber.NewError(fiber.StatusBadRequest, "Kode undangan sudah digunakan")
	case entity.InvitationStatusRevoked:
		return fiber.NewError(fiber.StatusBadRequest, "Kode undangan telah dibatalkan oleh admin")
	case entity.InvitationStatusExpired:
		return fiber.NewError(fiber.StatusBadRequest, "Kode undangan telah kedaluwarsa")
	default:
		return fiber.NewError(fiber.StatusBadRequest, "Kode undangan tidak valid")
	}
}

func deriveMitraName(note, email string) string {
	if trimmed := strings.TrimSpace(note); trimmed != "" {
		return trimmed
	}
	localPart, _, _ := strings.Cut(email, "@")
	if localPart != "" {
		return localPart
	}
	return "Mitra"
}

// Create generates a unique 6-digit mitra invitation code with configurable expiration.
func (u *MitraInvitationUseCase) Create(ctx context.Context, adminID string, req *model.CreateMitraInvitationRequest) (*model.MitraInvitationResponse, error) {
	if req == nil {
		req = &model.CreateMitraInvitationRequest{}
	}
	req.Note = strings.TrimSpace(req.Note)

	if err := u.Validate.Struct(req); err != nil {
		return nil, fiber.NewError(fiber.StatusBadRequest, formatValidationError(err))
	}

	expiresInDays := req.ExpiresInDays
	if expiresInDays <= 0 {
		expiresInDays = defaultInvitationExpiryDays
	}

	var createdBy *string
	if trimmedAdminID := strings.TrimSpace(adminID); trimmedAdminID != "" {
		createdBy = &trimmedAdminID
	}

	now := time.Now()
	expiredAt := now.Add(time.Duration(expiresInDays) * 24 * time.Hour)

	for attempt := 0; attempt < maxCodeGenerationAttempts; attempt++ {
		code, err := generateSixDigitCode()
		if err != nil {
			u.Log.WithError(err).Error("Failed to generate 6-digit invitation code")
			return nil, fiber.NewError(fiber.StatusInternalServerError, "gagal membuat kode undangan")
		}

		inv := &entity.MitraInvitation{
			ID:        uuid.NewString(),
			Code:      code,
			Note:      req.Note,
			Status:    entity.InvitationStatusActive,
			CreatedBy: createdBy,
			ExpiredAt: expiredAt,
		}

		if err := u.InvitationRepo.Create(u.DB.WithContext(ctx), inv); err != nil {
			if isUniqueViolation(err) {
				continue
			}
			u.Log.WithError(err).Error("Failed to persist mitra invitation")
			return nil, fiber.NewError(fiber.StatusInternalServerError, "gagal menyimpan kode undangan")
		}

		return converter.MitraInvitationToResponse(inv, now), nil
	}

	u.Log.Error("Exhausted attempts generating unique 6-digit invitation code")
	return nil, fiber.NewError(fiber.StatusInternalServerError, "gagal membuat kode undangan unik")
}

// List returns paginated mitra invitations filtered by effective status and search query.
func (u *MitraInvitationUseCase) List(ctx context.Context, req *model.ListMitraInvitationRequest) ([]model.MitraInvitationResponse, *model.PageMetadata, error) {
	if req == nil {
		req = &model.ListMitraInvitationRequest{}
	}
	req.Status = strings.TrimSpace(req.Status)
	req.Search = strings.TrimSpace(req.Search)

	if err := u.Validate.Struct(req); err != nil {
		return nil, nil, fiber.NewError(fiber.StatusBadRequest, formatValidationError(err))
	}

	page := req.Page
	if page <= 0 {
		page = 1
	}
	size := req.Size
	if size <= 0 {
		size = 10
	}
	if size > 100 {
		size = 100
	}

	now := time.Now()
	var invitations []entity.MitraInvitation
	total, err := u.InvitationRepo.List(u.DB.WithContext(ctx), &invitations, req, now)
	if err != nil {
		if errors.Is(err, repository.ErrPageTooLarge) {
			return nil, nil, fiber.NewError(fiber.StatusBadRequest, "page terlalu besar")
		}
		u.Log.WithError(err).Error("Failed to list mitra invitations")
		return nil, nil, fiber.NewError(fiber.StatusInternalServerError, "gagal mengambil daftar kode undangan")
	}

	totalPage := total / int64(size)
	if total%int64(size) != 0 {
		totalPage++
	}

	paging := &model.PageMetadata{
		Page:      page,
		Size:      size,
		TotalItem: total,
		TotalPage: totalPage,
	}
	return converter.MitraInvitationsToResponses(invitations, now), paging, nil
}

// Revoke cancels an active, unexpired invitation by ID.
func (u *MitraInvitationUseCase) Revoke(ctx context.Context, id string) (*model.MitraInvitationResponse, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, fiber.NewError(fiber.StatusBadRequest, "id undangan wajib diisi")
	}

	db := u.DB.WithContext(ctx)
	var inv entity.MitraInvitation
	if err := u.InvitationRepo.FindByID(db, &inv, id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fiber.NewError(fiber.StatusNotFound, "kode undangan tidak ditemukan")
		}
		u.Log.WithError(err).Error("Failed to find mitra invitation for revoke")
		return nil, fiber.NewError(fiber.StatusInternalServerError, "gagal mengambil kode undangan")
	}

	now := time.Now()
	if err := validateActiveInvitation(&inv, now); err != nil {
		return nil, err
	}

	if err := u.InvitationRepo.Revoke(db, inv.ID, now); err != nil {
		if errors.Is(err, repository.ErrInvitationNotRevocable) {
			return nil, fiber.NewError(fiber.StatusBadRequest, "kode undangan tidak dapat dibatalkan")
		}
		u.Log.WithError(err).Error("Failed to revoke mitra invitation")
		return nil, fiber.NewError(fiber.StatusInternalServerError, "gagal membatalkan kode undangan")
	}

	inv.Status = entity.InvitationStatusRevoked
	inv.UpdatedAt = now
	return converter.MitraInvitationToResponse(&inv, now), nil
}

// Verify checks whether a 6-digit invitation code is valid and active.
func (u *MitraInvitationUseCase) Verify(ctx context.Context, req *model.VerifyMitraInvitationRequest) (*model.VerifyMitraInvitationResponse, error) {
	if req == nil {
		return nil, fiber.NewError(fiber.StatusBadRequest, "permintaan tidak valid")
	}
	req.Code = strings.TrimSpace(req.Code)

	if err := u.Validate.Struct(req); err != nil {
		return nil, fiber.NewError(fiber.StatusBadRequest, formatValidationError(err))
	}

	var inv entity.MitraInvitation
	if err := u.InvitationRepo.FindByCode(u.DB.WithContext(ctx), &inv, req.Code); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fiber.NewError(fiber.StatusBadRequest, "Kode undangan tidak ditemukan")
		}
		u.Log.WithError(err).Error("Failed to verify mitra invitation")
		return nil, fiber.NewError(fiber.StatusInternalServerError, "gagal memverifikasi kode undangan")
	}

	if err := validateActiveInvitation(&inv, time.Now()); err != nil {
		return nil, err
	}

	return &model.VerifyMitraInvitationResponse{
		Valid:     true,
		Code:      inv.Code,
		Note:      inv.Note,
		ExpiredAt: inv.ExpiredAt,
	}, nil
}

// Claim atomically validates and consumes an invitation code to register a new mitra user.
func (u *MitraInvitationUseCase) Claim(ctx context.Context, req *model.ClaimMitraInvitationRequest) (*model.ClaimMitraInvitationResponse, error) {
	if req == nil {
		return nil, fiber.NewError(fiber.StatusBadRequest, "permintaan tidak valid")
	}
	req.Code = strings.TrimSpace(req.Code)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	if err := u.Validate.Struct(req); err != nil {
		return nil, fiber.NewError(fiber.StatusBadRequest, formatValidationError(err))
	}

	if _, err := authconfig.JWTSecret(u.Viper); err != nil {
		u.Log.Error(err)
		return nil, fiber.NewError(fiber.StatusInternalServerError, "konfigurasi autentikasi tidak tersedia")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		u.Log.WithError(err).Error("Failed to hash password during mitra claim")
		return nil, fiber.NewError(fiber.StatusInternalServerError, "gagal mengenkripsi password")
	}

	var createdUser entity.User
	txErr := u.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var inv entity.MitraInvitation
		if err := u.InvitationRepo.FindByCodeForUpdate(tx, &inv, req.Code); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fiber.NewError(fiber.StatusBadRequest, "Kode undangan tidak ditemukan")
			}
			u.Log.WithError(err).Error("Failed to lock mitra invitation for claim")
			return fiber.NewError(fiber.StatusInternalServerError, "gagal memproses kode undangan")
		}

		now := time.Now()
		if err := validateActiveInvitation(&inv, now); err != nil {
			return err
		}

		total, err := u.UserRepo.CountByEmail(tx, req.Email)
		if err != nil {
			u.Log.WithError(err).Error("Failed to check email uniqueness during mitra claim")
			return fiber.NewError(fiber.StatusInternalServerError, "terjadi kesalahan pada server")
		}
		if total > 0 {
			return fiber.NewError(fiber.StatusConflict, "email sudah terdaftar")
		}

		createdUser = entity.User{
			ID:                 uuid.NewString(),
			Name:               deriveMitraName(inv.Note, req.Email),
			Email:              req.Email,
			Password:           string(hashedPassword),
			Role:               entity.RoleMitra,
			IsProfileCompleted: false,
		}

		if err := u.UserRepo.Create(tx, &createdUser); err != nil {
			if isUniqueViolation(err) {
				return fiber.NewError(fiber.StatusConflict, "email sudah terdaftar")
			}
			u.Log.WithError(err).Error("Failed to create mitra user during claim")
			return fiber.NewError(fiber.StatusInternalServerError, "gagal menyimpan akun mitra")
		}

		if err := u.InvitationRepo.MarkUsed(tx, inv.ID, createdUser.ID, now); err != nil {
			if errors.Is(err, repository.ErrInvitationNotConsumable) {
				return fiber.NewError(fiber.StatusBadRequest, "Kode undangan tidak dapat digunakan")
			}
			u.Log.WithError(err).Error("Failed to mark mitra invitation as used")
			return fiber.NewError(fiber.StatusInternalServerError, "gagal menggunakan kode undangan")
		}

		return nil
	})
	if txErr != nil {
		return nil, txErr
	}

	token, err := authconfig.GenerateToken(u.Viper, &createdUser)
	if err != nil {
		u.Log.WithError(err).Error("Failed to generate JWT token after mitra claim")
		return nil, fiber.NewError(fiber.StatusInternalServerError, "gagal membuat token autentikasi")
	}

	return &model.ClaimMitraInvitationResponse{
		Token:    token,
		User:     *converter.UserToResponse(&createdUser),
		NextStep: claimNextStepOnboarding,
	}, nil
}
