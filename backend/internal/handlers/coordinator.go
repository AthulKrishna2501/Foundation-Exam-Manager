package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"coordinator-platform/internal/auth"
	"coordinator-platform/internal/httputil"
	"coordinator-platform/internal/models"
	"coordinator-platform/internal/validation"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CoordinatorHandler struct {
	Pool *pgxpool.Pool
}

type updateProfileRequest struct {
	Name    string `json:"name"`
	BatchID string `json:"batch_id"`
}

func (h *CoordinatorHandler) Dashboard(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	ctx := r.Context()

	profile, err := fetchUserProfile(ctx, h.Pool, user.ID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to load profile.")
		return
	}

	var unreadCount int
	_ = h.Pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND is_read = FALSE
	`, user.ID).Scan(&unreadCount)

	actRows, err := h.Pool.Query(ctx, `
		SELECT id, action, details, created_at
		FROM activity_logs
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT 10
	`, user.ID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to load activities.")
		return
	}
	defer actRows.Close()

	activities := make([]models.ActivityLog, 0)
	for actRows.Next() {
		var a models.ActivityLog
		if err := actRows.Scan(&a.ID, &a.Action, &a.Details, &a.CreatedAt); err != nil {
			httputil.Error(w, http.StatusInternalServerError, "Failed to read activities.")
			return
		}
		activities = append(activities, a)
	}

	httputil.JSON(w, http.StatusOK, map[string]any{
		"profile":              profile,
		"unread_notifications": unreadCount,
		"recent_activities":    activities,
	})
}

func (h *CoordinatorHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	profile, err := fetchUserProfile(r.Context(), h.Pool, user.ID)
	if err != nil {
		httputil.Error(w, http.StatusNotFound, "Profile not found.")
		return
	}
	httputil.JSON(w, http.StatusOK, map[string]any{"profile": profile})
}

func (h *CoordinatorHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())

	var req updateProfileRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "Invalid request payload.")
		return
	}

	name := validation.SanitizeText(req.Name)
	batchID := validation.SanitizeText(req.BatchID)

	if len(name) < 2 {
		httputil.Error(w, http.StatusBadRequest, "Name must be at least 2 characters.")
		return
	}
	if !validation.IsValidUUID(batchID) {
		httputil.Error(w, http.StatusBadRequest, "Valid batch_id is required.")
		return
	}

	ctx := r.Context()
	var batchExists bool
	err := h.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM batches WHERE id = $1 AND is_active = TRUE)`, batchID).Scan(&batchExists)
	if err != nil || !batchExists {
		httputil.Error(w, http.StatusBadRequest, "Selected batch is invalid or inactive.")
		return
	}

	_, err = h.Pool.Exec(ctx, `
		UPDATE users SET name = $1, batch_id = $2, updated_at = NOW() WHERE id = $3
	`, name, batchID, user.ID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to update profile.")
		return
	}

	_, _ = h.Pool.Exec(ctx, `
		INSERT INTO activity_logs (user_id, action, details)
		VALUES ($1, 'PROFILE_UPDATED', 'Updated coordinator profile')
	`, user.ID)

	profile, err := fetchUserProfile(ctx, h.Pool, user.ID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to reload profile.")
		return
	}

	httputil.JSON(w, http.StatusOK, map[string]any{"profile": profile})
}

func (h *CoordinatorHandler) ListNotifications(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	rows, err := h.Pool.Query(r.Context(), `
		SELECT id, title, message, is_read, created_at
		FROM notifications
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT 50
	`, user.ID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to load notifications.")
		return
	}
	defer rows.Close()

	list := make([]models.Notification, 0)
	for rows.Next() {
		var n models.Notification
		if err := rows.Scan(&n.ID, &n.Title, &n.Message, &n.IsRead, &n.CreatedAt); err != nil {
			httputil.Error(w, http.StatusInternalServerError, "Failed to read notifications.")
			return
		}
		list = append(list, n)
	}

	httputil.JSON(w, http.StatusOK, map[string]any{"notifications": list})
}

func (h *CoordinatorHandler) MarkNotificationRead(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	notifID := r.PathValue("id")
	if !validation.IsValidUUID(notifID) {
		httputil.Error(w, http.StatusBadRequest, "Invalid notification ID.")
		return
	}

	tag, err := h.Pool.Exec(r.Context(), `
		UPDATE notifications SET is_read = TRUE WHERE id = $1 AND user_id = $2
	`, notifID, user.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.Error(w, http.StatusNotFound, "Notification not found.")
			return
		}
		httputil.Error(w, http.StatusInternalServerError, "Failed to update notification.")
		return
	}
	if tag.RowsAffected() == 0 {
		httputil.Error(w, http.StatusNotFound, "Notification not found.")
		return
	}

	httputil.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *CoordinatorHandler) ListExamRequests(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())

	rows, err := h.Pool.Query(r.Context(), `
		SELECT
			e.id, e.batch_name, e.exam_type, TO_CHAR(e.exam_date, 'YYYY-MM-DD'),
			e.sheet_name, e.target_count,
			COUNT(ec_all.id) FILTER (WHERE ec_all.rsvp_status IN ('SELECTED', 'INTERESTED')) AS filled_count,
			e.status,
			COALESCE(ec_me.rsvp_status, 'NONE') AS my_status,
			COALESCE(ec_me.slot_order, 0) AS my_slot_order
		FROM exams e
		LEFT JOIN exam_coordinators ec_all ON ec_all.exam_id = e.id
		LEFT JOIN exam_coordinators ec_me ON ec_me.exam_id = e.id AND ec_me.user_id = $1
		WHERE e.status IN ('OPEN', 'PUBLISHED', 'FULLY_STAFFED', 'SHARED')
		GROUP BY e.id, ec_me.rsvp_status, ec_me.slot_order
		ORDER BY e.created_at DESC
	`, user.ID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to load exam requests.")
		return
	}
	defer rows.Close()

	list := make([]models.CoordinatorExamRequest, 0)
	for rows.Next() {
		var item models.CoordinatorExamRequest
		if err := rows.Scan(
			&item.ID, &item.BatchName, &item.ExamType, &item.ExamDate,
			&item.SheetName, &item.TargetCount, &item.FilledCount,
			&item.Status, &item.MyStatus, &item.MySlotOrder,
		); err != nil {
			httputil.Error(w, http.StatusInternalServerError, "Failed to read exam request.")
			return
		}
		list = append(list, item)
	}

	httputil.JSON(w, http.StatusOK, map[string]any{"exam_requests": list})
}

