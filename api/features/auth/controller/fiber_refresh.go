package controller

import (
	"fmt"
	"net/http"

	"github.com/Rabi-IT/rabi-food-core/features/auth/usecases"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"
	"github.com/Rabi-IT/rabi-food-core/libs/logger"
	"github.com/Rabi-IT/rabi-food-core/libs/validator"

	"github.com/gofiber/fiber/v2"
)

func (c *AuthController) Refresh(ctx *fiber.Ctx) error {
	uctx := ctx.UserContext()
	logger.GetWideEvent(uctx).Event = "auth-refresh"

	data := &usecases.RefreshInput{}
	if err := ctx.BodyParser(data); err != nil {
		return fmt.Errorf("%w: %w", errs.ErrInvalidBody, err)
	}

	if err := validator.V.Struct(data); err != nil {
		return err
	}

	out, err := c.usecase.Refresh(uctx, data)
	if err != nil {
		return err
	}

	return ctx.Status(http.StatusOK).JSON(out)
}
