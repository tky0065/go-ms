package repository

import (
	"context"

	"github.com/tky0065/go-ms-user-service/internal/domain"
)

// UserRepository defines the persistence contract.
// All implementations (postgres, mock) must satisfy this interface.
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id string) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
}
