package http

import (
	"strconv"

	"haji-koding/path-finder/internal/model"
	"haji-koding/path-finder/internal/usecase"

	"github.com/gofiber/fiber/v3"
	"github.com/sirupsen/logrus"
)

type UserController struct {
	UseCase *usecase.UserUseCase
	Log     *logrus.Logger
}

func NewUserController(useCase *usecase.UserUseCase, logger *logrus.Logger) *UserController {
	return &UserController{
		UseCase: useCase,
		Log:     logger,
	}
}

func (c *UserController) Register(ctx fiber.Ctx) error {
	request := new(model.RegisterUserRequest)
	if err := ctx.Bind().Body(request); err != nil {
		c.Log.Warnf("Failed to parse register request body: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Success: false,
			Message: "Permintaan tidak valid",
			Errors:  err.Error(),
		})
	}

	response, err := c.UseCase.Register(ctx.Context(), request)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusCreated).JSON(model.WebResponse[*model.UserResponse]{
		Success: true,
		Message: "Registrasi berhasil",
		Data:    response,
	})
}

func (c *UserController) Login(ctx fiber.Ctx) error {
	request := new(model.LoginUserRequest)
	if err := ctx.Bind().Body(request); err != nil {
		c.Log.Warnf("Failed to parse login request body: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Success: false,
			Message: "Permintaan tidak valid",
			Errors:  err.Error(),
		})
	}

	response, err := c.UseCase.Login(ctx.Context(), request)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(model.WebResponse[*model.LoginResponse]{
		Success: true,
		Message: "Login berhasil",
		Data:    response,
	})
}

func (c *UserController) Current(ctx fiber.Ctx) error {
	userID, ok := ctx.Locals("user_id").(string)
	if !ok || userID == "" {
		return ctx.Status(fiber.StatusUnauthorized).JSON(model.WebResponse[any]{
			Success: false,
			Message: "Unauthorized",
			Errors:  "unauthorized",
		})
	}

	response, err := c.UseCase.Current(ctx.Context(), userID)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(model.WebResponse[*model.UserResponse]{
		Success: true,
		Message: "Berhasil mengambil data pengguna",
		Data:    response,
	})
}

func (c *UserController) AdminDashboard(ctx fiber.Ctx) error {
	return ctx.Status(fiber.StatusOK).JSON(model.WebResponse[fiber.Map]{
		Success: true,
		Message: "Selamat datang di Dashboard Admin",
		Data: fiber.Map{
			"user_id": ctx.Locals("user_id"),
			"role":    ctx.Locals("role"),
			"email":   ctx.Locals("email"),
		},
	})
}

func (c *UserController) MitraDashboard(ctx fiber.Ctx) error {
	return ctx.Status(fiber.StatusOK).JSON(model.WebResponse[fiber.Map]{
		Success: true,
		Message: "Selamat datang di Dashboard Mitra",
		Data: fiber.Map{
			"user_id": ctx.Locals("user_id"),
			"role":    ctx.Locals("role"),
			"email":   ctx.Locals("email"),
		},
	})
}

func (c *UserController) MahasiswaDashboard(ctx fiber.Ctx) error {
	return ctx.Status(fiber.StatusOK).JSON(model.WebResponse[fiber.Map]{
		Success: true,
		Message: "Selamat datang di Dashboard Mahasiswa",
		Data: fiber.Map{
			"user_id": ctx.Locals("user_id"),
			"role":    ctx.Locals("role"),
			"email":   ctx.Locals("email"),
		},
	})
}

// OnboardingMitraProfile handles initial company profile completion for mitra users.
func (c *UserController) OnboardingMitraProfile(ctx fiber.Ctx) error {
	userID, ok := ctx.Locals("user_id").(string)
	if !ok || userID == "" {
		return ctx.Status(fiber.StatusUnauthorized).JSON(model.WebResponse[any]{
			Success: false,
			Message: "Unauthorized",
			Errors:  "unauthorized",
		})
	}

	request := new(model.OnboardingMitraProfileRequest)
	if err := ctx.Bind().Body(request); err != nil {
		c.Log.Warnf("Failed to parse onboarding mitra profile request body: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Success: false,
			Message: "Permintaan tidak valid",
			Errors:  err.Error(),
		})
	}

	response, err := c.UseCase.OnboardingMitraProfile(ctx.Context(), userID, request)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(model.WebResponse[*model.UserResponse]{
		Success: true,
		Message: "Onboarding profil mitra berhasil",
		Data:    response,
	})
}

