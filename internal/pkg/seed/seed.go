package seed

import (
	"log"
	"os"

	"education_platform_gin/internal/modules/admin"
	"education_platform_gin/internal/modules/user"
	"education_platform_gin/internal/pkg/database"
	"education_platform_gin/internal/pkg/password"

	"github.com/google/uuid"
)

type SuperAdminConfig struct {
	Email     string
	Password  string
	FirstName string
	LastName  string
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func LoadSuperAdminConfig() SuperAdminConfig {
	return SuperAdminConfig{
		Email:     getEnvOrDefault("SUPER_ADMIN_EMAIL", "admin@admin.com"),
		Password:  getEnvOrDefault("SUPER_ADMIN_PASSWORD", "Admin@123"),
		FirstName: getEnvOrDefault("SUPER_ADMIN_FIRST_NAME", "Super"),
		LastName:  getEnvOrDefault("SUPER_ADMIN_LAST_NAME", "Admin"),
	}
}

func SeedSuperAdmin() error {
	config := LoadSuperAdminConfig()

	// Check if super admin already exists
	var existingUser user.User
	result := database.DB.Where("email = ?", config.Email).First(&existingUser)

	if result.Error == nil {
		// User exists, ensure they have super admin role
		if existingUser.Role != user.RoleSuperAdmin {
			existingUser.Role = user.RoleSuperAdmin
			if err := database.DB.Save(&existingUser).Error; err != nil {
				return err
			}
			log.Printf("Updated existing user %s to super admin role", config.Email)
		}

		// Check if super admin record exists
		var existingSuperAdmin admin.SuperAdmin
		if err := database.DB.Where("user_id = ?", existingUser.ID).First(&existingSuperAdmin).Error; err != nil {
			// Create super admin record
			superAdminRecord := &admin.SuperAdmin{
				ID:             uuid.New(),
				UserID:         existingUser.ID,
				AccessLevel:    10,
				CanManageRoles: true,
			}
			if err := database.DB.Create(superAdminRecord).Error; err != nil {
				return err
			}
			log.Printf("Created super admin record for: %s", config.Email)
		} else {
			log.Printf("Super admin already exists: %s", config.Email)
		}
		return nil
	}

	// Create super admin user
	hashedPassword, err := password.HashPassword(config.Password)
	if err != nil {
		return err
	}

	superAdminUser := &user.User{
		ID:        uuid.New(),
		Email:     config.Email,
		Password:  hashedPassword,
		FirstName: config.FirstName,
		LastName:  config.LastName,
		Role:      user.RoleSuperAdmin,
		IsActive:  true,
	}

	if err := database.DB.Create(superAdminUser).Error; err != nil {
		return err
	}

	// Create super admin record
	superAdminRecord := &admin.SuperAdmin{
		ID:             uuid.New(),
		UserID:         superAdminUser.ID,
		AccessLevel:    10,
		CanManageRoles: true,
	}

	if err := database.DB.Create(superAdminRecord).Error; err != nil {
		// Rollback user creation
		database.DB.Delete(superAdminUser)
		return err
	}

	log.Printf("Super admin created successfully: %s", config.Email)
	return nil
}
