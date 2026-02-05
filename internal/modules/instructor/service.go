package instructor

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
	Create(req *CreateInstructorRequest) (*InstructorResponse, error)
	GetByID(id uuid.UUID) (*InstructorResponse, error)
	GetByUserID(userID uuid.UUID) (*InstructorResponse, error)
	GetAll(page, limit int) (*PaginatedInstructorsResponse, error)
	GetAllPublic(page, limit int) (*PaginatedInstructorsResponse, error)
	Update(id uuid.UUID, req *UpdateInstructorRequest) (*InstructorResponse, error)
	Delete(id uuid.UUID) error
	Verify(id uuid.UUID, isVerified bool) (*InstructorResponse, error)
}

type service struct {
	repo Repository
}

func NewService() Service {
	return &service{repo: NewRepository()}
}

func (s *service) Create(req *CreateInstructorRequest) (*InstructorResponse, error) {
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
		Role:      user.RoleInstructor,
		IsActive:  true,
	}

	if err := s.repo.CreateUser(newUser); err != nil {
		return nil, err
	}

	// Convert social links to JSON
	socialLinksJSON, _ := json.Marshal(req.SocialLinks)

	// Create instructor record
	instructor := &Instructor{
		UserID:        newUser.ID,
		Bio:           req.Bio,
		Specialty:     req.Specialty,
		Qualification: req.Qualification,
		Experience:    req.Experience,
		SocialLinks:   string(socialLinksJSON),
		Website:       req.Website,
	}

	if err := s.repo.Create(instructor); err != nil {
		s.repo.DeleteUser(newUser.ID)
		return nil, err
	}

	return s.toInstructorResponse(instructor, newUser), nil
}

func (s *service) GetByID(id uuid.UUID) (*InstructorResponse, error) {
	instructor, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	u, err := s.repo.GetUserByID(instructor.UserID)
	if err != nil {
		return nil, err
	}

	return s.toInstructorResponse(instructor, u), nil
}

func (s *service) GetByUserID(userID uuid.UUID) (*InstructorResponse, error) {
	instructor, err := s.repo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}

	u, err := s.repo.GetUserByID(instructor.UserID)
	if err != nil {
		return nil, err
	}

	return s.toInstructorResponse(instructor, u), nil
}

func (s *service) GetAll(page, limit int) (*PaginatedInstructorsResponse, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit

	instructors, total, err := s.repo.GetAll(offset, limit)
	if err != nil {
		return nil, err
	}

	var responses []InstructorPublicResponse
	for _, instructor := range instructors {
		u, err := s.repo.GetUserByID(instructor.UserID)
		if err != nil {
			continue
		}
		responses = append(responses, *s.toPublicResponse(&instructor, u))
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	return &PaginatedInstructorsResponse{
		Instructors: responses,
		Total:       total,
		Page:        page,
		Limit:       limit,
		TotalPages:  totalPages,
	}, nil
}

func (s *service) GetAllPublic(page, limit int) (*PaginatedInstructorsResponse, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit

	instructors, total, err := s.repo.GetAllVerified(offset, limit)
	if err != nil {
		return nil, err
	}

	var responses []InstructorPublicResponse
	for _, instructor := range instructors {
		u, err := s.repo.GetUserByID(instructor.UserID)
		if err != nil {
			continue
		}
		responses = append(responses, *s.toPublicResponse(&instructor, u))
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	return &PaginatedInstructorsResponse{
		Instructors: responses,
		Total:       total,
		Page:        page,
		Limit:       limit,
		TotalPages:  totalPages,
	}, nil
}

func (s *service) Update(id uuid.UUID, req *UpdateInstructorRequest) (*InstructorResponse, error) {
	instructor, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Bio != "" {
		instructor.Bio = req.Bio
	}
	if req.Specialty != "" {
		instructor.Specialty = req.Specialty
	}
	if req.Qualification != "" {
		instructor.Qualification = req.Qualification
	}
	if req.Experience != nil {
		instructor.Experience = *req.Experience
	}
	if req.SocialLinks != nil {
		socialLinksJSON, _ := json.Marshal(req.SocialLinks)
		instructor.SocialLinks = string(socialLinksJSON)
	}
	if req.Website != "" {
		instructor.Website = req.Website
	}

	if err := s.repo.Update(instructor); err != nil {
		return nil, err
	}

	u, _ := s.repo.GetUserByID(instructor.UserID)
	return s.toInstructorResponse(instructor, u), nil
}

func (s *service) Delete(id uuid.UUID) error {
	instructor, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	if err := s.repo.Delete(id); err != nil {
		return err
	}

	return s.repo.DeleteUser(instructor.UserID)
}

func (s *service) Verify(id uuid.UUID, isVerified bool) (*InstructorResponse, error) {
	instructor, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	instructor.IsVerified = isVerified
	if isVerified {
		now := time.Now()
		instructor.VerifiedAt = &now
	} else {
		instructor.VerifiedAt = nil
	}

	if err := s.repo.Update(instructor); err != nil {
		return nil, err
	}

	u, _ := s.repo.GetUserByID(instructor.UserID)
	return s.toInstructorResponse(instructor, u), nil
}

// Helper functions

func (s *service) toInstructorResponse(instructor *Instructor, u *user.User) *InstructorResponse {
	var socialLinks map[string]string
	json.Unmarshal([]byte(instructor.SocialLinks), &socialLinks)

	return &InstructorResponse{
		ID:            instructor.ID,
		UserID:        instructor.UserID,
		Email:         u.Email,
		FirstName:     u.FirstName,
		LastName:      u.LastName,
		Phone:         u.Phone,
		Avatar:        u.Avatar,
		Bio:           instructor.Bio,
		Specialty:     instructor.Specialty,
		Qualification: instructor.Qualification,
		Experience:    instructor.Experience,
		Rating:        instructor.Rating,
		TotalStudents: instructor.TotalStudents,
		TotalCourses:  instructor.TotalCourses,
		TotalReviews:  instructor.TotalReviews,
		SocialLinks:   socialLinks,
		Website:       instructor.Website,
		IsVerified:    instructor.IsVerified,
		VerifiedAt:    instructor.VerifiedAt,
		IsActive:      u.IsActive,
		CreatedAt:     instructor.CreatedAt,
		UpdatedAt:     instructor.UpdatedAt,
	}
}

func (s *service) toPublicResponse(instructor *Instructor, u *user.User) *InstructorPublicResponse {
	var socialLinks map[string]string
	json.Unmarshal([]byte(instructor.SocialLinks), &socialLinks)

	return &InstructorPublicResponse{
		ID:            instructor.ID,
		FirstName:     u.FirstName,
		LastName:      u.LastName,
		Avatar:        u.Avatar,
		Bio:           instructor.Bio,
		Specialty:     instructor.Specialty,
		Qualification: instructor.Qualification,
		Experience:    instructor.Experience,
		Rating:        instructor.Rating,
		TotalStudents: instructor.TotalStudents,
		TotalCourses:  instructor.TotalCourses,
		TotalReviews:  instructor.TotalReviews,
		SocialLinks:   socialLinks,
		Website:       instructor.Website,
		IsVerified:    instructor.IsVerified,
	}
}
