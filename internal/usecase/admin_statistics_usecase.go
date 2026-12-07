package usecase

import (
	"context"
	"math"
	"time"

	"haji-koding/path-finder/internal/model"
	"haji-koding/path-finder/internal/repository"

	"github.com/gofiber/fiber/v3"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

const (
	defaultStatisticsMonths = 6
	maxStatisticsMonths     = 24
	errInvalidMonthsMsg     = "months harus bilangan bulat antara 1 sampai 24"
)

// AdminStatisticsUseCase orchestrates dashboard statistics aggregation for admins.
type AdminStatisticsUseCase struct {
	DB        *gorm.DB
	Log       *logrus.Logger
	StatsRepo *repository.AdminStatisticsRepository
}

// NewAdminStatisticsUseCase constructs an AdminStatisticsUseCase with its required dependencies.
func NewAdminStatisticsUseCase(
	db *gorm.DB,
	log *logrus.Logger,
	statsRepo *repository.AdminStatisticsRepository,
) *AdminStatisticsUseCase {
	return &AdminStatisticsUseCase{
		DB:        db,
		Log:       log,
		StatsRepo: statsRepo,
	}
}

func calculatePercentage(numerator, denominator int64) float64 {
	if denominator <= 0 {
		return 0
	}
	return math.Round((float64(numerator)/float64(denominator))*10000) / 100
}

func loadJakartaLocation() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}

// GetStatistics aggregates platform-wide counts, rates, top companies, and monthly trends.
func (u *AdminStatisticsUseCase) GetStatistics(ctx context.Context, months int) (*model.AdminStatisticsResponse, error) {
	if months == 0 {
		months = defaultStatisticsMonths
	}
	if months < 0 || months > maxStatisticsMonths {
		return nil, fiber.NewError(fiber.StatusBadRequest, errInvalidMonthsMsg)
	}

	now := time.Now()
	loc := loadJakartaLocation()
	nowWIB := now.In(loc)
	currentMonthStart := time.Date(nowWIB.Year(), nowWIB.Month(), 1, 0, 0, 0, 0, loc)
	startMonth := currentMonthStart.AddDate(0, -(months - 1), 0)

	summary, err := u.StatsRepo.GetSummary(ctx, u.DB, now)
	if err != nil {
		u.Log.WithError(err).Error("failed to aggregate admin statistics summary")
		return nil, fiber.ErrInternalServerError
	}
	summary.InternshipAbsorptionRate = calculatePercentage(summary.MahasiswaAcceptedInternship, summary.TotalMahasiswa)

	jobCategories, err := u.StatsRepo.GetJobCategories(ctx, u.DB)
	if err != nil {
		u.Log.WithError(err).Error("failed to aggregate job categories")
		return nil, fiber.ErrInternalServerError
	}

	topCompanies, err := u.StatsRepo.GetTopCompanies(ctx, u.DB)
	if err != nil {
		u.Log.WithError(err).Error("failed to aggregate top companies")
		return nil, fiber.ErrInternalServerError
	}

	trendMap, err := u.StatsRepo.GetMonthlyTrendMap(ctx, u.DB, startMonth)
	if err != nil {
		u.Log.WithError(err).Error("failed to aggregate monthly trends")
		return nil, fiber.ErrInternalServerError
	}

	monthlyTrends := make([]model.MonthlyTrendStat, 0, months)
	for i := 0; i < months; i++ {
		monthKey := startMonth.AddDate(0, i, 0).Format("2006-01")
		entry := trendMap[monthKey]
		entry.Month = monthKey
		monthlyTrends = append(monthlyTrends, entry)
	}

	return &model.AdminStatisticsResponse{
		Months:        months,
		Summary:       summary,
		JobCategories: jobCategories,
		ApplicationStatuses: model.ApplicationStatusStat{
			Pending:        summary.PendingApplications,
			Accepted:       summary.AcceptedApplications,
			Rejected:       summary.RejectedApplications,
			AcceptanceRate: calculatePercentage(summary.AcceptedApplications, summary.TotalApplications),
		},
		TopCompanies:  topCompanies,
		MonthlyTrends: monthlyTrends,
	}, nil
}
