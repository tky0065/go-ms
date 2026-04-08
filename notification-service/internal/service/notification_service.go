// Package service contains the core business logic for processing task events.
package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"github.com/tky0065/go-ms-notification-service/internal/domain"
	"github.com/tky0065/go-ms-notification-service/internal/notifier"
	"github.com/tky0065/go-ms-notification-service/internal/repository"
)

// TaskEvent mirrors the payload published by the task-service.
type TaskEvent struct {
	TaskID    string `json:"task_id"`
	ProjectID string `json:"project_id"`
	Status    string `json:"status"`
	EventType string `json:"event_type"`
	OccuredAt string `json:"occured_at"`
}

// NotificationService orchestrates saving and delivering notifications.
type NotificationService interface {
	Handle(ctx context.Context, event TaskEvent, rawPayload string) error
}

type notificationService struct {
	repo     repository.NotificationRepository
	notifier notifier.Notifier
}

// New creates a NotificationService with injected dependencies.
func New(repo repository.NotificationRepository, n notifier.Notifier) NotificationService {
	return &notificationService{repo: repo, notifier: n}
}

// Handle persists the event as a notification and dispatches it.
func (s *notificationService) Handle(ctx context.Context, event TaskEvent, rawPayload string) error {
	n := &domain.Notification{
		ID:        uuid.NewString(),
		TaskID:    event.TaskID,
		ProjectID: event.ProjectID,
		EventType: event.EventType,
		Payload:   rawPayload,
		Status:    domain.StatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Persist first — delivery is best-effort
	if err := s.repo.Save(ctx, n); err != nil {
		return err
	}

	// Attempt delivery
	if err := s.notifier.Send(n); err != nil {
		log.Error().Err(err).Str("notification_id", n.ID).Msg("notification delivery failed")
		_ = s.repo.UpdateStatus(ctx, n.ID, domain.StatusFailed)
		return err
	}

	_ = s.repo.UpdateStatus(ctx, n.ID, domain.StatusDelivered)
	return nil
}
