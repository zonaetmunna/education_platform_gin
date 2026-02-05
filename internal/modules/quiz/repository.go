package quiz

import (
	"education_platform_gin/internal/pkg/database"

	"github.com/google/uuid"
)

type Repository interface {
	// Quiz
	CreateQuiz(quiz *Quiz) error
	GetQuizByID(id uuid.UUID) (*Quiz, error)
	GetQuizzesByCourse(courseID uuid.UUID, page, limit int) ([]Quiz, int64, error)
	GetQuizzesBySection(sectionID uuid.UUID) ([]Quiz, error)
	GetQuizzesByLesson(lessonID uuid.UUID) ([]Quiz, error)
	UpdateQuiz(quiz *Quiz) error
	DeleteQuiz(id uuid.UUID) error

	// Question
	CreateQuestion(question *Question) error
	GetQuestionByID(id uuid.UUID) (*Question, error)
	GetQuestionsByQuiz(quizID uuid.UUID) ([]Question, error)
	UpdateQuestion(question *Question) error
	DeleteQuestion(id uuid.UUID) error
	CountQuestionsByQuiz(quizID uuid.UUID) (int64, error)
	GetTotalPointsByQuiz(quizID uuid.UUID) (int, error)

	// Quiz Attempt
	CreateAttempt(attempt *QuizAttempt) error
	GetAttemptByID(id uuid.UUID) (*QuizAttempt, error)
	GetAttemptsByQuiz(quizID uuid.UUID, page, limit int) ([]QuizAttempt, int64, error)
	GetAttemptsByLearner(learnerID uuid.UUID, page, limit int) ([]QuizAttempt, int64, error)
	GetAttemptsByQuizAndLearner(quizID, learnerID uuid.UUID) ([]QuizAttempt, error)
	CountAttemptsByQuizAndLearner(quizID, learnerID uuid.UUID) (int64, error)
	UpdateAttempt(attempt *QuizAttempt) error
}

type repository struct{}

func NewRepository() Repository {
	return &repository{}
}

// Quiz methods

func (r *repository) CreateQuiz(quiz *Quiz) error {
	return database.DB.Create(quiz).Error
}

func (r *repository) GetQuizByID(id uuid.UUID) (*Quiz, error) {
	var quiz Quiz
	err := database.DB.First(&quiz, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &quiz, nil
}

func (r *repository) GetQuizzesByCourse(courseID uuid.UUID, page, limit int) ([]Quiz, int64, error) {
	var quizzes []Quiz
	var total int64

	offset := (page - 1) * limit

	database.DB.Model(&Quiz{}).Where("course_id = ?", courseID).Count(&total)

	err := database.DB.Where("course_id = ?", courseID).
		Order("position ASC, created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&quizzes).Error

	return quizzes, total, err
}

func (r *repository) GetQuizzesBySection(sectionID uuid.UUID) ([]Quiz, error) {
	var quizzes []Quiz
	err := database.DB.Where("section_id = ?", sectionID).
		Order("position ASC").
		Find(&quizzes).Error
	return quizzes, err
}

func (r *repository) GetQuizzesByLesson(lessonID uuid.UUID) ([]Quiz, error) {
	var quizzes []Quiz
	err := database.DB.Where("lesson_id = ?", lessonID).
		Order("position ASC").
		Find(&quizzes).Error
	return quizzes, err
}

func (r *repository) UpdateQuiz(quiz *Quiz) error {
	return database.DB.Save(quiz).Error
}

func (r *repository) DeleteQuiz(id uuid.UUID) error {
	return database.DB.Delete(&Quiz{}, "id = ?", id).Error
}

// Question methods

func (r *repository) CreateQuestion(question *Question) error {
	return database.DB.Create(question).Error
}

func (r *repository) GetQuestionByID(id uuid.UUID) (*Question, error) {
	var question Question
	err := database.DB.First(&question, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &question, nil
}

func (r *repository) GetQuestionsByQuiz(quizID uuid.UUID) ([]Question, error) {
	var questions []Question
	err := database.DB.Where("quiz_id = ?", quizID).
		Order("position ASC").
		Find(&questions).Error
	return questions, err
}

func (r *repository) UpdateQuestion(question *Question) error {
	return database.DB.Save(question).Error
}

func (r *repository) DeleteQuestion(id uuid.UUID) error {
	return database.DB.Delete(&Question{}, "id = ?", id).Error
}

func (r *repository) CountQuestionsByQuiz(quizID uuid.UUID) (int64, error) {
	var count int64
	err := database.DB.Model(&Question{}).Where("quiz_id = ?", quizID).Count(&count).Error
	return count, err
}

func (r *repository) GetTotalPointsByQuiz(quizID uuid.UUID) (int, error) {
	var total int
	err := database.DB.Model(&Question{}).
		Where("quiz_id = ?", quizID).
		Select("COALESCE(SUM(points), 0)").
		Scan(&total).Error
	return total, err
}

// Quiz Attempt methods

func (r *repository) CreateAttempt(attempt *QuizAttempt) error {
	return database.DB.Create(attempt).Error
}

func (r *repository) GetAttemptByID(id uuid.UUID) (*QuizAttempt, error) {
	var attempt QuizAttempt
	err := database.DB.First(&attempt, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &attempt, nil
}

func (r *repository) GetAttemptsByQuiz(quizID uuid.UUID, page, limit int) ([]QuizAttempt, int64, error) {
	var attempts []QuizAttempt
	var total int64

	offset := (page - 1) * limit

	database.DB.Model(&QuizAttempt{}).Where("quiz_id = ?", quizID).Count(&total)

	err := database.DB.Where("quiz_id = ?", quizID).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&attempts).Error

	return attempts, total, err
}

func (r *repository) GetAttemptsByLearner(learnerID uuid.UUID, page, limit int) ([]QuizAttempt, int64, error) {
	var attempts []QuizAttempt
	var total int64

	offset := (page - 1) * limit

	database.DB.Model(&QuizAttempt{}).Where("learner_id = ?", learnerID).Count(&total)

	err := database.DB.Where("learner_id = ?", learnerID).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&attempts).Error

	return attempts, total, err
}

func (r *repository) GetAttemptsByQuizAndLearner(quizID, learnerID uuid.UUID) ([]QuizAttempt, error) {
	var attempts []QuizAttempt
	err := database.DB.Where("quiz_id = ? AND learner_id = ?", quizID, learnerID).
		Order("attempt_number DESC").
		Find(&attempts).Error
	return attempts, err
}

func (r *repository) CountAttemptsByQuizAndLearner(quizID, learnerID uuid.UUID) (int64, error) {
	var count int64
	err := database.DB.Model(&QuizAttempt{}).
		Where("quiz_id = ? AND learner_id = ?", quizID, learnerID).
		Count(&count).Error
	return count, err
}

func (r *repository) UpdateAttempt(attempt *QuizAttempt) error {
	return database.DB.Save(attempt).Error
}
