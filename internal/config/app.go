package config

import (
	"haji-koding/path-finder/internal/delivery/http"
	"haji-koding/path-finder/internal/delivery/http/middleware"
	"haji-koding/path-finder/internal/delivery/http/route"
	"haji-koding/path-finder/internal/entity"
	"haji-koding/path-finder/internal/repository"
	"haji-koding/path-finder/internal/service"
	"haji-koding/path-finder/internal/usecase"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	DB       *gorm.DB
	App      *fiber.App
	Log      *logrus.Logger
	Validate *validator.Validate
	Config   *viper.Viper
}

func Bootstrap(config *BootstrapConfig) {
	// Auto migrate entities
	if err := config.DB.AutoMigrate(
		&entity.User{},
		&entity.PasswordReset{},
		&entity.Story{},
		&entity.Job{},
		&entity.Application{},
		&entity.MitraInvitation{},
	); err != nil {
		config.Log.Fatalf("Failed to auto migrate database: %v", err)
	}

	// Partial unique index to protect against concurrency TOCTOU
	if err := config.DB.Exec(`
		CREATE UNIQUE INDEX IF NOT EXISTS idx_unique_active_application
		ON applications (mahasiswa_id)
		WHERE status IN ('pending', 'accepted');
	`).Error; err != nil {
		config.Log.Warnf("Failed to create partial unique index idx_unique_active_application: %v", err)
	}

	// Setup repositories
	userRepository := repository.NewUserRepository(config.Log)
	passwordResetRepository := repository.NewPasswordResetRepository(config.Log)
	storyRepository := repository.NewStoryRepository(config.Log)
	jobRepository := repository.NewJobRepository(config.Log)
	applicationRepository := repository.NewApplicationRepository(config.Log)
	mitraInvitationRepository := repository.NewMitraInvitationRepository(config.Log)
	adminStatisticsRepository := repository.NewAdminStatisticsRepository(config.Log)

	// Setup services
	mailService := service.NewMailService(config.Config, config.Log)
	fcmService := service.NewFCMService(config.Config, config.Log)
	mlService := service.NewMLService(config.Config, config.Log)
	recommendationUseCase := usecase.NewRecommendationUseCase(config.DB, config.Log, storyRepository, jobRepository, mlService)
	recommendationController := http.NewRecommendationController(recommendationUseCase, config.Log)

	// Setup use cases
	userUseCase := usecase.NewUserUseCase(
		config.DB,
		config.Log,
		config.Validate,
		config.Config,
		userRepository,
		passwordResetRepository,
		mailService,
		fcmService,
	)
	mahasiswaUseCase := usecase.NewMahasiswaUseCase(config.DB, config.Log, config.Validate, userRepository)
	storyUseCase := usecase.NewStoryUseCase(config.DB, config.Log, config.Validate, storyRepository)

	jobUseCase := usecase.NewJobUseCase(config.DB, config.Log, config.Validate, jobRepository)
	applicationUseCase := usecase.NewApplicationUseCase(config.DB, config.Log, config.Validate, applicationRepository, jobRepository, userRepository, fcmService)
	mitraInvitationUseCase := usecase.NewMitraInvitationUseCase(config.DB, config.Log, config.Validate, config.Config, mitraInvitationRepository, userRepository)
	adminStatisticsUseCase := usecase.NewAdminStatisticsUseCase(config.DB, config.Log, adminStatisticsRepository)

	// Setup controllers
	userController := http.NewUserController(userUseCase, config.Log)
	adminMahasiswaController := http.NewAdminMahasiswaController(mahasiswaUseCase, config.Log)
	hajiCodingController := http.NewHajiCodingController(config.Log)
	storyController := http.NewStoryController(storyUseCase, config.Log)
	jobController := http.NewJobController(jobUseCase, config.Log)
	applicationController := http.NewApplicationController(applicationUseCase, config.Log)
	mitraInvitationController := http.NewMitraInvitationController(mitraInvitationUseCase, config.Log)
	adminStatisticsController := http.NewAdminStatisticsController(adminStatisticsUseCase, config.Log)

	// Setup middleware
	authMiddleware := middleware.NewAuth(config.Config)
	adminMiddleware := middleware.OnlyAdmin()
	mitraMiddleware := middleware.OnlyMitra()
	mahasiswaMiddleware := middleware.OnlyMahasiswa()

	// Setup routes
	routeConfig := route.RouteConfig{
		App:                       config.App,
		UserController:            userController,
		AdminMahasiswaController:  adminMahasiswaController,
		HajiCodingController:      hajiCodingController,
		StoryController:           storyController,
		JobController:             jobController,
		ApplicationController:     applicationController,
		RecommendationController:  recommendationController,
		MitraInvitationController: mitraInvitationController,
		AdminStatisticsController: adminStatisticsController,
		AuthMiddleware:            authMiddleware,
		AdminMiddleware:           adminMiddleware,
		MitraMiddleware:           mitraMiddleware,
		MahasiswaMiddleware:       mahasiswaMiddleware,
	}
	routeConfig.Setup()
}
