package learner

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
// @Summary Register as learner
// @Description Register a new learner account
// @Tags Learner
// @Accept json
// @Produce json
// @Param request body CreateLearnerRequest true "Learner details"
// @Success 201 {object} LearnerResponse
// @Failure 400 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /learners/register [post]
func (h *Handler) Register(c *gin.Context) {
	var req CreateLearnerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	learner, err := h.service.Create(&req)
	if err != nil {
		if err == ErrEmailAlreadyExists {
			response.Error(c, http.StatusConflict, "Email already exists")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, learner)
}

// GetMyProfile godoc
// @Summary Get my learner profile
// @Description Get current learner's profile
// @Tags Learner
// @Produce json
// @Success 200 {object} LearnerResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /learners/me [get]
func (h *Handler) GetMyProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	learner, err := h.service.GetByUserID(userID.(uuid.UUID))
	if err != nil {
		if err == ErrLearnerNotFound {
			response.Error(c, http.StatusNotFound, "Learner profile not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, learner)
}

// UpdateMyProfile godoc
// @Summary Update my learner profile
// @Description Update current learner's profile
// @Tags Learner
// @Accept json
// @Produce json
// @Param request body UpdateLearnerRequest true "Update details"
// @Success 200 {object} LearnerResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /learners/me [put]
func (h *Handler) UpdateMyProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req UpdateLearnerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	// Get learner by user ID first
	learner, err := h.service.GetByUserID(userID.(uuid.UUID))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Learner profile not found")
		return
	}

	updatedLearner, err := h.service.Update(learner.ID, &req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, updatedLearner)
}

// GetMyStats godoc
// @Summary Get my learning stats
// @Description Get current learner's learning statistics
// @Tags Learner
// @Produce json
// @Success 200 {object} LearnerStatsResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /learners/me/stats [get]
func (h *Handler) GetMyStats(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	learner, err := h.service.GetByUserID(userID.(uuid.UUID))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Learner profile not found")
		return
	}

	stats, err := h.service.GetStats(learner.ID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, stats)
}

// GetByID godoc
// @Summary Get learner by ID
// @Description Get learner public profile by ID
// @Tags Learner
// @Produce json
// @Param id path string true "Learner ID"
// @Success 200 {object} LearnerPublicResponse
// @Failure 404 {object} response.Response
// @Router /learners/{id} [get]
func (h *Handler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid learner ID")
		return
	}

	learner, err := h.service.GetByID(id)
	if err != nil {
		if err == ErrLearnerNotFound {
			response.Error(c, http.StatusNotFound, "Learner not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, learner)
}

// Admin handlers

// GetAll godoc
// @Summary Get all learners (Admin)
// @Description Get list of all learners
// @Tags Learner
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} PaginatedLearnersResponse
// @Security BearerAuth
// @Router /admin/learners [get]
func (h *Handler) GetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	learners, err := h.service.GetAll(page, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, learners)
}

// Create godoc
// @Summary Create learner (Admin)
// @Description Create a new learner account
// @Tags Learner
// @Accept json
// @Produce json
// @Param request body CreateLearnerRequest true "Learner details"
// @Success 201 {object} LearnerResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /admin/learners [post]
func (h *Handler) Create(c *gin.Context) {
	var req CreateLearnerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	learner, err := h.service.Create(&req)
	if err != nil {
		if err == ErrEmailAlreadyExists {
			response.Error(c, http.StatusConflict, "Email already exists")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, learner)
}

// Update godoc
// @Summary Update learner (Admin)
// @Description Update learner details
// @Tags Learner
// @Accept json
// @Produce json
// @Param id path string true "Learner ID"
// @Param request body UpdateLearnerRequest true "Update details"
// @Success 200 {object} LearnerResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /admin/learners/{id} [put]
func (h *Handler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid learner ID")
		return
	}

	var req UpdateLearnerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	learner, err := h.service.Update(id, &req)
	if err != nil {
		if err == ErrLearnerNotFound {
			response.Error(c, http.StatusNotFound, "Learner not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, learner)
}

// UpdateStats godoc
// @Summary Update learner stats (Admin)
// @Description Update learner learning statistics
// @Tags Learner
// @Accept json
// @Produce json
// @Param id path string true "Learner ID"
// @Param request body UpdateLearnerStatsRequest true "Stats details"
// @Success 200 {object} LearnerResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /admin/learners/{id}/stats [patch]
func (h *Handler) UpdateStats(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid learner ID")
		return
	}

	var req UpdateLearnerStatsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	learner, err := h.service.UpdateStats(id, &req)
	if err != nil {
		if err == ErrLearnerNotFound {
			response.Error(c, http.StatusNotFound, "Learner not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, learner)
}

// Delete godoc
// @Summary Delete learner (Admin)
// @Description Delete a learner
// @Tags Learner
// @Produce json
// @Param id path string true "Learner ID"
// @Success 200 {object} MessageResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /admin/learners/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid learner ID")
		return
	}

	if err := h.service.Delete(id); err != nil {
		if err == ErrLearnerNotFound {
			response.Error(c, http.StatusNotFound, "Learner not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, MessageResponse{Message: "Learner deleted successfully"})
}
