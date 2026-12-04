package controllers

import (
	"errors"
	"net/http"
	"strings"

	"coordinator-platform/internal/models"
	"coordinator-platform/internal/validation"
	"coordinator-platform/internal/views"
)

type assignStudentsRequest struct {
	Students []string `json:"students"`
}

// AutoAssignStudents evenly distributes students round-robin across all assigned coordinators for an exam.
func (c *AdminController) AutoAssignStudents(w http.ResponseWriter, r *http.Request) {
	examID := r.PathValue("id")
	if !validation.IsValidUUID(examID) {
		views.Error(w, http.StatusBadRequest, "Invalid exam ID.")
		return
	}

	var req assignStudentsRequest
	if err := views.DecodeJSON(r, &req); err != nil {
		views.Error(w, http.StatusBadRequest, "Invalid request payload.")
		return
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
		views.Error(w, http.StatusBadRequest, "Please provide at least one student name.")
		return
	}

	inserted, coordCount, err := c.Reviews.AutoAssign(r.Context(), examID, cleanStudents)
	if err != nil {
		switch {
		case errors.Is(err, models.ErrNotFound):
			views.Error(w, http.StatusNotFound, "Exam not found.")
		case errors.Is(err, models.ErrNoCoordinators):
			views.Error(w, http.StatusBadRequest, "No coordinators are assigned to this exam yet.")
		default:
			views.Error(w, http.StatusInternalServerError, "Failed to assign students.")
		}
		return
	}

	views.JSON(w, http.StatusCreated, map[string]any{
		"assigned_count": inserted,
		"coordinators":   coordCount,
	})
}

// ListExamReviews returns all student reviews, Meet links, scores, and feedback for an exam.
func (c *AdminController) ListExamReviews(w http.ResponseWriter, r *http.Request) {
	examID := r.PathValue("id")
	if !validation.IsValidUUID(examID) {
		views.Error(w, http.StatusBadRequest, "Invalid exam ID.")
		return
	}

	reviews, err := c.Reviews.ListByExam(r.Context(), examID)
	if err != nil {
		views.Error(w, http.StatusInternalServerError, "Failed to load student reviews.")
		return
	}

	views.JSON(w, http.StatusOK, map[string]any{"reviews": reviews})
}
