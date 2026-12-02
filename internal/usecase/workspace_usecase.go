package usecase

import (
	"context"
	"fmt"

	"github.com/anfeespi/devboard/internal/domain"
)

// WorkspaceRepository defines what WorkspaceUseCase needs from the repository
type WorkspaceRepository interface {
	CreateWorkspace(ctx context.Context, ws *domain.Workspace) error
	GetWorkspaceByID(ctx context.Context, id string) (*domain.Workspace, error)
	GetWorkspaceBySlug(ctx context.Context, slug string) (*domain.Workspace, error)
	ListWorkspacesByUser(ctx context.Context, userID string) ([]*domain.Workspace, error)
	AddMember(ctx context.Context, member *domain.WorkspaceMember) error
	GetMember(ctx context.Context, workspaceID, userID string) (*domain.WorkspaceMember, error)
	ListMembers(ctx context.Context, workspaceID string) ([]*domain.WorkspaceMember, error)
	RemoveMember(ctx context.Context, workspaceID, userID string) error
}

// WorkspaceUseCase orchestrates workspace operations
type WorkspaceUseCase struct {
	repo WorkspaceRepository
}

// NewWorkspaceUseCase constructor
func NewWorkspaceUseCase(repo WorkspaceRepository) *WorkspaceUseCase {
	return &WorkspaceUseCase{repo: repo}
}

// CreateWorkspace creates a workspace and adds the creator as admin
func (uc *WorkspaceUseCase) CreateWorkspace(ctx context.Context, name, description, createdBy string) (*domain.Workspace, error) {
	slug := domain.GenerateSlug(name)
	existing, err := uc.repo.GetWorkspaceBySlug(ctx, slug)
	if err == nil && existing != nil {
		return nil, fmt.Errorf("workspace with slug %q: %w", slug, domain.ErrAlreadyExists)
	}

	ws := domain.NewWorkspace(name, description, createdBy)

	if err := uc.repo.CreateWorkspace(ctx, ws); err != nil {
		return nil, fmt.Errorf("creating workspace: %w", err)
	}

	member := domain.NewWorkspaceMember(ws.ID, createdBy, domain.WorkspaceRoleAdmin)

	if err := uc.repo.AddMember(ctx, member); err != nil {
		return nil, fmt.Errorf("adding creator as admin: %w", err)
	}

	return ws, nil
}

// GetWorkspace retrieves a workspace after verifying the user is a member
func (uc *WorkspaceUseCase) GetWorkspace(ctx context.Context, workspaceID, requesterID string) (*domain.Workspace, error) {
	if err := uc.requireMember(ctx, workspaceID, requesterID); err != nil {
		return nil, err
	}

	ws, err := uc.repo.GetWorkspaceByID(ctx, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("obtaining workspace: %w", err)
	}

	return ws, nil
}

// ListUserWorkspaces lists the authenticated user's workspaces
func (uc *WorkspaceUseCase) ListUserWorkspaces(ctx context.Context, userID string) ([]*domain.Workspace, error) {
	workspaces, err := uc.repo.ListWorkspacesByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("listing user workspaces: %w", err)
	}

	return workspaces, nil
}

// AddMember adds a member to the workspace.
func (uc *WorkspaceUseCase) AddMember(ctx context.Context, workspaceID, requesterID, newUserID string, role domain.WorkspaceRole) (*domain.WorkspaceMember, error) {
	if err := uc.requireAdmin(ctx, workspaceID, requesterID); err != nil {
		return nil, err
	}

	if !role.IsValid() {
		return nil, fmt.Errorf("invalid role %q: %w", role, domain.ErrInvalidInput)
	}

	member := domain.NewWorkspaceMember(workspaceID, newUserID, role)
	if err := uc.repo.AddMember(ctx, member); err != nil {
		return nil, fmt.Errorf("adding member: %w", err)
	}

	return member, nil
}

// ListMembers lists the members of a workspace.
func (uc *WorkspaceUseCase) ListMembers(ctx context.Context, workspaceID, requesterID string) ([]*domain.WorkspaceMember, error) {
	if err := uc.requireMember(ctx, workspaceID, requesterID); err != nil {
		return nil, err
	}

	return uc.repo.ListMembers(ctx, workspaceID)
}

// RemoveMember removes a member from the workspace.
func (uc *WorkspaceUseCase) RemoveMember(ctx context.Context, workspaceID, requesterID, targetUserID string) error {
	if err := uc.requireAdmin(ctx, workspaceID, requesterID); err != nil {
		return err
	}

	if requesterID == targetUserID {
		return fmt.Errorf("cannot remove yourself from the workspace: %w", domain.ErrForbidden)
	}

	return uc.repo.RemoveMember(ctx, workspaceID, targetUserID)
}

// requireMember verifies that the user is a member of the workspace.
func (uc *WorkspaceUseCase) requireMember(ctx context.Context, workspaceID, userID string) error {
	_, err := uc.repo.GetMember(ctx, workspaceID, userID)
	if err != nil {
		return fmt.Errorf("workspace access denied: %w", domain.ErrForbidden)
	}

	return nil
}

// requireAdmin verifies that the user is an admin of the workspace.
func (uc *WorkspaceUseCase) requireAdmin(ctx context.Context, workspaceID, userID string) error {
	member, err := uc.repo.GetMember(ctx, workspaceID, userID)
	if err != nil {
		return fmt.Errorf("workspace access denied: %w", domain.ErrForbidden)
	}

	if member.Role != domain.WorkspaceRoleAdmin {
		return fmt.Errorf("admin role required: %w", domain.ErrForbidden)
	}

	return nil
}
