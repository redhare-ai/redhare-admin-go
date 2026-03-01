package business

import (
	"context"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"google.golang.org/protobuf/types/known/emptypb"
	identityV1 "redhare-admin/api/gen/go/identity/service/v1"
	"redhare-admin/app/admin/service/internal/data"
	resourceV1 "redhare-admin/api/gen/go/resource/service/v1"
)

// APIService defines the interface requirements.
type APIService interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*resourceV1.ListApiResponse, error)
	Get(ctx context.Context, req *resourceV1.GetApiRequest) (*resourceV1.Api, error)
	Create(ctx context.Context, req *resourceV1.CreateApiRequest) (*emptypb.Empty, error)
	Update(ctx context.Context, req *resourceV1.UpdateApiRequest) (*emptypb.Empty, error)
	Delete(ctx context.Context, req *resourceV1.DeleteApiRequest) (*emptypb.Empty, error)
	SyncApis(ctx context.Context, req *emptypb.Empty) (*emptypb.Empty, error)
	GetWalkRouteData(ctx context.Context, req *emptypb.Empty) (*resourceV1.ListApiResponse, error)
}

// OrgUnitService defines the interface requirements.
type OrgUnitService interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*identityV1.ListOrgUnitResponse, error)
	Get(ctx context.Context, req *identityV1.GetOrgUnitRequest) (*identityV1.OrgUnit, error)
	Create(ctx context.Context, req *identityV1.CreateOrgUnitRequest) (*emptypb.Empty, error)
	Update(ctx context.Context, req *identityV1.UpdateOrgUnitRequest) (*emptypb.Empty, error)
	Delete(ctx context.Context, req *identityV1.DeleteOrgUnitRequest) (*emptypb.Empty, error)
}

// PositionService defines the interface requirements.
type PositionService interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*identityV1.ListPositionResponse, error)
	Get(ctx context.Context, req *identityV1.GetPositionRequest) (*identityV1.Position, error)
	Create(ctx context.Context, req *identityV1.CreatePositionRequest) (*emptypb.Empty, error)
	Update(ctx context.Context, req *identityV1.UpdatePositionRequest) (*emptypb.Empty, error)
	Delete(ctx context.Context, req *identityV1.DeletePositionRequest) (*emptypb.Empty, error)
}

// TenantService defines the interface requirements.
type TenantService interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*identityV1.ListTenantResponse, error)
	Get(ctx context.Context, req *identityV1.GetTenantRequest) (*identityV1.Tenant, error)
	Create(ctx context.Context, req *identityV1.CreateTenantRequest) (*emptypb.Empty, error)
	Update(ctx context.Context, req *identityV1.UpdateTenantRequest) (*emptypb.Empty, error)
	Delete(ctx context.Context, req *identityV1.DeleteTenantRequest) (*emptypb.Empty, error)
	CreateTenantWithAdminUser(ctx context.Context, req *identityV1.CreateTenantWithAdminUserRequest) (*emptypb.Empty, error)
	TenantExists(ctx context.Context, req *identityV1.TenantExistsRequest) (*identityV1.TenantExistsResponse, error)
	ListDatabaseMappings(ctx context.Context) ([]*data.TenantDBMapping, error)
	GetDatabaseMapping(ctx context.Context, tenantID uint32) (*data.TenantDBMapping, error)
	UpsertDatabaseMapping(ctx context.Context, tenantID uint32, dsn string) error
	DeleteDatabaseMapping(ctx context.Context, tenantID uint32) error
	ReloadDatabaseMappings(ctx context.Context) error
}
