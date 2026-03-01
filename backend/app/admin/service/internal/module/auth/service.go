package auth

import (
	"context"

	"google.golang.org/protobuf/types/known/emptypb"
	authenticationV1 "redhare-admin/api/gen/go/authentication/service/v1"
)

// Service defines auth use-cases required by HTTP handlers.
type Service interface {
	Login(ctx context.Context, req *authenticationV1.LoginRequest) (*authenticationV1.LoginResponse, error)
	RefreshToken(ctx context.Context, req *authenticationV1.LoginRequest) (*authenticationV1.LoginResponse, error)
	Logout(ctx context.Context, req *emptypb.Empty) (*emptypb.Empty, error)
}
