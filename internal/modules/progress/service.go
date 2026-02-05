package progress

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrProgressNotFound = errors.New("progress not found")
)

type Service interface {
	// Item Progress
	UpdateItemProgress(curriculumItemID, learnerID uuid.UUID, req *UpdateItemProgressRequest) (*ItemProgressResponse, error)
	GetItemProgress(curriculumItemID, learnerID uuid.UUID) (*ItemProgressResponse, error)
	GetMyProgress(learnerID uuid.UUID) ([]ItemProgressResponse, error)

	// Course Progress
	GetCourseProgress(courseID, learnerID uuid.UUID) (*DetailedCourseProgressResponse, error)
	RecalculateCourseProgress(courseID, learnerID uuid.UUID) (*CourseProgressResponse, error)
}

type service struct {
	repo Repository
}

func NewService() Service {
	return &service{repo: NewRepository()}
}

// Item Progress methods

func (s *service) UpdateItemProgress(curriculumItemID, learnerID uuid.UUID, req *UpdateItemProgressRequest) (*ItemProgressResponse, error) {
	// Get or create progress
	progress, err := s.repo.GetItemProgress(curriculumItemID, learnerID)
	if err != nil {
		// Create new progress
		progress = &CurriculumItemProgress{
			CurriculumItemID: curriculumItemID,
			LearnerID:        learnerID,
		}
		if err := s.repo.CreateItemProgress(progress); err != nil {
			return nil, err
		}
	}

	// Update fields
	now := time.Now()
	progress.LastAccessAt = &now

	if req.IsStarted != nil {
		progress.IsStarted = *req.IsStarted
		if *req.IsStarted && progress.StartedAt == nil {
			progress.StartedAt = &now
		}
	}

	if req.IsCompleted != nil {
		progress.IsCompleted = *req.IsCompleted
		if *req.IsCompleted {
			progress.CompletedAt = &now
			progress.CompletionPercent = 100
		}
	}

	if req.CompletionPercent != nil {
		progress.CompletionPercent = *req.CompletionPercent
	}

	if req.TimeSpent != nil {
		progress.TimeSpent = *req.TimeSpent
	}

	if req.Score != nil {
		progress.Score = req.Score
		progress.AttemptCount++
	}

	if req.MaxScore != nil {
		progress.MaxScore = req.MaxScore
	}

	if err := s.repo.UpdateItemProgress(progress); err != nil {
		return nil, err
	}

	// TODO: Trigger course progress recalculation
	// s.RecalculateCourseProgress(courseID, learnerID)

	return s.toItemProgressResponse(progress), nil
}

func (s *service) GetItemProgress(curriculumItemID, learnerID uuid.UUID) (*ItemProgressResponse, error) {
	progress, err := s.repo.GetItemProgress(curriculumItemID, learnerID)
	if err != nil {
		return nil, ErrProgressNotFound
	}
	return s.toItemProgressResponse(progress), nil
}

func (s *service) GetMyProgress(learnerID uuid.UUID) ([]ItemProgressResponse, error) {
	progress, err := s.repo.GetItemProgressByLearner(learnerID)
	if err != nil {
		return nil, err
	}

	responses := make([]ItemProgressResponse, len(progress))
	for i, p := range progress {
		responses[i] = *s.toItemProgressResponse(&p)
	}

	return responses, nil
}

// Course Progress methods

func (s *service) GetCourseProgress(courseID, learnerID uuid.UUID) (*DetailedCourseProgressResponse, error) {
	// Get or create course progress
	courseProgress, err := s.repo.GetCourseProgress(courseID, learnerID)
	if err != nil {
		// Create new course progress
		courseProgress = &CourseProgress{
			CourseID:  courseID,
			LearnerID: learnerID,
		}
		if err := s.repo.CreateCourseProgress(courseProgress); err != nil {
			return nil, err
		}
	}

	// Get all item progress for this course
	itemProgress, err := s.repo.GetAllItemProgressForCourse(courseID, learnerID)
	if err != nil {
		itemProgress = []CurriculumItemProgress{}
	}

	itemResponses := make([]ItemProgressResponse, len(itemProgress))
	for i, p := range itemProgress {
		itemResponses[i] = *s.toItemProgressResponse(&p)
	}

	return &DetailedCourseProgressResponse{
		CourseProgress: *s.toCourseProgressResponse(courseProgress),
		ItemProgress:   itemResponses,
	}, nil
}

