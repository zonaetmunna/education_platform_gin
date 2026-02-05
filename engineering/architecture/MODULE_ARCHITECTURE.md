# Module Architecture Documentation

## Overview

This educational platform follows a **module-based architecture** where each entity has its own separate, independent module. This provides better separation of concerns, maintainability, and scalability.

## Module Structure Tree

```
modules/
├── user/               - User authentication and management
├── admin/              - Admin and super admin functionality
├── instructor/         - Instructor-specific features
├── learner/            - Learner-specific features
├── course/             - Course management
├── curriculum/         - Aggregated view of curriculum structure
├── section/            - Course sections (separate module)
├── lesson/             - Individual lessons and progress (separate module)
├── assignment/         - Assignment definitions
├── submission/         - Assignment submissions (separate module)
├── quiz/               - Quiz definitions and attempts
├── question/           - Quiz questions (separate module)
└── evaluation/         - Rubric criteria, evaluations, and peer reviews
```

## Module Details

### 1. User Management Modules

#### user/
- **Purpose**: Authentication, user management, profiles
- **Key Files**: model.go, handler.go, service.go, repository.go, routes.go
- **Main Models**: User
- **Endpoints**: `/api/v1/users/*`

#### admin/
- **Purpose**: Admin and super admin functionality
- **Models**: Admin, SuperAdmin
- **Endpoints**: `/api/v1/admin/*`

#### instructor/
- **Purpose**: Instructor-specific operations
- **Models**: Instructor
- **Endpoints**: `/api/v1/instructors/*`

#### learner/
- **Purpose**: Learner-specific operations
- **Models**: Learner
- **Endpoints**: `/api/v1/learners/*`

---

### 2. Course & Curriculum Modules

#### course/
- **Purpose**: Course creation, management, and enrollment
- **Models**: Course, CourseEnrollment
- **Key Features**:
  - Course CRUD operations
  - Course enrollment/unenrollment
  - Progress tracking
  - Course statistics
- **Endpoints**: `/api/v1/courses/*`

#### curriculum/
- **Purpose**: Aggregated view of course curriculum structure
- **Key Features**:
  - Full curriculum retrieval (sections with lessons)
  - Hierarchical course structure
- **Endpoints**: `/api/v1/curriculum/*`
- **Note**: This module orchestrates section and lesson modules

#### section/
- **Purpose**: Course sections/modules management
- **Models**: Section
- **Key Features**:
  - Section CRUD operations
  - Section reordering
  - Section publishing
- **Endpoints**: 
  - `/api/v1/sections/*`
  - `/api/v1/courses/:course_id/sections`

#### lesson/
- **Purpose**: Individual lesson management and progress tracking
- **Models**: Lesson, LessonProgress
- **Key Features**:
  - Lesson CRUD operations
  - Multiple content types (video, text, pdf, etc.)
  - Progress tracking
  - Lesson completion
  - Watch time tracking
- **Endpoints**:
  - `/api/v1/lessons/*`
  - `/api/v1/sections/:section_id/lessons`
  - `/api/v1/courses/:course_id/lessons`
  - `/api/v1/courses/:course_id/progress`

---

### 3. Assignment & Submission Modules

#### assignment/
- **Purpose**: Assignment definitions and management
- **Models**: Assignment
- **Key Features**:
  - Assignment CRUD operations
  - Assignment types (file, text, code, project)
  - Due dates and late submissions
  - Max attempts
- **Endpoints**: `/api/v1/assignments/*`

#### submission/
- **Purpose**: Learner submissions for assignments
- **Models**: AssignmentSubmission
- **Key Features**:
  - Submit assignments
  - Multiple attempts tracking
  - Submission status (submitted, graded, returned)
  - File attachments
  - Grading
- **Endpoints**:
  - `/api/v1/submissions/*`
  - `/api/v1/assignments/:assignment_id/submissions`
  - `/api/v1/assignments/:assignment_id/my-submissions`

---

### 4. Quiz & Question Modules

