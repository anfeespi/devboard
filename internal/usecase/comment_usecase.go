package usecase

import (
	"context"
	"fmt"

	"github.com/anfeespi/devboard/internal/domain"
)

// CommentRepository defines what CommentUseCase needs
type CommentRepository interface {
	Create(ctx context.Context, comment *domain.Comment) error
	GetByID(ctx context.Context, id string) (*domain.Comment, error)
	ListByTask(ctx context.Context, taskID string) ([]*domain.Comment, error)
	Delete(ctx context.Context, id string) error
}

// CommentUseCase orchestrates comment operations
type CommentUseCase struct {
	commentRepo CommentRepository
	taskQuery   TaskQueryRepository
}

// NewCommentUseCase constructor
func NewCommentUseCase(commentRepo CommentRepository, taskQuery TaskQueryRepository) *CommentUseCase {
	return &CommentUseCase{
		commentRepo: commentRepo,
		taskQuery:   taskQuery,
	}
}

// CreateComment adds a comment to a task.
func (uc *CommentUseCase) CreateComment(ctx context.Context, taskID, authorID, content string) (*domain.Comment, error) {
	_, err := uc.taskQuery.GetByID(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("task not found: %w", err)
	}

	comment, err := domain.NewComment(taskID, authorID, content)
	if err != nil {
		return nil, fmt.Errorf("creating comment: %w", err)
	}

	if err := uc.commentRepo.Create(ctx, comment); err != nil {
		return nil, fmt.Errorf("storing comment: %w", err)
	}

	return comment, nil
}

// ListTaskComments lists the comments of a task
func (uc *CommentUseCase) ListTaskComments(ctx context.Context, taskID string) ([]*domain.Comment, error) {
	comments, err := uc.commentRepo.ListByTask(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("listing comments: %w", err)
	}

	return comments, nil
}

// DeleteComment deletes a comment.
func (uc *CommentUseCase) DeleteComment(ctx context.Context, commentID, requesterID string) error {
	comment, err := uc.commentRepo.GetByID(ctx, commentID)
	if err != nil {
		return fmt.Errorf("obtaining comment: %w", err)
	}

	if comment.AuthorID != requesterID {
		return fmt.Errorf("only the author can delete their own comment: %w", domain.ErrForbidden)
	}

	return uc.commentRepo.Delete(ctx, commentID)
}
