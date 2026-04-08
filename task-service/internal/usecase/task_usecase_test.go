package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/tky0065/go-ms-task-service/internal/domain"
	apperrors "github.com/tky0065/go-ms-task-service/internal/errors"
	"github.com/tky0065/go-ms-task-service/internal/usecase"
)

// ─── Mock Repository ──────────────────────────────────────────

type mockTaskRepo struct{ mock.Mock }

func (m *mockTaskRepo) Create(ctx context.Context, t *domain.Task) error {
	return m.Called(ctx, t).Error(0)
}
func (m *mockTaskRepo) GetByID(ctx context.Context, id string) (*domain.Task, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Task), args.Error(1)
}
func (m *mockTaskRepo) ListByProject(ctx context.Context, projectID string) ([]*domain.Task, error) {
	args := m.Called(ctx, projectID)
	return args.Get(0).([]*domain.Task), args.Error(1)
}
func (m *mockTaskRepo) Update(ctx context.Context, t *domain.Task) error {
	return m.Called(ctx, t).Error(0)
}
func (m *mockTaskRepo) Delete(ctx context.Context, id string) error {
	return m.Called(ctx, id).Error(0)
}

// ─── Mock Kafka Publisher ─────────────────────────────────────

type mockPublisher struct{ mock.Mock }

func (m *mockPublisher) Publish(ctx context.Context, topic string, event any) error {
	return m.Called(ctx, topic, event).Error(0)
}
func (m *mockPublisher) Close() error { return nil }

// ─── Tests ────────────────────────────────────────────────────

func TestCreate_Success(t *testing.T) {
	repo := &mockTaskRepo{}
	pub := &mockPublisher{}
	uc := usecase.New(repo, pub)

	repo.On("Create", mock.Anything, mock.AnythingOfType("*domain.Task")).Return(nil)
	// Publisher is called in a goroutine — allow but don't require it
	pub.On("Publish", mock.Anything, "task.created", mock.Anything).Return(nil).Maybe()

	task, err := uc.Create(context.Background(), "proj-1", "user-1", "Fix bug", "details", domain.PriorityHigh, nil)

	assert.NoError(t, err)
	assert.NotEmpty(t, task.ID)
	assert.Equal(t, domain.StatusTodo, task.Status)
	assert.Equal(t, "proj-1", task.ProjectID)
	repo.AssertExpectations(t)
}

func TestGetByID_NotFound(t *testing.T) {
	repo := &mockTaskRepo{}
	pub := &mockPublisher{}
	uc := usecase.New(repo, pub)

	repo.On("GetByID", mock.Anything, "unknown").Return(nil, apperrors.ErrNotFound)

	_, err := uc.GetByID(context.Background(), "unknown")

	assert.ErrorIs(t, err, apperrors.ErrNotFound)
}

func TestChangeStatus_Success(t *testing.T) {
	repo := &mockTaskRepo{}
	pub := &mockPublisher{}
	uc := usecase.New(repo, pub)

	existing := &domain.Task{ID: "t1", ProjectID: "p1", Status: domain.StatusTodo, CreatedAt: time.Now()}
	repo.On("GetByID", mock.Anything, "t1").Return(existing, nil)
	repo.On("Update", mock.Anything, mock.AnythingOfType("*domain.Task")).Return(nil)
	pub.On("Publish", mock.Anything, "task.updated", mock.Anything).Return(nil).Maybe()

	task, err := uc.ChangeStatus(context.Background(), "t1", domain.StatusDone)

	assert.NoError(t, err)
	assert.Equal(t, domain.StatusDone, task.Status)
}

func TestUpdate_Success(t *testing.T) {
	repo := &mockTaskRepo{}
	pub := &mockPublisher{}
	uc := usecase.New(repo, pub)

	existing := &domain.Task{ID: "t1", ProjectID: "p1", Title: "Old", Status: domain.StatusTodo, CreatedAt: time.Now()}
	repo.On("GetByID", mock.Anything, "t1").Return(existing, nil)
	repo.On("Update", mock.Anything, mock.AnythingOfType("*domain.Task")).Return(nil)
	pub.On("Publish", mock.Anything, "task.updated", mock.Anything).Return(nil).Maybe()

	deadline := time.Now().Add(24 * time.Hour)
	task, err := uc.Update(context.Background(), "t1", "New Title", "desc", domain.StatusInProgress, domain.PriorityMedium, &deadline)

	assert.NoError(t, err)
	assert.Equal(t, "New Title", task.Title)
	assert.Equal(t, domain.StatusInProgress, task.Status)
	assert.Equal(t, domain.PriorityMedium, task.Priority)
}

func TestDelete_NotFound(t *testing.T) {
	repo := &mockTaskRepo{}
	pub := &mockPublisher{}
	uc := usecase.New(repo, pub)

	repo.On("GetByID", mock.Anything, "ghost").Return(nil, apperrors.ErrNotFound)

	err := uc.Delete(context.Background(), "ghost")
	assert.ErrorIs(t, err, apperrors.ErrNotFound)
}

func TestListByProject(t *testing.T) {
	repo := &mockTaskRepo{}
	pub := &mockPublisher{}
	uc := usecase.New(repo, pub)

	tasks := []*domain.Task{
		{ID: "t1", ProjectID: "p1"},
		{ID: "t2", ProjectID: "p1"},
	}
	repo.On("ListByProject", mock.Anything, "p1").Return(tasks, nil)

	result, err := uc.ListByProject(context.Background(), "p1")
	assert.NoError(t, err)
	assert.Len(t, result, 2)
}
