package question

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

// CreateQuestion godoc
// @Summary Create question
// @Description Create a new question for a quiz
// @Tags Question
// @Accept json
// @Produce json
// @Param request body CreateQuestionRequest true "Question details"
// @Success 201 {object} QuestionResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /questions [post]
func (h *Handler) CreateQuestion(c *gin.Context) {
	var req CreateQuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	question, err := h.service.CreateQuestion(&req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, question)
}

// GetQuestion godoc
// @Summary Get question by ID
// @Description Get question details by ID
// @Tags Question
// @Produce json
// @Param id path string true "Question ID"
// @Success 200 {object} QuestionResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /questions/{id} [get]
func (h *Handler) GetQuestion(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid question ID")
		return
	}

	question, err := h.service.GetQuestionByID(id)
	if err != nil {
		if err == ErrQuestionNotFound {
			response.Error(c, http.StatusNotFound, "Question not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, question)
}

// GetQuestionsByQuiz godoc
// @Summary Get questions by quiz
// @Description Get all questions for a quiz
// @Tags Question
// @Produce json
// @Param id path string true "Quiz ID"
// @Success 200 {array} QuestionResponse
// @Security BearerAuth
// @Router /quizzes/{id}/questions [get]
func (h *Handler) GetQuestionsByQuiz(c *gin.Context) {
	quizID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid quiz ID")
		return
	}

	questions, err := h.service.GetQuestionsByQuiz(quizID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, questions)
}

// UpdateQuestion godoc
// @Summary Update question
// @Description Update question details
// @Tags Question
// @Accept json
// @Produce json
// @Param id path string true "Question ID"
// @Param request body UpdateQuestionRequest true "Update details"
// @Success 200 {object} QuestionResponse
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /questions/{id} [put]
func (h *Handler) UpdateQuestion(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid question ID")
		return
	}

	var req UpdateQuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	question, err := h.service.UpdateQuestion(id, &req)
	if err != nil {
		if err == ErrQuestionNotFound {
			response.Error(c, http.StatusNotFound, "Question not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, question)
}

// DeleteQuestion godoc
// @Summary Delete question
// @Description Delete a question
// @Tags Question
// @Produce json
// @Param id path string true "Question ID"
// @Success 200 {object} MessageResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /questions/{id} [delete]
func (h *Handler) DeleteQuestion(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid question ID")
		return
	}

	if err := h.service.DeleteQuestion(id); err != nil {
		if err == ErrQuestionNotFound {
			response.Error(c, http.StatusNotFound, "Question not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, MessageResponse{Message: "Question deleted successfully"})
}

// BulkCreateQuestions godoc
// @Summary Bulk create questions
// @Description Create multiple questions for a quiz at once
// @Tags Question
// @Accept json
// @Produce json
// @Param request body BulkCreateQuestionsRequest true "Questions details"
// @Success 201 {array} QuestionResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /questions/bulk [post]
func (h *Handler) BulkCreateQuestions(c *gin.Context) {
	var req BulkCreateQuestionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	questions, err := h.service.BulkCreateQuestions(&req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, questions)
}

// ReorderQuestions godoc
// @Summary Reorder questions
// @Description Reorder questions in a quiz (Instructor only)
// @Tags Question
// @Accept json
// @Produce json
// @Param request body ReorderQuestionsRequest true "Question positions"
// @Success 200 {object} MessageResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /questions/reorder [put]
func (h *Handler) ReorderQuestions(c *gin.Context) {
	var req ReorderQuestionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	if err := h.service.ReorderQuestions(&req); err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, MessageResponse{Message: "Questions reordered successfully"})
}
