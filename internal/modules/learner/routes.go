package learner

import (
	"education_platform_gin/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.RouterGroup) {
	handler := NewHandler()

	// Public routes
	learners := r.Group("/learners")
	{
		learners.POST("/register", handler.Register)
		learners.GET("/:id", handler.GetByID)
	}

	// Protected routes (for learner)
	protected := r.Group("/learners")
	protected.Use(middleware.AuthMiddleware(), middleware.RoleRequired("learner"))
	{
		protected.GET("/me", handler.GetMyProfile)
		protected.PUT("/me", handler.UpdateMyProfile)
		protected.GET("/me/stats", handler.GetMyStats)
	}
}

func RegisterAdminRoutes(r *gin.RouterGroup) {
	handler := NewHandler()

	// Admin routes for learner management
	admin := r.Group("/learners")
	admin.Use(middleware.AuthMiddleware(), middleware.RoleRequired("admin", "superadmin"))
	{
		admin.GET("", handler.GetAll)
		admin.POST("", handler.Create)
		admin.GET("/:id", handler.GetByID)
		admin.PUT("/:id", handler.Update)
		admin.PATCH("/:id/stats", handler.UpdateStats)
		admin.DELETE("/:id", handler.Delete)
	}
}