func (s *service) RecalculateCourseProgress(courseID, learnerID uuid.UUID) (*CourseProgressResponse, error) {
	// Get all item progress for this course
	itemProgress, err := s.repo.GetAllItemProgressForCourse(courseID, learnerID)
	if err != nil {
		return nil, err
	}

	// Calculate aggregated metrics
	totalItems := len(itemProgress)
	completedItems := 0
	totalTimeSpent := 0
	var earliestStart *time.Time
	var latestAccess *time.Time

	for _, item := range itemProgress {
		if item.IsCompleted {
			completedItems++
		}
		totalTimeSpent += item.TimeSpent

		if item.StartedAt != nil {
			if earliestStart == nil || item.StartedAt.Before(*earliestStart) {
				earliestStart = item.StartedAt
			}
		}

		if item.LastAccessAt != nil {
			if latestAccess == nil || item.LastAccessAt.After(*latestAccess) {
				latestAccess = item.LastAccessAt
			}
		}
	}

	completionPercent := 0.0
	if totalItems > 0 {
		completionPercent = float64(completedItems) / float64(totalItems) * 100
	}

	// Get or create course progress
	courseProgress, err := s.repo.GetCourseProgress(courseID, learnerID)
	if err != nil {
		courseProgress = &CourseProgress{
			CourseID:  courseID,
			LearnerID: learnerID,
		}
		if err := s.repo.CreateCourseProgress(courseProgress); err != nil {
			return nil, err
		}
	}

	// Update course progress
	courseProgress.CompletionPercent = completionPercent
	courseProgress.TotalItems = totalItems
	courseProgress.CompletedItems = completedItems
	courseProgress.TotalTimeSpent = totalTimeSpent
	courseProgress.StartedAt = earliestStart
	courseProgress.LastAccessAt = latestAccess

	if completionPercent == 100 {
		now := time.Now()
		courseProgress.CompletedAt = &now
	}

	if err := s.repo.UpdateCourseProgress(courseProgress); err != nil {
		return nil, err
	}

	return s.toCourseProgressResponse(courseProgress), nil
}

// Helper methods

func (s *service) toItemProgressResponse(progress *CurriculumItemProgress) *ItemProgressResponse {
	return &ItemProgressResponse{
		ID:                progress.ID,
		CurriculumItemID:  progress.CurriculumItemID,
		LearnerID:         progress.LearnerID,
		IsStarted:         progress.IsStarted,
		IsCompleted:       progress.IsCompleted,
		CompletionPercent: progress.CompletionPercent,
		TimeSpent:         progress.TimeSpent,
		Score:             progress.Score,
		MaxScore:          progress.MaxScore,
		AttemptCount:      progress.AttemptCount,
		LastAccessAt:      progress.LastAccessAt,
		StartedAt:         progress.StartedAt,
		CompletedAt:       progress.CompletedAt,
		CreatedAt:         progress.CreatedAt,
		UpdatedAt:         progress.UpdatedAt,
	}
}

func (s *service) toCourseProgressResponse(progress *CourseProgress) *CourseProgressResponse {
	return &CourseProgressResponse{
		ID:                progress.ID,
		CourseID:          progress.CourseID,
		LearnerID:         progress.LearnerID,
		CompletionPercent: progress.CompletionPercent,
		TotalItems:        progress.TotalItems,
		CompletedItems:    progress.CompletedItems,
		TotalTimeSpent:    progress.TotalTimeSpent,
		LastAccessAt:      progress.LastAccessAt,
		StartedAt:         progress.StartedAt,
		CompletedAt:       progress.CompletedAt,
		CreatedAt:         progress.CreatedAt,
		UpdatedAt:         progress.UpdatedAt,
	}
}