#### quiz/
- **Purpose**: Quiz definitions and attempt tracking
- **Models**: Quiz, QuizAttempt
- **Key Features**:
  - Quiz CRUD operations
  - Quiz settings (time limit, max attempts, passing score)
  - Shuffle questions/options
  - Quiz attempts tracking
  - Auto-grading
- **Endpoints**:
  - `/api/v1/quizzes/*`
  - `/api/v1/courses/:course_id/quizzes`
  - `/api/v1/quiz-attempts/*`

#### question/
- **Purpose**: Quiz question management
- **Models**: Question
- **Question Types**:
  - Multiple Choice
  - True/False
  - Short Answer
  - Fill in the Blank
- **Key Features**:
  - Question CRUD operations
  - Bulk question creation
  - Points assignment
  - Question ordering
- **Endpoints**:
  - `/api/v1/questions/*`
  - `/api/v1/quizzes/:quiz_id/questions`

---

### 5. Evaluation Module

#### evaluation/
- **Purpose**: Assessment rubrics, detailed evaluations, and peer reviews
- **Models**: RubricCriteria, SubmissionEvaluation, PeerReview
- **Key Features**:
  - Rubric criteria management
  - Weighted scoring
  - Detailed submission evaluations
  - Peer review system
  - Anonymous reviews
  - Rating aggregation
- **Endpoints**:
  - `/api/v1/evaluation/criteria/*`
  - `/api/v1/evaluation/evaluations/*`
  - `/api/v1/evaluation/peer-reviews/*`
  - `/api/v1/assignments/:assignment_id/criteria`
  - `/api/v1/submissions/:submission_id/evaluations`
  - `/api/v1/submissions/:submission_id/peer-reviews`

---

## Module Relationships

### Hierarchy

```
Course
  ├── Section (multiple)
  │     ├── Lesson (multiple)
  │     ├── Assignment (multiple)
  │     └── Quiz (multiple)
  │           └── Question (multiple)
  │
  ├── Assignment (multiple)
  │     ├── Submission (multiple)
  │     │     ├── SubmissionEvaluation (multiple)
  │     │     └── PeerReview (multiple)
  │     └── RubricCriteria (multiple)
  │
  └── Enrollment (multiple learners)
```

### Cross-Module Dependencies

1. **Curriculum** → Section, Lesson
2. **Assignment** ← Submission
3. **Quiz** ← Question
4. **Submission** ← Evaluation
5. **Evaluation** → RubricCriteria, SubmissionEvaluation, PeerReview

---

## API Endpoint Summary

### Course Structure
- `GET /api/v1/curriculum/courses/:course_id` - Full curriculum
- `GET /api/v1/courses/:course_id/sections` - Course sections
- `GET /api/v1/sections/:section_id/lessons` - Section lessons
- `GET /api/v1/courses/:course_id/lessons` - All course lessons

### Content Management (Instructor)
- `POST /api/v1/sections` - Create section
- `POST /api/v1/lessons` - Create lesson
- `POST /api/v1/assignments` - Create assignment
- `POST /api/v1/quizzes` - Create quiz
- `POST /api/v1/questions` - Create question
- `POST /api/v1/questions/bulk` - Bulk create questions

### Learner Activities
- `POST /api/v1/submissions` - Submit assignment
- `POST /api/v1/quiz-attempts/start` - Start quiz
- `POST /api/v1/quiz-attempts/:id/submit` - Submit quiz
- `PATCH /api/v1/lessons/:id/progress` - Update lesson progress
- `POST /api/v1/evaluation/peer-reviews` - Submit peer review

### Grading & Evaluation (Instructor)
- `PATCH /api/v1/submissions/:id/grade` - Grade submission
- `POST /api/v1/evaluation/criteria` - Create rubric criteria
- `POST /api/v1/evaluation/evaluations` - Create detailed evaluation
- `GET /api/v1/submissions/:submission_id/evaluations` - View evaluations

---

## Database Schema

### Core Tables

| Module     | Tables                                                |
| ---------- | ----------------------------------------------------- |
| user       | users                                                 |
| admin      | admins, super_admins                                  |
| instructor | instructors                                           |
| learner    | learners                                              |
| course     | courses, course_enrollments                           |
| section    | sections                                              |
| lesson     | lessons, lesson_progress                              |
| assignment | assignments                                           |
| submission | assignment_submissions                                |
| quiz       | quizzes, quiz_attempts                                |
| question   | questions                                             |
| evaluation | rubric_criteria, submission_evaluations, peer_reviews |

