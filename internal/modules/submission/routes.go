package submission

import (
	"education_platform_gin/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.RouterGroup) {
	handler := NewHandler()

	submissions := r.Group("/submissions")
	submissions.Use(middleware.AuthMiddleware())
	{
		// Learner routes
		submissions.POST("", middleware.RoleRequired("learner"), handler.SubmitAssignment)
		submissions.GET("/my-submissions", middleware.RoleRequired("learner"), handler.GetMySubmissions)
		submissions.PUT("/:id", middleware.RoleRequired("learner"), handler.UpdateSubmission)

		// View submission (any authenticated user)
		submissions.GET("/:id", handler.GetSubmission)

		// Grade submission (Instructor/Admin)
		submissions.PATCH("/:id/grade",
			middleware.RoleRequired("instructor", "admin", "superadmin"),
			handler.GradeSubmission)

		// Delete submission (Admin only)
		submissions.DELETE("/:id",
			middleware.RoleRequired("admin", "superadmin"),
			handler.DeleteSubmission)
	}

	// Assignment-specific submission routes (use :id to match assignment module's param naming)
	// Note: GET /assignments/:id/submissions is registered by assignment module
	assignments := r.Group("/assignments")
	assignments.Use(middleware.AuthMiddleware())
	{
		// Get my submissions for assignment (Learner only)
		assignments.GET("/:id/my-submissions",
			middleware.RoleRequired("learner"),
			handler.GetMySubmissionsForAssignment)
	}
}
