package controllers

import (
	"errors"
	"strings"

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
