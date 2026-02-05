package assignment

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

type Service interface {
	// Assignment operations
	Create(req *CreateAssignmentRequest) (*AssignmentResponse, error)
	GetByID(id uuid.UUID) (*AssignmentResponse, error)
	GetByCourse(courseID uuid.UUID, page, limit int) (*PaginatedAssignmentsResponse, error)
	Update(id uuid.UUID, req *UpdateAssignmentRequest) (*AssignmentResponse, error)
	Delete(id uuid.UUID) error

	// Submission operations
	Submit(assignmentID, learnerID uuid.UUID, req *SubmitAssignmentRequest) (*SubmissionResponse, error)
	GetSubmission(id uuid.UUID) (*SubmissionResponse, error)
	GetSubmissionsByAssignment(assignmentID uuid.UUID, page, limit int) (*PaginatedSubmissionsResponse, error)
	GetMySubmissions(learnerID uuid.UUID, page, limit int) (*PaginatedSubmissionsResponse, error)
	Grade(submissionID, graderID uuid.UUID, req *GradeSubmissionRequest) (*SubmissionResponse, error)
}

type service struct {
	repo Repository
}

func NewService() Service {
	return &service{repo: NewRepository()}
}

// Assignment operations

func (s *service) Create(req *CreateAssignmentRequest) (*AssignmentResponse, error) {
	courseID, _ := uuid.Parse(req.CourseID)

	var sectionID, lessonID *uuid.UUID
	if req.SectionID != "" {
		id, _ := uuid.Parse(req.SectionID)
		sectionID = &id
	}
	if req.LessonID != "" {
		id, _ := uuid.Parse(req.LessonID)
		lessonID = &id
	}

	attachmentsJSON, _ := json.Marshal(req.Attachments)

	assignmentType := AssignmentType(req.Type)
	if assignmentType == "" {
		assignmentType = TypeFileUpload
	}

	maxScore := req.MaxScore
	if maxScore == 0 {
		maxScore = 100
	}

	passingScore := req.PassingScore
	if passingScore == 0 {
		passingScore = 60
	}

	maxAttempts := req.MaxAttempts
	if maxAttempts == 0 {
		maxAttempts = 1
	}

	assignment := &Assignment{
		CourseID:        courseID,
		SectionID:       sectionID,
		LessonID:        lessonID,
		Title:           req.Title,
		Description:     req.Description,
		Instructions:    req.Instructions,
		Type:            assignmentType,
		MaxScore:        maxScore,
		PassingScore:    passingScore,
		DueDate:         req.DueDate,
		AllowLateSubmit: req.AllowLateSubmit,
		LatePenalty:     req.LatePenalty,
		MaxAttempts:     maxAttempts,
		TimeLimit:       req.TimeLimit,
		Attachments:     string(attachmentsJSON),
	}

	if err := s.repo.Create(assignment); err != nil {
		return nil, err
	}

	return s.toAssignmentResponse(assignment), nil
}

func (s *service) GetByID(id uuid.UUID) (*AssignmentResponse, error) {
	assignment, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	return s.toAssignmentResponse(assignment), nil
}

