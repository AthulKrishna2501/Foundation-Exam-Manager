package handlers

import (
	"errors"
	"net/http"
	"strings"

	"coordinator-platform/internal/auth"
	"coordinator-platform/internal/httputil"
	"coordinator-platform/internal/models"
	"coordinator-platform/internal/validation"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AdminHandler struct {
	Pool                    *pgxpool.Pool
	AppsScriptWebhookURL    string
	AppsScriptWebhookSecret string
}

type rejectRequest struct {
	RejectionReason string `json:"rejection_reason"`
}

type createBatchRequest struct {
	BatchName string `json:"batch_name"`
}

func (h *AdminHandler) Overview(w http.ResponseWriter, r *http.Request) {
	var ov models.AdminOverview
	err := h.Pool.QueryRow(r.Context(), `
		SELECT
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE ca.status = 'APPROVED') AS approved,
			COUNT(*) FILTER (WHERE ca.status = 'PENDING') AS pending,
			COUNT(*) FILTER (WHERE ca.status = 'REJECTED') AS rejected,
			COUNT(*) FILTER (WHERE ca.on_hold = TRUE) AS on_hold
		FROM users u
		JOIN coordinator_applications ca ON ca.user_id = u.id
		WHERE u.role = $1
	`, models.RoleCoordinator).Scan(&ov.TotalCoordinators, &ov.Approved, &ov.Pending, &ov.Rejected, &ov.OnHold)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to load admin overview.")
		return
	}

	_ = h.Pool.QueryRow(r.Context(), `
		SELECT
			COUNT(*) AS total_exams,
			COUNT(*) FILTER (WHERE status IN ('OPEN', 'PUBLISHED', 'READY_FOR_APPROVAL', 'FULLY_STAFFED')) AS active_exams,
			COUNT(*) FILTER (WHERE status IN ('SHARED', 'COMPLETED')) AS shared_exams
		FROM exams
	`).Scan(&ov.TotalExams, &ov.ActiveExams, &ov.SharedExams)

	httputil.JSON(w, http.StatusOK, ov)
}

func (h *AdminHandler) ListCoordinators(w http.ResponseWriter, r *http.Request) {
	statusFilter := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("status")))
	search := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("search")))

	if statusFilter == "" {
		statusFilter = "ALL"
	}
	if !map[string]bool{"ALL": true, "PENDING": true, "APPROVED": true, "REJECTED": true}[statusFilter] {
		httputil.Error(w, http.StatusBadRequest, "Invalid status filter.")
		return
	}

	rows, err := h.Pool.Query(r.Context(), `
		SELECT
			u.id, ca.id, u.name, u.email, u.phone, u.batch_id, COALESCE(b.batch_name, ''),
			ca.is_existing_coordinator, ca.status, ca.rejection_reason,
			ca.on_hold, ca.hold_reason,
			COALESCE(rev.name, ''), ca.reviewed_at, u.created_at
		FROM users u
		JOIN coordinator_applications ca ON ca.user_id = u.id
		LEFT JOIN batches b ON b.id = u.batch_id
		LEFT JOIN users rev ON rev.id = ca.reviewed_by
		WHERE u.role = $1
			AND ($2 = 'ALL' OR ca.status = $2)
			AND ($3 = '' OR LOWER(u.name) LIKE '%' || $3 || '%'
				OR LOWER(u.email) LIKE '%' || $3 || '%'
				OR u.phone LIKE '%' || $3 || '%'
				OR LOWER(COALESCE(b.batch_name, '')) LIKE '%' || $3 || '%')
		ORDER BY
			CASE ca.status WHEN 'PENDING' THEN 0 WHEN 'APPROVED' THEN 1 ELSE 2 END,
			u.created_at DESC
	`, models.RoleCoordinator, statusFilter, search)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to load coordinators.")
		return
	}
	defer rows.Close()

	list := make([]models.CoordinatorSummary, 0)
	for rows.Next() {
		var c models.CoordinatorSummary
		if err := rows.Scan(
			&c.ID, &c.ApplicationID, &c.Name, &c.Email, &c.Phone, &c.BatchID, &c.BatchName,
			&c.IsExistingCoordinator, &c.Status, &c.RejectionReason,
			&c.OnHold, &c.HoldReason,
			&c.ReviewedByName, &c.ReviewedAt, &c.CreatedAt,
		); err != nil {
			httputil.Error(w, http.StatusInternalServerError, "Failed to read coordinator row.")
			return
		}
		if c.IsExistingCoordinator {
			c.RegistrationType = "Existing Coordinator"
		} else {
			c.RegistrationType = "First-Time Applicant"
		}
		list = append(list, c)
	}

	httputil.JSON(w, http.StatusOK, map[string]any{"coordinators": list})
}

