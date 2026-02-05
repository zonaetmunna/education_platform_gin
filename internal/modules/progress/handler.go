package progress

import (
	"net/http"

	"education_platform_gin/internal/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	service Service
}

func NewHandler() *Handler {
	return &Handler{service: NewService()}
}

// UpdateItemProgress godoc
// @Summary Update curriculum item progress
// @Description Update learner's progress on a curriculum item
// @Tags Progress
// @Accept json
// @Produce json
// @Param curriculum_item_id path string true "Curriculum Item ID"
// @Param request body UpdateItemProgressRequest true "Progress details"
// @Success 200 {object} ItemProgressResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /progress/items/{curriculum_item_id} [patch]
func (h *Handler) UpdateItemProgress(c *gin.Context) {
	learnerID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	curriculumItemID, err := uuid.Parse(c.Param("curriculum_item_id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid curriculum item ID")
		return
	}

	var req UpdateItemProgressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	progress, err := h.service.UpdateItemProgress(curriculumItemID, learnerID.(uuid.UUID), &req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, progress)
}

// GetItemProgress godoc
// @Summary Get curriculum item progress
// @Description Get learner's progress on a curriculum item
// @Tags Progress
// @Produce json
// @Param curriculum_item_id path string true "Curriculum Item ID"
// @Success 200 {object} ItemProgressResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /progress/items/{curriculum_item_id} [get]
func (h *Handler) GetItemProgress(c *gin.Context) {
	learnerID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	curriculumItemID, err := uuid.Parse(c.Param("curriculum_item_id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid curriculum item ID")
		return
	}

	progress, err := h.service.GetItemProgress(curriculumItemID, learnerID.(uuid.UUID))
	if err != nil {
		if err == ErrProgressNotFound {
			// Return empty progress
			response.Success(c, http.StatusOK, ItemProgressResponse{
				CurriculumItemID: curriculumItemID,
				LearnerID:        learnerID.(uuid.UUID),
			})
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, progress)
}

// GetMyProgress godoc
// @Summary Get my progress
// @Description Get all progress for current learner
// @Tags Progress
// @Produce json
// @Success 200 {array} ItemProgressResponse
// @Security BearerAuth
// @Router /progress/my-progress [get]
func (h *Handler) GetMyProgress(c *gin.Context) {
	learnerID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	progress, err := h.service.GetMyProgress(learnerID.(uuid.UUID))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, progress)
}

// GetCourseProgress godoc
// @Summary Get course progress
// @Description Get learner's overall progress on a course with all items
// @Tags Progress
// @Produce json
// @Param course_id path string true "Course ID"
// @Success 200 {object} DetailedCourseProgressResponse
// @Security BearerAuth
// @Router /progress/courses/{course_id} [get]
func (h *Handler) GetCourseProgress(c *gin.Context) {
	learnerID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	courseID, err := uuid.Parse(c.Param("course_id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid course ID")
		return
	}

	progress, err := h.service.GetCourseProgress(courseID, learnerID.(uuid.UUID))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, progress)
}

// RecalculateCourseProgress godoc
// @Summary Recalculate course progress
// @Description Recalculate and update course progress based on all item progress
// @Tags Progress
// @Produce json
// @Param course_id path string true "Course ID"
// @Success 200 {object} CourseProgressResponse
// @Security BearerAuth
// @Router /progress/courses/{course_id}/recalculate [post]
func (h *Handler) RecalculateCourseProgress(c *gin.Context) {
	learnerID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	courseID, err := uuid.Parse(c.Param("course_id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid course ID")
		return
	}

	progress, err := h.service.RecalculateCourseProgress(courseID, learnerID.(uuid.UUID))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, progress)
}
