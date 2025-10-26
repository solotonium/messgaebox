package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/solotonium/messagebox/internal/constant"
	"github.com/solotonium/messagebox/internal/model"
	"github.com/solotonium/messagebox/internal/repo"
	"github.com/solotonium/messagebox/internal/service"
)

// Handler handles HTTP requests for Message operations
type Handler struct {
	svc    *service.Service
	logger *slog.Logger
}

// New creates a new Message handler
func New(s *service.Service) *Handler {
	return &Handler{
		svc:    s,
		logger: slog.Default().With("component", "messagebox_handler"),
	}
}

// APIResponse is a standard API response structure
type APIResponse struct {
	Success   bool        `json:"success"`
	Data      interface{} `json:"data,omitempty"`
	Text      string      `json:"text,omitempty"`
	ErrorCode string      `json:"errorCode,omitempty"`
}

type CreateMessageRequest struct {
	Message   *model.Message `json:"message"`
	CreatedBy string         `json:"createdBy"`
}

type UpdateMessageRequest struct {
	Message    *model.Message `json:"message"`
	UpdatedBy  string         `json:"updatedBy"`
	ChangeType string         `json:"changeType"`
}

// RegisterRoutes registers all routes with the HTTP mux
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	// CRUD operations
	mux.HandleFunc("POST /api/messages", h.CreateMessage)
	mux.HandleFunc("GET /api/messages/{id}", h.GetMessage)
	mux.HandleFunc("PUT /api/messages/{id}", h.UpdateMessage)
	mux.HandleFunc("DELETE /api/messages/{id}", h.DeleteMessage)
	mux.HandleFunc("GET /api/messages", h.ListMessages)
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("Happy and Healthy!"))
}

// CreateMessage handles POST /api/messages
func (h *Handler) CreateMessage(w http.ResponseWriter, r *http.Request) {
	h.logger.InfoContext(r.Context(), "Received create Message request", "method", r.Method, "path", r.URL.Path)

	var req CreateMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.WarnContext(r.Context(), "Invalid JSON in create Message request", "error", err)
		h.respondError(w, constants.ErrCodeInvalidJSON)
		return
	}

	if req.Message == nil {
		h.logger.WarnContext(r.Context(), "Message data missing in create request")
		h.respondError(w, constants.ErrCodeMissingMessageData)
		return
	}

	if req.CreatedBy == "" {
		h.logger.WarnContext(r.Context(), "CreatedBy missing in create request")
		h.respondError(w, constants.ErrCodeMissingCreatedBy)
		return
	}

	if err := h.svc.CreateMessage(r.Context(), req.Message, req.CreatedBy); err != nil {
		h.logger.ErrorContext(r.Context(), "Failed to create Message", "error", err)
		h.respondError(w, constants.ErrCodeCreateFailed)
		return
	}

	h.logger.InfoContext(r.Context(), "Message created successfully", "id", req.Message.ID, "createdBy", req.CreatedBy)
	h.respondSuccess(w, http.StatusCreated, req.Message, "Message created successfully")
}

// GetMessage handles GET /api/messages/{id}
func (h *Handler) GetMessage(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	h.logger.DebugContext(r.Context(), "Received get Message request", "id", id)

	if id == "" {
		h.logger.WarnContext(r.Context(), "Message ID missing in get request")
		h.respondError(w, constants.ErrCodeMissingID)
		return
	}

	m, err := h.svc.GetMessage(r.Context(), id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			h.logger.InfoContext(r.Context(), "Message not found", "id", id, "err", err)
			h.respondError(w, constants.ErrCodeNotFound)
			return
		}
		h.logger.ErrorContext(r.Context(), "Failed to get Message", "id", id, "err", err)
		h.respondError(w, constants.ErrCodeGetFailed)
		return
	}

	h.logger.DebugContext(r.Context(), "Message retrieved successfully", "id", id)
	h.respondSuccess(w, http.StatusOK, m, "")
}

