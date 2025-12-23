package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"

	"project-app-portfolio-golang-andre/internal/dto"
	"project-app-portfolio-golang-andre/internal/service"
	"project-app-portfolio-golang-andre/internal/util"
)

// APIProjectHandler handles REST API endpoints for projects
type APIProjectHandler struct {
	service   service.ProjectService
	validator *util.Validator
	logger    *zap.Logger
}

// NewAPIProjectHandler creates a new API project handler
func NewAPIProjectHandler(svc service.ProjectService, validator *util.Validator, logger *zap.Logger) *APIProjectHandler {
	return &APIProjectHandler{
		service:   svc,
		validator: validator,
		logger:    logger,
	}
}

// CreateProject handles POST /api/projects
func (h *APIProjectHandler) CreateProject(w http.ResponseWriter, r *http.Request) {
	var req dto.ProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("Failed to decode request", zap.Error(err))
		respondJSON(w, http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Error:   "Invalid request body",
		})
		return
	}

	// Validate request
	if err := h.validator.Validate(&req); err != nil {
		h.logger.Error("Validation failed", zap.Error(err))
		respondJSON(w, http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	project, err := h.service.CreateProject(r.Context(), &req)
	if err != nil {
		h.logger.Error("Failed to create project", zap.Error(err))
		respondJSON(w, http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	respondJSON(w, http.StatusCreated, dto.Response{
		Success: true,
		Message: "Project created successfully",
		Data:    project,
	})
}

// GetAllProjects handles GET /api/projects
func (h *APIProjectHandler) GetAllProjects(w http.ResponseWriter, r *http.Request) {
	projects, err := h.service.GetAllProjects(r.Context())
	if err != nil {
		h.logger.Error("Failed to fetch projects", zap.Error(err))
		respondJSON(w, http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	respondJSON(w, http.StatusOK, dto.Response{
		Success: true,
		Message: "Projects fetched successfully",
		Data:    projects,
	})
}

// GetProjectByID handles GET /api/projects/{id}
func (h *APIProjectHandler) GetProjectByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Error:   "Invalid project ID",
		})
		return
	}

	project, err := h.service.GetProjectByID(r.Context(), id)
	if err != nil {
		h.logger.Error("Failed to fetch project", zap.Int("id", id), zap.Error(err))
		respondJSON(w, http.StatusNotFound, dto.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	respondJSON(w, http.StatusOK, dto.Response{
		Success: true,
		Message: "Project fetched successfully",
		Data:    project,
	})
}

// UpdateProject handles PUT /api/projects/{id}
func (h *APIProjectHandler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Error:   "Invalid project ID",
		})
		return
	}

	var req dto.ProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("Failed to decode request", zap.Error(err))
		respondJSON(w, http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Error:   "Invalid request body",
		})
		return
	}

	// Validate request
	if err := h.validator.Validate(&req); err != nil {
		h.logger.Error("Validation failed", zap.Error(err))
		respondJSON(w, http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	project, err := h.service.UpdateProject(r.Context(), id, &req)
	if err != nil {
		h.logger.Error("Failed to update project", zap.Int("id", id), zap.Error(err))
		respondJSON(w, http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	respondJSON(w, http.StatusOK, dto.Response{
		Success: true,
		Message: "Project updated successfully",
		Data:    project,
	})
}

// DeleteProject handles DELETE /api/projects/{id}
func (h *APIProjectHandler) DeleteProject(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Error:   "Invalid project ID",
		})
		return
	}

	if err := h.service.DeleteProject(r.Context(), id); err != nil {
		h.logger.Error("Failed to delete project", zap.Int("id", id), zap.Error(err))
		respondJSON(w, http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	respondJSON(w, http.StatusOK, dto.Response{
		Success: true,
		Message: "Project deleted successfully",
	})
}

// respondJSON is a helper function to send JSON responses
func respondJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}
