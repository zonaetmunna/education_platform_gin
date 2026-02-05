# Contributing Guidelines

Thank you for considering contributing to this project! This document outlines the process and guidelines for contributing.

## Code of Conduct

By participating in this project, you agree to maintain a respectful and inclusive environment for everyone.

## Getting Started

1. **Fork the repository**
2. **Clone your fork**
   ```bash
   git clone https://github.com/<your-username>/first_server.git
   cd first_server
   ```
3. **Set up the development environment** (see README.md)
4. **Create a feature branch**
   ```bash
   git checkout -b feature/your-feature-name
   ```

## Development Workflow

### 1. Code Style

- Follow Go's official style guidelines
- Run `go fmt ./...` before committing
- Run `go vet ./...` to check for issues
- Use meaningful variable and function names
- Add comments for exported functions and complex logic

### 2. Project Structure

When adding new features, follow the existing architecture:

```
internal/
├── config/         # Configuration only
├── database/       # Database connection only
├── models/         # Data models (GORM structs)
├── dto/            # Request/Response DTOs
├── repositories/   # Database operations (CRUD)
├── services/       # Business logic
├── handlers/       # HTTP handlers with Swagger annotations
├── middlewares/    # Auth, RBAC, logging, etc.
├── routes/         # Route definitions
└── utils/          # Helper functions
```

### 3. Adding a New Feature

1. **Create the model** in `internal/models/`
2. **Create DTOs** in `internal/dto/`
3. **Create repository** in `internal/repositories/`
4. **Create service** in `internal/services/`
5. **Create handler** with Swagger docs in `internal/handlers/`
6. **Register routes** in `internal/routes/`
7. **Update Swagger** with `swag init --parseInternal`

### 4. Writing Handlers

Include Swagger annotations:
```go
// CreateItem godoc
// @Summary Create a new item
// @Description Create a new item with the input payload
// @Tags items
// @Accept json
// @Produce json
// @Param request body dto.CreateItemRequest true "Item details"
// @Success 201 {object} utils.Response{data=dto.ItemResponse}
// @Failure 400 {object} utils.Response
// @Security BearerAuth
// @Router /api/v1/items [post]
func (h *ItemHandler) CreateItem(c *gin.Context) {
    // Implementation
}
```

### 5. Error Handling

Use the standard response helpers:
```go
utils.SuccessResponse(c, http.StatusOK, "Message", data)
utils.ErrorResponse(c, http.StatusBadRequest, "Error message")
utils.NotFoundResponse(c, "Resource not found")
utils.UnauthorizedResponse(c, "Invalid token")
utils.ForbiddenResponse(c, "Access denied")
utils.InternalErrorResponse(c, "Internal error")
```

## Commit Guidelines

### Commit Message Format

```
<type>(<scope>): <subject>

<body>

<footer>
```

### Types
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation changes
- `style`: Code style changes (formatting)
- `refactor`: Code refactoring
- `test`: Adding or updating tests
- `chore`: Maintenance tasks

### Examples
```
feat(auth): add password reset functionality

- Add forgot password endpoint
- Add reset password endpoint
- Add email service integration

Closes #123
```

```
fix(user): handle duplicate email error correctly

Return 409 Conflict instead of 500 Internal Server Error
when user tries to register with existing email.
```

## Pull Request Process

1. **Update documentation** if needed
2. **Add/update tests** for new functionality
3. **Run all tests** and ensure they pass
   ```bash
   go test ./...
   ```
4. **Update Swagger docs** if API changed
   ```bash
   swag init --parseInternal
   ```
5. **Create Pull Request** with:
   - Clear title describing the change
   - Description of what and why
   - Reference to related issues

### PR Checklist

- [ ] Code follows project style guidelines
- [ ] Self-review completed
- [ ] Comments added for complex logic
- [ ] Documentation updated
- [ ] Tests added/updated
- [ ] All tests passing
- [ ] Swagger docs updated (if API changed)

## Testing

### Running Tests
```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific package tests
go test ./internal/services/...
```

### Writing Tests

Place tests in the same package with `_test.go` suffix:
```
internal/services/
├── user_service.go
└── user_service_test.go
```

## Reporting Issues

### Bug Reports

Include:
- Go version (`go version`)
- OS and version
- Steps to reproduce
- Expected behavior
- Actual behavior
- Error messages/logs

### Feature Requests

Include:
- Use case description
- Proposed solution
- Alternative solutions considered

## Questions?

Open a discussion or issue if you have questions about contributing.

Thank you for contributing!
