package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/tky0065/go-ms-project-service/internal/domain"
	apperrors "github.com/tky0065/go-ms-project-service/internal/errors"
	"github.com/tky0065/go-ms-project-service/internal/repository"
	"github.com/tky0065/go-ms-project-service/internal/userclient"
)

// ProjectUseCase defines all business operations on projects.
type ProjectUseCase interface {
	Create(ctx context.Context, ownerID, name, description string) (*domain.Project, error)
	GetByID(ctx context.Context, id string) (*domain.Project, error)
	ListByOwner(ctx context.Context, ownerID string) ([]*domain.Project, error)
	Update(ctx context.Context, id, requesterID, name, description string, status domain.ProjectStatus) (*domain.Project, error)
	Delete(ctx context.Context, id, requesterID string) error
}

type projectUseCase struct {
	repo       repository.ProjectRepository
	userClient userclient.UserClient
}

// New creates a ProjectUseCase with injected dependencies.
func New(repo repository.ProjectRepository, userClient userclient.UserClient) ProjectUseCase {
	return &projectUseCase{repo: repo, userClient: userClient}
}

func (uc *projectUseCase) Create(ctx context.Context, ownerID, name, description string) (*domain.Project, error) {
	// Validate owner via gRPC call to user-service
	exists, err := uc.userClient.UserExists(ctx, ownerID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, apperrors.ErrUserInvalid
	}

	p := &domain.Project{
		ID:          uuid.NewString(),
		OwnerID:     ownerID,
		Name:        name,
		Description: description,
		Status:      domain.StatusActive,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := uc.repo.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (uc *projectUseCase) GetByID(ctx context.Context, id string) (*domain.Project, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *projectUseCase) ListByOwner(ctx context.Context, ownerID string) ([]*domain.Project, error) {
	return uc.repo.ListByOwner(ctx, ownerID)
}

func (uc *projectUseCase) Update(ctx context.Context, id, requesterID, name, description string, status domain.ProjectStatus) (*domain.Project, error) {
	p, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Only the owner can update their project
	if p.OwnerID != requesterID {
		return nil, apperrors.ErrForbidden
	}

	p.Name = name
	p.Description = description
	p.Status = status
	p.UpdatedAt = time.Now()

	if err := uc.repo.Update(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (uc *projectUseCase) Delete(ctx context.Context, id, requesterID string) error {
	p, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if p.OwnerID != requesterID {
		return apperrors.ErrForbidden
	}

	if err := uc.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			return apperrors.ErrNotFound
		}
		return err
	}
	return nil
}
