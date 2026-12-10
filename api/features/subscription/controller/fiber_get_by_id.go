package controller

import (
	"net/http"

	"github.com/Rabi-IT/rabi-food-core/app_context"
	gateway "github.com/Rabi-IT/rabi-food-core/features/subscription/gateway"
	"github.com/Rabi-IT/rabi-food-core/libs/logger"

	"github.com/gofiber/fiber/v2"
)

// keep import for swagger documentation.
var _ *gateway.GetByIDOutput

// GetByID godoc
// @Summary Get subscription by ID
// @Description Get a subscription by ID
// @Tags subscriptions
// @Produce json
// @Param id path string true "Subscription ID"
// @Success 200 {object} gateway.GetByIDOutput
// @Failure 404 {string} string "Not found"
// @Failure 500 {string} string "Internal server error"
// @Router /subscription/{id} [get].
func (c *SubscriptionController) GetByID(ctx *fiber.Ctx) error {
	uctx := ctx.UserContext()
	logger.GetWideEvent(uctx).Event = "get-subscription"
	session := app_context.GetSession(uctx)

	// Staff of the selected tenant see every subscription of it; anyone else, a member who selects another
	// tenant included, only their own there.
	tenantID := ctx.Get("X-Tenant-ID")
	filter := gateway.GetByIDFilter{ID: ctx.Params("id"), TenantID: tenantID}
	if !session.ActsForTenant(tenantID) {
		filter.UserID = session.UserID
	}

	subscription, err := c.usecase.GetByID(uctx, filter)
	if err != nil {
		return err
	}

	if subscription == nil {
		return ctx.SendStatus(http.StatusNotFound)
	}

	return ctx.JSON(subscription)
}
