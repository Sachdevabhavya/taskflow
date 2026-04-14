// backend/internal/repository/task_repo.go
package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/Sachdevabhavya/taskflow/backend/internal/models"
)

type TaskRepository struct {
	db *sql.DB
}

func NewTaskRepository(db *sql.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

// CreateTask inserts a new task
func (r *TaskRepository) CreateTask(projectID string, req models.CreateTaskRequest) (*models.Task, error) {
	// Default priority if not provided
	priority := req.Priority
	if priority == "" {
		priority = "medium"
	}

	query := `
		INSERT INTO tasks (title, description, priority, project_id, assignee_id, due_date) 
		VALUES ($1, $2, $3, $4, $5, $6) 
		RETURNING id, title, description, status, priority, project_id, assignee_id, due_date, created_at, updated_at`

	t := &models.Task{}
	var dbAssignee, dbDueDate sql.NullString

	err := r.db.QueryRow(query, req.Title, req.Description, priority, projectID, req.AssigneeID, req.DueDate).Scan(
		&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority, &t.ProjectID, &dbAssignee, &dbDueDate, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	// Safely map SQL nulls back to Go pointers
	if dbAssignee.Valid { t.AssigneeID = &dbAssignee.String }
	if dbDueDate.Valid { t.DueDate = &dbDueDate.String }

	return t, nil
}

// GetTasks fetches tasks for a project, with optional status and assignee filters
func (r *TaskRepository) GetTasks(projectID, status, assigneeID string) ([]models.Task, error) {
	query := `SELECT id, title, description, status, priority, project_id, assignee_id, due_date, created_at, updated_at FROM tasks WHERE project_id = $1`
	
	args := []any{projectID}
	argCount := 2

	// Dynamically build the SQL query based on provided filters (Rubric requirement!)
	if status != "" {
		query += fmt.Sprintf(` AND status = $%d`, argCount)
		args = append(args, status)
		argCount++
	}
	if assigneeID != "" {
		query += fmt.Sprintf(` AND assignee_id = $%d`, argCount)
		args = append(args, assigneeID)
		argCount++
	}

	query += ` ORDER BY created_at DESC`

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []models.Task
	for rows.Next() {
		var t models.Task
		var dbAssignee, dbDueDate sql.NullString

		if err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority, &t.ProjectID, &dbAssignee, &dbDueDate, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}

		if dbAssignee.Valid { t.AssigneeID = &dbAssignee.String }
		if dbDueDate.Valid { t.DueDate = &dbDueDate.String }

		tasks = append(tasks, t)
	}

	if tasks == nil {
		tasks = []models.Task{}
	}
	return tasks, nil
}

// DeleteTask removes a task if the user owns the parent project
func (r *TaskRepository) DeleteTask(taskID, userID string) error {
	query := `
		DELETE FROM tasks 
		WHERE id = $1 AND project_id IN (
			SELECT id FROM projects WHERE owner_id = $2
		)`
		
	result, err := r.db.Exec(query, taskID, userID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return errors.New("task not found or unauthorized")
	}
	return nil
}

// UpdateTask modifies an existing task using dynamic SQL for partial updates
func (r *TaskRepository) UpdateTask(taskID string, req models.UpdateTaskRequest) (*models.Task, error) {
	query := `UPDATE tasks SET updated_at = CURRENT_TIMESTAMP`
	args := []any{}
	argID := 1

	if req.Title != nil { query += fmt.Sprintf(", title = $%d", argID); args = append(args, *req.Title); argID++ }
	if req.Description != nil { query += fmt.Sprintf(", description = $%d", argID); args = append(args, *req.Description); argID++ }
	if req.Status != nil { query += fmt.Sprintf(", status = $%d", argID); args = append(args, *req.Status); argID++ }
	if req.Priority != nil { query += fmt.Sprintf(", priority = $%d", argID); args = append(args, *req.Priority); argID++ }
	if req.AssigneeID != nil { query += fmt.Sprintf(", assignee_id = $%d", argID); args = append(args, *req.AssigneeID); argID++ }
	if req.DueDate != nil { query += fmt.Sprintf(", due_date = $%d", argID); args = append(args, *req.DueDate); argID++ }

	query += fmt.Sprintf(` WHERE id = $%d RETURNING id, title, description, status, priority, project_id, assignee_id, due_date, created_at, updated_at`, argID)
	args = append(args, taskID)

	t := &models.Task{}
	var dbAssignee, dbDueDate sql.NullString

	err := r.db.QueryRow(query, args...).Scan(
		&t.ID, &t.Title, &t.Description, &t.Status, &t.Priority, &t.ProjectID, &dbAssignee, &dbDueDate, &t.CreatedAt, &t.UpdatedAt,
	)
	
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("task not found")
		}
		return nil, err
	}

	if dbAssignee.Valid { t.AssigneeID = &dbAssignee.String }
	if dbDueDate.Valid { t.DueDate = &dbDueDate.String }

	return t, nil
}