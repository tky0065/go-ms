package http

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v2"
	apperrors "github.com/tky0065/go-ms-user-service/internal/errors"
	"github.com/tky0065/go-ms-user-service/internal/token"
	"github.com/tky0065/go-ms-user-service/internal/usecase"
)

// Handler handles HTTP requests for the user-service.
type Handler struct {
	uc       usecase.UserUseCase
	tokenMgr *token.Manager
}

// New creates a new HTTP handler.
func New(uc usecase.UserUseCase, tokenMgr *token.Manager) *Handler {
	return &Handler{uc: uc, tokenMgr: tokenMgr}
}

// RegisterRoutes mounts all routes on the provided Fiber app.
func (h *Handler) RegisterRoutes(app *fiber.App) {
	v1 := app.Group("/api/v1")

	auth := v1.Group("/auth")
	auth.Post("/register", h.Register)
	auth.Post("/login", h.Login)

	users := v1.Group("/users", h.jwtMiddleware)
	users.Get("/:id", h.GetUser)
	users.Put("/:id", h.UpdateProfile)
}

// ─── Request / Response DTOs ──────────────────────────────────

type registerRequest struct {
	Email    string `json:"email"    validate:"required,email"`
	Name     string `json:"name"     validate:"required,min=2,max=100"`
	Password string `json:"password" validate:"required,min=8"`
}

type loginRequest struct {
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type updateProfileRequest struct {
	Name string `json:"name" validate:"required,min=2,max=100"`
}

type userResponse struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}

type authResponse struct {
	AccessToken string       `json:"access_token"`
	User        userResponse `json:"user"`
}

// ─── Handlers ─────────────────────────────────────────────────

// Register godoc: POST /api/v1/auth/register
func (h *Handler) Register(c *fiber.Ctx) error {
	var req registerRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	if errs := validate(req); errs != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"errors": errs})
	}

	user, accessToken, err := h.uc.Register(c.Context(), req.Email, req.Name, req.Password)
	if err != nil {
		return mapError(err)
	}

	return c.Status(fiber.StatusCreated).JSON(authResponse{
		AccessToken: accessToken,
		User:        toUserResponse(user),
	})
}

// Login godoc: POST /api/v1/auth/login
func (h *Handler) Login(c *fiber.Ctx) error {
	var req loginRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	if errs := validate(req); errs != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"errors": errs})
	}

	user, accessToken, err := h.uc.Login(c.Context(), req.Email, req.Password)
	if err != nil {
		return mapError(err)
	}

	return c.JSON(authResponse{
		AccessToken: accessToken,
		User:        toUserResponse(user),
	})
}

// GetUser godoc: GET /api/v1/users/:id
func (h *Handler) GetUser(c *fiber.Ctx) error {
	user, err := h.uc.GetByID(c.Context(), c.Params("id"))
	if err != nil {
		return mapError(err)
	}
	return c.JSON(toUserResponse(user))
}

// UpdateProfile godoc: PUT /api/v1/users/:id
func (h *Handler) UpdateProfile(c *fiber.Ctx) error {
	var req updateProfileRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	if errs := validate(req); errs != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"errors": errs})
	}

	user, err := h.uc.UpdateProfile(c.Context(), c.Params("id"), req.Name)
	if err != nil {
		return mapError(err)
	}
	return c.JSON(toUserResponse(user))
}

// ─── JWT middleware ────────────────────────────────────────────

func (h *Handler) jwtMiddleware(c *fiber.Ctx) error {
	authHeader := c.Get("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		return fiber.ErrUnauthorized
	}
	_, err := h.tokenMgr.Parse(strings.TrimPrefix(authHeader, "Bearer "))
	if err != nil {
		return fiber.ErrUnauthorized
	}
	return c.Next()
}

// ─── Helpers ──────────────────────────────────────────────────

func mapError(err error) error {
	switch {
	case errors.Is(err, apperrors.ErrNotFound):
		return fiber.NewError(fiber.StatusNotFound, "user not found")
	case errors.Is(err, apperrors.ErrEmailTaken):
		return fiber.NewError(fiber.StatusConflict, "email already taken")
	case errors.Is(err, apperrors.ErrInvalidCreds):
		return fiber.NewError(fiber.StatusUnauthorized, "invalid credentials")
	default:
		return fiber.NewError(fiber.StatusInternalServerError, "internal server error")
	}
}
