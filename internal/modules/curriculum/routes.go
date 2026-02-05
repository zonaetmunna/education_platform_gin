package curriculum

import (
	"education_platform_gin/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.RouterGroup) {
	handler := NewHandler()

	curriculum := r.Group("/curriculum")
	{
		// Public routes - Get curriculum
		curriculum.GET("/courses/:course_id", handler.GetCurriculum)
		curriculum.GET("/items/:id", handler.GetItem)

		// Protected routes (Instructor only)
		protected := curriculum.Group("/items")
		protected.Use(middleware.AuthMiddleware(), middleware.RoleRequired("instructor"))
		{
			protected.POST("", handler.AddItem)
			protected.PUT("/:id", handler.UpdateItem)
			protected.DELETE("/:id", handler.DeleteItem)
			protected.PUT("/reorder", handler.ReorderItems)
		}
	}
}
