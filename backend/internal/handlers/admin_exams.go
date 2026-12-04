package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"coordinator-platform/internal/auth"
	"coordinator-platform/internal/httputil"
	"coordinator-platform/internal/models"
	"coordinator-platform/internal/validation"
)

type createExamRequest struct {
	BatchName   string `json:"batch_name"`
	ExamType    string `json:"exam_type"`
	ExamDate    string `json:"exam_date"` // YYYY-MM-DD
	TargetCount int    `json:"target_count"`
}

type toggleExamCoordRequest struct {
	UserID   string `json:"user_id"`
	Selected bool   `json:"selected"`
}

type shareExamRequest struct {
	SpreadsheetURL string `json:"spreadsheet_url"`
}

type updateExamStatusRequest struct {
	Status string `json:"status"`
}

func (h *AdminHandler) ListExams(w http.ResponseWriter, r *http.Request) {
	rows, err := h.Pool.Query(r.Context(), `
		SELECT
			e.id, e.batch_id, e.batch_name, e.exam_type, TO_CHAR(e.exam_date, 'YYYY-MM-DD'),
			e.sheet_name, e.target_count,
			COUNT(ec.id) FILTER (WHERE ec.rsvp_status IN ('SELECTED', 'INTERESTED')) AS selected_count,
			e.spreadsheet_url, e.status, e.created_at
		FROM exams e
		LEFT JOIN exam_coordinators ec ON ec.exam_id = e.id
		GROUP BY e.id
		ORDER BY e.created_at DESC
	`)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to load exams.")
		return
	}
	defer rows.Close()

	exams := make([]models.Exam, 0)
	for rows.Next() {
		var ex models.Exam
		if err := rows.Scan(
			&ex.ID, &ex.BatchID, &ex.BatchName, &ex.ExamType, &ex.ExamDate,
			&ex.SheetName, &ex.TargetCount, &ex.SelectedCount,
			&ex.SpreadsheetURL, &ex.Status, &ex.CreatedAt,
		); err != nil {
			httputil.Error(w, http.StatusInternalServerError, "Failed to read exam.")
			return
		}
		exams = append(exams, ex)
	}

	httputil.JSON(w, http.StatusOK, map[string]any{"exams": exams})
}

func (h *AdminHandler) CreateExam(w http.ResponseWriter, r *http.Request) {
	adminUser, _ := auth.UserFromContext(r.Context())

	var req createExamRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "Invalid request payload.")
		return
	}

	batchName := strings.ToUpper(validation.SanitizeText(req.BatchName))
	examType := validation.SanitizeText(req.ExamType)
	rawDate := validation.SanitizeText(req.ExamDate)
	targetCount := req.TargetCount
	if targetCount < 1 {
		targetCount = 8
	}

	if batchName == "" {
		httputil.Error(w, http.StatusBadRequest, "Batch code is required (e.g., FP138).")
		return
	}
	if !map[string]bool{"Main": true, "Mock": true, "Reattempt": true}[examType] {
		httputil.Error(w, http.StatusBadRequest, "Exam type must be Main, Mock, or Reattempt.")
		return
	}
	parsedDate, err := time.Parse("2006-01-02", rawDate)
	if err != nil {
		httputil.Error(w, http.StatusBadRequest, "Exam date must be YYYY-MM-DD.")
		return
	}

	formattedDate := parsedDate.Format("02-01-2006")
	sheetName := batchName + " - Foundation " + examType + " (" + formattedDate + ")"

	var batchID *string
	_ = h.Pool.QueryRow(r.Context(), `SELECT id FROM batches WHERE UPPER(batch_name) = $1`, batchName).Scan(&batchID)

	ctx := r.Context()
	tx, err := h.Pool.Begin(ctx)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to start transaction.")
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var ex models.Exam
	err = tx.QueryRow(ctx, `
		INSERT INTO exams (batch_id, batch_name, exam_type, exam_date, sheet_name, target_count, status, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, 'OPEN', $7)
		RETURNING id, batch_id, batch_name, exam_type, TO_CHAR(exam_date, 'YYYY-MM-DD'), sheet_name, target_count, spreadsheet_url, status, created_at
	`, batchID, batchName, examType, rawDate, sheetName, targetCount, adminUser.ID).Scan(
		&ex.ID, &ex.BatchID, &ex.BatchName, &ex.ExamType, &ex.ExamDate,
		&ex.SheetName, &ex.TargetCount, &ex.SpreadsheetURL, &ex.Status, &ex.CreatedAt,
	)
	if err != nil {
		httputil.Error(w, http.StatusConflict, "An exam named \""+sheetName+"\" already exists.")
		return
	}

	// Notify all eligible (approved, non-held) student coordinators
	_, _ = tx.Exec(ctx, `
		INSERT INTO notifications (user_id, title, message)
		SELECT u.id, 'New Exam Slot Open', $1
		FROM users u
		JOIN coordinator_applications ca ON ca.user_id = u.id
		WHERE u.role = $2 AND ca.status = $3 AND ca.on_hold = FALSE
	`, "Exam \""+sheetName+"\" needs "+strconv.Itoa(targetCount)+" coordinator(s). Mark yourself as Interested in the portal.", models.RoleCoordinator, models.StatusApproved)

	if err := tx.Commit(ctx); err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to save exam.")
		return
	}

	httputil.JSON(w, http.StatusCreated, map[string]any{"exam": ex})
}