func (h *AdminHandler) GetCoordinatorDetails(w http.ResponseWriter, r *http.Request) {
	coordID := r.PathValue("id")
	if !validation.IsValidUUID(coordID) {
		httputil.Error(w, http.StatusBadRequest, "Invalid coordinator ID.")
		return
	}

	var c models.CoordinatorSummary
	err := h.Pool.QueryRow(r.Context(), `
		SELECT
			u.id, ca.id, u.name, u.email, u.phone, u.batch_id, COALESCE(b.batch_name, ''),
			ca.is_existing_coordinator, ca.status, ca.rejection_reason,
			COALESCE(rev.name, ''), ca.reviewed_at, u.created_at
		FROM users u
		JOIN coordinator_applications ca ON ca.user_id = u.id
		LEFT JOIN batches b ON b.id = u.batch_id
		LEFT JOIN users rev ON rev.id = ca.reviewed_by
		WHERE u.id = $1 AND u.role = $2
	`, coordID, models.RoleCoordinator).Scan(
		&c.ID, &c.ApplicationID, &c.Name, &c.Email, &c.Phone, &c.BatchID, &c.BatchName,
		&c.IsExistingCoordinator, &c.Status, &c.RejectionReason,
		&c.ReviewedByName, &c.ReviewedAt, &c.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.Error(w, http.StatusNotFound, "Coordinator not found.")
			return
		}
		httputil.Error(w, http.StatusInternalServerError, "Failed to load coordinator details.")
		return
	}

	if c.IsExistingCoordinator {
		c.RegistrationType = "Existing Coordinator"
	} else {
		c.RegistrationType = "First-Time Applicant"
	}

	httputil.JSON(w, http.StatusOK, map[string]any{"coordinator": c})
}

func (h *AdminHandler) ApproveCoordinator(w http.ResponseWriter, r *http.Request) {
	adminUser, _ := auth.UserFromContext(r.Context())
	coordID := r.PathValue("id")
	if !validation.IsValidUUID(coordID) {
		httputil.Error(w, http.StatusBadRequest, "Invalid coordinator ID.")
		return
	}

	ctx := r.Context()
	tx, err := h.Pool.Begin(ctx)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to start transaction.")
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
		UPDATE coordinator_applications
		SET status = $1, rejection_reason = '', reviewed_by = $2, reviewed_at = NOW(), updated_at = NOW()
		WHERE user_id = $3
	`, models.StatusApproved, adminUser.ID, coordID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to approve coordinator.")
		return
	}
	if tag.RowsAffected() == 0 {
		httputil.Error(w, http.StatusNotFound, "Coordinator application not found.")
		return
	}

	_, _ = tx.Exec(ctx, `
		INSERT INTO notifications (user_id, title, message)
		VALUES ($1, 'Application Approved', 'Your coordinator request has been approved! You can now access the Coordinator Dashboard.')
	`, coordID)

	_, _ = tx.Exec(ctx, `
		INSERT INTO activity_logs (user_id, action, details)
		VALUES ($1, 'APPLICATION_APPROVED', 'Coordinator application approved by admin')
	`, coordID)

	if err := tx.Commit(ctx); err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to commit approval.")
		return
	}

	httputil.JSON(w, http.StatusOK, map[string]string{
		"message": "Coordinator approved successfully.",
		"status":  models.StatusApproved,
	})
}

func (h *AdminHandler) RejectCoordinator(w http.ResponseWriter, r *http.Request) {
	adminUser, _ := auth.UserFromContext(r.Context())
	coordID := r.PathValue("id")
	if !validation.IsValidUUID(coordID) {
		httputil.Error(w, http.StatusBadRequest, "Invalid coordinator ID.")
		return
	}

	var req rejectRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "Invalid request payload.")
		return
	}

	reason := validation.SanitizeText(req.RejectionReason)
	if len(reason) < 3 {
		httputil.Error(w, http.StatusBadRequest, "Rejection reason must be at least 3 characters.")
		return
	}

	ctx := r.Context()
	tx, err := h.Pool.Begin(ctx)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to start transaction.")
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
		UPDATE coordinator_applications
		SET status = $1, rejection_reason = $2, reviewed_by = $3, reviewed_at = NOW(), updated_at = NOW()
		WHERE user_id = $4
	`, models.StatusRejected, reason, adminUser.ID, coordID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to reject coordinator.")
		return
	}
	if tag.RowsAffected() == 0 {
		httputil.Error(w, http.StatusNotFound, "Coordinator application not found.")
		return
	}

	_, _ = tx.Exec(ctx, `
		INSERT INTO notifications (user_id, title, message)
		VALUES ($1, 'Application Rejected', $2)
	`, coordID, "Your coordinator request was rejected. Reason: "+reason)

	_, _ = tx.Exec(ctx, `
		INSERT INTO activity_logs (user_id, action, details)
		VALUES ($1, 'APPLICATION_REJECTED', $2)
	`, coordID, "Rejected: "+reason)

	if err := tx.Commit(ctx); err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to commit rejection.")
		return
	}

	httputil.JSON(w, http.StatusOK, map[string]string{
		"message":          "Coordinator rejected.",
		"status":           models.StatusRejected,
		"rejection_reason": reason,
	})
}

