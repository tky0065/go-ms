package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/tky0065/go-ms-task-service/internal/domain"
	apperrors "github.com/tky0065/go-ms-task-service/internal/errors"
	"github.com/tky0065/go-ms-task-service/internal/kafka"
	"github.com/tky0065/go-ms-task-service/internal/repository"
)

const (
	topicTaskCreated = "task.created"
	topicTaskUpdated = "task.updated"
)

// TaskUseCase defines all business operations on tasks.
type TaskUseCase interface {
	Create(ctx context.Context, projectID, assigneeID, title, description string, priority domain.TaskPriority, deadline *time.Time) (*domain.Task, error)
	GetByID(ctx context.Context, id string) (*domain.Task, error)
	ListByProject(ctx context.Context, projectID string) ([]*domain.Task, error)
	Update(ctx context.Context, id, title, description string, status domain.TaskStatus, priority domain.TaskPriority, deadline *time.Time) (*domain.Task, error)
	ChangeStatus(ctx context.Context, id string, status domain.TaskStatus) (*domain.Task, error)
	Delete(ctx context.Context, id string) error
}

type taskUseCase struct {
	repo      repository.TaskRepository
	publisher kafka.EventPublisher
}

// New creates a TaskUseCase with injected dependencies.
func New(repo repository.TaskRepository, publisher kafka.EventPublisher) TaskUseCase {
	return &taskUseCase{repo: repo, publisher: publisher}
}

func (uc *taskUseCase) Create(ctx context.Context, projectID, assigneeID, title, description string, priority domain.TaskPriority, deadline *time.Time) (*domain.Task, error) {
	task := &domain.Task{
		ID:          uuid.NewString(),
		ProjectID:   projectID,
		AssigneeID:  assigneeID,
		Title:       title,
		Description: description,
		Status:      domain.StatusTodo,
		Priority:    priority,
		Deadline:    deadline,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := uc.repo.Create(ctx, task); err != nil {
		return nil, err
	}

	// Publish event asynchronously — failure is non-blocking (best-effort)
	go func() {
		event := kafka.TaskEvent{
			TaskID:    task.ID,
			ProjectID: task.ProjectID,
			Status:    string(task.Status),
			EventType: topicTaskCreated,
			OccuredAt: task.CreatedAt.Format(time.RFC3339),
		}
		_ = uc.publisher.Publish(context.Background(), topicTaskCreated, event)
	}()

	return task, nil
}

func (uc *taskUseCase) GetByID(ctx context.Context, id string) (*domain.Task, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *taskUseCase) ListByProject(ctx context.Context, projectID string) ([]*domain.Task, error) {
	return uc.repo.ListByProject(ctx, projectID)
}

func (uc *taskUseCase) Update(ctx context.Context, id, title, description string, status domain.TaskStatus, priority domain.TaskPriority, deadline *time.Time) (*domain.Task, error) {
	task, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	task.Title = title
	task.Description = description
	task.Status = status
	task.Priority = priority
	task.Deadline = deadline
	task.UpdatedAt = time.Now()

	if err := uc.repo.Update(ctx, task); err != nil {
		return nil, err
	}

	go func() {
		event := kafka.TaskEvent{
			TaskID:    task.ID,
			ProjectID: task.ProjectID,
			Status:    string(task.Status),
			EventType: topicTaskUpdated,
			OccuredAt: task.UpdatedAt.Format(time.RFC3339),
		}
		_ = uc.publisher.Publish(context.Background(), topicTaskUpdated, event)
	}()

	return task, nil
}

func (uc *taskUseCase) ChangeStatus(ctx context.Context, id string, status domain.TaskStatus) (*domain.Task, error) {
	task, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	task.Status = status
	task.UpdatedAt = time.Now()

	if err := uc.repo.Update(ctx, task); err != nil {
		return nil, err
	}

	go func() {
		event := kafka.TaskEvent{
			TaskID:    task.ID,
			ProjectID: task.ProjectID,
			Status:    string(task.Status),
			EventType: topicTaskUpdated,
			OccuredAt: task.UpdatedAt.Format(time.RFC3339),
		}
		_ = uc.publisher.Publish(context.Background(), topicTaskUpdated, event)
	}()

	return task, nil
}

func (uc *taskUseCase) Delete(ctx context.Context, id string) error {
	_, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return apperrors.ErrNotFound
	}
	return uc.repo.Delete(ctx, id)
}
