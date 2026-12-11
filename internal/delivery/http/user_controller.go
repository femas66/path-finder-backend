package http

import (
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

func (c *UserController) ForgotPassword(ctx fiber.Ctx) error {
	request := new(model.ForgotPasswordRequest)
	if err := ctx.Bind().Body(request); err != nil {
		c.Log.Warnf("Failed to parse forgot password request body: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Success: false,
			Message: "Permintaan tidak valid",
			Errors:  err.Error(),
		})
	}

	response, err := c.UseCase.ForgotPassword(ctx.Context(), request)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(model.WebResponse[*model.ForgotPasswordResponse]{
		Success: true,
		Message: "Kode verifikasi telah dikirim ke email",
		Data:    response,
	})
}

func (c *UserController) VerifyResetCode(ctx fiber.Ctx) error {
	request := new(model.VerifyResetCodeRequest)
	if err := ctx.Bind().Body(request); err != nil {
		c.Log.Warnf("Failed to parse verify reset code request body: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Success: false,
			Message: "Permintaan tidak valid",
			Errors:  err.Error(),
		})
	}

	response, err := c.UseCase.VerifyResetCode(ctx.Context(), request)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(model.WebResponse[*model.VerifyResetCodeResponse]{
		Success: true,
		Message: "Kode verifikasi valid",
		Data:    response,
	})
}

func (c *UserController) ResetPassword(ctx fiber.Ctx) error {
	request := new(model.ResetPasswordRequest)
	if err := ctx.Bind().Body(request); err != nil {
		c.Log.Warnf("Failed to parse reset password request body: %v", err)
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Success: false,
			Message: "Permintaan tidak valid",
			Errors:  err.Error(),
		})
	}

	if err := c.UseCase.ResetPassword(ctx.Context(), request); err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(model.WebResponse[any]{
		Success: true,
		Message: "Password berhasil diubah, silakan login dengan password baru",
		Data:    nil,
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
