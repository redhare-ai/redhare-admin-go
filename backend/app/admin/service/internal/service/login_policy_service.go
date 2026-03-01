package service

import (
	"context"

	log "redhare-admin/pkg/applog"
	"redhare-admin/pkg/bootstrap"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"

	"redhare-admin/app/admin/service/internal/data"

	adminV1 "redhare-admin/api/gen/go/admin/service/v1"
	authenticationV1 "redhare-admin/api/gen/go/authentication/service/v1"

	"redhare-admin/pkg/middleware/auth"
)

// LoginPolicyService defines the data structure.
type LoginPolicyService struct {
	log *log.Helper

	repo data.LoginPolicyRepository
}

// NewLoginPolicyService creates a new instance.
func NewLoginPolicyService(ctx *bootstrap.Context, repo data.LoginPolicyRepository) *LoginPolicyService {
	return &LoginPolicyService{
		log:  ctx.NewLoggerHelper("login-policy/service/admin-service"),
		repo: repo,
	}
}

// List implements the List method.
func (s *LoginPolicyService) List(ctx context.Context, req *paginationV1.PagingRequest) (*authenticationV1.ListLoginPolicyResponse, error) {
	return s.repo.List(ctx, req)
}

// Get implements the Get method.
func (s *LoginPolicyService) Get(ctx context.Context, req *authenticationV1.GetLoginPolicyRequest) (*authenticationV1.LoginPolicy, error) {
	return s.repo.Get(ctx, req)
}

// Create implements the Create method.
func (s *LoginPolicyService) Create(ctx context.Context, req *authenticationV1.CreateLoginPolicyRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid request")
	}

	// Get operator information
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.Data.CreatedBy = trans.Ptr(operator.UserId)

	if err = s.repo.Create(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// Update implements the Update method.
func (s *LoginPolicyService) Update(ctx context.Context, req *authenticationV1.UpdateLoginPolicyRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid request")
	}

	// Get operator information
	// LoginPolicyService defines the data structure.

	// NewLoginPolicyService creates a new instance.

	// List implements the List method.

	// Get implements the Get method.

	// Create implements the Create method.

	// Update implements the Update method.

	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.Data.UpdatedBy = trans.Ptr(operator.UserId)
	if req.UpdateMask != nil {
		req.UpdateMask.Paths = append(req.UpdateMask.Paths, "updated_by")
	}

	if err = s.repo.Update(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// Delete implements the Delete method.
func (s *LoginPolicyService) Delete(ctx context.Context, req *authenticationV1.DeleteLoginPolicyRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, adminV1.ErrorBadRequest("invalid request")
	}

	if err := s.repo.Delete(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
