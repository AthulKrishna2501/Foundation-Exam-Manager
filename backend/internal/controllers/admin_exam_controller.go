package controllers

import (
	"errors"
	"strings"
	"time"

	"coordinator-platform/internal/auth"
	"coordinator-platform/internal/models"
	"coordinator-platform/internal/validation"
	"coordinator-platform/internal/views"

	"github.com/gofiber/fiber/v2"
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

func (c *AdminController) ListExams(ctx *fiber.Ctx) error {
	exams, err := c.Exams.ListAll(ctx.UserContext())
	if err != nil {
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to load exams.")
	}
	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"exams": exams})
}

func (c *AdminController) CreateExam(ctx *fiber.Ctx) error {
	reqCtx := ctx.UserContext()
	adminUser, _ := auth.UserFromContext(reqCtx)

	var req createExamRequest
	if err := views.DecodeJSON(ctx, &req); err != nil {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid request payload.")
	}

	batchName := validation.NormalizeBatchName(req.BatchName)
	examType := validation.SanitizeText(req.ExamType)
	rawDate := validation.SanitizeText(req.ExamDate)
	targetCount := req.TargetCount
	if targetCount < 1 {
		targetCount = 8
	}

	if !validation.IsValidBatchName(batchName) {
		return views.Error(ctx, fiber.StatusBadRequest, "Batch code must be 2–30 uppercase letters and numbers with no spaces (e.g., FP138).")
	}
	if !map[string]bool{"Main": true, "Mock": true, "Reattempt": true}[examType] {
		return views.Error(ctx, fiber.StatusBadRequest, "Exam type must be Main, Mock, or Reattempt.")
	}
	parsedDate, err := time.Parse("2006-01-02", rawDate)
	if err != nil {
		return views.Error(ctx, fiber.StatusBadRequest, "Exam date must be YYYY-MM-DD.")
	}

	formattedDate := parsedDate.Format("02-01-2006")
	sheetName := batchName + " - Foundation " + examType + " (" + formattedDate + ")"

	ex, err := c.Exams.Create(reqCtx, batchName, examType, rawDate, sheetName, targetCount, adminUser.ID)
	if err != nil {
		return views.Error(ctx, fiber.StatusConflict, "An exam named \""+sheetName+"\" already exists.")
	}

	return views.JSON(ctx, fiber.StatusCreated, fiber.Map{"exam": ex})
}

func (c *AdminController) PublishExam(ctx *fiber.Ctx) error {
	examID := ctx.Params("id")
	if !validation.IsValidUUID(examID) {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid exam ID.")
	}

	if err := c.Exams.Publish(ctx.UserContext(), examID); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			return views.Error(ctx, fiber.StatusBadRequest, "Exam not found or already published.")
		}
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to publish exam.")
	}

	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"status": "PUBLISHED"})
}

func (c *AdminController) ListExamCoordinators(ctx *fiber.Ctx) error {
	examID := ctx.Params("id")
	if !validation.IsValidUUID(examID) {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid exam ID.")
	}

	list, err := c.Exams.ListCoordinators(ctx.UserContext(), examID)
	if err != nil {
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to load exam coordinators.")
	}
	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"coordinators": list})
}

func (c *AdminController) ToggleExamCoordinator(ctx *fiber.Ctx) error {
	examID := ctx.Params("id")
	if !validation.IsValidUUID(examID) {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid exam ID.")
	}

	var req toggleExamCoordRequest
	if err := views.DecodeJSON(ctx, &req); err != nil || !validation.IsValidUUID(req.UserID) {
		return views.Error(ctx, fiber.StatusBadRequest, "Valid user_id is required.")
	}

	if err := c.Exams.ToggleCoordinator(ctx.UserContext(), examID, req.UserID, req.Selected); err != nil {
		var holdErr *models.HoldError
		switch {
		case errors.Is(err, models.ErrNotApproved):
			return views.Error(ctx, fiber.StatusBadRequest, "Only approved coordinators can be selected.")
		case errors.As(err, &holdErr):
			return views.Error(ctx, fiber.StatusBadRequest, "Coordinator is on hold: "+holdErr.Reason)
		case errors.Is(err, models.ErrAlreadyGranted):
			return views.Error(ctx, fiber.StatusBadRequest, "Access has already been granted to this coordinator.")
		default:
			return views.Error(ctx, fiber.StatusInternalServerError, "Failed to update coordinator selection.")
		}
	}

	if req.Selected && c.QuestionSets != nil {
		_ = c.QuestionSets.AssignShuffledToExam(ctx.UserContext(), examID)
	}

	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"ok": true})
}

