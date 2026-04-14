# TaskFlow

A task management REST API built with Go. Users can register, log in, create projects, add tasks, and assign tasks to team members.

## Tech Stack

- **Language**: Go 1.22
- **Router**: [Chi](https://github.com/go-chi/chi) — lightweight, idiomatic, net/http compatible
- **Database**: PostgreSQL 16 with [pgx](https://github.com/jackc/pgx) driver (no ORM)
- **Migrations**: [Goose](https://github.com/pressly/goose) — auto-runs on server start
- **Auth**: JWT (HS256, 24h expiry) with bcrypt password hashing (cost 12)
- **Logging**: `log/slog` with JSON output

## Architecture Decisions

### Handler → Service → Repository

The codebase follows a three-layer architecture:

- **Handlers** (`internal/handler/`): HTTP concerns only — parse requests, call services, write JSON responses. No business logic.
- **Services** (`internal/service/`): Business logic — ownership checks, password hashing, JWT minting, authorization.
- **Repositories** (`internal/repository/`): Raw SQL via pgx. One method per query. Returns model structs.

Interfaces are defined at the repository level so services can be unit-tested with mocks.

### Why pgx over GORM

Raw SQL gives full control over queries, especially for the filtered task listing (dynamic WHERE clauses) and the stats aggregation (COUNT with FILTER). pgx is faster and avoids the abstraction leaks common with ORMs.

### Why Chi over Gin/Echo

Chi is fully `net/http` compatible — handlers are standard `http.HandlerFunc`, middleware is standard `func(http.Handler) http.Handler`. This makes the code portable and testable without framework lock-in.

### Database Enums

Task status and priority use PostgreSQL `ENUM` types rather than plain strings. This enforces data integrity at the database level and documents valid values in the schema.

### Tradeoffs

- **No request ID middleware**: Would add in production for distributed tracing, but kept it simple here.
- **No rate limiting**: Would use a middleware like `chi/httprate` in production.
- **Manual DI**: No framework (Wire, dig). For this project size, explicit wiring in `main.go` is clearer and more debuggable.
- **Seed runs on every startup**: Uses `ON CONFLICT DO NOTHING` so it's idempotent. In production, seed data would be a separate command.

## Running Locally

```bash
git clone https://github.com/hardikbhati/taskflow
cd taskflow
cp .env.example .env
docker compose up --build
```

The API will be available at **http://localhost:8080**.

That's it — `docker compose up` runs PostgreSQL, applies all migrations automatically, seeds test data, and starts the API server.

## Running Migrations

Migrations run **automatically on server start** via goose. No manual steps required.

Migration files are in `/migrations/`:
- `001_create_users.sql`
- `002_create_projects.sql`
- `003_create_tasks.sql`

Each migration has both `Up` and `Down` directions.

## Test Credentials

Seed data is loaded automatically. Log in with:

```
Email:    test@example.com
Password: password123
```

This creates:
- 1 user (Test User)
- 1 project (Demo Project)
- 3 tasks with different statuses (done, in_progress, todo)

## API Reference

### Authentication

#### Register
```
POST /auth/register
Content-Type: application/json

{
  "name": "Jane Doe",
  "email": "jane@example.com",
  "password": "securepassword"
}

→ 201 Created
{
  "token": "eyJ...",
  "user": { "id": "uuid", "name": "Jane Doe", "email": "jane@example.com" }
}
```

#### Login
```
POST /auth/login
Content-Type: application/json

{
  "email": "jane@example.com",
  "password": "securepassword"
}

→ 200 OK
{
  "token": "eyJ...",
  "user": { "id": "uuid", "name": "Jane Doe", "email": "jane@example.com" }
}
```

### Projects

All project endpoints require `Authorization: Bearer <token>`.

#### List Projects
```
GET /projects?page=1&limit=20

→ 200 OK
{
  "data": [
    { "id": "uuid", "name": "Demo Project", "description": "...", "owner_id": "uuid", "created_at": "..." }
  ],
  "meta": { "page": 1, "limit": 20, "total": 1 }
}
```

#### Create Project
```
POST /projects
{ "name": "New Project", "description": "Optional" }

→ 201 Created
{ "id": "uuid", "name": "New Project", ... }
```

#### Get Project
```
GET /projects/:id

→ 200 OK
{ "id": "uuid", "name": "...", "description": "...", "owner_id": "uuid", "created_at": "..." }
```

#### Update Project (owner only)
```
PATCH /projects/:id
{ "name": "Updated Name" }

→ 200 OK
```

#### Delete Project (owner only)
```
DELETE /projects/:id

→ 204 No Content
```

#### Project Stats (bonus)
```
GET /projects/:id/stats

→ 200 OK
{ "total": 10, "todo": 3, "in_progress": 4, "done": 3 }
```

### Tasks

#### List Tasks
```
GET /projects/:id/tasks?status=todo&assignee=<uuid>&page=1&limit=20

→ 200 OK
{
  "data": [ { "id": "uuid", "title": "...", "status": "todo", "priority": "high", ... } ],
  "meta": { "page": 1, "limit": 20, "total": 5 }
}
```

#### Create Task
```
POST /projects/:id/tasks
{
  "title": "Design homepage",
  "description": "Optional",
  "priority": "high",
  "assignee_id": "uuid-or-null",
  "due_date": "2026-04-15"
}

→ 201 Created
```

#### Update Task
```
PATCH /tasks/:id
{ "status": "done", "priority": "low" }

→ 200 OK
```

#### Delete Task (project owner only)
```
DELETE /tasks/:id

→ 204 No Content
```

### Error Responses

```json
// 400 Validation Error
{ "error": "validation failed", "fields": { "email": "is required" } }

// 401 Unauthenticated
{ "error": "unauthorized" }

// 403 Forbidden
{ "error": "forbidden" }

// 404 Not Found
{ "error": "not found" }
```

## Running Tests

Integration tests require a running PostgreSQL instance:

```bash
# With Docker Compose already running:
DATABASE_URL="postgres://taskflow:taskflow@localhost:5432/taskflow?sslmode=disable" \
JWT_SECRET="test-secret" \
go test ./tests/ -v
```

## What I'd Do With More Time

1. **Request ID middleware + correlation logging**: Every request would get a UUID, propagated through context and logged with every slog call. Essential for debugging in production.

2. **Proper error types**: Instead of sentinel errors, use a custom `AppError` type with HTTP status, user message, and internal details. This would clean up the error handling in handlers.

3. **Database transactions**: The task creation and project deletion flows should use explicit transactions. Currently each SQL statement runs independently.

4. **Rate limiting**: Add per-IP and per-user rate limiting on auth endpoints to prevent brute force attacks.

5. **Input sanitization**: Add length limits on string fields, email format validation, and SQL injection protection beyond parameterized queries.

6. **Pagination with cursors**: Offset-based pagination degrades on large datasets. Cursor-based pagination (keyset pagination) would be more performant.

7. **API versioning**: Prefix routes with `/v1/` to allow non-breaking API evolution.

8. **Structured test fixtures**: Use table-driven tests with a proper test DB cleanup strategy (truncate between tests, not between test runs).

9. **CI/CD pipeline**: GitHub Actions workflow for lint, test, build, and Docker image push.

10. **Observability**: Prometheus metrics, health check endpoint (`/healthz`), and readiness probe for Kubernetes deployments.
