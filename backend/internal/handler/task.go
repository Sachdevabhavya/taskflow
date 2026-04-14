// backend/internal/handler/task.go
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

type TaskHandler struct {
	repo *repository.TaskRepository
}

func NewTaskHandler(repo *repository.TaskRepository) *TaskHandler {
	return &TaskHandler{repo: repo}
}

// CreateTask handles POST /projects/{id}/tasks
func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("id")

	var req models.CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if strings.TrimSpace(req.Title) == "" {
		util.WriteValidationError(w, map[string]string{"title": "is required"})
		return
	}

	task, err := h.repo.CreateTask(projectID, req)
	if err != nil {
		util.WriteError(w, http.StatusInternalServerError, "failed to create task")
		return
	}

	util.WriteJSON(w, http.StatusCreated, task)
}

// GetTasks handles GET /projects/{id}/tasks
func (h *TaskHandler) GetTasks(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("id")
	
	// Read query parameters for filtering
	status := r.URL.Query().Get("status")
	assignee := r.URL.Query().Get("assignee")

	tasks, err := h.repo.GetTasks(projectID, status, assignee)
	if err != nil {
		util.WriteError(w, http.StatusInternalServerError, "failed to fetch tasks")
		return
	}

	util.WriteJSON(w, http.StatusOK, map[string]any{"tasks": tasks})
}

// UpdateTask handles PATCH /tasks/{id}
func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	taskID := r.PathValue("id")

	var req models.UpdateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	task, err := h.repo.UpdateTask(taskID, req)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			util.WriteError(w, http.StatusNotFound, "task not found")
			return
		}
		util.WriteError(w, http.StatusInternalServerError, "failed to update task")
		return
	}

	util.WriteJSON(w, http.StatusOK, task)
}

// DeleteTask handles DELETE /tasks/{id}
func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	taskID := r.PathValue("id")
	userID := r.Context().Value(middleware.UserIDKey).(string)

	err := h.repo.DeleteTask(taskID, userID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			util.WriteError(w, http.StatusNotFound, "task not found or unauthorized")
			return
		}
		util.WriteError(w, http.StatusInternalServerError, "failed to delete task")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}