// backend/internal/repository/user_repo.go
package repository

import (
	"database/sql"
	"errors"

	"github.com/Sachdevabhavya/taskflow/backend/internal/models"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// CreateUser inserts a new user into the database
func (r *UserRepository) CreateUser(name, email, passwordHash string) (*models.User, error) {
	query := `
		INSERT INTO users (name, email, password) 
		VALUES ($1, $2, $3) 
		RETURNING id, name, email, password, created_at`

	user := &models.User{}
	err := r.db.QueryRow(query, name, email, passwordHash).Scan(
		&user.ID, &user.Name, &user.Email, &user.Password, &user.CreatedAt,
	)

	if err != nil {
		return nil, err
	}
	return user, nil
}

// GetUserByEmail finds a user for login
func (r *UserRepository) GetUserByEmail(email string) (*models.User, error) {
	query := `SELECT id, name, email, password, created_at FROM users WHERE email = $1`

	user := &models.User{}
	err := r.db.QueryRow(query, email).Scan(
		&user.ID, &user.Name, &user.Email, &user.Password, &user.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return user, nil
}