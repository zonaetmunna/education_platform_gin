package user

import (
	"errors"

	"education_platform_gin/internal/pkg/jwt"
	"education_platform_gin/internal/pkg/password"

	"github.com/google/uuid"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrAccountDeactivated = errors.New("account is deactivated")
	ErrPasswordMismatch   = errors.New("current password is incorrect")
)

type Service interface {
	Register(req *RegisterRequest) (*User, *jwt.TokenPair, error)
	Login(req *LoginRequest) (*User, *jwt.TokenPair, error)
	RefreshToken(refreshToken string) (*jwt.TokenPair, error)
	GetUserByID(id uuid.UUID) (*User, error)
	UpdateProfile(id uuid.UUID, req *UpdateProfileRequest) (*User, error)
	ChangePassword(id uuid.UUID, req *ChangePasswordRequest) error
	DeactivateAccount(id uuid.UUID) error
	GetAllUsers(page, limit int) ([]User, int64, error)
	AdminUpdateUser(id uuid.UUID, req *AdminUpdateUserRequest) (*User, error)
	ChangeRole(id uuid.UUID, role Role) (*User, error)
	DeleteUser(id uuid.UUID) error
	ActivateUser(id uuid.UUID) error
}

type service struct {
	repo Repository
}

func NewService() Service {
	return &service{
		repo: NewRepository(),
	}
}

func (s *service) Register(req *RegisterRequest) (*User, *jwt.TokenPair, error) {
	hashedPassword, err := password.HashPassword(req.Password)
	if err != nil {
		return nil, nil, err
	}

	user := &User{
		Email:     req.Email,
		Password:  hashedPassword,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Role:      RoleUser,
		IsActive:  true,
	}

	if err := s.repo.Create(user); err != nil {
		return nil, nil, err
	}

	tokens, err := jwt.GenerateTokenPair(user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, nil, err
	}

	return user, tokens, nil
}

func (s *service) Login(req *LoginRequest) (*User, *jwt.TokenPair, error) {
	user, err := s.repo.FindByEmail(req.Email)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, nil, ErrInvalidCredentials
		}
		return nil, nil, err
	}

	if !password.CheckPassword(req.Password, user.Password) {
		return nil, nil, ErrInvalidCredentials
	}

	if !user.IsActive {
		return nil, nil, ErrAccountDeactivated
	}

	tokens, err := jwt.GenerateTokenPair(user.ID, user.Email, string(user.Role))
	if err != nil {
		return nil, nil, err
	}

	return user, tokens, nil
}

func (s *service) RefreshToken(refreshToken string) (*jwt.TokenPair, error) {
	claims, err := jwt.ValidateToken(refreshToken, jwt.RefreshToken)
	if err != nil {
		return nil, err
	}

	user, err := s.repo.FindByID(claims.UserID)
	if err != nil {
		return nil, err
	}

	if !user.IsActive {
		return nil, ErrAccountDeactivated
	}

	return jwt.GenerateTokenPair(user.ID, user.Email, string(user.Role))
}

func (s *service) GetUserByID(id uuid.UUID) (*User, error) {
	return s.repo.FindByID(id)
}

func (s *service) UpdateProfile(id uuid.UUID, req *UpdateProfileRequest) (*User, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.Email != "" && req.Email != user.Email {
		exists, err := s.repo.EmailExists(req.Email, &id)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, ErrEmailAlreadyExists
		}
		user.Email = req.Email
	}

	if req.FirstName != "" {
		user.FirstName = req.FirstName
	}
	if req.LastName != "" {
		user.LastName = req.LastName
	}

	if err := s.repo.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *service) ChangePassword(id uuid.UUID, req *ChangePasswordRequest) error {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	if !password.CheckPassword(req.CurrentPassword, user.Password) {
		return ErrPasswordMismatch
	}

	hashedPassword, err := password.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}

	user.Password = hashedPassword
	return s.repo.Update(user)
}

func (s *service) DeactivateAccount(id uuid.UUID) error {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	user.IsActive = false
	return s.repo.Update(user)
}

func (s *service) GetAllUsers(page, limit int) ([]User, int64, error) {
	offset := (page - 1) * limit
	return s.repo.FindAll(offset, limit)
}

func (s *service) AdminUpdateUser(id uuid.UUID, req *AdminUpdateUserRequest) (*User, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.Email != "" && req.Email != user.Email {
		exists, err := s.repo.EmailExists(req.Email, &id)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, ErrEmailAlreadyExists
		}
		user.Email = req.Email
	}

	if req.FirstName != "" {
		user.FirstName = req.FirstName
	}
	if req.LastName != "" {
		user.LastName = req.LastName
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}

	if err := s.repo.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *service) ChangeRole(id uuid.UUID, role Role) (*User, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	user.Role = role
	if err := s.repo.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *service) DeleteUser(id uuid.UUID) error {
	return s.repo.SoftDelete(id)
}

func (s *service) ActivateUser(id uuid.UUID) error {
	if err := s.repo.Restore(id); err != nil {
		return err
	}

	user, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	user.IsActive = true
	return s.repo.Update(user)
}
