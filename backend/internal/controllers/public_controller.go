package controllers

import (
	"coordinator-platform/internal/models"
	"coordinator-platform/internal/views"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PublicController struct {
	Pool    *pgxpool.Pool
	Batches *models.BatchModel
}

func (c *PublicController) Health(ctx *fiber.Ctx) error {
	if err := c.Pool.Ping(ctx.UserContext()); err != nil {
		return views.Error(ctx, fiber.StatusServiceUnavailable, "database unavailable")
	}
	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"status": "ok"})
}

func (c *PublicController) ListActiveBatches(ctx *fiber.Ctx) error {
	batches, err := c.Batches.ListActive(ctx.UserContext())
	if err != nil {
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to load batches.")
	}
	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"batches": batches})
}
