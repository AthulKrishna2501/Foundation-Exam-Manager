package controllers

import (
	"errors"
	"regexp"
	"strings"

	"coordinator-platform/internal/auth"
	"coordinator-platform/internal/models"
	"coordinator-platform/internal/validation"
	"coordinator-platform/internal/views"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
)

var validBatchNameRe = regexp.MustCompile(`^[A-Z0-9]{2,30}$`)

type AuthController struct {
	Users     *models.UserModel
	Batches   *models.BatchModel
	JWTSecret string
}

type signupRequest struct {
	Name                  string `json:"name"`
	Email                 string `json:"email"`
	Phone                 string `json:"phone"`
	BatchID               string `json:"batch_id"`
	BatchName             string `json:"batch_name"`
	Password              string `json:"password"`
	IsExistingCoordinator bool   `json:"is_existing_coordinator"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (c *AuthController) Signup(ctx *fiber.Ctx) error {
	var req signupRequest
	if err := views.DecodeJSON(ctx, &req); err != nil {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid request payload.")
	}

	name := validation.SanitizeText(req.Name)
	email := validation.NormalizeEmail(req.Email)
	phone, phoneOK := validation.NormalizePhone(req.Phone)
	batchID := validation.SanitizeText(req.BatchID)
	batchName := strings.ToUpper(validation.SanitizeText(req.BatchName))

	if len(name) < 2 {
		return views.Error(ctx, fiber.StatusBadRequest, "Full name must be at least 2 characters.")
	}
	if !validation.IsValidEmail(email) {
		return views.Error(ctx, fiber.StatusBadRequest, "Please enter a valid email address.")
	}
	if !phoneOK {
		return views.Error(ctx, fiber.StatusBadRequest, "Phone number must contain 10 to 15 digits.")
	}
	if !validation.IsValidUUID(batchID) && !validBatchNameRe.MatchString(batchName) {
		return views.Error(ctx, fiber.StatusBadRequest, "Please select a batch or enter a valid batch name (uppercase letters and numbers, no spaces).")
	}
	if len(req.Password) < 8 {
		return views.Error(ctx, fiber.StatusBadRequest, "Password must be at least 8 characters.")
	}

	reqCtx := ctx.UserContext()

	if validation.IsValidUUID(batchID) {
		if _, err := c.Batches.GetActiveName(reqCtx, batchID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return views.Error(ctx, fiber.StatusBadRequest, "Selected batch is invalid or inactive.")
			}
			return views.Error(ctx, fiber.StatusInternalServerError, "Failed to verify batch.")
		}
	} else {
		var err error
		batchID, err = c.Batches.GetOrCreateByName(reqCtx, batchName)
		if err != nil {
			return views.Error(ctx, fiber.StatusInternalServerError, "Failed to save batch.")
		}
	}

	dupExists, err := c.Users.ExistsByEmailOrPhone(reqCtx, email, phone)
	if err != nil {
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to check existing registrations.")
	}
	if dupExists {
		return views.Error(ctx, fiber.StatusConflict, "An account with this email or phone number already exists.")
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to process password.")
	}

	appStatus := models.StatusPending
	notifTitle := "Registration Submitted"
	notifMsg := "Your coordinator registration has been submitted and is waiting for admin approval."
	if req.IsExistingCoordinator {
		appStatus = models.StatusApproved
		notifTitle = "Welcome, " + name + "!"
		notifMsg = "Your existing Foundation Coordinator status is approved. You now have full dashboard access."
	}

	userID, err := c.Users.CreateCoordinator(
		reqCtx, name, email, phone, batchID, hash, req.IsExistingCoordinator, appStatus, notifTitle, notifMsg,
	)
	if err != nil {
		return views.Error(ctx, fiber.StatusConflict, "Could not create user (email or phone may already exist).")
	}

	token, err := auth.GenerateToken(userID, models.RoleCoordinator, c.JWTSecret)
	if err != nil {
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to generate session token.")
	}

	profile, err := c.Users.FetchProfile(reqCtx, userID)
	if err != nil {
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to load user profile.")
	}

	return views.JSON(ctx, fiber.StatusCreated, fiber.Map{
		"token": token,
		"user":  profile,
	})
}

func (c *AuthController) Login(ctx *fiber.Ctx) error {
	var req loginRequest
	if err := views.DecodeJSON(ctx, &req); err != nil {
		return views.Error(ctx, fiber.StatusBadRequest, "Invalid request payload.")
	}

	email := validation.NormalizeEmail(req.Email)
	if !validation.IsValidEmail(email) || req.Password == "" {
		return views.Error(ctx, fiber.StatusBadRequest, "Valid email and password are required.")
	}

	reqCtx := ctx.UserContext()
	userID, role, passwordHash, err := c.Users.FindAuthByEmail(reqCtx, email)
	if err != nil || !auth.CheckPassword(req.Password, passwordHash) {
		return views.Error(ctx, fiber.StatusUnauthorized, "Invalid email or password.")
	}

	token, err := auth.GenerateToken(userID, role, c.JWTSecret)
	if err != nil {
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to generate session token.")
	}

	profile, err := c.Users.FetchProfile(reqCtx, userID)
	if err != nil {
		return views.Error(ctx, fiber.StatusInternalServerError, "Failed to load profile.")
	}

	c.Users.LogActivity(reqCtx, userID, "LOGIN", "Signed into platform")

	return views.JSON(ctx, fiber.StatusOK, fiber.Map{
		"token": token,
		"user":  profile,
	})
}

func (c *AuthController) Logout(ctx *fiber.Ctx) error {
	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"message": "Logged out successfully."})
}

func (c *AuthController) Me(ctx *fiber.Ctx) error {
	user, ok := auth.UserFromContext(ctx.UserContext())
	if !ok {
		return views.Error(ctx, fiber.StatusUnauthorized, "Unauthorized.")
	}

	profile, err := c.Users.FetchProfile(ctx.UserContext(), user.ID)
	if err != nil {
		return views.Error(ctx, fiber.StatusNotFound, "User not found.")
	}

	return views.JSON(ctx, fiber.StatusOK, fiber.Map{"user": profile})
}
