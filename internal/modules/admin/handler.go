package admin

import (
	"net/http"
	"strconv"

	"education_platform_gin/internal/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	service Service
}

func NewHandler() *Handler {
	return &Handler{service: NewService()}
}

// CreateAdmin godoc
// @Summary Create new admin
// @Description Create a new admin user (Super Admin only)
// @Tags Admin
// @Accept json
// @Produce json
// @Param request body CreateAdminRequest true "Admin details"
// @Success 201 {object} AdminResponse
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 403 {object} response.Response
// @Security BearerAuth
// @Router /admin/admins [post]
func (h *Handler) CreateAdmin(c *gin.Context) {
	var req CreateAdminRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	admin, err := h.service.CreateAdmin(&req)
	if err != nil {
		if err == ErrEmailAlreadyExists {
			response.Error(c, http.StatusConflict, "Email already exists")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, admin)
}

// GetAdmin godoc
// @Summary Get admin by ID
// @Description Get admin details by ID
// @Tags Admin
// @Produce json
// @Param id path string true "Admin ID"
// @Success 200 {object} AdminResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /admin/admins/{id} [get]
func (h *Handler) GetAdmin(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid admin ID")
		return
	}

	admin, err := h.service.GetAdminByID(id)
	if err != nil {
		if err == ErrAdminNotFound {
			response.Error(c, http.StatusNotFound, "Admin not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, admin)
}

// GetAllAdmins godoc
// @Summary Get all admins
// @Description Get list of all admins with pagination
// @Tags Admin
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} PaginatedAdminsResponse
// @Failure 401 {object} response.Response
// @Security BearerAuth
// @Router /admin/admins [get]
func (h *Handler) GetAllAdmins(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	admins, err := h.service.GetAllAdmins(page, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, admins)
}

// UpdateAdmin godoc
// @Summary Update admin
// @Description Update admin details
// @Tags Admin
// @Accept json
// @Produce json
// @Param id path string true "Admin ID"
// @Param request body UpdateAdminRequest true "Update details"
// @Success 200 {object} AdminResponse
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /admin/admins/{id} [put]
func (h *Handler) UpdateAdmin(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid admin ID")
		return
	}

	var req UpdateAdminRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	admin, err := h.service.UpdateAdmin(id, &req)
	if err != nil {
		if err == ErrAdminNotFound {
			response.Error(c, http.StatusNotFound, "Admin not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, admin)
}

// DeleteAdmin godoc
// @Summary Delete admin
// @Description Delete an admin (Super Admin only)
// @Tags Admin
// @Produce json
// @Param id path string true "Admin ID"
// @Success 200 {object} MessageResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /admin/admins/{id} [delete]
func (h *Handler) DeleteAdmin(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid admin ID")
		return
	}

	if err := h.service.DeleteAdmin(id); err != nil {
		if err == ErrAdminNotFound {
			response.Error(c, http.StatusNotFound, "Admin not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, MessageResponse{Message: "Admin deleted successfully"})
}

// GetMyAdminProfile godoc
// @Summary Get my admin profile
// @Description Get current admin's profile
// @Tags Admin
// @Produce json
// @Success 200 {object} AdminResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /admin/me [get]
func (h *Handler) GetMyAdminProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	admin, err := h.service.GetAdminByUserID(userID.(uuid.UUID))
	if err != nil {
		if err == ErrAdminNotFound {
			response.Error(c, http.StatusNotFound, "Admin profile not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, admin)
}

// UpdateMyAdminProfile godoc
// @Summary Update my admin profile
// @Description Update current admin's profile
// @Tags Admin
// @Accept json
// @Produce json
// @Param request body UpdateAdminRequest true "Update details"
// @Success 200 {object} AdminResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /admin/me [put]
func (h *Handler) UpdateMyAdminProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req UpdateAdminRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	// Get admin by user ID first
	admin, err := h.service.GetAdminByUserID(userID.(uuid.UUID))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Admin profile not found")
		return
	}

	// Parse the admin ID from the response
	updatedAdmin, err := h.service.UpdateAdmin(admin.ID, &req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, updatedAdmin)
}

// CreateSuperAdmin godoc
// @Summary Create super admin
// @Description Create a new super admin (Super Admin only)
// @Tags SuperAdmin
// @Accept json
// @Produce json
// @Param request body CreateSuperAdminRequest true "Super admin details"
// @Success 201 {object} SuperAdminResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /admin/super-admins [post]
func (h *Handler) CreateSuperAdmin(c *gin.Context) {
	var req CreateSuperAdminRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	superAdmin, err := h.service.CreateSuperAdmin(&req)
	if err != nil {
		if err == ErrEmailAlreadyExists {
			response.Error(c, http.StatusConflict, "Email already exists")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, superAdmin)
}

// GetSuperAdmin godoc
// @Summary Get super admin by ID
// @Description Get super admin details by ID
// @Tags SuperAdmin
// @Produce json
// @Param id path string true "Super Admin ID"
// @Success 200 {object} SuperAdminResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /admin/super-admins/{id} [get]
func (h *Handler) GetSuperAdmin(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid super admin ID")
		return
	}

	superAdmin, err := h.service.GetSuperAdminByID(id)
	if err != nil {
		if err == ErrSuperAdminNotFound {
			response.Error(c, http.StatusNotFound, "Super admin not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, superAdmin)
}

// UpdateSuperAdmin godoc
// @Summary Update super admin
// @Description Update super admin details
// @Tags SuperAdmin
// @Accept json
// @Produce json
// @Param id path string true "Super Admin ID"
// @Param request body UpdateSuperAdminRequest true "Update details"
// @Success 200 {object} SuperAdminResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /admin/super-admins/{id} [put]
func (h *Handler) UpdateSuperAdmin(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid super admin ID")
		return
	}

	var req UpdateSuperAdminRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	superAdmin, err := h.service.UpdateSuperAdmin(id, &req)
	if err != nil {
		if err == ErrSuperAdminNotFound {
			response.Error(c, http.StatusNotFound, "Super admin not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, superAdmin)
}

// DeleteSuperAdmin godoc
// @Summary Delete super admin
// @Description Delete a super admin
// @Tags SuperAdmin
// @Produce json
// @Param id path string true "Super Admin ID"
// @Success 200 {object} MessageResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /admin/super-admins/{id} [delete]
func (h *Handler) DeleteSuperAdmin(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid super admin ID")
		return
	}

	if err := h.service.DeleteSuperAdmin(id); err != nil {
		if err == ErrSuperAdminNotFound {
			response.Error(c, http.StatusNotFound, "Super admin not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, MessageResponse{Message: "Super admin deleted successfully"})
}
