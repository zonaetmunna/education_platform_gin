package quiz

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockService is a mock implementation of the Service interface
type MockService struct {
	mock.Mock
}

func (m *MockService) CreateQuiz(req *CreateQuizRequest) (*QuizResponse, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*QuizResponse), args.Error(1)
}

func (m *MockService) GetQuizByID(id uuid.UUID) (*QuizResponse, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*QuizResponse), args.Error(1)
}

func (m *MockService) GetQuizWithQuestions(id uuid.UUID) (*QuizResponse, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*QuizResponse), args.Error(1)
}

func (m *MockService) GetQuizzesByCourse(courseID uuid.UUID, page, limit int) (*PaginatedQuizzesResponse, error) {
	args := m.Called(courseID, page, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*PaginatedQuizzesResponse), args.Error(1)
}

func (m *MockService) UpdateQuiz(id uuid.UUID, req *UpdateQuizRequest) (*QuizResponse, error) {
	args := m.Called(id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*QuizResponse), args.Error(1)
}

func (m *MockService) DeleteQuiz(id uuid.UUID) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockService) PublishQuiz(id uuid.UUID, publish bool) (*QuizResponse, error) {
	args := m.Called(id, publish)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*QuizResponse), args.Error(1)
}

func (m *MockService) CreateQuestion(req *CreateQuestionRequest) (*QuestionResponse, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*QuestionResponse), args.Error(1)
}

func (m *MockService) GetQuestionByID(id uuid.UUID) (*QuestionResponse, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*QuestionResponse), args.Error(1)
}

func (m *MockService) GetQuestionsByQuiz(quizID uuid.UUID) ([]QuestionResponse, error) {
	args := m.Called(quizID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]QuestionResponse), args.Error(1)
}

func (m *MockService) UpdateQuestion(id uuid.UUID, req *UpdateQuestionRequest) (*QuestionResponse, error) {
	args := m.Called(id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*QuestionResponse), args.Error(1)
}

func (m *MockService) DeleteQuestion(id uuid.UUID) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockService) StartAttempt(learnerID uuid.UUID, req *StartQuizAttemptRequest) (*QuizAttemptResponse, error) {
	args := m.Called(learnerID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*QuizAttemptResponse), args.Error(1)
}

func (m *MockService) SubmitAttempt(attemptID uuid.UUID, req *SubmitQuizAnswersRequest) (*QuizResultResponse, error) {
	args := m.Called(attemptID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*QuizResultResponse), args.Error(1)
}

func (m *MockService) GetAttemptByID(id uuid.UUID) (*QuizAttemptResponse, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*QuizAttemptResponse), args.Error(1)
}

func (m *MockService) GetAttemptsByQuiz(quizID uuid.UUID, page, limit int) (*PaginatedAttemptsResponse, error) {
	args := m.Called(quizID, page, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*PaginatedAttemptsResponse), args.Error(1)
}

func (m *MockService) GetAttemptsByLearner(learnerID uuid.UUID, page, limit int) (*PaginatedAttemptsResponse, error) {
	args := m.Called(learnerID, page, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*PaginatedAttemptsResponse), args.Error(1)
}

func (m *MockService) GetMyAttempts(learnerID, quizID uuid.UUID) ([]QuizAttemptResponse, error) {
	args := m.Called(learnerID, quizID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]QuizAttemptResponse), args.Error(1)
}

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

