package controllers

import (
	"errors"
	"math"
	"strconv"

	"coordinator-platform/internal/models"
	"coordinator-platform/internal/validation"
	"coordinator-platform/internal/views"

	"github.com/gofiber/fiber/v2"
)

type questionSetRequest struct {
	Name      string   `json:"name"`
	Questions []string `json:"questions"`
}

func sanitizeQuestions(raw []string) []string {
	out := make([]string, 0, len(raw))
	for _, q := range raw {
		cleaned := validation.SanitizeMultiline(q)
		if cleaned != "" {
			out = append(out, cleaned)
		}
	}
	return out
}

func (c *AdminController) ListQuestionSets(ctx *fiber.Ctx) error {
	page, _ := strconv.Atoi(ctx.Query("page", "1"))
	limit, _ := strconv.Atoi(ctx.Query("limit", "6"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 6
	}
	if limit > 50 {
		limit = 50
	}

	sets, total, err := c.QuestionSets.ListPaginated(ctx.UserContext(), page, limit)
	if err != nil {
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to load question sets.")
	}
	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	if totalPages < 1 {
		totalPages = 1
	}

	return views.JSON(ctx, fiber.StatusOK, fiber.Map{
		"question_sets": sets,
		"total":         total,
		"page":          page,
		"limit":         limit,
		"total_pages":   totalPages,
	})
}

func (c *AdminController) CreateQuestionSet(ctx *fiber.Ctx) error {
	var req questionSetRequest
	if err := views.DecodeJSON(ctx, &req); err != nil {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid request payload.")
	}

	name := validation.SanitizeText(req.Name)
	if len(name) < 2 || len(name) > 80 {
		return views.Error(ctx, fiber.StatusBadRequest, "Question set name must be between 2 and 80 characters.")
	}

	questions := sanitizeQuestions(req.Questions)
	if len(questions) == 0 {
		return views.Error(ctx, fiber.StatusBadRequest, "Please add at least one question.")
	}

	qs, err := c.QuestionSets.Create(ctx.UserContext(), name, questions)
	if err != nil {
		return views.Error(ctx, fiber.StatusConflict, "A question set with this name already exists.")
	}

	return views.JSON(ctx, fiber.StatusCreated, fiber.Map{"question_set": qs})
}

func (c *AdminController) UpdateQuestionSet(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	if !validation.IsValidUUID(id) {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid question set ID.")
	}

	var req questionSetRequest
	if err := views.DecodeJSON(ctx, &req); err != nil {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid request payload.")
	}

	name := validation.SanitizeText(req.Name)
	if len(name) < 2 || len(name) > 80 {
		return views.Error(ctx, fiber.StatusBadRequest, "Question set name must be between 2 and 80 characters.")
	}

	questions := sanitizeQuestions(req.Questions)
	if len(questions) == 0 {
		return views.Error(ctx, fiber.StatusBadRequest, "Please keep at least one question.")
	}

	qs, err := c.QuestionSets.Update(ctx.UserContext(), id, name, questions)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			return views.Error(ctx, fiber.StatusNotFound, "Question set not found.")
		}
		return views.Error(ctx, fiber.StatusConflict, "Failed to update question set (name may already exist).")
	}

	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"question_set": qs})
}

func (c *AdminController) DeleteQuestionSet(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	if !validation.IsValidUUID(id) {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid question set ID.")
	}

	if err := c.QuestionSets.Delete(ctx.UserContext(), id); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			return views.Error(ctx, fiber.StatusNotFound, "Question set not found.")
		}
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to delete question set.")
	}

	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"deleted": id})
}