func (c *AdminController) ShareExamSheet(ctx *fiber.Ctx) error {
	examID := ctx.Params("id")
	if !validation.IsValidUUID(examID) {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid exam ID.")
	}

	var req shareExamRequest
	_ = views.DecodeJSON(ctx, &req)
	sheetURL := validation.SanitizeText(req.SpreadsheetURL)
	if sheetURL != "" && !validation.IsValidURL(sheetURL) {
		return views.Error(ctx, fiber.StatusBadRequest, "Please enter a valid Google Spreadsheet URL.")
	}

	finalURL, grantedCount, err := c.Exams.ShareSheet(ctx.UserContext(), examID, sheetURL)
	if err != nil {
		var bridgeErr *models.BridgeError
		switch {
		case errors.Is(err, models.ErrNotFound):
			return views.Error(ctx, fiber.StatusNotFound, "Exam not found.")
		case errors.As(err, &bridgeErr):
			return views.Error(ctx, fiber.StatusBadGateway, "Google Drive provisioning failed: "+bridgeErr.Message)
		case errors.Is(err, models.ErrSheetURLRequired):
			return views.Error(ctx, fiber.StatusBadRequest, "Set APPS_SCRIPT_WEBHOOK_URL in backend/.env (or paste a Google Sheet URL) to auto-create the batch folder and spreadsheet.")
		default:
			return views.Error(ctx, fiber.StatusInternalServerError, "Failed to finalize sharing.")
		}
	}

	if c.QuestionSets != nil {
		_ = c.QuestionSets.AssignShuffledToExam(ctx.UserContext(), examID)
	}

	return views.JSON(ctx, fiber.StatusOK, fiber.Map{
		"status":          "SHARED",
		"spreadsheet_url": finalURL,
		"granted_count":   grantedCount,
	})
}

func (c *AdminController) UpdateExamStatus(ctx *fiber.Ctx) error {
	examID := ctx.Params("id")
	if !validation.IsValidUUID(examID) {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid exam ID.")
	}

	var req updateExamStatusRequest
	if err := views.DecodeJSON(ctx, &req); err != nil {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid request payload.")
	}

	status := strings.ToUpper(validation.SanitizeText(req.Status))
	if !map[string]bool{"OPEN": true, "PUBLISHED": true, "READY_FOR_APPROVAL": true, "FULLY_STAFFED": true, "SHARED": true, "COMPLETED": true}[status] {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid exam status.")
	}

	if err := c.Exams.UpdateStatus(ctx.UserContext(), examID, status); err != nil {
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to update exam status.")
	}

	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"status": status})
}

func (c *AdminController) DeleteExam(ctx *fiber.Ctx) error {
	examID := ctx.Params("id")
	if !validation.IsValidUUID(examID) {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid exam ID.")
	}

	if err := c.Exams.Delete(ctx.UserContext(), examID); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			return views.Error(ctx, fiber.StatusNotFound, "Exam not found.")
		}
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to delete exam.")
	}

	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"deleted": examID})
}

func (c *AdminController) LiveExams(ctx *fiber.Ctx) error {
	list, err := c.Exams.ListLiveProgress(ctx.UserContext())
	if err != nil {
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to load live exam progress.")
	}
	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"live_exams": list})
}

type assignCoordQuestionSetRequest struct {
	QuestionSetID string `json:"question_set_id"`
}

func (c *AdminController) AssignCoordinatorQuestionSet(ctx *fiber.Ctx) error {
	examID := ctx.Params("id")
	userID := ctx.Params("userId")
	if !validation.IsValidUUID(examID) || !validation.IsValidUUID(userID) {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid exam or coordinator ID.")
	}

	var req assignCoordQuestionSetRequest
	if err := views.DecodeJSON(ctx, &req); err != nil {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid request payload.")
	}
	qsID := validation.SanitizeText(req.QuestionSetID)
	if qsID != "" && !validation.IsValidUUID(qsID) {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid question_set_id.")
	}

	if err := c.QuestionSets.AssignSpecificToCoordinator(ctx.UserContext(), examID, userID, qsID); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			return views.Error(ctx, fiber.StatusNotFound, "Coordinator assignment not found for this exam.")
		}
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to assign question set.")
	}

	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"ok": true})
}
