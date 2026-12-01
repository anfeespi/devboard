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

// ProjectHandler handles the project endpoints
type ProjectHandler struct {
	usecase   *usecase.ProjectUseCase
	validator *validator.Validator
	logger    *slog.Logger
}

// NewProjectHandler constructor
func NewProjectHandler(uc *usecase.ProjectUseCase, v *validator.Validator, logger *slog.Logger) *ProjectHandler {
	return &ProjectHandler{usecase: uc, validator: v, logger: logger}
}

type createProjectRequest struct {
	WorkspaceID string `json:"workspace_id" validate:"required,uuid4"`
	Name        string `json:"name"         validate:"required,min=2,max=100"`
	Description string `json:"description"  validate:"max=500"`
}

type projectResponse struct {
	ID          string    `json:"id"`
	WorkspaceID string    `json:"workspace_id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	CreatedBy   string    `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
}

func toProjectResponse(p *domain.Project) projectResponse {
	return projectResponse{
		ID:          p.ID,
		WorkspaceID: p.WorkspaceID,
		Name:        p.Name,
		Description: p.Description,
		CreatedBy:   p.CreatedBy,
		CreatedAt:   p.CreatedAt,
	}
}

// Create creates a project
//
// @Summary     Create project
// @Description Creates a project within a workspace
// @Tags        projects
// @Accept      json
// @Produce     json
// @Param       request body     createProjectRequest true "Project data"
// @Success     201     {object} projectResponse
// @Security    BearerAuth
// @Router      /projects [post]
func (h *ProjectHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createProjectRequest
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

	project, err := h.usecase.CreateProject(r.Context(), req.WorkspaceID, req.Name, req.Description, userID)
	if err != nil {
		RespondError(w, r, h.logger, err)
		return
	}

	if err := RespondJSON(w, http.StatusCreated, toProjectResponse(project)); err != nil {
		h.logger.ErrorContext(r.Context(), "error writing json response",
			"error", err, "path", r.URL.Path)
	}
}

// Get retrieves a project by ID
//
// @Summary     Get project
// @Description Retrieves a project by its ID
// @Tags        projects
// @Produce     json
// @Param       id  path     string true "Project ID"
// @Success     200 {object} projectResponse
// @Security    BearerAuth
// @Router      /projects/{id} [get]
func (h *ProjectHandler) Get(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("id")
	userID := middlewares.GetUserID(r)
	if userID == "" {
		RespondError(w, r, h.logger, domain.ErrUnauthorized)
		return
	}

	project, err := h.usecase.GetProject(r.Context(), projectID, userID)
	if err != nil {
		RespondError(w, r, h.logger, err)
		return
	}

	if err := RespondJSON(w, http.StatusOK, toProjectResponse(project)); err != nil {
		h.logger.ErrorContext(r.Context(), "error writing json response",
			"error", err, "path", r.URL.Path)
	}
}

// ListByWorkspace lists the projects of a workspace
//
// @Summary     List workspace projects
// @Description Lists all projects of a workspace
// @Tags        projects
// @Produce     json
// @Param       id  path     string true "Workspace ID"
// @Success     200 {object} PaginatedResponse[projectResponse]
// @Security    BearerAuth
// @Router      /workspaces/{id}/projects [get]
func (h *ProjectHandler) ListByWorkspace(w http.ResponseWriter, r *http.Request) {
	workspaceID := r.PathValue("id")
	userID := middlewares.GetUserID(r)
	if userID == "" {
		RespondError(w, r, h.logger, domain.ErrUnauthorized)
		return
	}

	projects, err := h.usecase.ListWorkspaceProjects(r.Context(), workspaceID, userID)
	if err != nil {
		RespondError(w, r, h.logger, err)
		return
	}

	response := make([]projectResponse, len(projects))
	for i, p := range projects {
		response[i] = toProjectResponse(p)
	}

	if err := RespondJSON(w, http.StatusOK, PaginatedResponse[projectResponse]{
		Data:    response,
		HasMore: false,
	}); err != nil {
		h.logger.ErrorContext(r.Context(), "error writing json response",
			"error", err, "path", r.URL.Path)
	}
}
