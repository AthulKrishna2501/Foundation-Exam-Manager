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

type AdminController struct {
	Coordinators *models.CoordinatorModel
	Batches      *models.BatchModel
	Exams        *models.ExamModel
	Reviews      *models.ReviewModel
}

type rejectRequest struct {
	RejectionReason string `json:"rejection_reason"`
}

type createBatchRequest struct {
	BatchName string `json:"batch_name"`
}

type holdRequest struct {
	HoldReason string `json:"hold_reason"`
}

func (c *AdminController) Overview(w http.ResponseWriter, r *http.Request) {
	ov, err := c.Coordinators.AdminOverview(r.Context())
	if err != nil {
		views.Error(w, http.StatusInternalServerError, "Failed to load admin overview.")
		return
	}
	views.JSON(w, http.StatusOK, ov)
}

func (c *AdminController) ListCoordinators(w http.ResponseWriter, r *http.Request) {
	statusFilter := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("status")))
	search := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("search")))

	if statusFilter == "" {
		statusFilter = "ALL"
	}
	if !map[string]bool{"ALL": true, "PENDING": true, "APPROVED": true, "REJECTED": true}[statusFilter] {
		views.Error(w, http.StatusBadRequest, "Invalid status filter.")
		return
	}

	list, err := c.Coordinators.ListAll(r.Context(), statusFilter, search)
	if err != nil {
		views.Error(w, http.StatusInternalServerError, "Failed to load coordinators.")
		return
	}
	views.JSON(w, http.StatusOK, map[string]any{"coordinators": list})
}

func (c *AdminController) GetCoordinatorDetails(w http.ResponseWriter, r *http.Request) {
	coordID := r.PathValue("id")
	if !validation.IsValidUUID(coordID) {
		views.Error(w, http.StatusBadRequest, "Invalid coordinator ID.")
		return
	}

	coord, err := c.Coordinators.GetDetails(r.Context(), coordID)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			views.Error(w, http.StatusNotFound, "Coordinator not found.")
			return
		}
		views.Error(w, http.StatusInternalServerError, "Failed to load coordinator details.")
		return
	}

	views.JSON(w, http.StatusOK, map[string]any{"coordinator": coord})
}

func (c *AdminController) ApproveCoordinator(w http.ResponseWriter, r *http.Request) {
	adminUser, _ := auth.UserFromContext(r.Context())
	coordID := r.PathValue("id")
	if !validation.IsValidUUID(coordID) {
		views.Error(w, http.StatusBadRequest, "Invalid coordinator ID.")
		return
	}

	if err := c.Coordinators.Approve(r.Context(), coordID, adminUser.ID); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			views.Error(w, http.StatusNotFound, "Coordinator application not found.")
			return
		}
		views.Error(w, http.StatusInternalServerError, "Failed to approve coordinator.")
		return
	}

	views.JSON(w, http.StatusOK, map[string]string{
		"message": "Coordinator approved successfully.",
		"status":  models.StatusApproved,
	})
}

func (c *AdminController) RejectCoordinator(w http.ResponseWriter, r *http.Request) {
	adminUser, _ := auth.UserFromContext(r.Context())
	coordID := r.PathValue("id")
	if !validation.IsValidUUID(coordID) {
		views.Error(w, http.StatusBadRequest, "Invalid coordinator ID.")
		return
	}

	var req rejectRequest
	if err := views.DecodeJSON(r, &req); err != nil {
		views.Error(w, http.StatusBadRequest, "Invalid request payload.")
		return
	}

	reason := validation.SanitizeText(req.RejectionReason)
	if len(reason) < 3 {
		views.Error(w, http.StatusBadRequest, "Rejection reason must be at least 3 characters.")
		return
	}

	if err := c.Coordinators.Reject(r.Context(), coordID, adminUser.ID, reason); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			views.Error(w, http.StatusNotFound, "Coordinator application not found.")
			return
		}
		views.Error(w, http.StatusInternalServerError, "Failed to reject coordinator.")
		return
	}

	views.JSON(w, http.StatusOK, map[string]string{
		"message":          "Coordinator rejected.",
		"status":           models.StatusRejected,
		"rejection_reason": reason,
	})
}

func (c *AdminController) ListBatches(w http.ResponseWriter, r *http.Request) {
	batches, err := c.Batches.ListAll(r.Context())
	if err != nil {
		views.Error(w, http.StatusInternalServerError, "Failed to load batches.")
		return
	}
	views.JSON(w, http.StatusOK, map[string]any{"batches": batches})
}

func (c *AdminController) CreateBatch(w http.ResponseWriter, r *http.Request) {
	var req createBatchRequest
	if err := views.DecodeJSON(r, &req); err != nil {
		views.Error(w, http.StatusBadRequest, "Invalid request payload.")
		return
	}

	batchName := strings.ToUpper(validation.SanitizeText(req.BatchName))
	if len(batchName) < 2 {
		views.Error(w, http.StatusBadRequest, "Batch name must be at least 2 characters.")
		return
	}

	b, err := c.Batches.Create(r.Context(), batchName)
	if err != nil {
		views.Error(w, http.StatusConflict, "Batch already exists or could not be created.")
		return
	}

	views.JSON(w, http.StatusCreated, map[string]any{"batch": b})
}

func (c *AdminController) HoldCoordinator(w http.ResponseWriter, r *http.Request) {
	coordID := r.PathValue("id")
	if !validation.IsValidUUID(coordID) {
		views.Error(w, http.StatusBadRequest, "Invalid coordinator ID.")
		return
	}

	var req holdRequest
	if err := views.DecodeJSON(r, &req); err != nil {
		views.Error(w, http.StatusBadRequest, "Invalid request payload.")
		return
	}

	reason := validation.SanitizeText(req.HoldReason)
	if len(reason) < 2 {
		views.Error(w, http.StatusBadRequest, "Hold reason is required.")
		return
	}

	if err := c.Coordinators.Hold(r.Context(), coordID, reason); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			views.Error(w, http.StatusNotFound, "Coordinator not found.")
			return
		}
		views.Error(w, http.StatusInternalServerError, "Failed to place coordinator on hold.")
		return
	}

	views.JSON(w, http.StatusOK, map[string]any{"on_hold": true, "hold_reason": reason})
}

func (c *AdminController) UnholdCoordinator(w http.ResponseWriter, r *http.Request) {
	coordID := r.PathValue("id")
	if !validation.IsValidUUID(coordID) {
		views.Error(w, http.StatusBadRequest, "Invalid coordinator ID.")
		return
	}

	if err := c.Coordinators.Unhold(r.Context(), coordID); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			views.Error(w, http.StatusNotFound, "Coordinator not found.")
			return
		}
		views.Error(w, http.StatusInternalServerError, "Failed to remove hold.")
		return
	}

	views.JSON(w, http.StatusOK, map[string]any{"on_hold": false})
}
