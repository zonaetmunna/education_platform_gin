package user

import (
	"education_platform_gin/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.RouterGroup) {
	handler := NewHandler()

	// Public auth routes
	auth := r.Group("/auth")
	{
		auth.POST("/register", handler.Register)
		auth.POST("/login", handler.Login)
		auth.POST("/refresh", handler.RefreshToken)
	}

	// Protected user routes
	users := r.Group("/users")
	users.Use(middleware.AuthMiddleware())
	{
		users.GET("/me", handler.GetProfile)
		users.PUT("/me", handler.UpdateProfile)
		users.PUT("/me/password", handler.ChangePassword)
		users.DELETE("/me", handler.DeactivateAccount)
	}

	// Admin routes
	admin := r.Group("/admin")
	admin.Use(middleware.AuthMiddleware(), middleware.AdminOnly())
	{
		admin.GET("/users", handler.ListUsers)
		admin.GET("/users/:id", handler.GetUser)
		admin.PUT("/users/:id", handler.AdminUpdateUser)
		admin.PUT("/users/:id/role", handler.ChangeRole)
		admin.DELETE("/users/:id", handler.DeleteUser)
		admin.POST("/users/:id/activate", handler.ActivateUser)
	}
}
