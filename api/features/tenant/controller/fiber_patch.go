package controller

import (
	"fmt"
	"net/http"

	"github.com/Rabi-IT/rabi-food-core/features/tenant/usecases"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"
	"github.com/Rabi-IT/rabi-food-core/libs/http/parser"
	"github.com/Rabi-IT/rabi-food-core/libs/logger"

	"github.com/gofiber/fiber/v2"
)

// Patch godoc
// @Summary Patch tenant
// @Description Update an existing tenant
// @Tags tenants
// @Accept json
// @Produce text/plain
// @Param id path string true "Tenant ID"
// @Param tenant body usecases.PatchValues true "Tenant patch data"
// @Success 200 {string} string "Updated"
// @Failure 400 {object} errs.ApiError "Malformed body (INVALID_BODY)"
// @Failure 404 {string} string "Not found"
// @Failure 500 {string} string "Internal server error"
// @Router /tenant/{id} [patch].
func (c *TenantController) Patch(ctx *fiber.Ctx) error {
	uctx := ctx.UserContext()
	logger.GetWideEvent(uctx).Event = "patch-tenant"

	id := ctx.Params("id")
	filter := usecases.PatchFilter{
		ID: id,
	}

	data := usecases.PatchValues{}
	err := parser.ParseBody(ctx, &data)
	if err != nil {
		return fmt.Errorf("%w: %w", errs.ErrInvalidBody, err)
	}

	updated, err := c.usecase.Patch(uctx, filter, data)

	if err != nil {
		return err
	}

	if updated {
		return ctx.SendStatus(http.StatusOK)
	}

	return ctx.SendStatus(http.StatusNotFound)
}
