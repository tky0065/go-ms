package domain

import "time"

// ProjectStatus represents the lifecycle state of a project.
type ProjectStatus string

const (
	StatusActive    ProjectStatus = "active"
	StatusArchived  ProjectStatus = "archived"
	StatusCompleted ProjectStatus = "completed"
)

// Project is the core domain entity. No framework or DB dependencies.
type Project struct {
	ID          string
	OwnerID     string
	Name        string
	Description string
	Status      ProjectStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