func (h *AdminHandler) PublishExam(w http.ResponseWriter, r *http.Request) {
	examID := r.PathValue("id")
	if !validation.IsValidUUID(examID) {
		httputil.Error(w, http.StatusBadRequest, "Invalid exam ID.")
		return
	}

	tag, err := h.Pool.Exec(r.Context(), `
		UPDATE exams SET status = 'PUBLISHED', updated_at = NOW()
		WHERE id = $1 AND status = 'OPEN'
	`, examID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to publish exam.")
		return
	}
	if tag.RowsAffected() == 0 {
		httputil.Error(w, http.StatusBadRequest, "Exam not found or already published.")
		return
	}

	httputil.JSON(w, http.StatusOK, map[string]string{"status": "PUBLISHED"})
}

func (h *AdminHandler) ListExamCoordinators(w http.ResponseWriter, r *http.Request) {
	examID := r.PathValue("id")
	if !validation.IsValidUUID(examID) {
		httputil.Error(w, http.StatusBadRequest, "Invalid exam ID.")
		return
	}

	rows, err := h.Pool.Query(r.Context(), `
		SELECT
			ec.id, ec.exam_id, ec.user_id, u.name, u.email, COALESCE(b.batch_name, ''),
			ec.rsvp_status, ec.slot_order, ec.access_granted, ec.granted_at
		FROM exam_coordinators ec
		JOIN users u ON u.id = ec.user_id
		LEFT JOIN batches b ON b.id = u.batch_id
		WHERE ec.exam_id = $1
		ORDER BY CASE WHEN ec.slot_order > 0 THEN ec.slot_order ELSE 999999 END ASC, ec.created_at ASC
	`, examID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to load exam coordinators.")
		return
	}
	defer rows.Close()

	list := make([]models.ExamCoordinator, 0)
	for rows.Next() {
		var ec models.ExamCoordinator
		if err := rows.Scan(
			&ec.ID, &ec.ExamID, &ec.UserID, &ec.Name, &ec.Email, &ec.BatchName,
			&ec.RSVPStatus, &ec.SlotOrder, &ec.AccessGranted, &ec.GrantedAt,
		); err != nil {
			httputil.Error(w, http.StatusInternalServerError, "Failed to read exam coordinator.")
			return
		}
		list = append(list, ec)
	}

	httputil.JSON(w, http.StatusOK, map[string]any{"coordinators": list})
}

