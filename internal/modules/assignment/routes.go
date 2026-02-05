package assignment

import (
	"education_platform_gin/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.RouterGroup) {
	handler := NewHandler()

	// Assignment routes
	assignments := r.Group("/assignments")
	{
		// Public routes
		assignments.GET("/:id", handler.GetByID)

		// Protected routes
		protected := assignments.Group("")
		protected.Use(middleware.AuthMiddleware())
		{
			// Instructor only
			protected.POST("", middleware.RoleRequired("instructor"), handler.Create)
			protected.PUT("/:id", middleware.RoleRequired("instructor"), handler.Update)
			protected.DELETE("/:id", middleware.RoleRequired("instructor"), handler.Delete)
			protected.GET("/:id/submissions", middleware.RoleRequired("instructor", "admin", "superadmin"), handler.GetSubmissionsByAssignment)

			// Learner only
			protected.POST("/:id/submit", middleware.RoleRequired("learner"), handler.Submit)
		}
	}

	// Course assignments route
	r.GET("/courses/:id/assignments", handler.GetByCourse)

	// Note: Submission routes (GET /submissions/:id, GET /submissions/my-submissions, PATCH /submissions/:id/grade)
	// are registered by the submission module to avoid duplicate route registration.
}
