package lesson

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

// CreateLesson godoc
// @Summary Create a new lesson
// @Description Create a new lesson in a section (Instructor only)
// @Tags Lesson
// @Accept json
// @Produce json
// @Param request body CreateLessonRequest true "Lesson details"
// @Success 201 {object} LessonResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /lessons [post]
func (h *Handler) CreateLesson(c *gin.Context) {
	var req CreateLessonRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	lesson, err := h.service.CreateLesson(&req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, lesson)
}

// GetLesson godoc
// @Summary Get lesson by ID
// @Description Get lesson details by ID
// @Tags Lesson
// @Produce json
// @Param id path string true "Lesson ID"
// @Success 200 {object} LessonResponse
// @Failure 404 {object} response.Response
// @Router /lessons/{id} [get]
func (h *Handler) GetLesson(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid lesson ID")
		return
	}

	lesson, err := h.service.GetLessonByID(id)
	if err != nil {
		if err == ErrLessonNotFound {
			response.Error(c, http.StatusNotFound, "Lesson not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, lesson)
}

// GetLessonsBySection godoc
// @Summary Get lessons by section
// @Description Get all lessons for a section
// @Tags Lesson
// @Produce json
// @Param id path string true "Section ID"
// @Success 200 {array} LessonResponse
// @Router /sections/{id}/lessons [get]
func (h *Handler) GetLessonsBySection(c *gin.Context) {
	sectionID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid section ID")
		return
	}

	lessons, err := h.service.GetLessonsBySection(sectionID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, lessons)
}

// GetLessonsByCourse godoc
// @Summary Get lessons by course
// @Description Get all lessons for a course
// @Tags Lesson
// @Produce json
// @Param id path string true "Course ID"
// @Success 200 {array} LessonResponse
// @Router /courses/{id}/lessons [get]
func (h *Handler) GetLessonsByCourse(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid course ID")
		return
	}

	lessons, err := h.service.GetLessonsByCourse(courseID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, lessons)
}

// UpdateLesson godoc
// @Summary Update lesson
// @Description Update lesson details (Instructor only)
// @Tags Lesson
// @Accept json
// @Produce json
// @Param id path string true "Lesson ID"
// @Param request body UpdateLessonRequest true "Update details"
// @Success 200 {object} LessonResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /lessons/{id} [put]
func (h *Handler) UpdateLesson(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid lesson ID")
		return
	}

	var req UpdateLessonRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	lesson, err := h.service.UpdateLesson(id, &req)
	if err != nil {
		if err == ErrLessonNotFound {
			response.Error(c, http.StatusNotFound, "Lesson not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, lesson)
}

// DeleteLesson godoc
// @Summary Delete lesson
// @Description Delete a lesson (Instructor only)
// @Tags Lesson
// @Produce json
// @Param id path string true "Lesson ID"
// @Success 200 {object} MessageResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /lessons/{id} [delete]
func (h *Handler) DeleteLesson(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid lesson ID")
		return
	}

	if err := h.service.DeleteLesson(id); err != nil {
		if err == ErrLessonNotFound {
			response.Error(c, http.StatusNotFound, "Lesson not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, MessageResponse{Message: "Lesson deleted successfully"})
}

// Note: Reorder endpoint removed - use curriculum module for reordering curriculum items
// Note: Lesson progress endpoints removed
// Use progress module endpoints instead:
// - GET/PATCH /api/v1/progress/items/:curriculum_item_id
// - GET /api/v1/progress/courses/:course_id
