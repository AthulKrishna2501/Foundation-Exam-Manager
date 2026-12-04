package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"coordinator-platform/internal/auth"
	"coordinator-platform/internal/models"
	"coordinator-platform/internal/validation"
	"coordinator-platform/internal/views"
)

type CoordinatorController struct {
	Users        *models.UserModel
	Coordinators *models.CoordinatorModel
	Exams        *models.ExamModel
	Reviews      *models.ReviewModel
}

type updateProfileRequest struct {
	Name    string `json:"name"`
	BatchID string `json:"batch_id"`
}

func (c *CoordinatorController) Dashboard(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	ctx := r.Context()

	profile, err := c.Users.FetchProfile(ctx, user.ID)
	if err != nil {
		views.Error(w, http.StatusInternalServerError, "Failed to load profile.")
		return
	}

	unreadCount := c.Coordinators.UnreadNotificationCount(ctx, user.ID)
	activities, err := c.Coordinators.RecentActivities(ctx, user.ID, 10)
	if err != nil {
		views.Error(w, http.StatusInternalServerError, "Failed to load activities.")
		return
	}

	views.JSON(w, http.StatusOK, map[string]any{
		"profile":              profile,
		"unread_notifications": unreadCount,
		"recent_activities":    activities,
	})
}

func (c *CoordinatorController) GetProfile(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	profile, err := c.Users.FetchProfile(r.Context(), user.ID)
	if err != nil {
		views.Error(w, http.StatusNotFound, "Profile not found.")
		return
	}
	views.JSON(w, http.StatusOK, map[string]any{"profile": profile})
}

func (c *CoordinatorController) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())

	var req updateProfileRequest
	if err := views.DecodeJSON(r, &req); err != nil {
		views.Error(w, http.StatusBadRequest, "Invalid request payload.")
		return
	}

	name := validation.SanitizeText(req.Name)
	batchID := validation.SanitizeText(req.BatchID)

	if len(name) < 2 {
		views.Error(w, http.StatusBadRequest, "Name must be at least 2 characters.")
		return
	}
	if !validation.IsValidUUID(batchID) {
		views.Error(w, http.StatusBadRequest, "Valid batch_id is required.")
		return
	}

	ctx := r.Context()
	if err := c.Coordinators.UpdateProfile(ctx, user.ID, name, batchID); err != nil {
		if errors.Is(err, models.ErrInvalidBatch) {
			views.Error(w, http.StatusBadRequest, "Selected batch is invalid or inactive.")
			return
		}
		views.Error(w, http.StatusInternalServerError, "Failed to update profile.")
		return
	}

	profile, err := c.Users.FetchProfile(ctx, user.ID)
	if err != nil {
		views.Error(w, http.StatusInternalServerError, "Failed to reload profile.")
		return
	}

	views.JSON(w, http.StatusOK, map[string]any{"profile": profile})
}

func (c *CoordinatorController) ListNotifications(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	list, err := c.Coordinators.ListNotifications(r.Context(), user.ID)
	if err != nil {
		views.Error(w, http.StatusInternalServerError, "Failed to load notifications.")
		return
	}
	views.JSON(w, http.StatusOK, map[string]any{"notifications": list})
}

func (c *CoordinatorController) MarkNotificationRead(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	notifID := r.PathValue("id")
	if !validation.IsValidUUID(notifID) {
		views.Error(w, http.StatusBadRequest, "Invalid notification ID.")
		return
	}

	if err := c.Coordinators.MarkNotificationRead(r.Context(), notifID, user.ID); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			views.Error(w, http.StatusNotFound, "Notification not found.")
			return
		}
		views.Error(w, http.StatusInternalServerError, "Failed to update notification.")
		return
	}

	views.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (c *CoordinatorController) ListExamRequests(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	list, err := c.Exams.ListExamRequests(r.Context(), user.ID)
	if err != nil {
		views.Error(w, http.StatusInternalServerError, "Failed to load exam requests.")
		return
	}
	views.JSON(w, http.StatusOK, map[string]any{"exam_requests": list})
}

func (c *CoordinatorController) ExpressExamInterest(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	examID := r.PathValue("id")
	if !validation.IsValidUUID(examID) {
		views.Error(w, http.StatusBadRequest, "Invalid exam ID.")
		return
	}

	nextSlot, fullyStaffed, err := c.Exams.ExpressInterest(r.Context(), examID, user.ID)
	if err != nil {
		var holdErr *models.HoldError
		switch {
		case errors.As(err, &holdErr):
			views.Error(w, http.StatusForbidden, "Your account is currently on hold: "+holdErr.Reason)
		case errors.Is(err, models.ErrNotFound):
			views.Error(w, http.StatusNotFound, "Exam not found.")
		case errors.Is(err, models.ErrSlotsFilled):
			views.Error(w, http.StatusConflict, "All slots for this exam have been filled.")
		case errors.Is(err, models.ErrAlreadyApplied):
			views.Error(w, http.StatusConflict, "You have already marked yourself as interested for this exam.")
		default:
			views.Error(w, http.StatusInternalServerError, "Failed to allocate slot.")
		}
		return
	}

	views.JSON(w, http.StatusOK, map[string]any{
		"message":       "Slot #" + strconv.Itoa(nextSlot) + " allocated successfully.",
		"slot_order":    nextSlot,
		"fully_staffed": fullyStaffed,
	})
}
