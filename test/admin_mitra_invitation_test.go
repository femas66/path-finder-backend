package test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"haji-koding/path-finder/internal/config"
	"haji-koding/path-finder/internal/entity"
	"haji-koding/path-finder/internal/model"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestAdminMitraInvitation(t *testing.T) {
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
		req := httptest.NewRequest(http.MethodPost, "/api/users/login", bytes.NewReader(loginBytes))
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

	adminToken := createAndLogin("Admin Utama", "admin-inv@kampus.id", "admin123", entity.RoleAdmin)
	mahasiswaToken := createAndLogin("Budi Mahasiswa", "budi-inv@kampus.id", "budi123", entity.RoleMahasiswa)
	mitraToken := createAndLogin("PT Lama", "mitra-lama@company.id", "mitra123", entity.RoleMitra)

	t.Run("Auth and Role Protection on /api/admin/mitra-invitations*", func(t *testing.T) {
		endpoints := []struct {
			method string
			path   string
			body   []byte
		}{
			{http.MethodPost, "/api/admin/mitra-invitations", []byte(`{}`)},
			{http.MethodGet, "/api/admin/mitra-invitations", nil},
			{http.MethodPatch, "/api/admin/mitra-invitations/some-id/revoke", nil},
		}

		for _, ep := range endpoints {
			// 401 Tanpa token
			reqNoAuth := httptest.NewRequest(ep.method, ep.path, bytes.NewReader(ep.body))
			if ep.body != nil {
				reqNoAuth.Header.Set("Content-Type", "application/json")
			}
			respNoAuth, err := app.Test(reqNoAuth)
			require.NoError(t, err)
			respNoAuth.Body.Close()
			assert.Equal(t, http.StatusUnauthorized, respNoAuth.StatusCode, "%s %s without token", ep.method, ep.path)

			// 403 Mahasiswa & Mitra
			for _, roleCase := range []struct {
				name  string
				token string
			}{
				{"mahasiswa", mahasiswaToken},
				{"mitra", mitraToken},
			} {
				reqForbidden := httptest.NewRequest(ep.method, ep.path, bytes.NewReader(ep.body))
				if ep.body != nil {
					reqForbidden.Header.Set("Content-Type", "application/json")
				}
				reqForbidden.Header.Set("Authorization", fmt.Sprintf("Bearer %s", roleCase.token))
				respForbidden, err := app.Test(reqForbidden)
				require.NoError(t, err)
				respForbidden.Body.Close()
				assert.Equal(t, http.StatusForbidden, respForbidden.StatusCode, "%s %s as %s", ep.method, ep.path, roleCase.name)
			}
		}
	})

	var primaryInv model.MitraInvitationResponse
	var revokeInv model.MitraInvitationResponse

	t.Run("Admin Create and List Invitations", func(t *testing.T) {
		// Create with empty JSON object {} (default 7 days)
		reqDefault := httptest.NewRequest(http.MethodPost, "/api/admin/mitra-invitations", bytes.NewReader([]byte(`{}`)))
		reqDefault.Header.Set("Content-Type", "application/json")
		reqDefault.Header.Set("Authorization", fmt.Sprintf("Bearer %s", adminToken))
		respDefault, err := app.Test(reqDefault)
		require.NoError(t, err)
		defer respDefault.Body.Close()
		require.Equal(t, http.StatusCreated, respDefault.StatusCode)

		var defaultWebResp model.WebResponse[*model.MitraInvitationResponse]
		defaultBytes, err := io.ReadAll(respDefault.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(defaultBytes, &defaultWebResp))
		assert.True(t, defaultWebResp.Success)
		require.NotNil(t, defaultWebResp.Data)
		assert.Regexp(t, regexp.MustCompile(`^[0-9]{6}$`), defaultWebResp.Data.Code)
		assert.Equal(t, entity.InvitationStatusActive, defaultWebResp.Data.Status)
		revokeInv = *defaultWebResp.Data

		// Create with explicit note & expires_in_days
		createBytes, _ := json.Marshal(model.CreateMitraInvitationRequest{
			Note:          "PT Teknologi Nusantara",
			ExpiresInDays: 14,
		})
		reqCreate := httptest.NewRequest(http.MethodPost, "/api/admin/mitra-invitations", bytes.NewReader(createBytes))
		reqCreate.Header.Set("Content-Type", "application/json")
		reqCreate.Header.Set("Authorization", fmt.Sprintf("Bearer %s", adminToken))
		respCreate, err := app.Test(reqCreate)
		require.NoError(t, err)
		defer respCreate.Body.Close()
		require.Equal(t, http.StatusCreated, respCreate.StatusCode)

		var createWebResp model.WebResponse[*model.MitraInvitationResponse]
		createRespBytes, err := io.ReadAll(respCreate.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(createRespBytes, &createWebResp))
		assert.True(t, createWebResp.Success)
		require.NotNil(t, createWebResp.Data)
		assert.Regexp(t, regexp.MustCompile(`^[0-9]{6}$`), createWebResp.Data.Code)
		assert.Equal(t, "PT Teknologi Nusantara", createWebResp.Data.Note)
		assert.Equal(t, entity.InvitationStatusActive, createWebResp.Data.Status)
		primaryInv = *createWebResp.Data

		// List active invitations
		reqList := httptest.NewRequest(http.MethodGet, "/api/admin/mitra-invitations?status=active&page=1&size=10", nil)
		reqList.Header.Set("Authorization", fmt.Sprintf("Bearer %s", adminToken))
		respList, err := app.Test(reqList)
		require.NoError(t, err)
		defer respList.Body.Close()
		require.Equal(t, http.StatusOK, respList.StatusCode)

		var listWebResp model.WebResponse[[]model.MitraInvitationResponse]
		listBytes, err := io.ReadAll(respList.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(listBytes, &listWebResp))
		assert.True(t, listWebResp.Success)
		require.NotNil(t, listWebResp.Paging)
		assert.Equal(t, 1, listWebResp.Paging.Page)
		assert.Equal(t, 10, listWebResp.Paging.Size)
		assert.GreaterOrEqual(t, len(listWebResp.Data), 2)

		found := false
		for _, item := range listWebResp.Data {
			if item.ID == primaryInv.ID && item.Code == primaryInv.Code {
				found = true
				break
			}
		}
		assert.True(t, found, "created invitation must appear in active list")

		// Invalid pagination params rejected with 400
		for _, badQuery := range []string{"page=0", "size=0", "size=101", "page=abc"} {
			reqBad := httptest.NewRequest(http.MethodGet, "/api/admin/mitra-invitations?"+badQuery, nil)
			reqBad.Header.Set("Authorization", fmt.Sprintf("Bearer %s", adminToken))
			respBad, err := app.Test(reqBad)
			require.NoError(t, err)
			respBad.Body.Close()
			assert.Equal(t, http.StatusBadRequest, respBad.StatusCode, "query %s should return 400", badQuery)
		}
	})

	t.Run("Guest Verify Active Code", func(t *testing.T) {
		bodyBytes, _ := json.Marshal(model.VerifyMitraInvitationRequest{Code: primaryInv.Code})
		req := httptest.NewRequest(http.MethodPost, "/api/mitra/invitations/verify", bytes.NewReader(bodyBytes))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)

		var webResp model.WebResponse[*model.VerifyMitraInvitationResponse]
		respBytes, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(respBytes, &webResp))
		assert.True(t, webResp.Success)
		require.NotNil(t, webResp.Data)
		assert.True(t, webResp.Data.Valid)
		assert.Equal(t, primaryInv.Code, webResp.Data.Code)
		assert.Equal(t, "PT Teknologi Nusantara", webResp.Data.Note)
	})

	t.Run("Guest Claim Duplicate Email Returns 409 and Preserves Code", func(t *testing.T) {
		claimBytes, _ := json.Marshal(model.ClaimMitraInvitationRequest{
			Code:            primaryInv.Code,
			Email:           "budi-inv@kampus.id",
			Password:        "password123",
			ConfirmPassword: "password123",
		})
		reqClaim := httptest.NewRequest(http.MethodPost, "/api/mitra/invitations/claim", bytes.NewReader(claimBytes))
		reqClaim.Header.Set("Content-Type", "application/json")
		respClaim, err := app.Test(reqClaim)
		require.NoError(t, err)
		defer respClaim.Body.Close()
		assert.Equal(t, http.StatusConflict, respClaim.StatusCode)

		// Verify code is still valid
		verifyBytes, _ := json.Marshal(model.VerifyMitraInvitationRequest{Code: primaryInv.Code})
		reqVerify := httptest.NewRequest(http.MethodPost, "/api/mitra/invitations/verify", bytes.NewReader(verifyBytes))
		reqVerify.Header.Set("Content-Type", "application/json")
		respVerify, err := app.Test(reqVerify)
		require.NoError(t, err)
		defer respVerify.Body.Close()
		require.Equal(t, http.StatusOK, respVerify.StatusCode)

		var webResp model.WebResponse[*model.VerifyMitraInvitationResponse]
		respBytes, err := io.ReadAll(respVerify.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(respBytes, &webResp))
		require.NotNil(t, webResp.Data)
		assert.True(t, webResp.Data.Valid)
	})

	t.Run("Guest Claim Valid Code Returns 201 with JWT and Uncompleted Profile", func(t *testing.T) {
		claimBytes, _ := json.Marshal(model.ClaimMitraInvitationRequest{
			Code:            primaryInv.Code,
			Email:           "hr@teknologi.co.id",
			Password:        "password123",
			ConfirmPassword: "password123",
		})
		req := httptest.NewRequest(http.MethodPost, "/api/mitra/invitations/claim", bytes.NewReader(claimBytes))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusCreated, resp.StatusCode)

		var webResp model.WebResponse[*model.ClaimMitraInvitationResponse]
		respBytes, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(respBytes, &webResp))
		assert.True(t, webResp.Success)
		require.NotNil(t, webResp.Data)
		assert.NotEmpty(t, webResp.Data.Token)
		assert.Equal(t, entity.RoleMitra, webResp.Data.User.Role)
		assert.Equal(t, "hr@teknologi.co.id", webResp.Data.User.Email)
		assert.False(t, webResp.Data.User.IsProfileCompleted)
		assert.Equal(t, "onboarding_profile", webResp.Data.NextStep)

		// Verify returned JWT works on /api/auth/me
		reqMe := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
		reqMe.Header.Set("Authorization", fmt.Sprintf("Bearer %s", webResp.Data.Token))
		respMe, err := app.Test(reqMe)
		require.NoError(t, err)
		defer respMe.Body.Close()
		assert.Equal(t, http.StatusOK, respMe.StatusCode)
	})

	t.Run("Guest Re-Verify and Re-Claim Used Code Rejected with 400", func(t *testing.T) {
		verifyBytes, _ := json.Marshal(model.VerifyMitraInvitationRequest{Code: primaryInv.Code})
		reqVerify := httptest.NewRequest(http.MethodPost, "/api/mitra/invitations/verify", bytes.NewReader(verifyBytes))
		reqVerify.Header.Set("Content-Type", "application/json")
		respVerify, err := app.Test(reqVerify)
		require.NoError(t, err)
		defer respVerify.Body.Close()
		assert.Equal(t, http.StatusBadRequest, respVerify.StatusCode)

		claimBytes, _ := json.Marshal(model.ClaimMitraInvitationRequest{
			Code:            primaryInv.Code,
			Email:           "hr2@teknologi.co.id",
			Password:        "password123",
			ConfirmPassword: "password123",
		})
		reqClaim := httptest.NewRequest(http.MethodPost, "/api/mitra/invitations/claim", bytes.NewReader(claimBytes))
		reqClaim.Header.Set("Content-Type", "application/json")
		respClaim, err := app.Test(reqClaim)
		require.NoError(t, err)
		defer respClaim.Body.Close()
		assert.Equal(t, http.StatusBadRequest, respClaim.StatusCode)
	})

	t.Run("Admin Revoke Active Succeeds 200 and Used Fails 400", func(t *testing.T) {
		// Revoke active invitation
		reqRevoke := httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/api/admin/mitra-invitations/%s/revoke", revokeInv.ID), nil)
		reqRevoke.Header.Set("Authorization", fmt.Sprintf("Bearer %s", adminToken))
		respRevoke, err := app.Test(reqRevoke)
		require.NoError(t, err)
		defer respRevoke.Body.Close()
		require.Equal(t, http.StatusOK, respRevoke.StatusCode)

		var revokeResp model.WebResponse[*model.MitraInvitationResponse]
		revokeBytes, err := io.ReadAll(respRevoke.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(revokeBytes, &revokeResp))
		assert.True(t, revokeResp.Success)
		require.NotNil(t, revokeResp.Data)
		assert.Equal(t, entity.InvitationStatusRevoked, revokeResp.Data.Status)

		// Verify revoked code fails with 400
		verifyBytes, _ := json.Marshal(model.VerifyMitraInvitationRequest{Code: revokeInv.Code})
		reqVerify := httptest.NewRequest(http.MethodPost, "/api/mitra/invitations/verify", bytes.NewReader(verifyBytes))
		reqVerify.Header.Set("Content-Type", "application/json")
		respVerify, err := app.Test(reqVerify)
		require.NoError(t, err)
		defer respVerify.Body.Close()
		assert.Equal(t, http.StatusBadRequest, respVerify.StatusCode)

		// Revoke used invitation fails with 400
		reqRevokeUsed := httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/api/admin/mitra-invitations/%s/revoke", primaryInv.ID), nil)
		reqRevokeUsed.Header.Set("Authorization", fmt.Sprintf("Bearer %s", adminToken))
		respRevokeUsed, err := app.Test(reqRevokeUsed)
		require.NoError(t, err)
		defer respRevokeUsed.Body.Close()
		assert.Equal(t, http.StatusBadRequest, respRevokeUsed.StatusCode)

		// Revoke unknown invitation fails with 404
		reqRevokeMissing := httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/api/admin/mitra-invitations/%s/revoke", uuid.NewString()), nil)
		reqRevokeMissing.Header.Set("Authorization", fmt.Sprintf("Bearer %s", adminToken))
		respRevokeMissing, err := app.Test(reqRevokeMissing)
		require.NoError(t, err)
		defer respRevokeMissing.Body.Close()
		assert.Equal(t, http.StatusNotFound, respRevokeMissing.StatusCode)
	})

	t.Run("Rate Limiter Returns 429 on 11th Request Within 1 Minute", func(t *testing.T) {
		rlApp := config.NewFiber(viperConfig)
		config.Bootstrap(&config.BootstrapConfig{
			DB:       db,
			App:      rlApp,
			Log:      log,
			Validate: validate,
			Config:   viperConfig,
		})

		verifyBytes, _ := json.Marshal(model.VerifyMitraInvitationRequest{Code: "999999"})
		for i := 1; i <= 10; i++ {
			req := httptest.NewRequest(http.MethodPost, "/api/mitra/invitations/verify", bytes.NewReader(verifyBytes))
			req.Header.Set("Content-Type", "application/json")
			resp, err := rlApp.Test(req)
			require.NoError(t, err)
			resp.Body.Close()
			assert.NotEqual(t, http.StatusTooManyRequests, resp.StatusCode, "request %d should not be rate limited", i)
		}

		req11 := httptest.NewRequest(http.MethodPost, "/api/mitra/invitations/verify", bytes.NewReader(verifyBytes))
		req11.Header.Set("Content-Type", "application/json")
		resp11, err := rlApp.Test(req11)
		require.NoError(t, err)
		defer resp11.Body.Close()
		assert.Equal(t, http.StatusTooManyRequests, resp11.StatusCode)

		var rlWebResp model.WebResponse[any]
		rlBytes, err := io.ReadAll(resp11.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(rlBytes, &rlWebResp))
		assert.False(t, rlWebResp.Success)
	})
}
