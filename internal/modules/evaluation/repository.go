package evaluation

import (
	"education_platform_gin/internal/pkg/database"

	"github.com/google/uuid"
)

type Repository interface {
	// Rubric Criteria
	CreateCriteria(criteria *RubricCriteria) error
	GetCriteriaByID(id uuid.UUID) (*RubricCriteria, error)
	GetCriteriaByAssignment(assignmentID uuid.UUID) ([]RubricCriteria, error)
	UpdateCriteria(criteria *RubricCriteria) error
	DeleteCriteria(id uuid.UUID) error

	// Submission Evaluation
	CreateEvaluation(evaluation *SubmissionEvaluation) error
	GetEvaluationByID(id uuid.UUID) (*SubmissionEvaluation, error)
	GetEvaluationsBySubmission(submissionID uuid.UUID) ([]SubmissionEvaluation, error)
	UpdateEvaluation(evaluation *SubmissionEvaluation) error
	DeleteEvaluation(id uuid.UUID) error

	// Peer Review
	CreatePeerReview(review *PeerReview) error
	GetPeerReviewByID(id uuid.UUID) (*PeerReview, error)
	GetPeerReviewsBySubmission(submissionID uuid.UUID) ([]PeerReview, error)
	GetPeerReviewsByReviewer(reviewerID uuid.UUID) ([]PeerReview, error)
	UpdatePeerReview(review *PeerReview) error
	DeletePeerReview(id uuid.UUID) error
	GetAverageRating(submissionID uuid.UUID) (float64, int, error)
}

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

// Rubric Criteria methods

func (r *repository) CreateCriteria(criteria *RubricCriteria) error {
	return database.DB.Create(criteria).Error
}

func (r *repository) GetCriteriaByID(id uuid.UUID) (*RubricCriteria, error) {
	var criteria RubricCriteria
	err := database.DB.First(&criteria, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &criteria, nil
}

func (r *repository) GetCriteriaByAssignment(assignmentID uuid.UUID) ([]RubricCriteria, error) {
	var criteria []RubricCriteria
	err := database.DB.Where("assignment_id = ?", assignmentID).
		Order("position ASC, created_at ASC").
		Find(&criteria).Error
	return criteria, err
}

func (r *repository) UpdateCriteria(criteria *RubricCriteria) error {
	return database.DB.Save(criteria).Error
}

func (r *repository) DeleteCriteria(id uuid.UUID) error {
	return database.DB.Delete(&RubricCriteria{}, "id = ?", id).Error
}

// Submission Evaluation methods

func (r *repository) CreateEvaluation(evaluation *SubmissionEvaluation) error {
	return database.DB.Create(evaluation).Error
}

func (r *repository) GetEvaluationByID(id uuid.UUID) (*SubmissionEvaluation, error) {
	var evaluation SubmissionEvaluation
	err := database.DB.First(&evaluation, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &evaluation, nil
}

func (r *repository) GetEvaluationsBySubmission(submissionID uuid.UUID) ([]SubmissionEvaluation, error) {
	var evaluations []SubmissionEvaluation
	err := database.DB.Where("submission_id = ?", submissionID).
		Find(&evaluations).Error
	return evaluations, err
}

func (r *repository) UpdateEvaluation(evaluation *SubmissionEvaluation) error {
	return database.DB.Save(evaluation).Error
}

func (r *repository) DeleteEvaluation(id uuid.UUID) error {
	return database.DB.Delete(&SubmissionEvaluation{}, "id = ?", id).Error
}

// Peer Review methods

func (r *repository) CreatePeerReview(review *PeerReview) error {
	return database.DB.Create(review).Error
}

func (r *repository) GetPeerReviewByID(id uuid.UUID) (*PeerReview, error) {
	var review PeerReview
	err := database.DB.First(&review, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &review, nil
}

func (r *repository) GetPeerReviewsBySubmission(submissionID uuid.UUID) ([]PeerReview, error) {
	var reviews []PeerReview
	err := database.DB.Where("submission_id = ?", submissionID).
		Order("created_at DESC").
		Find(&reviews).Error
	return reviews, err
}

func (r *repository) GetPeerReviewsByReviewer(reviewerID uuid.UUID) ([]PeerReview, error) {
	var reviews []PeerReview
	err := database.DB.Where("reviewer_id = ?", reviewerID).
		Order("created_at DESC").
		Find(&reviews).Error
	return reviews, err
}

func (r *repository) UpdatePeerReview(review *PeerReview) error {
	return database.DB.Save(review).Error
}

func (r *repository) DeletePeerReview(id uuid.UUID) error {
	return database.DB.Delete(&PeerReview{}, "id = ?", id).Error
}

func (r *repository) GetAverageRating(submissionID uuid.UUID) (float64, int, error) {
	var avg float64
	var count int64

	err := database.DB.Model(&PeerReview{}).
		Where("submission_id = ?", submissionID).
		Count(&count).
		Select("AVG(rating)").
		Scan(&avg).Error

	return avg, int(count), err
}
