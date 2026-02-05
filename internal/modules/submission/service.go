package submission

import (
	"errors"
	"math"
	"time"

	"github.com/google/uuid"
)

var (
	ErrSubmissionNotFound = errors.New("submission not found")
	ErrMaxAttemptsReached = errors.New("maximum attempts reached")
)

type Service interface {
	SubmitAssignment(learnerID uuid.UUID, req *SubmitAssignmentRequest) (*SubmissionResponse, error)
	GetSubmissionByID(id uuid.UUID) (*SubmissionResponse, error)
	GetSubmissionsByAssignment(assignmentID uuid.UUID, page, limit int) (*PaginatedSubmissionsResponse, error)
	GetSubmissionsByLearner(learnerID uuid.UUID, page, limit int) (*PaginatedSubmissionsResponse, error)
	GetMySubmissions(assignmentID, learnerID uuid.UUID) ([]SubmissionResponse, error)
	UpdateSubmission(id, learnerID uuid.UUID, req *UpdateSubmissionRequest) (*SubmissionResponse, error)
	GradeSubmission(id, graderID uuid.UUID, req *GradeSubmissionRequest) (*SubmissionResponse, error)
	DeleteSubmission(id uuid.UUID) error
}

type service struct {
	repo Repository
}

func NewService() Service {
	return &service{repo: NewRepository()}
}

func (s *service) SubmitAssignment(learnerID uuid.UUID, req *SubmitAssignmentRequest) (*SubmissionResponse, error) {
	// Count existing attempts
	count, err := s.repo.CountByAssignmentAndLearner(req.AssignmentID, learnerID)
	if err != nil {
		return nil, err
	}

	submission := &AssignmentSubmission{
		AssignmentID:  req.AssignmentID,
		LearnerID:     learnerID,
		Content:       req.Content,
		FileURL:       req.FileURL,
		Files:         req.Files,
		Status:        "submitted",
		AttemptNumber: int(count) + 1,
		SubmittedAt:   time.Now(),
	}

	// TODO: Check if late submission based on assignment due date
	// submission.IsLate = checkIfLate(assignment.DueDate)

	if err := s.repo.Create(submission); err != nil {
		return nil, err
	}

	return s.toResponse(submission), nil
}

func (s *service) GetSubmissionByID(id uuid.UUID) (*SubmissionResponse, error) {
	submission, err := s.repo.GetByID(id)
	if err != nil {
		return nil, ErrSubmissionNotFound
	}
	return s.toResponse(submission), nil
}

func (s *service) GetSubmissionsByAssignment(assignmentID uuid.UUID, page, limit int) (*PaginatedSubmissionsResponse, error) {
	submissions, total, err := s.repo.GetByAssignment(assignmentID, page, limit)
	if err != nil {
		return nil, err
	}

	responses := make([]SubmissionResponse, len(submissions))
	for i, sub := range submissions {
		responses[i] = *s.toResponse(&sub)
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return &PaginatedSubmissionsResponse{
		Submissions: responses,
		Total:       total,
		Page:        page,
		Limit:       limit,
		TotalPages:  totalPages,
	}, nil
}

func (s *service) GetSubmissionsByLearner(learnerID uuid.UUID, page, limit int) (*PaginatedSubmissionsResponse, error) {
	submissions, total, err := s.repo.GetByLearner(learnerID, page, limit)
	if err != nil {
		return nil, err
	}

	responses := make([]SubmissionResponse, len(submissions))
	for i, sub := range submissions {
		responses[i] = *s.toResponse(&sub)
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	return &PaginatedSubmissionsResponse{
		Submissions: responses,
		Total:       total,
		Page:        page,
		Limit:       limit,
		TotalPages:  totalPages,
	}, nil
}

func (s *service) GetMySubmissions(assignmentID, learnerID uuid.UUID) ([]SubmissionResponse, error) {
	submissions, err := s.repo.GetByAssignmentAndLearner(assignmentID, learnerID)
	if err != nil {
		return nil, err
	}

	responses := make([]SubmissionResponse, len(submissions))
	for i, sub := range submissions {
		responses[i] = *s.toResponse(&sub)
	}

	return responses, nil
}

func (s *service) UpdateSubmission(id, learnerID uuid.UUID, req *UpdateSubmissionRequest) (*SubmissionResponse, error) {
	submission, err := s.repo.GetByID(id)
	if err != nil {
		return nil, ErrSubmissionNotFound
	}

	// Verify ownership
	if submission.LearnerID != learnerID {
		return nil, errors.New("unauthorized")
	}

	// Only allow updates if not graded
	if submission.Status == "graded" {
		return nil, errors.New("cannot update graded submission")
	}

	if req.Content != nil {
		submission.Content = *req.Content
	}
	if req.FileURL != nil {
		submission.FileURL = *req.FileURL
	}
	if req.Files != nil {
		submission.Files = *req.Files
	}

	if err := s.repo.Update(submission); err != nil {
		return nil, err
	}

	return s.toResponse(submission), nil
}

func (s *service) GradeSubmission(id, graderID uuid.UUID, req *GradeSubmissionRequest) (*SubmissionResponse, error) {
	submission, err := s.repo.GetByID(id)
	if err != nil {
		return nil, ErrSubmissionNotFound
	}

	now := time.Now()
	submission.Score = &req.Score
	submission.Feedback = req.Feedback
	submission.Status = "graded"
	if req.Status != "" {
		submission.Status = req.Status
	}
	submission.GradedAt = &now
	submission.GradedBy = &graderID

	if err := s.repo.Update(submission); err != nil {
		return nil, err
	}

	return s.toResponse(submission), nil
}

func (s *service) DeleteSubmission(id uuid.UUID) error {
	_, err := s.repo.GetByID(id)
	if err != nil {
		return ErrSubmissionNotFound
	}
	return s.repo.Delete(id)
}

func (s *service) toResponse(submission *AssignmentSubmission) *SubmissionResponse {
	return &SubmissionResponse{
		ID:            submission.ID,
		AssignmentID:  submission.AssignmentID,
		LearnerID:     submission.LearnerID,
		Content:       submission.Content,
		FileURL:       submission.FileURL,
		Files:         submission.Files,
		Score:         submission.Score,
		Feedback:      submission.Feedback,
		Status:        submission.Status,
		AttemptNumber: submission.AttemptNumber,
		IsLate:        submission.IsLate,
		SubmittedAt:   submission.SubmittedAt,
		GradedAt:      submission.GradedAt,
		GradedBy:      submission.GradedBy,
		CreatedAt:     submission.CreatedAt,
		UpdatedAt:     submission.UpdatedAt,
	}
}
