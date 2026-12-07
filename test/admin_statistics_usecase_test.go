package test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"haji-koding/path-finder/internal/config"
	"haji-koding/path-finder/internal/entity"
	"haji-koding/path-finder/internal/model"
	"haji-koding/path-finder/internal/repository"
	"haji-koding/path-finder/internal/usecase"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAdminStatisticsUseCase(t *testing.T) {
	viperConfig := config.NewViper()
	log := config.NewLogger()
	db := config.NewDatabase(viperConfig, log)

	require.NoError(t, db.AutoMigrate(
		&entity.User{},
		&entity.Job{},
		&entity.Application{},
		&entity.Story{},
		&entity.MitraInvitation{},
	))

	cleanDB := func() {
		db.Exec("DELETE FROM applications")
		db.Exec("DELETE FROM jobs")
		db.Exec("DELETE FROM stories")
		db.Exec("DELETE FROM mitra_invitations")
		db.Exec("DELETE FROM users")
	}
	cleanDB()
	t.Cleanup(cleanDB)

	statsRepo := repository.NewAdminStatisticsRepository(log)
	uc := usecase.NewAdminStatisticsUseCase(db, log, statsRepo)
	ctx := context.Background()

	loc, err := time.LoadLocation("Asia/Jakarta")
	require.NoError(t, err)

	assertFiberError := func(t *testing.T, err error, expectedCode int, expectedMsg string) {
		t.Helper()
		require.Error(t, err)
		var fiberErr *fiber.Error
		require.True(t, errors.As(err, &fiberErr), "expected *fiber.Error, got %T: %v", err, err)
		assert.Equal(t, expectedCode, fiberErr.Code)
		assert.Equal(t, expectedMsg, fiberErr.Message)
	}

	t.Run("Empty database returns zeroed summary and non-nil slices with 6 monthly trend slots", func(t *testing.T) {
		cleanDB()

		res, err := uc.GetStatistics(ctx, 0)
		require.NoError(t, err)
		require.NotNil(t, res)

		assert.Equal(t, 6, res.Months)
		assert.Equal(t, model.AdminStatisticsSummary{}, res.Summary)
		assert.Equal(t, model.ApplicationStatusStat{}, res.ApplicationStatuses)

		require.NotNil(t, res.JobCategories)
		assert.Len(t, res.JobCategories, 0)
		require.NotNil(t, res.TopCompanies)
		assert.Len(t, res.TopCompanies, 0)
		require.NotNil(t, res.MonthlyTrends)
		assert.Len(t, res.MonthlyTrends, 6)

		nowWIB := time.Now().In(loc)
		currentMonth := time.Date(nowWIB.Year(), nowWIB.Month(), 1, 0, 0, 0, 0, loc)
		for i := 0; i < 6; i++ {
			expectedMonth := currentMonth.AddDate(0, -(5 - i), 0).Format("2006-01")
			assert.Equal(t, expectedMonth, res.MonthlyTrends[i].Month)
			assert.Equal(t, int64(0), res.MonthlyTrends[i].NewMahasiswa)
			assert.Equal(t, int64(0), res.MonthlyTrends[i].NewMitra)
			assert.Equal(t, int64(0), res.MonthlyTrends[i].NewJobs)
			assert.Equal(t, int64(0), res.MonthlyTrends[i].NewApplications)
			assert.Equal(t, int64(0), res.MonthlyTrends[i].AcceptedApplications)
		}

		rawJSON, err := json.Marshal(res)
		require.NoError(t, err)
		assert.Contains(t, string(rawJSON), `"job_categories":[]`)
		assert.Contains(t, string(rawJSON), `"top_companies":[]`)
	})

	t.Run("Invalid months parameter returns 400 and boundary values succeed", func(t *testing.T) {
		cleanDB()

		_, err := uc.GetStatistics(ctx, -1)
		assertFiberError(t, err, fiber.StatusBadRequest, "months harus bilangan bulat antara 1 sampai 24")

		_, err = uc.GetStatistics(ctx, 25)
		assertFiberError(t, err, fiber.StatusBadRequest, "months harus bilangan bulat antara 1 sampai 24")

		res1, err := uc.GetStatistics(ctx, 1)
		require.NoError(t, err)
		assert.Equal(t, 1, res1.Months)
		assert.Len(t, res1.MonthlyTrends, 1)

		res24, err := uc.GetStatistics(ctx, 24)
		require.NoError(t, err)
		assert.Equal(t, 24, res24.Months)
		assert.Len(t, res24.MonthlyTrends, 24)
	})

	t.Run("Full dataset computes accurate summary, categories, statuses, top companies, and monthly trends", func(t *testing.T) {
		cleanDB()

		nowWIB := time.Now().In(loc)
		m0 := time.Date(nowWIB.Year(), nowWIB.Month(), 1, 10, 0, 0, 0, loc)
		m1 := m0.AddDate(0, -1, 0)
		m2 := m0.AddDate(0, -2, 0)
		m3 := m0.AddDate(0, -3, 0)
		m4 := m0.AddDate(0, -4, 0)

		createUser := func(name, email, role string, createdAt time.Time) string {
			id := uuid.NewString()
			u := &entity.User{
				ID:        id,
				Name:      name,
				Email:     email,
				Password:  "hashed-password",
				Role:      role,
				CreatedAt: createdAt,
				UpdatedAt: createdAt,
			}
			require.NoError(t, db.Create(u).Error)
			return id
		}

		createJob := func(mitraID, title, category, status string, createdAt time.Time) string {
			id := uuid.NewString()
			j := &entity.Job{
				ID:        id,
				MitraID:   &mitraID,
				Title:     title,
				Category:  category,
				Status:    status,
				CreatedAt: createdAt,
				UpdatedAt: createdAt,
			}
			require.NoError(t, db.Create(j).Error)
			return id
		}

		createApp := func(jobID, mhsID, status string, createdAt time.Time) string {
			id := uuid.NewString()
			a := &entity.Application{
				ID:          id,
				JobID:       jobID,
				MahasiswaID: mhsID,
				Status:      status,
				CreatedAt:   createdAt,
				UpdatedAt:   createdAt,
			}
			require.NoError(t, db.Create(a).Error)
			return id
		}

		createStory := func(userID, content string, createdAt time.Time) string {
			id := uuid.NewString()
			s := &entity.Story{
				ID:        id,
				UserID:    userID,
				Content:   content,
				WordCount: 10,
				CreatedAt: createdAt,
				UpdatedAt: createdAt,
			}
			require.NoError(t, db.Create(s).Error)
			return id
		}

		createInvitation := func(code, status string, expiredAt time.Time) string {
			id := uuid.NewString()
			inv := &entity.MitraInvitation{
				ID:        id,
				Code:      code,
				Status:    status,
				ExpiredAt: expiredAt,
			}
			require.NoError(t, db.Create(inv).Error)
			return id
		}

		// 1 Admin
		adminID := createUser("Admin Satu", "admin-stats@example.com", entity.RoleAdmin, m4)

		// 6 Mahasiswa across m4 (2), m2 (2), m0 (2)
		mhs1 := createUser("Mhs 1", "mhs1@example.com", entity.RoleMahasiswa, m4)
		mhs2 := createUser("Mhs 2", "mhs2@example.com", entity.RoleMahasiswa, m4)
		mhs3 := createUser("Mhs 3", "mhs3@example.com", entity.RoleMahasiswa, m2)
		mhs4 := createUser("Mhs 4", "mhs4@example.com", entity.RoleMahasiswa, m2)
		mhs5 := createUser("Mhs 5", "mhs5@example.com", entity.RoleMahasiswa, m0)
		_ = createUser("Mhs 6", "mhs6@example.com", entity.RoleMahasiswa, m0)

		// Stories: mhs1 has 2 stories, mhs2 has 1 story, admin has 1 story (ignored for mahasiswa_with_story)
		createStory(mhs1, "Story 1", m4)
		createStory(mhs1, "Story 2", m2)
		createStory(mhs2, "Story 3", m4)
		createStory(adminID, "Admin Story", m4)

		// 6 Mitra across m4 (1), m2 (2), m0 (3)
		mitra1 := createUser("PT Alpha Tech", "mitra1@example.com", entity.RoleMitra, m4)
		mitra2 := createUser("PT Beta Cloud", "mitra2@example.com", entity.RoleMitra, m2)
		mitra3 := createUser("PT Gamma Data", "mitra3@example.com", entity.RoleMitra, m2)
		mitra4 := createUser("PT Delta AI", "mitra4@example.com", entity.RoleMitra, m0)
		mitra5 := createUser("PT Epsilon Net", "mitra5@example.com", entity.RoleMitra, m0)
		mitra6 := createUser("PT Zeta Labs", "mitra6@example.com", entity.RoleMitra, m0)

		// 9 Jobs (6 aktif, 3 ditutup) across m4 (2), m2 (4), m0 (3)
		j1 := createJob(mitra1, "Backend 1", "Backend Developer Intern", entity.JobStatusAktif, m4)
		j2 := createJob(mitra1, "Frontend 1", "Frontend Developer Intern", entity.JobStatusDitutup, m4)
		j3 := createJob(mitra2, "Backend 2", "Backend Developer Intern", entity.JobStatusAktif, m2)
		j4 := createJob(mitra2, "Backend 3", "Backend Developer Intern", entity.JobStatusAktif, m2)
		_ = createJob(mitra2, "Data 1", "Data Analyst Intern", entity.JobStatusDitutup, m2)
		j6 := createJob(mitra3, "Frontend 2", "Frontend Developer Intern", entity.JobStatusAktif, m2)
		_ = createJob(mitra4, "Backend 4", "Backend Developer Intern", entity.JobStatusDitutup, m0)
		_ = createJob(mitra5, "Frontend 3", "Frontend Developer Intern", entity.JobStatusAktif, m0)
		_ = createJob(mitra6, "Data 2", "Data Analyst Intern", entity.JobStatusAktif, m0)

		// 7 Applications (2 accepted, 3 pending, 2 rejected) across m4 (2), m2 (3), m0 (2)
		// mhs1 has 2 apps (1 accepted, 1 rejected) -> distinct mahasiswa_accepted_internship counts mhs1 once
		createApp(j1, mhs1, entity.ApplicationStatusAccepted, m4)
		createApp(j2, mhs1, entity.ApplicationStatusRejected, m4)
		createApp(j1, mhs2, entity.ApplicationStatusPending, m2)
		createApp(j3, mhs3, entity.ApplicationStatusAccepted, m2)
		createApp(j4, mhs4, entity.ApplicationStatusPending, m2)
		createApp(j6, mhs5, entity.ApplicationStatusPending, m0)
		createApp(j6, mhs4, entity.ApplicationStatusRejected, m0)

		// 5 Invitations: 1 active (future), 1 used, 1 revoked, 1 active-but-expired, 1 explicit expired
		future := time.Now().Add(7 * 24 * time.Hour)
		past := time.Now().Add(-1 * time.Hour)
		createInvitation("100001", entity.InvitationStatusActive, future)
		createInvitation("100002", entity.InvitationStatusUsed, future)
		createInvitation("100003", entity.InvitationStatusRevoked, future)
		createInvitation("100004", entity.InvitationStatusActive, past)
		createInvitation("100005", entity.InvitationStatusExpired, past)

		res, err := uc.GetStatistics(ctx, 5)
		require.NoError(t, err)
		require.NotNil(t, res)

		assert.Equal(t, 5, res.Months)

		// Summary assertions
		assert.Equal(t, int64(6), res.Summary.TotalMahasiswa)
		assert.Equal(t, int64(6), res.Summary.TotalMitra)
		assert.Equal(t, int64(1), res.Summary.TotalAdmin)
		assert.Equal(t, int64(9), res.Summary.TotalJobs)
		assert.Equal(t, int64(6), res.Summary.ActiveJobs)
		assert.Equal(t, int64(3), res.Summary.ClosedJobs)
		assert.Equal(t, int64(7), res.Summary.TotalApplications)
		assert.Equal(t, int64(3), res.Summary.PendingApplications)
		assert.Equal(t, int64(2), res.Summary.AcceptedApplications)
		assert.Equal(t, int64(2), res.Summary.RejectedApplications)
		assert.Equal(t, int64(2), res.Summary.MahasiswaWithStory)
		assert.Equal(t, int64(4), res.Summary.MahasiswaWithoutStory)
		assert.Equal(t, int64(2), res.Summary.MahasiswaAcceptedInternship)
		assert.Equal(t, 33.33, res.Summary.InternshipAbsorptionRate)
		assert.Equal(t, int64(5), res.Summary.TotalInvitations)
		assert.Equal(t, int64(1), res.Summary.ActiveInvitations)
		assert.Equal(t, int64(1), res.Summary.UsedInvitations)
		assert.Equal(t, int64(1), res.Summary.RevokedInvitations)
		assert.Equal(t, int64(2), res.Summary.ExpiredInvitations)

		// Application statuses assertions
		assert.Equal(t, model.ApplicationStatusStat{
			Pending:        3,
			Accepted:       2,
			Rejected:       2,
			AcceptanceRate: 28.57,
		}, res.ApplicationStatuses)

		// Job categories assertions (total DESC, category ASC)
		require.Len(t, res.JobCategories, 3)
		assert.Equal(t, []model.JobCategoryStat{
			{Category: "Backend Developer Intern", Total: 4, Active: 3, Closed: 1},
			{Category: "Frontend Developer Intern", Total: 3, Active: 2, Closed: 1},
			{Category: "Data Analyst Intern", Total: 2, Active: 1, Closed: 1},
		}, res.JobCategories)

		// Top companies assertions (max 5, ordered total_applications DESC, total_jobs DESC, company_name ASC)
		require.Len(t, res.TopCompanies, 5)
		assert.Equal(t, []model.TopCompanyStat{
			{MitraID: mitra1, CompanyName: "PT Alpha Tech", TotalJobs: 2, TotalApplications: 3, AcceptedApplications: 1},
			{MitraID: mitra2, CompanyName: "PT Beta Cloud", TotalJobs: 3, TotalApplications: 2, AcceptedApplications: 1},
			{MitraID: mitra3, CompanyName: "PT Gamma Data", TotalJobs: 1, TotalApplications: 2, AcceptedApplications: 0},
			{MitraID: mitra4, CompanyName: "PT Delta AI", TotalJobs: 1, TotalApplications: 0, AcceptedApplications: 0},
			{MitraID: mitra5, CompanyName: "PT Epsilon Net", TotalJobs: 1, TotalApplications: 0, AcceptedApplications: 0},
		}, res.TopCompanies)

		// Monthly trends assertions (oldest m4 -> newest m0, m3 and m1 filled with 0)
		require.Len(t, res.MonthlyTrends, 5)
		assert.Equal(t, []model.MonthlyTrendStat{
			{Month: m4.Format("2006-01"), NewMahasiswa: 2, NewMitra: 1, NewJobs: 2, NewApplications: 2, AcceptedApplications: 1},
			{Month: m3.Format("2006-01"), NewMahasiswa: 0, NewMitra: 0, NewJobs: 0, NewApplications: 0, AcceptedApplications: 0},
			{Month: m2.Format("2006-01"), NewMahasiswa: 2, NewMitra: 2, NewJobs: 4, NewApplications: 3, AcceptedApplications: 1},
			{Month: m1.Format("2006-01"), NewMahasiswa: 0, NewMitra: 0, NewJobs: 0, NewApplications: 0, AcceptedApplications: 0},
			{Month: m0.Format("2006-01"), NewMahasiswa: 2, NewMitra: 3, NewJobs: 3, NewApplications: 2, AcceptedApplications: 0},
		}, res.MonthlyTrends)
	})
}
