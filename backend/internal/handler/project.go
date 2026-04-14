// backend/internal/handler/project.go
package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/Sachdevabhavya/taskflow/backend/internal/middleware"
	"github.com/Sachdevabhavya/taskflow/backend/internal/models"
	"github.com/Sachdevabhavya/taskflow/backend/internal/repository"
	"github.com/Sachdevabhavya/taskflow/backend/internal/util"
)


type ProjectHandler struct {
	repo     *repository.ProjectRepository
	taskRepo *repository.TaskRepository 
}

func NewProjectHandler(repo *repository.ProjectRepository, taskRepo *repository.TaskRepository) *ProjectHandler {
	return &ProjectHandler{repo: repo, taskRepo: taskRepo}
}

// CreateProject handles POST /projects
func (h *ProjectHandler) CreateProject(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(string)

	var req models.CreateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if strings.TrimSpace(req.Name) == "" {
		util.WriteValidationError(w, map[string]string{"name": "is required"})
		return
	}

	project, err := h.repo.CreateProject(req.Name, req.Description, userID)
	if err != nil {
		util.WriteError(w, http.StatusInternalServerError, "failed to create project")
		return
	}

	util.WriteJSON(w, http.StatusCreated, project)
}

// GetProject handles GET /projects/{id}
func (h *ProjectHandler) GetProject(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("id")

	project, err := h.repo.GetProjectByID(projectID)
	if err != nil {
		util.WriteError(w, http.StatusNotFound, "project not found")
		return
	}

	tasks, err := h.taskRepo.GetTasks(projectID, "", "")
	if err != nil {
		util.WriteError(w, http.StatusInternalServerError, "failed to fetch tasks")
		return
	}

	// 3. Combine them to match Appendix A format
	response := map[string]any{
		"id":          project.ID,
		"name":        project.Name,
		"description": project.Description,
		"owner_id":    project.OwnerID,
		"tasks":       tasks,
	}

	util.WriteJSON(w, http.StatusOK, response)
}

// UpdateProject handles PATCH /projects/{id}
func (h *ProjectHandler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(string)
	projectID := r.PathValue("id") // Go 1.22 built-in path parameter extraction

	var req models.UpdateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	project, err := h.repo.UpdateProject(projectID, userID, req.Name, req.Description)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			util.WriteError(w, http.StatusNotFound, "project not found")
			return
		}
		util.WriteError(w, http.StatusInternalServerError, "failed to update project")
		return
	}

	util.WriteJSON(w, http.StatusOK, project)
}

// DeleteProject handles DELETE /projects/{id}
func (h *ProjectHandler) DeleteProject(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(string)
	projectID := r.PathValue("id")

	err := h.repo.DeleteProject(projectID, userID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			util.WriteError(w, http.StatusNotFound, "project not found")
			return
		}
		util.WriteError(w, http.StatusInternalServerError, "failed to delete project")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}