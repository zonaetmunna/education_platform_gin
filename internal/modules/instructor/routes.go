package instructor

import (
	"education_platform_gin/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.RouterGroup) {
	handler := NewHandler()

	// Public routes
	instructors := r.Group("/instructors")
	{
		instructors.POST("/register", handler.Register)
		instructors.GET("", handler.GetAllPublic)
		instructors.GET("/:id", handler.GetByID)
	}

	// Protected routes (for instructor)
	protected := r.Group("/instructors")
	protected.Use(middleware.AuthMiddleware(), middleware.RoleRequired("instructor"))
	{
		protected.GET("/me", handler.GetMyProfile)
		protected.PUT("/me", handler.UpdateMyProfile)
	}
}

func RegisterAdminRoutes(r *gin.RouterGroup) {
	handler := NewHandler()

	// Admin routes for instructor management
	admin := r.Group("/instructors")
	admin.Use(middleware.AuthMiddleware(), middleware.RoleRequired("admin", "superadmin"))
	{
		admin.GET("", handler.GetAll)
		admin.POST("", handler.Create)
		admin.GET("/:id", handler.GetByID)
		admin.PUT("/:id", handler.Update)
		admin.DELETE("/:id", handler.Delete)
		admin.PATCH("/:id/verify", handler.Verify)
	}
}
