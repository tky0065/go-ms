package service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/tky0065/go-ms-notification-service/internal/domain"
	"github.com/tky0065/go-ms-notification-service/internal/service"
)

// ─── Mock Repository ──────────────────────────────────────────

type mockRepo struct{ mock.Mock }

func (m *mockRepo) Save(ctx context.Context, n *domain.Notification) error {
	return m.Called(ctx, n).Error(0)
}
func (m *mockRepo) UpdateStatus(ctx context.Context, id string, status domain.NotificationStatus) error {
	return m.Called(ctx, id, status).Error(0)
}
func (m *mockRepo) ListByTask(ctx context.Context, taskID string) ([]*domain.Notification, error) {
	args := m.Called(ctx, taskID)
	return args.Get(0).([]*domain.Notification), args.Error(1)
}

// ─── Mock Notifier ────────────────────────────────────────────

type mockNotifier struct{ mock.Mock }

func (m *mockNotifier) Send(n *domain.Notification) error {
	return m.Called(n).Error(0)
}

// ─── Tests ────────────────────────────────────────────────────

func TestHandle_Success(t *testing.T) {
	repo := &mockRepo{}
	n := &mockNotifier{}
	svc := service.New(repo, n)

	repo.On("Save", mock.Anything, mock.AnythingOfType("*domain.Notification")).Return(nil)
	n.On("Send", mock.AnythingOfType("*domain.Notification")).Return(nil)
	repo.On("UpdateStatus", mock.Anything, mock.AnythingOfType("string"), domain.StatusDelivered).Return(nil)

	event := service.TaskEvent{
		TaskID:    "task-1",
		ProjectID: "proj-1",
		EventType: "task.created",
		Status:    "todo",
		OccuredAt: "2024-01-01T00:00:00Z",
	}

	err := svc.Handle(context.Background(), event, `{"task_id":"task-1"}`)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
	n.AssertExpectations(t)
}

func TestHandle_SaveFails(t *testing.T) {
	repo := &mockRepo{}
	n := &mockNotifier{}
	svc := service.New(repo, n)

	repo.On("Save", mock.Anything, mock.AnythingOfType("*domain.Notification")).
		Return(assert.AnError)

	event := service.TaskEvent{TaskID: "task-1", ProjectID: "proj-1", EventType: "task.created"}

	err := svc.Handle(context.Background(), event, `{}`)

	assert.Error(t, err)
	// Notifier should never be called if save fails
	n.AssertNotCalled(t, "Send")
}

func TestHandle_NotifierFails_StatusSetToFailed(t *testing.T) {
	repo := &mockRepo{}
	n := &mockNotifier{}
	svc := service.New(repo, n)

	repo.On("Save", mock.Anything, mock.AnythingOfType("*domain.Notification")).Return(nil)
	n.On("Send", mock.AnythingOfType("*domain.Notification")).Return(assert.AnError)
	repo.On("UpdateStatus", mock.Anything, mock.AnythingOfType("string"), domain.StatusFailed).Return(nil)

	event := service.TaskEvent{TaskID: "task-2", ProjectID: "proj-1", EventType: "task.updated"}

	err := svc.Handle(context.Background(), event, `{}`)

	assert.Error(t, err)
	// Verify status was set to failed
	repo.AssertCalled(t, "UpdateStatus", mock.Anything, mock.AnythingOfType("string"), domain.StatusFailed)
}

func TestHandle_TaskUpdatedEvent(t *testing.T) {
	repo := &mockRepo{}
	n := &mockNotifier{}
	svc := service.New(repo, n)

	var savedNotif *domain.Notification
	repo.On("Save", mock.Anything, mock.AnythingOfType("*domain.Notification")).
		Run(func(args mock.Arguments) {
			savedNotif = args.Get(1).(*domain.Notification)
		}).
		Return(nil)
	n.On("Send", mock.AnythingOfType("*domain.Notification")).Return(nil)
	repo.On("UpdateStatus", mock.Anything, mock.AnythingOfType("string"), domain.StatusDelivered).Return(nil)

	event := service.TaskEvent{
		TaskID:    "task-99",
		ProjectID: "proj-99",
		EventType: "task.updated",
		Status:    "in_progress",
	}

	err := svc.Handle(context.Background(), event, `{"task_id":"task-99","status":"in_progress"}`)

	assert.NoError(t, err)
	assert.Equal(t, "task.updated", savedNotif.EventType)
	assert.Equal(t, "task-99", savedNotif.TaskID)
	assert.Equal(t, domain.StatusPending, savedNotif.Status) // starts as pending
}
