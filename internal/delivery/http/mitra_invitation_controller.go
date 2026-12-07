package http

import (
	"bytes"
	"strconv"

	"haji-koding/path-finder/internal/model"
	"haji-koding/path-finder/internal/usecase"

	"github.com/gofiber/fiber/v3"
	"github.com/sirupsen/logrus"
)

// MitraInvitationController handles HTTP endpoints for admin invitation management and guest mitra onboarding.
type MitraInvitationController struct {
	UseCase *usecase.MitraInvitationUseCase
	Log     *logrus.Logger
}

// NewMitraInvitationController constructs a MitraInvitationController.
func NewMitraInvitationController(useCase *usecase.MitraInvitationUseCase, log *logrus.Logger) *MitraInvitationController {
	return &MitraInvitationController{
		UseCase: useCase,
		Log:     log,
	}
}

func (c *MitraInvitationController) Create(ctx fiber.Ctx) error {
	userID, ok := ctx.Locals("user_id").(string)
	if !ok || userID == "" {
		return fiber.ErrUnauthorized
	}

	request := new(model.CreateMitraInvitationRequest)
	if len(bytes.TrimSpace(ctx.Body())) > 0 {
		if err := ctx.Bind().Body(request); err != nil {
			c.Log.Warnf("Failed to parse create mitra invitation request: %v", err)
			return fiber.NewError(fiber.StatusBadRequest, "Permintaan tidak valid")
		}
	}

	response, err := c.UseCase.Create(ctx.Context(), userID, request)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusCreated).JSON(model.WebResponse[*model.MitraInvitationResponse]{
		Success: true,
		Message: "Kode undangan mitra berhasil dibuat",
		Data:    response,
	})
}

func (c *MitraInvitationController) List(ctx fiber.Ctx) error {
	request := &model.ListMitraInvitationRequest{
		Page:   1,
		Size:   10,
		Status: ctx.Query("status"),
		Search: ctx.Query("search"),
	}
	for key, target := range map[string]*int{"page": &request.Page, "size": &request.Size} {
		if ctx.Request().URI().QueryArgs().Has(key) {
			value, err := strconv.Atoi(ctx.Query(key))
			if err != nil || value <= 0 || (key == "size" && value > 100) {
				return fiber.NewError(fiber.StatusBadRequest, "page dan size harus bilangan positif; size maksimal 100")
			}
			*target = value
		}
	}

	responses, paging, err := c.UseCase.List(ctx.Context(), request)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(model.WebResponse[[]model.MitraInvitationResponse]{
		Success: true,
		Message: "Daftar kode undangan mitra berhasil diambil",
		Data:    responses,
		Paging:  paging,
	})
}

func (c *MitraInvitationController) Revoke(ctx fiber.Ctx) error {
	response, err := c.UseCase.Revoke(ctx.Context(), ctx.Params("id"))
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(model.WebResponse[*model.MitraInvitationResponse]{
		Success: true,
		Message: "Kode undangan mitra berhasil dibatalkan",
		Data:    response,
	})
}

func (c *MitraInvitationController) Verify(ctx fiber.Ctx) error {
	request := new(model.VerifyMitraInvitationRequest)
	if err := ctx.Bind().Body(request); err != nil {
		c.Log.Warnf("Failed to parse verify mitra invitation request: %v", err)
		return fiber.NewError(fiber.StatusBadRequest, "Permintaan tidak valid")
	}

	response, err := c.UseCase.Verify(ctx.Context(), request)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(model.WebResponse[*model.VerifyMitraInvitationResponse]{
		Success: true,
		Message: "Kode undangan valid",
		Data:    response,
	})
}

func (c *MitraInvitationController) Claim(ctx fiber.Ctx) error {
	request := new(model.ClaimMitraInvitationRequest)
	if err := ctx.Bind().Body(request); err != nil {
		c.Log.Warnf("Failed to parse claim mitra invitation request: %v", err)
		return fiber.NewError(fiber.StatusBadRequest, "Permintaan tidak valid")
	}

	response, err := c.UseCase.Claim(ctx.Context(), request)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusCreated).JSON(model.WebResponse[*model.ClaimMitraInvitationResponse]{
		Success: true,
		Message: "Akun mitra berhasil didaftarkan",
		Data:    response,
	})
}
