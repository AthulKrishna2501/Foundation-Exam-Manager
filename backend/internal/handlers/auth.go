package handlers

import (
	"errors"
	"net/http"

	"coordinator-platform/internal/auth"
	"coordinator-platform/internal/httputil"
	"coordinator-platform/internal/models"
	"coordinator-platform/internal/validation"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthHandler struct {
	Pool      *pgxpool.Pool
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

func (h *AuthHandler) Signup(w http.ResponseWriter, r *http.Request) {
	var req signupRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "Invalid request payload.")
		return
	}

	name := validation.SanitizeText(req.Name)
	email := validation.NormalizeEmail(req.Email)
	phone, phoneOK := validation.NormalizePhone(req.Phone)
	batchID := validation.SanitizeText(req.BatchID)

	if len(name) < 2 {
		httputil.Error(w, http.StatusBadRequest, "Full name must be at least 2 characters.")
		return
	}
	if !validation.IsValidEmail(email) {
		httputil.Error(w, http.StatusBadRequest, "Please enter a valid email address.")
		return
	}
	if !phoneOK {
		httputil.Error(w, http.StatusBadRequest, "Phone number must contain 10 to 15 digits.")
		return
	}
	if !validation.IsValidUUID(batchID) {
		httputil.Error(w, http.StatusBadRequest, "Please select a valid batch.")
		return
	}
	if len(req.Password) < 8 {
		httputil.Error(w, http.StatusBadRequest, "Password must be at least 8 characters.")
		return
	}

	ctx := r.Context()

	// Verify batch exists and is active
	var batchName string
	err := h.Pool.QueryRow(ctx, `
		SELECT batch_name FROM batches WHERE id = $1 AND is_active = TRUE
	`, batchID).Scan(&batchName)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.Error(w, http.StatusBadRequest, "Selected batch is invalid or inactive.")
			return
		}
		httputil.Error(w, http.StatusInternalServerError, "Failed to verify batch.")
		return
	}

	// Prevent duplicate registration by email or phone
	var dupExists bool
	err = h.Pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM users WHERE email = $1 OR phone = $2)
	`, email, phone).Scan(&dupExists)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to check existing registrations.")
		return
	}
	if dupExists {
		httputil.Error(w, http.StatusConflict, "An account with this email or phone number already exists.")
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to process password.")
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

	tx, err := h.Pool.Begin(ctx)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to start transaction.")
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var userID string
	err = tx.QueryRow(ctx, `
		INSERT INTO users (name, email, phone, batch_id, password_hash, role)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`, name, email, phone, batchID, hash, models.RoleCoordinator).Scan(&userID)
	if err != nil {
		httputil.Error(w, http.StatusConflict, "Could not create user (email or phone may already exist).")
		return
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO coordinator_applications (user_id, is_existing_coordinator, status)
		VALUES ($1, $2, $3)
	`, userID, req.IsExistingCoordinator, appStatus)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to create coordinator application.")
		return
	}

	_, _ = tx.Exec(ctx, `
		INSERT INTO notifications (user_id, title, message)
		VALUES ($1, $2, $3)
	`, userID, notifTitle, notifMsg)

	_, _ = tx.Exec(ctx, `
		INSERT INTO activity_logs (user_id, action, details)
		VALUES ($1, $2, $3)
	`, userID, "ACCOUNT_CREATED", "Registered as coordinator ("+appStatus+")")

	if err := tx.Commit(ctx); err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to save registration.")
		return
	}

	token, err := auth.GenerateToken(userID, models.RoleCoordinator, h.JWTSecret)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to generate session token.")
		return
	}

	profile, err := fetchUserProfile(ctx, h.Pool, userID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to load user profile.")
		return
	}

	httputil.JSON(w, http.StatusCreated, map[string]any{
		"token": token,
		"user":  profile,
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "Invalid request payload.")
		return
	}

	email := validation.NormalizeEmail(req.Email)
	if !validation.IsValidEmail(email) || req.Password == "" {
		httputil.Error(w, http.StatusBadRequest, "Valid email and password are required.")
		return
	}

	var userID, role, passwordHash string
	err := h.Pool.QueryRow(r.Context(), `
		SELECT id, role, password_hash FROM users WHERE email = $1
	`, email).Scan(&userID, &role, &passwordHash)
	if err != nil || !auth.CheckPassword(req.Password, passwordHash) {
		httputil.Error(w, http.StatusUnauthorized, "Invalid email or password.")
		return
	}

	token, err := auth.GenerateToken(userID, role, h.JWTSecret)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to generate session token.")
		return
	}

	profile, err := fetchUserProfile(r.Context(), h.Pool, userID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "Failed to load profile.")
		return
	}

	_, _ = h.Pool.Exec(r.Context(), `
		INSERT INTO activity_logs (user_id, action, details) VALUES ($1, 'LOGIN', 'Signed into platform')
	`, userID)

	httputil.JSON(w, http.StatusOK, map[string]any{
		"token": token,
		"user":  profile,
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	httputil.JSON(w, http.StatusOK, map[string]string{"message": "Logged out successfully."})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.UserFromContext(r.Context())
	if !ok {
		httputil.Error(w, http.StatusUnauthorized, "Unauthorized.")
		return
	}

	profile, err := fetchUserProfile(r.Context(), h.Pool, user.ID)
	if err != nil {
		httputil.Error(w, http.StatusNotFound, "User not found.")
		return
	}

	httputil.JSON(w, http.StatusOK, map[string]any{"user": profile})
}
