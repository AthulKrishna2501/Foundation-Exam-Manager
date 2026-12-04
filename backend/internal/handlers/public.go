package handlers

import (
	"net/http"

	"coordinator-platform/internal/httputil"
	"coordinator-platform/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PublicHandler struct {
	Pool *pgxpool.Pool
}

func (h *PublicHandler) Health(w http.ResponseWriter, r *http.Request) {
	if err := h.Pool.Ping(r.Context()); err != nil {
		httputil.Error(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	httputil.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *PublicHandler) ListActiveBatches(w http.ResponseWriter, r *http.Request) {
	rows, err := h.Pool.Query(r.Context(), `
		SELECT id, batch_name, is_active, created_at
		FROM batches
		WHERE is_active = TRUE
		ORDER BY batch_name ASC
	`)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to load batches.")
		return
	}
	defer rows.Close()

	batches := make([]models.Batch, 0)
	for rows.Next() {
		var b models.Batch
		if err := rows.Scan(&b.ID, &b.BatchName, &b.IsActive, &b.CreatedAt); err != nil {
			httputil.Error(w, http.StatusInternalServerError, "Failed to read batches.")
			return
		}
		batches = append(batches, b)
	}

	httputil.JSON(w, http.StatusOK, map[string]any{"batches": batches})
}
