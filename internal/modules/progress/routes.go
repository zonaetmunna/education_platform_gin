package progress

import (
	"education_platform_gin/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.RouterGroup) {
	handler := NewHandler()

	progress := r.Group("/progress")
	progress.Use(middleware.AuthMiddleware(), middleware.RoleRequired("learner"))
	{
		// Item progress
		progress.GET("/items/:curriculum_item_id", handler.GetItemProgress)
		progress.PATCH("/items/:curriculum_item_id", handler.UpdateItemProgress)

		// My progress
		progress.GET("/my-progress", handler.GetMyProgress)

		// Course progress
		progress.GET("/courses/:course_id", handler.GetCourseProgress)
		progress.POST("/courses/:course_id/recalculate", handler.RecalculateCourseProgress)
	}
}
