package controllers

import (
	"errors"
	"strings"
	"time"

	"coordinator-platform/internal/models"
	"coordinator-platform/internal/validation"
	"coordinator-platform/internal/views"

	"github.com/gofiber/fiber/v2"
)

type assignStudentsRequest struct {
	Students []string `json:"students"`
}

// AutoAssignStudents evenly distributes students round-robin across all assigned coordinators for an exam.
func (c *AdminController) AutoAssignStudents(ctx *fiber.Ctx) error {
	examID := ctx.Params("id")
	if !validation.IsValidUUID(examID) {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid exam ID.")
	}

	var req assignStudentsRequest
	if err := views.DecodeJSON(ctx, &req); err != nil {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid request payload.")
	}

	cleanStudents := make([]string, 0, len(req.Students))
	seen := make(map[string]bool)
	for _, s := range req.Students {
		name := validation.SanitizeText(s)
		key := strings.ToLower(name)
		if name != "" && !seen[key] {
			seen[key] = true
			cleanStudents = append(cleanStudents, name)
		}
	}
	if len(cleanStudents) == 0 {
		return views.Error(ctx, fiber.StatusBadRequest, "Please provide at least one student name.")
	}

	inserted, coordCount, err := c.Reviews.AutoAssign(ctx.UserContext(), examID, cleanStudents)
	if err != nil {
		switch {
		case errors.Is(err, models.ErrNotFound):
			return views.Error(ctx, fiber.StatusNotFound, "Exam not found.")
		case errors.Is(err, models.ErrNoCoordinators):
			return views.Error(ctx, fiber.StatusBadRequest, "No coordinators are assigned to this exam yet.")
		default:
			return views.Error(ctx, fiber.StatusInternalServerError, "Failed to assign students.")
		}
	}

	if c.QuestionSets != nil {
		_ = c.QuestionSets.AssignShuffledToExam(ctx.UserContext(), examID)
	}

	return views.JSON(ctx, fiber.StatusCreated, fiber.Map{
		"assigned_count": inserted,
		"coordinators":   coordCount,
	})
}

// ListExamReviews returns all student reviews, Meet links, scores, and feedback for an exam.
func (c *AdminController) ListExamReviews(ctx *fiber.Ctx) error {
	examID := ctx.Params("id")
	if !validation.IsValidUUID(examID) {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid exam ID.")
	}

	reviews, err := c.Reviews.ListByExam(ctx.UserContext(), examID)
	if err != nil {
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to load student reviews.")
	}

	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"reviews": reviews})
}

type adminUpdateReviewRequest struct {
	CoordinatorID      string `json:"coordinator_id"`
	StudentName        string `json:"student_name"`
	MeetLink           string `json:"meet_link"`
	TheoryScore        *int   `json:"theory_score"`
	PracticalScore     *int   `json:"practical_score"`
	PracticalStartTime string `json:"practical_start_time"`
	PracticalEndTime   string `json:"practical_end_time"`
	RecordingLink      string `json:"recording_link"`
	Result             string `json:"result"`
	QuestionsAsked     string `json:"questions_asked"`
	Feedback           string `json:"feedback"`
	Status             string `json:"status"`
}

func (c *AdminController) UpdateStudentReview(ctx *fiber.Ctx) error {
	reviewID := ctx.Params("id")
	if !validation.IsValidUUID(reviewID) {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid review ID.")
	}

	var req adminUpdateReviewRequest
	if err := views.DecodeJSON(ctx, &req); err != nil {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid request payload.")
	}

	coordID := validation.SanitizeText(req.CoordinatorID)
	if !validation.IsValidUUID(coordID) {
		return views.Error(ctx, fiber.StatusBadRequest, "Valid coordinator_id is required.")
	}
	studentName := validation.SanitizeText(req.StudentName)
	if len(studentName) < 2 {
		return views.Error(ctx, fiber.StatusBadRequest, "Student name must be at least 2 characters.")
	}
	meetLink := validation.SanitizeText(req.MeetLink)
	if meetLink != "" && !validation.IsValidMeetLink(meetLink) {
		return views.Error(ctx, fiber.StatusBadRequest, "Please enter a valid Google Meet link.")
	}
	recordingLink := validation.SanitizeText(req.RecordingLink)
	if recordingLink != "" && !validation.IsValidURL(recordingLink) {
		return views.Error(ctx, fiber.StatusBadRequest, "Please enter a valid recording URL.")
	}
	startT := validation.SanitizeText(req.PracticalStartTime)
	endT := validation.SanitizeText(req.PracticalEndTime)
	if (startT != "" && endT == "") || (startT == "" && endT != "") {
		return views.Error(ctx, fiber.StatusBadRequest, "Provide both practical start and end times.")
	}
	if startT != "" && endT != "" {
		st, err1 := time.Parse("15:04", startT)
		et, err2 := time.Parse("15:04", endT)
		if err1 != nil || err2 != nil || !et.After(st) {
			return views.Error(ctx, fiber.StatusBadRequest, "Practical end time must be greater than start time.")
		}
	}
	if req.TheoryScore != nil && *req.TheoryScore < 0 {
		return views.Error(ctx, fiber.StatusBadRequest, "Theory score cannot be negative.")
	}
	if req.PracticalScore != nil && *req.PracticalScore < 0 {
		return views.Error(ctx, fiber.StatusBadRequest, "Practical score cannot be negative.")
	}

	status := strings.ToUpper(validation.SanitizeText(req.Status))
	if status != "PENDING" && status != "COMPLETED" {
		return views.Error(ctx, fiber.StatusBadRequest, "Status must be PENDING or COMPLETED.")
	}
	result := strings.ToUpper(validation.SanitizeText(req.Result))
	if result != "PENDING" && result != "PASS" && result != "FAIL" {
		return views.Error(ctx, fiber.StatusBadRequest, "Result must be PENDING, PASS, or FAIL.")
	}

	questions := validation.SanitizeMultiline(req.QuestionsAsked)
	feedback := validation.SanitizeMultiline(req.Feedback)

	if err := c.Reviews.AdminUpdate(
		ctx.UserContext(),
		reviewID, coordID, studentName, meetLink,
		req.TheoryScore, req.PracticalScore,
		startT, endT, recordingLink,
		result, questions, feedback, status,
	); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			return views.Error(ctx, fiber.StatusNotFound, "Student review not found.")
		}
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to update student review.")
	}

	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"ok": true})
}

func (c *AdminController) DeleteStudentReview(ctx *fiber.Ctx) error {
	reviewID := ctx.Params("id")
	if !validation.IsValidUUID(reviewID) {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid review ID.")
	}
	if err := c.Reviews.Delete(ctx.UserContext(), reviewID); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			return views.Error(ctx, fiber.StatusNotFound, "Student review not found.")
		}
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to delete student review.")
	}
	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"deleted": reviewID})
}