func (h *AdminHandler) ToggleExamCoordinator(w http.ResponseWriter, r *http.Request) {
	examID := r.PathValue("id")
	if !validation.IsValidUUID(examID) {
		httputil.Error(w, http.StatusBadRequest, "Invalid exam ID.")
		return
	}

	var req toggleExamCoordRequest
	if err := httputil.DecodeJSON(r, &req); err != nil || !validation.IsValidUUID(req.UserID) {
		httputil.Error(w, http.StatusBadRequest, "Valid user_id is required.")
		return
	}

	ctx := r.Context()
	if req.Selected {
		var status string
		var onHold bool
		var holdReason string
		err := h.Pool.QueryRow(ctx, `
			SELECT status, on_hold, hold_reason FROM coordinator_applications WHERE user_id = $1
		`, req.UserID).Scan(&status, &onHold, &holdReason)
		if err != nil || status != models.StatusApproved {
			httputil.Error(w, http.StatusBadRequest, "Only approved coordinators can be selected.")
			return
		}
		if onHold {
			httputil.Error(w, http.StatusBadRequest, "Coordinator is on hold: "+holdReason)
			return
		}

		_, err = h.Pool.Exec(ctx, `
			INSERT INTO exam_coordinators (exam_id, user_id, rsvp_status)
			VALUES ($1, $2, 'SELECTED')
			ON CONFLICT (exam_id, user_id) DO UPDATE SET rsvp_status = 'SELECTED'
		`, examID, req.UserID)
		if err != nil {
			httputil.Error(w, http.StatusInternalServerError, "Failed to select coordinator.")
			return
		}
	} else {
		var granted bool
		_ = h.Pool.QueryRow(ctx, `
			SELECT access_granted FROM exam_coordinators WHERE exam_id = $1 AND user_id = $2
		`, examID, req.UserID).Scan(&granted)
		if granted {
			httputil.Error(w, http.StatusBadRequest, "Access has already been granted to this coordinator.")
			return
		}
		_, _ = h.Pool.Exec(ctx, `
			DELETE FROM exam_coordinators WHERE exam_id = $1 AND user_id = $2
		`, examID, req.UserID)
	}

	httputil.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *AdminHandler) ShareExamSheet(w http.ResponseWriter, r *http.Request) {
	examID := r.PathValue("id")
	if !validation.IsValidUUID(examID) {
		httputil.Error(w, http.StatusBadRequest, "Invalid exam ID.")
		return
	}

	var req shareExamRequest
	_ = httputil.DecodeJSON(r, &req)
	sheetURL := validation.SanitizeText(req.SpreadsheetURL)

	ctx := r.Context()
	tx, err := h.Pool.Begin(ctx)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to start transaction.")
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var batchName, examType, sheetName, existingURL string
	err = tx.QueryRow(ctx, `
		SELECT batch_name, exam_type, sheet_name, spreadsheet_url FROM exams WHERE id = $1
	`, examID).Scan(&batchName, &examType, &sheetName, &existingURL)
	if err != nil {
		httputil.Error(w, http.StatusNotFound, "Exam not found.")
		return
	}

	if sheetURL == "" {
		sheetURL = existingURL
	}

	// Collect selected/interested coordinators who still need access
	coordRows, err := tx.Query(ctx, `
		SELECT u.name, u.email
		FROM exam_coordinators ec
		JOIN users u ON u.id = ec.user_id
		WHERE ec.exam_id = $1 AND ec.rsvp_status IN ('SELECTED', 'INTERESTED') AND ec.access_granted = FALSE
	`, examID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to load selected coordinators.")
		return
	}
	type coordTarget struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	var targets []coordTarget
	for coordRows.Next() {
		var ct coordTarget
		if err := coordRows.Scan(&ct.Name, &ct.Email); err == nil {
			targets = append(targets, ct)
		}
	}
	coordRows.Close()

	if h.AppsScriptWebhookURL != "" {
		provisionedURL, err := callAppsScriptBridge(
			h.AppsScriptWebhookURL,
			h.AppsScriptWebhookSecret,
			batchName,
			examType,
			sheetName,
			sheetURL,
			targets,
		)
		if err != nil {
			httputil.Error(w, http.StatusBadGateway, "Google Drive provisioning failed: "+err.Error())
			return
		}
		if provisionedURL != "" {
			sheetURL = provisionedURL
		}
	} else if sheetURL == "" {
		httputil.Error(w, http.StatusBadRequest, "Set APPS_SCRIPT_WEBHOOK_URL in backend/.env (or paste a Google Sheet URL) to auto-create the batch folder and spreadsheet.")
		return
	}

	tag, err := tx.Exec(ctx, `
		UPDATE exam_coordinators
		SET access_granted = TRUE, granted_at = NOW()
		WHERE exam_id = $1 AND rsvp_status IN ('SELECTED', 'INTERESTED') AND access_granted = FALSE
	`, examID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to grant access.")
		return
	}

	_, err = tx.Exec(ctx, `
		UPDATE exams SET spreadsheet_url = $1, status = 'SHARED', updated_at = NOW() WHERE id = $2
	`, sheetURL, examID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to update exam status.")
		return
	}

	_, _ = tx.Exec(ctx, `
		INSERT INTO notifications (user_id, title, message)
		SELECT user_id, 'Exam Sheet Shared', $2
		FROM exam_coordinators
		WHERE exam_id = $1 AND rsvp_status IN ('SELECTED', 'INTERESTED')
	`, examID, "You have been granted access to \""+sheetName+"\". Sheet URL: "+sheetURL)

	if err := tx.Commit(ctx); err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to finalize sharing.")
		return
	}

	httputil.JSON(w, http.StatusOK, map[string]any{
		"status":          "SHARED",
		"spreadsheet_url": sheetURL,
		"granted_count":   tag.RowsAffected(),
	})
}

