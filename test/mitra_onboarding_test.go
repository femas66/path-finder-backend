package test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"haji-koding/path-finder/internal/config"
	"haji-koding/path-finder/internal/entity"
	"haji-koding/path-finder/internal/model"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestMitraOnboarding(t *testing.T) {
	viperConfig := config.NewViper()
	log := config.NewLogger()
	db := config.NewDatabase(viperConfig, log)
	validate := config.NewValidator()
	app := config.NewFiber(viperConfig)

	config.Bootstrap(&config.BootstrapConfig{
		DB:       db,
		App:      app,
		Log:      log,
		Validate: validate,
		Config:   viperConfig,
	})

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

	createAndLogin := func(name, email, password, role string) string {
		hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		require.NoError(t, err)
		u := &entity.User{
			ID:       uuid.NewString(),
			Name:     name,
			Email:    email,
			Password: string(hashed),
			Role:     role,
		}
		require.NoError(t, db.Create(u).Error)

		loginBytes, _ := json.Marshal(model.LoginUserRequest{
			Email:    email,
			Password: password,
		})
		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(loginBytes))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)

		respBytes, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		var webResp model.WebResponse[*model.LoginResponse]
		require.NoError(t, json.Unmarshal(respBytes, &webResp))
		require.NotNil(t, webResp.Data)
		return webResp.Data.Token
	}

	claimNewMitra := func(adminToken, note, email, password string) string {
		createBytes, _ := json.Marshal(model.CreateMitraInvitationRequest{
			Note:          note,
			ExpiresInDays: 7,
		})
		reqCreate := httptest.NewRequest(http.MethodPost, "/api/admin/mitra-invitations", bytes.NewReader(createBytes))
		reqCreate.Header.Set("Content-Type", "application/json")
		reqCreate.Header.Set("Authorization", fmt.Sprintf("Bearer %s", adminToken))
		respCreate, err := app.Test(reqCreate)
		require.NoError(t, err)
		defer respCreate.Body.Close()
		require.Equal(t, http.StatusCreated, respCreate.StatusCode)

		var invResp model.WebResponse[*model.MitraInvitationResponse]
		invBytes, err := io.ReadAll(respCreate.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(invBytes, &invResp))
		require.NotNil(t, invResp.Data)

		claimBytes, _ := json.Marshal(model.ClaimMitraInvitationRequest{
			Code:            invResp.Data.Code,
			Email:           email,
			Password:        password,
			ConfirmPassword: password,
		})
		reqClaim := httptest.NewRequest(http.MethodPost, "/api/mitra/invitations/claim", bytes.NewReader(claimBytes))
		reqClaim.Header.Set("Content-Type", "application/json")
		respClaim, err := app.Test(reqClaim)
		require.NoError(t, err)
		defer respClaim.Body.Close()
		require.Equal(t, http.StatusCreated, respClaim.StatusCode)

		var claimResp model.WebResponse[*model.ClaimMitraInvitationResponse]
		claimRespBytes, err := io.ReadAll(respClaim.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(claimRespBytes, &claimResp))
		require.NotNil(t, claimResp.Data)
		assert.False(t, claimResp.Data.User.IsProfileCompleted)

		return claimResp.Data.Token
	}

	adminToken := createAndLogin("Admin Kampus", "admin-onb@kampus.id", "admin123", entity.RoleAdmin)
	mahasiswaToken := createAndLogin("Budi Mahasiswa", "budi-onb@kampus.id", "budi123", entity.RoleMahasiswa)

	var mitraToken string

	t.Run("1. Claimed Mitra Relogin and GET /api/auth/me Shows is_profile_completed == false", func(t *testing.T) {
		_ = claimNewMitra(adminToken, "PT Onboarding Jaya", "mitra-onb@jaya.co.id", "password123")

		loginBytes, _ := json.Marshal(model.LoginUserRequest{
			Email:    "mitra-onb@jaya.co.id",
			Password: "password123",
		})
		reqLogin := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(loginBytes))
		reqLogin.Header.Set("Content-Type", "application/json")
		respLogin, err := app.Test(reqLogin)
		require.NoError(t, err)
		defer respLogin.Body.Close()
		require.Equal(t, http.StatusOK, respLogin.StatusCode)

		var loginResp model.WebResponse[*model.LoginResponse]
		loginRespBytes, err := io.ReadAll(respLogin.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(loginRespBytes, &loginResp))
		require.NotNil(t, loginResp.Data)
		assert.False(t, loginResp.Data.User.IsProfileCompleted)
		mitraToken = loginResp.Data.Token

		reqMe := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
		reqMe.Header.Set("Authorization", fmt.Sprintf("Bearer %s", mitraToken))
		respMe, err := app.Test(reqMe)
		require.NoError(t, err)
		defer respMe.Body.Close()
		require.Equal(t, http.StatusOK, respMe.StatusCode)

		var meResp model.WebResponse[*model.UserResponse]
		meBytes, err := io.ReadAll(respMe.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(meBytes, &meResp))
		require.NotNil(t, meResp.Data)
		assert.False(t, meResp.Data.IsProfileCompleted)
		assert.Equal(t, entity.RoleMitra, meResp.Data.Role)
	})

	t.Run("2. Non-Mitra Calling PUT/PATCH /api/mitra/profile/onboarding Returns 403", func(t *testing.T) {
		payload := []byte(`{"nama_perusahaan":"Hacker Corp","alamat":"Jl. Merdeka No. 10","bidang_industri":"Software"}`)

		for _, tc := range []struct {
			name   string
			method string
			token  string
		}{
			{"mahasiswa PUT", http.MethodPut, mahasiswaToken},
			{"mahasiswa PATCH", http.MethodPatch, mahasiswaToken},
			{"admin PUT", http.MethodPut, adminToken},
			{"admin PATCH", http.MethodPatch, adminToken},
		} {
			req := httptest.NewRequest(tc.method, "/api/mitra/profile/onboarding", bytes.NewReader(payload))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", tc.token))
			resp, err := app.Test(req)
			require.NoError(t, err)
			resp.Body.Close()
			assert.Equal(t, http.StatusForbidden, resp.StatusCode, tc.name)
		}

		reqNoAuth := httptest.NewRequest(http.MethodPut, "/api/mitra/profile/onboarding", bytes.NewReader(payload))
		reqNoAuth.Header.Set("Content-Type", "application/json")
		respNoAuth, err := app.Test(reqNoAuth)
		require.NoError(t, err)
		respNoAuth.Body.Close()
		assert.Equal(t, http.StatusUnauthorized, respNoAuth.StatusCode)
	})

	t.Run("3. Alias Conflict or Whitespace-Only / Too-Short Required Fields Return 400", func(t *testing.T) {
		invalidPayloads := []struct {
			name string
			body map[string]string
		}{
			{
				name: "alias conflict name vs nama_perusahaan",
				body: map[string]string{
					"name":            "PT Alpha",
					"nama_perusahaan": "PT Beta",
					"alamat":          "Jl. Sudirman No. 1, Jakarta",
					"bidang_industri": "Teknologi Informasi",
				},
			},
			{
				name: "alias conflict address vs alamat",
				body: map[string]string{
					"nama_perusahaan": "PT Alpha",
					"address":         "Jl. Sudirman No. 1",
					"alamat":          "Jl. Thamrin No. 2",
					"bidang_industri": "Teknologi Informasi",
				},
			},
			{
				name: "whitespace-only nama_perusahaan",
				body: map[string]string{
					"nama_perusahaan": "   ",
					"alamat":          "Jl. Sudirman No. 1, Jakarta",
					"bidang_industri": "Teknologi Informasi",
				},
			},
			{
				name: "whitespace-only alamat",
				body: map[string]string{
					"nama_perusahaan": "PT Onboarding Jaya",
					"alamat":          "     ",
					"bidang_industri": "Teknologi Informasi",
				},
			},
			{
				name: "whitespace-only bidang_industri",
				body: map[string]string{
					"nama_perusahaan": "PT Onboarding Jaya",
					"alamat":          "Jl. Sudirman No. 1, Jakarta",
					"bidang_industri": "   ",
				},
			},
			{
				name: "trimmed too-short name",
				body: map[string]string{
					"nama_perusahaan": " A ",
					"alamat":          "Jl. Sudirman No. 1, Jakarta",
					"bidang_industri": "Teknologi Informasi",
				},
			},
			{
				name: "trimmed too-short address",
				body: map[string]string{
					"nama_perusahaan": "PT Onboarding Jaya",
					"alamat":          "  Jl  ",
					"bidang_industri": "Teknologi Informasi",
				},
			},
			{
				name: "trimmed too-short industry",
				body: map[string]string{
					"nama_perusahaan": "PT Onboarding Jaya",
					"alamat":          "Jl. Sudirman No. 1, Jakarta",
					"bidang_industri": " X ",
				},
			},
			{
				name: "missing required fields",
				body: map[string]string{
					"deskripsi": "Hanya deskripsi",
				},
			},
		}

		for _, tc := range invalidPayloads {
			bodyBytes, _ := json.Marshal(tc.body)
			req := httptest.NewRequest(http.MethodPut, "/api/mitra/profile/onboarding", bytes.NewReader(bodyBytes))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", mitraToken))
			resp, err := app.Test(req)
			require.NoError(t, err)
			resp.Body.Close()
			assert.Equal(t, http.StatusBadRequest, resp.StatusCode, tc.name)
		}
	})

	t.Run("4. Complete Onboarding via PUT and PATCH Completes Profile and Syncs Location", func(t *testing.T) {
		putPayload := map[string]string{
			"nama_perusahaan": "PT Onboarding Jaya Abadi",
			"alamat":          "Jl. Jend. Sudirman Kav. 52, Jakarta Selatan",
			"bidang_industri": "Financial Technology",
			"deskripsi":       "Perusahaan layanan keuangan digital terkemuka.",
			"no_telepon":      "021-5551234",
			"website":         "https://onboardingjaya.co.id",
			"foto_profile":    "https://cdn.onboardingjaya.co.id/logo.png",
		}
		putBytes, _ := json.Marshal(putPayload)

		reqPut := httptest.NewRequest(http.MethodPut, "/api/mitra/profile/onboarding", bytes.NewReader(putBytes))
		reqPut.Header.Set("Content-Type", "application/json")
		reqPut.Header.Set("Authorization", fmt.Sprintf("Bearer %s", mitraToken))
		respPut, err := app.Test(reqPut)
		require.NoError(t, err)
		defer respPut.Body.Close()
		require.Equal(t, http.StatusOK, respPut.StatusCode)

		var putResp model.WebResponse[*model.UserResponse]
		putRespBytes, err := io.ReadAll(respPut.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(putRespBytes, &putResp))
		assert.True(t, putResp.Success)
		require.NotNil(t, putResp.Data)
		assert.True(t, putResp.Data.IsProfileCompleted)
		assert.Equal(t, "PT Onboarding Jaya Abadi", putResp.Data.Name)
		assert.Equal(t, "Jl. Jend. Sudirman Kav. 52, Jakarta Selatan", putResp.Data.Address)
		assert.Equal(t, "Jl. Jend. Sudirman Kav. 52, Jakarta Selatan", putResp.Data.Location)
		assert.Equal(t, "Financial Technology", putResp.Data.Industry)
		assert.Equal(t, "Perusahaan layanan keuangan digital terkemuka.", putResp.Data.Description)
		assert.Equal(t, "021-5551234", putResp.Data.Phone)
		assert.Equal(t, "https://onboardingjaya.co.id", putResp.Data.Website)
		assert.Equal(t, "https://cdn.onboardingjaya.co.id/logo.png", putResp.Data.ProfilePicture)

		// Verify GET /api/auth/me reflects all fields
		reqMe := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
		reqMe.Header.Set("Authorization", fmt.Sprintf("Bearer %s", mitraToken))
		respMe, err := app.Test(reqMe)
		require.NoError(t, err)
		defer respMe.Body.Close()
		require.Equal(t, http.StatusOK, respMe.StatusCode)

		var meResp model.WebResponse[*model.UserResponse]
		meBytes, err := io.ReadAll(respMe.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(meBytes, &meResp))
		require.NotNil(t, meResp.Data)
		assert.True(t, meResp.Data.IsProfileCompleted)
		assert.Equal(t, "PT Onboarding Jaya Abadi", meResp.Data.Name)
		assert.Equal(t, "Jl. Jend. Sudirman Kav. 52, Jakarta Selatan", meResp.Data.Address)
		assert.Equal(t, "Jl. Jend. Sudirman Kav. 52, Jakarta Selatan", meResp.Data.Location)
		assert.Equal(t, "Financial Technology", meResp.Data.Industry)
		assert.Equal(t, "Perusahaan layanan keuangan digital terkemuka.", meResp.Data.Description)
		assert.Equal(t, "021-5551234", meResp.Data.Phone)
		assert.Equal(t, "https://onboardingjaya.co.id", meResp.Data.Website)
		assert.Equal(t, "https://cdn.onboardingjaya.co.id/logo.png", meResp.Data.ProfilePicture)

		// Also verify PATCH /api/mitra/profile/onboarding with English fields and explicit location
		patchMitraToken := claimNewMitra(adminToken, "PT Kedua", "mitra-patch@kedua.co.id", "password123")
		patchPayload := map[string]string{
			"name":            "PT Kedua Nusantara",
			"address":         "Jl. Asia Afrika No. 88, Bandung",
			"industry":        "Artificial Intelligence",
			"description":     "AI engineering company",
			"phone":           "022-7778889",
			"website":         "https://kedua.co.id",
			"location":        "Bandung, Jawa Barat",
			"profile_picture": "https://cdn.kedua.co.id/logo.png",
		}
		patchBytes, _ := json.Marshal(patchPayload)

		reqPatch := httptest.NewRequest(http.MethodPatch, "/api/mitra/profile/onboarding", bytes.NewReader(patchBytes))
		reqPatch.Header.Set("Content-Type", "application/json")
		reqPatch.Header.Set("Authorization", fmt.Sprintf("Bearer %s", patchMitraToken))
		respPatch, err := app.Test(reqPatch)
		require.NoError(t, err)
		defer respPatch.Body.Close()
		require.Equal(t, http.StatusOK, respPatch.StatusCode)

		var patchResp model.WebResponse[*model.UserResponse]
		patchRespBytes, err := io.ReadAll(respPatch.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(patchRespBytes, &patchResp))
		require.NotNil(t, patchResp.Data)
		assert.True(t, patchResp.Data.IsProfileCompleted)
		assert.Equal(t, "PT Kedua Nusantara", patchResp.Data.Name)
		assert.Equal(t, "Jl. Asia Afrika No. 88, Bandung", patchResp.Data.Address)
		assert.Equal(t, "Bandung, Jawa Barat", patchResp.Data.Location)
		assert.Equal(t, "Artificial Intelligence", patchResp.Data.Industry)
	})

	t.Run("5. Partial PUT/PATCH /api/mitra/profile Supports New Company Fields and Completion Transition", func(t *testing.T) {
		partialMitraToken := claimNewMitra(adminToken, "PT Parsial", "mitra-parsial@corp.id", "password123")

		// Step 1: Partial update with only phone & description -> is_profile_completed remains false
		firstPartial, _ := json.Marshal(map[string]string{
			"description": "Deskripsi awal perusahaan",
			"phone":       "081234567890",
			"website":     "https://parsial.id",
		})
		reqFirst := httptest.NewRequest(http.MethodPatch, "/api/mitra/profile", bytes.NewReader(firstPartial))
		reqFirst.Header.Set("Content-Type", "application/json")
		reqFirst.Header.Set("Authorization", fmt.Sprintf("Bearer %s", partialMitraToken))
		respFirst, err := app.Test(reqFirst)
		require.NoError(t, err)
		defer respFirst.Body.Close()
		require.Equal(t, http.StatusOK, respFirst.StatusCode)

		var firstResp model.WebResponse[*model.UserResponse]
		firstBytes, err := io.ReadAll(respFirst.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(firstBytes, &firstResp))
		require.NotNil(t, firstResp.Data)
		assert.False(t, firstResp.Data.IsProfileCompleted)
		assert.Equal(t, "Deskripsi awal perusahaan", firstResp.Data.Description)
		assert.Equal(t, "081234567890", firstResp.Data.Phone)
		assert.Equal(t, "https://parsial.id", firstResp.Data.Website)

		// Step 2: Partial update adding address & industry -> name + address + industry all non-empty => is_profile_completed == true
		secondPartial, _ := json.Marshal(map[string]string{
			"address":  "Jl. Diponegoro No. 15, Surabaya",
			"industry": "Cloud Computing",
		})
		reqSecond := httptest.NewRequest(http.MethodPut, "/api/mitra/profile", bytes.NewReader(secondPartial))
		reqSecond.Header.Set("Content-Type", "application/json")
		reqSecond.Header.Set("Authorization", fmt.Sprintf("Bearer %s", partialMitraToken))
		respSecond, err := app.Test(reqSecond)
		require.NoError(t, err)
		defer respSecond.Body.Close()
		require.Equal(t, http.StatusOK, respSecond.StatusCode)

		var secondResp model.WebResponse[*model.UserResponse]
		secondBytes, err := io.ReadAll(respSecond.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(secondBytes, &secondResp))
		require.NotNil(t, secondResp.Data)
		assert.True(t, secondResp.Data.IsProfileCompleted)
		assert.Equal(t, "PT Parsial", secondResp.Data.Name)
		assert.Equal(t, "Jl. Diponegoro No. 15, Surabaya", secondResp.Data.Address)
		assert.Equal(t, "Cloud Computing", secondResp.Data.Industry)
		assert.Equal(t, "Deskripsi awal perusahaan", secondResp.Data.Description)
		assert.Equal(t, "081234567890", secondResp.Data.Phone)
		assert.Equal(t, "https://parsial.id", secondResp.Data.Website)
	})
}
