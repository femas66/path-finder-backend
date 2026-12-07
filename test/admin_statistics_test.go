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
	"haji-koding/path-finder/internal/entity"
	"haji-koding/path-finder/internal/model"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestAdminStatistics(t *testing.T) {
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

	createAndLogin := func(name, email, password, role string) (string, string) {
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
		return u.ID, webResp.Data.Token
	}

	adminID, adminToken := createAndLogin("Admin Stats", "admin-stats@kampus.id", "admin123", entity.RoleAdmin)

	t.Run("Admin gets default 6-month statistics with non-null empty slices", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/admin/statistics", nil)
		req.Header.Set("Authorization", "Bearer "+adminToken)
		resp, err := app.Test(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)

		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		bodyStr := string(body)
		assert.Contains(t, bodyStr, `"job_categories":[]`)
		assert.Contains(t, bodyStr, `"top_companies":[]`)

		var webResp model.WebResponse[*model.AdminStatisticsResponse]
		require.NoError(t, json.Unmarshal(body, &webResp))
		assert.True(t, webResp.Success)
		require.NotNil(t, webResp.Data)
		assert.Equal(t, 6, webResp.Data.Months)
		assert.Equal(t, int64(1), webResp.Data.Summary.TotalAdmin)
		assert.Equal(t, int64(0), webResp.Data.Summary.TotalMahasiswa)
		assert.Equal(t, int64(0), webResp.Data.Summary.TotalMitra)
		assert.NotNil(t, webResp.Data.JobCategories)
		assert.Empty(t, webResp.Data.JobCategories)
		assert.NotNil(t, webResp.Data.TopCompanies)
		assert.Empty(t, webResp.Data.TopCompanies)
		assert.Len(t, webResp.Data.MonthlyTrends, 6)
	})

	mhsID, mahasiswaToken := createAndLogin("Mhs Stats", "mhs-stats@kampus.id", "mhs123", entity.RoleMahasiswa)
	mitraID, mitraToken := createAndLogin("PT Stats Jaya", "mitra-stats@company.id", "mitra123", entity.RoleMitra)

	t.Run("Auth and Role Protection on GET /api/admin/statistics", func(t *testing.T) {
		reqNoAuth := httptest.NewRequest(http.MethodGet, "/api/admin/statistics", nil)
		respNoAuth, err := app.Test(reqNoAuth)
		require.NoError(t, err)
		respNoAuth.Body.Close()
		assert.Equal(t, http.StatusUnauthorized, respNoAuth.StatusCode)

		for _, tc := range []struct {
			name  string
			token string
		}{
			{"mahasiswa", mahasiswaToken},
			{"mitra", mitraToken},
		} {
			req := httptest.NewRequest(http.MethodGet, "/api/admin/statistics", nil)
			req.Header.Set("Authorization", "Bearer "+tc.token)
			resp, err := app.Test(req)
			require.NoError(t, err)
			resp.Body.Close()
			assert.Equal(t, http.StatusForbidden, resp.StatusCode, "role %s should be forbidden", tc.name)
		}
	})

	t.Run("Invalid months query returns 400 Bad Request", func(t *testing.T) {
		for _, q := range []string{"months=abc", "months=0", "months=-1", "months=25"} {
			req := httptest.NewRequest(http.MethodGet, "/api/admin/statistics?"+q, nil)
			req.Header.Set("Authorization", "Bearer "+adminToken)
			resp, err := app.Test(req)
			require.NoError(t, err)
			resp.Body.Close()
			assert.Equal(t, http.StatusBadRequest, resp.StatusCode, "query %s should return 400", q)
		}
	})

	t.Run("Admin gets 3-month statistics with seeded data", func(t *testing.T) {
		now := time.Now()
		require.NoError(t, db.Create(&entity.Story{
			ID:        uuid.NewString(),
			UserID:    mhsID,
			Content:   "Building backend services in Go",
			WordCount: 5,
		}).Error)

		jobID := uuid.NewString()
		require.NoError(t, db.Create(&entity.Job{
			ID:       jobID,
			MitraID:  &mitraID,
			Title:    "Backend Intern",
			Category: "Backend",
			Status:   "aktif",
		}).Error)

		require.NoError(t, db.Create(&entity.Application{
			ID:          uuid.NewString(),
			JobID:       jobID,
			MahasiswaID: mhsID,
			Status:      entity.ApplicationStatusAccepted,
		}).Error)

		require.NoError(t, db.Create(&entity.MitraInvitation{
			ID:        uuid.NewString(),
			Code:      "STAT01",
			CreatedBy: &adminID,
			Status:    entity.InvitationStatusActive,
			ExpiredAt: now.Add(24 * time.Hour),
		}).Error)

		req := httptest.NewRequest(http.MethodGet, "/api/admin/statistics?months=3", nil)
		req.Header.Set("Authorization", "Bearer "+adminToken)
		resp, err := app.Test(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)

		var webResp model.WebResponse[*model.AdminStatisticsResponse]
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&webResp))
		assert.True(t, webResp.Success)
		require.NotNil(t, webResp.Data)

		data := webResp.Data
		assert.Equal(t, 3, data.Months)
		assert.Len(t, data.MonthlyTrends, 3)
		assert.Equal(t, int64(1), data.Summary.TotalJobs)
		assert.Equal(t, int64(1), data.Summary.ActiveJobs)
		assert.Equal(t, int64(1), data.Summary.TotalApplications)
		assert.Equal(t, int64(1), data.Summary.AcceptedApplications)
		assert.Equal(t, int64(1), data.Summary.MahasiswaWithStory)
		assert.Equal(t, int64(1), data.Summary.MahasiswaAcceptedInternship)
		assert.Equal(t, 100.0, data.Summary.InternshipAbsorptionRate)
		assert.Equal(t, int64(1), data.Summary.TotalInvitations)
		assert.Equal(t, int64(1), data.Summary.ActiveInvitations)
		assert.Len(t, data.JobCategories, 1)
		assert.Equal(t, "Backend", data.JobCategories[0].Category)
		assert.Equal(t, 100.0, data.ApplicationStatuses.AcceptanceRate)
		assert.Len(t, data.TopCompanies, 1)
		assert.Equal(t, "PT Stats Jaya", data.TopCompanies[0].CompanyName)
	})
}
