package evaluation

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

// Rubric Criteria Handlers

// CreateCriteria godoc
// @Summary Create rubric criteria
// @Description Create evaluation criteria for an assignment
// @Tags Evaluation
// @Accept json
// @Produce json
// @Param request body CreateRubricCriteriaRequest true "Criteria details"
// @Success 201 {object} RubricCriteriaResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /evaluation/criteria [post]
func (h *Handler) CreateCriteria(c *gin.Context) {
	var req CreateRubricCriteriaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	criteria, err := h.service.CreateCriteria(&req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, criteria)
}

// GetCriteria godoc
// @Summary Get criteria by ID
// @Description Get criteria details by ID
// @Tags Evaluation
// @Produce json
// @Param id path string true "Criteria ID"
// @Success 200 {object} RubricCriteriaResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /evaluation/criteria/{id} [get]
func (h *Handler) GetCriteria(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid criteria ID")
		return
	}

	criteria, err := h.service.GetCriteriaByID(id)
	if err != nil {
		if err == ErrCriteriaNotFound {
			response.Error(c, http.StatusNotFound, "Criteria not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, criteria)
}

// GetCriteriaByAssignment godoc
// @Summary Get criteria by assignment
// @Description Get all criteria for an assignment
// @Tags Evaluation
// @Produce json
// @Param id path string true "Assignment ID"
// @Success 200 {array} RubricCriteriaResponse
// @Security BearerAuth
// @Router /assignments/{id}/criteria [get]
func (h *Handler) GetCriteriaByAssignment(c *gin.Context) {
	assignmentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid assignment ID")
		return
	}

	criteria, err := h.service.GetCriteriaByAssignment(assignmentID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, criteria)
}

// UpdateCriteria godoc
// @Summary Update criteria
// @Description Update criteria details
// @Tags Evaluation
// @Accept json
// @Produce json
// @Param id path string true "Criteria ID"
// @Param request body UpdateRubricCriteriaRequest true "Update details"
// @Success 200 {object} RubricCriteriaResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /evaluation/criteria/{id} [put]
func (h *Handler) UpdateCriteria(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid criteria ID")
		return
	}

	var req UpdateRubricCriteriaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	criteria, err := h.service.UpdateCriteria(id, &req)
	if err != nil {
		if err == ErrCriteriaNotFound {
			response.Error(c, http.StatusNotFound, "Criteria not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, criteria)
}

// DeleteCriteria godoc
// @Summary Delete criteria
// @Description Delete evaluation criteria
// @Tags Evaluation
// @Produce json
// @Param id path string true "Criteria ID"
// @Success 200 {object} MessageResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /evaluation/criteria/{id} [delete]
func (h *Handler) DeleteCriteria(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid criteria ID")
		return
	}

	if err := h.service.DeleteCriteria(id); err != nil {
		if err == ErrCriteriaNotFound {
			response.Error(c, http.StatusNotFound, "Criteria not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, MessageResponse{Message: "Criteria deleted successfully"})
}

// Submission Evaluation Handlers

// CreateEvaluation godoc
// @Summary Create submission evaluation
// @Description Evaluate a submission based on criteria
// @Tags Evaluation
// @Accept json
// @Produce json
// @Param request body CreateSubmissionEvaluationRequest true "Evaluation details"
// @Success 201 {object} SubmissionEvaluationResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /evaluation/evaluations [post]
func (h *Handler) CreateEvaluation(c *gin.Context) {
	evaluatorID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req CreateSubmissionEvaluationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	evaluation, err := h.service.CreateEvaluation(evaluatorID.(uuid.UUID), &req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, evaluation)
}

// GetEvaluationsBySubmission godoc
// @Summary Get evaluations by submission
// @Description Get detailed evaluations for a submission
// @Tags Evaluation
// @Produce json
// @Param id path string true "Submission ID"
// @Success 200 {array} DetailedEvaluationResponse
// @Security BearerAuth
// @Router /submissions/{id}/evaluations [get]
func (h *Handler) GetEvaluationsBySubmission(c *gin.Context) {
	submissionID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid submission ID")
		return
	}

	evaluations, err := h.service.GetEvaluationsBySubmission(submissionID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, evaluations)
}

// Peer Review Handlers

// CreatePeerReview godoc
// @Summary Create peer review
// @Description Submit a peer review for a submission
// @Tags Evaluation
// @Accept json
// @Produce json
// @Param request body CreatePeerReviewRequest true "Review details"
// @Success 201 {object} PeerReviewResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /evaluation/peer-reviews [post]
func (h *Handler) CreatePeerReview(c *gin.Context) {
	reviewerID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req CreatePeerReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	review, err := h.service.CreatePeerReview(reviewerID.(uuid.UUID), &req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, review)
}

// GetPeerReviewsBySubmission godoc
// @Summary Get peer reviews by submission
// @Description Get all peer reviews for a submission with summary
// @Tags Evaluation
// @Produce json
// @Param id path string true "Submission ID"
// @Success 200 {object} PeerReviewSummaryResponse
// @Security BearerAuth
// @Router /submissions/{id}/peer-reviews [get]
func (h *Handler) GetPeerReviewsBySubmission(c *gin.Context) {
	submissionID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid submission ID")
		return
	}

	summary, err := h.service.GetPeerReviewsBySubmission(submissionID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, summary)
}

// GetMyPeerReviews godoc
// @Summary Get my peer reviews
// @Description Get all peer reviews submitted by current user
// @Tags Evaluation
// @Produce json
// @Success 200 {array} PeerReviewResponse
// @Security BearerAuth
// @Router /evaluation/peer-reviews/my-reviews [get]
func (h *Handler) GetMyPeerReviews(c *gin.Context) {
	reviewerID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	reviews, err := h.service.GetMyPeerReviews(reviewerID.(uuid.UUID))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, reviews)
}

// UpdatePeerReview godoc
// @Summary Update peer review
// @Description Update peer review details
// @Tags Evaluation
// @Accept json
// @Produce json
// @Param id path string true "Review ID"
// @Param request body UpdatePeerReviewRequest true "Update details"
// @Success 200 {object} PeerReviewResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /evaluation/peer-reviews/{id} [put]
func (h *Handler) UpdatePeerReview(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid review ID")
		return
	}

	var req UpdatePeerReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	review, err := h.service.UpdatePeerReview(id, &req)
	if err != nil {
		if err == ErrReviewNotFound {
			response.Error(c, http.StatusNotFound, "Peer review not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, review)
}

// DeletePeerReview godoc
// @Summary Delete peer review
// @Description Delete a peer review
// @Tags Evaluation
// @Produce json
// @Param id path string true "Review ID"
// @Success 200 {object} MessageResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /evaluation/peer-reviews/{id} [delete]
func (h *Handler) DeletePeerReview(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid review ID")
		return
	}

	if err := h.service.DeletePeerReview(id); err != nil {
		if err == ErrReviewNotFound {
			response.Error(c, http.StatusNotFound, "Peer review not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, MessageResponse{Message: "Peer review deleted successfully"})
}
