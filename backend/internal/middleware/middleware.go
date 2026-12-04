package middleware

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"coordinator-platform/internal/auth"
	"coordinator-platform/internal/httputil"
	"coordinator-platform/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

// CORS adds Cross-Origin Resource Sharing headers and handles preflight OPTIONS requests.
func CORS(allowedOrigin string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if allowedOrigin == "*" || origin == allowedOrigin {
				if origin != "" {
					w.Header().Set("Access-Control-Allow-Origin", origin)
				} else {
					w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
				}
			}
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Allow-Credentials", "true")

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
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
func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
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
			httputil.Error(w, http.StatusTooManyRequests, "Too many requests. Please try again shortly.")
			return
		}
		rl.buckets[ip] = append(kept, now)
		rl.mu.Unlock()

		next.ServeHTTP(w, r)
	})
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// Authenticate validates the Bearer JWT and fetches the user's live role/status from PostgreSQL.
func Authenticate(pool *pgxpool.Pool, jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if !strings.HasPrefix(authHeader, "Bearer ") {
				httputil.Error(w, http.StatusUnauthorized, "Missing or invalid authorization token.")
				return
			}

			tokenStr := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
			claims, err := auth.ParseToken(tokenStr, jwtSecret)
			if err != nil {
				httputil.Error(w, http.StatusUnauthorized, "Invalid or expired token.")
				return
			}

			var user auth.ContextUser
			var appStatus, rejectionReason *string
			err = pool.QueryRow(r.Context(), `
				SELECT u.id, u.role, ca.status, ca.rejection_reason
				FROM users u
				LEFT JOIN coordinator_applications ca ON ca.user_id = u.id
				WHERE u.id = $1
			`, claims.UserID).Scan(&user.ID, &user.Role, &appStatus, &rejectionReason)
			if err != nil {
				httputil.Error(w, http.StatusUnauthorized, "User account not found.")
				return
			}

			if appStatus != nil {
				user.Status = *appStatus
			}
			if rejectionReason != nil {
				user.RejectionReason = *rejectionReason
			}

			next.ServeHTTP(w, r.WithContext(auth.WithUser(r.Context(), user)))
		})
	}
}

// RequireAdmin allows only authenticated users with role ADMIN.
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UserFromContext(r.Context())
		if !ok || user.Role != models.RoleAdmin {
			httputil.Error(w, http.StatusForbidden, "Admin access required.")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequireApprovedCoordinator allows only STUDENT_COORDINATOR users whose application status is APPROVED.
func RequireApprovedCoordinator(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UserFromContext(r.Context())
		if !ok || user.Role != models.RoleCoordinator {
			httputil.Error(w, http.StatusForbidden, "Coordinator access required.")
			return
		}
		if user.Status != models.StatusApproved {
			httputil.JSON(w, http.StatusForbidden, map[string]string{
				"error":            "Your coordinator account is not approved yet.",
				"status":           user.Status,
				"rejection_reason": user.RejectionReason,
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}
