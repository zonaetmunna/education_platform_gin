package learner

import (
	"encoding/json"
	"errors"
	"time"

	"education_platform_gin/internal/modules/user"
	"education_platform_gin/internal/pkg/password"

	"github.com/google/uuid"
)

var (
	ErrEmailAlreadyExists = errors.New("email already exists")
)

type Service interface {
	Create(req *CreateLearnerRequest) (*LearnerResponse, error)
	GetByID(id uuid.UUID) (*LearnerResponse, error)
	GetByUserID(userID uuid.UUID) (*LearnerResponse, error)
	GetAll(page, limit int) (*PaginatedLearnersResponse, error)
	Update(id uuid.UUID, req *UpdateLearnerRequest) (*LearnerResponse, error)
	UpdateStats(id uuid.UUID, req *UpdateLearnerStatsRequest) (*LearnerResponse, error)
	GetStats(id uuid.UUID) (*LearnerStatsResponse, error)
	Delete(id uuid.UUID) error
	UpdateActivity(userID uuid.UUID) error
}

type service struct {
	repo Repository
}

func NewService() Service {
	return &service{repo: NewRepository()}
}

func (s *service) Create(req *CreateLearnerRequest) (*LearnerResponse, error) {
	// Check if email already exists
	existingUser, _ := s.repo.GetUserByEmail(req.Email)
	if existingUser != nil {
		return nil, ErrEmailAlreadyExists
	}

	// Hash password
	hashedPassword, err := password.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// Create base user
	newUser := &user.User{
		Email:     req.Email,
		Password:  hashedPassword,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Phone:     req.Phone,
		Role:      user.RoleLearner,
		IsActive:  true,
	}

	if err := s.repo.CreateUser(newUser); err != nil {
		return nil, err
	}

	// Convert arrays to JSON
	interestsJSON, _ := json.Marshal(req.Interests)
	goalsJSON, _ := json.Marshal(req.LearningGoals)

	skillLevel := req.SkillLevel
	if skillLevel == "" {
		skillLevel = "beginner"
	}

	// Create learner record
	learner := &Learner{
		UserID:        newUser.ID,
		Bio:           req.Bio,
		Interests:     string(interestsJSON),
		SkillLevel:    skillLevel,
		LearningGoals: string(goalsJSON),
	}

	if err := s.repo.Create(learner); err != nil {
		s.repo.DeleteUser(newUser.ID)
		return nil, err
	}

	return s.toLearnerResponse(learner, newUser), nil
}

func (s *service) GetByID(id uuid.UUID) (*LearnerResponse, error) {
	learner, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	u, err := s.repo.GetUserByID(learner.UserID)
	if err != nil {
		return nil, err
	}

	return s.toLearnerResponse(learner, u), nil
}

func (s *service) GetByUserID(userID uuid.UUID) (*LearnerResponse, error) {
	learner, err := s.repo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}

	u, err := s.repo.GetUserByID(learner.UserID)
	if err != nil {
		return nil, err
	}

	return s.toLearnerResponse(learner, u), nil
}

