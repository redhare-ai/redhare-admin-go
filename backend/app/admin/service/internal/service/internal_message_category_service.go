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
	internalMessageV1 "redhare-admin/api/gen/go/internal_message/service/v1"

	"redhare-admin/pkg/middleware/auth"
)

// InternalMessageCategoryService defines the data structure.
type InternalMessageCategoryService struct {
	log *log.Helper

	repo data.InternalMessageCategoryRepository
}

// NewInternalMessageCategoryService creates a new instance.
func NewInternalMessageCategoryService(ctx *bootstrap.Context, repo data.InternalMessageCategoryRepository) *InternalMessageCategoryService {
	return &InternalMessageCategoryService{
		log:  ctx.NewLoggerHelper("internal-message-category/service/admin-service"),
		repo: repo,
	}
}

// List implements the List method.
func (s *InternalMessageCategoryService) List(ctx context.Context, req *paginationV1.PagingRequest) (*internalMessageV1.ListInternalMessageCategoryResponse, error) {
	return s.repo.List(ctx, req)
}

// Get implements the Get method.
func (s *InternalMessageCategoryService) Get(ctx context.Context, req *internalMessageV1.GetInternalMessageCategoryRequest) (*internalMessageV1.InternalMessageCategory, error) {
	return s.repo.Get(ctx, req)
}

// Create implements the Create method.
func (s *InternalMessageCategoryService) Create(ctx context.Context, req *internalMessageV1.CreateInternalMessageCategoryRequest) (*emptypb.Empty, error) {
	if req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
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
func (s *InternalMessageCategoryService) Update(ctx context.Context, req *internalMessageV1.UpdateInternalMessageCategoryRequest) (*emptypb.Empty, error) {
	if req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// Get operator information
	// InternalMessageCategoryService defines the data structure.

	// NewInternalMessageCategoryService creates a new instance.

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
func (s *InternalMessageCategoryService) Delete(ctx context.Context, req *internalMessageV1.DeleteInternalMessageCategoryRequest) (*emptypb.Empty, error) {
	if err := s.repo.Delete(ctx, req); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
