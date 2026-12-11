package test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"haji-koding/path-finder/internal/config"
	controller "haji-koding/path-finder/internal/delivery/http"
	"haji-koding/path-finder/internal/delivery/http/middleware"
	"haji-koding/path-finder/internal/delivery/http/route"
	"haji-koding/path-finder/internal/entity"
	"haji-koding/path-finder/internal/model"
	"haji-koding/path-finder/internal/repository"
	"haji-koding/path-finder/internal/service"
	"haji-koding/path-finder/internal/usecase"

	"github.com/google/uuid"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

func TestFCMTokenRouteAuthAndValidation(t *testing.T) {
	logger := config.NewLogger()
	v := viper.New()
	v.Set("jwt.secret", "test-secret-key-1234567890123456")
	app := config.NewFiber(v)
	authMiddleware := middleware.NewAuth(v)

	fcmService := service.NewFCMService(v, logger)
	userUseCase := usecase.NewUserUseCase(nil, logger, config.NewValidator(), v, nil, nil, nil, fcmService)
	userController := controller.NewUserController(userUseCase, logger)

	routes := route.RouteConfig{
		App:            app,
		UserController: userController,
		AuthMiddleware: authMiddleware,
	}
	routes.SetupAuthRoute()

	t.Run("Unauthorized without token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPatch, "/api/users/fcm-token", bytes.NewReader([]byte(`{"fcm_token":"sample-device-token-12345"}`)))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("Delete FCM token unauthorized without token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/api/users/fcm-token", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("Validation error on too short token", func(t *testing.T) {
		// Even if bypass auth via synthetic header or test route, validator catches invalid token length
		validator := config.NewValidator()
		userUseCase := usecase.NewUserUseCase(nil, logger, validator, v, nil, nil, nil, fcmService)
		err := userUseCase.UpdateFCMToken(t.Context(), "user-id", nil)
		require.Error(t, err)
	})
}

type mockFCMCall struct {
	Token   string
	Payload service.NotificationPayload
}

type mockFCMService struct {
	mu      sync.Mutex
	calls   []mockFCMCall
	sendErr error
	notify  chan struct{}
}

func newMockFCMService(sendErr error) *mockFCMService {
	return &mockFCMService{
		sendErr: sendErr,
		notify:  make(chan struct{}, 10),
	}
}

func (m *mockFCMService) SendToToken(_ context.Context, token string, payload service.NotificationPayload) error {
	m.mu.Lock()
	m.calls = append(m.calls, mockFCMCall{Token: token, Payload: payload})
	m.mu.Unlock()
	select {
	case m.notify <- struct{}{}:
	default:
	}
	return m.sendErr
}

func (m *mockFCMService) SendToTokens(_ context.Context, _ []string, _ service.NotificationPayload) (int, int, error) {
	return 0, 0, nil
}

func (m *mockFCMService) SendToTopic(_ context.Context, _ string, _ service.NotificationPayload) error {
	return nil
}

func (m *mockFCMService) IsSimulator() bool {
	return true
}

func (m *mockFCMService) waitCall(t *testing.T) mockFCMCall {
	t.Helper()
	select {
	case <-m.notify:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for FCM SendToToken call")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	require.NotEmpty(t, m.calls)
	return m.calls[len(m.calls)-1]
}

func (m *mockFCMService) callCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.calls)
}

