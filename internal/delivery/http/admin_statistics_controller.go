package http

import (
	"strconv"

	"haji-koding/path-finder/internal/model"
	"haji-koding/path-finder/internal/usecase"

	"github.com/gofiber/fiber/v3"
	"github.com/sirupsen/logrus"
)

// AdminStatisticsController handles HTTP requests for admin platform statistics.
type AdminStatisticsController struct {
	UseCase *usecase.AdminStatisticsUseCase
	Log     *logrus.Logger
}

// NewAdminStatisticsController constructs an AdminStatisticsController.
func NewAdminStatisticsController(useCase *usecase.AdminStatisticsUseCase, log *logrus.Logger) *AdminStatisticsController {
	return &AdminStatisticsController{
		UseCase: useCase,
		Log:     log,
	}
}

func (c *AdminStatisticsController) Get(ctx fiber.Ctx) error {
	months := 6
	if ctx.Request().URI().QueryArgs().Has("months") {
		value, err := strconv.Atoi(ctx.Query("months"))
		if err != nil || value <= 0 || value > 24 {
			return fiber.NewError(fiber.StatusBadRequest, "months harus bilangan bulat antara 1 sampai 24")
		}
		months = value
	}

	response, err := c.UseCase.GetStatistics(ctx.Context(), months)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(model.WebResponse[*model.AdminStatisticsResponse]{
		Success: true,
		Message: "Statistik admin berhasil diambil",
		Data:    response,
	})
}
