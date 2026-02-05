# User Management API

A production-ready RESTful API built with Go, Gin framework, PostgreSQL, and JWT authentication. This project follows a **modular architecture** pattern where each feature is self-contained.

## Features

- JWT Authentication (Access & Refresh tokens)
- Role-Based Access Control (RBAC) - Admin & User roles
- User CRUD operations
- Password hashing with bcrypt
- PostgreSQL with GORM ORM
- Auto database migrations
- Swagger/OpenAPI documentation
- Modular architecture pattern

## Engineering Workflow

For any new task or change, follow this order:

1. **Architecture** → Read [engineering/architecture/](engineering/architecture/) and [MODULE_ARCHITECTURE.md](MODULE_ARCHITECTURE.md)
2. **Task Assignment** → Create/assign in [engineering/tasks/](engineering/tasks/)
3. **Task Doing** → Implement with TDD and style guides
4. **Task Update** → Update status in [engineering/tasks/TASKS.md](engineering/tasks/TASKS.md)
5. **Review** → Self-review before considering done

See [engineering/README.md](engineering/README.md) for details.

## Project Structure

```
first_server/
├── main.go                          # Application entry point
├── docs/                            # Auto-generated Swagger documentation
├── engineering/                     # Architecture & task management
│   ├── README.md                    # Workflow overview
│   ├── architecture/                # Architecture docs
│   └── tasks/                       # Task assignment & tracking
├── internal/
│   ├── modules/                     # Feature modules (self-contained)
│   │   └── user/                    # User module
│   │       ├── model.go             # User entity/model
│   │       ├── dto.go               # Request/Response DTOs
│   │       ├── repository.go        # Data access layer
│   │       ├── service.go           # Business logic
│   │       ├── handler.go           # HTTP handlers
│   │       └── routes.go            # Route registration
│   ├── middleware/                  # Shared middleware
│   │   ├── auth.go                  # JWT authentication
│   │   └── rbac.go                  # Role-based access control
│   └── pkg/                         # Shared packages
│       ├── config/config.go         # Configuration management
│       ├── database/postgres.go     # Database connection
│       ├── jwt/jwt.go               # JWT utilities
│       ├── password/password.go     # Password hashing
│       └── response/response.go     # API response helpers
├── .env.example                     # Environment variables template
├── go.mod                           # Go module definition
└── go.sum                           # Dependency checksums
```

## Modular Architecture

This project follows a **modular/feature-based architecture**:

- **Modules** (`internal/modules/`): Each feature is a self-contained module with its own model, DTOs, repository, service, handler, and routes
- **Middleware** (`internal/middleware/`): Shared middleware used across modules
- **Packages** (`internal/pkg/`): Shared utilities and infrastructure code

### Adding a New Module

1. Create a new folder under `internal/modules/` (e.g., `internal/modules/product/`)
2. Add the following files:
   - `model.go` - Entity definition
   - `dto.go` - Request/Response DTOs
   - `repository.go` - Database operations
   - `service.go` - Business logic
   - `handler.go` - HTTP handlers with Swagger annotations
   - `routes.go` - Route registration function
3. Register routes in `main.go`:
   ```go
   product.RegisterRoutes(v1)
   ```

## Prerequisites

- Go 1.21 or higher
- PostgreSQL 12 or higher
- [Swag](https://github.com/swaggo/swag) for Swagger docs generation

## Installation

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd first_server
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Set up environment variables**
   ```bash
   cp .env.example .env
   ```
   Edit `.env` with your configuration:
   ```env
   PORT=8080
   GIN_MODE=debug
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=yourpassword
   DB_NAME=gin_users
   JWT_SECRET=your-super-secret-key-change-in-production
   JWT_EXPIRY_HOURS=24
   JWT_REFRESH_EXPIRY_HOURS=168
   ```

4. **Create PostgreSQL database**
   ```sql
   CREATE DATABASE gin_users;
   ```

5. **Install Swag CLI (for Swagger docs)**
   ```bash
   go install github.com/swaggo/swag/cmd/swag@latest
   ```

6. **Generate Swagger documentation**
   ```bash
   swag init --parseInternal
   ```
   Use `--parseInternal` to include handlers in `internal/modules/`. After changing API docs, rebuild and restart the server, then hard-refresh the browser (Ctrl+Shift+R) to see updates.

## Running the Application

### Development
```bash
go run main.go
```

### Production
```bash
# Build
go build -o server .

# Run
GIN_MODE=release ./server
```

## API Documentation

Once the server is running, access the Swagger UI at:
```
http://localhost:8080/swagger/index.html
```

**Note:** Swagger UI shows all modules (auth, Course, Assignment, Curriculum, Quiz, etc.). If you don't see updates:
1. Run `swag init --parseInternal` and rebuild
2. Restart the server
3. Hard-refresh the browser (Ctrl+Shift+R) to clear cache

## API Endpoints

### Authentication
| Method | Endpoint                | Description          |
| ------ | ----------------------- | -------------------- |
| POST   | `/api/v1/auth/register` | Register new user    |
| POST   | `/api/v1/auth/login`    | User login           |
| POST   | `/api/v1/auth/refresh`  | Refresh access token |

### User (Protected)
| Method | Endpoint                    | Description              |
| ------ | --------------------------- | ------------------------ |
| GET    | `/api/v1/users/me`          | Get current user profile |
| PUT    | `/api/v1/users/me`          | Update profile           |
| PUT    | `/api/v1/users/me/password` | Change password          |
| DELETE | `/api/v1/users/me`          | Deactivate account       |

### Admin (Admin Only)
| Method | Endpoint                           | Description                |
| ------ | ---------------------------------- | -------------------------- |
| GET    | `/api/v1/admin/users`              | List all users (paginated) |
| GET    | `/api/v1/admin/users/:id`          | Get user by ID             |
| PUT    | `/api/v1/admin/users/:id`          | Update user                |
| PUT    | `/api/v1/admin/users/:id/role`     | Change user role           |
| DELETE | `/api/v1/admin/users/:id`          | Delete user                |
| POST   | `/api/v1/admin/users/:id/activate` | Reactivate user            |

## Authentication

The API uses JWT Bearer token authentication. Include the token in the Authorization header:
```
Authorization: Bearer <your-access-token>
```

### Token Flow
1. Register or login to receive `access_token` and `refresh_token`
2. Use `access_token` for API requests (expires in 24 hours)
3. Use `refresh_token` to get new tokens when expired (expires in 7 days)

## Example Requests

### Register
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123",
    "first_name": "John",
    "last_name": "Doe"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123"
  }'
```

### Get Profile
```bash
curl -X GET http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer <access-token>"
```

## Development

### Regenerate Swagger Docs
After modifying handler annotations:
```bash
swag init --parseInternal
```

### Run Tests
```bash
go test ./...
```

### Code Formatting
```bash
go fmt ./...
```

## License

MIT License - see [LICENSE](LICENSE) for details.
