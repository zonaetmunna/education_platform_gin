package main

import (
	"log"
	"net/http"

	_ "education_platform_gin/docs"
	"education_platform_gin/internal/modules/admin"
	"education_platform_gin/internal/modules/assignment"
	"education_platform_gin/internal/modules/course"
	"education_platform_gin/internal/modules/curriculum"
	"education_platform_gin/internal/modules/evaluation"
	"education_platform_gin/internal/modules/instructor"
	"education_platform_gin/internal/modules/learner"
	"education_platform_gin/internal/modules/lesson"
	"education_platform_gin/internal/modules/progress"
	"education_platform_gin/internal/modules/question"
	"education_platform_gin/internal/modules/quiz"
	"education_platform_gin/internal/modules/section"
	"education_platform_gin/internal/modules/submission"
	"education_platform_gin/internal/modules/user"
	"education_platform_gin/internal/pkg/config"
	"education_platform_gin/internal/pkg/database"
	"education_platform_gin/internal/pkg/seed"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title           Educational Platform API
// @version         2.1
// @description     Full-featured Learning Management System API with JWT authentication, RBAC, courses, curriculum, assignments, quizzes, submissions, evaluations, and progress tracking
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter the token with the `Bearer ` prefix, e.g. "Bearer abcde12345"

// @tag.name auth
// @tag.description Authentication - Register, Login, Refresh Token
// @tag.name users
// @tag.description User profile and account management
// @tag.name Course
// @tag.description Course CRUD, enrollment, progress
// @tag.name Enrollment
// @tag.description Course enrollment and my enrollments
// @tag.name Curriculum
// @tag.description Curriculum items and course structure
// @tag.name Section
// @tag.description Course sections
// @tag.name Lesson
// @tag.description Lessons
// @tag.name Assignment
// @tag.description Assignments and submissions
// @tag.name Submission
// @tag.description Assignment submissions
// @tag.name Quiz
// @tag.description Quizzes
// @tag.name Quiz Attempt
// @tag.description Quiz attempts
// @tag.name Question
// @tag.description Quiz questions
// @tag.name Evaluation
// @tag.description Rubric criteria, evaluations, peer reviews
// @tag.name Progress
// @tag.description Learning progress tracking
// @tag.name Admin
// @tag.description Admin management - Admins, Super Admins, Admin profile
// @tag.name admin
// @tag.description Admin user management - List, Update, Delete users
// @tag.name SuperAdmin
// @tag.description Super Admin management
// @tag.name Instructor
// @tag.description Instructor registration and profile
// @tag.name Learner
// @tag.description Learner registration and profile

func main() {
	// Load configuration
	config.LoadConfig()

	// Set Gin mode
	gin.SetMode(config.AppConfig.Server.Mode)

	// Connect to database
	if err := database.Connect(); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	// Auto migrate all models
	if err := database.AutoMigrate(
		// User management models
		&user.User{},
		&admin.Admin{},
		&admin.SuperAdmin{},
		&instructor.Instructor{},
		&learner.Learner{},
		// Course models
		&course.Course{},
		&course.CourseEnrollment{},
		// Curriculum module (items linking)
		&curriculum.CurriculumItem{},
		// Section module
		&section.Section{},
		// Lesson module
		&lesson.Lesson{},
		// Assignment module
		&assignment.Assignment{},
		// Submission module
		&submission.AssignmentSubmission{},
		// Quiz module
		&quiz.Quiz{},
		&quiz.QuizAttempt{},
		// Question module
		&question.Question{},
		// Evaluation module
		&evaluation.RubricCriteria{},
		&evaluation.SubmissionEvaluation{},
		&evaluation.PeerReview{},
		// Progress module
		&progress.CurriculumItemProgress{},
		&progress.CourseProgress{},
	); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}
	log.Println("Database migration completed")

	// Seed super admin
	if err := seed.SeedSuperAdmin(); err != nil {
		log.Printf("Warning: Failed to seed super admin: %v", err)
	}

	// Initialize Gin router
	r := gin.Default()

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Server is running",
		})
	})

	// Swagger documentation
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API v1 routes
	v1 := r.Group("/api/v1")
	{
		// User module (auth + user management)
		user.RegisterRoutes(v1)

		// Admin module
		admin.RegisterRoutes(v1)

		// Instructor module (public + protected routes)
		instructor.RegisterRoutes(v1)

		// Learner module (public + protected routes)
		learner.RegisterRoutes(v1)

		// Course management module
		course.RegisterRoutes(v1)

		// Curriculum module (aggregated view of sections and lessons)
		curriculum.RegisterRoutes(v1)

		// Section module (separate from curriculum)
		section.RegisterRoutes(v1)

		// Lesson module (separate from curriculum)
		lesson.RegisterRoutes(v1)

		// Assignment module
		assignment.RegisterRoutes(v1)

		// Submission module (separate from assignment)
		submission.RegisterRoutes(v1)

		// Quiz module
		quiz.RegisterRoutes(v1)

		// Question module (separate from quiz)
		question.RegisterRoutes(v1)

		// Evaluation module (rubric, peer review)
		evaluation.RegisterRoutes(v1)

		// Progress module (curriculum item and course progress)
		progress.RegisterRoutes(v1)

		// Admin management routes for instructors and learners
		adminRoutes := v1.Group("/admin")
		instructor.RegisterAdminRoutes(adminRoutes)
		learner.RegisterAdminRoutes(adminRoutes)
		course.RegisterAdminRoutes(adminRoutes)
	}

	// Start server
	port := config.AppConfig.Server.Port
	log.Printf("Starting server on :%s", port)
	log.Printf("Swagger UI available at http://localhost:%s/swagger/index.html", port)

	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
