package course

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

// CreateCourse godoc
// @Summary Create a new course
// @Description Create a new course (Instructor only)
// @Tags Course
// @Accept json
// @Produce json
// @Param request body CreateCourseRequest true "Course details"
// @Success 201 {object} CourseResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /courses [post]
func (h *Handler) Create(c *gin.Context) {
	instructorID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req CreateCourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	course, err := h.service.Create(instructorID.(uuid.UUID), &req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, course)
}

// GetCourse godoc
// @Summary Get course by ID
// @Description Get course details by ID
// @Tags Course
// @Produce json
// @Param id path string true "Course ID"
// @Success 200 {object} CourseResponse
// @Failure 404 {object} response.Response
// @Router /courses/{id} [get]
func (h *Handler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid course ID")
		return
	}

	course, err := h.service.GetByID(id)
	if err != nil {
		if err == ErrCourseNotFound {
			response.Error(c, http.StatusNotFound, "Course not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, course)
}

// GetCourseBySlug godoc
// @Summary Get course by slug
// @Description Get course details by slug
// @Tags Course
// @Produce json
// @Param slug path string true "Course Slug"
// @Success 200 {object} CourseResponse
// @Failure 404 {object} response.Response
// @Router /courses/slug/{slug} [get]
func (h *Handler) GetBySlug(c *gin.Context) {
	slug := c.Param("slug")

	course, err := h.service.GetBySlug(slug)
	if err != nil {
		if err == ErrCourseNotFound {
			response.Error(c, http.StatusNotFound, "Course not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, course)
}

// GetAllCourses godoc
// @Summary Get all published courses
// @Description Get list of all published courses with filters
// @Tags Course
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Param category query string false "Category filter"
// @Param level query string false "Level filter" Enums(beginner, intermediate, advanced)
// @Param search query string false "Search term"
// @Param sort_by query string false "Sort by" Enums(newest, popular, rating, price)
// @Success 200 {object} PaginatedCoursesResponse
// @Router /courses [get]
func (h *Handler) GetAll(c *gin.Context) {
	var filter CourseFilterQuery
	if err := c.ShouldBindQuery(&filter); err != nil {
		response.ValidationError(c, err)
		return
	}

	courses, err := h.service.GetPublished(&filter)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, courses)
}

// GetMyCourses godoc
// @Summary Get my courses
// @Description Get courses created by the instructor
// @Tags Course
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} PaginatedCoursesResponse
// @Security BearerAuth
// @Router /courses/my-courses [get]
func (h *Handler) GetMyCourses(c *gin.Context) {
	instructorID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	courses, err := h.service.GetByInstructor(instructorID.(uuid.UUID), page, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, courses)
}

// UpdateCourse godoc
// @Summary Update course
// @Description Update course details (Instructor only)
// @Tags Course
// @Accept json
// @Produce json
// @Param id path string true "Course ID"
// @Param request body UpdateCourseRequest true "Update details"
// @Success 200 {object} CourseResponse
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /courses/{id} [put]
func (h *Handler) Update(c *gin.Context) {
	instructorID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid course ID")
		return
	}

	var req UpdateCourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	course, err := h.service.Update(id, instructorID.(uuid.UUID), &req)
	if err != nil {
		if err == ErrCourseNotFound {
			response.Error(c, http.StatusNotFound, "Course not found or unauthorized")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, course)
}

// PublishCourse godoc
// @Summary Publish/Unpublish course
// @Description Update course status (Instructor only)
// @Tags Course
// @Accept json
// @Produce json
// @Param id path string true "Course ID"
// @Param request body PublishCourseRequest true "Status"
// @Success 200 {object} CourseResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /courses/{id}/status [patch]
func (h *Handler) UpdateStatus(c *gin.Context) {
	instructorID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid course ID")
		return
	}

	var req PublishCourseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	course, err := h.service.UpdateStatus(id, instructorID.(uuid.UUID), req.Status)
	if err != nil {
		if err == ErrCourseNotFound {
			response.Error(c, http.StatusNotFound, "Course not found or unauthorized")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, course)
}

// DeleteCourse godoc
// @Summary Delete course
// @Description Delete a course (Instructor only)
// @Tags Course
// @Produce json
// @Param id path string true "Course ID"
// @Success 200 {object} MessageResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /courses/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	instructorID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid course ID")
		return
	}

	if err := h.service.Delete(id, instructorID.(uuid.UUID)); err != nil {
		if err == ErrCourseNotFound {
			response.Error(c, http.StatusNotFound, "Course not found or unauthorized")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, MessageResponse{Message: "Course deleted successfully"})
}

// GetAllAdmin godoc
// @Summary Get all courses (Admin)
// @Description Get list of all courses with pagination (Admin/Super Admin only)
// @Tags Course
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} PaginatedCoursesResponse
// @Security BearerAuth
// @Router /admin/courses [get]
func (h *Handler) GetAllAdmin(c *gin.Context) {
	h.GetAll(c)
}

// DeleteAdmin godoc
// @Summary Delete course (Admin)
// @Description Delete a course (Admin/Super Admin only)
// @Tags Course
// @Produce json
// @Param id path string true "Course ID"
// @Success 200 {object} MessageResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /admin/courses/{id} [delete]
func (h *Handler) DeleteAdmin(c *gin.Context) {
	h.Delete(c)
}

// EnrollCourse godoc
// @Summary Enroll in course
// @Description Enroll learner in a course
// @Tags Enrollment
// @Produce json
// @Param id path string true "Course ID"
// @Success 201 {object} EnrollmentResponse
// @Failure 400 {object} response.Response
// @Failure 409 {object} response.Response
// @Security BearerAuth
// @Router /courses/{id}/enroll [post]
func (h *Handler) Enroll(c *gin.Context) {
	learnerID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	courseID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid course ID")
		return
	}

	enrollment, err := h.service.Enroll(courseID, learnerID.(uuid.UUID))
	if err != nil {
		if err == ErrCourseNotFound {
			response.Error(c, http.StatusNotFound, "Course not found")
			return
		}
		if err == ErrAlreadyEnrolled {
			response.Error(c, http.StatusConflict, "Already enrolled in this course")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusCreated, enrollment)
}

// UnenrollCourse godoc
// @Summary Unenroll from course
// @Description Unenroll learner from a course
// @Tags Enrollment
// @Produce json
// @Param id path string true "Course ID"
// @Success 200 {object} MessageResponse
// @Failure 404 {object} response.Response
// @Security BearerAuth
// @Router /courses/{id}/unenroll [delete]
func (h *Handler) Unenroll(c *gin.Context) {
	learnerID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	courseID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid course ID")
		return
	}

	if err := h.service.Unenroll(courseID, learnerID.(uuid.UUID)); err != nil {
		if err == ErrEnrollmentNotFound {
			response.Error(c, http.StatusNotFound, "Not enrolled in this course")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, MessageResponse{Message: "Unenrolled successfully"})
}

// GetMyEnrollments godoc
// @Summary Get my enrollments
// @Description Get learner's enrolled courses
// @Tags Enrollment
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} PaginatedEnrollmentsResponse
// @Security BearerAuth
// @Router /enrollments/my-courses [get]
func (h *Handler) GetMyEnrollments(c *gin.Context) {
	learnerID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	enrollments, err := h.service.GetMyEnrollments(learnerID.(uuid.UUID), page, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, enrollments)
}

