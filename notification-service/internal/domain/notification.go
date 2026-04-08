package domain

import "time"

// NotificationStatus tracks whether a notification has been delivered.
type NotificationStatus string

const (
	StatusPending   NotificationStatus = "pending"
	StatusDelivered NotificationStatus = "delivered"
	StatusFailed    NotificationStatus = "failed"
)

// Notification is the core domain entity for the notification-service.
type Notification struct {
	ID        string
	TaskID    string
	ProjectID string
	EventType string // "task.created" | "task.updated"
	Payload   string // Raw JSON of the original event
	Status    NotificationStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}
