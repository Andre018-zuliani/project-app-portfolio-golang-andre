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

// APIExperienceHandler handles REST API endpoints for experiences
type APIExperienceHandler struct {
	service   service.ExperienceService
	validator *util.Validator
	logger    *zap.Logger
}

// NewAPIExperienceHandler creates a new API experience handler
func NewAPIExperienceHandler(svc service.ExperienceService, validator *util.Validator, logger *zap.Logger) *APIExperienceHandler {
	return &APIExperienceHandler{
		service:   svc,
		validator: validator,
		logger:    logger,
	}
}

// CreateExperience handles POST /api/experiences
func (h *APIExperienceHandler) CreateExperience(w http.ResponseWriter, r *http.Request) {
	var req dto.ExperienceRequest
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

	experience, err := h.service.CreateExperience(r.Context(), &req)
	if err != nil {
		h.logger.Error("Failed to create experience", zap.Error(err))
		respondJSON(w, http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	respondJSON(w, http.StatusCreated, dto.Response{
		Success: true,
		Message: "Experience created successfully",
		Data:    experience,
	})
}

// GetAllExperiences handles GET /api/experiences
func (h *APIExperienceHandler) GetAllExperiences(w http.ResponseWriter, r *http.Request) {
	experiences, err := h.service.GetAllExperiences(r.Context())
	if err != nil {
		h.logger.Error("Failed to fetch experiences", zap.Error(err))
		respondJSON(w, http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	respondJSON(w, http.StatusOK, dto.Response{
		Success: true,
		Message: "Experiences fetched successfully",
		Data:    experiences,
	})
}

// GetExperienceByID handles GET /api/experiences/{id}
func (h *APIExperienceHandler) GetExperienceByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Error:   "Invalid experience ID",
		})
		return
	}

	experience, err := h.service.GetExperienceByID(r.Context(), id)
	if err != nil {
		h.logger.Error("Failed to fetch experience", zap.Int("id", id), zap.Error(err))
		respondJSON(w, http.StatusNotFound, dto.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	respondJSON(w, http.StatusOK, dto.Response{
		Success: true,
		Message: "Experience fetched successfully",
		Data:    experience,
	})
}

// UpdateExperience handles PUT /api/experiences/{id}
func (h *APIExperienceHandler) UpdateExperience(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Error:   "Invalid experience ID",
		})
		return
	}

	var req dto.ExperienceRequest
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

	experience, err := h.service.UpdateExperience(r.Context(), id, &req)
	if err != nil {
		h.logger.Error("Failed to update experience", zap.Int("id", id), zap.Error(err))
		respondJSON(w, http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	respondJSON(w, http.StatusOK, dto.Response{
		Success: true,
		Message: "Experience updated successfully",
		Data:    experience,
	})
}

// DeleteExperience handles DELETE /api/experiences/{id}
func (h *APIExperienceHandler) DeleteExperience(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Error:   "Invalid experience ID",
		})
		return
	}

	if err := h.service.DeleteExperience(r.Context(), id); err != nil {
		h.logger.Error("Failed to delete experience", zap.Int("id", id), zap.Error(err))
		respondJSON(w, http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	respondJSON(w, http.StatusOK, dto.Response{
		Success: true,
		Message: "Experience deleted successfully",
	})
}
