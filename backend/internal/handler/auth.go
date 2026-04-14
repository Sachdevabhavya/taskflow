// backend/internal/handler/auth.go
package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/Sachdevabhavya/taskflow/backend/internal/models"
	"github.com/Sachdevabhavya/taskflow/backend/internal/repository"
	"github.com/Sachdevabhavya/taskflow/backend/internal/util"
)

type AuthHandler struct {
	repo *repository.UserRepository
}

func NewAuthHandler(repo *repository.UserRepository) *AuthHandler {
	return &AuthHandler{repo: repo}
}

// Register handles POST /auth/register
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Basic Validation
	errors := make(map[string]string)
	if strings.TrimSpace(req.Name) == "" { errors["name"] = "is required" }
	if strings.TrimSpace(req.Email) == "" { errors["email"] = "is required" }
	if len(req.Password) < 6 { errors["password"] = "must be at least 6 characters" }
	
	if len(errors) > 0 {
		util.WriteValidationError(w, errors)
		return
	}

	// Hash password (cost 12 as per rubric)
	hashedPassword, err := util.HashPassword(req.Password)
	if err != nil {
		util.WriteError(w, http.StatusInternalServerError, "failed to secure password")
		return
	}

	// Save to DB
	user, err := h.repo.CreateUser(req.Name, req.Email, hashedPassword)
	if err != nil {
		// Basic check for unique email violation
		if strings.Contains(err.Error(), "unique constraint") {
			util.WriteError(w, http.StatusConflict, "email already in use")
			return
		}
		util.WriteError(w, http.StatusInternalServerError, "failed to create user")
		return
	}

	// Generate JWT
	token, err := util.GenerateToken(user.ID, user.Email)
	if err != nil {
		util.WriteError(w, http.StatusInternalServerError, "failed to generate token")
		return
	}

	// Return response matching the rubric's Appendix A format
	util.WriteJSON(w, http.StatusCreated, map[string]any{
		"token": token,
		"user":  user,
	})
}

// Login handles POST /auth/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Fetch user from DB
	user, err := h.repo.GetUserByEmail(req.Email)
	if err != nil {
		// Do not specify whether email or password was wrong for security reasons
		util.WriteError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	// Check password
	if !util.CheckPasswordHash(req.Password, user.Password) {
		util.WriteError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	// Generate JWT
	token, err := util.GenerateToken(user.ID, user.Email)
	if err != nil {
		util.WriteError(w, http.StatusInternalServerError, "failed to generate token")
		return
	}

	// Return response
	util.WriteJSON(w, http.StatusOK, map[string]any{
		"token": token,
		"user":  user,
	})
}