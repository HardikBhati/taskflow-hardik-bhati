package database

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

func Seed(pool *pgxpool.Pool) {
	ctx := context.Background()

	// Generate bcrypt hash for "password123"
	hash, err := bcrypt.GenerateFromPassword([]byte("password123"), 12)
	if err != nil {
		slog.Error("failed to hash seed password", "error", err)
		return
	}

	userID := uuid.MustParse("a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11")
	projectID := uuid.MustParse("b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a22")

	// Seed user
	_, err = pool.Exec(ctx,
		`INSERT INTO users (id, name, email, password) VALUES ($1, $2, $3, $4) ON CONFLICT (email) DO NOTHING`,
		userID, "Test User", "test@example.com", string(hash),
	)
	if err != nil {
		slog.Error("failed to seed user", "error", err)
		return
	}

	// Seed project
	_, err = pool.Exec(ctx,
		`INSERT INTO projects (id, name, description, owner_id) VALUES ($1, $2, $3, $4) ON CONFLICT (id) DO NOTHING`,
		projectID, "Demo Project", "A sample project with seed tasks for testing", userID,
	)
	if err != nil {
		slog.Error("failed to seed project", "error", err)
		return
	}

	// Seed tasks
	tasks := []struct {
		id       string
		title    string
		status   string
		priority string
	}{
		{"c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a33", "Design database schema", "done", "high"},
		{"c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a44", "Implement authentication", "in_progress", "high"},
		{"c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a55", "Write API documentation", "todo", "medium"},
	}

	for _, t := range tasks {
		_, err = pool.Exec(ctx,
			`INSERT INTO tasks (id, title, status, priority, project_id, assignee_id)
			 VALUES ($1, $2, $3::task_status, $4::task_priority, $5, $6) ON CONFLICT (id) DO NOTHING`,
			uuid.MustParse(t.id), t.title, t.status, t.priority, projectID, userID,
		)
		if err != nil {
			slog.Error("failed to seed task", "error", err, "title", t.title)
		}
	}

	slog.Info("seed data loaded")
}