### Foreign Key Relationships

- Section → Course (course_id)
- Lesson → Section, Course (section_id, course_id)
- Assignment → Course, Section, Lesson (optional)
- Submission → Assignment, Learner
- Quiz → Course, Section, Lesson (optional)
- Question → Quiz
- QuizAttempt → Quiz, Learner
- RubricCriteria → Assignment
- SubmissionEvaluation → Submission, RubricCriteria
- PeerReview → Submission, Learner (reviewer)

---

## Benefits of Separated Modules

### 1. **Separation of Concerns**
- Each module handles one specific domain
- Clear boundaries and responsibilities
- Easier to understand and maintain

### 2. **Independent Development**
- Teams can work on different modules simultaneously
- Module updates don't affect others
- Easier to add new features

### 3. **Reusability**
- Modules can be reused in different contexts
- Services can be composed together
- Flexible architecture

### 4. **Testability**
- Each module can be tested independently
- Mock dependencies easily
- Better test coverage

### 5. **Scalability**
- Modules can be scaled independently
- Easier to move to microservices if needed
- Better performance optimization

### 6. **Maintainability**
- Easier to locate and fix bugs
- Clear code organization
- Better documentation

---

## Module Development Guidelines

### Creating a New Module

1. **Create directory structure**:
```
internal/modules/new_module/
├── model.go       # Database models
├── dto.go         # Request/Response DTOs
├── repository.go  # Database operations
├── service.go     # Business logic
├── handler.go     # HTTP handlers
└── routes.go      # Route definitions
```

2. **Define models with GORM tags**
3. **Implement repository interface**
4. **Implement service interface with business logic**
5. **Create handlers for HTTP endpoints**
6. **Register routes with middleware**
7. **Add to main.go migrations and route registration**
8. **Write tests for all layers**
9. **Update documentation**

---

## Best Practices

1. **Always use interfaces** for services and repositories
2. **Keep DTOs separate** from models
3. **Use UUID** for primary keys
4. **Implement soft deletes** with GORM DeletedAt
5. **Add proper validation** using binding tags
6. **Handle errors gracefully**
7. **Use middleware** for authentication and authorization
8. **Document all endpoints** with Swagger annotations
9. **Write comprehensive tests**
10. **Follow consistent naming conventions**

---

## Security

### Role-Based Access Control

| Role        | Permissions                             |
| ----------- | --------------------------------------- |
| Super Admin | Full system access                      |
| Admin       | Manage users, courses, content          |
| Instructor  | Manage own courses, grade assignments   |
| Learner     | View content, submit work, take quizzes |

### Middleware Chain

```
Request → AuthMiddleware → RoleRequired → Handler
```

---

## Performance Optimization

1. **Database Indexing**: All foreign keys are indexed
2. **Pagination**: Large result sets use pagination
3. **Soft Deletes**: GORM DeletedAt for data retention
4. **Connection Pooling**: Database connection pooling
5. **Lazy Loading**: Related data loaded on demand

---

## Future Enhancements

1. **Notification Module**: Real-time notifications
2. **Analytics Module**: Learning analytics and insights
3. **Discussion Module**: Forums and Q&A
4. **Certificate Module**: Course completion certificates
5. **Payment Module**: Course payments and subscriptions
6. **Media Module**: File upload and streaming
7. **Gamification Module**: Badges, points, leaderboards
8. **AI Module**: AI-powered recommendations and assistance

---

## Version History

- **v1.1.0** (2026-02-04): Module separation completed
  - Separated section, lesson, question, submission, evaluation modules
  - Added evaluation module with rubric and peer review
  - Updated curriculum module to orchestrate separated modules

- **v1.0.0** (2026-02-04): Initial implementation
  - Basic quiz handler and curriculum structure
  - Course, assignment, quiz modules integrated

---

## Contact & Support

For questions or support, please refer to the project documentation or contact the development team.
