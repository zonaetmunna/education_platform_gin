# Task Management

This folder is for **task assignment**, **tracking**, and **updates** for the first_server project.

## Workflow Position

Tasks are used **after** reviewing architecture and **before/during** implementation:

```
Architecture → Task Assignment → Task Doing → Task Update → Review
                    ↑___________________________↑
                         (this folder)
```

## Task Lifecycle

1. **Create** – Add a new task file (e.g., `TASK-001-fix-duplicate-routes.md`) or entry in `TASKS.md`
2. **Assign** – Set owner, priority, and acceptance criteria
3. **Do** – Implement (see [../README.md](../README.md) workflow)
4. **Update** – Mark status, add notes, link to CHANGELOG
5. **Close** – Mark done after review

## Task File Format (optional)

For larger tasks, create a file like `TASK-XXX-description.md`:

```markdown
# TASK-XXX: Brief Title

**Status**: In Progress | Done | Blocked
**Assigned**: @owner
**Priority**: High | Medium | Low

## Description
What needs to be done.

## Acceptance Criteria
- [ ] Criterion 1
- [ ] Criterion 2

## Notes
Implementation notes, decisions, links to PRs.
```

## Current Tasks

See [TASKS.md](./TASKS.md) for the active task list (create this file when you add tasks).
