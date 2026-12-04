package controllers

import (
	"errors"
	"net/http"

	"coordinator-platform/internal/auth"
	"coordinator-platform/internal/models"
	"coordinator-platform/internal/validation"
	"coordinator-platform/internal/views"

	"github.com/jackc/pgx/v5"
)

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
	Password              string `json:"password"`
	IsExistingCoordinator bool   `json:"is_existing_coordinator"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (c *AuthController) Signup(w http.ResponseWriter, r *http.Request) {
	var req signupRequest
	if err := views.DecodeJSON(r, &req); err != nil {
		views.Error(w, http.StatusBadRequest, "Invalid request payload.")
		return
	}

	name := validation.SanitizeText(req.Name)
	email := validation.NormalizeEmail(req.Email)
	phone, phoneOK := validation.NormalizePhone(req.Phone)
	batchID := validation.SanitizeText(req.BatchID)

	if len(name) < 2 {
		views.Error(w, http.StatusBadRequest, "Full name must be at least 2 characters.")
		return
	}
	if !validation.IsValidEmail(email) {
		views.Error(w, http.StatusBadRequest, "Please enter a valid email address.")
		return
	}
	if !phoneOK {
		views.Error(w, http.StatusBadRequest, "Phone number must contain 10 to 15 digits.")
		return
	}
	if !validation.IsValidUUID(batchID) {
		views.Error(w, http.StatusBadRequest, "Please select a valid batch.")
		return
	}
	if len(req.Password) < 8 {
		views.Error(w, http.StatusBadRequest, "Password must be at least 8 characters.")
		return
	}

	ctx := r.Context()

	if _, err := c.Batches.GetActiveName(ctx, batchID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			views.Error(w, http.StatusBadRequest, "Selected batch is invalid or inactive.")
			return
		}
		views.Error(w, http.StatusInternalServerError, "Failed to verify batch.")
		return
	}

	dupExists, err := c.Users.ExistsByEmailOrPhone(ctx, email, phone)
	if err != nil {
		views.Error(w, http.StatusInternalServerError, "Failed to check existing registrations.")
		return
	}
	if dupExists {
		views.Error(w, http.StatusConflict, "An account with this email or phone number already exists.")
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		views.Error(w, http.StatusInternalServerError, "Failed to process password.")
		return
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
		ctx, name, email, phone, batchID, hash, req.IsExistingCoordinator, appStatus, notifTitle, notifMsg,
	)
	if err != nil {
		views.Error(w, http.StatusConflict, "Could not create user (email or phone may already exist).")
		return
	}

	token, err := auth.GenerateToken(userID, models.RoleCoordinator, c.JWTSecret)
	if err != nil {
		views.Error(w, http.StatusInternalServerError, "Failed to generate session token.")
		return
	}

	profile, err := c.Users.FetchProfile(ctx, userID)
	if err != nil {
		views.Error(w, http.StatusInternalServerError, "Failed to load user profile.")
		return
	}

	views.JSON(w, http.StatusCreated, map[string]any{
		"token": token,
		"user":  profile,
	})
}

func (c *AuthController) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := views.DecodeJSON(r, &req); err != nil {
		views.Error(w, http.StatusBadRequest, "Invalid request payload.")
		return
	}

	email := validation.NormalizeEmail(req.Email)
	if !validation.IsValidEmail(email) || req.Password == "" {
		views.Error(w, http.StatusBadRequest, "Valid email and password are required.")
		return
	}

	userID, role, passwordHash, err := c.Users.FindAuthByEmail(r.Context(), email)
	if err != nil || !auth.CheckPassword(req.Password, passwordHash) {
		views.Error(w, http.StatusUnauthorized, "Invalid email or password.")
		return
	}

	token, err := auth.GenerateToken(userID, role, c.JWTSecret)
	if err != nil {
		views.Error(w, http.StatusInternalServerError, "Failed to generate session token.")
		return
	}

	profile, err := c.Users.FetchProfile(r.Context(), userID)
	if err != nil {
		views.Error(w, http.StatusInternalServerError, "Failed to load profile.")
		return
	}

	c.Users.LogActivity(r.Context(), userID, "LOGIN", "Signed into platform")

	views.JSON(w, http.StatusOK, map[string]any{
		"token": token,
		"user":  profile,
	})
}

func (c *AuthController) Logout(w http.ResponseWriter, r *http.Request) {
	views.JSON(w, http.StatusOK, map[string]string{"message": "Logged out successfully."})
}

func (c *AuthController) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.UserFromContext(r.Context())
	if !ok {
		views.Error(w, http.StatusUnauthorized, "Unauthorized.")
		return
	}

	profile, err := c.Users.FetchProfile(r.Context(), user.ID)
	if err != nil {
		views.Error(w, http.StatusNotFound, "User not found.")
		return
	}

	views.JSON(w, http.StatusOK, map[string]any{"user": profile})
}
