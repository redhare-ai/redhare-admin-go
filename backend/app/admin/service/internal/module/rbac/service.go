package rbac

import (
	"context"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"google.golang.org/protobuf/types/known/emptypb"
	permissionV1 "redhare-admin/api/gen/go/permission/service/v1"
	resourceV1 "redhare-admin/api/gen/go/resource/service/v1"
)

// RoleService defines the interface requirements.
type RoleService interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*permissionV1.ListRoleResponse, error)
	Get(ctx context.Context, req *permissionV1.GetRoleRequest) (*permissionV1.Role, error)
	Create(ctx context.Context, req *permissionV1.CreateRoleRequest) (*emptypb.Empty, error)
	Update(ctx context.Context, req *permissionV1.UpdateRoleRequest) (*emptypb.Empty, error)
	Delete(ctx context.Context, req *permissionV1.DeleteRoleRequest) (*emptypb.Empty, error)
}

// MenuService defines the interface requirements.
type MenuService interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*resourceV1.ListMenuResponse, error)
	Get(ctx context.Context, req *resourceV1.GetMenuRequest) (*resourceV1.Menu, error)
	Create(ctx context.Context, req *resourceV1.CreateMenuRequest) (*emptypb.Empty, error)
	Update(ctx context.Context, req *resourceV1.UpdateMenuRequest) (*emptypb.Empty, error)
	Delete(ctx context.Context, req *resourceV1.DeleteMenuRequest) (*emptypb.Empty, error)
}

// PermissionService defines the interface requirements.
type PermissionService interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*permissionV1.ListPermissionResponse, error)
	Get(ctx context.Context, req *permissionV1.GetPermissionRequest) (*permissionV1.Permission, error)
	Create(ctx context.Context, req *permissionV1.CreatePermissionRequest) (*emptypb.Empty, error)
	Update(ctx context.Context, req *permissionV1.UpdatePermissionRequest) (*emptypb.Empty, error)
	Delete(ctx context.Context, req *permissionV1.DeletePermissionRequest) (*emptypb.Empty, error)
	SyncPermissions(ctx context.Context, req *emptypb.Empty) (*emptypb.Empty, error)
}

// PermissionGroupService defines the interface requirements.
type PermissionGroupService interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*permissionV1.ListPermissionGroupResponse, error)
	Get(ctx context.Context, req *permissionV1.GetPermissionGroupRequest) (*permissionV1.PermissionGroup, error)
	Create(ctx context.Context, req *permissionV1.CreatePermissionGroupRequest) (*emptypb.Empty, error)
	Update(ctx context.Context, req *permissionV1.UpdatePermissionGroupRequest) (*emptypb.Empty, error)
	Delete(ctx context.Context, req *permissionV1.DeletePermissionGroupRequest) (*emptypb.Empty, error)
}
