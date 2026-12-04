package routes

import (
	"net/http"
	"time"

	"coordinator-platform/internal/config"
	"coordinator-platform/internal/controllers"
	"coordinator-platform/internal/middleware"
	"coordinator-platform/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Register wires all Models, Controllers, and Middleware onto the HTTP router.
func Register(pool *pgxpool.Pool, cfg config.Config) http.Handler {
	mux := http.NewServeMux()

	// Initialize Models
	batchM := &models.BatchModel{Pool: pool}
	userM := &models.UserModel{Pool: pool}
	coordM := &models.CoordinatorModel{Pool: pool}
	reviewM := &models.ReviewModel{Pool: pool}
	examM := &models.ExamModel{
		Pool:                    pool,
		AppsScriptWebhookURL:    cfg.AppsScriptWebhookURL,
		AppsScriptWebhookSecret: cfg.AppsScriptWebhookSecret,
	}

	// Initialize Controllers
	pubC := &controllers.PublicController{Pool: pool, Batches: batchM}
	authC := &controllers.AuthController{Users: userM, Batches: batchM, JWTSecret: cfg.JWTSecret}
	coordC := &controllers.CoordinatorController{
		Users:        userM,
		Coordinators: coordM,
		Exams:        examM,
		Reviews:      reviewM,
	}
	adminC := &controllers.AdminController{
		Coordinators: coordM,
		Batches:      batchM,
		Exams:        examM,
		Reviews:      reviewM,
	}

	authLimiter := middleware.NewRateLimiter(20, time.Minute)
	authenticate := middleware.Authenticate(pool, cfg.JWTSecret)

	// Public routes
	mux.HandleFunc("GET /api/health", pubC.Health)
	mux.HandleFunc("GET /api/batches", pubC.ListActiveBatches)

	// Authentication routes (rate-limited)
	mux.Handle("POST /api/auth/signup", authLimiter.Middleware(http.HandlerFunc(authC.Signup)))
	mux.Handle("POST /api/auth/login", authLimiter.Middleware(http.HandlerFunc(authC.Login)))
	mux.Handle("POST /api/auth/logout", authenticate(http.HandlerFunc(authC.Logout)))
	mux.Handle("GET /api/auth/me", authenticate(http.HandlerFunc(authC.Me)))

	// Coordinator routes (STUDENT_COORDINATOR + APPROVED)
	coordOnly := func(hf http.HandlerFunc) http.Handler {
		return authenticate(middleware.RequireApprovedCoordinator(hf))
	}
	mux.Handle("GET /api/coordinator/dashboard", coordOnly(coordC.Dashboard))
	mux.Handle("GET /api/coordinator/profile", coordOnly(coordC.GetProfile))
	mux.Handle("PUT /api/coordinator/profile", coordOnly(coordC.UpdateProfile))
	mux.Handle("GET /api/coordinator/notifications", coordOnly(coordC.ListNotifications))
	mux.Handle("PATCH /api/coordinator/notifications/{id}/read", coordOnly(coordC.MarkNotificationRead))
	mux.Handle("GET /api/coordinator/exam-requests", coordOnly(coordC.ListExamRequests))
	mux.Handle("POST /api/coordinator/exam-requests/{id}/interest", coordOnly(coordC.ExpressExamInterest))
	mux.Handle("GET /api/coordinator/reviews", coordOnly(coordC.ListMyReviews))
	mux.Handle("PATCH /api/coordinator/reviews/{id}/meet-link", coordOnly(coordC.UpdateReviewMeetLink))
	mux.Handle("PUT /api/coordinator/reviews/{id}/evaluate", coordOnly(coordC.EvaluateReview))

	// Admin routes (ADMIN)
	adminOnly := func(hf http.HandlerFunc) http.Handler {
		return authenticate(middleware.RequireAdmin(hf))
	}
	mux.Handle("GET /api/admin/overview", adminOnly(adminC.Overview))
	mux.Handle("GET /api/admin/coordinators", adminOnly(adminC.ListCoordinators))
	mux.Handle("GET /api/admin/coordinators/{id}", adminOnly(adminC.GetCoordinatorDetails))
	mux.Handle("POST /api/admin/coordinators/{id}/approve", adminOnly(adminC.ApproveCoordinator))
	mux.Handle("POST /api/admin/coordinators/{id}/reject", adminOnly(adminC.RejectCoordinator))
	mux.Handle("POST /api/admin/coordinators/{id}/hold", adminOnly(adminC.HoldCoordinator))
	mux.Handle("POST /api/admin/coordinators/{id}/unhold", adminOnly(adminC.UnholdCoordinator))
	mux.Handle("GET /api/admin/batches", adminOnly(adminC.ListBatches))
	mux.Handle("POST /api/admin/batches", adminOnly(adminC.CreateBatch))
	mux.Handle("GET /api/admin/exams", adminOnly(adminC.ListExams))
	mux.Handle("POST /api/admin/exams", adminOnly(adminC.CreateExam))
	mux.Handle("POST /api/admin/exams/{id}/publish", adminOnly(adminC.PublishExam))
	mux.Handle("GET /api/admin/exams/{id}/coordinators", adminOnly(adminC.ListExamCoordinators))
	mux.Handle("POST /api/admin/exams/{id}/coordinators", adminOnly(adminC.ToggleExamCoordinator))
	mux.Handle("POST /api/admin/exams/{id}/share", adminOnly(adminC.ShareExamSheet))
	mux.Handle("PATCH /api/admin/exams/{id}/status", adminOnly(adminC.UpdateExamStatus))
	mux.Handle("DELETE /api/admin/exams/{id}", adminOnly(adminC.DeleteExam))
	mux.Handle("POST /api/admin/exams/{id}/students/assign", adminOnly(adminC.AutoAssignStudents))
	mux.Handle("GET /api/admin/exams/{id}/reviews", adminOnly(adminC.ListExamReviews))

	return middleware.CORS(cfg.CORSOrigin)(mux)
}