func (s *service) GetAll(page, limit int) (*PaginatedLearnersResponse, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit

	learners, total, err := s.repo.GetAll(offset, limit)
	if err != nil {
		return nil, err
	}

	var responses []LearnerPublicResponse
	for _, learner := range learners {
		u, err := s.repo.GetUserByID(learner.UserID)
		if err != nil {
			continue
		}
		responses = append(responses, *s.toPublicResponse(&learner, u))
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	return &PaginatedLearnersResponse{
		Learners:   responses,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (s *service) Update(id uuid.UUID, req *UpdateLearnerRequest) (*LearnerResponse, error) {
	learner, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Bio != "" {
		learner.Bio = req.Bio
	}
	if req.Interests != nil {
		interestsJSON, _ := json.Marshal(req.Interests)
		learner.Interests = string(interestsJSON)
	}
	if req.SkillLevel != "" {
		learner.SkillLevel = req.SkillLevel
	}
	if req.LearningGoals != nil {
		goalsJSON, _ := json.Marshal(req.LearningGoals)
		learner.LearningGoals = string(goalsJSON)
	}

	if err := s.repo.Update(learner); err != nil {
		return nil, err
	}

	u, _ := s.repo.GetUserByID(learner.UserID)
	return s.toLearnerResponse(learner, u), nil
}

func (s *service) UpdateStats(id uuid.UUID, req *UpdateLearnerStatsRequest) (*LearnerResponse, error) {
	learner, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.TotalCoursesEnrolled != nil {
		learner.TotalCoursesEnrolled = *req.TotalCoursesEnrolled
	}
	if req.TotalCoursesCompleted != nil {
		learner.TotalCoursesCompleted = *req.TotalCoursesCompleted
	}
	if req.TotalLearningHours != nil {
		learner.TotalLearningHours = *req.TotalLearningHours
	}
	if req.Certificates != nil {
		learner.Certificates = *req.Certificates
	}
	if req.CurrentStreak != nil {
		learner.CurrentStreak = *req.CurrentStreak
		if *req.CurrentStreak > learner.LongestStreak {
			learner.LongestStreak = *req.CurrentStreak
		}
	}
	if req.LongestStreak != nil {
		learner.LongestStreak = *req.LongestStreak
	}

	if err := s.repo.Update(learner); err != nil {
		return nil, err
	}

	u, _ := s.repo.GetUserByID(learner.UserID)
	return s.toLearnerResponse(learner, u), nil
}

func (s *service) GetStats(id uuid.UUID) (*LearnerStatsResponse, error) {
	learner, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	var completionRate float64
	if learner.TotalCoursesEnrolled > 0 {
		completionRate = float64(learner.TotalCoursesCompleted) / float64(learner.TotalCoursesEnrolled) * 100
	}

	return &LearnerStatsResponse{
		TotalCoursesEnrolled:  learner.TotalCoursesEnrolled,
		TotalCoursesCompleted: learner.TotalCoursesCompleted,
		TotalLearningHours:    learner.TotalLearningHours,
		Certificates:          learner.Certificates,
		CurrentStreak:         learner.CurrentStreak,
		LongestStreak:         learner.LongestStreak,
		CompletionRate:        completionRate,
	}, nil
}

func (s *service) Delete(id uuid.UUID) error {
	learner, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	if err := s.repo.Delete(id); err != nil {
		return err
	}

	return s.repo.DeleteUser(learner.UserID)
}

func (s *service) UpdateActivity(userID uuid.UUID) error {
	learner, err := s.repo.GetByUserID(userID)
	if err != nil {
		return err
	}

	now := time.Now()
	learner.LastActiveAt = &now

	return s.repo.Update(learner)
}

// Helper functions

func (s *service) toLearnerResponse(learner *Learner, u *user.User) *LearnerResponse {
	var interests []string
	var goals []string
	json.Unmarshal([]byte(learner.Interests), &interests)
	json.Unmarshal([]byte(learner.LearningGoals), &goals)

	return &LearnerResponse{
		ID:                    learner.ID,
		UserID:                learner.UserID,
		Email:                 u.Email,
		FirstName:             u.FirstName,
		LastName:              u.LastName,
		Phone:                 u.Phone,
		Avatar:                u.Avatar,
		Bio:                   learner.Bio,
		Interests:             interests,
		SkillLevel:            learner.SkillLevel,
		LearningGoals:         goals,
		TotalCoursesEnrolled:  learner.TotalCoursesEnrolled,
		TotalCoursesCompleted: learner.TotalCoursesCompleted,
		TotalLearningHours:    learner.TotalLearningHours,
		Certificates:          learner.Certificates,
		CurrentStreak:         learner.CurrentStreak,
		LongestStreak:         learner.LongestStreak,
		LastActiveAt:          learner.LastActiveAt,
		IsActive:              u.IsActive,
		CreatedAt:             learner.CreatedAt,
		UpdatedAt:             learner.UpdatedAt,
	}
}

func (s *service) toPublicResponse(learner *Learner, u *user.User) *LearnerPublicResponse {
	return &LearnerPublicResponse{
		ID:                    learner.ID,
		FirstName:             u.FirstName,
		LastName:              u.LastName,
		Avatar:                u.Avatar,
		Bio:                   learner.Bio,
		SkillLevel:            learner.SkillLevel,
		TotalCoursesCompleted: learner.TotalCoursesCompleted,
		Certificates:          learner.Certificates,
		CurrentStreak:         learner.CurrentStreak,
	}
}
