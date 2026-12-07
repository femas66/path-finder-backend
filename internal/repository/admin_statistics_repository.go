package repository

import (
	"context"
	"time"

	"haji-koding/path-finder/internal/model"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

// AdminStatisticsRepository executes PostgreSQL aggregation queries for the admin dashboard.
type AdminStatisticsRepository struct {
	Log *logrus.Logger
}

// NewAdminStatisticsRepository constructs an AdminStatisticsRepository.
func NewAdminStatisticsRepository(log *logrus.Logger) *AdminStatisticsRepository {
	return &AdminStatisticsRepository{Log: log}
}

type userRoleCounts struct {
	TotalMahasiswa int64 `gorm:"column:total_mahasiswa"`
	TotalMitra     int64 `gorm:"column:total_mitra"`
	TotalAdmin     int64 `gorm:"column:total_admin"`
}

type jobCounts struct {
	TotalJobs  int64 `gorm:"column:total_jobs"`
	ActiveJobs int64 `gorm:"column:active_jobs"`
	ClosedJobs int64 `gorm:"column:closed_jobs"`
}

type applicationCounts struct {
	TotalApplications           int64 `gorm:"column:total_applications"`
	PendingApplications         int64 `gorm:"column:pending_applications"`
	AcceptedApplications        int64 `gorm:"column:accepted_applications"`
	RejectedApplications        int64 `gorm:"column:rejected_applications"`
	MahasiswaAcceptedInternship int64 `gorm:"column:mahasiswa_accepted_internship"`
}

type invitationCounts struct {
	TotalInvitations   int64 `gorm:"column:total_invitations"`
	ActiveInvitations  int64 `gorm:"column:active_invitations"`
	UsedInvitations    int64 `gorm:"column:used_invitations"`
	RevokedInvitations int64 `gorm:"column:revoked_invitations"`
	ExpiredInvitations int64 `gorm:"column:expired_invitations"`
}

type monthlyUserRow struct {
	Month        string `gorm:"column:month"`
	NewMahasiswa int64  `gorm:"column:new_mahasiswa"`
	NewMitra     int64  `gorm:"column:new_mitra"`
}

type monthlyJobRow struct {
	Month   string `gorm:"column:month"`
	NewJobs int64  `gorm:"column:new_jobs"`
}

type monthlyApplicationRow struct {
	Month                string `gorm:"column:month"`
	NewApplications      int64  `gorm:"column:new_applications"`
	AcceptedApplications int64  `gorm:"column:accepted_applications"`
}

// GetSummary aggregates top-level user, job, application, story, and invitation counts.
func (r *AdminStatisticsRepository) GetSummary(ctx context.Context, db *gorm.DB, now time.Time) (model.AdminStatisticsSummary, error) {
	var summary model.AdminStatisticsSummary

	var users userRoleCounts
	if err := db.WithContext(ctx).Raw(`
		SELECT
			COALESCE(COUNT(*) FILTER (WHERE role = 'mahasiswa'), 0) AS total_mahasiswa,
			COALESCE(COUNT(*) FILTER (WHERE role = 'mitra'), 0) AS total_mitra,
			COALESCE(COUNT(*) FILTER (WHERE role = 'admin'), 0) AS total_admin
		FROM users
	`).Scan(&users).Error; err != nil {
		return summary, err
	}

	var jobs jobCounts
	if err := db.WithContext(ctx).Raw(`
		SELECT
			COALESCE(COUNT(*), 0) AS total_jobs,
			COALESCE(COUNT(*) FILTER (WHERE status = 'aktif'), 0) AS active_jobs,
			COALESCE(COUNT(*) FILTER (WHERE status = 'ditutup'), 0) AS closed_jobs
		FROM jobs
	`).Scan(&jobs).Error; err != nil {
		return summary, err
	}

	var apps applicationCounts
	if err := db.WithContext(ctx).Raw(`
		SELECT
			COALESCE(COUNT(*), 0) AS total_applications,
			COALESCE(COUNT(*) FILTER (WHERE status = 'pending'), 0) AS pending_applications,
			COALESCE(COUNT(*) FILTER (WHERE status = 'accepted'), 0) AS accepted_applications,
			COALESCE(COUNT(*) FILTER (WHERE status = 'rejected'), 0) AS rejected_applications,
			COALESCE(COUNT(DISTINCT mahasiswa_id) FILTER (WHERE status = 'accepted'), 0) AS mahasiswa_accepted_internship
		FROM applications
	`).Scan(&apps).Error; err != nil {
		return summary, err
	}

	var mahasiswaWithStory int64
	if err := db.WithContext(ctx).Raw(`
		SELECT COALESCE(COUNT(DISTINCT stories.user_id), 0) AS mahasiswa_with_story
		FROM stories
		INNER JOIN users ON users.id = stories.user_id
		WHERE users.role = 'mahasiswa'
	`).Scan(&mahasiswaWithStory).Error; err != nil {
		return summary, err
	}

	var invs invitationCounts
	if err := db.WithContext(ctx).Raw(`
		SELECT
			COALESCE(COUNT(*), 0) AS total_invitations,
			COALESCE(COUNT(*) FILTER (WHERE status = 'active' AND expired_at > ?), 0) AS active_invitations,
			COALESCE(COUNT(*) FILTER (WHERE status = 'used'), 0) AS used_invitations,
			COALESCE(COUNT(*) FILTER (WHERE status = 'revoked'), 0) AS revoked_invitations,
			COALESCE(COUNT(*) FILTER (WHERE status = 'expired' OR (status = 'active' AND expired_at <= ?)), 0) AS expired_invitations
		FROM mitra_invitations
	`, now, now).Scan(&invs).Error; err != nil {
		return summary, err
	}

	summary = model.AdminStatisticsSummary{
		TotalMahasiswa:              users.TotalMahasiswa,
		TotalMitra:                  users.TotalMitra,
		TotalAdmin:                  users.TotalAdmin,
		TotalJobs:                   jobs.TotalJobs,
		ActiveJobs:                  jobs.ActiveJobs,
		ClosedJobs:                  jobs.ClosedJobs,
		TotalApplications:           apps.TotalApplications,
		PendingApplications:         apps.PendingApplications,
		AcceptedApplications:        apps.AcceptedApplications,
		RejectedApplications:        apps.RejectedApplications,
		MahasiswaWithStory:          mahasiswaWithStory,
		MahasiswaWithoutStory:       users.TotalMahasiswa - mahasiswaWithStory,
		MahasiswaAcceptedInternship: apps.MahasiswaAcceptedInternship,
		TotalInvitations:            invs.TotalInvitations,
		ActiveInvitations:           invs.ActiveInvitations,
		UsedInvitations:             invs.UsedInvitations,
		RevokedInvitations:          invs.RevokedInvitations,
		ExpiredInvitations:          invs.ExpiredInvitations,
	}

	return summary, nil
}

// GetJobCategories aggregates job counts grouped by category.
func (r *AdminStatisticsRepository) GetJobCategories(ctx context.Context, db *gorm.DB) ([]model.JobCategoryStat, error) {
	stats := []model.JobCategoryStat{}
	if err := db.WithContext(ctx).Raw(`
		SELECT
			category,
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE status = 'aktif') AS active,
			COUNT(*) FILTER (WHERE status = 'ditutup') AS closed
		FROM jobs
		GROUP BY category
		ORDER BY total DESC, category ASC
	`).Scan(&stats).Error; err != nil {
		return nil, err
	}
	if stats == nil {
		return []model.JobCategoryStat{}, nil
	}
	return stats, nil
}

// GetTopCompanies aggregates the top 5 mitra companies by application and job counts.
func (r *AdminStatisticsRepository) GetTopCompanies(ctx context.Context, db *gorm.DB) ([]model.TopCompanyStat, error) {
	stats := []model.TopCompanyStat{}
	if err := db.WithContext(ctx).Raw(`
		SELECT
			u.id AS mitra_id,
			u.name AS company_name,
			COUNT(DISTINCT j.id) AS total_jobs,
			COUNT(a.id) AS total_applications,
			COUNT(a.id) FILTER (WHERE a.status = 'accepted') AS accepted_applications
		FROM users u
		LEFT JOIN jobs j ON j.mitra_id = u.id
		LEFT JOIN applications a ON a.job_id = j.id
		WHERE u.role = 'mitra'
		GROUP BY u.id, u.name
		ORDER BY total_applications DESC, total_jobs DESC, company_name ASC
		LIMIT 5
	`).Scan(&stats).Error; err != nil {
		return nil, err
	}
	if stats == nil {
		return []model.TopCompanyStat{}, nil
	}
	return stats, nil
}

// GetMonthlyTrendMap aggregates monthly counts keyed by YYYY-MM in Asia/Jakarta starting at startAt.
func (r *AdminStatisticsRepository) GetMonthlyTrendMap(ctx context.Context, db *gorm.DB, startAt time.Time) (map[string]model.MonthlyTrendStat, error) {
	trends := make(map[string]model.MonthlyTrendStat)

	var userRows []monthlyUserRow
	if err := db.WithContext(ctx).Raw(`
		SELECT
			TO_CHAR(DATE_TRUNC('month', created_at AT TIME ZONE 'Asia/Jakarta'), 'YYYY-MM') AS month,
			COUNT(*) FILTER (WHERE role = 'mahasiswa') AS new_mahasiswa,
			COUNT(*) FILTER (WHERE role = 'mitra') AS new_mitra
		FROM users
		WHERE created_at >= ?
		GROUP BY 1
		ORDER BY 1 ASC
	`, startAt).Scan(&userRows).Error; err != nil {
		return nil, err
	}
	for _, row := range userRows {
		entry := trends[row.Month]
		entry.Month = row.Month
		entry.NewMahasiswa = row.NewMahasiswa
		entry.NewMitra = row.NewMitra
		trends[row.Month] = entry
	}

	var jobRows []monthlyJobRow
	if err := db.WithContext(ctx).Raw(`
		SELECT
			TO_CHAR(DATE_TRUNC('month', created_at AT TIME ZONE 'Asia/Jakarta'), 'YYYY-MM') AS month,
			COUNT(*) AS new_jobs
		FROM jobs
		WHERE created_at >= ?
		GROUP BY 1
		ORDER BY 1 ASC
	`, startAt).Scan(&jobRows).Error; err != nil {
		return nil, err
	}
	for _, row := range jobRows {
		entry := trends[row.Month]
		entry.Month = row.Month
		entry.NewJobs = row.NewJobs
		trends[row.Month] = entry
	}

	var appRows []monthlyApplicationRow
	if err := db.WithContext(ctx).Raw(`
		SELECT
			TO_CHAR(DATE_TRUNC('month', created_at AT TIME ZONE 'Asia/Jakarta'), 'YYYY-MM') AS month,
			COUNT(*) AS new_applications,
			COUNT(*) FILTER (WHERE status = 'accepted') AS accepted_applications
		FROM applications
		WHERE created_at >= ?
		GROUP BY 1
		ORDER BY 1 ASC
	`, startAt).Scan(&appRows).Error; err != nil {
		return nil, err
	}
	for _, row := range appRows {
		entry := trends[row.Month]
		entry.Month = row.Month
		entry.NewApplications = row.NewApplications
		entry.AcceptedApplications = row.AcceptedApplications
		trends[row.Month] = entry
	}

	return trends, nil
}