// TestCreateQuiz tests the CreateQuiz handler
func TestCreateQuiz(t *testing.T) {
	router := setupTestRouter()
	mockService := new(MockService)
	handler := &Handler{service: mockService}

	router.POST("/quizzes", handler.CreateQuiz)

	t.Run("Success", func(t *testing.T) {
		courseID := uuid.New()
		request := CreateQuizRequest{
			CourseID:     courseID,
			Title:        "Test Quiz",
			Description:  "Test Description",
			MaxAttempts:  3,
			PassingScore: 70,
		}

		expectedResponse := &QuizResponse{
			ID:           uuid.New(),
			CourseID:     courseID,
			Title:        "Test Quiz",
			Description:  "Test Description",
			MaxAttempts:  3,
			PassingScore: 70,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}

		mockService.On("CreateQuiz", &request).Return(expectedResponse, nil)

		body, _ := json.Marshal(request)
		req, _ := http.NewRequest(http.MethodPost, "/quizzes", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		mockService.AssertExpectations(t)
	})

	t.Run("ValidationError", func(t *testing.T) {
		request := CreateQuizRequest{
			Title: "Te", // Too short
		}

		body, _ := json.Marshal(request)
		req, _ := http.NewRequest(http.MethodPost, "/quizzes", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

// TestGetQuiz tests the GetQuiz handler
func TestGetQuiz(t *testing.T) {
	router := setupTestRouter()
	mockService := new(MockService)
	handler := &Handler{service: mockService}

	router.GET("/quizzes/:id", handler.GetQuiz)

	t.Run("Success", func(t *testing.T) {
		quizID := uuid.New()
		expectedResponse := &QuizResponse{
			ID:          quizID,
			Title:       "Test Quiz",
			Description: "Test Description",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		mockService.On("GetQuizByID", quizID).Return(expectedResponse, nil)

		req, _ := http.NewRequest(http.MethodGet, "/quizzes/"+quizID.String(), nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		mockService.AssertExpectations(t)
	})

	t.Run("NotFound", func(t *testing.T) {
		quizID := uuid.New()
		mockService.On("GetQuizByID", quizID).Return(nil, ErrQuizNotFound)

		req, _ := http.NewRequest(http.MethodGet, "/quizzes/"+quizID.String(), nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		mockService.AssertExpectations(t)
	})

	t.Run("InvalidID", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/quizzes/invalid-uuid", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

// TestUpdateQuiz tests the UpdateQuiz handler
func TestUpdateQuiz(t *testing.T) {
	router := setupTestRouter()
	mockService := new(MockService)
	handler := &Handler{service: mockService}

	router.PUT("/quizzes/:id", handler.UpdateQuiz)

	t.Run("Success", func(t *testing.T) {
		quizID := uuid.New()
		newTitle := "Updated Title"
		request := UpdateQuizRequest{
			Title: &newTitle,
		}

		expectedResponse := &QuizResponse{
			ID:        quizID,
			Title:     "Updated Title",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		mockService.On("UpdateQuiz", quizID, &request).Return(expectedResponse, nil)

		body, _ := json.Marshal(request)
		req, _ := http.NewRequest(http.MethodPut, "/quizzes/"+quizID.String(), bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		mockService.AssertExpectations(t)
	})

	t.Run("NotFound", func(t *testing.T) {
		quizID := uuid.New()
		newTitle := "Updated Title"
		request := UpdateQuizRequest{
			Title: &newTitle,
		}

		mockService.On("UpdateQuiz", quizID, &request).Return(nil, ErrQuizNotFound)

		body, _ := json.Marshal(request)
		req, _ := http.NewRequest(http.MethodPut, "/quizzes/"+quizID.String(), bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		mockService.AssertExpectations(t)
	})
}

// TestDeleteQuiz tests the DeleteQuiz handler
func TestDeleteQuiz(t *testing.T) {
	router := setupTestRouter()
	mockService := new(MockService)
	handler := &Handler{service: mockService}

	router.DELETE("/quizzes/:id", handler.DeleteQuiz)

	t.Run("Success", func(t *testing.T) {
		quizID := uuid.New()
		mockService.On("DeleteQuiz", quizID).Return(nil)

		req, _ := http.NewRequest(http.MethodDelete, "/quizzes/"+quizID.String(), nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		mockService.AssertExpectations(t)
	})

	t.Run("NotFound", func(t *testing.T) {
		quizID := uuid.New()
		mockService.On("DeleteQuiz", quizID).Return(ErrQuizNotFound)

		req, _ := http.NewRequest(http.MethodDelete, "/quizzes/"+quizID.String(), nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		mockService.AssertExpectations(t)
	})
}

// TestCreateQuestion removed - question handlers are in question module

// TestStartAttempt tests the StartAttempt handler
func TestStartAttempt(t *testing.T) {
	router := setupTestRouter()
	mockService := new(MockService)
	handler := &Handler{service: mockService}

	router.POST("/quiz-attempts/start", func(c *gin.Context) {
		// Simulate auth middleware setting user_id
		c.Set("user_id", uuid.New())
		handler.StartAttempt(c)
	})

	t.Run("Success", func(t *testing.T) {
		quizID := uuid.New()
		learnerID := uuid.New()
		request := StartQuizAttemptRequest{
			QuizID: quizID,
		}

		expectedResponse := &QuizAttemptResponse{
			ID:            uuid.New(),
			QuizID:        quizID,
			LearnerID:     learnerID,
			AttemptNumber: 1,
			StartedAt:     time.Now(),
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		}

		mockService.On("StartAttempt", mock.AnythingOfType("uuid.UUID"), &request).Return(expectedResponse, nil)

		body, _ := json.Marshal(request)
		req, _ := http.NewRequest(http.MethodPost, "/quiz-attempts/start", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		mockService.AssertExpectations(t)
	})

	t.Run("QuizNotPublished", func(t *testing.T) {
		quizID := uuid.New()
		request := StartQuizAttemptRequest{
			QuizID: quizID,
		}

		mockService.On("StartAttempt", mock.AnythingOfType("uuid.UUID"), &request).Return(nil, ErrQuizNotPublished)

		body, _ := json.Marshal(request)
		req, _ := http.NewRequest(http.MethodPost, "/quiz-attempts/start", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		mockService.AssertExpectations(t)
	})

	t.Run("MaxAttemptsReached", func(t *testing.T) {
		quizID := uuid.New()
		request := StartQuizAttemptRequest{
			QuizID: quizID,
		}

		mockService.On("StartAttempt", mock.AnythingOfType("uuid.UUID"), &request).Return(nil, ErrMaxAttemptsReached)

		body, _ := json.Marshal(request)
		req, _ := http.NewRequest(http.MethodPost, "/quiz-attempts/start", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		mockService.AssertExpectations(t)
	})
}
