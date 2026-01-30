package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"

	models "github.com/aleksandarpetrovski1981-ux/xm_company/internal"
	"github.com/aleksandarpetrovski1981-ux/xm_company/internal/events"
	"github.com/aleksandarpetrovski1981-ux/xm_company/internal/service"
	"github.com/aleksandarpetrovski1981-ux/xm_company/pkg/errors"
	"github.com/gorilla/mux"
)

// CompanyHandler handles HTTP requests for companies
type CompanyHandler struct {
	service      service.CompanyService
	eventService events.EventService
}

// NewCompanyHandler creates a new company handler
func NewCompanyHandler(service service.CompanyService, eventService events.EventService) *CompanyHandler {
	return &CompanyHandler{
		service:      service,
		eventService: eventService,
	}
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}

// CreateCompany handles POST /api/v1/companies
func (h *CompanyHandler) CreateCompany(w http.ResponseWriter, r *http.Request) {
	// Read request body
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	defer r.Body.Close()

	// Restore body for processing
	r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	var req models.CreateCompanyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	// Create company
	company, err := h.service.Create(r.Context(), &req)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	// Prepare response
	responseBytes, _ := json.Marshal(company)

	// Create event
	h.createEvent(r.URL.Path, r.Method, string(bodyBytes), string(responseBytes))

	// Send response
	respondWithJSON(w, http.StatusCreated, company)
}

// GetCompany handles GET /api/v1/companies/{uuid}
func (h *CompanyHandler) GetCompany(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	uuid := vars["uuid"]

	company, err := h.service.GetByUUID(r.Context(), uuid)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	respondWithJSON(w, http.StatusOK, company)
}

// PatchCompany handles PATCH /api/v1/companies/{uuid}
func (h *CompanyHandler) PatchCompany(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	uuid := vars["uuid"]

	// Read request body
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	defer r.Body.Close()

	// Restore body for processing
	r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	var req models.PatchCompanyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	// Update company
	company, err := h.service.Patch(r.Context(), uuid, &req)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	// Prepare response
	responseBytes, _ := json.Marshal(company)

	// Create event
	h.createEvent(r.URL.Path, r.Method, string(bodyBytes), string(responseBytes))

	// Send response
	respondWithJSON(w, http.StatusOK, company)
}

// DeleteCompany handles DELETE /api/v1/companies/{uuid}
func (h *CompanyHandler) DeleteCompany(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	uuid := vars["uuid"]

	err := h.service.Delete(r.Context(), uuid)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	// Create event (no request/response body for delete)
	h.createEvent(r.URL.Path, r.Method, "", `{"message":"company deleted"}`)

	w.WriteHeader(http.StatusNoContent)
}

// createEvent creates a dummy event
func (h *CompanyHandler) createEvent(url, method, request, response string) {
	var ctx context.Context
	event := &models.Event{
		URL:      url,
		Method:   method,
		Request:  request,
		Response: response,
	}
	_ = h.eventService.CreateEvent(ctx, event)
}

// Helper functions

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, ErrorResponse{Error: message})
}

func handleServiceError(w http.ResponseWriter, err error) {
	switch err {
	case errors.ErrCompanyNotFound:
		respondWithError(w, http.StatusNotFound, err.Error())
	case errors.ErrCompanyNameRequired, errors.ErrInvalidCompanyType, errors.ErrInvalidEmployeeCount:
		respondWithError(w, http.StatusBadRequest, err.Error())
	case errors.ErrDuplicateCompanyName:
		respondWithError(w, http.StatusConflict, err.Error())
	default:
		respondWithError(w, http.StatusInternalServerError, "internal server error")
	}
}
