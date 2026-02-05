package admin

import (
	"encoding/json"
	"errors"

	"education_platform_gin/internal/modules/user"
	"education_platform_gin/internal/pkg/password"

	"github.com/google/uuid"
)

var (
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrInvalidPermissions = errors.New("invalid permissions format")
)

type Service interface {
	// Admin operations
	CreateAdmin(req *CreateAdminRequest) (*AdminResponse, error)
	GetAdminByID(id uuid.UUID) (*AdminResponse, error)
	GetAdminByUserID(userID uuid.UUID) (*AdminResponse, error)
	GetAllAdmins(page, limit int) (*PaginatedAdminsResponse, error)
	UpdateAdmin(id uuid.UUID, req *UpdateAdminRequest) (*AdminResponse, error)
	DeleteAdmin(id uuid.UUID) error

	// SuperAdmin operations
	CreateSuperAdmin(req *CreateSuperAdminRequest) (*SuperAdminResponse, error)
	GetSuperAdminByID(id uuid.UUID) (*SuperAdminResponse, error)
	GetSuperAdminByUserID(userID uuid.UUID) (*SuperAdminResponse, error)
	UpdateSuperAdmin(id uuid.UUID, req *UpdateSuperAdminRequest) (*SuperAdminResponse, error)
	DeleteSuperAdmin(id uuid.UUID) error
}

type service struct {
	repo Repository
}

func NewService() Service {
	return &service{repo: NewRepository()}
}

// Admin operations

func (s *service) CreateAdmin(req *CreateAdminRequest) (*AdminResponse, error) {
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

	// Create base user with admin role
	newUser := &user.User{
		Email:     req.Email,
		Password:  hashedPassword,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Role:      user.RoleAdmin,
		IsActive:  true,
	}

	if err := s.repo.CreateUser(newUser); err != nil {
		return nil, err
	}

	// Convert permissions to JSON
	permissionsJSON, _ := json.Marshal(req.Permissions)

	// Create admin record
	admin := &Admin{
		UserID:      newUser.ID,
		Department:  req.Department,
		Position:    req.Position,
		Permissions: string(permissionsJSON),
	}

	if err := s.repo.CreateAdmin(admin); err != nil {
		// Rollback user creation on failure
		s.repo.DeleteUser(newUser.ID)
		return nil, err
	}

	return s.toAdminResponse(admin, newUser), nil
}

func (s *service) GetAdminByID(id uuid.UUID) (*AdminResponse, error) {
	admin, err := s.repo.GetAdminByID(id)
	if err != nil {
		return nil, err
	}

	u, err := s.repo.GetUserByID(admin.UserID)
	if err != nil {
		return nil, err
	}

	return s.toAdminResponse(admin, u), nil
}

func (s *service) GetAdminByUserID(userID uuid.UUID) (*AdminResponse, error) {
	admin, err := s.repo.GetAdminByUserID(userID)
	if err != nil {
		return nil, err
	}

	u, err := s.repo.GetUserByID(admin.UserID)
	if err != nil {
		return nil, err
	}

	return s.toAdminResponse(admin, u), nil
}

