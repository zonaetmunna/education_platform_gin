package assignment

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

// CreateAssignment godoc
// @Summary Create assignment
// @Description Create a new assignment (Instructor only)
// @Tags Assignment
// @Accept json
// @Produce json
// @Param request body CreateAssignmentRequest true "Assignment details"
// @Success 201 {object} AssignmentResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /assignments [post]
func (h *Handler) Create(c *gin.Context) {
	var req CreateAssignmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	assignment, err := h.service.Create(&req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, assignment)
}

// GetAssignment godoc
// @Summary Get assignment by ID
// @Description Get assignment details
// @Tags Assignment
// @Produce json
// @Param id path string true "Assignment ID"
// @Success 200 {object} AssignmentResponse
// @Failure 404 {object} response.Response
// @Router /assignments/{id} [get]
func (h *Handler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid assignment ID")
		return
	}

	assignment, err := h.service.GetByID(id)
	if err != nil {
		if err == ErrAssignmentNotFound {
			response.Error(c, http.StatusNotFound, "Assignment not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, assignment)
}

// GetCourseAssignments godoc
// @Summary Get course assignments
// @Description Get all assignments for a course
// @Tags Assignment
// @Produce json
// @Param id path string true "Course ID"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} PaginatedAssignmentsResponse
// @Router /courses/{id}/assignments [get]
func (h *Handler) GetByCourse(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid course ID")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	assignments, err := h.service.GetByCourse(courseID, page, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, assignments)
}

// UpdateAssignment godoc
// @Summary Update assignment
// @Description Update assignment details (Instructor only)
// @Tags Assignment
// @Accept json
// @Produce json
// @Param id path string true "Assignment ID"
// @Param request body UpdateAssignmentRequest true "Update details"
// @Success 200 {object} AssignmentResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /assignments/{id} [put]
func (h *Handler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid assignment ID")
		return
	}

	var req UpdateAssignmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	assignment, err := h.service.Update(id, &req)
	if err != nil {
		if err == ErrAssignmentNotFound {
			response.Error(c, http.StatusNotFound, "Assignment not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, assignment)
}

// DeleteAssignment godoc
// @Summary Delete assignment
// @Description Delete an assignment (Instructor only)
// @Tags Assignment
// @Produce json
// @Param id path string true "Assignment ID"
// @Success 200 {object} MessageResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /assignments/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid assignment ID")
		return
	}

	if err := h.service.Delete(id); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, MessageResponse{Message: "Assignment deleted successfully"})
}

// SubmitAssignment godoc
// @Summary Submit assignment
// @Description Submit assignment (Learner only)
// @Tags Assignment
// @Accept json
// @Produce json
// @Param id path string true "Assignment ID"
// @Param request body SubmitAssignmentRequest true "Submission details"
// @Success 201 {object} SubmissionResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /assignments/{id}/submit [post]
func (h *Handler) Submit(c *gin.Context) {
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

	var req SubmitAssignmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	submission, err := h.service.Submit(assignmentID, learnerID.(uuid.UUID), &req)
	if err != nil {
		if err == ErrAssignmentNotFound {
			response.Error(c, http.StatusNotFound, "Assignment not found")
			return
		}
		if err == ErrMaxAttemptsReached {
			response.Error(c, http.StatusBadRequest, "Maximum attempts reached")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, submission)
}

// GetSubmission, GetMySubmissions, Grade handlers moved to submission module (canonical routes)

// GetAssignmentSubmissions godoc
// @Summary Get assignment submissions
// @Description Get all submissions for an assignment (Instructor only)
// @Tags Assignment
// @Produce json
// @Param id path string true "Assignment ID"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} PaginatedSubmissionsResponse
// @Security BearerAuth
// @Router /assignments/{id}/submissions [get]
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
