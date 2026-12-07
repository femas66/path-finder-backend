package repository

import (
	"errors"
	"math"
	"strings"
	"time"

	"haji-koding/path-finder/internal/entity"
	"haji-koding/path-finder/internal/model"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrInvitationNotConsumable = errors.New("invitation is not consumable")
	ErrInvitationNotRevocable  = errors.New("invitation is not revocable")
	ErrPageTooLarge            = errors.New("page terlalu besar")
)

type MitraInvitationRepository struct {
	Repository[entity.MitraInvitation]
	Log *logrus.Logger
}

func NewMitraInvitationRepository(log *logrus.Logger) *MitraInvitationRepository {
	return &MitraInvitationRepository{
		Log: log,
	}
}

func (r *MitraInvitationRepository) FindByID(db *gorm.DB, invitation *entity.MitraInvitation, id string) error {
	return db.Where("id = ?", id).Take(invitation).Error
}

func (r *MitraInvitationRepository) FindByCode(db *gorm.DB, invitation *entity.MitraInvitation, code string) error {
	return db.Where("code = ?", code).Take(invitation).Error
}

// FindByCodeForUpdate locks the invitation row for atomic claim verification inside a transaction.
func (r *MitraInvitationRepository) FindByCodeForUpdate(db *gorm.DB, invitation *entity.MitraInvitation, code string) error {
	return db.Clauses(clause.Locking{Strength: "UPDATE"}).Where("code = ?", code).Take(invitation).Error
}

// List applies consistent status, LIKE-escaped search, and pagination filters to count and page queries.
func (r *MitraInvitationRepository) List(db *gorm.DB, invitations *[]entity.MitraInvitation, req *model.ListMitraInvitationRequest, now time.Time) (int64, error) {
	query := db.Model(&entity.MitraInvitation{})

	page := 1
	size := 10
	if req != nil {
		switch req.Status {
		case entity.InvitationStatusActive:
			query = query.Where("status = ? AND expired_at > ?", entity.InvitationStatusActive, now)
		case entity.InvitationStatusExpired:
			query = query.Where("status = ? AND expired_at <= ?", entity.InvitationStatusActive, now)
		case entity.InvitationStatusUsed, entity.InvitationStatusRevoked:
			query = query.Where("status = ?", req.Status)
		}

		if req.Search != "" {
			escaped := strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(req.Search)
			pattern := "%" + escaped + "%"
			query = query.Where("(code ILIKE ? OR note ILIKE ?)", pattern, pattern)
		}

		if req.Page > 0 {
			page = req.Page
		}
		if req.Size > 0 {
			size = req.Size
		}
		if size > 100 {
			size = 100
		}
	}

	if page > 100000 || page-1 > math.MaxInt/size {
		return 0, ErrPageTooLarge
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return 0, err
	}

	err := query.Order("created_at DESC").Order("id ASC").Limit(size).Offset((page - 1) * size).Find(invitations).Error
	return total, err
}

func (r *MitraInvitationRepository) MarkUsed(db *gorm.DB, id string, userID string, now time.Time) error {
	result := db.Model(&entity.MitraInvitation{}).
		Where("id = ? AND status = ? AND expired_at > ?", id, entity.InvitationStatusActive, now).
		Updates(map[string]any{
			"status":     entity.InvitationStatusUsed,
			"used_by":    userID,
			"used_at":    now,
			"updated_at": now,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrInvitationNotConsumable
	}
	return nil
}

func (r *MitraInvitationRepository) Revoke(db *gorm.DB, id string, now time.Time) error {
	result := db.Model(&entity.MitraInvitation{}).
		Where("id = ? AND status = ? AND expired_at > ?", id, entity.InvitationStatusActive, now).
		Updates(map[string]any{
			"status":     entity.InvitationStatusRevoked,
			"updated_at": now,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrInvitationNotRevocable
	}
	return nil
}
