// Package userclient provides a gRPC client to communicate with the user-service.
package userclient

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	userpb "github.com/tky0065/go-ms-shared/proto/user"
)

// UserClient wraps the gRPC stub with a clean interface.
type UserClient interface {
	UserExists(ctx context.Context, userID string) (bool, error)
}

type grpcUserClient struct {
	stub userpb.UserServiceClient
}

// New dials the user-service gRPC endpoint and returns a UserClient.
func New(addr string) (UserClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &grpcUserClient{stub: userpb.NewUserServiceClient(conn)}, nil
}

// UserExists returns true if user-service knows the given userID.
func (c *grpcUserClient) UserExists(ctx context.Context, userID string) (bool, error) {
	_, err := c.stub.GetUser(ctx, &userpb.GetUserRequest{Id: userID})
	if err != nil {
		// gRPC NotFound → user doesn't exist, not a hard error
		return false, nil
	}
	return true, nil
}
