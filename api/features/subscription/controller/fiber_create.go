package controller

import (
	"fmt"
	"net/http"

	"github.com/Rabi-IT/rabi-food-core/app_context"
	"github.com/Rabi-IT/rabi-food-core/features/subscription/usecases"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"
	"github.com/Rabi-IT/rabi-food-core/libs/logger"
	"github.com/Rabi-IT/rabi-food-core/libs/validator"

	"github.com/gofiber/fiber/v2"
)

// Create godoc
// @Summary Create subscription
// @Description Create one subscription with every product and its single payment. Retrying with the same checkout key returns the same subscription.
// @Tags subscriptions
// @Accept json
// @Produce plain
// @Param subscription body usecases.CreateInput true "Purchase"
// @Success 201 {string} string "ID of the subscription, which /payment/charge pays"
// @Failure 400 {object} middlewares.ValidationErrorResponse "Validation errors, INVALID_BODY or INVALID_CHECKOUT_KEY"
// @Failure 409 {object} errs.ApiError "CHECKOUT_KEY_CONFLICT: retry with a new checkout key"
// @Router /subscription/ [post].
func (c *SubscriptionController) Create(ctx *fiber.Ctx) error {
	uctx := ctx.UserContext()
	logger.GetWideEvent(uctx).Event = "create-subscription"

	data := usecases.CreateInput{}
	err := ctx.BodyParser(&data)
	if err != nil {
		return fmt.Errorf("%w: %w", errs.ErrInvalidBody, err)
	}

	err = validator.V.Struct(data)
	if err != nil {
		return err
	}

	session := app_context.GetSession(uctx)
	data.TenantID = ctx.Get("X-Tenant-ID")
	data.UserID = session.UserID

	id, err := c.usecase.Create(uctx, data)
	if err != nil {
		return err
	}

	return ctx.Status(http.StatusCreated).SendString(id)
}