// GetCourseEnrollments godoc
// @Summary Get course enrollments
// @Description Get all enrollments for a course (Instructor only)
// @Tags Enrollment
// @Produce json
// @Param id path string true "Course ID"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} PaginatedEnrollmentsResponse
// @Security BearerAuth
// @Router /courses/{id}/enrollments [get]
func (h *Handler) GetCourseEnrollments(c *gin.Context) {
	courseID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid course ID")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	enrollments, err := h.service.GetCourseEnrollments(courseID, page, limit)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, enrollments)
}

// UpdateProgress godoc
// @Summary Update course progress
// @Description Update learner's course progress
// @Tags Enrollment
// @Accept json
// @Produce json
// @Param id path string true "Course ID"
// @Param request body UpdateProgressRequest true "Progress details"
// @Success 200 {object} EnrollmentResponse
// @Failure 400 {object} response.Response
// @Security BearerAuth
// @Router /courses/{id}/progress [patch]
func (h *Handler) UpdateProgress(c *gin.Context) {
	learnerID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	courseID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid course ID")
		return
	}

	var req UpdateProgressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	enrollment, err := h.service.UpdateProgress(courseID, learnerID.(uuid.UUID), &req)
	if err != nil {
		if err == ErrEnrollmentNotFound {
			response.Error(c, http.StatusNotFound, "Not enrolled in this course")
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, enrollment)
}

// CheckEnrollment godoc
// @Summary Check enrollment status
// @Description Check if learner is enrolled in a course
// @Tags Enrollment
// @Produce json
// @Param id path string true "Course ID"
// @Success 200 {object} map[string]bool
// @Security BearerAuth
// @Router /courses/{id}/check-enrollment [get]
func (h *Handler) CheckEnrollment(c *gin.Context) {
	learnerID, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	courseID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid course ID")
		return
	}

	enrolled, err := h.service.IsEnrolled(courseID, learnerID.(uuid.UUID))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, http.StatusOK, gin.H{"enrolled": enrolled})
}
