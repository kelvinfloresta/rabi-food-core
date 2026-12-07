package controller

import (
	"fmt"
	"net/http"

	"github.com/Rabi-IT/rabi-food-core/app_context"
	"github.com/Rabi-IT/rabi-food-core/features/order/usecases"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"
	"github.com/Rabi-IT/rabi-food-core/libs/logger"
	"github.com/Rabi-IT/rabi-food-core/libs/validator"

	"github.com/gofiber/fiber/v2"
)

// Create godoc
// @Summary Create order
// @Description Create a new order
// @Tags orders
// @Accept json
// @Produce text/plain
// @Param order body usecases.CreateInput true "Order data"
// @Success 201 {string} string "Created order ID"
// @Failure 400 {object} middlewares.ValidationErrorResponse "Validation errors (VALIDATION_ERROR) or malformed body (INVALID_BODY)"
// @Failure 500 {string} string "Internal server error"
// @Router /order/ [post].
func (c *OrderController) Create(ctx *fiber.Ctx) error {
	uctx := ctx.UserContext()
	logger.GetWideEvent(uctx).Event = "create-order"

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
