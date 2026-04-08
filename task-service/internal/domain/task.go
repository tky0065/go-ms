package domain

import "time"

// TaskStatus represents the lifecycle state of a task.
type TaskStatus string

// TaskPriority defines task urgency.
type TaskPriority string

const (
	StatusTodo       TaskStatus = "todo"
	StatusInProgress TaskStatus = "in_progress"
	StatusDone       TaskStatus = "done"
	StatusCancelled  TaskStatus = "cancelled"

	PriorityLow    TaskPriority = "low"
	PriorityMedium TaskPriority = "medium"
	PriorityHigh   TaskPriority = "high"
)

// Task is the core domain entity. No framework or DB dependencies.
type Task struct {
	ID          string
	ProjectID   string
	AssigneeID  string
	Title       string
	Description string
	Status      TaskStatus
	Priority    TaskPriority
	Deadline    *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