func (s *service) GetAllAdmins(page, limit int) (*PaginatedAdminsResponse, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit

	admins, total, err := s.repo.GetAllAdmins(offset, limit)
	if err != nil {
		return nil, err
	}

	var responses []AdminResponse
	for _, admin := range admins {
		u, err := s.repo.GetUserByID(admin.UserID)
		if err != nil {
			continue
		}
		responses = append(responses, *s.toAdminResponse(&admin, u))
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	return &PaginatedAdminsResponse{
		Admins:     responses,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (s *service) UpdateAdmin(id uuid.UUID, req *UpdateAdminRequest) (*AdminResponse, error) {
	admin, err := s.repo.GetAdminByID(id)
	if err != nil {
		return nil, err
	}

	if req.Department != "" {
		admin.Department = req.Department
	}
	if req.Position != "" {
		admin.Position = req.Position
	}
	if req.Permissions != nil {
		permissionsJSON, _ := json.Marshal(req.Permissions)
		admin.Permissions = string(permissionsJSON)
	}

	if err := s.repo.UpdateAdmin(admin); err != nil {
		return nil, err
	}

	u, _ := s.repo.GetUserByID(admin.UserID)
	return s.toAdminResponse(admin, u), nil
}

func (s *service) DeleteAdmin(id uuid.UUID) error {
	admin, err := s.repo.GetAdminByID(id)
	if err != nil {
		return err
	}

	// Delete admin record
	if err := s.repo.DeleteAdmin(id); err != nil {
		return err
	}

	// Delete associated user
	return s.repo.DeleteUser(admin.UserID)
}

// SuperAdmin operations

func (s *service) CreateSuperAdmin(req *CreateSuperAdminRequest) (*SuperAdminResponse, error) {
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

	// Create base user with super admin role
	newUser := &user.User{
		Email:     req.Email,
		Password:  hashedPassword,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Role:      user.RoleSuperAdmin,
		IsActive:  true,
	}

	if err := s.repo.CreateUser(newUser); err != nil {
		return nil, err
	}

	// Create super admin record
	superAdmin := &SuperAdmin{
		UserID:         newUser.ID,
		AccessLevel:    req.AccessLevel,
		CanManageRoles: true,
	}

	if req.AccessLevel == 0 {
		superAdmin.AccessLevel = 10
	}
	if req.CanManageRoles != nil {
		superAdmin.CanManageRoles = *req.CanManageRoles
	}

	if err := s.repo.CreateSuperAdmin(superAdmin); err != nil {
		s.repo.DeleteUser(newUser.ID)
		return nil, err
	}

	return s.toSuperAdminResponse(superAdmin, newUser), nil
}

func (s *service) GetSuperAdminByID(id uuid.UUID) (*SuperAdminResponse, error) {
	superAdmin, err := s.repo.GetSuperAdminByID(id)
	if err != nil {
		return nil, err
	}

	u, err := s.repo.GetUserByID(superAdmin.UserID)
	if err != nil {
		return nil, err
	}

	return s.toSuperAdminResponse(superAdmin, u), nil
}

func (s *service) GetSuperAdminByUserID(userID uuid.UUID) (*SuperAdminResponse, error) {
	superAdmin, err := s.repo.GetSuperAdminByUserID(userID)
	if err != nil {
		return nil, err
	}

	u, err := s.repo.GetUserByID(superAdmin.UserID)
	if err != nil {
		return nil, err
	}

	return s.toSuperAdminResponse(superAdmin, u), nil
}

func (s *service) UpdateSuperAdmin(id uuid.UUID, req *UpdateSuperAdminRequest) (*SuperAdminResponse, error) {
	superAdmin, err := s.repo.GetSuperAdminByID(id)
	if err != nil {
		return nil, err
	}

	if req.AccessLevel != nil {
		superAdmin.AccessLevel = *req.AccessLevel
	}
	if req.CanManageRoles != nil {
		superAdmin.CanManageRoles = *req.CanManageRoles
	}

	if err := s.repo.UpdateSuperAdmin(superAdmin); err != nil {
		return nil, err
	}

	u, _ := s.repo.GetUserByID(superAdmin.UserID)
	return s.toSuperAdminResponse(superAdmin, u), nil
}

func (s *service) DeleteSuperAdmin(id uuid.UUID) error {
	superAdmin, err := s.repo.GetSuperAdminByID(id)
	if err != nil {
		return err
	}

	if err := s.repo.DeleteSuperAdmin(id); err != nil {
		return err
	}

	return s.repo.DeleteUser(superAdmin.UserID)
}

// Helper functions

func (s *service) toAdminResponse(admin *Admin, u *user.User) *AdminResponse {
	var permissions []string
	json.Unmarshal([]byte(admin.Permissions), &permissions)

	return &AdminResponse{
		ID:          admin.ID,
		UserID:      admin.UserID,
		Email:       u.Email,
		FirstName:   u.FirstName,
		LastName:    u.LastName,
		Department:  admin.Department,
		Position:    admin.Position,
		Permissions: permissions,
		IsActive:    u.IsActive,
		CreatedAt:   admin.CreatedAt,
		UpdatedAt:   admin.UpdatedAt,
	}
}

func (s *service) toSuperAdminResponse(superAdmin *SuperAdmin, u *user.User) *SuperAdminResponse {
	return &SuperAdminResponse{
		ID:             superAdmin.ID,
		UserID:         superAdmin.UserID,
		Email:          u.Email,
		FirstName:      u.FirstName,
		LastName:       u.LastName,
		AccessLevel:    superAdmin.AccessLevel,
		CanManageRoles: superAdmin.CanManageRoles,
		IsActive:       u.IsActive,
		CreatedAt:      superAdmin.CreatedAt,
		UpdatedAt:      superAdmin.UpdatedAt,
	}
}
