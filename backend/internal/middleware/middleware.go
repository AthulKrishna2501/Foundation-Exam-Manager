package middleware

import (
	"strings"
	"time"

	"coordinator-platform/internal/auth"
	"coordinator-platform/internal/models"
	"coordinator-platform/internal/views"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/jackc/pgx/v5/pgxpool"
)

// CORS adds Cross-Origin Resource Sharing headers.
func CORS(allowedOrigin string) fiber.Handler {
	return cors.New(cors.Config{
		AllowOrigins:     allowedOrigin,
		AllowMethods:     "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders:     "Content-Type,Authorization",
		AllowCredentials: allowedOrigin != "*",
	})
}

// NewRateLimiter creates a per-IP Fiber rate limiter with automatic expiration cleanup
// and a structured JSON 429 response.
func NewRateLimiter(max int, window time.Duration) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        max,
		Expiration: window,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return views.Error(c, fiber.StatusTooManyRequests, "Too many requests. Please try again shortly.")
		},
	})
}

// Authenticate validates the Bearer JWT and fetches the user's live role/status from PostgreSQL.
func Authenticate(pool *pgxpool.Pool, jwtSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			return views.Error(c, fiber.StatusUnauthorized, "Missing or invalid authorization token.")
		}

		tokenStr := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		claims, err := auth.ParseToken(tokenStr, jwtSecret)
		if err != nil {
			return views.Error(c, fiber.StatusUnauthorized, "Invalid or expired token.")
		}

		var user auth.ContextUser
		var dbEmail string
		var appStatus, rejectionReason *string
		err = pool.QueryRow(c.UserContext(), `
			SELECT u.id, u.email, u.role, ca.status, ca.rejection_reason
			FROM users u
			LEFT JOIN coordinator_applications ca ON ca.user_id = u.id
			WHERE u.id = $1
		`, claims.UserID).Scan(&user.ID, &dbEmail, &user.Role, &appStatus, &rejectionReason)
		if err != nil {
			return views.Error(c, fiber.StatusUnauthorized, "Something unexpected occurred. Please sign in again.")
		}
		if !strings.EqualFold(claims.Email, dbEmail) || claims.Role != user.Role {
			return views.Error(c, fiber.StatusUnauthorized, "Something unexpected occurred. Please sign in again.")
		}

		if appStatus != nil {
			user.Status = *appStatus
		}
		if rejectionReason != nil {
			user.RejectionReason = *rejectionReason
		}

		c.SetUserContext(auth.WithUser(c.UserContext(), user))
		return c.Next()
	}
}

// RequireAdmin allows only authenticated users with role ADMIN.
func RequireAdmin(c *fiber.Ctx) error {
	user, ok := auth.UserFromContext(c.UserContext())
	if !ok || user.Role != models.RoleAdmin {
		return views.Error(c, fiber.StatusForbidden, "Admin access required.")
	}
	return c.Next()
}

// RequireApprovedCoordinator allows only STUDENT_COORDINATOR users whose application status is APPROVED.
func RequireApprovedCoordinator(c *fiber.Ctx) error {
	user, ok := auth.UserFromContext(c.UserContext())
	if !ok || user.Role != models.RoleCoordinator {
		return views.Error(c, fiber.StatusForbidden, "Coordinator access required.")
	}
	if user.Status != models.StatusApproved {
		return views.JSON(c, fiber.StatusForbidden, fiber.Map{
			"error":            "Your coordinator account is not approved yet.",
			"status":           user.Status,
			"rejection_reason": user.RejectionReason,
		})
	}
	return c.Next()
}
