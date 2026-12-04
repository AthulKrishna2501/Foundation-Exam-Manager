package controllers

import (
	"net/http"

	"coordinator-platform/internal/models"
	"coordinator-platform/internal/views"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PublicController struct {
	Pool    *pgxpool.Pool
	Batches *models.BatchModel
}

func (c *PublicController) Health(w http.ResponseWriter, r *http.Request) {
	if err := c.Pool.Ping(r.Context()); err != nil {
		views.Error(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	views.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (c *PublicController) ListActiveBatches(w http.ResponseWriter, r *http.Request) {
	batches, err := c.Batches.ListActive(r.Context())
	if err != nil {
		views.Error(w, http.StatusInternalServerError, "Failed to load batches.")
		return
	}
	views.JSON(w, http.StatusOK, map[string]any{"batches": batches})
}
