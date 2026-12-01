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

// CommentHandler handles the comment endpoints
type CommentHandler struct {
	usecase   *usecase.CommentUseCase
	validator *validator.Validator
	logger    *slog.Logger
}

// NewCommentHandler constructor
func NewCommentHandler(uc *usecase.CommentUseCase, v *validator.Validator, logger *slog.Logger) *CommentHandler {
	return &CommentHandler{usecase: uc, validator: v, logger: logger}
}

type createCommentRequest struct {
	Content string `json:"content" validate:"required,min=1,max=5000"`
}

type commentResponse struct {
	ID        string    `json:"id"`
	TaskID    string    `json:"task_id"`
	AuthorID  string    `json:"author_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func toCommentResponse(c *domain.Comment) commentResponse {
	return commentResponse{
		ID:        c.ID,
		TaskID:    c.TaskID,
		AuthorID:  c.AuthorID,
		Content:   c.Content,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
}

// Create adds a comment to a task
//
// @Summary     Create comment
// @Description Adds a comment to a task
// @Tags        comments
// @Accept      json
// @Produce     json
// @Param       id      path     string               true "Task ID"
// @Param       request body     createCommentRequest true "Content"
// @Success     201     {object} commentResponse
// @Security    BearerAuth
// @Router      /tasks/{id}/comments [post]
func (h *CommentHandler) Create(w http.ResponseWriter, r *http.Request) {
	taskID := r.PathValue("id")
	authorID := middlewares.GetUserID(r)
	if authorID == "" {
		RespondError(w, r, h.logger, domain.ErrUnauthorized)
		return
	}

	var req createCommentRequest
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

	comment, err := h.usecase.CreateComment(r.Context(), taskID, authorID, req.Content)
	if err != nil {
		RespondError(w, r, h.logger, err)
		return
	}

	if err := RespondJSON(w, http.StatusCreated, toCommentResponse(comment)); err != nil {
		h.logger.ErrorContext(r.Context(), "error writing json response",
			"error", err, "path", r.URL.Path)
	}
}

// ListByTask lists the comments of a task
//
// @Summary     List comments
// @Description Lists all comments of a task
// @Tags        comments
// @Produce     json
// @Param       id  path     string true "Task ID"
// @Success     200 {object} PaginatedResponse[commentResponse]
// @Security    BearerAuth
// @Router      /tasks/{id}/comments [get]
func (h *CommentHandler) ListByTask(w http.ResponseWriter, r *http.Request) {
	taskID := r.PathValue("id")

	comments, err := h.usecase.ListTaskComments(r.Context(), taskID)
	if err != nil {
		RespondError(w, r, h.logger, err)
		return
	}

	response := make([]commentResponse, len(comments))
	for i, c := range comments {
		response[i] = toCommentResponse(c)
	}

	if err := RespondJSON(w, http.StatusOK, PaginatedResponse[commentResponse]{
		Data:    response,
		HasMore: false,
	}); err != nil {
		h.logger.ErrorContext(r.Context(), "error writing json response",
			"error", err, "path", r.URL.Path)
	}
}

// Delete deletes a comment
//
// @Summary     Delete comment
// @Description Deletes a comment. Only the author can delete it.
// @Tags        comments
// @Param       id path string true "Comment ID"
// @Success     204 "No content"
// @Failure     403 {object} ProblemDetails
// @Security    BearerAuth
// @Router      /comments/{id} [delete]
func (h *CommentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	commentID := r.PathValue("id")
	requesterID := middlewares.GetUserID(r)
	if requesterID == "" {
		RespondError(w, r, h.logger, domain.ErrUnauthorized)
		return
	}

	if err := h.usecase.DeleteComment(r.Context(), commentID, requesterID); err != nil {
		RespondError(w, r, h.logger, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
