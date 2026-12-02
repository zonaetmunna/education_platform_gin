# Education Platform API (Go + Gin)

A REST backend for a learning management system: courses, lessons, assignments, quizzes, grading and learner progress, with JWT auth and role-based access.

## What it does

- **Auth and roles:** register/login with JWT access and refresh tokens, bcrypt password hashing, and role-based access (`learner`, `instructor`, `admin`, `superadmin`, plus `user` and `guest`) enforced per route. A super admin is seeded on startup.
- **Course authoring:** instructors create courses, sections, lessons and an ordered curriculum (with reorder), and publish courses by status.
- **Enrollment:** learners enroll and unenroll; instructors and admins can view a course's enrollments.
- **Quizzes:** question banks (with bulk create and reorder), configurable time limits, and automatic scoring of attempts against a passing score (default 60%).
- **Assignments and evaluation:** learner submissions, instructor grading, rubric criteria, evaluations and peer reviews.
- **Progress tracking:** per-item and per-course progress, with a recalculate endpoint.
- **API docs:** Swagger UI generated from handler annotations.

## Architecture

Each feature is a self-contained module with the same layers:

```
HTTP request
   │
   ▼
Gin router ── middleware: AuthMiddleware (JWT) → RoleRequired(...)
   │
   ▼
handler.go     parse/validate DTOs, write JSON responses
   │
   ▼
service.go     business rules (scoring, enrollment, progress)
   │
   ▼
repository.go  GORM queries
   │
   ▼
PostgreSQL     (schema created by GORM AutoMigrate on startup)
```

Modules: `user`, `admin`, `instructor`, `learner`, `course`, `curriculum`, `section`, `lesson`, `assignment`, `submission`, `quiz`, `question`, `evaluation`, `progress`. Shared code (config, DB, JWT, password, response helpers, seed) lives in `internal/pkg/`.

## Tech stack

| Area | Technology |
|---|---|
| Language | Go 1.23 |
| HTTP | Gin |
| Database | PostgreSQL, GORM (`gorm.io/driver/postgres`) |
| Auth | `golang-jwt/jwt/v5`, bcrypt (`golang.org/x/crypto`) |
| API docs | swaggo/swag, gin-swagger |
| Config | godotenv |
| Testing | Go `testing`, testify |

## Key engineering decisions

- **Module-per-feature layout.** Every module has `model.go`, `dto.go`, `repository.go`, `service.go`, `handler.go`, `routes.go`, and registers itself with one call in `main.go`. Adding a feature does not touch other modules.
- **Authorization at the route level.** `RoleRequired("instructor", "admin", ...)` is attached per route, so the access rules can be read straight from each `routes.go`.
- **DTOs separate from models.** Request/response shapes are not GORM entities, so the database schema can change without breaking the API contract.
- **Consistent responses** through a shared `response` package.
- **Process docs.** `engineering/` holds the architecture notes, a task board and a changelog used to plan work.

## Project structure

```
main.go                     Entry point: config, DB, migrations, seed, routes
docs/                       Generated Swagger files (swag init)
engineering/                Architecture docs, tasks, changelog
internal/
  middleware/               auth.go (JWT), rbac.go (roles)
  modules/<feature>/        model, dto, repository, service, handler, routes
  pkg/                      config, database, jwt, password, response, seed
```

## Getting started

**Prerequisites:** Go 1.23+, PostgreSQL, and optionally the [swag](https://github.com/swaggo/swag) CLI.

```bash
go mod download
cp .env.example .env              # fill in your own values
createdb gin_users                # or: CREATE DATABASE gin_users;
go run main.go                    # http://localhost:8080
```

Swagger UI: `http://localhost:8080/swagger/index.html` · Health check: `GET /health`

Environment variables (from `.env.example`):

| Variable | Purpose |
|---|---|
| `PORT`, `GIN_MODE` | Server port and Gin mode (`debug` / `release`) |
| `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME` | PostgreSQL connection |
| `JWT_SECRET` | Token signing key (set a strong value) |
| `JWT_EXPIRY_HOURS`, `JWT_REFRESH_EXPIRY_HOURS` | Access / refresh token lifetimes |
| `SUPER_ADMIN_EMAIL`, `SUPER_ADMIN_PASSWORD`, `SUPER_ADMIN_FIRST_NAME`, `SUPER_ADMIN_LAST_NAME` | Seeded super admin account (set your own password) |

Other commands:

```bash
swag init --parseInternal         # regenerate Swagger docs after changing annotations
go test ./...                     # run tests
go build -o server . && GIN_MODE=release ./server
```

## API overview

All routes are under `/api/v1`. Send `Authorization: Bearer <access_token>` for protected routes.

| Area | Main endpoints | Who |
|---|---|---|
| Auth | `POST /auth/register`, `/auth/login`, `/auth/refresh` | Public |
| Profile | `GET/PUT/DELETE /users/me`, `PUT /users/me/password` | Signed in |
| Instructors / learners | `POST /instructors/register`, `POST /learners/register`, `GET/PUT /…/me`, `GET /learners/me/stats` | Public / owner |
| Courses | `GET /courses`, `GET /courses/slug/:slug`, `POST/PUT/DELETE /courses`, `PATCH /courses/:id/status` | Public / instructor |
| Enrollment | `POST /courses/:id/enroll`, `DELETE /courses/:id/unenroll`, `GET /enrollments/my-courses` | Learner |
| Content | `/sections`, `/lessons`, `/curriculum/items` (+ `PUT /curriculum/items/reorder`) | Instructor (read is public) |
| Quizzes | `POST /quizzes`, `PATCH /quizzes/:id/publish`, `/questions` (+ `/bulk`, `/reorder`) | Instructor |
| Quiz attempts | `POST /quiz-attempts/start`, `POST /quiz-attempts/:id/submit` | Learner |
| Assignments | `POST /assignments`, `POST /submissions`, `PATCH /submissions/:id/grade` | Instructor / learner |
| Evaluation | `/evaluation/criteria`, `/evaluation/evaluations`, `/evaluation/peer-reviews` | Instructor / learner |
| Progress | `GET /progress/my-progress`, `PATCH /progress/items/:id`, `POST /progress/courses/:id/recalculate` | Learner |
| Admin | `/admin/users`, `/admin/admins`, `/admin/super-admins`, `/admin/instructors/:id/verify`, `/admin/courses` | Admin / super admin |

The full list with request and response schemas is in Swagger (`docs/swagger.yaml`).

## Author

Built by Md. Zonaet Hossain Munna — [LinkedIn](https://www.linkedin.com/in/md-zonaet-hossain-munna-22b909216/)
