package controllers

import (
	"errors"
	"strings"

	"coordinator-platform/internal/auth"
	"coordinator-platform/internal/models"
	"coordinator-platform/internal/validation"
	"coordinator-platform/internal/views"

	"github.com/gofiber/fiber/v2"
)

type AdminController struct {
	Coordinators *models.CoordinatorModel
	Batches      *models.BatchModel
	Exams        *models.ExamModel
	Reviews      *models.ReviewModel
	QuestionSets *models.QuestionSetModel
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

func (c *AdminController) Overview(ctx *fiber.Ctx) error {
	ov, err := c.Coordinators.AdminOverview(ctx.UserContext())
	if err != nil {
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to load admin overview.")
	}
	return views.JSON(ctx, fiber.StatusOK, ov)
}

func (c *AdminController) ListCoordinators(ctx *fiber.Ctx) error {
	statusFilter := strings.ToUpper(validation.SanitizeText(ctx.Query("status")))
	search := strings.ToLower(validation.SanitizeText(ctx.Query("search")))

	if statusFilter == "" {
		statusFilter = "ALL"
	}
	if !map[string]bool{"ALL": true, "PENDING": true, "APPROVED": true, "REJECTED": true}[statusFilter] {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid status filter.")
	}

	list, err := c.Coordinators.ListAll(ctx.UserContext(), statusFilter, search)
	if err != nil {
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to load coordinators.")
	}
	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"coordinators": list})
}

func (c *AdminController) GetCoordinatorDetails(ctx *fiber.Ctx) error {
	coordID := ctx.Params("id")
	if !validation.IsValidUUID(coordID) {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid coordinator ID.")
	}

	coord, err := c.Coordinators.GetDetails(ctx.UserContext(), coordID)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			return views.Error(ctx, fiber.StatusNotFound, "Coordinator not found.")
		}
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to load coordinator details.")
	}

	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"coordinator": coord})
}

func (c *AdminController) ApproveCoordinator(ctx *fiber.Ctx) error {
	reqCtx := ctx.UserContext()
	adminUser, _ := auth.UserFromContext(reqCtx)
	coordID := ctx.Params("id")
	if !validation.IsValidUUID(coordID) {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid coordinator ID.")
	}

	if err := c.Coordinators.Approve(reqCtx, coordID, adminUser.ID); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			return views.Error(ctx, fiber.StatusNotFound, "Coordinator application not found.")
		}
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to approve coordinator.")
	}

	return views.JSON(ctx, fiber.StatusOK, fiber.Map{
		"message": "Coordinator approved successfully.",
		"status":  models.StatusApproved,
	})
}

func (c *AdminController) RejectCoordinator(ctx *fiber.Ctx) error {
	reqCtx := ctx.UserContext()
	adminUser, _ := auth.UserFromContext(reqCtx)
	coordID := ctx.Params("id")
	if !validation.IsValidUUID(coordID) {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid coordinator ID.")
	}

	var req rejectRequest
	if err := views.DecodeJSON(ctx, &req); err != nil {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid request payload.")
	}

	reason := validation.SanitizeText(req.RejectionReason)
	if len(reason) < 3 {
		return views.Error(ctx, fiber.StatusBadRequest, "Rejection reason must be at least 3 characters.")
	}

	if err := c.Coordinators.Reject(reqCtx, coordID, adminUser.ID, reason); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			return views.Error(ctx, fiber.StatusNotFound, "Coordinator application not found.")
		}
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to reject coordinator.")
	}

	return views.JSON(ctx, fiber.StatusOK, fiber.Map{
		"message":          "Coordinator rejected.",
		"status":           models.StatusRejected,
		"rejection_reason": reason,
	})
}

func (c *AdminController) ListBatches(ctx *fiber.Ctx) error {
	batches, err := c.Batches.ListAll(ctx.UserContext())
	if err != nil {
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to load batches.")
	}
	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"batches": batches})
}

func (c *AdminController) CreateBatch(ctx *fiber.Ctx) error {
	var req createBatchRequest
	if err := views.DecodeJSON(ctx, &req); err != nil {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid request payload.")
	}

	batchName := validation.NormalizeBatchName(req.BatchName)
	if !validation.IsValidBatchName(batchName) {
		return views.Error(ctx, fiber.StatusBadRequest, "Batch name must be 2–30 uppercase letters and numbers with no spaces.")
	}

	b, err := c.Batches.Create(ctx.UserContext(), batchName)
	if err != nil {
		return views.Error(ctx, fiber.StatusConflict, "Batch already exists or could not be created.")
	}

	return views.JSON(ctx, fiber.StatusCreated, fiber.Map{"batch": b})
}

func (c *AdminController) HoldCoordinator(ctx *fiber.Ctx) error {
	coordID := ctx.Params("id")
	if !validation.IsValidUUID(coordID) {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid coordinator ID.")
	}

	var req holdRequest
	if err := views.DecodeJSON(ctx, &req); err != nil {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid request payload.")
	}

	reason := validation.SanitizeText(req.HoldReason)
	if len(reason) < 2 {
		return views.Error(ctx, fiber.StatusBadRequest, "Hold reason is required.")
	}

	if err := c.Coordinators.Hold(ctx.UserContext(), coordID, reason); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			return views.Error(ctx, fiber.StatusNotFound, "Coordinator not found.")
		}
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to place coordinator on hold.")
	}

	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"on_hold": true, "hold_reason": reason})
}

func (c *AdminController) UnholdCoordinator(ctx *fiber.Ctx) error {
	coordID := ctx.Params("id")
	if !validation.IsValidUUID(coordID) {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid coordinator ID.")
	}

	if err := c.Coordinators.Unhold(ctx.UserContext(), coordID); err != nil {
		if errors.Is(err, models.ErrNotFound) {
			return views.Error(ctx, fiber.StatusNotFound, "Coordinator not found.")
		}
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to remove hold.")
	}

	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"on_hold": false})
}
