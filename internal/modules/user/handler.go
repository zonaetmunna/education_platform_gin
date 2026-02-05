package user

import (
	"errors"
	"net/http"

	"education_platform_gin/internal/middleware"
	"education_platform_gin/internal/pkg/jwt"
	"education_platform_gin/internal/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	service Service
}

func NewHandler() *Handler {
	return &Handler{
		service: NewService(),
	}
}

// Register godoc
// @Summary Register a new user
// @Description Create a new user account
// @Tags auth
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "Registration details"
// @Success 201 {object} response.Response{data=AuthResponse}
// @Failure 400 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /auth/register [post]
func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationErrorResponse(c, err)
		return
	}

	user, tokens, err := h.service.Register(&req)
	if err != nil {
		if errors.Is(err, ErrEmailAlreadyExists) {
			response.ConflictResponse(c, "Email already registered")
			return
		}
		response.InternalErrorResponse(c, "Failed to register user")
		return
	}

	response.SuccessResponse(c, http.StatusCreated, "User registered successfully", AuthResponse{
		User:         ToUserResponse(user),
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		ExpiresIn:    tokens.ExpiresIn,
	})
}

// Login godoc
// @Summary User login
// @Description Authenticate user and return JWT tokens
// @Tags auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login credentials"
// @Success 200 {object} response.Response{data=AuthResponse}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Router /auth/login [post]
func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationErrorResponse(c, err)
		return
	}

	user, tokens, err := h.service.Login(&req)
	if err != nil {
		switch err {
		case ErrInvalidCredentials:
			response.UnauthorizedResponse(c, "Invalid email or password")
		case ErrAccountDeactivated:
			response.UnauthorizedResponse(c, "Account is deactivated")
		default:
			response.InternalErrorResponse(c, "Login failed")
		}
		return
	}

	response.SuccessResponse(c, http.StatusOK, "Login successful", AuthResponse{
		User:         ToUserResponse(user),
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		ExpiresIn:    tokens.ExpiresIn,
	})
}

// RefreshToken godoc
// @Summary Refresh access token
// @Description Get new access token using refresh token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body RefreshTokenRequest true "Refresh token"
// @Success 200 {object} response.Response{data=TokenResponse}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Router /auth/refresh [post]
func (h *Handler) RefreshToken(c *gin.Context) {
	var req RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationErrorResponse(c, err)
		return
	}

	tokens, err := h.service.RefreshToken(req.RefreshToken)
	if err != nil {
		switch err {
		case jwt.ErrExpiredToken:
			response.UnauthorizedResponse(c, "Refresh token has expired")
		case jwt.ErrInvalidType:
			response.UnauthorizedResponse(c, "Invalid token type")
		case ErrAccountDeactivated:
			response.UnauthorizedResponse(c, "Account is deactivated")
		default:
			response.UnauthorizedResponse(c, "Invalid refresh token")
		}
		return
	}

	response.SuccessResponse(c, http.StatusOK, "Token refreshed successfully", TokenResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		ExpiresIn:    tokens.ExpiresIn,
	})
}

// GetProfile godoc
// @Summary Get current user profile
// @Description Get the authenticated user's profile
// @Tags users
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=UserResponse}
// @Failure 401 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /users/me [get]
func (h *Handler) GetProfile(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	user, err := h.service.GetUserByID(userID)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			response.NotFoundResponse(c, "User not found")
			return
		}
		response.InternalErrorResponse(c, "Failed to get user profile")
		return
	}

	response.SuccessResponse(c, http.StatusOK, "Profile retrieved successfully", ToUserResponse(user))
}

// UpdateProfile godoc
// @Summary Update current user profile
// @Description Update the authenticated user's profile
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body UpdateProfileRequest true "Profile update details"
// @Success 200 {object} response.Response{data=UserResponse}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /users/me [put]
func (h *Handler) UpdateProfile(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationErrorResponse(c, err)
		return
	}

	user, err := h.service.UpdateProfile(userID, &req)
	if err != nil {
		if errors.Is(err, ErrEmailAlreadyExists) {
			response.ConflictResponse(c, "Email already in use")
			return
		}
		if errors.Is(err, ErrUserNotFound) {
			response.NotFoundResponse(c, "User not found")
			return
		}
		response.InternalErrorResponse(c, "Failed to update profile")
		return
	}

	response.SuccessResponse(c, http.StatusOK, "Profile updated successfully", ToUserResponse(user))
}

// ChangePassword godoc
// @Summary Change password
// @Description Change the authenticated user's password
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body ChangePasswordRequest true "Password change details"
// @Success 200 {object} response.Response{data=MessageResponse}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Router /users/me/password [put]
func (h *Handler) ChangePassword(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationErrorResponse(c, err)
		return
	}

	if err := h.service.ChangePassword(userID, &req); err != nil {
		if errors.Is(err, ErrPasswordMismatch) {
			response.ErrorResponse(c, http.StatusBadRequest, "Current password is incorrect")
			return
		}
		response.InternalErrorResponse(c, "Failed to change password")
		return
	}

	response.SuccessResponse(c, http.StatusOK, "Password changed successfully", MessageResponse{
		Message: "Password changed successfully",
	})
}

