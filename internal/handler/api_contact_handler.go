package handler

import (
	"encoding/json"
	"net/http"

	"go.uber.org/zap"

	"project-app-portfolio-golang-andre/internal/dto"
	"project-app-portfolio-golang-andre/internal/service"
	"project-app-portfolio-golang-andre/internal/util"
)

// APIContactHandler handles REST API endpoints for contacts
type APIContactHandler struct {
	service   service.ContactService
	validator *util.Validator
	logger    *zap.Logger
}

// NewAPIContactHandler creates a new API contact handler
func NewAPIContactHandler(svc service.ContactService, validator *util.Validator, logger *zap.Logger) *APIContactHandler {
	return &APIContactHandler{
		service:   svc,
		validator: validator,
		logger:    logger,
	}
}

// CreateContact handles POST /api/contacts
func (h *APIContactHandler) CreateContact(w http.ResponseWriter, r *http.Request) {
	var req dto.ContactRequest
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

	contact, err := h.service.CreateContact(r.Context(), &req)
	if err != nil {
		h.logger.Error("Failed to create contact", zap.Error(err))
		respondJSON(w, http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	respondJSON(w, http.StatusCreated, dto.Response{
		Success: true,
		Message: "Contact message sent successfully",
		Data:    contact,
	})
}

// GetAllContacts handles GET /api/contacts
func (h *APIContactHandler) GetAllContacts(w http.ResponseWriter, r *http.Request) {
	contacts, err := h.service.GetAllContacts(r.Context())
	if err != nil {
		h.logger.Error("Failed to fetch contacts", zap.Error(err))
		respondJSON(w, http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	respondJSON(w, http.StatusOK, dto.Response{
		Success: true,
		Message: "Contacts fetched successfully",
		Data:    contacts,
	})
}
