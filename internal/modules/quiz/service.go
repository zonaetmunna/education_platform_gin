package quiz

import (
	"encoding/json"
	"errors"
	"math"
	"time"

	"github.com/google/uuid"
)

var (
	ErrQuizNotFound        = errors.New("quiz not found")
	ErrQuestionNotFound    = errors.New("question not found")
	ErrAttemptNotFound     = errors.New("attempt not found")
	ErrMaxAttemptsReached  = errors.New("maximum attempts reached")
	ErrAttemptAlreadyDone  = errors.New("attempt already completed")
	ErrQuizNotPublished    = errors.New("quiz is not published")
)

type Service interface {
	// Quiz
	CreateQuiz(req *CreateQuizRequest) (*QuizResponse, error)
	GetQuizByID(id uuid.UUID) (*QuizResponse, error)
	GetQuizWithQuestions(id uuid.UUID) (*QuizResponse, error)
	GetQuizzesByCourse(courseID uuid.UUID, page, limit int) (*PaginatedQuizzesResponse, error)
	UpdateQuiz(id uuid.UUID, req *UpdateQuizRequest) (*QuizResponse, error)
	DeleteQuiz(id uuid.UUID) error
	PublishQuiz(id uuid.UUID, publish bool) (*QuizResponse, error)

	// Question
	CreateQuestion(req *CreateQuestionRequest) (*QuestionResponse, error)
	GetQuestionByID(id uuid.UUID) (*QuestionResponse, error)
	GetQuestionsByQuiz(quizID uuid.UUID) ([]QuestionResponse, error)
	UpdateQuestion(id uuid.UUID, req *UpdateQuestionRequest) (*QuestionResponse, error)
	DeleteQuestion(id uuid.UUID) error

	// Quiz Attempt
	StartAttempt(learnerID uuid.UUID, req *StartQuizAttemptRequest) (*QuizAttemptResponse, error)
	SubmitAttempt(attemptID uuid.UUID, req *SubmitQuizAnswersRequest) (*QuizResultResponse, error)
	GetAttemptByID(id uuid.UUID) (*QuizAttemptResponse, error)
	GetAttemptsByQuiz(quizID uuid.UUID, page, limit int) (*PaginatedAttemptsResponse, error)
	GetAttemptsByLearner(learnerID uuid.UUID, page, limit int) (*PaginatedAttemptsResponse, error)
	GetMyAttempts(learnerID, quizID uuid.UUID) ([]QuizAttemptResponse, error)
}

type service struct {
	repo Repository
}

func NewService() Service {
	return &service{repo: NewRepository()}
}

// Quiz methods

func (s *service) CreateQuiz(req *CreateQuizRequest) (*QuizResponse, error) {
	quiz := &Quiz{
		CourseID:         req.CourseID,
		SectionID:        req.SectionID,
		LessonID:         req.LessonID,
		Title:            req.Title,
		Description:      req.Description,
		Instructions:     req.Instructions,
		TimeLimit:        req.TimeLimit,
		MaxAttempts:      req.MaxAttempts,
		PassingScore:     req.PassingScore,
		ShuffleQuestions: req.ShuffleQuestions,
		ShuffleOptions:   req.ShuffleOptions,
		ShowResults:      req.ShowResults,
		ShowAnswers:      req.ShowAnswers,
		Position:         req.Position,
	}

	if quiz.MaxAttempts == 0 {
		quiz.MaxAttempts = 1
	}
	if quiz.PassingScore == 0 {
		quiz.PassingScore = 60
	}

	if err := s.repo.CreateQuiz(quiz); err != nil {
		return nil, err
	}

	return s.toQuizResponse(quiz), nil
}

func (s *service) GetQuizByID(id uuid.UUID) (*QuizResponse, error) {
	quiz, err := s.repo.GetQuizByID(id)
	if err != nil {
		return nil, ErrQuizNotFound
	}
	return s.toQuizResponse(quiz), nil
}

func (s *service) GetQuizWithQuestions(id uuid.UUID) (*QuizResponse, error) {
	quiz, err := s.repo.GetQuizByID(id)
	if err != nil {
		return nil, ErrQuizNotFound
	}

	questions, err := s.repo.GetQuestionsByQuiz(id)
	if err != nil {
		return nil, err
	}

	resp := s.toQuizResponse(quiz)
	resp.Questions = make([]QuestionResponse, len(questions))
	for i, q := range questions {
		resp.Questions[i] = *s.toQuestionResponse(&q)
	}

	return resp, nil
}

