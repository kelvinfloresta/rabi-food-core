package controller

import (
	"fmt"
	"net/http"

	"github.com/Rabi-IT/rabi-food-core/app_context"
	"github.com/Rabi-IT/rabi-food-core/features/tenant/usecases"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"
	"github.com/Rabi-IT/rabi-food-core/libs/logger"
	"github.com/Rabi-IT/rabi-food-core/libs/validator"
	"github.com/gofiber/fiber/v2"
)

type createInput struct {
	Name string `json:"name" validate:"required"`
	// Language is a BCP 47 tag (pt-BR); empty takes the default.
	Language string `json:"language" validate:"omitempty,bcp47_language_tag"`
	// Timezone is an IANA name (America/Sao_Paulo); empty takes the default.
	Timezone string `json:"timezone" validate:"omitempty,timezone"`
}

func (c *TenantController) Create(ctx *fiber.Ctx) error {
	uctx := ctx.UserContext()
	logger.GetWideEvent(uctx).Event = "create-tenant"

	data := createInput{}
	err := ctx.BodyParser(&data)
	if err != nil {
		return fmt.Errorf("%w: %w", errs.ErrInvalidBody, err)
	}

	err = validator.V.Struct(data)
	if err != nil {
		return err
	}

	session := app_context.GetSession(uctx)
	id, err := c.usecase.Create(uctx, usecases.CreateInput{
		Name:        data.Name,
		Language:    data.Language,
		Timezone:    data.Timezone,
		OwnerUserID: session.UserID,
	})
	if err != nil {
		return err
	}

	return ctx.Status(http.StatusCreated).SendString(id)
}