// UpdateMessage handles PUT /api/messages/{id}
func (h *Handler) UpdateMessage(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	h.logger.InfoContext(r.Context(), "Received update Message request", "id", id)

	if id == "" {
		h.logger.WarnContext(r.Context(), "Message ID missing in update request")
		h.respondError(w, constants.ErrCodeMissingID)
		return
	}

	var req UpdateMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.ErrorContext(r.Context(), "Invalid JSON in update Message request", "id", id, "error", err)
		h.respondError(w, constants.ErrCodeInvalidJSON)
		return
	}

	if req.Message == nil {
		h.logger.WarnContext(r.Context(), "Message data missing in update request", "id", id)
		h.respondError(w, constants.ErrCodeMissingMessageData)
		return
	}

	if req.UpdatedBy == "" {
		h.logger.WarnContext(r.Context(), "UpdatedBy missing in update request", "id", id)
		h.respondError(w, constants.ErrCodeMissingUpdatedBy)
		return
	}

	// Ensure the ID matches
	req.Message.ID = id

	if err := h.svc.UpdateMessage(r.Context(), req.Message, req.UpdatedBy); err != nil {
		h.logger.ErrorContext(r.Context(), "Failed to update Message", "id", id, "err", err)
		h.respondError(w, constants.ErrCodeUpdateFailed)
		return
	}

	h.logger.InfoContext(r.Context(), "Message updated successfully", "id", id, "updatedBy", req.UpdatedBy)
	h.respondSuccess(w, http.StatusOK, req.Message, "Message updated")
}

// DeleteMessage handles DELETE /api/messages/{id}
func (h *Handler) DeleteMessage(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	h.logger.InfoContext(r.Context(), "Received delete Message request", "id", id)

	if id == "" {
		h.logger.WarnContext(r.Context(), "Message ID missing in delete request")
		h.respondError(w, constants.ErrCodeMissingID)
		return
	}

	deletedBy := r.Header.Get("X-User-ID")
	if deletedBy == "" {
		h.logger.ErrorContext(r.Context(), "X-User-ID header missing in delete request", "id", id)
		h.respondError(w, constants.ErrCodeMissingUserHeader)
		return
	}

	if err := h.svc.DeleteMessage(r.Context(), id, deletedBy); err != nil {
		h.logger.ErrorContext(r.Context(), "Failed to delete Message", "id", id, "error", err)
		h.respondError(w, constants.ErrCodeDeleteFailed)
		return
	}

	h.logger.InfoContext(r.Context(), "Message deleted successfully", "id", id, "deletedBy", deletedBy)
	h.respondSuccess(w, http.StatusOK, nil, "Message deleted successfully")
}

// ListMessages handles GET /api/messages
func (h *Handler) ListMessages(w http.ResponseWriter, r *http.Request) {
	h.logger.DebugContext(r.Context(), "Received list Messages request")

	// Parse query parameters
	query := r.URL.Query()
	filters := repo.Filters{
		Tag:       query.Get("tag"),
		State:     query.Get("state"),
		CreatedBy: query.Get("createdBy"),
	}

	// Parse limit and offset
	if limitStr := query.Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 {
			filters.Limit = limit
		}
	}
	if filters.Limit == 0 {
		filters.Limit = 20 // Default limit
	}

	if offsetStr := query.Get("offset"); offsetStr != "" {
		if offset, err := strconv.Atoi(offsetStr); err == nil && offset >= 0 {
			filters.Offset = offset
		}
	}

	messages, err := h.svc.ListMessages(r.Context(), filters)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "Failed to list Messages", "error", err)
		h.respondError(w, constants.ErrCodeListFailed)
		return
	}

	h.logger.DebugContext(r.Context(), "Messages listed successfully", "count", len(messages))
	h.respondSuccess(w, http.StatusOK, messages, "")
}

// GetMessagesByTag handles GET /api/manifesto/tag/{tag}
func (h *Handler) GetMessagesByTag(w http.ResponseWriter, r *http.Request) {
	tag := r.PathValue("tag")
	h.logger.DebugContext(r.Context(), "Received get Messages by tag request", "tag", tag)

	if tag == "" {
		h.logger.WarnContext(r.Context(), "Tag missing in get by tG request")
		h.respondError(w, constants.ErrCodeMissingTag)
		return
	}

	messages, err := h.svc.GetMessagesByTag(r.Context(), tag)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "Failed to get Messages by tag", "tag", tag, "error", err)
		h.respondError(w, constants.ErrCodeGetByTagFailed)
		return
	}

	h.logger.DebugContext(r.Context(), "Messages by tag retrieved successfully", "tag", tag, "count", len(messages))
	h.respondSuccess(w, http.StatusOK, messages, "")
}

func (h *Handler) respondSuccess(w http.ResponseWriter, statusCode int, data interface{}, txt string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	resp := APIResponse{
		Success: true,
		Data:    data,
		Text:    txt,
	}

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		h.logger.Error("Failed to write success response", "error", err)
	}
}

func (h *Handler) respondError(w http.ResponseWriter, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)

	resp := APIResponse{
		Success:   false,
		ErrorCode: code,
	}

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		h.logger.Error("Failed to write error response", "error", err, "errorCode", code)
	}
}
