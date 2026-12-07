package controller

import (
	"fmt"
	"net/http"

	"github.com/Rabi-IT/rabi-food-core/app_context"
	"github.com/Rabi-IT/rabi-food-core/features/order/gateway"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"
	parser "github.com/Rabi-IT/rabi-food-core/libs/http/parser"
	"github.com/Rabi-IT/rabi-food-core/libs/logger"

	"github.com/gofiber/fiber/v2"
)

// Delete godoc
// @Summary Delete order
// @Description Delete an order by ID
// @Tags orders
// @Accept json
// @Produce text/plain
// @Param id path string true "Order ID"
// @Param order body gateway.DeleteFilter false "Optional delete filter data"
// @Success 204 {string} string "No content"
// @Failure 400 {object} errs.ApiError "Malformed body (INVALID_BODY)"
// @Failure 404 {string} string "Not found"
// @Failure 500 {string} string "Internal server error"
// @Router /order/{id} [delete].
func (c *OrderController) Delete(ctx *fiber.Ctx) error {
	uctx := ctx.UserContext()
	logger.GetWideEvent(uctx).Event = "delete-order"

	filter := gateway.DeleteFilter{}

	// TODO: verificar se é redundante e remover de outros locais também
	err := parser.ParseBody(ctx, &filter)
	if err != nil {
		return fmt.Errorf("%w: %w", errs.ErrInvalidBody, err)
	}

	session := app_context.GetSession(uctx)

	filter.ID = ctx.Params("id")
	if session.IsTenant() {
		filter.TenantID = session.TenantID
	} else if session.Role.IsUser() {
		filter.UserID = session.UserID
	} else {
		return errs.ErrForbidden
	}
	deleted, err := c.usecase.Delete(uctx, filter)

	if err != nil {
		return err
	}

	if deleted {
		return ctx.SendStatus(http.StatusNoContent)
	}

	return ctx.SendStatus(http.StatusNotFound)
}
