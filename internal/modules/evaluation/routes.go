package evaluation

import (
	"education_platform_gin/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.RouterGroup) {
	handler := NewHandler()

	evaluation := r.Group("/evaluation")
	evaluation.Use(middleware.AuthMiddleware())
	{
		// Rubric Criteria (Instructor only)
		criteria := evaluation.Group("/criteria")
		criteria.Use(middleware.RoleRequired("instructor"))
		{
			criteria.POST("", handler.CreateCriteria)
			criteria.GET("/:id", handler.GetCriteria)
			criteria.PUT("/:id", handler.UpdateCriteria)
			criteria.DELETE("/:id", handler.DeleteCriteria)
		}

		// Submission Evaluations (Instructor only)
		evaluations := evaluation.Group("/evaluations")
		evaluations.Use(middleware.RoleRequired("instructor"))
		{
			evaluations.POST("", handler.CreateEvaluation)
		}

		// Peer Reviews (Learner)
		peerReviews := evaluation.Group("/peer-reviews")
		{
			peerReviews.POST("", middleware.RoleRequired("learner"), handler.CreatePeerReview)
			peerReviews.GET("/my-reviews", middleware.RoleRequired("learner"), handler.GetMyPeerReviews)
			peerReviews.PUT("/:id", middleware.RoleRequired("learner"), handler.UpdatePeerReview)
			peerReviews.DELETE("/:id", middleware.RoleRequired("learner"), handler.DeletePeerReview)
		}
	}

	// Assignment-specific evaluation routes (use :id to match assignment module)
	assignments := r.Group("/assignments")
	assignments.Use(middleware.AuthMiddleware())
	{
		assignments.GET("/:id/criteria", handler.GetCriteriaByAssignment)
	}

	// Submission-specific evaluation routes (use :id to match submission module)
	submissions := r.Group("/submissions")
	submissions.Use(middleware.AuthMiddleware())
	{
		submissions.GET("/:id/evaluations", handler.GetEvaluationsBySubmission)
		submissions.GET("/:id/peer-reviews", handler.GetPeerReviewsBySubmission)
	}
}
