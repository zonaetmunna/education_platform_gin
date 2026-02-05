package admin

import (
	"education_platform_gin/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.RouterGroup) {
	handler := NewHandler()

	admin := r.Group("/admin")
	admin.Use(middleware.AuthMiddleware())

	// Admin profile (for logged in admin)
	admin.GET("/me", middleware.RoleRequired("admin", "superadmin"), handler.GetMyAdminProfile)
	admin.PUT("/me", middleware.RoleRequired("admin", "superadmin"), handler.UpdateMyAdminProfile)

	// Admin management (Super Admin only)
	admins := admin.Group("/admins")
	admins.Use(middleware.RoleRequired("superadmin"))
	{
		admins.POST("", handler.CreateAdmin)
		admins.GET("", handler.GetAllAdmins)
		admins.GET("/:id", handler.GetAdmin)
		admins.PUT("/:id", handler.UpdateAdmin)
		admins.DELETE("/:id", handler.DeleteAdmin)
	}

	// Super Admin management (Super Admin only)
	superAdmins := admin.Group("/super-admins")
	superAdmins.Use(middleware.RoleRequired("superadmin"))
	{
		superAdmins.POST("", handler.CreateSuperAdmin)
		superAdmins.GET("/:id", handler.GetSuperAdmin)
		superAdmins.PUT("/:id", handler.UpdateSuperAdmin)
		superAdmins.DELETE("/:id", handler.DeleteSuperAdmin)
	}
}