func (h *CoordinatorHandler) ExpressExamInterest(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	examID := r.PathValue("id")
	if !validation.IsValidUUID(examID) {
		httputil.Error(w, http.StatusBadRequest, "Invalid exam ID.")
		return
	}

	ctx := r.Context()

	// Block held coordinators from applying
	var onHold bool
	var holdReason string
	err := h.Pool.QueryRow(ctx, `
		SELECT on_hold, hold_reason FROM coordinator_applications WHERE user_id = $1
	`, user.ID).Scan(&onHold, &holdReason)
	if err == nil && onHold {
		httputil.Error(w, http.StatusForbidden, "Your account is currently on hold: "+holdReason)
		return
	}

	tx, err := h.Pool.Begin(ctx)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to start transaction.")
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Lock the exam row for race-safe first-come, first-served slot allocation
	var sheetName, status string
	var targetCount int
	err = tx.QueryRow(ctx, `
		SELECT sheet_name, status, target_count
		FROM exams
		WHERE id = $1
		FOR UPDATE
	`, examID).Scan(&sheetName, &status, &targetCount)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.Error(w, http.StatusNotFound, "Exam not found.")
			return
		}
		httputil.Error(w, http.StatusInternalServerError, "Failed to load exam.")
		return
	}

	if status != "OPEN" && status != "PUBLISHED" {
		httputil.Error(w, http.StatusConflict, "All slots for this exam have been filled.")
		return
	}

	var alreadyApplied bool
	_ = tx.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM exam_coordinators
			WHERE exam_id = $1 AND user_id = $2 AND rsvp_status IN ('SELECTED', 'INTERESTED')
		)
	`, examID, user.ID).Scan(&alreadyApplied)
	if alreadyApplied {
		httputil.Error(w, http.StatusConflict, "You have already marked yourself as interested for this exam.")
		return
	}

	var currentCount int
	err = tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM exam_coordinators
		WHERE exam_id = $1 AND rsvp_status IN ('SELECTED', 'INTERESTED')
	`, examID).Scan(&currentCount)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to count allocated slots.")
		return
	}

	if currentCount >= targetCount {
		_, _ = tx.Exec(ctx, `UPDATE exams SET status = 'FULLY_STAFFED', updated_at = NOW() WHERE id = $1`, examID)
		_ = tx.Commit(ctx)
		httputil.Error(w, http.StatusConflict, "All slots for this exam have been filled.")
		return
	}

	nextSlot := currentCount + 1
	_, err = tx.Exec(ctx, `
		INSERT INTO exam_coordinators (exam_id, user_id, rsvp_status, slot_order)
		VALUES ($1, $2, 'INTERESTED', $3)
		ON CONFLICT (exam_id, user_id) DO UPDATE SET rsvp_status = 'INTERESTED', slot_order = $3
	`, examID, user.ID, nextSlot)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to allocate slot.")
		return
	}

	_, _ = tx.Exec(ctx, `
		INSERT INTO activity_logs (user_id, action, details)
		VALUES ($1, 'EXAM_SLOT_ALLOCATED', $2)
	`, user.ID, "Allocated slot #"+strconv.Itoa(nextSlot)+" for "+sheetName)

	fullyStaffed := false
	if nextSlot >= targetCount {
		fullyStaffed = true
		_, err = tx.Exec(ctx, `
			UPDATE exams SET status = 'FULLY_STAFFED', updated_at = NOW() WHERE id = $1
		`, examID)
		if err != nil {
			httputil.Error(w, http.StatusInternalServerError, "Failed to mark exam as fully staffed.")
			return
		}

		// Notify all remaining eligible coordinators that all slots have been filled
		_, _ = tx.Exec(ctx, `
			INSERT INTO notifications (user_id, title, message)
			SELECT u.id, 'Exam Slots Filled', $1
			FROM users u
			JOIN coordinator_applications ca ON ca.user_id = u.id
			WHERE u.role = $2
				AND ca.status = $3
				AND ca.on_hold = FALSE
				AND NOT EXISTS (
					SELECT 1 FROM exam_coordinators ec
					WHERE ec.exam_id = $4 AND ec.user_id = u.id AND ec.rsvp_status IN ('SELECTED', 'INTERESTED')
				)
		`, "All "+strconv.Itoa(targetCount)+" coordinator slots for \""+sheetName+"\" have been filled. Applications are now closed.", models.RoleCoordinator, models.StatusApproved, examID)
	}

	if err := tx.Commit(ctx); err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to save slot allocation.")
		return
	}

	httputil.JSON(w, http.StatusOK, map[string]any{
		"message":       "Slot #" + strconv.Itoa(nextSlot) + " allocated successfully.",
		"slot_order":    nextSlot,
		"fully_staffed": fullyStaffed,
	})
}