func (s *service) GetByCourse(courseID uuid.UUID, page, limit int) (*PaginatedAssignmentsResponse, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit

	assignments, total, err := s.repo.GetByCourse(courseID, offset, limit)
	if err != nil {
		return nil, err
	}

	var responses []AssignmentResponse
	for _, a := range assignments {
		responses = append(responses, *s.toAssignmentResponse(&a))
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	return &PaginatedAssignmentsResponse{
		Assignments: responses,
		Total:       total,
		Page:        page,
		Limit:       limit,
		TotalPages:  totalPages,
	}, nil
}

func (s *service) Update(id uuid.UUID, req *UpdateAssignmentRequest) (*AssignmentResponse, error) {
	assignment, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Title != "" {
		assignment.Title = req.Title
	}
	if req.Description != "" {
		assignment.Description = req.Description
	}
	if req.Instructions != "" {
		assignment.Instructions = req.Instructions
	}
	if req.Type != "" {
		assignment.Type = AssignmentType(req.Type)
	}
	if req.MaxScore != nil {
		assignment.MaxScore = *req.MaxScore
	}
	if req.PassingScore != nil {
		assignment.PassingScore = *req.PassingScore
	}
	if req.DueDate != nil {
		assignment.DueDate = req.DueDate
	}
	if req.AllowLateSubmit != nil {
		assignment.AllowLateSubmit = *req.AllowLateSubmit
	}
	if req.LatePenalty != nil {
		assignment.LatePenalty = *req.LatePenalty
	}
	if req.MaxAttempts != nil {
		assignment.MaxAttempts = *req.MaxAttempts
	}
	if req.TimeLimit != nil {
		assignment.TimeLimit = *req.TimeLimit
	}
	if req.Attachments != nil {
		attachmentsJSON, _ := json.Marshal(req.Attachments)
		assignment.Attachments = string(attachmentsJSON)
	}
	if req.IsPublished != nil {
		assignment.IsPublished = *req.IsPublished
	}

	if err := s.repo.Update(assignment); err != nil {
		return nil, err
	}

	return s.toAssignmentResponse(assignment), nil
}

func (s *service) Delete(id uuid.UUID) error {
	return s.repo.Delete(id)
}

// Submission operations

func (s *service) Submit(assignmentID, learnerID uuid.UUID, req *SubmitAssignmentRequest) (*SubmissionResponse, error) {
	assignment, err := s.repo.GetByID(assignmentID)
	if err != nil {
		return nil, err
	}

	// Check attempt count
	attemptCount, _ := s.repo.GetSubmissionCount(assignmentID, learnerID)
	if int(attemptCount) >= assignment.MaxAttempts {
		return nil, ErrMaxAttemptsReached
	}

	// Check if late
	isLate := false
	if assignment.DueDate != nil && time.Now().After(*assignment.DueDate) {
		if !assignment.AllowLateSubmit {
			return nil, errors.New("deadline has passed")
		}
		isLate = true
	}

	filesJSON, _ := json.Marshal(req.Files)

	submission := &AssignmentSubmission{
		AssignmentID:  assignmentID,
		LearnerID:     learnerID,
		Content:       req.Content,
		FileURL:       req.FileURL,
		Files:         string(filesJSON),
		Status:        "submitted",
		AttemptNumber: int(attemptCount) + 1,
		IsLate:        isLate,
	}

	if err := s.repo.CreateSubmission(submission); err != nil {
		return nil, err
	}

	return s.toSubmissionResponse(submission), nil
}

func (s *service) GetSubmission(id uuid.UUID) (*SubmissionResponse, error) {
	submission, err := s.repo.GetSubmissionByID(id)
	if err != nil {
		return nil, err
	}
	return s.toSubmissionResponse(submission), nil
}

func (s *service) GetSubmissionsByAssignment(assignmentID uuid.UUID, page, limit int) (*PaginatedSubmissionsResponse, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit

	submissions, total, err := s.repo.GetSubmissionsByAssignment(assignmentID, offset, limit)
	if err != nil {
		return nil, err
	}

	var responses []SubmissionResponse
	for _, sub := range submissions {
		responses = append(responses, *s.toSubmissionResponse(&sub))
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	return &PaginatedSubmissionsResponse{
		Submissions: responses,
		Total:       total,
		Page:        page,
		Limit:       limit,
		TotalPages:  totalPages,
	}, nil
}

func (s *service) GetMySubmissions(learnerID uuid.UUID, page, limit int) (*PaginatedSubmissionsResponse, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit

	submissions, total, err := s.repo.GetSubmissionsByLearner(learnerID, offset, limit)
	if err != nil {
		return nil, err
	}

	var responses []SubmissionResponse
	for _, sub := range submissions {
		responses = append(responses, *s.toSubmissionResponse(&sub))
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	return &PaginatedSubmissionsResponse{
		Submissions: responses,
		Total:       total,
		Page:        page,
		Limit:       limit,
		TotalPages:  totalPages,
	}, nil
}

func (s *service) Grade(submissionID, graderID uuid.UUID, req *GradeSubmissionRequest) (*SubmissionResponse, error) {
	submission, err := s.repo.GetSubmissionByID(submissionID)
	if err != nil {
		return nil, err
	}

	submission.Score = &req.Score
	submission.Feedback = req.Feedback
	submission.Status = "graded"
	now := time.Now()
	submission.GradedAt = &now
	submission.GradedBy = &graderID

	if err := s.repo.UpdateSubmission(submission); err != nil {
		return nil, err
	}

	return s.toSubmissionResponse(submission), nil
}

// Helper functions

func (s *service) toAssignmentResponse(assignment *Assignment) *AssignmentResponse {
	var attachments []FileInfo
	json.Unmarshal([]byte(assignment.Attachments), &attachments)

	return &AssignmentResponse{
		ID:              assignment.ID,
		CourseID:        assignment.CourseID,
		SectionID:       assignment.SectionID,
		LessonID:        assignment.LessonID,
		Title:           assignment.Title,
		Description:     assignment.Description,
		Instructions:    assignment.Instructions,
		Type:            assignment.Type,
		MaxScore:        assignment.MaxScore,
		PassingScore:    assignment.PassingScore,
		DueDate:         assignment.DueDate,
		AllowLateSubmit: assignment.AllowLateSubmit,
		LatePenalty:     assignment.LatePenalty,
		MaxAttempts:     assignment.MaxAttempts,
		TimeLimit:       assignment.TimeLimit,
		Attachments:     attachments,
		IsPublished:     assignment.IsPublished,
		Position:        assignment.Position,
		CreatedAt:       assignment.CreatedAt,
		UpdatedAt:       assignment.UpdatedAt,
	}
}

func (s *service) toSubmissionResponse(submission *AssignmentSubmission) *SubmissionResponse {
	var files []FileInfo
	json.Unmarshal([]byte(submission.Files), &files)

	return &SubmissionResponse{
		ID:            submission.ID,
		AssignmentID:  submission.AssignmentID,
		LearnerID:     submission.LearnerID,
		Content:       submission.Content,
		FileURL:       submission.FileURL,
		Files:         files,
		Score:         submission.Score,
		Feedback:      submission.Feedback,
		Status:        submission.Status,
		AttemptNumber: submission.AttemptNumber,
		IsLate:        submission.IsLate,
		SubmittedAt:   submission.SubmittedAt,
		GradedAt:      submission.GradedAt,
		GradedBy:      submission.GradedBy,
	}
}
