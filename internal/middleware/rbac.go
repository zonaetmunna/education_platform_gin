package middleware

import (
	"education_platform_gin/internal/pkg/response"

	"github.com/gin-gonic/gin"
)

const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)

func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := GetUserRole(c)
		if !exists {
			response.UnauthorizedResponse(c, "User role not found")
			c.Abort()
			return
		}

		if role != RoleAdmin {
			response.ForbiddenResponse(c, "Admin access required")
			c.Abort()
			return
		}

		c.Next()
	}
}

func RoleRequired(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := GetUserRole(c)
		if !exists {
			response.UnauthorizedResponse(c, "User role not found")
			c.Abort()
			return
		}

		for _, allowedRole := range allowedRoles {
			if role == allowedRole {
				c.Next()
				return
			}
		}

		response.ForbiddenResponse(c, "Insufficient permissions")
		c.Abort()
	}
}
