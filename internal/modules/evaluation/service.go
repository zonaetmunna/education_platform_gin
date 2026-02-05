package evaluation

import (
	"errors"

	"github.com/google/uuid"
)

var (
	ErrCriteriaNotFound   = errors.New("criteria not found")
	ErrEvaluationNotFound = errors.New("evaluation not found")
	ErrReviewNotFound     = errors.New("peer review not found")
)

type Service interface {
	// Rubric Criteria
	CreateCriteria(req *CreateRubricCriteriaRequest) (*RubricCriteriaResponse, error)
	GetCriteriaByID(id uuid.UUID) (*RubricCriteriaResponse, error)
	GetCriteriaByAssignment(assignmentID uuid.UUID) ([]RubricCriteriaResponse, error)
	UpdateCriteria(id uuid.UUID, req *UpdateRubricCriteriaRequest) (*RubricCriteriaResponse, error)
	DeleteCriteria(id uuid.UUID) error

	// Submission Evaluation
	CreateEvaluation(evaluatorID uuid.UUID, req *CreateSubmissionEvaluationRequest) (*SubmissionEvaluationResponse, error)
	GetEvaluationByID(id uuid.UUID) (*SubmissionEvaluationResponse, error)
	GetEvaluationsBySubmission(submissionID uuid.UUID) ([]DetailedEvaluationResponse, error)
	UpdateEvaluation(id uuid.UUID, req *UpdateSubmissionEvaluationRequest) (*SubmissionEvaluationResponse, error)
	DeleteEvaluation(id uuid.UUID) error

	// Peer Review
	CreatePeerReview(reviewerID uuid.UUID, req *CreatePeerReviewRequest) (*PeerReviewResponse, error)
	GetPeerReviewByID(id uuid.UUID) (*PeerReviewResponse, error)
	GetPeerReviewsBySubmission(submissionID uuid.UUID) (*PeerReviewSummaryResponse, error)
	GetMyPeerReviews(reviewerID uuid.UUID) ([]PeerReviewResponse, error)
	UpdatePeerReview(id uuid.UUID, req *UpdatePeerReviewRequest) (*PeerReviewResponse, error)
	DeletePeerReview(id uuid.UUID) error
}

type service struct {
	repo Repository
}

func NewService() Service {
	return &service{repo: NewRepository()}
}

// Rubric Criteria methods

func (s *service) CreateCriteria(req *CreateRubricCriteriaRequest) (*RubricCriteriaResponse, error) {
	criteria := &RubricCriteria{
		AssignmentID: req.AssignmentID,
		Title:        req.Title,
		Description:  req.Description,
		MaxScore:     req.MaxScore,
		Weight:       req.Weight,
		Position:     req.Position,
	}

	if criteria.Weight == 0 {
		criteria.Weight = 1.0
	}

	if err := s.repo.CreateCriteria(criteria); err != nil {
		return nil, err
	}

	return s.toCriteriaResponse(criteria), nil
}

func (s *service) GetCriteriaByID(id uuid.UUID) (*RubricCriteriaResponse, error) {
	criteria, err := s.repo.GetCriteriaByID(id)
	if err != nil {
		return nil, ErrCriteriaNotFound
	}
	return s.toCriteriaResponse(criteria), nil
}

func (s *service) GetCriteriaByAssignment(assignmentID uuid.UUID) ([]RubricCriteriaResponse, error) {
	criteria, err := s.repo.GetCriteriaByAssignment(assignmentID)
	if err != nil {
		return nil, err
	}

	responses := make([]RubricCriteriaResponse, len(criteria))
	for i, c := range criteria {
		responses[i] = *s.toCriteriaResponse(&c)
	}

	return responses, nil
}

