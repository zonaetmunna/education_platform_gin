package section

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

// CreateSection godoc
// @Summary Create a new section
// @Description Create a new section in a course (Instructor only)
// @Tags Section
// @Accept json
// @Produce json
// @Param request body CreateSectionRequest true "Section details"
// @Success 201 {object} SectionResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /sections [post]
func (h *Handler) CreateSection(c *gin.Context) {
	var req CreateSectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	section, err := h.service.CreateSection(&req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, section)
}

// GetSection godoc
// @Summary Get section by ID
// @Description Get section details by ID
// @Tags Section
// @Produce json
// @Param id path string true "Section ID"
// @Success 200 {object} SectionResponse
// @Failure 404 {object} response.Response
// @Router /sections/{id} [get]
func (h *Handler) GetSection(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid section ID")
		return
	}

	section, err := h.service.GetSectionByID(id)
	if err != nil {
		if err == ErrSectionNotFound {
			response.Error(c, http.StatusNotFound, "Section not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, section)
}

// GetSectionsByCourse godoc
// @Summary Get sections by course
// @Description Get all sections for a course
// @Tags Section
// @Produce json
// @Param id path string true "Course ID"
// @Success 200 {array} SectionResponse
// @Router /courses/{id}/sections [get]
func (h *Handler) GetSectionsByCourse(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid course ID")
		return
	}

	sections, err := h.service.GetSectionsByCourse(courseID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, sections)
}

// UpdateSection godoc
// @Summary Update section
// @Description Update section details (Instructor only)
// @Tags Section
// @Accept json
// @Produce json
// @Param id path string true "Section ID"
// @Param request body UpdateSectionRequest true "Update details"
// @Success 200 {object} SectionResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /sections/{id} [put]
func (h *Handler) UpdateSection(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid section ID")
		return
	}

	var req UpdateSectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	section, err := h.service.UpdateSection(id, &req)
	if err != nil {
		if err == ErrSectionNotFound {
			response.Error(c, http.StatusNotFound, "Section not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, section)
}

// DeleteSection godoc
// @Summary Delete section
// @Description Delete a section (Instructor only)
// @Tags Section
// @Produce json
// @Param id path string true "Section ID"
// @Success 200 {object} MessageResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /sections/{id} [delete]
func (h *Handler) DeleteSection(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid section ID")
		return
	}

	if err := h.service.DeleteSection(id); err != nil {
		if err == ErrSectionNotFound {
			response.Error(c, http.StatusNotFound, "Section not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, MessageResponse{Message: "Section deleted successfully"})
}

// Note: Reorder endpoint removed - use curriculum module for reordering curriculum items
