package test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"haji-koding/path-finder/internal/config"
	controller "haji-koding/path-finder/internal/delivery/http"
	"haji-koding/path-finder/internal/delivery/http/middleware"
	"haji-koding/path-finder/internal/delivery/http/route"
	"haji-koding/path-finder/internal/entity"
	"haji-koding/path-finder/internal/model"
	"haji-koding/path-finder/internal/usecase"

	"github.com/golang-jwt/jwt/v5"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestForgotPasswordRoutesRemoved(t *testing.T) {
	logger := config.NewLogger()
	v := viper.New()
	v.Set("jwt.secret", "test-secret-key-1234567890123456")
	app := config.NewFiber(v)
	userUseCase := usecase.NewUserUseCase(nil, logger, config.NewValidator(), v, nil)
	routes := route.RouteConfig{
		App:            app,
		UserController: controller.NewUserController(userUseCase, logger),
	}
	routes.SetupGuestRoute()

	removedPaths := []string{
		"/api/users/forgot-password",
		"/api/users/verify-reset-code",
		"/api/users/reset-password",
		"/api/auth/forgot-password",
		"/api/auth/verify-reset-code",
		"/api/auth/reset-password",
	}

	for _, path := range removedPaths {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader([]byte(`{"email":"user@example.com"}`)))
			req.Header.Set("Content-Type", "application/json")
			resp, err := app.Test(req)
			require.NoError(t, err)
			defer resp.Body.Close()
			require.Equal(t, http.StatusNotFound, resp.StatusCode)
		})
	}
}

