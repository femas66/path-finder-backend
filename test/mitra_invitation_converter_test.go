package test

import (
	"encoding/json"
	"testing"
	"time"

	"haji-koding/path-finder/internal/config"
	"haji-koding/path-finder/internal/entity"
	"haji-koding/path-finder/internal/model"
	"haji-koding/path-finder/internal/model/converter"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMitraInvitationConverter(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	past := now.Add(-1 * time.Hour)
	future := now.Add(24 * time.Hour)

	t.Run("EffectiveStatus", func(t *testing.T) {
		activeValid := &entity.MitraInvitation{
			Status:    entity.InvitationStatusActive,
			ExpiredAt: future,
		}
		assert.Equal(t, entity.InvitationStatusActive, activeValid.EffectiveStatus(now))

		activeBoundary := &entity.MitraInvitation{
			Status:    entity.InvitationStatusActive,
			ExpiredAt: now,
		}
		assert.Equal(t, entity.InvitationStatusActive, activeBoundary.EffectiveStatus(now))

		activeExpired := &entity.MitraInvitation{
			Status:    entity.InvitationStatusActive,
			ExpiredAt: past,
		}
		assert.Equal(t, entity.InvitationStatusExpired, activeExpired.EffectiveStatus(now))

		usedPastExpiry := &entity.MitraInvitation{
			Status:    entity.InvitationStatusUsed,
			ExpiredAt: past,
		}
		assert.Equal(t, entity.InvitationStatusUsed, usedPastExpiry.EffectiveStatus(now))

		revokedPastExpiry := &entity.MitraInvitation{
			Status:    entity.InvitationStatusRevoked,
			ExpiredAt: past,
		}
		assert.Equal(t, entity.InvitationStatusRevoked, revokedPastExpiry.EffectiveStatus(now))
	})

	t.Run("MitraInvitationToResponse", func(t *testing.T) {
		assert.Nil(t, converter.MitraInvitationToResponse(nil, now))

		createdBy := "admin-1"
		usedBy := "mitra-1"
		usedAt := now.Add(-10 * time.Minute)
		inv := &entity.MitraInvitation{
			ID:        "inv-1",
			Code:      "048291",
			Note:      "PT Maju Bersama",
			Status:    entity.InvitationStatusUsed,
			CreatedBy: &createdBy,
			UsedBy:    &usedBy,
			ExpiredAt: future,
			UsedAt:    &usedAt,
			CreatedAt: now.Add(-2 * time.Hour),
			UpdatedAt: usedAt,
		}

		res := converter.MitraInvitationToResponse(inv, now)
		require.NotNil(t, res)
		assert.Equal(t, "inv-1", res.ID)
		assert.Equal(t, "048291", res.Code)
		assert.Equal(t, "PT Maju Bersama", res.Note)
		assert.Equal(t, entity.InvitationStatusUsed, res.Status)
		require.NotNil(t, res.CreatedBy)
		assert.Equal(t, "admin-1", *res.CreatedBy)
		require.NotNil(t, res.UsedBy)
		assert.Equal(t, "mitra-1", *res.UsedBy)
		assert.Equal(t, future, res.ExpiredAt)
		require.NotNil(t, res.UsedAt)
		assert.Equal(t, usedAt, *res.UsedAt)
		assert.Equal(t, inv.CreatedAt, res.CreatedAt)
		assert.Equal(t, inv.UpdatedAt, res.UpdatedAt)

		expiredInv := &entity.MitraInvitation{
			ID:        "inv-2",
			Code:      "123456",
			Status:    entity.InvitationStatusActive,
			ExpiredAt: past,
		}
		expiredRes := converter.MitraInvitationToResponse(expiredInv, now)
		require.NotNil(t, expiredRes)
		assert.Equal(t, entity.InvitationStatusExpired, expiredRes.Status)
		assert.Nil(t, expiredRes.CreatedBy)
		assert.Nil(t, expiredRes.UsedBy)
		assert.Nil(t, expiredRes.UsedAt)
	})

	t.Run("MitraInvitationsToResponses", func(t *testing.T) {
		emptyRes := converter.MitraInvitationsToResponses(nil, now)
		assert.NotNil(t, emptyRes)
		assert.Empty(t, emptyRes)

		emptySliceRes := converter.MitraInvitationsToResponses([]entity.MitraInvitation{}, now)
		assert.NotNil(t, emptySliceRes)
		assert.Empty(t, emptySliceRes)

		invs := []entity.MitraInvitation{
			{ID: "inv-1", Code: "000001", Status: entity.InvitationStatusActive, ExpiredAt: future},
			{ID: "inv-2", Code: "000002", Status: entity.InvitationStatusActive, ExpiredAt: past},
		}
		res := converter.MitraInvitationsToResponses(invs, now)
		require.Len(t, res, 2)
		assert.Equal(t, entity.InvitationStatusActive, res[0].Status)
		assert.Equal(t, entity.InvitationStatusExpired, res[1].Status)
	})

	t.Run("InvitationRequestValidation", func(t *testing.T) {
		validate := config.NewValidator()

		assert.NoError(t, validate.Struct(&model.CreateMitraInvitationRequest{Note: "Mitra Baru", ExpiresInDays: 7}))
		assert.NoError(t, validate.Struct(&model.CreateMitraInvitationRequest{}))
		assert.Error(t, validate.Struct(&model.CreateMitraInvitationRequest{ExpiresInDays: 366}))

		assert.NoError(t, validate.Struct(&model.ListMitraInvitationRequest{Page: 1, Size: 10, Status: entity.InvitationStatusExpired}))
		assert.Error(t, validate.Struct(&model.ListMitraInvitationRequest{Status: "invalid"}))

		assert.NoError(t, validate.Struct(&model.VerifyMitraInvitationRequest{Code: "048291"}))
		assert.Error(t, validate.Struct(&model.VerifyMitraInvitationRequest{Code: "12345"}))
		assert.Error(t, validate.Struct(&model.VerifyMitraInvitationRequest{Code: "12ab56"}))
		assert.Error(t, validate.Struct(&model.VerifyMitraInvitationRequest{Code: "-12345"}))
		assert.Error(t, validate.Struct(&model.VerifyMitraInvitationRequest{Code: "12.345"}))

		assert.NoError(t, validate.Struct(&model.ClaimMitraInvitationRequest{
			Code:            "048291",
			Email:           "hr@mitra.co.id",
			Password:        "secret123",
			ConfirmPassword: "secret123",
		}))
		assert.Error(t, validate.Struct(&model.ClaimMitraInvitationRequest{
			Code:            "-12345",
			Email:           "hr@mitra.co.id",
			Password:        "secret123",
			ConfirmPassword: "secret123",
		}))
		assert.Error(t, validate.Struct(&model.ClaimMitraInvitationRequest{
			Code:            "12.345",
			Email:           "hr@mitra.co.id",
			Password:        "secret123",
			ConfirmPassword: "secret123",
		}))
		assert.Error(t, validate.Struct(&model.ClaimMitraInvitationRequest{
			Code:            "048291",
			Email:           "hr@mitra.co.id",
			Password:        "secret123",
			ConfirmPassword: "different",
		}))
	})
}

func TestUserConverterMitraProfile(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)

	t.Run("UserToResponseMapsCompanyProfileAndIsProfileCompleted", func(t *testing.T) {
		user := &entity.User{
			ID:                 "mitra-1",
			Name:               "PT Teknologi Nusantara",
			Email:              "hr@teknologi.co.id",
			Role:               entity.RoleMitra,
			ProfilePicture:     "https://cdn.example.com/logo.png",
			Location:           "Jakarta Selatan",
			Address:            "Jl. Sudirman No. 10, Jakarta Selatan",
			Industry:           "Software Engineering",
			Description:        "Perusahaan pengembang perangkat lunak.",
			Phone:              "+6281234567890",
			Website:            "https://teknologi.co.id",
			IsProfileCompleted: true,
			CreatedAt:          now,
			UpdatedAt:          now,
		}

		res := converter.UserToResponse(user)
		require.NotNil(t, res)
		assert.Equal(t, user.Address, res.Address)
		assert.Equal(t, user.Industry, res.Industry)
		assert.Equal(t, user.Description, res.Description)
		assert.Equal(t, user.Phone, res.Phone)
		assert.Equal(t, user.Website, res.Website)
		assert.True(t, res.IsProfileCompleted)
	})

	t.Run("UserResponseAlwaysIncludesIsProfileCompletedEvenWhenFalse", func(t *testing.T) {
		user := &entity.User{
			ID:                 "mitra-2",
			Name:               "Mitra Baru",
			Email:              "baru@mitra.co.id",
			Role:               entity.RoleMitra,
			IsProfileCompleted: false,
			CreatedAt:          now,
			UpdatedAt:          now,
		}

		res := converter.UserToResponse(user)
		raw, err := json.Marshal(res)
		require.NoError(t, err)

		var decoded map[string]any
		require.NoError(t, json.Unmarshal(raw, &decoded))

		val, exists := decoded["is_profile_completed"]
		assert.True(t, exists, "is_profile_completed must always be present in JSON")
		assert.Equal(t, false, val)
		_, hasAddress := decoded["address"]
		assert.False(t, hasAddress, "empty address should be omitted")
	})

	t.Run("OnboardingMitraProfileRequestSupportsIndonesianAliases", func(t *testing.T) {
		validate := config.NewValidator()
		payload := `{
			"nama_perusahaan": "PT Karya Anak Bangsa",
			"alamat": "Jl. Merdeka No. 45, Bandung",
			"bidang_industri": "Teknologi Informasi",
			"deskripsi": "Membangun solusi digital untuk UMKM",
			"no_telepon": "081234567890",
			"website": "https://karya.co.id",
			"foto_profile": "https://cdn.example.com/karya.png",
			"lokasi": "Bandung, Indonesia"
		}`

		var req model.OnboardingMitraProfileRequest
		require.NoError(t, json.Unmarshal([]byte(payload), &req))
		require.NoError(t, validate.Struct(&req))
		require.NoError(t, req.ValidateAliasConflicts())
		require.NoError(t, req.ValidateRequired())

		assert.Equal(t, "PT Karya Anak Bangsa", req.GetName())
		assert.Equal(t, "Jl. Merdeka No. 45, Bandung", req.GetAddress())
		assert.Equal(t, "Teknologi Informasi", req.GetIndustry())
		assert.Equal(t, "Membangun solusi digital untuk UMKM", req.GetDescription())
		assert.Equal(t, "081234567890", req.GetPhone())
		assert.Equal(t, "https://karya.co.id", req.GetWebsite())
		assert.Equal(t, "https://cdn.example.com/karya.png", req.GetProfilePicture())
		assert.Equal(t, "Bandung, Indonesia", req.GetLocation())
	})

	t.Run("OnboardingMitraProfileRequestSupportsEnglishAliases", func(t *testing.T) {
		validate := config.NewValidator()
		payload := `{
			"name": "PT Global Tech",
			"address": "Jl. Gatot Subroto Kav. 12, Jakarta",
			"industry": "FinTech",
			"description": "Financial technology platform",
			"phone": "+62215551234",
			"website": "https://globaltech.id",
			"profile_picture": "https://cdn.example.com/global.png",
			"location": "Jakarta"
		}`

		var req model.OnboardingMitraProfileRequest
		require.NoError(t, json.Unmarshal([]byte(payload), &req))
		require.NoError(t, validate.Struct(&req))
		require.NoError(t, req.ValidateAliasConflicts())
		require.NoError(t, req.ValidateRequired())

		assert.Equal(t, "PT Global Tech", req.GetName())
		assert.Equal(t, "Jl. Gatot Subroto Kav. 12, Jakarta", req.GetAddress())
		assert.Equal(t, "FinTech", req.GetIndustry())
		assert.Equal(t, "Financial technology platform", req.GetDescription())
		assert.Equal(t, "+62215551234", req.GetPhone())
		assert.Equal(t, "https://globaltech.id", req.GetWebsite())
		assert.Equal(t, "https://cdn.example.com/global.png", req.GetProfilePicture())
		assert.Equal(t, "Jakarta", req.GetLocation())
	})

	t.Run("OnboardingMitraProfileRequestDetectsConflictsAndMissingRequired", func(t *testing.T) {
		conflictReq := &model.OnboardingMitraProfileRequest{
			Name:           "PT Satu",
			NamaPerusahaan: "PT Dua",
			Address:        "Jl. Sudirman No. 1",
			Industry:       "Software",
		}
		assert.Error(t, conflictReq.ValidateAliasConflicts())

		matchingAliasReq := &model.OnboardingMitraProfileRequest{
			Name:     "PT Sama",
			Address:  "Jl. Sudirman No. 1",
			Alamat:   "Jl. Sudirman No. 1",
			Industry: "Software",
		}
		assert.NoError(t, matchingAliasReq.ValidateAliasConflicts())
		assert.NoError(t, matchingAliasReq.ValidateRequired())

		missingRequired := &model.OnboardingMitraProfileRequest{
			Name: "PT Belum Lengkap",
		}
		assert.Error(t, missingRequired.ValidateRequired())
	})

	t.Run("UpdateMitraProfileRequestKeepsBackwardCompatibleGettersAndAddsCompanyGetters", func(t *testing.T) {
		req := &model.UpdateMitraProfileRequest{
			NamaMitra:      "PT Mitra Lama",
			Alamat:         "Jl. Asia Afrika No. 8",
			BidangIndustri: "EdTech",
			Deskripsi:      "Platform edukasi",
			NoTelepon:      "081111222333",
			Website:        "https://edtech.id",
			Lokasi:         "Bandung",
			FotoProfile:    "https://cdn.example.com/edtech.png",
		}
		assert.Equal(t, "PT Mitra Lama", req.GetName())
		assert.Equal(t, "Bandung", req.GetLocation())
		assert.Equal(t, "https://cdn.example.com/edtech.png", req.GetProfilePicture())
		assert.Equal(t, "Jl. Asia Afrika No. 8", req.GetAddress())
		assert.Equal(t, "EdTech", req.GetIndustry())
		assert.Equal(t, "Platform edukasi", req.GetDescription())
		assert.Equal(t, "081111222333", req.GetPhone())
		assert.Equal(t, "https://edtech.id", req.GetWebsite())
		assert.NoError(t, req.ValidateAliasConflicts())

		conflict := &model.UpdateMitraProfileRequest{
			Address: "Jl. A No. 1",
			Alamat:  "Jl. B No. 2",
		}
		assert.Error(t, conflict.ValidateAliasConflicts())
	})
}
