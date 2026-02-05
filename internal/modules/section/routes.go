package section

import (
	"education_platform_gin/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.RouterGroup) {
	handler := NewHandler()

	sections := r.Group("/sections")
	{
		// Public routes
		sections.GET("/:id", handler.GetSection)

		// Protected routes (Instructor only)
		protected := sections.Group("")
		protected.Use(middleware.AuthMiddleware(), middleware.RoleRequired("instructor"))
		{
			protected.POST("", handler.CreateSection)
			protected.PUT("/:id", handler.UpdateSection)
			protected.DELETE("/:id", handler.DeleteSection)
		}
	}

	// Course sections route
	r.GET("/courses/:id/sections", handler.GetSectionsByCourse)

	// Note: Reorder routes removed - use curriculum module:
	// PUT /api/v1/curriculum/items/reorder
}