func TestAdminUserPasswordRoutesAuthAndValidation(t *testing.T) {
	logger := config.NewLogger()
	v := viper.New()
	v.Set("jwt.secret", "test-secret-key-1234567890123456")
	app := config.NewFiber(v)

	userUseCase := usecase.NewUserUseCase(nil, logger, config.NewValidator(), v, nil)
	routes := route.RouteConfig{
		App:             app,
		UserController:  controller.NewUserController(userUseCase, logger),
		AuthMiddleware:  middleware.NewAuth(v),
		AdminMiddleware: middleware.OnlyAdmin(),
	}
	routes.SetupAuthRoute()

	signToken := func(role string) string {
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id": "u-" + role,
			"role":    role,
			"email":   role + "@example.com",
			"exp":     time.Now().Add(time.Hour).Unix(),
		})
		signed, err := token.SignedString([]byte("test-secret-key-1234567890123456"))
		require.NoError(t, err)
		return signed
	}

	t.Run("Unauthorized without token", func(t *testing.T) {
		for _, tc := range []struct {
			method string
			path   string
		}{
			{http.MethodGet, "/api/admin/users"},
			{http.MethodGet, "/api/admin/users/some-id"},
			{http.MethodPatch, "/api/admin/users/some-id/password"},
			{http.MethodPut, "/api/admin/users/some-id/password"},
		} {
			req := httptest.NewRequest(tc.method, tc.path, bytes.NewReader([]byte(`{"password":"newpassword","confirm_password":"newpassword"}`)))
			req.Header.Set("Content-Type", "application/json")
			resp, err := app.Test(req)
			require.NoError(t, err)
			defer resp.Body.Close()
			require.Equal(t, http.StatusUnauthorized, resp.StatusCode)
		}
	})

	t.Run("Forbidden for non-admin roles", func(t *testing.T) {
		for _, role := range []string{entity.RoleMahasiswa, entity.RoleMitra} {
			token := signToken(role)
			req := httptest.NewRequest(http.MethodPatch, "/api/admin/users/some-id/password", bytes.NewReader([]byte(`{"password":"newpassword","confirm_password":"newpassword"}`)))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			resp, err := app.Test(req)
			require.NoError(t, err)
			defer resp.Body.Close()
			require.Equal(t, http.StatusForbidden, resp.StatusCode)
		}
	})

	t.Run("Validation rejects mismatched or too short password", func(t *testing.T) {
		adminToken := signToken(entity.RoleAdmin)
		invalidPayloads := []string{
			`{"password":"123","confirm_password":"123"}`,
			`{"password":"newpassword123","confirm_password":"different123"}`,
			`{"password":"newpassword123"}`,
		}
		for _, payload := range invalidPayloads {
			req := httptest.NewRequest(http.MethodPatch, "/api/admin/users/some-id/password", bytes.NewReader([]byte(payload)))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+adminToken)
			resp, err := app.Test(req)
			require.NoError(t, err)
			defer resp.Body.Close()
			require.Equal(t, http.StatusBadRequest, resp.StatusCode)
		}
	})

	t.Run("Validation rejects invalid role query filter", func(t *testing.T) {
		adminToken := signToken(entity.RoleAdmin)
		req := httptest.NewRequest(http.MethodGet, "/api/admin/users?role=superadmin", nil)
		req.Header.Set("Authorization", "Bearer "+adminToken)
		resp, err := app.Test(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}

func TestAdminCanListUsersAndUpdateAnyUserPassword(t *testing.T) {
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
		db.Exec("DELETE FROM mitra_invitations")
		db.Exec("DELETE FROM users")
	}
	cleanDB()
	t.Cleanup(cleanDB)

	seedUser := func(id, name, email, password, role, nim string) {
		hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		require.NoError(t, err)
		require.NoError(t, db.Create(&entity.User{
			ID:       id,
			NIM:      nim,
			Name:     name,
			Email:    email,
			Password: string(hashed),
			Role:     role,
		}).Error)
	}

	login := func(email, password string) (int, string) {
		bodyBytes, err := json.Marshal(model.LoginUserRequest{Email: email, Password: password})
		require.NoError(t, err)
		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(bodyBytes))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		raw, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		var webResp model.WebResponse[*model.LoginResponse]
		_ = json.Unmarshal(raw, &webResp)
		token := ""
		if webResp.Data != nil {
			token = webResp.Data.Token
		}
		return resp.StatusCode, token
	}

	seedUser("usr-admin-1", "Admin Utama", "admin@kampus.id", "admin123", entity.RoleAdmin, "")
	seedUser("usr-admin-2", "Admin Kedua", "admin2@kampus.id", "admin234", entity.RoleAdmin, "")
	seedUser("usr-mitra-1", "PT Teknologi Nusantara", "mitra@teknologi.id", "mitra123", entity.RoleMitra, "")
	seedUser("usr-mhs-1", "Budi Santoso", "budi@kampus.id", "mhs12345", entity.RoleMahasiswa, "2201010001")

	status, adminToken := login("admin@kampus.id", "admin123")
	require.Equal(t, http.StatusOK, status)
	require.NotEmpty(t, adminToken)

	t.Run("List all users and filter by role and search", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/admin/users?page=1&size=10", nil)
		req.Header.Set("Authorization", "Bearer "+adminToken)
		resp, err := app.Test(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)

		var listResp model.WebResponse[[]*model.UserResponse]
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&listResp))
		require.True(t, listResp.Success)
		require.Len(t, listResp.Data, 4)
		require.Equal(t, int64(4), listResp.Paging.TotalItem)

		reqRole := httptest.NewRequest(http.MethodGet, "/api/admin/users?role=mitra", nil)
		reqRole.Header.Set("Authorization", "Bearer "+adminToken)
		respRole, err := app.Test(reqRole)
		require.NoError(t, err)
		defer respRole.Body.Close()
		require.Equal(t, http.StatusOK, respRole.StatusCode)

		var mitraResp model.WebResponse[[]*model.UserResponse]
		require.NoError(t, json.NewDecoder(respRole.Body).Decode(&mitraResp))
		require.Len(t, mitraResp.Data, 1)
		require.Equal(t, "usr-mitra-1", mitraResp.Data[0].ID)

		reqSearch := httptest.NewRequest(http.MethodGet, "/api/admin/users?search=2201010001", nil)
		reqSearch.Header.Set("Authorization", "Bearer "+adminToken)
		respSearch, err := app.Test(reqSearch)
		require.NoError(t, err)
		defer respSearch.Body.Close()
		require.Equal(t, http.StatusOK, respSearch.StatusCode)

		var searchResp model.WebResponse[[]*model.UserResponse]
		require.NoError(t, json.NewDecoder(respSearch.Body).Decode(&searchResp))
		require.Len(t, searchResp.Data, 1)
		require.Equal(t, "usr-mhs-1", searchResp.Data[0].ID)
	})

	t.Run("Admin updates password for mahasiswa, mitra, and admin", func(t *testing.T) {
		targets := []struct {
			id      string
			email   string
			oldPass string
			newPass string
		}{
			{"usr-mhs-1", "budi@kampus.id", "mhs12345", "mhsBaru999"},
			{"usr-mitra-1", "mitra@teknologi.id", "mitra123", "mitraBaru999"},
			{"usr-admin-2", "admin2@kampus.id", "admin234", "admin2Baru999"},
		}

		for _, tc := range targets {
			payload, err := json.Marshal(model.AdminUpdatePasswordRequest{
				Password:        tc.newPass,
				ConfirmPassword: tc.newPass,
			})
			require.NoError(t, err)

			req := httptest.NewRequest(http.MethodPatch, "/api/admin/users/"+tc.id+"/password", bytes.NewReader(payload))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+adminToken)
			resp, err := app.Test(req)
			require.NoError(t, err)
			defer resp.Body.Close()
			require.Equal(t, http.StatusOK, resp.StatusCode)

			oldStatus, _ := login(tc.email, tc.oldPass)
			require.Equal(t, http.StatusUnauthorized, oldStatus)

			newStatus, newToken := login(tc.email, tc.newPass)
			require.Equal(t, http.StatusOK, newStatus)
			require.NotEmpty(t, newToken)
		}
	})

	t.Run("Admin update password for unknown user returns 404", func(t *testing.T) {
		payload := []byte(`{"password":"newpassword123","confirm_password":"newpassword123"}`)
		req := httptest.NewRequest(http.MethodPatch, "/api/admin/users/non-existent-id/password", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+adminToken)
		resp, err := app.Test(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}
