package controllers

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"coordinator-platform/internal/auth"
	"coordinator-platform/internal/models"
	"coordinator-platform/internal/validation"
	"coordinator-platform/internal/views"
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

func (c *AdminController) ListExams(w http.ResponseWriter, r *http.Request) {
	exams, err := c.Exams.ListAll(r.Context())
	if err != nil {
		views.Error(w, http.StatusInternalServerError, "Failed to load exams.")
		return
	}
	views.JSON(w, http.StatusOK, map[string]any{"exams": exams})
}

func (c *AdminController) CreateExam(w http.ResponseWriter, r *http.Request) {
	adminUser, _ := auth.UserFromContext(r.Context())

	var req createExamRequest
	if err := views.DecodeJSON(r, &req); err != nil {
		views.Error(w, http.StatusBadRequest, "Invalid request payload.")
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
		views.Error(w, http.StatusBadRequest, "Batch code is required (e.g., FP138).")
		return
	}
	if !map[string]bool{"Main": true, "Mock": true, "Reattempt": true}[examType] {
		views.Error(w, http.StatusBadRequest, "Exam type must be Main, Mock, or Reattempt.")
		return
	}
	parsedDate, err := time.Parse("2006-01-02", rawDate)
	if err != nil {
		views.Error(w, http.StatusBadRequest, "Exam date must be YYYY-MM-DD.")
		return
	}

	formattedDate := parsedDate.Format("02-01-2006")
	sheetName := batchName + " - Foundation " + examType + " (" + formattedDate + ")"

	ex, err := c.Exams.Create(r.Context(), batchName, examType, rawDate, sheetName, targetCount, adminUser.ID)
	if err != nil {
		views.Error(w, http.StatusConflict, "An exam named \""+sheetName+"\" already exists.")
		return
	}

	views.JSON(w, http.StatusCreated, map[string]any{"exam": ex})
}

func (c *AdminController) PublishExam(w http.ResponseWriter, r *http.Request) {
	examID := r.PathValue("id")
	if !validation.IsValidUUID(examID) {
		views.Error(w, http.StatusBadRequest, "Invalid exam ID.")
		return
	}

	if err := c.Exams.Publish(r.Context(), examID); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			views.Error(w, http.StatusBadRequest, "Exam not found or already published.")
			return
		}
		views.Error(w, http.StatusInternalServerError, "Failed to publish exam.")
		return
	}

	views.JSON(w, http.StatusOK, map[string]string{"status": "PUBLISHED"})
}

func (c *AdminController) ListExamCoordinators(w http.ResponseWriter, r *http.Request) {
	examID := r.PathValue("id")
	if !validation.IsValidUUID(examID) {
		views.Error(w, http.StatusBadRequest, "Invalid exam ID.")
		return
	}

	list, err := c.Exams.ListCoordinators(r.Context(), examID)
	if err != nil {
		views.Error(w, http.StatusInternalServerError, "Failed to load exam coordinators.")
		return
	}
	views.JSON(w, http.StatusOK, map[string]any{"coordinators": list})
}

func (c *AdminController) ToggleExamCoordinator(w http.ResponseWriter, r *http.Request) {
	examID := r.PathValue("id")
	if !validation.IsValidUUID(examID) {
		views.Error(w, http.StatusBadRequest, "Invalid exam ID.")
		return
	}

	var req toggleExamCoordRequest
	if err := views.DecodeJSON(r, &req); err != nil || !validation.IsValidUUID(req.UserID) {
		views.Error(w, http.StatusBadRequest, "Valid user_id is required.")
		return
	}

	if err := c.Exams.ToggleCoordinator(r.Context(), examID, req.UserID, req.Selected); err != nil {
		var holdErr *models.HoldError
		switch {
		case errors.Is(err, models.ErrNotApproved):
			views.Error(w, http.StatusBadRequest, "Only approved coordinators can be selected.")
		case errors.As(err, &holdErr):
			views.Error(w, http.StatusBadRequest, "Coordinator is on hold: "+holdErr.Reason)
		case errors.Is(err, models.ErrAlreadyGranted):
			views.Error(w, http.StatusBadRequest, "Access has already been granted to this coordinator.")
		default:
			views.Error(w, http.StatusInternalServerError, "Failed to update coordinator selection.")
		}
		return
	}

	views.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (c *AdminController) ShareExamSheet(w http.ResponseWriter, r *http.Request) {
	examID := r.PathValue("id")
	if !validation.IsValidUUID(examID) {
		views.Error(w, http.StatusBadRequest, "Invalid exam ID.")
		return
	}

	var req shareExamRequest
	_ = views.DecodeJSON(r, &req)
	sheetURL := validation.SanitizeText(req.SpreadsheetURL)

	finalURL, grantedCount, err := c.Exams.ShareSheet(r.Context(), examID, sheetURL)
	if err != nil {
		var bridgeErr *models.BridgeError
		switch {
		case errors.Is(err, models.ErrNotFound):
			views.Error(w, http.StatusNotFound, "Exam not found.")
		case errors.As(err, &bridgeErr):
			views.Error(w, http.StatusBadGateway, "Google Drive provisioning failed: "+bridgeErr.Message)
		case errors.Is(err, models.ErrSheetURLRequired):
			views.Error(w, http.StatusBadRequest, "Set APPS_SCRIPT_WEBHOOK_URL in backend/.env (or paste a Google Sheet URL) to auto-create the batch folder and spreadsheet.")
		default:
			views.Error(w, http.StatusInternalServerError, "Failed to finalize sharing.")
		}
		return
	}

	views.JSON(w, http.StatusOK, map[string]any{
		"status":          "SHARED",
		"spreadsheet_url": finalURL,
		"granted_count":   grantedCount,
	})
}

func (c *AdminController) UpdateExamStatus(w http.ResponseWriter, r *http.Request) {
	examID := r.PathValue("id")
	if !validation.IsValidUUID(examID) {
		views.Error(w, http.StatusBadRequest, "Invalid exam ID.")
		return
	}

	var req updateExamStatusRequest
	if err := views.DecodeJSON(r, &req); err != nil {
		views.Error(w, http.StatusBadRequest, "Invalid request payload.")
		return
	}

	status := strings.ToUpper(validation.SanitizeText(req.Status))
	if !map[string]bool{"OPEN": true, "PUBLISHED": true, "READY_FOR_APPROVAL": true, "FULLY_STAFFED": true, "SHARED": true, "COMPLETED": true}[status] {
		views.Error(w, http.StatusBadRequest, "Invalid exam status.")
		return
	}

	if err := c.Exams.UpdateStatus(r.Context(), examID, status); err != nil {
		views.Error(w, http.StatusInternalServerError, "Failed to update exam status.")
		return
	}

	views.JSON(w, http.StatusOK, map[string]string{"status": status})
}

func (c *AdminController) DeleteExam(w http.ResponseWriter, r *http.Request) {
	examID := r.PathValue("id")
	if !validation.IsValidUUID(examID) {
		views.Error(w, http.StatusBadRequest, "Invalid exam ID.")
		return
	}

	if err := c.Exams.Delete(r.Context(), examID); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			views.Error(w, http.StatusNotFound, "Exam not found.")
			return
		}
		views.Error(w, http.StatusInternalServerError, "Failed to delete exam.")
		return
	}

	views.JSON(w, http.StatusOK, map[string]string{"deleted": examID})
}
