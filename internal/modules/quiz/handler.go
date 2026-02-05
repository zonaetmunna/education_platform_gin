package quiz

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

// Quiz Handlers

// CreateQuiz godoc
// @Summary Create quiz
// @Description Create a new quiz for a course
// @Tags Quiz
// @Accept json
// @Produce json
// @Param request body CreateQuizRequest true "Quiz details"
// @Success 201 {object} QuizResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /quizzes [post]
func (h *Handler) CreateQuiz(c *gin.Context) {
	var req CreateQuizRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	quiz, err := h.service.CreateQuiz(&req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, quiz)
}

// GetQuiz godoc
// @Summary Get quiz by ID
// @Description Get quiz details by ID
// @Tags Quiz
// @Produce json
// @Param id path string true "Quiz ID"
// @Success 200 {object} QuizResponse
// @Failure 404 {object} response.Response
// @Router /quizzes/{id} [get]
func (h *Handler) GetQuiz(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid quiz ID")
		return
	}

	quiz, err := h.service.GetQuizByID(id)
	if err != nil {
		if err == ErrQuizNotFound {
			response.Error(c, http.StatusNotFound, "Quiz not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, quiz)
}

// GetQuizWithQuestions godoc
// @Summary Get quiz with questions
// @Description Get quiz details with all questions
// @Tags Quiz
// @Produce json
// @Param id path string true "Quiz ID"
// @Success 200 {object} QuizResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /quizzes/{id}/full [get]
func (h *Handler) GetQuizWithQuestions(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid quiz ID")
		return
	}

	quiz, err := h.service.GetQuizWithQuestions(id)
	if err != nil {
		if err == ErrQuizNotFound {
			response.Error(c, http.StatusNotFound, "Quiz not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, quiz)
}

// GetQuizzesByCourse godoc
// @Summary Get quizzes by course
// @Description Get all quizzes for a course
// @Tags Quiz
// @Produce json
// @Param id path string true "Course ID"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} PaginatedQuizzesResponse
// @Router /courses/{id}/quizzes [get]
func (h *Handler) GetQuizzesByCourse(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid course ID")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	quizzes, err := h.service.GetQuizzesByCourse(courseID, page, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, quizzes)
}

// UpdateQuiz godoc
// @Summary Update quiz
// @Description Update quiz details
// @Tags Quiz
// @Accept json
// @Produce json
// @Param id path string true "Quiz ID"
// @Param request body UpdateQuizRequest true "Update details"
// @Success 200 {object} QuizResponse
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /quizzes/{id} [put]
func (h *Handler) UpdateQuiz(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid quiz ID")
		return
	}

	var req UpdateQuizRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	quiz, err := h.service.UpdateQuiz(id, &req)
	if err != nil {
		if err == ErrQuizNotFound {
			response.Error(c, http.StatusNotFound, "Quiz not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, quiz)
}

// DeleteQuiz godoc
// @Summary Delete quiz
// @Description Delete a quiz
// @Tags Quiz
// @Produce json
// @Param id path string true "Quiz ID"
// @Success 200 {object} MessageResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /quizzes/{id} [delete]
func (h *Handler) DeleteQuiz(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid quiz ID")
		return
	}

	if err := h.service.DeleteQuiz(id); err != nil {
		if err == ErrQuizNotFound {
			response.Error(c, http.StatusNotFound, "Quiz not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, MessageResponse{Message: "Quiz deleted successfully"})
}

// PublishQuiz godoc
// @Summary Publish/Unpublish quiz
// @Description Publish or unpublish a quiz
// @Tags Quiz
// @Accept json
// @Produce json
// @Param id path string true "Quiz ID"
// @Param request body PublishQuizRequest true "Publish status"
// @Success 200 {object} QuizResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /quizzes/{id}/publish [patch]
func (h *Handler) PublishQuiz(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid quiz ID")
		return
	}

	var req PublishQuizRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	quiz, err := h.service.PublishQuiz(id, req.IsPublished)
	if err != nil {
		if err == ErrQuizNotFound {
			response.Error(c, http.StatusNotFound, "Quiz not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, quiz)
}

// Question HTTP handlers moved to question module. Quiz service still uses CreateQuestion, GetQuestionByID,
// GetQuestionsByQuiz, UpdateQuestion, DeleteQuestion internally for GetQuizWithQuestions and SubmitAttempt.

// Quiz Attempt Handlers

// StartAttempt godoc
// @Summary Start quiz attempt
// @Description Start a new quiz attempt
// @Tags Quiz Attempt
// @Accept json
// @Produce json
// @Param request body StartQuizAttemptRequest true "Quiz ID"
// @Success 201 {object} QuizAttemptResponse
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /quiz-attempts/start [post]
func (h *Handler) StartAttempt(c *gin.Context) {
	learnerID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req StartQuizAttemptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	attempt, err := h.service.StartAttempt(learnerID.(uuid.UUID), &req)
	if err != nil {
		switch err {
		case ErrQuizNotFound:
			response.Error(c, http.StatusNotFound, "Quiz not found")
		case ErrQuizNotPublished:
			response.Error(c, http.StatusBadRequest, "Quiz is not published")
		case ErrMaxAttemptsReached:
			response.Error(c, http.StatusBadRequest, "Maximum attempts reached")
		default:
			response.Error(c, http.StatusInternalServerError, err.Error())
		}
		return
	}

	response.Success(c, http.StatusCreated, attempt)
}

// SubmitAttempt godoc
// @Summary Submit quiz attempt
// @Description Submit answers and complete quiz attempt
// @Tags Quiz Attempt
// @Accept json
// @Produce json
// @Param id path string true "Attempt ID"
// @Param request body SubmitQuizAnswersRequest true "Answers"
// @Success 200 {object} QuizResultResponse
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /quiz-attempts/{id}/submit [post]
func (h *Handler) SubmitAttempt(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid attempt ID")
		return
	}

	var req SubmitQuizAnswersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	result, err := h.service.SubmitAttempt(id, &req)
	if err != nil {
		switch err {
		case ErrAttemptNotFound:
			response.Error(c, http.StatusNotFound, "Attempt not found")
		case ErrAttemptAlreadyDone:
			response.Error(c, http.StatusBadRequest, "Attempt already completed")
		case ErrQuizNotFound:
			response.Error(c, http.StatusNotFound, "Quiz not found")
		default:
			response.Error(c, http.StatusInternalServerError, err.Error())
		}
		return
	}

	response.Success(c, http.StatusOK, result)
}

// GetAttempt godoc
// @Summary Get quiz attempt by ID
// @Description Get quiz attempt details
// @Tags Quiz Attempt
// @Produce json
// @Param id path string true "Attempt ID"
// @Success 200 {object} QuizAttemptResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /quiz-attempts/{id} [get]
func (h *Handler) GetAttempt(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid attempt ID")
		return
	}

	attempt, err := h.service.GetAttemptByID(id)
	if err != nil {
		if err == ErrAttemptNotFound {
			response.Error(c, http.StatusNotFound, "Attempt not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, attempt)
}

// GetAttemptsByQuiz godoc
// @Summary Get attempts by quiz
// @Description Get all attempts for a quiz (instructor view)
// @Tags Quiz Attempt
// @Produce json
// @Param id path string true "Quiz ID"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} PaginatedAttemptsResponse
// @Security BearerAuth
// @Router /quizzes/{id}/attempts [get]
func (h *Handler) GetAttemptsByQuiz(c *gin.Context) {
	quizID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid quiz ID")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	attempts, err := h.service.GetAttemptsByQuiz(quizID, page, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, attempts)
}

// GetMyAttempts godoc
// @Summary Get my quiz attempts
// @Description Get current learner's attempts for a quiz
// @Tags Quiz Attempt
// @Produce json
// @Param id path string true "Quiz ID"
// @Success 200 {array} QuizAttemptResponse
// @Security BearerAuth
// @Router /quizzes/{id}/my-attempts [get]
func (h *Handler) GetMyAttempts(c *gin.Context) {
	learnerID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	quizID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid quiz ID")
		return
	}

	attempts, err := h.service.GetMyAttempts(learnerID.(uuid.UUID), quizID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, attempts)
}

// GetMyAllAttempts godoc
// @Summary Get all my quiz attempts
// @Description Get all quiz attempts for the current learner
// @Tags Quiz Attempt
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} PaginatedAttemptsResponse
// @Security BearerAuth
// @Router /quiz-attempts/my-attempts [get]
func (h *Handler) GetMyAllAttempts(c *gin.Context) {
	learnerID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	attempts, err := h.service.GetAttemptsByLearner(learnerID.(uuid.UUID), page, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, attempts)
}