func (s *service) UpdateCriteria(id uuid.UUID, req *UpdateRubricCriteriaRequest) (*RubricCriteriaResponse, error) {
	criteria, err := s.repo.GetCriteriaByID(id)
	if err != nil {
		return nil, ErrCriteriaNotFound
	}

	if req.Title != nil {
		criteria.Title = *req.Title
	}
	if req.Description != nil {
		criteria.Description = *req.Description
	}
	if req.MaxScore != nil {
		criteria.MaxScore = *req.MaxScore
	}
	if req.Weight != nil {
		criteria.Weight = *req.Weight
	}
	if req.Position != nil {
		criteria.Position = *req.Position
	}

	if err := s.repo.UpdateCriteria(criteria); err != nil {
		return nil, err
	}

	return s.toCriteriaResponse(criteria), nil
}

func (s *service) DeleteCriteria(id uuid.UUID) error {
	_, err := s.repo.GetCriteriaByID(id)
	if err != nil {
		return ErrCriteriaNotFound
	}
	return s.repo.DeleteCriteria(id)
}

// Submission Evaluation methods

func (s *service) CreateEvaluation(evaluatorID uuid.UUID, req *CreateSubmissionEvaluationRequest) (*SubmissionEvaluationResponse, error) {
	evaluation := &SubmissionEvaluation{
		SubmissionID: req.SubmissionID,
		CriteriaID:   req.CriteriaID,
		Score:        req.Score,
		Comment:      req.Comment,
		EvaluatedBy:  evaluatorID,
	}

	if err := s.repo.CreateEvaluation(evaluation); err != nil {
		return nil, err
	}

	return s.toEvaluationResponse(evaluation), nil
}

func (s *service) GetEvaluationByID(id uuid.UUID) (*SubmissionEvaluationResponse, error) {
	evaluation, err := s.repo.GetEvaluationByID(id)
	if err != nil {
		return nil, ErrEvaluationNotFound
	}
	return s.toEvaluationResponse(evaluation), nil
}

func (s *service) GetEvaluationsBySubmission(submissionID uuid.UUID) ([]DetailedEvaluationResponse, error) {
	evaluations, err := s.repo.GetEvaluationsBySubmission(submissionID)
	if err != nil {
		return nil, err
	}

	responses := make([]DetailedEvaluationResponse, len(evaluations))
	for i, eval := range evaluations {
		criteria, err := s.repo.GetCriteriaByID(eval.CriteriaID)
		if err != nil {
			continue
		}

		percentage := 0.0
		if criteria.MaxScore > 0 {
			percentage = float64(eval.Score) / float64(criteria.MaxScore) * 100
		}

		responses[i] = DetailedEvaluationResponse{
			Criteria:    *s.toCriteriaResponse(criteria),
			Evaluation:  *s.toEvaluationResponse(&eval),
			Percentage:  percentage,
			MaxPossible: criteria.MaxScore,
		}
	}

	return responses, nil
}

func (s *service) UpdateEvaluation(id uuid.UUID, req *UpdateSubmissionEvaluationRequest) (*SubmissionEvaluationResponse, error) {
	evaluation, err := s.repo.GetEvaluationByID(id)
	if err != nil {
		return nil, ErrEvaluationNotFound
	}

	if req.Score != nil {
		evaluation.Score = *req.Score
	}
	if req.Comment != nil {
		evaluation.Comment = *req.Comment
	}

	if err := s.repo.UpdateEvaluation(evaluation); err != nil {
		return nil, err
	}

	return s.toEvaluationResponse(evaluation), nil
}

func (s *service) DeleteEvaluation(id uuid.UUID) error {
	_, err := s.repo.GetEvaluationByID(id)
	if err != nil {
		return ErrEvaluationNotFound
	}
	return s.repo.DeleteEvaluation(id)
}

// Peer Review methods

func (s *service) CreatePeerReview(reviewerID uuid.UUID, req *CreatePeerReviewRequest) (*PeerReviewResponse, error) {
	review := &PeerReview{
		SubmissionID: req.SubmissionID,
		ReviewerID:   reviewerID,
		Rating:       req.Rating,
		Comment:      req.Comment,
		IsAnonymous:  req.IsAnonymous,
	}

	if err := s.repo.CreatePeerReview(review); err != nil {
		return nil, err
	}

	return s.toReviewResponse(review), nil
}

