package http

import (
	"errors"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"

	"github.com/tky0065/go-ms-project-service/internal/domain"
	apperrors "github.com/tky0065/go-ms-project-service/internal/errors"
	"github.com/tky0065/go-ms-project-service/internal/usecase"
)

var v = validator.New()

// Handler handles all HTTP routes for the project-service.
type Handler struct {
	uc usecase.ProjectUseCase
}

// New creates a new HTTP handler.
func New(uc usecase.ProjectUseCase) *Handler {
	return &Handler{uc: uc}
}

// RegisterRoutes mounts all routes on the Fiber app.
func (h *Handler) RegisterRoutes(app *fiber.App) {
	v1 := app.Group("/api/v1")
	projects := v1.Group("/projects")

	projects.Post("/", h.Create)
	projects.Get("/owner/:ownerID", h.ListByOwner)
	projects.Get("/:id", h.GetByID)
	projects.Put("/:id", h.Update)
	projects.Delete("/:id", h.Delete)
}

// ─── DTOs ────────────────────────────────────────────────────

type createRequest struct {
	OwnerID     string `json:"owner_id"     validate:"required,uuid"`
	Name        string `json:"name"         validate:"required,min=2,max=150"`
	Description string `json:"description"  validate:"max=1000"`
}

type updateRequest struct {
	RequesterID string               `json:"requester_id" validate:"required,uuid"`
	Name        string               `json:"name"         validate:"required,min=2,max=150"`
	Description string               `json:"description"  validate:"max=1000"`
	Status      domain.ProjectStatus `json:"status"       validate:"required,oneof=active archived completed"`
}

type projectResponse struct {
	ID          string `json:"id"`
	OwnerID     string `json:"owner_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// ─── Handlers ────────────────────────────────────────────────

// Create godoc: POST /api/v1/projects
func (h *Handler) Create(c *fiber.Ctx) error {
	var req createRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	if errs := validateStruct(req); errs != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"errors": errs})
	}

	p, err := h.uc.Create(c.Context(), req.OwnerID, req.Name, req.Description)
	if err != nil {
		return mapError(err)
	}
	return c.Status(fiber.StatusCreated).JSON(toResponse(p))
}

// GetByID godoc: GET /api/v1/projects/:id
func (h *Handler) GetByID(c *fiber.Ctx) error {
	p, err := h.uc.GetByID(c.Context(), c.Params("id"))
	if err != nil {
		return mapError(err)
	}
	return c.JSON(toResponse(p))
}

// ListByOwner godoc: GET /api/v1/projects/owner/:ownerID
func (h *Handler) ListByOwner(c *fiber.Ctx) error {
	projects, err := h.uc.ListByOwner(c.Context(), c.Params("ownerID"))
	if err != nil {
		return mapError(err)
	}
	resp := make([]projectResponse, 0, len(projects))
	for _, p := range projects {
		resp = append(resp, toResponse(p))
	}
	return c.JSON(resp)
}

// Update godoc: PUT /api/v1/projects/:id
func (h *Handler) Update(c *fiber.Ctx) error {
	var req updateRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	if errs := validateStruct(req); errs != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"errors": errs})
	}

	p, err := h.uc.Update(c.Context(), c.Params("id"), req.RequesterID, req.Name, req.Description, req.Status)
	if err != nil {
		return mapError(err)
	}
	return c.JSON(toResponse(p))
}

// Delete godoc: DELETE /api/v1/projects/:id
func (h *Handler) Delete(c *fiber.Ctx) error {
	// Requester ID comes from Authorization header (X-User-ID set by gateway)
	requesterID := strings.TrimSpace(c.Get("X-User-ID"))
	if requesterID == "" {
		return fiber.ErrUnauthorized
	}

	if err := h.uc.Delete(c.Context(), c.Params("id"), requesterID); err != nil {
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
	case "uuid":
		return "must be a valid UUID"
	case "min":
		return "value is too short"
	case "max":
		return "value is too long"
	case "oneof":
		return "invalid status value"
	default:
		return "invalid value"
	}
}

func toResponse(p *domain.Project) projectResponse {
	return projectResponse{
		ID:          p.ID,
		OwnerID:     p.OwnerID,
		Name:        p.Name,
		Description: p.Description,
		Status:      string(p.Status),
		CreatedAt:   p.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:   p.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}
}

func mapError(err error) error {
	switch {
	case errors.Is(err, apperrors.ErrNotFound):
		return fiber.NewError(fiber.StatusNotFound, "project not found")
	case errors.Is(err, apperrors.ErrForbidden):
		return fiber.NewError(fiber.StatusForbidden, "access denied")
	case errors.Is(err, apperrors.ErrUserInvalid):
		return fiber.NewError(fiber.StatusUnprocessableEntity, "owner user does not exist")
	default:
		return fiber.NewError(fiber.StatusInternalServerError, "internal server error")
	}
}
