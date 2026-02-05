# Engineering Workflow

This folder contains **architecture documentation** and **task management** for the first_server project. Follow this workflow when working on any feature or change.

## Workflow Order

When you have a task or request, follow these steps **in order**:

```
1. Architecture → 2. Task Assignment → 3. Task Doing → 4. Task Update → 5. Review
```

### 1. Architecture First
- **Location**: [architecture/](./architecture/)
- **Purpose**: Understand the system design, module structure, and conventions before making changes
- **Action**: Read the architecture docs to understand where your changes fit and how they impact other modules

### 2. Task Assignment
- **Location**: [tasks/](./tasks/)
- **Purpose**: Create or pick a task, assign it, and define acceptance criteria
- **Action**: Create a task file, assign owner, set priority, and define what "done" looks like

### 3. Task Doing
- **Purpose**: Implement the task following TDD, style guides, and architecture
- **Action**: Write tests first, implement, document, and handle errors

### 4. Task Management Update
- **Location**: [tasks/](./tasks/)
- **Purpose**: Update task status, add notes, and document what was done
- **Action**: Mark task complete, update CHANGELOG, add implementation notes

### 5. Review
- **Purpose**: Self-review or peer review before considering the task complete
- **Action**: Verify tests pass, check style, update docs, and ensure no regressions

---

## Quick Links

| Step | Folder                           | Description                                      |
| ---- | -------------------------------- | ------------------------------------------------ |
| 1    | [architecture/](./architecture/) | System design, module structure, API conventions |
| 2–4  | [tasks/](./tasks/)               | Task list, assignments, status tracking          |

---

## Why This Order?

- **Architecture first** prevents rework by aligning changes with existing design
- **Task assignment** ensures clarity and accountability
- **Task doing** follows the plan with quality checks
- **Task update** keeps the project state visible
- **Review** catches issues before merge
