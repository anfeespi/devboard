package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/anfeespi/devboard/internal/domain"
	generated "github.com/anfeespi/devboard/internal/repository/postgres/generated"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// WorkspaceRepository implements the workspace interfaces for the use cases
type WorkspaceRepository struct {
	pool    *pgxpool.Pool
	queries *generated.Queries
}

// NewWorkspaceRepository constructor
func NewWorkspaceRepository(pool *pgxpool.Pool) *WorkspaceRepository {
	return &WorkspaceRepository{
		pool:    pool,
		queries: generated.New(pool),
	}
}

// CreateWorkspace stores a workspace in PostgreSQL
func (r *WorkspaceRepository) CreateWorkspace(ctx context.Context, ws *domain.Workspace) error {
	var createdBy pgtype.UUID
	if err := createdBy.Scan(ws.CreatedBy); err != nil {
		return fmt.Errorf("created_by inválido: %w", domain.ErrInvalidInput)
	}

	result, err := r.queries.CreateWorkspace(ctx, generated.CreateWorkspaceParams{
		Name:        ws.Name,
		Slug:        ws.Slug,
		Description: ws.Description,
		CreatedBy:   createdBy,
	})
	if err != nil {
		return fmt.Errorf("inserting workspace on database: %w", err)
	}

	ws.ID = result.ID.String()
	ws.CreatedAt = result.CreatedAt.Time
	ws.UpdatedAt = result.UpdatedAt.Time

	return nil
}

// GetWorkspaceByID retrieves a workspace by ID
func (r *WorkspaceRepository) GetWorkspaceByID(ctx context.Context, id string) (*domain.Workspace, error) {
	var pgID pgtype.UUID
	if err := pgID.Scan(id); err != nil {
		return nil, fmt.Errorf("id inválido %s: %w", id, domain.ErrNotFound)
	}

	result, err := r.queries.GetWorkspaceByID(ctx, pgID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("workspace %s: %w", id, domain.ErrNotFound)
		}
		return nil, fmt.Errorf("consulting workspace %s: %w", id, err)
	}

	return toDomainWorkspace(result), nil
}

// GetWorkspaceBySlug retrieves a workspace by slug
func (r *WorkspaceRepository) GetWorkspaceBySlug(ctx context.Context, slug string) (*domain.Workspace, error) {
	result, err := r.queries.GetWorkspaceBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("workspace %s: %w", slug, domain.ErrNotFound)
		}
		return nil, fmt.Errorf("consulting workspace %s: %w", slug, err)
	}

	return toDomainWorkspace(result), nil
}

// ListWorkspacesByUser lists the workspaces where the user is a member
func (r *WorkspaceRepository) ListWorkspacesByUser(ctx context.Context, userID string) ([]*domain.Workspace, error) {
	var pgUserID pgtype.UUID
	if err := pgUserID.Scan(userID); err != nil {
		return nil, fmt.Errorf("user_id inválido: %w", domain.ErrInvalidInput)
	}

	results, err := r.queries.ListWorkspacesByUser(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("listing workspace of the user: %w", err)
	}

	workspaces := make([]*domain.Workspace, len(results))
	for i, result := range results {
		workspaces[i] = toDomainWorkspace(result)
	}

	return workspaces, nil
}

// AddMember adds a user to a workspace with a role
func (r *WorkspaceRepository) AddMember(ctx context.Context, member *domain.WorkspaceMember) error {
	var wsID, userID pgtype.UUID

	if err := wsID.Scan(member.WorkspaceID); err != nil {
		return fmt.Errorf("workspace_id inválido: %w", domain.ErrInvalidInput)
	}
	if err := userID.Scan(member.UserID); err != nil {
		return fmt.Errorf("user_id inválido: %w", domain.ErrInvalidInput)
	}

	result, err := r.queries.AddWorkspaceMember(ctx, generated.AddWorkspaceMemberParams{
		WorkspaceID: wsID,
		UserID:      userID,
		Role:        string(member.Role),
	})
	if err != nil {
		return fmt.Errorf("adding member to the workspace: %w", err)
	}

	member.ID = result.ID.String()
	member.JoinedAt = result.JoinedAt.Time

	return nil
}

// GetMember retrieves a user's membership in a workspace
func (r *WorkspaceRepository) GetMember(ctx context.Context, workspaceID, userID string) (*domain.WorkspaceMember, error) {
	var pgWsID, pgUserID pgtype.UUID

	if err := pgWsID.Scan(workspaceID); err != nil {
		return nil, fmt.Errorf("workspace_id inválido: %w", domain.ErrNotFound)
	}
	if err := pgUserID.Scan(userID); err != nil {
		return nil, fmt.Errorf("user_id inválido: %w", domain.ErrNotFound)
	}

	result, err := r.queries.GetWorkspaceMember(ctx, generated.GetWorkspaceMemberParams{
		WorkspaceID: pgWsID,
		UserID:      pgUserID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("membership not found: %w", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("consulting membership: %w", err)
	}

	return toDomainMember(result), nil
}

// ListMembers lists all members of a workspace
func (r *WorkspaceRepository) ListMembers(ctx context.Context, workspaceID string) ([]*domain.WorkspaceMember, error) {
	var pgWsID pgtype.UUID
	if err := pgWsID.Scan(workspaceID); err != nil {
		return nil, fmt.Errorf("workspace_id inválido: %w", domain.ErrInvalidInput)
	}

	results, err := r.queries.ListWorkspaceMembers(ctx, pgWsID)
	if err != nil {
		return nil, fmt.Errorf("listing workspace members: %w", err)
	}

	members := make([]*domain.WorkspaceMember, len(results))
	for i, m := range results {
		members[i] = toDomainMember(m)
	}

	return members, nil
}

// RemoveMember removes a member from the workspace
func (r *WorkspaceRepository) RemoveMember(ctx context.Context, workspaceID, userID string) error {
	var pgWsID, pgUserID pgtype.UUID

	if err := pgWsID.Scan(workspaceID); err != nil {
		return fmt.Errorf("workspace_id inválido: %w", domain.ErrInvalidInput)
	}
	if err := pgUserID.Scan(userID); err != nil {
		return fmt.Errorf("user_id inválido: %w", domain.ErrInvalidInput)
	}

	return r.queries.RemoveWorkspaceMember(ctx, generated.RemoveWorkspaceMemberParams{
		WorkspaceID: pgWsID,
		UserID:      pgUserID,
	})
}

// toDomainWorkspace converts the sqlc-generated model to the domain model
func toDomainWorkspace(w generated.Workspace) *domain.Workspace {
	return &domain.Workspace{
		ID:          w.ID.String(),
		Name:        w.Name,
		Slug:        w.Slug,
		Description: w.Description,
		CreatedBy:   w.CreatedBy.String(),
		CreatedAt:   w.CreatedAt.Time,
		UpdatedAt:   w.UpdatedAt.Time,
	}
}

// toDomainMember converts the sqlc membership model to the domain model
func toDomainMember(m generated.WorkspaceMember) *domain.WorkspaceMember {
	return &domain.WorkspaceMember{
		ID:          m.ID.String(),
		WorkspaceID: m.WorkspaceID.String(),
		UserID:      m.UserID.String(),
		Role:        domain.WorkspaceRole(m.Role),
		JoinedAt:    m.JoinedAt.Time,
	}
}