// DeactivateAccount godoc
// @Summary Deactivate account
// @Description Deactivate the authenticated user's account
// @Tags users
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=MessageResponse}
// @Failure 401 {object} response.Response
// @Router /users/me [delete]
func (h *Handler) DeactivateAccount(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.UnauthorizedResponse(c, "User not authenticated")
		return
	}

	if err := h.service.DeactivateAccount(userID); err != nil {
		response.InternalErrorResponse(c, "Failed to deactivate account")
		return
	}

	response.SuccessResponse(c, http.StatusOK, "Account deactivated successfully", MessageResponse{
		Message: "Account deactivated successfully",
	})
}

// Admin Handlers

// ListUsers godoc
// @Summary List all users (Admin)
// @Description Get paginated list of all users
// @Tags admin
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} response.Response{data=PaginatedUsersResponse}
// @Failure 401 {object} response.Response
// @Failure 403 {object} response.Response
// @Router /admin/users [get]
func (h *Handler) ListUsers(c *gin.Context) {
	var query PaginationQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		response.ValidationErrorResponse(c, err)
		return
	}

	if query.Page <= 0 {
		query.Page = 1
	}
	if query.Limit <= 0 {
		query.Limit = 10
	}

	users, total, err := h.service.GetAllUsers(query.Page, query.Limit)
	if err != nil {
		response.InternalErrorResponse(c, "Failed to retrieve users")
		return
	}

	totalPages := int(total) / query.Limit
	if int(total)%query.Limit != 0 {
		totalPages++
	}

	response.SuccessResponse(c, http.StatusOK, "Users retrieved successfully", PaginatedUsersResponse{
		Users:      ToUserResponseList(users),
		Total:      total,
		Page:       query.Page,
		Limit:      query.Limit,
		TotalPages: totalPages,
	})
}

// GetUser godoc
// @Summary Get user by ID (Admin)
// @Description Get a specific user's details
// @Tags admin
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID"
// @Success 200 {object} response.Response{data=UserResponse}
// @Failure 401 {object} response.Response
// @Failure 403 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /admin/users/{id} [get]
func (h *Handler) GetUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	user, err := h.service.GetUserByID(id)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			response.NotFoundResponse(c, "User not found")
			return
		}
		response.InternalErrorResponse(c, "Failed to get user")
		return
	}

	response.SuccessResponse(c, http.StatusOK, "User retrieved successfully", ToUserResponse(user))
}

// AdminUpdateUser godoc
// @Summary Update user (Admin)
// @Description Update a user's details
// @Tags admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID"
// @Param request body AdminUpdateUserRequest true "User update details"
// @Success 200 {object} response.Response{data=UserResponse}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 403 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Router /admin/users/{id} [put]
func (h *Handler) AdminUpdateUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var req AdminUpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationErrorResponse(c, err)
		return
	}

	user, err := h.service.AdminUpdateUser(id, &req)
	if err != nil {
		if errors.Is(err, ErrEmailAlreadyExists) {
			response.ConflictResponse(c, "Email already in use")
			return
		}
		if errors.Is(err, ErrUserNotFound) {
			response.NotFoundResponse(c, "User not found")
			return
		}
		response.InternalErrorResponse(c, "Failed to update user")
		return
	}

	response.SuccessResponse(c, http.StatusOK, "User updated successfully", ToUserResponse(user))
}

// ChangeRole godoc
// @Summary Change user role (Admin)
// @Description Change a user's role
// @Tags admin
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID"
// @Param request body ChangeRoleRequest true "New role"
// @Success 200 {object} response.Response{data=UserResponse}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 403 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /admin/users/{id}/role [put]
func (h *Handler) ChangeRole(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	var req ChangeRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationErrorResponse(c, err)
		return
	}

	user, err := h.service.ChangeRole(id, Role(req.Role))
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			response.NotFoundResponse(c, "User not found")
			return
		}
		response.InternalErrorResponse(c, "Failed to change role")
		return
	}

	response.SuccessResponse(c, http.StatusOK, "Role changed successfully", ToUserResponse(user))
}

// DeleteUser godoc
// @Summary Delete user (Admin)
// @Description Soft delete a user
// @Tags admin
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID"
// @Success 200 {object} response.Response{data=MessageResponse}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 403 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /admin/users/{id} [delete]
func (h *Handler) DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	if err := h.service.DeleteUser(id); err != nil {
		if errors.Is(err, ErrUserNotFound) {
			response.NotFoundResponse(c, "User not found")
			return
		}
		response.InternalErrorResponse(c, "Failed to delete user")
		return
	}

	response.SuccessResponse(c, http.StatusOK, "User deleted successfully", MessageResponse{
		Message: "User deleted successfully",
	})
}

// ActivateUser godoc
// @Summary Activate user (Admin)
// @Description Reactivate a deactivated or deleted user
// @Tags admin
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID"
// @Success 200 {object} response.Response{data=MessageResponse}
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 403 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /admin/users/{id}/activate [post]
func (h *Handler) ActivateUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	if err := h.service.ActivateUser(id); err != nil {
		if errors.Is(err, ErrUserNotFound) {
			response.NotFoundResponse(c, "User not found")
			return
		}
		response.InternalErrorResponse(c, "Failed to activate user")
		return
	}

	response.SuccessResponse(c, http.StatusOK, "User activated successfully", MessageResponse{
		Message: "User activated successfully",
	})
}
