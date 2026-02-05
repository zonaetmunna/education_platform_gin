package course

import (
	"education_platform_gin/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.RouterGroup) {
	handler := NewHandler()

	courses := r.Group("/courses")
	{
		// Public routes
		courses.GET("", handler.GetAll)
		courses.GET("/:id", handler.GetByID)
		courses.GET("/slug/:slug", handler.GetBySlug)

		// Protected routes (Instructor)
		protected := courses.Group("")
		protected.Use(middleware.AuthMiddleware())
		{
			// Course management (Instructor only)
			protected.POST("", middleware.RoleRequired("instructor"), handler.Create)
			protected.GET("/my-courses", middleware.RoleRequired("instructor"), handler.GetMyCourses)
			protected.PUT("/:id", middleware.RoleRequired("instructor"), handler.Update)
			protected.PATCH("/:id/status", middleware.RoleRequired("instructor"), handler.UpdateStatus)
			protected.DELETE("/:id", middleware.RoleRequired("instructor"), handler.Delete)
			protected.GET("/:id/enrollments", middleware.RoleRequired("instructor", "admin", "superadmin"), handler.GetCourseEnrollments)

			// Enrollment (Learner)
			protected.POST("/:id/enroll", middleware.RoleRequired("learner"), handler.Enroll)
			protected.DELETE("/:id/unenroll", middleware.RoleRequired("learner"), handler.Unenroll)
			protected.PATCH("/:id/progress", middleware.RoleRequired("learner"), handler.UpdateProgress)
			protected.GET("/:id/check-enrollment", handler.CheckEnrollment)
		}
	}

	// Enrollment routes
	enrollments := r.Group("/enrollments")
	enrollments.Use(middleware.AuthMiddleware())
	{
		enrollments.GET("/my-courses", middleware.RoleRequired("learner"), handler.GetMyEnrollments)
	}
}

func RegisterAdminRoutes(r *gin.RouterGroup) {
	handler := NewHandler()

	// Admin routes for course management
	courses := r.Group("/courses")
	courses.Use(middleware.AuthMiddleware(), middleware.RoleRequired("admin", "superadmin"))
	{
		courses.GET("", handler.GetAllAdmin)
		courses.DELETE("/:id", handler.DeleteAdmin)
	}
}
