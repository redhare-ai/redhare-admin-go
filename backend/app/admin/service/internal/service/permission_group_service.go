package service

import (
	"context"

	log "redhare-admin/pkg/applog"
	"redhare-admin/pkg/bootstrap"

	"entgo.io/ent/dialect/sql"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"

	"redhare-admin/app/admin/service/internal/data"

	adminV1 "redhare-admin/api/gen/go/admin/service/v1"
	permissionV1 "redhare-admin/api/gen/go/permission/service/v1"

	"redhare-admin/pkg/constants"
	appViewer "redhare-admin/pkg/entgo/viewer"
	"redhare-admin/pkg/middleware/auth"
)

// PermissionGroupService defines the data structure.
type PermissionGroupService struct {
	log *log.Helper

	permissionGroupRepo data.PermissionGroupRepository
	permissionRepo      data.PermissionRepository
}

// NewPermissionGroupService creates a new instance.
func NewPermissionGroupService(
	ctx *bootstrap.Context,
	permissionGroupRepo data.PermissionGroupRepository,
	permissionRepo data.PermissionRepository,
) *PermissionGroupService {
	svc := &PermissionGroupService{
		log:                 ctx.NewLoggerHelper("permission-group/service/admin-service"),
		permissionGroupRepo: permissionGroupRepo,
		permissionRepo:      permissionRepo,
	}

	svc.init()

	return svc
}

func (s *PermissionGroupService) init() {
	ctx := appViewer.NewSystemViewerContext(context.Background())
	if count, _ := s.permissionGroupRepo.Count(ctx, []func(s *sql.Selector){}); count == 0 {
		_ = s.createDefaultPermissionGroups(ctx)
	}
}

// List implements the List method.
func (s *PermissionGroupService) List(ctx context.Context, req *paginationV1.PagingRequest) (*permissionV1.ListPermissionGroupResponse, error) {
	return s.permissionGroupRepo.List(ctx, req, true)
}

// Get implements the Get method.
func (s *PermissionGroupService) Get(ctx context.Context, req *permissionV1.GetPermissionGroupRequest) (*permissionV1.PermissionGroup, error) {
	return s.permissionGroupRepo.Get(ctx, req)
}

// Create implements the Create method.
func (s *PermissionGroupService) Create(ctx context.Context, req *permissionV1.CreatePermissionGroupRequest) (*emptypb.Empty, error) {
	if req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// Get operator information
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.Data.CreatedBy = trans.Ptr(operator.UserId)

	if _, err = s.permissionGroupRepo.Create(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// Update implements the Update method.
func (s *PermissionGroupService) Update(ctx context.Context, req *permissionV1.UpdatePermissionGroupRequest) (*emptypb.Empty, error) {
	if req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// Get operator information
	// PermissionGroupService defines the data structure.

	// NewPermissionGroupService creates a new instance.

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

	if err = s.permissionGroupRepo.Update(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// Delete implements the Delete method.
func (s *PermissionGroupService) Delete(ctx context.Context, req *permissionV1.DeletePermissionGroupRequest) (*emptypb.Empty, error) {
	var err error

	if err = s.permissionGroupRepo.Delete(ctx, req); err != nil {
		return nil, err
	}

	if err = s.permissionRepo.Delete(ctx, &permissionV1.DeletePermissionRequest{
		DeleteBy: &permissionV1.DeletePermissionRequest_GroupId{GroupId: req.GetId()},
	}); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *PermissionGroupService) createDefaultPermissionGroups(ctx context.Context) error {
	var err error
	for _, d := range constants.DefaultPermissionGroups {
		if _, err = s.permissionGroupRepo.Create(ctx, &permissionV1.CreatePermissionGroupRequest{
			Data: d,
		}); err != nil {
			s.log.Errorf("create default permission group error: %v", err)
			return err
		}
	}

	return nil
}