func (c *UserController) UpdateMitraProfile(ctx fiber.Ctx) error {
	userID, ok := ctx.Locals("user_id").(string)
	if !ok || userID == "" {
		return ctx.Status(fiber.StatusUnauthorized).JSON(model.WebResponse[any]{
			Success: false,
			Message: "Unauthorized",
			Errors:  "unauthorized",
		})
	}

	request := new(model.UpdateMitraProfileRequest)
	if err := ctx.Bind().Body(request); err != nil {
		c.Log.Warnf("Failed to parse update mitra profile request body: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Success: false,
			Message: "Permintaan tidak valid",
			Errors:  err.Error(),
		})
	}

	response, err := c.UseCase.UpdateMitraProfile(ctx.Context(), userID, request)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(model.WebResponse[*model.UserResponse]{
		Success: true,
		Message: "Profil mitra berhasil diperbarui",
		Data:    response,
	})
}

func (c *UserController) UpdateCompanyProfile(ctx fiber.Ctx) error {
	return c.UpdateMitraProfile(ctx)
}

func (c *UserController) UpdateMahasiswaProfile(ctx fiber.Ctx) error {
	userID, ok := ctx.Locals("user_id").(string)
	if !ok || userID == "" {
		return ctx.Status(fiber.StatusUnauthorized).JSON(model.WebResponse[any]{
			Success: false,
			Message: "Unauthorized",
			Errors:  "unauthorized",
		})
	}

	request := new(model.UpdateMahasiswaProfileRequest)
	if err := ctx.Bind().Body(request); err != nil {
		c.Log.Warnf("Failed to parse update mahasiswa profile request body: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Success: false,
			Message: "Permintaan tidak valid",
			Errors:  err.Error(),
		})
	}

	response, err := c.UseCase.UpdateMahasiswaProfile(ctx.Context(), userID, request)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(model.WebResponse[*model.UserResponse]{
		Success: true,
		Message: "Profil mahasiswa berhasil diperbarui",
		Data:    response,
	})
}

func (c *UserController) UpdateFCMToken(ctx fiber.Ctx) error {
	userID, ok := ctx.Locals("user_id").(string)
	if !ok || userID == "" {
		return ctx.Status(fiber.StatusUnauthorized).JSON(model.WebResponse[any]{
			Success: false,
			Message: "Unauthorized",
			Errors:  "unauthorized",
		})
	}

	request := new(model.UpdateFCMTokenRequest)
	if err := ctx.Bind().Body(request); err != nil {
		c.Log.Warnf("Failed to parse update FCM token request body: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Success: false,
			Message: "Permintaan tidak valid",
			Errors:  err.Error(),
		})
	}

	if err := c.UseCase.UpdateFCMToken(ctx.Context(), userID, request); err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(model.WebResponse[any]{
		Success: true,
		Message: "FCM token berhasil diperbarui",
		Data:    nil,
	})
}

func (c *UserController) DeleteFCMToken(ctx fiber.Ctx) error {
	userID, ok := ctx.Locals("user_id").(string)
	if !ok || userID == "" {
		return ctx.Status(fiber.StatusUnauthorized).JSON(model.WebResponse[any]{
			Success: false,
			Message: "Unauthorized",
			Errors:  "unauthorized",
		})
	}

	if err := c.UseCase.DeleteFCMToken(ctx.Context(), userID); err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(model.WebResponse[any]{
		Success: true,
		Message: "FCM token berhasil dihapus",
		Data:    nil,
	})
}

func (c *UserController) AdminListUsers(ctx fiber.Ctx) error {
	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	size, _ := strconv.Atoi(ctx.Query("size", "10"))
	search := ctx.Query("search", "")
	role := ctx.Query("role", "")

	request := &model.SearchAdminUsersRequest{
		Page:   page,
		Size:   size,
		Search: search,
		Role:   role,
	}

	responses, paging, err := c.UseCase.AdminListUsers(ctx.Context(), request)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(model.WebResponse[[]*model.UserResponse]{
		Success: true,
		Message: "Berhasil mengambil daftar pengguna",
		Data:    responses,
		Paging:  paging,
	})
}

func (c *UserController) AdminGetUser(ctx fiber.Ctx) error {
	id := ctx.Params("id")
	response, err := c.UseCase.AdminGetUser(ctx.Context(), id)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(model.WebResponse[*model.UserResponse]{
		Success: true,
		Message: "Berhasil mengambil data pengguna",
		Data:    response,
	})
}

func (c *UserController) AdminUpdateUserPassword(ctx fiber.Ctx) error {
	id := ctx.Params("id")
	request := new(model.AdminUpdatePasswordRequest)
	if err := ctx.Bind().Body(request); err != nil {
		c.Log.Warnf("Failed to parse admin update password request body: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Success: false,
			Message: "Permintaan tidak valid",
			Errors:  err.Error(),
		})
	}

	response, err := c.UseCase.AdminUpdateUserPassword(ctx.Context(), id, request)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(model.WebResponse[*model.UserResponse]{
		Success: true,
		Message: "Password pengguna berhasil diperbarui",
		Data:    response,
	})
}
