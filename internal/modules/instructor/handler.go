package instructor

import (
	"net/http"
	"strconv"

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

// Register godoc
// @Summary Register as instructor
// @Description Register a new instructor account
// @Tags Instructor
// @Accept json
// @Produce json
// @Param request body CreateInstructorRequest true "Instructor details"
// @Success 201 {object} InstructorResponse
// @Failure 400 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /instructors/register [post]
func (h *Handler) Register(c *gin.Context) {
	var req CreateInstructorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	instructor, err := h.service.Create(&req)
	if err != nil {
		if err == ErrEmailAlreadyExists {
			response.Error(c, http.StatusConflict, "Email already exists")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, instructor)
}

// GetMyProfile godoc
// @Summary Get my instructor profile
// @Description Get current instructor's profile
// @Tags Instructor
// @Produce json
// @Success 200 {object} InstructorResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /instructors/me [get]
func (h *Handler) GetMyProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	instructor, err := h.service.GetByUserID(userID.(uuid.UUID))
	if err != nil {
		if err == ErrInstructorNotFound {
			response.Error(c, http.StatusNotFound, "Instructor profile not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, instructor)
}

// UpdateMyProfile godoc
// @Summary Update my instructor profile
// @Description Update current instructor's profile
// @Tags Instructor
// @Accept json
// @Produce json
// @Param request body UpdateInstructorRequest true "Update details"
// @Success 200 {object} InstructorResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /instructors/me [put]
func (h *Handler) UpdateMyProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req UpdateInstructorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	// Get instructor by user ID first
	instructor, err := h.service.GetByUserID(userID.(uuid.UUID))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Instructor profile not found")
		return
	}

	updatedInstructor, err := h.service.Update(instructor.ID, &req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, updatedInstructor)
}

// GetAllPublic godoc
// @Summary Get all verified instructors
// @Description Get list of all verified instructors (public)
// @Tags Instructor
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} PaginatedInstructorsResponse
// @Router /instructors [get]
func (h *Handler) GetAllPublic(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	instructors, err := h.service.GetAllPublic(page, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, instructors)
}

// GetByID godoc
// @Summary Get instructor by ID
// @Description Get instructor public profile by ID
// @Tags Instructor
// @Produce json
// @Param id path string true "Instructor ID"
// @Success 200 {object} InstructorPublicResponse
// @Failure 404 {object} response.Response
// @Router /instructors/{id} [get]
func (h *Handler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid instructor ID")
		return
	}

	instructor, err := h.service.GetByID(id)
	if err != nil {
		if err == ErrInstructorNotFound {
			response.Error(c, http.StatusNotFound, "Instructor not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, instructor)
}

// Admin handlers

// GetAll godoc
// @Summary Get all instructors (Admin)
// @Description Get list of all instructors including unverified
// @Tags Instructor
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} PaginatedInstructorsResponse
// @Security BearerAuth
// @Router /admin/instructors [get]
func (h *Handler) GetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	instructors, err := h.service.GetAll(page, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, instructors)
}

// Create godoc
// @Summary Create instructor (Admin)
// @Description Create a new instructor account
// @Tags Instructor
// @Accept json
// @Produce json
// @Param request body CreateInstructorRequest true "Instructor details"
// @Success 201 {object} InstructorResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /admin/instructors [post]
func (h *Handler) Create(c *gin.Context) {
	var req CreateInstructorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	instructor, err := h.service.Create(&req)
	if err != nil {
		if err == ErrEmailAlreadyExists {
			response.Error(c, http.StatusConflict, "Email already exists")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, instructor)
}

// Update godoc
// @Summary Update instructor (Admin)
// @Description Update instructor details
// @Tags Instructor
// @Accept json
// @Produce json
// @Param id path string true "Instructor ID"
// @Param request body UpdateInstructorRequest true "Update details"
// @Success 200 {object} InstructorResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /admin/instructors/{id} [put]
func (h *Handler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid instructor ID")
		return
	}

	var req UpdateInstructorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	instructor, err := h.service.Update(id, &req)
	if err != nil {
		if err == ErrInstructorNotFound {
			response.Error(c, http.StatusNotFound, "Instructor not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, instructor)
}

// Delete godoc
// @Summary Delete instructor (Admin)
// @Description Delete an instructor
// @Tags Instructor
// @Produce json
// @Param id path string true "Instructor ID"
// @Success 200 {object} MessageResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /admin/instructors/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid instructor ID")
		return
	}

	if err := h.service.Delete(id); err != nil {
		if err == ErrInstructorNotFound {
			response.Error(c, http.StatusNotFound, "Instructor not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, MessageResponse{Message: "Instructor deleted successfully"})
}

// Verify godoc
// @Summary Verify instructor (Admin)
// @Description Verify or unverify an instructor
// @Tags Instructor
// @Accept json
// @Produce json
// @Param id path string true "Instructor ID"
// @Param request body VerifyInstructorRequest true "Verification status"
// @Success 200 {object} InstructorResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /admin/instructors/{id}/verify [patch]
func (h *Handler) Verify(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid instructor ID")
		return
	}

	var req VerifyInstructorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	instructor, err := h.service.Verify(id, req.IsVerified)
	if err != nil {
		if err == ErrInstructorNotFound {
			response.Error(c, http.StatusNotFound, "Instructor not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, instructor)
}