func (s *service) GetQuizzesByCourse(courseID uuid.UUID, page, limit int) (*PaginatedQuizzesResponse, error) {
	quizzes, total, err := s.repo.GetQuizzesByCourse(courseID, page, limit)
	if err != nil {
		return nil, err
	}

	responses := make([]QuizResponse, len(quizzes))
	for i, q := range quizzes {
		responses[i] = *s.toQuizResponse(&q)
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return &PaginatedQuizzesResponse{
		Quizzes:    responses,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (s *service) UpdateQuiz(id uuid.UUID, req *UpdateQuizRequest) (*QuizResponse, error) {
	quiz, err := s.repo.GetQuizByID(id)
	if err != nil {
		return nil, ErrQuizNotFound
	}

	if req.Title != nil {
		quiz.Title = *req.Title
	}
	if req.Description != nil {
		quiz.Description = *req.Description
	}
	if req.Instructions != nil {
		quiz.Instructions = *req.Instructions
	}
	if req.TimeLimit != nil {
		quiz.TimeLimit = *req.TimeLimit
	}
	if req.MaxAttempts != nil {
		quiz.MaxAttempts = *req.MaxAttempts
	}
	if req.PassingScore != nil {
		quiz.PassingScore = *req.PassingScore
	}
	if req.ShuffleQuestions != nil {
		quiz.ShuffleQuestions = *req.ShuffleQuestions
	}
	if req.ShuffleOptions != nil {
		quiz.ShuffleOptions = *req.ShuffleOptions
	}
	if req.ShowResults != nil {
		quiz.ShowResults = *req.ShowResults
	}
	if req.ShowAnswers != nil {
		quiz.ShowAnswers = *req.ShowAnswers
	}
	if req.IsPublished != nil {
		quiz.IsPublished = *req.IsPublished
	}
	if req.Position != nil {
		quiz.Position = *req.Position
	}

	if err := s.repo.UpdateQuiz(quiz); err != nil {
		return nil, err
	}

	return s.toQuizResponse(quiz), nil
}

func (s *service) DeleteQuiz(id uuid.UUID) error {
	_, err := s.repo.GetQuizByID(id)
	if err != nil {
		return ErrQuizNotFound
	}
	return s.repo.DeleteQuiz(id)
}

func (s *service) PublishQuiz(id uuid.UUID, publish bool) (*QuizResponse, error) {
	quiz, err := s.repo.GetQuizByID(id)
	if err != nil {
		return nil, ErrQuizNotFound
	}

	quiz.IsPublished = publish

	if err := s.repo.UpdateQuiz(quiz); err != nil {
		return nil, err
	}

	return s.toQuizResponse(quiz), nil
}

// Question methods

func (s *service) CreateQuestion(req *CreateQuestionRequest) (*QuestionResponse, error) {
	// Verify quiz exists
	quiz, err := s.repo.GetQuizByID(req.QuizID)
	if err != nil {
		return nil, ErrQuizNotFound
	}

	question := &Question{
		QuizID:        req.QuizID,
		Type:          req.Type,
		Question:      req.Question,
		Options:       req.Options,
		CorrectAnswer: req.CorrectAnswer,
		Explanation:   req.Explanation,
		Points:        req.Points,
		Position:      req.Position,
		ImageURL:      req.ImageURL,
	}

	if question.Points == 0 {
		question.Points = 1
	}

	if err := s.repo.CreateQuestion(question); err != nil {
		return nil, err
	}

	// Update quiz stats
	s.updateQuizStats(quiz.ID)

	return s.toQuestionResponse(question), nil
}

func (s *service) GetQuestionByID(id uuid.UUID) (*QuestionResponse, error) {
	question, err := s.repo.GetQuestionByID(id)
	if err != nil {
		return nil, ErrQuestionNotFound
	}
	return s.toQuestionResponse(question), nil
}

func (s *service) GetQuestionsByQuiz(quizID uuid.UUID) ([]QuestionResponse, error) {
	questions, err := s.repo.GetQuestionsByQuiz(quizID)
	if err != nil {
		return nil, err
	}

	responses := make([]QuestionResponse, len(questions))
	for i, q := range questions {
		responses[i] = *s.toQuestionResponse(&q)
	}

	return responses, nil
}

func (s *service) UpdateQuestion(id uuid.UUID, req *UpdateQuestionRequest) (*QuestionResponse, error) {
	question, err := s.repo.GetQuestionByID(id)
	if err != nil {
		return nil, ErrQuestionNotFound
	}

	if req.Type != nil {
		question.Type = *req.Type
	}
	if req.Question != nil {
		question.Question = *req.Question
	}
	if req.Options != nil {
		question.Options = *req.Options
	}
	if req.CorrectAnswer != nil {
		question.CorrectAnswer = *req.CorrectAnswer
	}
	if req.Explanation != nil {
		question.Explanation = *req.Explanation
	}
	if req.Points != nil {
		question.Points = *req.Points
	}
	if req.Position != nil {
		question.Position = *req.Position
	}
	if req.ImageURL != nil {
		question.ImageURL = *req.ImageURL
	}

	if err := s.repo.UpdateQuestion(question); err != nil {
		return nil, err
	}

	// Update quiz stats
	s.updateQuizStats(question.QuizID)

	return s.toQuestionResponse(question), nil
}

func (s *service) DeleteQuestion(id uuid.UUID) error {
	question, err := s.repo.GetQuestionByID(id)
	if err != nil {
		return ErrQuestionNotFound
	}

	quizID := question.QuizID

	if err := s.repo.DeleteQuestion(id); err != nil {
		return err
	}

	// Update quiz stats
	s.updateQuizStats(quizID)

	return nil
}

// Quiz Attempt methods

func (s *service) StartAttempt(learnerID uuid.UUID, req *StartQuizAttemptRequest) (*QuizAttemptResponse, error) {
	quiz, err := s.repo.GetQuizByID(req.QuizID)
	if err != nil {
		return nil, ErrQuizNotFound
	}

	if !quiz.IsPublished {
		return nil, ErrQuizNotPublished
	}

	// Check max attempts
	attemptCount, err := s.repo.CountAttemptsByQuizAndLearner(req.QuizID, learnerID)
	if err != nil {
		return nil, err
	}

	if quiz.MaxAttempts > 0 && int(attemptCount) >= quiz.MaxAttempts {
		return nil, ErrMaxAttemptsReached
	}

	attempt := &QuizAttempt{
		QuizID:        req.QuizID,
		LearnerID:     learnerID,
		AttemptNumber: int(attemptCount) + 1,
		TotalPoints:   quiz.TotalPoints,
		StartedAt:     time.Now(),
	}

	if err := s.repo.CreateAttempt(attempt); err != nil {
		return nil, err
	}

	return s.toAttemptResponse(attempt), nil
}

func (s *service) SubmitAttempt(attemptID uuid.UUID, req *SubmitQuizAnswersRequest) (*QuizResultResponse, error) {
	attempt, err := s.repo.GetAttemptByID(attemptID)
	if err != nil {
		return nil, ErrAttemptNotFound
	}

	if attempt.CompletedAt != nil {
		return nil, ErrAttemptAlreadyDone
	}

	quiz, err := s.repo.GetQuizByID(attempt.QuizID)
	if err != nil {
		return nil, ErrQuizNotFound
	}

	questions, err := s.repo.GetQuestionsByQuiz(attempt.QuizID)
	if err != nil {
		return nil, err
	}

	// Calculate score
	score := s.calculateScore(req.Answers, questions)
	percentage := 0.0
	if attempt.TotalPoints > 0 {
		percentage = float64(score) / float64(attempt.TotalPoints) * 100
	}

	now := time.Now()
	timeSpent := int(now.Sub(attempt.StartedAt).Seconds())

	attempt.Answers = req.Answers
	attempt.Score = score
	attempt.Percentage = percentage
	attempt.IsPassed = percentage >= float64(quiz.PassingScore)
	attempt.CompletedAt = &now
	attempt.TimeSpent = timeSpent

	if err := s.repo.UpdateAttempt(attempt); err != nil {
		return nil, err
	}

	// Build response
	quizResp := s.toQuizResponse(quiz)
	var questionResponses []QuestionResponse
	if quiz.ShowAnswers {
		questionResponses = make([]QuestionResponse, len(questions))
		for i, q := range questions {
			questionResponses[i] = *s.toQuestionResponse(&q)
		}
	}

	return &QuizResultResponse{
		Attempt:   *s.toAttemptResponse(attempt),
		Quiz:      *quizResp,
		Questions: questionResponses,
	}, nil
}

func (s *service) GetAttemptByID(id uuid.UUID) (*QuizAttemptResponse, error) {
	attempt, err := s.repo.GetAttemptByID(id)
	if err != nil {
		return nil, ErrAttemptNotFound
	}
	return s.toAttemptResponse(attempt), nil
}

func (s *service) GetAttemptsByQuiz(quizID uuid.UUID, page, limit int) (*PaginatedAttemptsResponse, error) {
	attempts, total, err := s.repo.GetAttemptsByQuiz(quizID, page, limit)
	if err != nil {
		return nil, err
	}

	responses := make([]QuizAttemptResponse, len(attempts))
	for i, a := range attempts {
		responses[i] = *s.toAttemptResponse(&a)
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return &PaginatedAttemptsResponse{
		Attempts:   responses,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (s *service) GetAttemptsByLearner(learnerID uuid.UUID, page, limit int) (*PaginatedAttemptsResponse, error) {
	attempts, total, err := s.repo.GetAttemptsByLearner(learnerID, page, limit)
	if err != nil {
		return nil, err
	}

	responses := make([]QuizAttemptResponse, len(attempts))
	for i, a := range attempts {
		responses[i] = *s.toAttemptResponse(&a)
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return &PaginatedAttemptsResponse{
		Attempts:   responses,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (s *service) GetMyAttempts(learnerID, quizID uuid.UUID) ([]QuizAttemptResponse, error) {
	attempts, err := s.repo.GetAttemptsByQuizAndLearner(quizID, learnerID)
	if err != nil {
		return nil, err
	}

	responses := make([]QuizAttemptResponse, len(attempts))
	for i, a := range attempts {
		responses[i] = *s.toAttemptResponse(&a)
	}

	return responses, nil
}

// Helper methods

func (s *service) updateQuizStats(quizID uuid.UUID) {
	quiz, err := s.repo.GetQuizByID(quizID)
	if err != nil {
		return
	}

	count, _ := s.repo.CountQuestionsByQuiz(quizID)
	points, _ := s.repo.GetTotalPointsByQuiz(quizID)

	quiz.TotalQuestions = int(count)
	quiz.TotalPoints = points

	s.repo.UpdateQuiz(quiz)
}

func (s *service) calculateScore(answersJSON string, questions []Question) int {
	// Parse answers
	var answers []struct {
		QuestionID string `json:"question_id"`
		Answer     string `json:"answer"`
	}

	if err := json.Unmarshal([]byte(answersJSON), &answers); err != nil {
		return 0
	}

	// Create answer map
	answerMap := make(map[string]string)
	for _, a := range answers {
		answerMap[a.QuestionID] = a.Answer
	}

	// Calculate score
	score := 0
	for _, q := range questions {
		if userAnswer, ok := answerMap[q.ID.String()]; ok {
			if userAnswer == q.CorrectAnswer {
				score += q.Points
			}
		}
	}

	return score
}

func (s *service) toQuizResponse(quiz *Quiz) *QuizResponse {
	return &QuizResponse{
		ID:               quiz.ID,
		CourseID:         quiz.CourseID,
		SectionID:        quiz.SectionID,
		LessonID:         quiz.LessonID,
		Title:            quiz.Title,
		Description:      quiz.Description,
		Instructions:     quiz.Instructions,
		TimeLimit:        quiz.TimeLimit,
		MaxAttempts:      quiz.MaxAttempts,
		PassingScore:     quiz.PassingScore,
		ShuffleQuestions: quiz.ShuffleQuestions,
		ShuffleOptions:   quiz.ShuffleOptions,
		ShowResults:      quiz.ShowResults,
		ShowAnswers:      quiz.ShowAnswers,
		IsPublished:      quiz.IsPublished,
		Position:         quiz.Position,
		TotalQuestions:   quiz.TotalQuestions,
		TotalPoints:      quiz.TotalPoints,
		CreatedAt:        quiz.CreatedAt,
		UpdatedAt:        quiz.UpdatedAt,
	}
}

func (s *service) toQuestionResponse(question *Question) *QuestionResponse {
	return &QuestionResponse{
		ID:            question.ID,
		QuizID:        question.QuizID,
		Type:          question.Type,
		Question:      question.Question,
		Options:       question.Options,
		CorrectAnswer: question.CorrectAnswer,
		Explanation:   question.Explanation,
		Points:        question.Points,
		Position:      question.Position,
		ImageURL:      question.ImageURL,
		CreatedAt:     question.CreatedAt,
		UpdatedAt:     question.UpdatedAt,
	}
}

func (s *service) toAttemptResponse(attempt *QuizAttempt) *QuizAttemptResponse {
	return &QuizAttemptResponse{
		ID:            attempt.ID,
		QuizID:        attempt.QuizID,
		LearnerID:     attempt.LearnerID,
		Score:         attempt.Score,
		TotalPoints:   attempt.TotalPoints,
		Percentage:    attempt.Percentage,
		IsPassed:      attempt.IsPassed,
		AttemptNumber: attempt.AttemptNumber,
		Answers:       attempt.Answers,
		StartedAt:     attempt.StartedAt,
		CompletedAt:   attempt.CompletedAt,
		TimeSpent:     attempt.TimeSpent,
		CreatedAt:     attempt.CreatedAt,
		UpdatedAt:     attempt.UpdatedAt,
	}
}
