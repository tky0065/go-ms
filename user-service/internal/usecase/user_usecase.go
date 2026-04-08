package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/tky0065/go-ms-user-service/internal/domain"
	apperrors "github.com/tky0065/go-ms-user-service/internal/errors"
	"github.com/tky0065/go-ms-user-service/internal/repository"
	"github.com/tky0065/go-ms-user-service/internal/token"
)

// UserUseCase defines business operations on users.
type UserUseCase interface {
	Register(ctx context.Context, email, name, password string) (*domain.User, string, error)
	Login(ctx context.Context, email, password string) (*domain.User, string, error)
	GetByID(ctx context.Context, id string) (*domain.User, error)
	UpdateProfile(ctx context.Context, id, name string) (*domain.User, error)
}

type userUseCase struct {
	repo    repository.UserRepository
	tokenMgr *token.Manager
}

// New creates a UserUseCase with its dependencies injected.
func New(repo repository.UserRepository, tokenMgr *token.Manager) UserUseCase {
	return &userUseCase{repo: repo, tokenMgr: tokenMgr}
}

func (uc *userUseCase) Register(ctx context.Context, email, name, password string) (*domain.User, string, error) {
	existing, err := uc.repo.GetByEmail(ctx, email)
	if err != nil && !errors.Is(err, apperrors.ErrNotFound) {
		return nil, "", err
	}
	if existing != nil {
		return nil, "", apperrors.ErrEmailTaken
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", err
	}

	user := &domain.User{
		ID:           uuid.NewString(),
		Email:        email,
		Name:         name,
		PasswordHash: string(hash),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := uc.repo.Create(ctx, user); err != nil {
		return nil, "", err
	}

	accessToken, err := uc.tokenMgr.Generate(user.ID, user.Email)
	if err != nil {
		return nil, "", err
	}

	return user, accessToken, nil
}

func (uc *userUseCase) Login(ctx context.Context, email, password string) (*domain.User, string, error) {
	user, err := uc.repo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			return nil, "", apperrors.ErrInvalidCreds
		}
		return nil, "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, "", apperrors.ErrInvalidCreds
	}

	accessToken, err := uc.tokenMgr.Generate(user.ID, user.Email)
	if err != nil {
		return nil, "", err
	}

	return user, accessToken, nil
}

func (uc *userUseCase) GetByID(ctx context.Context, id string) (*domain.User, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *userUseCase) UpdateProfile(ctx context.Context, id, name string) (*domain.User, error) {
	user, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	user.Name = name
	if err := uc.repo.Update(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}
