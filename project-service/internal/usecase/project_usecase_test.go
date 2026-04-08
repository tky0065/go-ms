package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/tky0065/go-ms-project-service/internal/domain"
	apperrors "github.com/tky0065/go-ms-project-service/internal/errors"
	"github.com/tky0065/go-ms-project-service/internal/usecase"
)

// ─── Mock Repository ──────────────────────────────────────────

type mockProjectRepo struct{ mock.Mock }

func (m *mockProjectRepo) Create(ctx context.Context, p *domain.Project) error {
	return m.Called(ctx, p).Error(0)
}
func (m *mockProjectRepo) GetByID(ctx context.Context, id string) (*domain.Project, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Project), args.Error(1)
}
func (m *mockProjectRepo) ListByOwner(ctx context.Context, ownerID string) ([]*domain.Project, error) {
	args := m.Called(ctx, ownerID)
	return args.Get(0).([]*domain.Project), args.Error(1)
}
func (m *mockProjectRepo) Update(ctx context.Context, p *domain.Project) error {
	return m.Called(ctx, p).Error(0)
}
func (m *mockProjectRepo) Delete(ctx context.Context, id string) error {
	return m.Called(ctx, id).Error(0)
}

// ─── Mock UserClient ──────────────────────────────────────────

type mockUserClient struct{ mock.Mock }

func (m *mockUserClient) UserExists(ctx context.Context, userID string) (bool, error) {
	args := m.Called(ctx, userID)
	return args.Bool(0), args.Error(1)
}

// ─── Tests ────────────────────────────────────────────────────

func TestCreate_Success(t *testing.T) {
	repo := &mockProjectRepo{}
	uc_mock := &mockUserClient{}
	uc := usecase.New(repo, uc_mock)

	uc_mock.On("UserExists", mock.Anything, "owner-1").Return(true, nil)
	repo.On("Create", mock.Anything, mock.AnythingOfType("*domain.Project")).Return(nil)

	p, err := uc.Create(context.Background(), "owner-1", "My Project", "desc")

	assert.NoError(t, err)
	assert.NotEmpty(t, p.ID)
	assert.Equal(t, "owner-1", p.OwnerID)
	assert.Equal(t, domain.StatusActive, p.Status)
	repo.AssertExpectations(t)
}

func TestCreate_OwnerNotFound(t *testing.T) {
	repo := &mockProjectRepo{}
	uc_mock := &mockUserClient{}
	uc := usecase.New(repo, uc_mock)

	uc_mock.On("UserExists", mock.Anything, "ghost-owner").Return(false, nil)

	_, err := uc.Create(context.Background(), "ghost-owner", "My Project", "desc")

	assert.ErrorIs(t, err, apperrors.ErrUserInvalid)
	repo.AssertNotCalled(t, "Create")
}

func TestUpdate_Forbidden(t *testing.T) {
	repo := &mockProjectRepo{}
	uc_mock := &mockUserClient{}
	uc := usecase.New(repo, uc_mock)

	existing := &domain.Project{ID: "p1", OwnerID: "owner-1", CreatedAt: time.Now()}
	repo.On("GetByID", mock.Anything, "p1").Return(existing, nil)

	_, err := uc.Update(context.Background(), "p1", "other-user", "name", "desc", domain.StatusActive)

	assert.ErrorIs(t, err, apperrors.ErrForbidden)
}

func TestUpdate_Success(t *testing.T) {
	repo := &mockProjectRepo{}
	uc_mock := &mockUserClient{}
	uc := usecase.New(repo, uc_mock)

	existing := &domain.Project{ID: "p1", OwnerID: "owner-1", Name: "Old", CreatedAt: time.Now()}
	repo.On("GetByID", mock.Anything, "p1").Return(existing, nil)
	repo.On("Update", mock.Anything, mock.AnythingOfType("*domain.Project")).Return(nil)

	updated, err := uc.Update(context.Background(), "p1", "owner-1", "New Name", "new desc", domain.StatusCompleted)

	assert.NoError(t, err)
	assert.Equal(t, "New Name", updated.Name)
	assert.Equal(t, domain.StatusCompleted, updated.Status)
}

func TestDelete_Forbidden(t *testing.T) {
	repo := &mockProjectRepo{}
	uc_mock := &mockUserClient{}
	uc := usecase.New(repo, uc_mock)

	existing := &domain.Project{ID: "p1", OwnerID: "owner-1", CreatedAt: time.Now()}
	repo.On("GetByID", mock.Anything, "p1").Return(existing, nil)

	err := uc.Delete(context.Background(), "p1", "not-the-owner")

	assert.ErrorIs(t, err, apperrors.ErrForbidden)
}

func TestDelete_Success(t *testing.T) {
	repo := &mockProjectRepo{}
	uc_mock := &mockUserClient{}
	uc := usecase.New(repo, uc_mock)

	existing := &domain.Project{ID: "p1", OwnerID: "owner-1", CreatedAt: time.Now()}
	repo.On("GetByID", mock.Anything, "p1").Return(existing, nil)
	repo.On("Delete", mock.Anything, "p1").Return(nil)

	err := uc.Delete(context.Background(), "p1", "owner-1")

	assert.NoError(t, err)
}

func TestListByOwner(t *testing.T) {
	repo := &mockProjectRepo{}
	uc_mock := &mockUserClient{}
	uc := usecase.New(repo, uc_mock)

	expected := []*domain.Project{
		{ID: "p1", OwnerID: "owner-1"},
		{ID: "p2", OwnerID: "owner-1"},
	}
	repo.On("ListByOwner", mock.Anything, "owner-1").Return(expected, nil)

	projects, err := uc.ListByOwner(context.Background(), "owner-1")

	assert.NoError(t, err)
	assert.Len(t, projects, 2)
}
