package routes

import (
	"time"

	"coordinator-platform/internal/config"
	"coordinator-platform/internal/controllers"
	"coordinator-platform/internal/middleware"
	"coordinator-platform/internal/models"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Register wires all Models, Controllers, and Middleware onto the Fiber application.
func Register(app *fiber.App, pool *pgxpool.Pool, cfg config.Config) {
	app.Use(middleware.CORS(cfg.CORSOrigin))

	// Initialize Models
	batchM := &models.BatchModel{Pool: pool}
	userM := &models.UserModel{Pool: pool}
	coordM := &models.CoordinatorModel{Pool: pool}
	reviewM := &models.ReviewModel{Pool: pool}
	qsM := &models.QuestionSetModel{Pool: pool}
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
		QuestionSets: qsM,
	}
	adminC := &controllers.AdminController{
		Coordinators: coordM,
		Batches:      batchM,
		Exams:        examM,
		Reviews:      reviewM,
		QuestionSets: qsM,
	}

	globalLimiter := middleware.NewRateLimiter(120, time.Minute)
	authLimiter := middleware.NewRateLimiter(20, time.Minute)
	authenticate := middleware.Authenticate(pool, cfg.JWTSecret)

	// Apply global rate limiting across the entire application & all APIs
	app.Use(globalLimiter)

	api := app.Group("/api")

	// Public routes
	api.Get("/health", pubC.Health)
	api.Get("/batches", pubC.ListActiveBatches)

	// Authentication routes (stricter rate-limit on signup/login)
	authGroup := api.Group("/auth")
	authGroup.Post("/signup", authLimiter, authC.Signup)
	authGroup.Post("/login", authLimiter, authC.Login)
	authGroup.Post("/logout", authenticate, authC.Logout)
	authGroup.Get("/me", authenticate, authC.Me)

	// Coordinator routes (STUDENT_COORDINATOR + APPROVED)
	coord := api.Group("/coordinator", authenticate, middleware.RequireApprovedCoordinator)
	coord.Get("/dashboard", coordC.Dashboard)
	coord.Get("/profile", coordC.GetProfile)
	coord.Put("/profile", coordC.UpdateProfile)
	coord.Get("/notifications", coordC.ListNotifications)
	coord.Patch("/notifications/:id/read", coordC.MarkNotificationRead)
	coord.Get("/exam-requests", coordC.ListExamRequests)
	coord.Post("/exam-requests/:id/interest", coordC.ExpressExamInterest)
	coord.Get("/reviews", coordC.ListMyReviews)
	coord.Patch("/reviews/:id/meet-link", coordC.UpdateReviewMeetLink)
	coord.Put("/reviews/:id/evaluate", coordC.EvaluateReview)
	coord.Get("/question-sets", coordC.ListMyQuestionSets)

	// Admin routes (ADMIN)
	admin := api.Group("/admin", authenticate, middleware.RequireAdmin)
	admin.Get("/overview", adminC.Overview)
	admin.Get("/coordinators", adminC.ListCoordinators)
	admin.Get("/coordinators/:id", adminC.GetCoordinatorDetails)
	admin.Post("/coordinators/:id/approve", adminC.ApproveCoordinator)
	admin.Post("/coordinators/:id/reject", adminC.RejectCoordinator)
	admin.Post("/coordinators/:id/hold", adminC.HoldCoordinator)
	admin.Post("/coordinators/:id/unhold", adminC.UnholdCoordinator)
	admin.Get("/batches", adminC.ListBatches)
	admin.Post("/batches", adminC.CreateBatch)
	admin.Get("/exams", adminC.ListExams)
	admin.Get("/live-exams", adminC.LiveExams)
	admin.Post("/exams", adminC.CreateExam)
	admin.Post("/exams/:id/publish", adminC.PublishExam)
	admin.Get("/exams/:id/coordinators", adminC.ListExamCoordinators)
	admin.Post("/exams/:id/coordinators", adminC.ToggleExamCoordinator)
	admin.Patch("/exams/:id/coordinators/:userId/question-set", adminC.AssignCoordinatorQuestionSet)
	admin.Post("/exams/:id/share", adminC.ShareExamSheet)
	admin.Patch("/exams/:id/status", adminC.UpdateExamStatus)
	admin.Delete("/exams/:id", adminC.DeleteExam)
	admin.Post("/exams/:id/students/assign", adminC.AutoAssignStudents)
	admin.Get("/exams/:id/reviews", adminC.ListExamReviews)
	admin.Put("/reviews/:id", adminC.UpdateStudentReview)
	admin.Delete("/reviews/:id", adminC.DeleteStudentReview)
	admin.Get("/question-sets", adminC.ListQuestionSets)
	admin.Post("/question-sets", adminC.CreateQuestionSet)
	admin.Put("/question-sets/:id", adminC.UpdateQuestionSet)
	admin.Delete("/question-sets/:id", adminC.DeleteQuestionSet)
}
