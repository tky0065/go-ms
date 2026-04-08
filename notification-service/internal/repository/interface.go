package repository

import (
	"context"

	"github.com/tky0065/go-ms-notification-service/internal/domain"
)

// NotificationRepository defines the persistence contract.
type NotificationRepository interface {
	Save(ctx context.Context, n *domain.Notification) error
	UpdateStatus(ctx context.Context, id string, status domain.NotificationStatus) error
	ListByTask(ctx context.Context, taskID string) ([]*domain.Notification, error)
}
