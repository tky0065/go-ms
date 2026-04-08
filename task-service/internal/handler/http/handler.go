package http

import (
	"errors"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"

	"github.com/tky0065/go-ms-task-service/internal/domain"
	apperrors "github.com/tky0065/go-ms-task-service/internal/errors"
	"github.com/tky0065/go-ms-task-service/internal/usecase"
)

var v = validator.New()

// Handler handles all HTTP routes for the task-service.
type Handler struct {
	uc usecase.TaskUseCase
}

// New creates a new HTTP handler.
func New(uc usecase.TaskUseCase) *Handler {
	return &Handler{uc: uc}
}

// RegisterRoutes mounts all routes on the Fiber app.
func (h *Handler) RegisterRoutes(app *fiber.App) {
	v1 := app.Group("/api/v1")
	tasks := v1.Group("/tasks")

	tasks.Post("/", h.Create)
	tasks.Get("/project/:projectID", h.ListByProject)
	tasks.Get("/:id", h.GetByID)
	tasks.Put("/:id", h.Update)
	tasks.Patch("/:id/status", h.ChangeStatus)
	tasks.Delete("/:id", h.Delete)
}

// ─── DTOs ────────────────────────────────────────────────────

type createRequest struct {
	ProjectID   string               `json:"project_id"   validate:"required"`
	AssigneeID  string               `json:"assignee_id"  validate:"required"`
	Title       string               `json:"title"        validate:"required,min=2,max=200"`
	Description string               `json:"description"  validate:"max=2000"`
	Priority    domain.TaskPriority  `json:"priority"     validate:"required,oneof=low medium high"`
	Deadline    *time.Time           `json:"deadline"`
}

type updateRequest struct {
	Title       string               `json:"title"        validate:"required,min=2,max=200"`
	Description string               `json:"description"  validate:"max=2000"`
	Status      domain.TaskStatus    `json:"status"       validate:"required,oneof=todo in_progress done cancelled"`
	Priority    domain.TaskPriority  `json:"priority"     validate:"required,oneof=low medium high"`
	Deadline    *time.Time           `json:"deadline"`
}

type changeStatusRequest struct {
	Status domain.TaskStatus `json:"status" validate:"required,oneof=todo in_progress done cancelled"`
}

type taskResponse struct {
	ID          string     `json:"id"`
	ProjectID   string     `json:"project_id"`
	AssigneeID  string     `json:"assignee_id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	Deadline    *time.Time `json:"deadline,omitempty"`
	CreatedAt   string     `json:"created_at"`
	UpdatedAt   string     `json:"updated_at"`
}

// ─── Handlers ────────────────────────────────────────────────

// Create godoc: POST /api/v1/tasks
func (h *Handler) Create(c *fiber.Ctx) error {
	var req createRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	if errs := validateStruct(req); errs != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"errors": errs})
	}

	task, err := h.uc.Create(c.Context(), req.ProjectID, req.AssigneeID, req.Title, req.Description, req.Priority, req.Deadline)
	if err != nil {
		return mapError(err)
	}
	return c.Status(fiber.StatusCreated).JSON(toResponse(task))
}

// GetByID godoc: GET /api/v1/tasks/:id
func (h *Handler) GetByID(c *fiber.Ctx) error {
	task, err := h.uc.GetByID(c.Context(), c.Params("id"))
	if err != nil {
		return mapError(err)
	}
	return c.JSON(toResponse(task))
}

// ListByProject godoc: GET /api/v1/tasks/project/:projectID
func (h *Handler) ListByProject(c *fiber.Ctx) error {
	tasks, err := h.uc.ListByProject(c.Context(), c.Params("projectID"))
	if err != nil {
		return mapError(err)
	}
	resp := make([]taskResponse, 0, len(tasks))
	for _, t := range tasks {
		resp = append(resp, toResponse(t))
	}
	return c.JSON(resp)
}

// Update godoc: PUT /api/v1/tasks/:id
func (h *Handler) Update(c *fiber.Ctx) error {
	var req updateRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	if errs := validateStruct(req); errs != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"errors": errs})
	}

	task, err := h.uc.Update(c.Context(), c.Params("id"), req.Title, req.Description, req.Status, req.Priority, req.Deadline)
	if err != nil {
		return mapError(err)
	}
	return c.JSON(toResponse(task))
}

// ChangeStatus godoc: PATCH /api/v1/tasks/:id/status
func (h *Handler) ChangeStatus(c *fiber.Ctx) error {
	var req changeStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	if errs := validateStruct(req); errs != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"errors": errs})
	}

	task, err := h.uc.ChangeStatus(c.Context(), c.Params("id"), req.Status)
	if err != nil {
		return mapError(err)
	}
	return c.JSON(toResponse(task))
}

// Delete godoc: DELETE /api/v1/tasks/:id
func (h *Handler) Delete(c *fiber.Ctx) error {
	if err := h.uc.Delete(c.Context(), c.Params("id")); err != nil {
		return mapError(err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// ─── Helpers ─────────────────────────────────────────────────

type fieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func validateStruct(s any) []fieldError {
	err := v.Struct(s)
	if err == nil {
		return nil
	}
	var errs []fieldError
	for _, fe := range err.(validator.ValidationErrors) {
		errs = append(errs, fieldError{Field: fe.Field(), Message: msgForTag(fe.Tag())})
	}
	return errs
}

func msgForTag(tag string) string {
	switch tag {
	case "required":
		return "this field is required"
	case "min":
		return "value is too short"
	case "max":
		return "value is too long"
	case "oneof":
		return "invalid value"
	default:
		return "invalid value"
	}
}

func toResponse(t *domain.Task) taskResponse {
	return taskResponse{
		ID:          t.ID,
		ProjectID:   t.ProjectID,
		AssigneeID:  t.AssigneeID,
		Title:       t.Title,
		Description: t.Description,
		Status:      string(t.Status),
		Priority:    string(t.Priority),
		Deadline:    t.Deadline,
		CreatedAt:   t.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   t.UpdatedAt.Format(time.RFC3339),
	}
}

func mapError(err error) error {
	switch {
	case errors.Is(err, apperrors.ErrNotFound):
		return fiber.NewError(fiber.StatusNotFound, "task not found")
	case errors.Is(err, apperrors.ErrForbidden):
		return fiber.NewError(fiber.StatusForbidden, "access denied")
	default:
		return fiber.NewError(fiber.StatusInternalServerError, "internal server error")
	}
}
