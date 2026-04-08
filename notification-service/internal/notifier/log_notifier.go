// Package notifier handles the actual delivery of notifications.
// Currently it logs to stdout. Can be extended to email, WebSocket, push, etc.
package notifier

import (
	"github.com/rs/zerolog/log"
	"github.com/tky0065/go-ms-notification-service/internal/domain"
)

// Notifier defines the contract for sending a notification.
type Notifier interface {
	Send(n *domain.Notification) error
}

type logNotifier struct{}

// NewLogNotifier returns a notifier that logs notifications to stdout.
// Replace or extend this with email/WebSocket notifiers without changing the service layer.
func NewLogNotifier() Notifier {
	return &logNotifier{}
}

func (l *logNotifier) Send(n *domain.Notification) error {
	log.Info().
		Str("notification_id", n.ID).
		Str("task_id", n.TaskID).
		Str("project_id", n.ProjectID).
		Str("event_type", n.EventType).
		Str("payload", n.Payload).
		Msg("📬 notification dispatched")
	return nil
}
