package service

import (
	"context"

	log "redhare-admin/pkg/applog"
	"redhare-admin/pkg/bootstrap"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"google.golang.org/protobuf/types/known/emptypb"

	"redhare-admin/app/admin/service/internal/data"

	authenticationV1 "redhare-admin/api/gen/go/authentication/service/v1"
)

// UserCredentialService defines the data structure.
type UserCredentialService struct {
	authenticationV1.UnimplementedUserCredentialServiceServer

	log *log.Helper

	userCredentialsRepo data.UserCredentialRepository
}

// NewUserCredentialService creates a new instance.
func NewUserCredentialService(
	ctx *bootstrap.Context,
	userCredentialRepo data.UserCredentialRepository,
) *UserCredentialService {
	return &UserCredentialService{
		log:                 ctx.NewLoggerHelper("user-credential/service/admin-service"),
		userCredentialsRepo: userCredentialRepo,
	}
}

// List implements the List method.
func (s *UserCredentialService) List(ctx context.Context, req *paginationV1.PagingRequest) (*authenticationV1.ListUserCredentialResponse, error) {
	return s.userCredentialsRepo.List(ctx, req)
}

// Get implements the Get method.
func (s *UserCredentialService) Get(ctx context.Context, req *authenticationV1.GetUserCredentialRequest) (*authenticationV1.UserCredential, error) {
	return s.userCredentialsRepo.Get(ctx, req)
}

// GetByIdentifier implements the GetByIdentifier method.
func (s *UserCredentialService) GetByIdentifier(ctx context.Context, req *authenticationV1.GetUserCredentialByIdentifierRequest) (*authenticationV1.UserCredential, error) {
	return s.userCredentialsRepo.GetByIdentifier(ctx, req)
}

// Create implements the Create method.
func (s *UserCredentialService) Create(ctx context.Context, req *authenticationV1.CreateUserCredentialRequest) (*emptypb.Empty, error) {
	if err := s.userCredentialsRepo.Create(ctx, req); err != nil {
		// s.log.Info(err)
		// UserCredentialService defines the data structure.

		// NewUserCredentialService creates a new instance.

		// List implements the List method.

		// Get implements the Get method.

		// GetByIdentifier implements the GetByIdentifier method.

		// Create implements the Create method.

		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// Update implements the Update method.
func (s *UserCredentialService) Update(ctx context.Context, req *authenticationV1.UpdateUserCredentialRequest) (*emptypb.Empty, error) {
	if err := s.userCredentialsRepo.Update(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// Delete implements the Delete method.
func (s *UserCredentialService) Delete(ctx context.Context, req *authenticationV1.DeleteUserCredentialRequest) (*emptypb.Empty, error) {
	if err := s.userCredentialsRepo.Delete(ctx, req.GetId()); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// VerifyCredential implements the VerifyCredential method.
func (s *UserCredentialService) VerifyCredential(ctx context.Context, req *authenticationV1.VerifyCredentialRequest) (*authenticationV1.VerifyCredentialResponse, error) {
	return s.userCredentialsRepo.VerifyCredential(ctx, req)
}

// ChangeCredential implements the ChangeCredential method.
func (s *UserCredentialService) ChangeCredential(ctx context.Context, req *authenticationV1.ChangeCredentialRequest) (*emptypb.Empty, error) {
	err := s.userCredentialsRepo.ChangeCredential(ctx, req)
	return &emptypb.Empty{}, err
}

// ResetCredential implements the ResetCredential method.
func (s *UserCredentialService) ResetCredential(ctx context.Context, req *authenticationV1.ResetCredentialRequest) (*emptypb.Empty, error) {
	err := s.userCredentialsRepo.ResetCredential(ctx, req)
	return &emptypb.Empty{}, err
}
