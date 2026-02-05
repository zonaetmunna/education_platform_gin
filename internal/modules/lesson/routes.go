package lesson

import (
	"education_platform_gin/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.RouterGroup) {
	handler := NewHandler()

	lessons := r.Group("/lessons")
	{
		// Public routes
		lessons.GET("/:id", handler.GetLesson)

		// Protected routes (Instructor only)
		protected := lessons.Group("")
		protected.Use(middleware.AuthMiddleware(), middleware.RoleRequired("instructor"))
		{
			protected.POST("", handler.CreateLesson)
			protected.PUT("/:id", handler.UpdateLesson)
			protected.DELETE("/:id", handler.DeleteLesson)
		}
	}

	// Section lessons route
	r.GET("/sections/:id/lessons", handler.GetLessonsBySection)

	// Course lessons route
	r.GET("/courses/:id/lessons", handler.GetLessonsByCourse)

	// Note: Reorder routes removed - use curriculum module:
	// PUT /api/v1/curriculum/items/reorder

	// Note: Progress routes removed - use progress module:
	// GET/PATCH /api/v1/progress/items/:curriculum_item_id
	// GET /api/v1/progress/courses/:course_id
}
