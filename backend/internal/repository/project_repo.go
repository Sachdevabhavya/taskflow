// backend/internal/repository/project_repo.go
package repository

import (
	"database/sql"
	"errors"

	"github.com/Sachdevabhavya/taskflow/backend/internal/models"
)

type ProjectRepository struct {
	db *sql.DB
}

func NewProjectRepository(db *sql.DB) *ProjectRepository {
	return &ProjectRepository{db: db}
}

// CreateProject inserts a new project
func (r *ProjectRepository) CreateProject(name, description, ownerID string) (*models.Project, error) {
	query := `
		INSERT INTO projects (name, description, owner_id) 
		VALUES ($1, $2, $3) 
		RETURNING id, name, description, owner_id, created_at`

	p := &models.Project{}
	err := r.db.QueryRow(query, name, description, ownerID).Scan(
		&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return p, nil
}

// GetProjectsByUser lists projects owned by the user (we will add task-related projects later)
func (r *ProjectRepository) GetProjectsByUser(userID string) ([]models.Project, error) {
	query := `SELECT id, name, description, owner_id, created_at FROM projects WHERE owner_id = $1`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []models.Project
	for rows.Next() {
		var p models.Project
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.CreatedAt); err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}
	
	// Return an empty array instead of null for JSON serialization
	if projects == nil {
		projects = []models.Project{}
	}
	
	return projects, nil
}

// DeleteProject removes a project (Cascade will automatically delete its tasks)
func (r *ProjectRepository) DeleteProject(projectID, ownerID string) error {
	query := `DELETE FROM projects WHERE id = $1 AND owner_id = $2`
	result, err := r.db.Exec(query, projectID, ownerID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return errors.New("project not found or unauthorized")
	}
	return nil
}

// GetProjectByID fetches a specific project
func (r *ProjectRepository) GetProjectByID(projectID string) (*models.Project, error) {
	query := `SELECT id, name, description, owner_id, created_at FROM projects WHERE id = $1`

	p := &models.Project{}
	err := r.db.QueryRow(query, projectID).Scan(
		&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("project not found")
		}
		return nil, err
	}
	return p, nil
}

// UpdateProject modifies an existing project
func (r *ProjectRepository) UpdateProject(projectID, ownerID, name, description string) (*models.Project, error) {
	query := `
		UPDATE projects 
		SET name = $1, description = $2 
		WHERE id = $3 AND owner_id = $4 
		RETURNING id, name, description, owner_id, created_at`

	p := &models.Project{}
	err := r.db.QueryRow(query, name, description, projectID, ownerID).Scan(
		&p.ID, &p.Name, &p.Description, &p.OwnerID, &p.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("project not found or unauthorized")
		}
		return nil, err
	}
	return p, nil
}