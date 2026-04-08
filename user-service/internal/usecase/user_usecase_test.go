package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/tky0065/go-ms-user-service/internal/domain"
	apperrors "github.com/tky0065/go-ms-user-service/internal/errors"
	"github.com/tky0065/go-ms-user-service/internal/usecase"
)

// ─── Mock Repository ──────────────────────────────────────────

type mockUserRepo struct {
	mock.Mock
}

func (m *mockUserRepo) Create(ctx context.Context, user *domain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *mockUserRepo) GetByID(ctx context.Context, id string) (*domain.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *mockUserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *mockUserRepo) Update(ctx context.Context, user *domain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

// ─── Mock Token Manager ───────────────────────────────────────
// We use a fake token manager that avoids needing real RSA keys in tests.

type mockTokenMgr struct{}

func (m *mockTokenMgr) Generate(userID, email string) (string, error) {
	return "mock.token.string", nil
}

// ─── Adapter: wrap mockTokenMgr to satisfy token.Manager interface ────────────
// Since token.Manager is a concrete struct, we define a minimal interface for the usecase.

// usecase_test uses a stub that satisfies the tokenGenerator interface
// by creating a real token.Manager from test keys. Instead, we use the
// approach of testing only the repo-level logic and mocking token generation
// via a fake manager shim.

// Simpler approach: just use a real token.Manager with generated test keys.
// This avoids coupling tests to the token package internals.

func newTestUseCase(t *testing.T, repo *mockUserRepo) usecase.UserUseCase {
	t.Helper()
	// Use the real token.Manager with keys generated once
	tokenMgr := newTestTokenManager(t)
	return usecase.New(repo, tokenMgr)
}

// ─── Tests ────────────────────────────────────────────────────

func TestRegister_Success(t *testing.T) {
	repo := &mockUserRepo{}
	uc := newTestUseCase(t, repo)

	repo.On("GetByEmail", mock.Anything, "alice@example.com").Return(nil, apperrors.ErrNotFound)
	repo.On("Create", mock.Anything, mock.AnythingOfType("*domain.User")).Return(nil)

	user, token, err := uc.Register(context.Background(), "alice@example.com", "Alice", "password123")

	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, "alice@example.com", user.Email)
	assert.NotEmpty(t, token)
	repo.AssertExpectations(t)
}

func TestRegister_EmailAlreadyTaken(t *testing.T) {
	repo := &mockUserRepo{}
	uc := newTestUseCase(t, repo)

	existing := &domain.User{ID: "1", Email: "alice@example.com", CreatedAt: time.Now()}
	repo.On("GetByEmail", mock.Anything, "alice@example.com").Return(existing, nil)

	_, _, err := uc.Register(context.Background(), "alice@example.com", "Alice", "password123")

	assert.ErrorIs(t, err, apperrors.ErrEmailTaken)
	repo.AssertExpectations(t)
}

func TestLogin_Success(t *testing.T) {
	repo := &mockUserRepo{}
	uc := newTestUseCase(t, repo)

	// Pre-hash "secret123"
	hash := mustHash("secret123")
	user := &domain.User{ID: "abc", Email: "bob@example.com", PasswordHash: hash, CreatedAt: time.Now()}
	repo.On("GetByEmail", mock.Anything, "bob@example.com").Return(user, nil)

	gotUser, tok, err := uc.Login(context.Background(), "bob@example.com", "secret123")

	assert.NoError(t, err)
	assert.Equal(t, "abc", gotUser.ID)
	assert.NotEmpty(t, tok)
}

func TestLogin_WrongPassword(t *testing.T) {
	repo := &mockUserRepo{}
	uc := newTestUseCase(t, repo)

	hash := mustHash("correctpassword")
	user := &domain.User{ID: "abc", Email: "bob@example.com", PasswordHash: hash, CreatedAt: time.Now()}
	repo.On("GetByEmail", mock.Anything, "bob@example.com").Return(user, nil)

	_, _, err := uc.Login(context.Background(), "bob@example.com", "wrongpassword")

	assert.ErrorIs(t, err, apperrors.ErrInvalidCreds)
}

func TestLogin_UserNotFound(t *testing.T) {
	repo := &mockUserRepo{}
	uc := newTestUseCase(t, repo)

	repo.On("GetByEmail", mock.Anything, "ghost@example.com").Return(nil, apperrors.ErrNotFound)

	_, _, err := uc.Login(context.Background(), "ghost@example.com", "pass")

	assert.ErrorIs(t, err, apperrors.ErrInvalidCreds)
}

func TestGetByID_NotFound(t *testing.T) {
	repo := &mockUserRepo{}
	uc := newTestUseCase(t, repo)

	repo.On("GetByID", mock.Anything, "unknown-id").Return(nil, apperrors.ErrNotFound)

	_, err := uc.GetByID(context.Background(), "unknown-id")
	assert.True(t, errors.Is(err, apperrors.ErrNotFound))
}

func TestUpdateProfile_Success(t *testing.T) {
	repo := &mockUserRepo{}
	uc := newTestUseCase(t, repo)

	user := &domain.User{ID: "xyz", Email: "carol@example.com", Name: "Carol", CreatedAt: time.Now()}
	repo.On("GetByID", mock.Anything, "xyz").Return(user, nil)
	repo.On("Update", mock.Anything, mock.AnythingOfType("*domain.User")).Return(nil)

	updated, err := uc.UpdateProfile(context.Background(), "xyz", "Carol Updated")

	assert.NoError(t, err)
	assert.Equal(t, "Carol Updated", updated.Name)
}
