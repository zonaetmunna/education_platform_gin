package question

import (
	"education_platform_gin/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.RouterGroup) {
	handler := NewHandler()

	questions := r.Group("/questions")
	questions.Use(middleware.AuthMiddleware(), middleware.RoleRequired("instructor"))
	{
		questions.POST("", handler.CreateQuestion)
		questions.POST("/bulk", handler.BulkCreateQuestions)
		questions.PUT("/reorder", handler.ReorderQuestions)
		questions.GET("/:id", handler.GetQuestion)
		questions.PUT("/:id", handler.UpdateQuestion)
		questions.DELETE("/:id", handler.DeleteQuestion)
	}

	// Quiz questions route (use :id to match quiz module's param naming)
	r.GET("/quizzes/:id/questions",
		middleware.AuthMiddleware(),
		middleware.RoleRequired("instructor"),
		handler.GetQuestionsByQuiz)
}