func (s *service) GetPeerReviewByID(id uuid.UUID) (*PeerReviewResponse, error) {
	review, err := s.repo.GetPeerReviewByID(id)
	if err != nil {
		return nil, ErrReviewNotFound
	}
	return s.toReviewResponse(review), nil
}

func (s *service) GetPeerReviewsBySubmission(submissionID uuid.UUID) (*PeerReviewSummaryResponse, error) {
	reviews, err := s.repo.GetPeerReviewsBySubmission(submissionID)
	if err != nil {
		return nil, err
	}

	avgRating, count, err := s.repo.GetAverageRating(submissionID)
	if err != nil {
		return nil, err
	}

	responses := make([]PeerReviewResponse, len(reviews))
	for i, r := range reviews {
		responses[i] = *s.toReviewResponse(&r)
	}

	return &PeerReviewSummaryResponse{
		AverageRating: avgRating,
		TotalReviews:  count,
		Reviews:       responses,
	}, nil
}

func (s *service) GetMyPeerReviews(reviewerID uuid.UUID) ([]PeerReviewResponse, error) {
	reviews, err := s.repo.GetPeerReviewsByReviewer(reviewerID)
	if err != nil {
		return nil, err
	}

	responses := make([]PeerReviewResponse, len(reviews))
	for i, r := range reviews {
		responses[i] = *s.toReviewResponse(&r)
	}

	return responses, nil
}

func (s *service) UpdatePeerReview(id uuid.UUID, req *UpdatePeerReviewRequest) (*PeerReviewResponse, error) {
	review, err := s.repo.GetPeerReviewByID(id)
	if err != nil {
		return nil, ErrReviewNotFound
	}

	if req.Rating != nil {
		review.Rating = *req.Rating
	}
	if req.Comment != nil {
		review.Comment = *req.Comment
	}

	if err := s.repo.UpdatePeerReview(review); err != nil {
		return nil, err
	}

	return s.toReviewResponse(review), nil
}

func (s *service) DeletePeerReview(id uuid.UUID) error {
	_, err := s.repo.GetPeerReviewByID(id)
	if err != nil {
		return ErrReviewNotFound
	}
	return s.repo.DeletePeerReview(id)
}

// Helper methods

func (s *service) toCriteriaResponse(criteria *RubricCriteria) *RubricCriteriaResponse {
	return &RubricCriteriaResponse{
		ID:           criteria.ID,
		AssignmentID: criteria.AssignmentID,
		Title:        criteria.Title,
		Description:  criteria.Description,
		MaxScore:     criteria.MaxScore,
		Weight:       criteria.Weight,
		Position:     criteria.Position,
		CreatedAt:    criteria.CreatedAt,
		UpdatedAt:    criteria.UpdatedAt,
	}
}

func (s *service) toEvaluationResponse(evaluation *SubmissionEvaluation) *SubmissionEvaluationResponse {
	return &SubmissionEvaluationResponse{
		ID:           evaluation.ID,
		SubmissionID: evaluation.SubmissionID,
		CriteriaID:   evaluation.CriteriaID,
		Score:        evaluation.Score,
		Comment:      evaluation.Comment,
		EvaluatedBy:  evaluation.EvaluatedBy,
		CreatedAt:    evaluation.CreatedAt,
		UpdatedAt:    evaluation.UpdatedAt,
	}
}

func (s *service) toReviewResponse(review *PeerReview) *PeerReviewResponse {
	response := &PeerReviewResponse{
		ID:           review.ID,
		SubmissionID: review.SubmissionID,
		Rating:       review.Rating,
		Comment:      review.Comment,
		IsAnonymous:  review.IsAnonymous,
		CreatedAt:    review.CreatedAt,
		UpdatedAt:    review.UpdatedAt,
	}

	if !review.IsAnonymous {
		response.ReviewerID = &review.ReviewerID
	}

	return response
}
