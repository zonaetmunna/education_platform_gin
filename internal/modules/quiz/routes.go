package quiz

import (
	"education_platform_gin/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.RouterGroup) {
	handler := NewHandler()

	// Quiz routes
	quizzes := r.Group("/quizzes")
	{
		// Public routes
		quizzes.GET("/:id", handler.GetQuiz)

		// Protected routes
		protected := quizzes.Group("")
		protected.Use(middleware.AuthMiddleware())
		{
			// Instructor only - Quiz management
			protected.POST("", middleware.RoleRequired("instructor"), handler.CreateQuiz)
			protected.PUT("/:id", middleware.RoleRequired("instructor"), handler.UpdateQuiz)
			protected.DELETE("/:id", middleware.RoleRequired("instructor"), handler.DeleteQuiz)
			protected.GET("/:id/full", middleware.RoleRequired("instructor"), handler.GetQuizWithQuestions)
			protected.PATCH("/:id/publish", middleware.RoleRequired("instructor"), handler.PublishQuiz)
			protected.GET("/:id/attempts", middleware.RoleRequired("instructor", "admin", "superadmin"), handler.GetAttemptsByQuiz)

			// Learner - Quiz taking
			protected.GET("/:id/my-attempts", middleware.RoleRequired("learner"), handler.GetMyAttempts)
		}
	}

	// Course quizzes route
	r.GET("/courses/:id/quizzes", handler.GetQuizzesByCourse)

	// Note: Question routes and GET /quizzes/:id/questions are registered by question module

	// Quiz attempt routes
	attempts := r.Group("/quiz-attempts")
	attempts.Use(middleware.AuthMiddleware(), middleware.RoleRequired("learner"))
	{
		attempts.POST("/start", handler.StartAttempt)
		attempts.POST("/:id/submit", handler.SubmitAttempt)
		attempts.GET("/:id", handler.GetAttempt)
		attempts.GET("/my-attempts", handler.GetMyAllAttempts)
	}
}