func (h *AdminHandler) UpdateExamStatus(w http.ResponseWriter, r *http.Request) {
	examID := r.PathValue("id")
	if !validation.IsValidUUID(examID) {
		httputil.Error(w, http.StatusBadRequest, "Invalid exam ID.")
		return
	}

	var req updateExamStatusRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "Invalid request payload.")
		return
	}

	status := strings.ToUpper(validation.SanitizeText(req.Status))
	if !map[string]bool{"OPEN": true, "PUBLISHED": true, "READY_FOR_APPROVAL": true, "FULLY_STAFFED": true, "SHARED": true, "COMPLETED": true}[status] {
		httputil.Error(w, http.StatusBadRequest, "Invalid exam status.")
		return
	}

	_, err := h.Pool.Exec(r.Context(), `UPDATE exams SET status = $1, updated_at = NOW() WHERE id = $2`, status, examID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to update exam status.")
		return
	}

	httputil.JSON(w, http.StatusOK, map[string]string{"status": status})
}

func (h *AdminHandler) DeleteExam(w http.ResponseWriter, r *http.Request) {
	examID := r.PathValue("id")
	if !validation.IsValidUUID(examID) {
		httputil.Error(w, http.StatusBadRequest, "Invalid exam ID.")
		return
	}

	tag, err := h.Pool.Exec(r.Context(), `DELETE FROM exams WHERE id = $1`, examID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to delete exam.")
		return
	}
	if tag.RowsAffected() == 0 {
		httputil.Error(w, http.StatusNotFound, "Exam not found.")
		return
	}

	httputil.JSON(w, http.StatusOK, map[string]string{"deleted": examID})
}

func callAppsScriptBridge(webhookURL, secret, batchName, examType, sheetName, existingURL string, coordinators any) (string, error) {
	payload := map[string]any{
		"action":          "PROVISION_EXAM",
		"secret":          secret,
		"batch_name":      batchName,
		"exam_type":       examType,
		"sheet_name":      sheetName,
		"spreadsheet_url": existingURL,
		"coordinators":    coordinators,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Post(webhookURL, "application/json", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result struct {
		OK             bool   `json:"ok"`
		SpreadsheetURL string `json:"spreadsheet_url"`
		Error          string `json:"error"`
	}
	if err := json.Unmarshal(respBytes, &result); err != nil {
		return "", errors.New("unexpected response from Google Apps Script bridge")
	}
	if !result.OK {
		if result.Error != "" {
			return "", errors.New(result.Error)
		}
		return "", errors.New("Apps Script bridge returned failure")
	}
	return result.SpreadsheetURL, nil
}
