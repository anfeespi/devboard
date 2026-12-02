package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/anfeespi/devboard/internal/domain"
	"github.com/anfeespi/devboard/internal/middlewares"
	"github.com/anfeespi/devboard/internal/usecase"
	"github.com/anfeespi/devboard/internal/validator"
)

// WorkspaceHandler handles the workspace endpoints
type WorkspaceHandler struct {
	usecase   *usecase.WorkspaceUseCase
	validator *validator.Validator
	logger    *slog.Logger
}

// NewWorkspaceHandler constructor
func NewWorkspaceHandler(uc *usecase.WorkspaceUseCase, v *validator.Validator, logger *slog.Logger) *WorkspaceHandler {
	return &WorkspaceHandler{usecase: uc, validator: v, logger: logger}
}

// Request DTOs
type createWorkspaceRequest struct {
	Name        string `json:"name"        validate:"required,min=2,max=100"`
	Description string `json:"description" validate:"max=500"`
}

type addMemberRequest struct {
	UserID string `json:"user_id" validate:"required,uuid4"`
	Role   string `json:"role"    validate:"required,oneof=admin member viewer"`
}

// Response DTOs
type workspaceResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description,omitempty"`
	CreatedBy   string    `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
}

type memberResponse struct {
	ID          string    `json:"id"`
	WorkspaceID string    `json:"workspace_id"`
	UserID      string    `json:"user_id"`
	Role        string    `json:"role"`
	JoinedAt    time.Time `json:"joined_at"`
}

// Response mappers
func toWorkspaceResponse(ws *domain.Workspace) workspaceResponse {
	return workspaceResponse{
		ID:          ws.ID,
		Name:        ws.Name,
		Slug:        ws.Slug,
		Description: ws.Description,
		CreatedBy:   ws.CreatedBy,
		CreatedAt:   ws.CreatedAt,
	}
}

func toMemberResponse(m *domain.WorkspaceMember) memberResponse {
	return memberResponse{
		ID:          m.ID,
		WorkspaceID: m.WorkspaceID,
		UserID:      m.UserID,
		Role:        string(m.Role),
		JoinedAt:    m.JoinedAt,
	}
}

// Create creates a workspace
//
// @Summary     Create workspace
// @Description Creates a new workspace. The creator is automatically added as admin.
// @Tags        workspaces
// @Accept      json
// @Produce     json
// @Param       request body     createWorkspaceRequest true "Workspace data"
// @Success     201     {object} workspaceResponse
// @Failure     400     {object} ProblemDetails
// @Failure     409     {object} ProblemDetails
// @Security    BearerAuth
// @Router      /workspaces [post]
func (h *WorkspaceHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createWorkspaceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, r, h.logger, domain.ErrInvalidInput)
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		if err := RespondValidationError(w, errs); err != nil {
			h.logger.ErrorContext(r.Context(), "error writing validation response",
				"error", err, "path", r.URL.Path)
		}
		return
	}

	userID := middlewares.GetUserID(r)
	if userID == "" {
		RespondError(w, r, h.logger, domain.ErrUnauthorized)
		return
	}

	ws, err := h.usecase.CreateWorkspace(r.Context(), req.Name, req.Description, userID)
	if err != nil {
		RespondError(w, r, h.logger, err)
		return
	}

	if err := RespondJSON(w, http.StatusCreated, toWorkspaceResponse(ws)); err != nil {
		h.logger.ErrorContext(r.Context(), "error writing json response",
			"error", err, "path", r.URL.Path)
	}
}

// List lists the authenticated user's workspaces
//
// @Summary     List my workspaces
// @Description Lists all workspaces where the authenticated user is a member
// @Tags        workspaces
// @Produce     json
// @Success     200 {object} PaginatedResponse[workspaceResponse]
// @Security    BearerAuth
// @Router      /workspaces [get]
func (h *WorkspaceHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := middlewares.GetUserID(r)
	if userID == "" {
		RespondError(w, r, h.logger, domain.ErrUnauthorized)
		return
	}

	workspaces, err := h.usecase.ListUserWorkspaces(r.Context(), userID)
	if err != nil {
		RespondError(w, r, h.logger, err)
		return
	}

	response := make([]workspaceResponse, len(workspaces))
	for i, ws := range workspaces {
		response[i] = toWorkspaceResponse(ws)
	}

	if err := RespondJSON(w, http.StatusOK, PaginatedResponse[workspaceResponse]{
		Data:    response,
		HasMore: false,
	}); err != nil {
		h.logger.ErrorContext(r.Context(), "error writing json response",
			"error", err, "path", r.URL.Path)
	}
}

// Get retrieves a workspace by ID
//
// @Summary     Get workspace
// @Description Retrieves a workspace. Only accessible to members.
// @Tags        workspaces
// @Produce     json
// @Param       id  path     string true "Workspace ID"
// @Success     200 {object} workspaceResponse
// @Failure     403 {object} ProblemDetails
// @Failure     404 {object} ProblemDetails
// @Security    BearerAuth
// @Router      /workspaces/{id} [get]
func (h *WorkspaceHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	userID := middlewares.GetUserID(r)
	if userID == "" {
		RespondError(w, r, h.logger, domain.ErrUnauthorized)
		return
	}

	ws, err := h.usecase.GetWorkspace(r.Context(), id, userID)
	if err != nil {
		RespondError(w, r, h.logger, err)
		return
	}

	if err := RespondJSON(w, http.StatusOK, toWorkspaceResponse(ws)); err != nil {
		h.logger.ErrorContext(r.Context(), "error writing json response",
			"error", err, "path", r.URL.Path)
	}
}

// AddMember adds a member to the workspace
//
// @Summary     Add member
// @Description Adds a user to the workspace. Admins only.
// @Tags        workspaces
// @Accept      json
// @Produce     json
// @Param       id      path     string           true "Workspace ID"
// @Param       request body     addMemberRequest true "Member data"
// @Success     201     {object} memberResponse
// @Failure     403     {object} ProblemDetails
// @Security    BearerAuth
// @Router      /workspaces/{id}/members [post]
func (h *WorkspaceHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	workspaceID := r.PathValue("id")
	requesterID := middlewares.GetUserID(r)
	if requesterID == "" {
		RespondError(w, r, h.logger, domain.ErrUnauthorized)
		return
	}

	var req addMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, r, h.logger, domain.ErrInvalidInput)
		return
	}

	if errs := h.validator.Validate(req); errs != nil {
		if err := RespondValidationError(w, errs); err != nil {
			h.logger.ErrorContext(r.Context(), "error writing validation response",
				"error", err, "path", r.URL.Path)
		}
		return
	}

	member, err := h.usecase.AddMember(r.Context(), workspaceID, requesterID, req.UserID, domain.WorkspaceRole(req.Role))
	if err != nil {
		RespondError(w, r, h.logger, err)
		return
	}

	if err := RespondJSON(w, http.StatusCreated, toMemberResponse(member)); err != nil {
		h.logger.ErrorContext(r.Context(), "error writing json response",
			"error", err, "path", r.URL.Path)
	}
}

// ListMembers lists the members of a workspace
//
// @Summary     List members
// @Description Lists all members of the workspace
// @Tags        workspaces
// @Produce     json
// @Param       id  path     string true "Workspace ID"
// @Success     200 {object} PaginatedResponse[memberResponse]
// @Security    BearerAuth
// @Router      /workspaces/{id}/members [get]
func (h *WorkspaceHandler) ListMembers(w http.ResponseWriter, r *http.Request) {
	workspaceID := r.PathValue("id")
	requesterID := middlewares.GetUserID(r)
	if requesterID == "" {
		RespondError(w, r, h.logger, domain.ErrUnauthorized)
		return
	}

	members, err := h.usecase.ListMembers(r.Context(), workspaceID, requesterID)
	if err != nil {
		RespondError(w, r, h.logger, err)
		return
	}

	response := make([]memberResponse, len(members))
	for i, m := range members {
		response[i] = toMemberResponse(m)
	}

	if err := RespondJSON(w, http.StatusOK, PaginatedResponse[memberResponse]{
		Data:    response,
		HasMore: false,
	}); err != nil {
		h.logger.ErrorContext(r.Context(), "error writing json response",
			"error", err, "path", r.URL.Path)
	}
}

// RemoveMember removes a member from the workspace
//
// @Summary     Remove member
// @Description Removes a user from the workspace. Admins only.
// @Tags        workspaces
// @Param       id     path string true "Workspace ID"
// @Param       userID path string true "ID of the user to remove"
// @Success     204    "No content"
// @Failure     403    {object} ProblemDetails
// @Security    BearerAuth
// @Router      /workspaces/{id}/members/{userID} [delete]
func (h *WorkspaceHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	workspaceID := r.PathValue("id")
	targetUserID := r.PathValue("userID")
	requesterID := middlewares.GetUserID(r)
	if requesterID == "" {
		RespondError(w, r, h.logger, domain.ErrUnauthorized)
		return
	}

	if err := h.usecase.RemoveMember(r.Context(), workspaceID, requesterID, targetUserID); err != nil {
		RespondError(w, r, h.logger, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