func (h *AdminHandler) ListBatches(w http.ResponseWriter, r *http.Request) {
	rows, err := h.Pool.Query(r.Context(), `
		SELECT id, batch_name, is_active, created_at FROM batches ORDER BY batch_name ASC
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

func (h *AdminHandler) CreateBatch(w http.ResponseWriter, r *http.Request) {
	var req createBatchRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "Invalid request payload.")
		return
	}

	batchName := strings.ToUpper(validation.SanitizeText(req.BatchName))
	if len(batchName) < 2 {
		httputil.Error(w, http.StatusBadRequest, "Batch name must be at least 2 characters.")
		return
	}

	var b models.Batch
	err := h.Pool.QueryRow(r.Context(), `
		INSERT INTO batches (batch_name, is_active)
		VALUES ($1, TRUE)
		RETURNING id, batch_name, is_active, created_at
	`, batchName).Scan(&b.ID, &b.BatchName, &b.IsActive, &b.CreatedAt)
	if err != nil {
		httputil.Error(w, http.StatusConflict, "Batch already exists or could not be created.")
		return
	}

	httputil.JSON(w, http.StatusCreated, map[string]any{"batch": b})
}

type holdRequest struct {
	HoldReason string `json:"hold_reason"`
}

func (h *AdminHandler) HoldCoordinator(w http.ResponseWriter, r *http.Request) {
	coordID := r.PathValue("id")
	if !validation.IsValidUUID(coordID) {
		httputil.Error(w, http.StatusBadRequest, "Invalid coordinator ID.")
		return
	}

	var req holdRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "Invalid request payload.")
		return
	}

	reason := validation.SanitizeText(req.HoldReason)
	if len(reason) < 2 {
		httputil.Error(w, http.StatusBadRequest, "Hold reason is required.")
		return
	}

	tag, err := h.Pool.Exec(r.Context(), `
		UPDATE coordinator_applications
		SET on_hold = TRUE, hold_reason = $1, updated_at = NOW()
		WHERE user_id = $2
	`, reason, coordID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to place coordinator on hold.")
		return
	}
	if tag.RowsAffected() == 0 {
		httputil.Error(w, http.StatusNotFound, "Coordinator not found.")
		return
	}

	_, _ = h.Pool.Exec(r.Context(), `
		INSERT INTO notifications (user_id, title, message)
		VALUES ($1, 'Account Placed On Hold', $2)
	`, coordID, "Your coordinator account has been placed on hold. Reason: "+reason)

	httputil.JSON(w, http.StatusOK, map[string]any{"on_hold": true, "hold_reason": reason})
}

func (h *AdminHandler) UnholdCoordinator(w http.ResponseWriter, r *http.Request) {
	coordID := r.PathValue("id")
	if !validation.IsValidUUID(coordID) {
		httputil.Error(w, http.StatusBadRequest, "Invalid coordinator ID.")
		return
	}

	tag, err := h.Pool.Exec(r.Context(), `
		UPDATE coordinator_applications
		SET on_hold = FALSE, hold_reason = '', updated_at = NOW()
		WHERE user_id = $1
	`, coordID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to remove hold.")
		return
	}
	if tag.RowsAffected() == 0 {
		httputil.Error(w, http.StatusNotFound, "Coordinator not found.")
		return
	}

	_, _ = h.Pool.Exec(r.Context(), `
		INSERT INTO notifications (user_id, title, message)
		VALUES ($1, 'Hold Removed', 'Your coordinator account hold has been lifted.')
	`, coordID)

	httputil.JSON(w, http.StatusOK, map[string]any{"on_hold": false})
}
