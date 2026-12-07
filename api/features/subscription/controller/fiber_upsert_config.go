package controller

import (
	"fmt"
	"net/http"

	"github.com/Rabi-IT/rabi-food-core/app_context"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"
	gateway "github.com/Rabi-IT/rabi-food-core/features/subscription/gateway"
	"github.com/Rabi-IT/rabi-food-core/libs/logger"
	"github.com/Rabi-IT/rabi-food-core/libs/validator"

	"github.com/gofiber/fiber/v2"
)

// UpsertConfig godoc
// @Summary Upsert subscription config
// @Description Create or update subscription config for the current tenant
// @Tags subscriptions
// @Accept json
// @Produce text/plain
// @Param config body gateway.UpsertConfigInput true "Subscription config"
// @Success 200 {string} string "Updated"
// @Failure 400 {object} middlewares.ValidationErrorResponse "Validation errors (VALIDATION_ERROR) or malformed body (INVALID_BODY)"
// @Failure 500 {string} string "Internal server error"
// @Router /subscription/config [put].
func (c *SubscriptionController) UpsertConfig(ctx *fiber.Ctx) error {
	uctx := ctx.UserContext()
	logger.GetWideEvent(uctx).Event = "upsert-subscription-config"

	data := gateway.UpsertConfigInput{}
	err := ctx.BodyParser(&data)
	if err != nil {
		return fmt.Errorf("%w: %w", errs.ErrInvalidBody, err)
	}

	err = validator.V.Struct(data)
	if err != nil {
		return err
	}

	// Management route: the tenant comes from the scoped token, never from the X-Tenant-ID header.
	data.TenantID = app_context.GetSession(uctx).TenantID

	err = c.usecase.UpsertConfig(uctx, data)
	if err != nil {
		return err
	}

	return ctx.SendStatus(http.StatusOK)
}
