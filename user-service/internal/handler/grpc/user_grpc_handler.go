package grpc

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	apperrors "github.com/tky0065/go-ms-user-service/internal/errors"
	"github.com/tky0065/go-ms-user-service/internal/usecase"
	userpb "github.com/tky0065/go-ms-shared/proto/user"
)

// UserGRPCServer implements the gRPC UserService.
type UserGRPCServer struct {
	userpb.UnimplementedUserServiceServer
	uc usecase.UserUseCase
}

// New creates a new gRPC server handler.
func New(uc usecase.UserUseCase) *UserGRPCServer {
	return &UserGRPCServer{uc: uc}
}

// GetUser returns a user by ID over gRPC.
func (s *UserGRPCServer) GetUser(ctx context.Context, req *userpb.GetUserRequest) (*userpb.UserResponse, error) {
	user, err := s.uc.GetByID(ctx, req.GetId())
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		return nil, status.Error(codes.Internal, "internal error")
	}

	return &userpb.UserResponse{
		Id:    user.ID,
		Email: user.Email,
		Name:  user.Name,
	}, nil
}
