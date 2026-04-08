package http

import (
	"github.com/go-playground/validator/v10"
	"github.com/tky0065/go-ms-user-service/internal/domain"
)

var v = validator.New()

type fieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func validate(s any) []fieldError {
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
	case "email":
		return "invalid email address"
	case "min":
		return "value is too short"
	case "max":
		return "value is too long"
	default:
		return "invalid value"
	}
}

func toUserResponse(u *domain.User) userResponse {
	return userResponse{
		ID:        u.ID,
		Email:     u.Email,
		Name:      u.Name,
		CreatedAt: u.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
}
