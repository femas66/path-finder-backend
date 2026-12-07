package test

import (
	"errors"
	"testing"
	"time"

	"haji-koding/path-finder/internal/config"
	"haji-koding/path-finder/internal/entity"
	"haji-koding/path-finder/internal/model"
	"haji-koding/path-finder/internal/repository"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestMitraInvitationRepository(t *testing.T) {
	viperConfig := config.NewViper()
	log := config.NewLogger()
	db := config.NewDatabase(viperConfig, log)

	require.NoError(t, db.AutoMigrate(&entity.User{}, &entity.MitraInvitation{}))

	cleanDB := func() {
		db.Exec("DELETE FROM applications")
		db.Exec("DELETE FROM jobs")
		db.Exec("DELETE FROM stories")
		db.Exec("DELETE FROM password_resets")
		db.Exec("DELETE FROM mitra_invitations")
		db.Exec("DELETE FROM users")
	}
	cleanDB()
	t.Cleanup(cleanDB)

	repo := repository.NewMitraInvitationRepository(log)

	createUser := func(name, email, role string) string {
		id := uuid.NewString()
		u := &entity.User{
			ID:       id,
			Name:     name,
			Email:    email,
			Password: "hashed-password",
			Role:     role,
		}
		require.NoError(t, db.Create(u).Error)
		return id
	}

	adminID := createUser("Admin Test", "admin-inv-repo@example.com", entity.RoleAdmin)
	mitraUserID := createUser("Mitra Test", "mitra-inv-repo@example.com", entity.RoleMitra)

	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

	t.Run("Create FindByID FindByCode and Duplicate Code", func(t *testing.T) {
		inv := &entity.MitraInvitation{
			ID:        uuid.NewString(),
			Code:      "102938",
			Note:      "PT Nusantara Tech",
			Status:    entity.InvitationStatusActive,
			CreatedBy: &adminID,
			ExpiredAt: now.Add(7 * 24 * time.Hour),
		}
		require.NoError(t, repo.Create(db, inv))

		var byCode entity.MitraInvitation
		require.NoError(t, repo.FindByCode(db, &byCode, "102938"))
		assert.Equal(t, inv.ID, byCode.ID)
		assert.Equal(t, "102938", byCode.Code)
		assert.Equal(t, "PT Nusantara Tech", byCode.Note)
		assert.Equal(t, entity.InvitationStatusActive, byCode.Status)
		require.NotNil(t, byCode.CreatedBy)
		assert.Equal(t, adminID, *byCode.CreatedBy)

		var byID entity.MitraInvitation
		require.NoError(t, repo.FindByID(db, &byID, inv.ID))
		assert.Equal(t, inv.Code, byID.Code)

		err := db.Transaction(func(tx *gorm.DB) error {
			var locked entity.MitraInvitation
			if err := repo.FindByCodeForUpdate(tx, &locked, "102938"); err != nil {
				return err
			}
			assert.Equal(t, inv.ID, locked.ID)
			return nil
		})
		require.NoError(t, err)

		dup := &entity.MitraInvitation{
			ID:        uuid.NewString(),
			Code:      "102938",
			Note:      "Duplicate code",
			Status:    entity.InvitationStatusActive,
			CreatedBy: &adminID,
			ExpiredAt: now.Add(24 * time.Hour),
		}
		err = repo.Create(db, dup)
		require.Error(t, err)

		var missing entity.MitraInvitation
		assert.ErrorIs(t, repo.FindByCode(db, &missing, "999999"), gorm.ErrRecordNotFound)
		assert.ErrorIs(t, repo.FindByID(db, &missing, uuid.NewString()), gorm.ErrRecordNotFound)
		assert.ErrorIs(t, repo.FindByCodeForUpdate(db, &missing, "999999"), gorm.ErrRecordNotFound)
	})

	t.Run("List Filter Status Pagination and Search Escaping", func(t *testing.T) {
		db.Exec("DELETE FROM mitra_invitations")

		usedAt := now.Add(-1 * time.Hour)
		invs := []entity.MitraInvitation{
			{
				ID:        "inv-active-1",
				Code:      "111111",
				Note:      "Alpha 100% Partner",
				Status:    entity.InvitationStatusActive,
				CreatedBy: &adminID,
				ExpiredAt: now.Add(48 * time.Hour),
				CreatedAt: now.Add(-5 * time.Minute),
			},
			{
				ID:        "inv-active-2",
				Code:      "222222",
				Note:      "Alpha 1000 Partner",
				Status:    entity.InvitationStatusActive,
				CreatedBy: &adminID,
				ExpiredAt: now.Add(24 * time.Hour),
				CreatedAt: now.Add(-4 * time.Minute),
			},
			{
				ID:        "inv-boundary-expired",
				Code:      "333333",
				Note:      "Exact_Boundary",
				Status:    entity.InvitationStatusActive,
				CreatedBy: &adminID,
				ExpiredAt: now,
				CreatedAt: now.Add(-3 * time.Minute),
			},
			{
				ID:        "inv-past-expired",
				Code:      "444444",
				Note:      "ExactXBoundary",
				Status:    entity.InvitationStatusActive,
				CreatedBy: &adminID,
				ExpiredAt: now.Add(-2 * time.Hour),
				CreatedAt: now.Add(-2 * time.Minute),
			},
			{
				ID:        "inv-used",
				Code:      "555555",
				Note:      `Path\Partner`,
				Status:    entity.InvitationStatusUsed,
				CreatedBy: &adminID,
				UsedBy:    &mitraUserID,
				UsedAt:    &usedAt,
				ExpiredAt: now.Add(-1 * time.Hour),
				CreatedAt: now.Add(-1 * time.Minute),
			},
			{
				ID:        "inv-revoked",
				Code:      "666666",
				Note:      "PathXPartner",
				Status:    entity.InvitationStatusRevoked,
				CreatedBy: &adminID,
				ExpiredAt: now.Add(10 * time.Hour),
				CreatedAt: now,
			},
		}
		for i := range invs {
			require.NoError(t, repo.Create(db, &invs[i]))
		}

		// Active excludes expired_at <= now, used, revoked
		var activeList []entity.MitraInvitation
		total, err := repo.List(db, &activeList, &model.ListMitraInvitationRequest{
			Page:   1,
			Size:   10,
			Status: entity.InvitationStatusActive,
		}, now)
		require.NoError(t, err)
		assert.Equal(t, int64(2), total)
		require.Len(t, activeList, 2)
		assert.Equal(t, "inv-active-2", activeList[0].ID)
		assert.Equal(t, "inv-active-1", activeList[1].ID)

		// Expired takes status='active' AND expired_at <= now
		var expiredList []entity.MitraInvitation
		total, err = repo.List(db, &expiredList, &model.ListMitraInvitationRequest{
			Page:   1,
			Size:   10,
			Status: entity.InvitationStatusExpired,
		}, now)
		require.NoError(t, err)
		assert.Equal(t, int64(2), total)
		require.Len(t, expiredList, 2)
		assert.Equal(t, "inv-past-expired", expiredList[0].ID)
		assert.Equal(t, "inv-boundary-expired", expiredList[1].ID)

		// Used
		var usedList []entity.MitraInvitation
		total, err = repo.List(db, &usedList, &model.ListMitraInvitationRequest{
			Page:   1,
			Size:   10,
			Status: entity.InvitationStatusUsed,
		}, now)
		require.NoError(t, err)
		assert.Equal(t, int64(1), total)
		require.Len(t, usedList, 1)
		assert.Equal(t, "inv-used", usedList[0].ID)

		// Revoked
		var revokedList []entity.MitraInvitation
		total, err = repo.List(db, &revokedList, &model.ListMitraInvitationRequest{
			Page:   1,
			Size:   10,
			Status: entity.InvitationStatusRevoked,
		}, now)
		require.NoError(t, err)
		assert.Equal(t, int64(1), total)
		require.Len(t, revokedList, 1)
		assert.Equal(t, "inv-revoked", revokedList[0].ID)

		// Pagination without status filter
		var page2 []entity.MitraInvitation
		total, err = repo.List(db, &page2, &model.ListMitraInvitationRequest{
			Page: 2,
			Size: 2,
		}, now)
		require.NoError(t, err)
		assert.Equal(t, int64(6), total)
		require.Len(t, page2, 2)
		assert.Equal(t, "inv-past-expired", page2[0].ID)
		assert.Equal(t, "inv-boundary-expired", page2[1].ID)

		// Search by code
		var codeSearch []entity.MitraInvitation
		total, err = repo.List(db, &codeSearch, &model.ListMitraInvitationRequest{
			Page:   1,
			Size:   10,
			Search: "3333",
		}, now)
		require.NoError(t, err)
		assert.Equal(t, int64(1), total)
		require.Len(t, codeSearch, 1)
		assert.Equal(t, "inv-boundary-expired", codeSearch[0].ID)

		// Search escapes % wildcard
		var percentSearch []entity.MitraInvitation
		total, err = repo.List(db, &percentSearch, &model.ListMitraInvitationRequest{
			Page:   1,
			Size:   10,
			Search: "100%",
		}, now)
		require.NoError(t, err)
		assert.Equal(t, int64(1), total)
		require.Len(t, percentSearch, 1)
		assert.Equal(t, "inv-active-1", percentSearch[0].ID)

		// Search escapes _ wildcard (case-insensitive)
		var underscoreSearch []entity.MitraInvitation
		total, err = repo.List(db, &underscoreSearch, &model.ListMitraInvitationRequest{
			Page:   1,
			Size:   10,
			Search: "exact_boundary",
		}, now)
		require.NoError(t, err)
		assert.Equal(t, int64(1), total)
		require.Len(t, underscoreSearch, 1)
		assert.Equal(t, "inv-boundary-expired", underscoreSearch[0].ID)

		// Search escapes backslash
		var slashSearch []entity.MitraInvitation
		total, err = repo.List(db, &slashSearch, &model.ListMitraInvitationRequest{
			Page:   1,
			Size:   10,
			Search: `path\partner`,
		}, now)
		require.NoError(t, err)
		assert.Equal(t, int64(1), total)
		require.Len(t, slashSearch, 1)
		assert.Equal(t, "inv-used", slashSearch[0].ID)
	})

	t.Run("MarkUsed Atomic Transition", func(t *testing.T) {
		db.Exec("DELETE FROM mitra_invitations")

		activeInv := &entity.MitraInvitation{
			ID:        "inv-mark-active",
			Code:      "700001",
			Note:      "Active to use",
			Status:    entity.InvitationStatusActive,
			CreatedBy: &adminID,
			ExpiredAt: now.Add(24 * time.Hour),
		}
		expiredInv := &entity.MitraInvitation{
			ID:        "inv-mark-expired",
			Code:      "700002",
			Note:      "Expired",
			Status:    entity.InvitationStatusActive,
			CreatedBy: &adminID,
			ExpiredAt: now,
		}
		revokedInv := &entity.MitraInvitation{
			ID:        "inv-mark-revoked",
			Code:      "700003",
			Note:      "Revoked",
			Status:    entity.InvitationStatusRevoked,
			CreatedBy: &adminID,
			ExpiredAt: now.Add(24 * time.Hour),
		}
		require.NoError(t, repo.Create(db, activeInv))
		require.NoError(t, repo.Create(db, expiredInv))
		require.NoError(t, repo.Create(db, revokedInv))

		// First MarkUsed succeeds
		require.NoError(t, repo.MarkUsed(db, activeInv.ID, mitraUserID, now))

		var updated entity.MitraInvitation
		require.NoError(t, repo.FindByID(db, &updated, activeInv.ID))
		assert.Equal(t, entity.InvitationStatusUsed, updated.Status)
		require.NotNil(t, updated.UsedBy)
		assert.Equal(t, mitraUserID, *updated.UsedBy)
		require.NotNil(t, updated.UsedAt)
		assert.True(t, updated.UsedAt.Equal(now))

		// Second MarkUsed fails with ErrInvitationNotConsumable
		err := repo.MarkUsed(db, activeInv.ID, mitraUserID, now.Add(time.Second))
		assert.True(t, errors.Is(err, repository.ErrInvitationNotConsumable))

		// Expired & revoked & missing fail with ErrInvitationNotConsumable
		assert.ErrorIs(t, repo.MarkUsed(db, expiredInv.ID, mitraUserID, now), repository.ErrInvitationNotConsumable)
		assert.ErrorIs(t, repo.MarkUsed(db, revokedInv.ID, mitraUserID, now), repository.ErrInvitationNotConsumable)
		assert.ErrorIs(t, repo.MarkUsed(db, "non-existent", mitraUserID, now), repository.ErrInvitationNotConsumable)
	})

	t.Run("Revoke Atomic Transition", func(t *testing.T) {
		db.Exec("DELETE FROM mitra_invitations")

		activeInv := &entity.MitraInvitation{
			ID:        "inv-rev-active",
			Code:      "800001",
			Note:      "Active to revoke",
			Status:    entity.InvitationStatusActive,
			CreatedBy: &adminID,
			ExpiredAt: now.Add(24 * time.Hour),
		}
		expiredInv := &entity.MitraInvitation{
			ID:        "inv-rev-expired",
			Code:      "800002",
			Note:      "Expired",
			Status:    entity.InvitationStatusActive,
			CreatedBy: &adminID,
			ExpiredAt: now,
		}
		usedInv := &entity.MitraInvitation{
			ID:        "inv-rev-used",
			Code:      "800003",
			Note:      "Already used",
			Status:    entity.InvitationStatusUsed,
			CreatedBy: &adminID,
			UsedBy:    &mitraUserID,
			ExpiredAt: now.Add(24 * time.Hour),
		}
		require.NoError(t, repo.Create(db, activeInv))
		require.NoError(t, repo.Create(db, expiredInv))
		require.NoError(t, repo.Create(db, usedInv))

		require.NoError(t, repo.Revoke(db, activeInv.ID, now))

		var updated entity.MitraInvitation
		require.NoError(t, repo.FindByID(db, &updated, activeInv.ID))
		assert.Equal(t, entity.InvitationStatusRevoked, updated.Status)

		// Second Revoke fails with ErrInvitationNotRevocable
		assert.ErrorIs(t, repo.Revoke(db, activeInv.ID, now), repository.ErrInvitationNotRevocable)
		// Expired, used, and missing fail with ErrInvitationNotRevocable
		assert.ErrorIs(t, repo.Revoke(db, expiredInv.ID, now), repository.ErrInvitationNotRevocable)
		assert.ErrorIs(t, repo.Revoke(db, usedInv.ID, now), repository.ErrInvitationNotRevocable)
		assert.ErrorIs(t, repo.Revoke(db, "non-existent", now), repository.ErrInvitationNotRevocable)
	})

	t.Run("List Rejects Oversized Page", func(t *testing.T) {
		var list []entity.MitraInvitation
		_, err := repo.List(db, &list, &model.ListMitraInvitationRequest{
			Page: 100001,
			Size: 10,
		}, now)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "page terlalu besar")
	})
}
