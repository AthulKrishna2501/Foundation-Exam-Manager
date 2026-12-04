package controllers

import (
	"errors"
	"strconv"

	"coordinator-platform/internal/auth"
	"coordinator-platform/internal/models"
	"coordinator-platform/internal/validation"
	"coordinator-platform/internal/views"

	"github.com/gofiber/fiber/v2"
)

type CoordinatorController struct {
	Users        *models.UserModel
	Coordinators *models.CoordinatorModel
	Exams        *models.ExamModel
	Reviews      *models.ReviewModel
	QuestionSets *models.QuestionSetModel
}

type updateProfileRequest struct {
	Name    string `json:"name"`
	BatchID string `json:"batch_id"`
}

func (c *CoordinatorController) Dashboard(ctx *fiber.Ctx) error {
	reqCtx := ctx.UserContext()
	user, _ := auth.UserFromContext(reqCtx)

	profile, err := c.Users.FetchProfile(reqCtx, user.ID)
	if err != nil {
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to load profile.")
	}

	unreadCount := c.Coordinators.UnreadNotificationCount(reqCtx, user.ID)
	activities, err := c.Coordinators.RecentActivities(reqCtx, user.ID, 10)
	if err != nil {
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to load activities.")
	}

	return views.JSON(ctx, fiber.StatusOK, fiber.Map{
		"profile":              profile,
		"unread_notifications": unreadCount,
		"recent_activities":    activities,
	})
}

func (c *CoordinatorController) GetProfile(ctx *fiber.Ctx) error {
	reqCtx := ctx.UserContext()
	user, _ := auth.UserFromContext(reqCtx)
	profile, err := c.Users.FetchProfile(reqCtx, user.ID)
	if err != nil {
		return views.Error(ctx, fiber.StatusNotFound, "Profile not found.")
	}
	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"profile": profile})
}

func (c *CoordinatorController) UpdateProfile(ctx *fiber.Ctx) error {
	reqCtx := ctx.UserContext()
	user, _ := auth.UserFromContext(reqCtx)

	var req updateProfileRequest
	if err := views.DecodeJSON(ctx, &req); err != nil {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid request payload.")
	}

	name := validation.SanitizeText(req.Name)
	batchID := validation.SanitizeText(req.BatchID)

	if len(name) < 2 {
		return views.Error(ctx, fiber.StatusBadRequest, "Name must be at least 2 characters.")
	}
	if !validation.IsValidUUID(batchID) {
		return views.Error(ctx, fiber.StatusBadRequest, "Valid batch_id is required.")
	}

	if err := c.Coordinators.UpdateProfile(reqCtx, user.ID, name, batchID); err != nil {
		if errors.Is(err, models.ErrInvalidBatch) {
			return views.Error(ctx, fiber.StatusBadRequest, "Selected batch is invalid or inactive.")
		}
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to update profile.")
	}

	profile, err := c.Users.FetchProfile(reqCtx, user.ID)
	if err != nil {
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to reload profile.")
	}

	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"profile": profile})
}

func (c *CoordinatorController) ListNotifications(ctx *fiber.Ctx) error {
	reqCtx := ctx.UserContext()
	user, _ := auth.UserFromContext(reqCtx)
	list, err := c.Coordinators.ListNotifications(reqCtx, user.ID)
	if err != nil {
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to load notifications.")
	}
	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"notifications": list})
}

func (c *CoordinatorController) MarkNotificationRead(ctx *fiber.Ctx) error {
	reqCtx := ctx.UserContext()
	user, _ := auth.UserFromContext(reqCtx)
	notifID := ctx.Params("id")
	if !validation.IsValidUUID(notifID) {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid notification ID.")
	}

	if err := c.Coordinators.MarkNotificationRead(reqCtx, notifID, user.ID); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			return views.Error(ctx, fiber.StatusNotFound, "Notification not found.")
		}
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to update notification.")
	}

	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"ok": true})
}

func (c *CoordinatorController) ListExamRequests(ctx *fiber.Ctx) error {
	reqCtx := ctx.UserContext()
	user, _ := auth.UserFromContext(reqCtx)
	list, err := c.Exams.ListExamRequests(reqCtx, user.ID)
	if err != nil {
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to load exam requests.")
	}
	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"exam_requests": list})
}

func (c *CoordinatorController) ExpressExamInterest(ctx *fiber.Ctx) error {
	reqCtx := ctx.UserContext()
	user, _ := auth.UserFromContext(reqCtx)
	examID := ctx.Params("id")
	if !validation.IsValidUUID(examID) {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid exam ID.")
	}

	nextSlot, fullyStaffed, err := c.Exams.ExpressInterest(reqCtx, examID, user.ID)
	if err != nil {
		var holdErr *models.HoldError
		switch {
		case errors.As(err, &holdErr):
			return views.Error(ctx, fiber.StatusForbidden, "Your account is currently on hold: "+holdErr.Reason)
		case errors.Is(err, models.ErrNotFound):
			return views.Error(ctx, fiber.StatusNotFound, "Exam not found.")
		case errors.Is(err, models.ErrSlotsFilled):
			return views.Error(ctx, fiber.StatusConflict, "All slots for this exam have been filled.")
		case errors.Is(err, models.ErrAlreadyApplied):
			return views.Error(ctx, fiber.StatusConflict, "You have already marked yourself as interested for this exam.")
		default:
			return views.Error(ctx, fiber.StatusInternalServerError, "Failed to allocate slot.")
		}
	}

	if c.QuestionSets != nil {
		_ = c.QuestionSets.AssignShuffledToExam(reqCtx, examID)
	}

	return views.JSON(ctx, fiber.StatusOK, fiber.Map{
		"message":       "Slot #" + strconv.Itoa(nextSlot) + " allocated successfully.",
		"slot_order":    nextSlot,
		"fully_staffed": fullyStaffed,
	})
}

func (c *CoordinatorController) ListMyQuestionSets(ctx *fiber.Ctx) error {
	reqCtx := ctx.UserContext()
	user, _ := auth.UserFromContext(reqCtx)
	sets, err := c.QuestionSets.ListForCoordinator(reqCtx, user.ID)
	if err != nil {
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to load assigned question sets.")
	}
	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"question_sets": sets})
}
