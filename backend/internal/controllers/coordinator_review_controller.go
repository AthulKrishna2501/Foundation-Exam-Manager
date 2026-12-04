package controllers

import (
	"errors"
	"time"

	"coordinator-platform/internal/auth"
	"coordinator-platform/internal/models"
	"coordinator-platform/internal/validation"
	"coordinator-platform/internal/views"

	"github.com/gofiber/fiber/v2"
)

type updateMeetLinkRequest struct {
	MeetLink    string `json:"meet_link"`
	ApplyToExam bool   `json:"apply_to_exam"`
}

type evaluateReviewRequest struct {
	TheoryScore        int    `json:"theory_score"`
	PracticalScore     int    `json:"practical_score"`
	PracticalStartTime string `json:"practical_start_time"`
	PracticalEndTime   string `json:"practical_end_time"`
	RecordingLink      string `json:"recording_link"`
	Result             string `json:"result"`
	QuestionsAsked     string `json:"questions_asked"`
	Feedback           string `json:"feedback"`
}

// ListMyReviews returns all student reviews assigned to the logged-in coordinator.
func (c *CoordinatorController) ListMyReviews(ctx *fiber.Ctx) error {
	reqCtx := ctx.UserContext()
	user, _ := auth.UserFromContext(reqCtx)

	reviews, err := c.Reviews.ListByCoordinator(reqCtx, user.ID)
	if err != nil {
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to load assigned reviews.")
	}

	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"reviews": reviews})
}

// UpdateReviewMeetLink saves the Google Meet link for one review or all of this coordinator's students in the exam.
func (c *CoordinatorController) UpdateReviewMeetLink(ctx *fiber.Ctx) error {
	reqCtx := ctx.UserContext()
	user, _ := auth.UserFromContext(reqCtx)
	reviewID := ctx.Params("id")
	if !validation.IsValidUUID(reviewID) {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid review ID.")
	}

	var req updateMeetLinkRequest
	if err := views.DecodeJSON(ctx, &req); err != nil {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid request payload.")
	}

	meetLink := validation.SanitizeText(req.MeetLink)
	if !validation.IsValidMeetLink(meetLink) {
		return views.Error(ctx, fiber.StatusBadRequest, "Please enter a valid Google Meet link (https://meet.google.com/...).")
	}

	if err := c.Reviews.UpdateMeetLink(reqCtx, reviewID, user.ID, meetLink, req.ApplyToExam); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			return views.Error(ctx, fiber.StatusNotFound, "Assigned student review not found.")
		}
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to save Google Meet link.")
	}

	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"meet_link": meetLink})
}

// EvaluateReview records Practical & Theory scores, Pass/Fail result, questions asked, and feedback.
func (c *CoordinatorController) EvaluateReview(ctx *fiber.Ctx) error {
	reqCtx := ctx.UserContext()
	user, _ := auth.UserFromContext(reqCtx)
	reviewID := ctx.Params("id")
	if !validation.IsValidUUID(reviewID) {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid review ID.")
	}

	var req evaluateReviewRequest
	if err := views.DecodeJSON(ctx, &req); err != nil {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid request payload.")
	}

	if req.TheoryScore < 0 || req.PracticalScore < 0 {
		return views.Error(ctx, fiber.StatusBadRequest, "Scores cannot be negative.")
	}

	result := "FAIL"
	if req.TheoryScore >= 3 && req.PracticalScore >= 3 {
		result = "PASS"
	}

	practicalStartTime := validation.SanitizeText(req.PracticalStartTime)
	practicalEndTime := validation.SanitizeText(req.PracticalEndTime)
	if (practicalStartTime != "" && practicalEndTime == "") || (practicalStartTime == "" && practicalEndTime != "") {
		return views.Error(ctx, fiber.StatusBadRequest, "Please provide both practical start time and end time.")
	}
	if practicalStartTime != "" && practicalEndTime != "" {
		startT, err1 := time.Parse("15:04", practicalStartTime)
		endT, err2 := time.Parse("15:04", practicalEndTime)
		if err1 != nil || err2 != nil {
			return views.Error(ctx, fiber.StatusBadRequest, "Practical start and end times must be valid HH:MM times.")
		}
		if !endT.After(startT) {
			return views.Error(ctx, fiber.StatusBadRequest, "Practical question end time must be greater than start time.")
		}
	}
	recordingLink := validation.SanitizeText(req.RecordingLink)
	if recordingLink != "" && !validation.IsValidURL(recordingLink) {
		return views.Error(ctx, fiber.StatusBadRequest, "Please enter a valid meeting recording URL (https://...).")
	}

	questions := validation.SanitizeMultiline(req.QuestionsAsked)
	feedback := validation.SanitizeMultiline(req.Feedback)
	if questions == "" || feedback == "" {
		return views.Error(ctx, fiber.StatusBadRequest, "Please record the questions asked and student feedback.")
	}

	if err := c.Reviews.Evaluate(reqCtx, reviewID, user.ID, req.TheoryScore, req.PracticalScore, practicalStartTime, practicalEndTime, recordingLink, result, questions, feedback); err != nil {
		return views.Error(ctx, fiber.StatusNotFound, "Assigned student review not found.")
	}

	return views.JSON(ctx, fiber.StatusOK, fiber.Map{
		"status": "COMPLETED",
		"result": result,
	})
}
