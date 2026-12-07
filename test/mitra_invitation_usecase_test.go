package test

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sync"
	"testing"
	"time"

	"haji-koding/path-finder/internal/authconfig"
	"haji-koding/path-finder/internal/config"
	"haji-koding/path-finder/internal/entity"
	"haji-koding/path-finder/internal/model"
	"haji-koding/path-finder/internal/repository"
	"haji-koding/path-finder/internal/usecase"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMitraInvitationUseCase(t *testing.T) {
	viperConfig := config.NewViper()
	if viperConfig.GetString("jwt.secret") == "" {
		viperConfig.Set("jwt.secret", "test-jwt-secret-mitra-invitation")
	}
	log := config.NewLogger()
	db := config.NewDatabase(viperConfig, log)
	validate := config.NewValidator()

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

	invRepo := repository.NewMitraInvitationRepository(log)
	userRepo := repository.NewUserRepository(log)
	uc := usecase.NewMitraInvitationUseCase(db, log, validate, viperConfig, invRepo, userRepo)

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

	adminID := createUser("Admin Test", "admin-inv-uc@example.com", entity.RoleAdmin)
	ctx := context.Background()

	assertFiberError := func(t *testing.T, err error, expectedCode int, expectedMsgSubstr ...string) {
		t.Helper()
		require.Error(t, err)
		var fiberErr *fiber.Error
		require.True(t, errors.As(err, &fiberErr), "expected *fiber.Error, got %T: %v", err, err)
		assert.Equal(t, expectedCode, fiberErr.Code)
		for _, substr := range expectedMsgSubstr {
			assert.Contains(t, fiberErr.Message, substr)
		}
	}

	t.Run("Create default 7 days, custom 30 days, and reject >365", func(t *testing.T) {
		before := time.Now()
		res, err := uc.Create(ctx, adminID, &model.CreateMitraInvitationRequest{
			Note: "PT Maju Bersama",
		})
		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Regexp(t, regexp.MustCompile(`^[0-9]{6}$`), res.Code)
		assert.Equal(t, entity.InvitationStatusActive, res.Status)
		assert.Equal(t, "PT Maju Bersama", res.Note)
		require.NotNil(t, res.CreatedBy)
		assert.Equal(t, adminID, *res.CreatedBy)
		assert.WithinDuration(t, before.Add(7*24*time.Hour), res.ExpiredAt, 2*time.Minute)

		res30, err := uc.Create(ctx, adminID, &model.CreateMitraInvitationRequest{
			Note:          "PT Custom 30",
			ExpiresInDays: 30,
		})
		require.NoError(t, err)
		assert.Regexp(t, regexp.MustCompile(`^[0-9]{6}$`), res30.Code)
		assert.WithinDuration(t, before.Add(30*24*time.Hour), res30.ExpiredAt, 2*time.Minute)

		_, err = uc.Create(ctx, adminID, &model.CreateMitraInvitationRequest{
			Note:          "Too Long",
			ExpiresInDays: 366,
		})
		assertFiberError(t, err, fiber.StatusBadRequest)
	})

	t.Run("List pagination and status filter including expired", func(t *testing.T) {
		db.Exec("DELETE FROM mitra_invitations")

		now := time.Now()
		usedAt := now.Add(-1 * time.Hour)
		otherUserID := createUser("Used Mitra", "used-list@example.com", entity.RoleMitra)

		seed := []entity.MitraInvitation{
			{
				ID:        uuid.NewString(),
				Code:      "100001",
				Note:      "Active 1",
				Status:    entity.InvitationStatusActive,
				CreatedBy: &adminID,
				ExpiredAt: now.Add(24 * time.Hour),
			},
			{
				ID:        uuid.NewString(),
				Code:      "100002",
				Note:      "Active 2",
				Status:    entity.InvitationStatusActive,
				CreatedBy: &adminID,
				ExpiredAt: now.Add(48 * time.Hour),
			},
			{
				ID:        uuid.NewString(),
				Code:      "100003",
				Note:      "Used 1",
				Status:    entity.InvitationStatusUsed,
				CreatedBy: &adminID,
				UsedBy:    &otherUserID,
				UsedAt:    &usedAt,
				ExpiredAt: now.Add(24 * time.Hour),
			},
			{
				ID:        uuid.NewString(),
				Code:      "100004",
				Note:      "Revoked 1",
				Status:    entity.InvitationStatusRevoked,
				CreatedBy: &adminID,
				ExpiredAt: now.Add(24 * time.Hour),
			},
			{
				ID:        uuid.NewString(),
				Code:      "100005",
				Note:      "Expired 1",
				Status:    entity.InvitationStatusActive,
				CreatedBy: &adminID,
				ExpiredAt: now.Add(-2 * time.Hour),
			},
		}
		for i := range seed {
			require.NoError(t, db.Create(&seed[i]).Error)
		}

		// Pagination: page 1 size 2 of 5 total
		items, paging, err := uc.List(ctx, &model.ListMitraInvitationRequest{
			Page: 1,
			Size: 2,
		})
		require.NoError(t, err)
		assert.Len(t, items, 2)
		assert.Equal(t, 1, paging.Page)
		assert.Equal(t, 2, paging.Size)
		assert.Equal(t, int64(5), paging.TotalItem)
		assert.Equal(t, int64(3), paging.TotalPage)

		// Filter expired
		expiredItems, expiredPaging, err := uc.List(ctx, &model.ListMitraInvitationRequest{
			Status: entity.InvitationStatusExpired,
		})
		require.NoError(t, err)
		require.Len(t, expiredItems, 1)
		assert.Equal(t, "100005", expiredItems[0].Code)
		assert.Equal(t, entity.InvitationStatusExpired, expiredItems[0].Status)
		assert.Equal(t, int64(1), expiredPaging.TotalItem)

		// Filter active (should exclude expired)
		activeItems, activePaging, err := uc.List(ctx, &model.ListMitraInvitationRequest{
			Status: entity.InvitationStatusActive,
		})
		require.NoError(t, err)
		assert.Len(t, activeItems, 2)
		assert.Equal(t, int64(2), activePaging.TotalItem)

		// Filter revoked
		revokedItems, _, err := uc.List(ctx, &model.ListMitraInvitationRequest{
			Status: entity.InvitationStatusRevoked,
		})
		require.NoError(t, err)
		require.Len(t, revokedItems, 1)
		assert.Equal(t, "100004", revokedItems[0].Code)
	})

	t.Run("Revoke active, not found 404, used/revoked/expired 400", func(t *testing.T) {
		db.Exec("DELETE FROM mitra_invitations")

		now := time.Now()
		usedAt := now.Add(-10 * time.Minute)
		usedUserID := createUser("Used Revoke", "used-revoke@example.com", entity.RoleMitra)

		activeInv := &entity.MitraInvitation{
			ID:        uuid.NewString(),
			Code:      "200001",
			Note:      "Active Revoke",
			Status:    entity.InvitationStatusActive,
			CreatedBy: &adminID,
			ExpiredAt: now.Add(24 * time.Hour),
		}
		usedInv := &entity.MitraInvitation{
			ID:        uuid.NewString(),
			Code:      "200002",
			Note:      "Used Revoke",
			Status:    entity.InvitationStatusUsed,
			CreatedBy: &adminID,
			UsedBy:    &usedUserID,
			UsedAt:    &usedAt,
			ExpiredAt: now.Add(24 * time.Hour),
		}
		expiredInv := &entity.MitraInvitation{
			ID:        uuid.NewString(),
			Code:      "200003",
			Note:      "Expired Revoke",
			Status:    entity.InvitationStatusActive,
			CreatedBy: &adminID,
			ExpiredAt: now.Add(-1 * time.Hour),
		}
		require.NoError(t, db.Create(activeInv).Error)
		require.NoError(t, db.Create(usedInv).Error)
		require.NoError(t, db.Create(expiredInv).Error)

		// Revoke active -> succeeds
		revokedRes, err := uc.Revoke(ctx, activeInv.ID)
		require.NoError(t, err)
		assert.Equal(t, entity.InvitationStatusRevoked, revokedRes.Status)

		// Revoke already revoked -> 400
		_, err = uc.Revoke(ctx, activeInv.ID)
		assertFiberError(t, err, fiber.StatusBadRequest)

		// Revoke used -> 400
		_, err = uc.Revoke(ctx, usedInv.ID)
		assertFiberError(t, err, fiber.StatusBadRequest)

		// Revoke expired -> 400
		_, err = uc.Revoke(ctx, expiredInv.ID)
		assertFiberError(t, err, fiber.StatusBadRequest)

		// Revoke not found -> 404
		_, err = uc.Revoke(ctx, uuid.NewString())
		assertFiberError(t, err, fiber.StatusNotFound)
	})

	t.Run("Verify whitespace trim, active, invalid format, not found, used, revoked, expired", func(t *testing.T) {
		db.Exec("DELETE FROM mitra_invitations")

		now := time.Now()
		usedAt := now.Add(-5 * time.Minute)
		usedUserID := createUser("Used Verify", "used-verify@example.com", entity.RoleMitra)

		require.NoError(t, db.Create(&entity.MitraInvitation{
			ID:        uuid.NewString(),
			Code:      "012345",
			Note:      "PT Verify Active",
			Status:    entity.InvitationStatusActive,
			CreatedBy: &adminID,
			ExpiredAt: now.Add(24 * time.Hour),
		}).Error)
		require.NoError(t, db.Create(&entity.MitraInvitation{
			ID:        uuid.NewString(),
			Code:      "300001",
			Note:      "Used",
			Status:    entity.InvitationStatusUsed,
			CreatedBy: &adminID,
			UsedBy:    &usedUserID,
			UsedAt:    &usedAt,
			ExpiredAt: now.Add(24 * time.Hour),
		}).Error)
		require.NoError(t, db.Create(&entity.MitraInvitation{
			ID:        uuid.NewString(),
			Code:      "300002",
			Note:      "Revoked",
			Status:    entity.InvitationStatusRevoked,
			CreatedBy: &adminID,
			ExpiredAt: now.Add(24 * time.Hour),
		}).Error)
		require.NoError(t, db.Create(&entity.MitraInvitation{
			ID:        uuid.NewString(),
			Code:      "300003",
			Note:      "Expired",
			Status:    entity.InvitationStatusActive,
			CreatedBy: &adminID,
			ExpiredAt: now.Add(-1 * time.Hour),
		}).Error)

		// Valid with surrounding whitespace
		res, err := uc.Verify(ctx, &model.VerifyMitraInvitationRequest{Code: " 012345 "})
		require.NoError(t, err)
		assert.True(t, res.Valid)
		assert.Equal(t, "012345", res.Code)
		assert.Equal(t, "PT Verify Active", res.Note)

		// Invalid formats -> 400
		_, err = uc.Verify(ctx, &model.VerifyMitraInvitationRequest{Code: "12345"})
		assertFiberError(t, err, fiber.StatusBadRequest)

		_, err = uc.Verify(ctx, &model.VerifyMitraInvitationRequest{Code: "12A456"})
		assertFiberError(t, err, fiber.StatusBadRequest)

		// Not found -> 400
		_, err = uc.Verify(ctx, &model.VerifyMitraInvitationRequest{Code: "999999"})
		assertFiberError(t, err, fiber.StatusBadRequest)

		// Used -> 400 with exact message
		_, err = uc.Verify(ctx, &model.VerifyMitraInvitationRequest{Code: "300001"})
		assertFiberError(t, err, fiber.StatusBadRequest, "Kode undangan sudah digunakan")

		// Revoked -> 400 with exact message
		_, err = uc.Verify(ctx, &model.VerifyMitraInvitationRequest{Code: "300002"})
		assertFiberError(t, err, fiber.StatusBadRequest, "Kode undangan telah dibatalkan oleh admin")

		// Expired -> 400 with exact message
		_, err = uc.Verify(ctx, &model.VerifyMitraInvitationRequest{Code: "300003"})
		assertFiberError(t, err, fiber.StatusBadRequest, "Kode undangan telah kedaluwarsa")
	})

	t.Run("Claim duplicate email 409 preserves active invitation and allows retry", func(t *testing.T) {
		db.Exec("DELETE FROM mitra_invitations")

		_ = createUser("Existing User", "dup-mitra@example.com", entity.RoleMahasiswa)
		inv := &entity.MitraInvitation{
			ID:        uuid.NewString(),
			Code:      "400001",
			Note:      "PT Retry Mitra",
			Status:    entity.InvitationStatusActive,
			CreatedBy: &adminID,
			ExpiredAt: time.Now().Add(24 * time.Hour),
		}
		require.NoError(t, db.Create(inv).Error)

		// Attempt claim with duplicate email (with mixed case & spaces) -> 409
		_, err := uc.Claim(ctx, &model.ClaimMitraInvitationRequest{
			Code:            " 400001 ",
			Email:           " DUP-MITRA@example.com ",
			Password:        "secret123",
			ConfirmPassword: "secret123",
		})
		assertFiberError(t, err, fiber.StatusConflict)

		// Verify invitation is STILL active
		var checkInv entity.MitraInvitation
		require.NoError(t, invRepo.FindByID(db, &checkInv, inv.ID))
		assert.Equal(t, entity.InvitationStatusActive, checkInv.Status)
		assert.Nil(t, checkInv.UsedBy)

		// Retry with a new email -> succeeds
		claimRes, err := uc.Claim(ctx, &model.ClaimMitraInvitationRequest{
			Code:            "400001",
			Email:           "fresh-mitra@example.com",
			Password:        "secret123",
			ConfirmPassword: "secret123",
		})
		require.NoError(t, err)
		assert.Equal(t, "onboarding_profile", claimRes.NextStep)
		assert.Equal(t, entity.RoleMitra, claimRes.User.Role)
		assert.False(t, claimRes.User.IsProfileCompleted)
		assert.Equal(t, "PT Retry Mitra", claimRes.User.Name)
		assert.Equal(t, "fresh-mitra@example.com", claimRes.User.Email)
		assert.NotEmpty(t, claimRes.Token)

		// Validate JWT token
		secret, err := authconfig.JWTSecret(viperConfig)
		require.NoError(t, err)
		parsed, err := jwt.Parse(claimRes.Token, func(token *jwt.Token) (any, error) {
			return []byte(secret), nil
		})
		require.NoError(t, err)
		require.True(t, parsed.Valid)
		claims, ok := parsed.Claims.(jwt.MapClaims)
		require.True(t, ok)
		assert.Equal(t, claimRes.User.ID, claims["user_id"])
		assert.Equal(t, entity.RoleMitra, claims["role"])

		// Verify invitation is now used
		require.NoError(t, invRepo.FindByID(db, &checkInv, inv.ID))
		assert.Equal(t, entity.InvitationStatusUsed, checkInv.Status)
		require.NotNil(t, checkInv.UsedBy)
		assert.Equal(t, claimRes.User.ID, *checkInv.UsedBy)
		assert.NotNil(t, checkInv.UsedAt)
	})

	t.Run("Claim concurrent 5 goroutines exactly 1 succeeds and 4 fail with 400", func(t *testing.T) {
		db.Exec("DELETE FROM mitra_invitations")

		inv := &entity.MitraInvitation{
			ID:        uuid.NewString(),
			Code:      "500001",
			Note:      "PT Concurrent",
			Status:    entity.InvitationStatusActive,
			CreatedBy: &adminID,
			ExpiredAt: time.Now().Add(24 * time.Hour),
		}
		require.NoError(t, db.Create(inv).Error)

		const workers = 5
		var wg sync.WaitGroup
		wg.Add(workers)

		type result struct {
			res *model.ClaimMitraInvitationResponse
			err error
		}
		results := make(chan result, workers)

		for i := 0; i < workers; i++ {
			go func(idx int) {
				defer wg.Done()
				res, err := uc.Claim(ctx, &model.ClaimMitraInvitationRequest{
					Code:            "500001",
					Email:           fmt.Sprintf("concurrent-mitra-%d@example.com", idx),
					Password:        "secret123",
					ConfirmPassword: "secret123",
				})
				results <- result{res: res, err: err}
			}(i)
		}

		wg.Wait()
		close(results)

		successCount := 0
		fail400Count := 0
		for r := range results {
			if r.err == nil {
				successCount++
				require.NotNil(t, r.res)
				assert.NotEmpty(t, r.res.Token)
				assert.Equal(t, "onboarding_profile", r.res.NextStep)
			} else {
				var fiberErr *fiber.Error
				if errors.As(r.err, &fiberErr) && fiberErr.Code == fiber.StatusBadRequest {
					fail400Count++
				} else {
					t.Errorf("unexpected error from concurrent claim: %v", r.err)
				}
			}
		}

		assert.Equal(t, 1, successCount)
		assert.Equal(t, 4, fail400Count)

		var createdUsersCount int64
		require.NoError(t, db.Model(&entity.User{}).Where("email LIKE ?", "concurrent-mitra-%@example.com").Count(&createdUsersCount).Error)
		assert.Equal(t, int64(1), createdUsersCount)
	})

	t.Run("List rejects oversized page with 400", func(t *testing.T) {
		_, _, err := uc.List(ctx, &model.ListMitraInvitationRequest{
			Page: 100001,
			Size: 10,
		})
		assertFiberError(t, err, fiber.StatusBadRequest, "page terlalu besar")
	})

	t.Run("Claim fails fast on missing jwt.secret without consuming invitation or creating user", func(t *testing.T) {
		db.Exec("DELETE FROM mitra_invitations")

		inv := &entity.MitraInvitation{
			ID:        uuid.NewString(),
			Code:      "600001",
			Note:      "PT No Secret",
			Status:    entity.InvitationStatusActive,
			CreatedBy: &adminID,
			ExpiredAt: time.Now().Add(24 * time.Hour),
		}
		require.NoError(t, db.Create(inv).Error)

		emptyViper := viper.New()
		ucNoJWT := usecase.NewMitraInvitationUseCase(db, log, validate, emptyViper, invRepo, userRepo)

		_, err := ucNoJWT.Claim(ctx, &model.ClaimMitraInvitationRequest{
			Code:            "600001",
			Email:           "no-secret-mitra@example.com",
			Password:        "secret123",
			ConfirmPassword: "secret123",
		})
		assertFiberError(t, err, fiber.StatusInternalServerError, "konfigurasi autentikasi tidak tersedia")

		var unchanged entity.MitraInvitation
		require.NoError(t, db.Where("id = ?", inv.ID).Take(&unchanged).Error)
		assert.Equal(t, entity.InvitationStatusActive, unchanged.Status)
		assert.Nil(t, unchanged.UsedBy)
		assert.Nil(t, unchanged.UsedAt)

		var userCount int64
		require.NoError(t, db.Model(&entity.User{}).Where("email = ?", "no-secret-mitra@example.com").Count(&userCount).Error)
		assert.Equal(t, int64(0), userCount)
	})
}
