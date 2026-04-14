package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hardikbhati/taskflow/internal/model"
)

type TaskRepository interface {
	Create(ctx context.Context, task *model.Task) error
	ListByProject(ctx context.Context, projectID uuid.UUID, filters model.TaskFilters, limit, offset int) ([]model.Task, int, error)
	GetByID(ctx context.Context, id uuid.UUID) (*model.Task, error)
	Update(ctx context.Context, task *model.Task) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetProjectStats(ctx context.Context, projectID uuid.UUID) (*model.ProjectStats, error)
	ListByProjectAll(ctx context.Context, projectID uuid.UUID) ([]model.Task, error)
}

type taskRepo struct {
	pool *pgxpool.Pool
}

func NewTaskRepository(pool *pgxpool.Pool) TaskRepository {
	return &taskRepo{pool: pool}
}

func (r *taskRepo) Create(ctx context.Context, task *model.Task) error {
	priority := task.Priority
	if priority == "" {
		priority = model.TaskPriorityMedium
	}

	return r.pool.QueryRow(ctx,
		`INSERT INTO tasks (title, description, status, priority, project_id, assignee_id, due_date)
		 VALUES ($1, $2, 'todo'::task_status, $3::task_priority, $4, $5, $6::date)
		 RETURNING id, status, priority, created_at, updated_at`,
		task.Title, task.Description, string(priority), task.ProjectID, task.AssigneeID, task.DueDate,
	).Scan(&task.ID, &task.Status, &task.Priority, &task.CreatedAt, &task.UpdatedAt)
}

func (r *taskRepo) ListByProject(ctx context.Context, projectID uuid.UUID, filters model.TaskFilters, limit, offset int) ([]model.Task, int, error) {
	args := []any{projectID}
	where := "WHERE t.project_id = $1"
	argIdx := 2

	if filters.Status != nil {
		where += fmt.Sprintf(" AND t.status = $%d::task_status", argIdx)
		args = append(args, string(*filters.Status))
		argIdx++
	}
	if filters.AssigneeID != nil {
		where += fmt.Sprintf(" AND t.assignee_id = $%d", argIdx)
		args = append(args, *filters.AssigneeID)
		argIdx++
	}

	var total int
	countQuery := "SELECT COUNT(*) FROM tasks t " + where
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT t.id, t.title, t.description, t.status, t.priority, t.project_id, t.assignee_id, t.due_date, t.created_at, t.updated_at
		 FROM tasks t %s ORDER BY t.created_at DESC LIMIT $%d OFFSET $%d`,
		where, argIdx, argIdx+1,
	)
	args = append(args, limit, offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var tasks []model.Task
	for rows.Next() {
		var t model.Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority, &t.ProjectID, &t.AssigneeID, &t.DueDate, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, 0, err
		}
		tasks = append(tasks, t)
	}

	return tasks, total, rows.Err()
}

func (r *taskRepo) ListByProjectAll(ctx context.Context, projectID uuid.UUID) ([]model.Task, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, title, description, status, priority, project_id, assignee_id, due_date, created_at, updated_at
		 FROM tasks WHERE project_id = $1 ORDER BY created_at DESC`,
		projectID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []model.Task
	for rows.Next() {
		var t model.Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority, &t.ProjectID, &t.AssigneeID, &t.DueDate, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

func (r *taskRepo) GetByID(ctx context.Context, id uuid.UUID) (*model.Task, error) {
	task := &model.Task{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, title, description, status, priority, project_id, assignee_id, due_date, created_at, updated_at
		 FROM tasks WHERE id = $1`,
		id,
	).Scan(&task.ID, &task.Title, &task.Description, &task.Status, &task.Priority, &task.ProjectID, &task.AssigneeID, &task.DueDate, &task.CreatedAt, &task.UpdatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return task, err
}

func (r *taskRepo) Update(ctx context.Context, task *model.Task) error {
	result, err := r.pool.Exec(ctx,
		`UPDATE tasks SET title = $1, description = $2, status = $3::task_status, priority = $4::task_priority,
		 assignee_id = $5, due_date = $6::date, updated_at = NOW()
		 WHERE id = $7`,
		task.Title, task.Description, string(task.Status), string(task.Priority),
		task.AssigneeID, task.DueDate, task.ID,
	)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *taskRepo) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM tasks WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *taskRepo) GetProjectStats(ctx context.Context, projectID uuid.UUID) (*model.ProjectStats, error) {
	stats := &model.ProjectStats{}
	err := r.pool.QueryRow(ctx,
		`SELECT
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE status = 'todo') AS todo,
			COUNT(*) FILTER (WHERE status = 'in_progress') AS in_progress,
			COUNT(*) FILTER (WHERE status = 'done') AS done
		 FROM tasks WHERE project_id = $1`,
		projectID,
	).Scan(&stats.Total, &stats.Todo, &stats.InProgress, &stats.Done)

	return stats, err
}
