package curriculum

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

// AddCurriculumItem godoc
// @Summary Add curriculum item
// @Description Add a section/lesson/assignment/quiz to course curriculum
// @Tags Curriculum
// @Accept json
// @Produce json
// @Param request body AddCurriculumItemRequest true "Curriculum item details"
// @Success 201 {object} CurriculumItemResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /curriculum/items [post]
func (h *Handler) AddItem(c *gin.Context) {
	var req AddCurriculumItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	item, err := h.service.AddItem(&req)
	if err != nil {
		if err == ErrItemAlreadyExists {
			response.Error(c, http.StatusConflict, "Item already exists in curriculum")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, item)
}

// GetCurriculumItem godoc
// @Summary Get curriculum item
// @Description Get curriculum item by ID
// @Tags Curriculum
// @Produce json
// @Param id path string true "Curriculum Item ID"
// @Success 200 {object} CurriculumItemResponse
// @Failure 404 {object} response.Response
// @Router /curriculum/items/{id} [get]
func (h *Handler) GetItem(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid curriculum item ID")
		return
	}

	item, err := h.service.GetItemByID(id)
	if err != nil {
		if err == ErrCurriculumItemNotFound {
			response.Error(c, http.StatusNotFound, "Curriculum item not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, item)
}

// GetCurriculum godoc
// @Summary Get course curriculum
// @Description Get full course curriculum with all items (hierarchical structure)
// @Tags Curriculum
// @Produce json
// @Param course_id path string true "Course ID"
// @Success 200 {object} FullCurriculumResponse
// @Failure 404 {object} response.Response
// @Router /curriculum/courses/{course_id} [get]
func (h *Handler) GetCurriculum(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("course_id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid course ID")
		return
	}

	curriculum, err := h.service.GetCurriculum(courseID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, curriculum)
}

// UpdateCurriculumItem godoc
// @Summary Update curriculum item
// @Description Update curriculum item details
// @Tags Curriculum
// @Accept json
// @Produce json
// @Param id path string true "Curriculum Item ID"
// @Param request body UpdateCurriculumItemRequest true "Update details"
// @Success 200 {object} CurriculumItemResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /curriculum/items/{id} [put]
func (h *Handler) UpdateItem(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid curriculum item ID")
		return
	}

	var req UpdateCurriculumItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	item, err := h.service.UpdateItem(id, &req)
	if err != nil {
		if err == ErrCurriculumItemNotFound {
			response.Error(c, http.StatusNotFound, "Curriculum item not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, item)
}

// DeleteCurriculumItem godoc
// @Summary Delete curriculum item
// @Description Remove item from curriculum
// @Tags Curriculum
// @Produce json
// @Param id path string true "Curriculum Item ID"
// @Success 200 {object} MessageResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /curriculum/items/{id} [delete]
func (h *Handler) DeleteItem(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid curriculum item ID")
		return
	}

	if err := h.service.DeleteItem(id); err != nil {
		if err == ErrCurriculumItemNotFound {
			response.Error(c, http.StatusNotFound, "Curriculum item not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, MessageResponse{Message: "Curriculum item deleted successfully"})
}

// ReorderCurriculumItems godoc
// @Summary Reorder curriculum items
// @Description Reorder curriculum items
// @Tags Curriculum
// @Accept json
// @Produce json
// @Param request body ReorderCurriculumItemsRequest true "Item positions"
// @Success 200 {object} MessageResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /curriculum/items/reorder [put]
func (h *Handler) ReorderItems(c *gin.Context) {
	var req ReorderCurriculumItemsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	if err := h.service.ReorderItems(&req); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, MessageResponse{Message: "Curriculum items reordered successfully"})
}
