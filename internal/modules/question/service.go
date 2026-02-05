package question

import (
	"errors"

	"github.com/google/uuid"
)

var (
	ErrQuestionNotFound = errors.New("question not found")
)

type Service interface {
	CreateQuestion(req *CreateQuestionRequest) (*QuestionResponse, error)
	GetQuestionByID(id uuid.UUID) (*QuestionResponse, error)
	GetQuestionsByQuiz(quizID uuid.UUID) ([]QuestionResponse, error)
	UpdateQuestion(id uuid.UUID, req *UpdateQuestionRequest) (*QuestionResponse, error)
	DeleteQuestion(id uuid.UUID) error
	ReorderQuestions(req *ReorderQuestionsRequest) error
	BulkCreateQuestions(req *BulkCreateQuestionsRequest) ([]QuestionResponse, error)
}

type service struct {
	repo Repository
}

func NewService() Service {
	return &service{repo: NewRepository()}
}

func (s *service) CreateQuestion(req *CreateQuestionRequest) (*QuestionResponse, error) {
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

	if err := s.repo.Create(question); err != nil {
		return nil, err
	}

	return s.toResponse(question), nil
}

func (s *service) GetQuestionByID(id uuid.UUID) (*QuestionResponse, error) {
	question, err := s.repo.GetByID(id)
	if err != nil {
		return nil, ErrQuestionNotFound
	}
	return s.toResponse(question), nil
}

func (s *service) GetQuestionsByQuiz(quizID uuid.UUID) ([]QuestionResponse, error) {
	questions, err := s.repo.GetByQuiz(quizID)
	if err != nil {
		return nil, err
	}

	responses := make([]QuestionResponse, len(questions))
	for i, q := range questions {
		responses[i] = *s.toResponse(&q)
	}

	return responses, nil
}

func (s *service) UpdateQuestion(id uuid.UUID, req *UpdateQuestionRequest) (*QuestionResponse, error) {
	question, err := s.repo.GetByID(id)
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

	if err := s.repo.Update(question); err != nil {
		return nil, err
	}

	return s.toResponse(question), nil
}

func (s *service) DeleteQuestion(id uuid.UUID) error {
	_, err := s.repo.GetByID(id)
	if err != nil {
		return ErrQuestionNotFound
	}
	return s.repo.Delete(id)
}

func (s *service) ReorderQuestions(req *ReorderQuestionsRequest) error {
	for _, question := range req.Questions {
		if err := s.repo.UpdatePosition(question.ID, question.Position); err != nil {
			return err
		}
	}
	return nil
}

func (s *service) BulkCreateQuestions(req *BulkCreateQuestionsRequest) ([]QuestionResponse, error) {
	questions := make([]Question, len(req.Questions))
	for i, q := range req.Questions {
		questions[i] = Question{
			QuizID:        req.QuizID,
			Type:          q.Type,
			Question:      q.Question,
			Options:       q.Options,
			CorrectAnswer: q.CorrectAnswer,
			Explanation:   q.Explanation,
			Points:        q.Points,
			Position:      q.Position,
			ImageURL:      q.ImageURL,
		}
		if questions[i].Points == 0 {
			questions[i].Points = 1
		}
	}

	if err := s.repo.BulkCreate(questions); err != nil {
		return nil, err
	}

	responses := make([]QuestionResponse, len(questions))
	for i, q := range questions {
		responses[i] = *s.toResponse(&q)
	}

	return responses, nil
}

func (s *service) toResponse(question *Question) *QuestionResponse {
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
