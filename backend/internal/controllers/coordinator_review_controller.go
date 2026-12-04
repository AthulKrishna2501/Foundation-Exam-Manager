package controllers

import (
	"errors"
	"net/http"
	"strings"

	"coordinator-platform/internal/auth"
	"coordinator-platform/internal/models"
	"coordinator-platform/internal/validation"
	"coordinator-platform/internal/views"
)

type updateMeetLinkRequest struct {
	MeetLink    string `json:"meet_link"`
	ApplyToExam bool   `json:"apply_to_exam"`
}

type evaluateReviewRequest struct {
	TheoryScore    int    `json:"theory_score"`
	PracticalScore int    `json:"practical_score"`
	Result         string `json:"result"`
	QuestionsAsked string `json:"questions_asked"`
	Feedback       string `json:"feedback"`
}

// ListMyReviews returns all student reviews assigned to the logged-in coordinator.
func (c *CoordinatorController) ListMyReviews(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())

	reviews, err := c.Reviews.ListByCoordinator(r.Context(), user.ID)
	if err != nil {
		views.Error(w, http.StatusInternalServerError, "Failed to load assigned reviews.")
		return
	}

	views.JSON(w, http.StatusOK, map[string]any{"reviews": reviews})
}

// UpdateReviewMeetLink saves the Google Meet link for one review or all of this coordinator's students in the exam.
func (c *CoordinatorController) UpdateReviewMeetLink(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	reviewID := r.PathValue("id")
	if !validation.IsValidUUID(reviewID) {
		views.Error(w, http.StatusBadRequest, "Invalid review ID.")
		return
	}

	var req updateMeetLinkRequest
	if err := views.DecodeJSON(r, &req); err != nil {
		views.Error(w, http.StatusBadRequest, "Invalid request payload.")
		return
	}

	meetLink := validation.SanitizeText(req.MeetLink)
	if !strings.HasPrefix(meetLink, "https://meet.google.com/") && !strings.HasPrefix(meetLink, "http") {
		views.Error(w, http.StatusBadRequest, "Please enter a valid Google Meet link (https://meet.google.com/...).")
		return
	}

	if err := c.Reviews.UpdateMeetLink(r.Context(), reviewID, user.ID, meetLink, req.ApplyToExam); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			views.Error(w, http.StatusNotFound, "Assigned student review not found.")
			return
		}
		views.Error(w, http.StatusInternalServerError, "Failed to save Google Meet link.")
		return
	}

	views.JSON(w, http.StatusOK, map[string]any{"meet_link": meetLink})
}

// EvaluateReview records Practical & Theory scores, Pass/Fail result, questions asked, and feedback.
func (c *CoordinatorController) EvaluateReview(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	reviewID := r.PathValue("id")
	if !validation.IsValidUUID(reviewID) {
		views.Error(w, http.StatusBadRequest, "Invalid review ID.")
		return
	}

	var req evaluateReviewRequest
	if err := views.DecodeJSON(r, &req); err != nil {
		views.Error(w, http.StatusBadRequest, "Invalid request payload.")
		return
	}

	result := strings.ToUpper(validation.SanitizeText(req.Result))
	if result != "PASS" && result != "FAIL" {
		views.Error(w, http.StatusBadRequest, "Result must be PASS or FAIL.")
		return
	}
	if req.TheoryScore < 0 || req.PracticalScore < 0 {
		views.Error(w, http.StatusBadRequest, "Scores cannot be negative.")
		return
	}

	questions := validation.SanitizeText(req.QuestionsAsked)
	feedback := validation.SanitizeText(req.Feedback)
	if questions == "" || feedback == "" {
		views.Error(w, http.StatusBadRequest, "Please record the questions asked and student feedback.")
		return
	}

	if err := c.Reviews.Evaluate(r.Context(), reviewID, user.ID, req.TheoryScore, req.PracticalScore, result, questions, feedback); err != nil {
		views.Error(w, http.StatusNotFound, "Assigned student review not found.")
		return
	}

	views.JSON(w, http.StatusOK, map[string]string{
		"status": "COMPLETED",
		"result": result,
	})
}
