package middleware

import (
	"strings"
	"sync"
	"time"

	"coordinator-platform/internal/auth"
	"coordinator-platform/internal/models"
	"coordinator-platform/internal/views"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/jackc/pgx/v5/pgxpool"
)

// CORS returns a Fiber CORS middleware configured for the allowed origin.
func CORS(allowedOrigin string) fiber.Handler {
	return cors.New(cors.Config{
		AllowOrigins:     allowedOrigin,
		AllowMethods:     "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders:     "Content-Type,Authorization",
		AllowCredentials: allowedOrigin != "*",
	})
}

// RateLimiter provides a simple per-IP sliding-window rate limiter for auth endpoints.
type RateLimiter struct {
	mu      sync.Mutex
	buckets map[string][]time.Time
	limit   int
	window  time.Duration
}

// NewRateLimiter creates a per-IP rate limiter allowing `limit` requests per `window`.
func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		buckets: make(map[string][]time.Time),
		limit:   limit,
		window:  window,
	}
}

// Middleware rejects requests exceeding the per-IP rate limit with 429 Too Many Requests.
func (rl *RateLimiter) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		ip := c.IP()
		now := time.Now()
		cutoff := now.Add(-rl.window)

		rl.mu.Lock()
		times := rl.buckets[ip]
		kept := times[:0]
		for _, t := range times {
			if t.After(cutoff) {
				kept = append(kept, t)
			}
		}
		if len(kept) >= rl.limit {
			rl.buckets[ip] = kept
			rl.mu.Unlock()
			return views.Error(c, fiber.StatusTooManyRequests, "Too many requests. Please try again shortly.")
		}
		rl.buckets[ip] = append(kept, now)
		rl.mu.Unlock()

		return c.Next()
	}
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
