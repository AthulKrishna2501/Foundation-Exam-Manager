package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"coordinator-platform/internal/config"
	"coordinator-platform/internal/db"
	"coordinator-platform/internal/handlers"
	"coordinator-platform/internal/middleware"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer pool.Close()

	if err := db.RunMigrations(ctx, pool, cfg); err != nil {
		log.Fatalf("database migrations failed: %v", err)
	}

	mux := http.NewServeMux()

	pubH := &handlers.PublicHandler{Pool: pool}
	authH := &handlers.AuthHandler{Pool: pool, JWTSecret: cfg.JWTSecret}
	coordH := &handlers.CoordinatorHandler{Pool: pool}
	adminH := &handlers.AdminHandler{
		Pool:                    pool,
		AppsScriptWebhookURL:    cfg.AppsScriptWebhookURL,
		AppsScriptWebhookSecret: cfg.AppsScriptWebhookSecret,
	}

	authLimiter := middleware.NewRateLimiter(20, time.Minute)
	authenticate := middleware.Authenticate(pool, cfg.JWTSecret)

	// Public endpoints
	mux.HandleFunc("GET /api/health", pubH.Health)
	mux.HandleFunc("GET /api/batches", pubH.ListActiveBatches)

	// Authentication endpoints (rate-limited)
	mux.Handle("POST /api/auth/signup", authLimiter.Middleware(http.HandlerFunc(authH.Signup)))
	mux.Handle("POST /api/auth/login", authLimiter.Middleware(http.HandlerFunc(authH.Login)))
	mux.Handle("POST /api/auth/logout", authenticate(http.HandlerFunc(authH.Logout)))
	mux.Handle("GET /api/auth/me", authenticate(http.HandlerFunc(authH.Me)))

	// Coordinator-only endpoints (must be STUDENT_COORDINATOR + APPROVED)
	coordOnly := func(hf http.HandlerFunc) http.Handler {
		return authenticate(middleware.RequireApprovedCoordinator(hf))
	}
	mux.Handle("GET /api/coordinator/dashboard", coordOnly(coordH.Dashboard))
	mux.Handle("GET /api/coordinator/profile", coordOnly(coordH.GetProfile))
	mux.Handle("PUT /api/coordinator/profile", coordOnly(coordH.UpdateProfile))
	mux.Handle("GET /api/coordinator/notifications", coordOnly(coordH.ListNotifications))
	mux.Handle("PATCH /api/coordinator/notifications/{id}/read", coordOnly(coordH.MarkNotificationRead))
	mux.Handle("GET /api/coordinator/exam-requests", coordOnly(coordH.ListExamRequests))
	mux.Handle("POST /api/coordinator/exam-requests/{id}/interest", coordOnly(coordH.ExpressExamInterest))
	mux.Handle("GET /api/coordinator/reviews", coordOnly(coordH.ListMyReviews))
	mux.Handle("PATCH /api/coordinator/reviews/{id}/meet-link", coordOnly(coordH.UpdateReviewMeetLink))
	mux.Handle("PUT /api/coordinator/reviews/{id}/evaluate", coordOnly(coordH.EvaluateReview))

	// Admin-only endpoints (must be ADMIN)
	adminOnly := func(hf http.HandlerFunc) http.Handler {
		return authenticate(middleware.RequireAdmin(hf))
	}
	mux.Handle("GET /api/admin/overview", adminOnly(adminH.Overview))
	mux.Handle("GET /api/admin/coordinators", adminOnly(adminH.ListCoordinators))
	mux.Handle("GET /api/admin/coordinators/{id}", adminOnly(adminH.GetCoordinatorDetails))
	mux.Handle("POST /api/admin/coordinators/{id}/approve", adminOnly(adminH.ApproveCoordinator))
	mux.Handle("POST /api/admin/coordinators/{id}/reject", adminOnly(adminH.RejectCoordinator))
	mux.Handle("POST /api/admin/coordinators/{id}/hold", adminOnly(adminH.HoldCoordinator))
	mux.Handle("POST /api/admin/coordinators/{id}/unhold", adminOnly(adminH.UnholdCoordinator))
	mux.Handle("GET /api/admin/batches", adminOnly(adminH.ListBatches))
	mux.Handle("POST /api/admin/batches", adminOnly(adminH.CreateBatch))
	mux.Handle("GET /api/admin/exams", adminOnly(adminH.ListExams))
	mux.Handle("POST /api/admin/exams", adminOnly(adminH.CreateExam))
	mux.Handle("POST /api/admin/exams/{id}/publish", adminOnly(adminH.PublishExam))
	mux.Handle("GET /api/admin/exams/{id}/coordinators", adminOnly(adminH.ListExamCoordinators))
	mux.Handle("POST /api/admin/exams/{id}/coordinators", adminOnly(adminH.ToggleExamCoordinator))
	mux.Handle("POST /api/admin/exams/{id}/share", adminOnly(adminH.ShareExamSheet))
	mux.Handle("PATCH /api/admin/exams/{id}/status", adminOnly(adminH.UpdateExamStatus))
	mux.Handle("DELETE /api/admin/exams/{id}", adminOnly(adminH.DeleteExam))
	mux.Handle("POST /api/admin/exams/{id}/students/assign", adminOnly(adminH.AutoAssignStudents))
	mux.Handle("GET /api/admin/exams/{id}/reviews", adminOnly(adminH.ListExamReviews))

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           middleware.CORS(cfg.CORSOrigin)(mux),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("Server listening on http://localhost:%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	_ = srv.Shutdown(shutdownCtx)
	log.Println("Server stopped gracefully.")
}
