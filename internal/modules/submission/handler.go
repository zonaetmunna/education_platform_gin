package submission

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

// SubmitAssignment godoc
// @Summary Submit assignment
// @Description Submit an assignment (Learner only)
// @Tags Submission
// @Accept json
// @Produce json
// @Param request body SubmitAssignmentRequest true "Submission details"
// @Success 201 {object} SubmissionResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /submissions [post]
func (h *Handler) SubmitAssignment(c *gin.Context) {
	learnerID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req SubmitAssignmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	submission, err := h.service.SubmitAssignment(learnerID.(uuid.UUID), &req)
	if err != nil {
		if err == ErrMaxAttemptsReached {
			response.Error(c, http.StatusBadRequest, "Maximum attempts reached")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, submission)
}

// GetSubmission godoc
// @Summary Get submission by ID
// @Description Get submission details
// @Tags Submission
// @Produce json
// @Param id path string true "Submission ID"
// @Success 200 {object} SubmissionResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /submissions/{id} [get]
func (h *Handler) GetSubmission(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid submission ID")
		return
	}

	submission, err := h.service.GetSubmissionByID(id)
	if err != nil {
		if err == ErrSubmissionNotFound {
			response.Error(c, http.StatusNotFound, "Submission not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, submission)
}

// GetSubmissionsByAssignment - Route registered by assignment module (GET /assignments/{id}/submissions)
func (h *Handler) GetSubmissionsByAssignment(c *gin.Context) {
	assignmentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid assignment ID")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	submissions, err := h.service.GetSubmissionsByAssignment(assignmentID, page, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, submissions)
}

// GetMySubmissions godoc
// @Summary Get my submissions
// @Description Get current learner's submissions
// @Tags Submission
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} PaginatedSubmissionsResponse
// @Security BearerAuth
// @Router /submissions/my-submissions [get]
func (h *Handler) GetMySubmissions(c *gin.Context) {
	learnerID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	submissions, err := h.service.GetSubmissionsByLearner(learnerID.(uuid.UUID), page, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, submissions)
}

// GetMySubmissionsForAssignment godoc
// @Summary Get my submissions for an assignment
// @Description Get current learner's submissions for a specific assignment
// @Tags Submission
// @Produce json
// @Param id path string true "Assignment ID"
// @Success 200 {array} SubmissionResponse
// @Security BearerAuth
// @Router /assignments/{id}/my-submissions [get]
func (h *Handler) GetMySubmissionsForAssignment(c *gin.Context) {
	learnerID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	assignmentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid assignment ID")
		return
	}

	submissions, err := h.service.GetMySubmissions(assignmentID, learnerID.(uuid.UUID))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, submissions)
}

// UpdateSubmission godoc
// @Summary Update submission
// @Description Update submission details (Learner only, before grading)
// @Tags Submission
// @Accept json
// @Produce json
// @Param id path string true "Submission ID"
// @Param request body UpdateSubmissionRequest true "Update details"
// @Success 200 {object} SubmissionResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /submissions/{id} [put]
func (h *Handler) UpdateSubmission(c *gin.Context) {
	learnerID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid submission ID")
		return
	}

	var req UpdateSubmissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	submission, err := h.service.UpdateSubmission(id, learnerID.(uuid.UUID), &req)
	if err != nil {
		if err == ErrSubmissionNotFound {
			response.Error(c, http.StatusNotFound, "Submission not found")
			return
		}
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, http.StatusOK, submission)
}

// GradeSubmission godoc
// @Summary Grade submission
// @Description Grade a submission (Instructor/Admin only)
// @Tags Submission
// @Accept json
// @Produce json
// @Param id path string true "Submission ID"
// @Param request body GradeSubmissionRequest true "Grade details"
// @Success 200 {object} SubmissionResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /submissions/{id}/grade [patch]
func (h *Handler) GradeSubmission(c *gin.Context) {
	graderID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid submission ID")
		return
	}

	var req GradeSubmissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	submission, err := h.service.GradeSubmission(id, graderID.(uuid.UUID), &req)
	if err != nil {
		if err == ErrSubmissionNotFound {
			response.Error(c, http.StatusNotFound, "Submission not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, submission)
}

// DeleteSubmission godoc
// @Summary Delete submission
// @Description Delete a submission
// @Tags Submission
// @Produce json
// @Param id path string true "Submission ID"
// @Success 200 {object} MessageResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /submissions/{id} [delete]
func (h *Handler) DeleteSubmission(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid submission ID")
		return
	}

	if err := h.service.DeleteSubmission(id); err != nil {
		if err == ErrSubmissionNotFound {
			response.Error(c, http.StatusNotFound, "Submission not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, MessageResponse{Message: "Submission deleted successfully"})
}
