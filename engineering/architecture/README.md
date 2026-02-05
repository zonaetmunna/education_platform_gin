# Architecture

This folder contains the architecture documentation for the first_server project.

## Overview

The first_server is an educational platform API built with **Gin** (Go) and **PostgreSQL**. It follows a **module-based architecture** with clear separation of concerns.

## Key Documents

| Document            | Location                                                     | Description                                         |
| ------------------- | ------------------------------------------------------------ | --------------------------------------------------- |
| Module Architecture | [../../MODULE_ARCHITECTURE.md](../../MODULE_ARCHITECTURE.md) | Full module structure, endpoints, and relationships |
| Main README         | [../../README.md](../../README.md)                           | Project setup and run instructions                  |

## Architecture Principles

1. **One module per entity** – Each domain entity (user, course, assignment, etc.) has its own module
2. **Consistent route params** – Use `:id` for path params to avoid Gin routing conflicts (e.g., `/assignments/:id`, not `:assignment_id`)
3. **No duplicate routes** – Each route is registered by exactly one module
4. **Layered structure** – Handler → Service → Repository per module

## Module Structure (per module)

```
module/
├── model.go      # GORM models
├── dto.go        # Request/Response DTOs
├── handler.go    # HTTP handlers
├── service.go    # Business logic
├── repository.go # Data access
└── routes.go     # Route registration
```

## Before Making Changes

1. Read [MODULE_ARCHITECTURE.md](../../MODULE_ARCHITECTURE.md) to understand the affected modules
2. Check for route conflicts (same path in multiple modules)
3. Follow the workflow: Architecture → Task Assignment → Task Doing → Task Update → Review