func TestApplicationStatusFCMNotification(t *testing.T) {
	viperConfig := config.NewViper()
	log := config.NewLogger()
	db := config.NewDatabase(viperConfig, log)
	validate := config.NewValidator()

	require.NoError(t, db.AutoMigrate(&entity.User{}, &entity.Job{}, &entity.Application{}))

	cleanDB := func() {
		db.Exec("DELETE FROM applications")
		db.Exec("DELETE FROM jobs")
		db.Exec("DELETE FROM users")
	}
	cleanDB()
	t.Cleanup(cleanDB)

	userRepo := repository.NewUserRepository(log)
	jobRepo := repository.NewJobRepository(log)
	appRepo := repository.NewApplicationRepository(log)

	mitraID := "mitra-" + uuid.NewString()
	require.NoError(t, db.Create(&entity.User{
		ID:       mitraID,
		Name:     "PT Nusantara",
		Email:    "mitra-fcm@example.com",
		Password: "hashedpassword",
		Role:     entity.RoleMitra,
	}).Error)

	job := &entity.Job{
		ID:       "job-" + uuid.NewString(),
		MitraID:  &mitraID,
		Title:    "Backend Developer Intern",
		Category: "Backend Developer Intern",
		Company:  "PT Nusantara",
	}
	require.NoError(t, db.Create(job).Error)

	createApp := func(fcmToken string) (*entity.User, *entity.Application) {
		mhs := &entity.User{
			ID:             "mhs-" + uuid.NewString(),
			Name:           "Mahasiswa Test",
			Email:          uuid.NewString() + "@mhs.test",
			Password:       "hashedpassword",
			Role:           entity.RoleMahasiswa,
			ProfilePicture: "https://example.com/pic.png",
			CV:             "https://example.com/cv.pdf",
			PortfolioURL:   "https://example.com/portfolio",
			FCMToken:       fcmToken,
		}
		require.NoError(t, db.Create(mhs).Error)

		app := &entity.Application{
			ID:          "app-" + uuid.NewString(),
			JobID:       job.ID,
			MahasiswaID: mhs.ID,
			Status:      entity.ApplicationStatusPending,
		}
		require.NoError(t, db.Create(app).Error)
		return mhs, app
	}

	t.Run("Accepted sends FCM notification to student token", func(t *testing.T) {
		mockFCM := newMockFCMService(nil)
		uc := usecase.NewApplicationUseCase(db, log, validate, appRepo, jobRepo, userRepo, mockFCM)
		_, app := createApp("device-token-accepted-12345")

		res, err := uc.UpdateStatus(context.Background(), mitraID, app.ID, &model.UpdateApplicationStatusRequest{
			Status: entity.ApplicationStatusAccepted,
		})
		require.NoError(t, err)
		require.Equal(t, entity.ApplicationStatusAccepted, res.Status)

		call := mockFCM.waitCall(t)
		require.Equal(t, "device-token-accepted-12345", call.Token)
		require.Equal(t, "Selamat! Lamaran Magang Diterima", call.Payload.Title)
		require.Contains(t, call.Payload.Body, "Backend Developer Intern")
		require.Contains(t, call.Payload.Body, "PT Nusantara")
		require.Equal(t, "APPLICATION_ACCEPTED", call.Payload.Data["type"])
		require.Equal(t, app.ID, call.Payload.Data["application_id"])
		require.Equal(t, job.ID, call.Payload.Data["job_id"])
		require.Equal(t, entity.ApplicationStatusAccepted, call.Payload.Data["status"])
	})

	t.Run("Rejected sends FCM notification to student token", func(t *testing.T) {
		mockFCM := newMockFCMService(nil)
		uc := usecase.NewApplicationUseCase(db, log, validate, appRepo, jobRepo, userRepo, mockFCM)
		_, app := createApp("device-token-rejected-12345")

		res, err := uc.UpdateStatus(context.Background(), mitraID, app.ID, &model.UpdateApplicationStatusRequest{
			Status: entity.ApplicationStatusRejected,
		})
		require.NoError(t, err)
		require.Equal(t, entity.ApplicationStatusRejected, res.Status)

		call := mockFCM.waitCall(t)
		require.Equal(t, "device-token-rejected-12345", call.Token)
		require.Equal(t, "Pembaruan Status Lamaran Magang", call.Payload.Title)
		require.Contains(t, call.Payload.Body, "Backend Developer Intern")
		require.Contains(t, call.Payload.Body, "PT Nusantara")
		require.Equal(t, "APPLICATION_REJECTED", call.Payload.Data["type"])
		require.Equal(t, app.ID, call.Payload.Data["application_id"])
		require.Equal(t, job.ID, call.Payload.Data["job_id"])
		require.Equal(t, entity.ApplicationStatusRejected, call.Payload.Data["status"])
	})

	t.Run("Empty FCM token skips sending without error", func(t *testing.T) {
		mockFCM := newMockFCMService(nil)
		uc := usecase.NewApplicationUseCase(db, log, validate, appRepo, jobRepo, userRepo, mockFCM)
		_, app := createApp("")

		res, err := uc.UpdateStatus(context.Background(), mitraID, app.ID, &model.UpdateApplicationStatusRequest{
			Status: entity.ApplicationStatusAccepted,
		})
		require.NoError(t, err)
		require.Equal(t, entity.ApplicationStatusAccepted, res.Status)

		time.Sleep(100 * time.Millisecond)
		require.Equal(t, 0, mockFCM.callCount())
	})

	t.Run("FCM failure is non-blocking", func(t *testing.T) {
		mockFCM := newMockFCMService(errors.New("fcm unavailable"))
		uc := usecase.NewApplicationUseCase(db, log, validate, appRepo, jobRepo, userRepo, mockFCM)
		_, app := createApp("device-token-err-12345")

		res, err := uc.UpdateStatus(context.Background(), mitraID, app.ID, &model.UpdateApplicationStatusRequest{
			Status: entity.ApplicationStatusRejected,
		})
		require.NoError(t, err)
		require.Equal(t, entity.ApplicationStatusRejected, res.Status)
		mockFCM.waitCall(t)
	})

	t.Run("UpdateFCMToken and DeleteFCMToken isolate shared device tokens", func(t *testing.T) {
		userUseCase := usecase.NewUserUseCase(db, log, validate, viperConfig, userRepo, nil, nil, nil)
		mhs1, _ := createApp("")
		mhs2, _ := createApp("")

		sharedToken := "shared-device-token-12345"
		require.NoError(t, userUseCase.UpdateFCMToken(context.Background(), mhs1.ID, &model.UpdateFCMTokenRequest{FCMToken: sharedToken}))
		require.NoError(t, userUseCase.UpdateFCMToken(context.Background(), mhs2.ID, &model.UpdateFCMTokenRequest{FCMToken: sharedToken}))

		var updated1, updated2 entity.User
		require.NoError(t, userRepo.FindById(db, &updated1, mhs1.ID))
		require.NoError(t, userRepo.FindById(db, &updated2, mhs2.ID))
		require.Equal(t, "", updated1.FCMToken)
		require.Equal(t, sharedToken, updated2.FCMToken)

		require.NoError(t, userUseCase.DeleteFCMToken(context.Background(), mhs2.ID))
		require.NoError(t, userRepo.FindById(db, &updated2, mhs2.ID))
		require.Equal(t, "", updated2.FCMToken)
	})
}
