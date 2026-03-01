package service

import (
	"context"
	"strings"

	log "redhare-admin/pkg/applog"
	"redhare-admin/pkg/bootstrap"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/aggregator"
	"github.com/tx7do/go-utils/stringcase"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"redhare-admin/app/admin/service/internal/data"
	"redhare-admin/app/admin/service/internal/data/ent"

	adminV1 "redhare-admin/api/gen/go/admin/service/v1"
	authenticationV1 "redhare-admin/api/gen/go/authentication/service/v1"
	identityV1 "redhare-admin/api/gen/go/identity/service/v1"

	"redhare-admin/pkg/authorizer"
	"redhare-admin/pkg/constants"
	"redhare-admin/pkg/middleware/auth"
)

// TenantService defines the data structure.
type TenantService struct {
	log *log.Helper

	tenantRepo          data.TenantRepository
	userRepo            data.UserRepo
	userCredentialsRepo data.UserCredentialRepository
	roleRepo            data.RoleRepository

	authorizer *authorizer.Authorizer
}

var tenantUpdatableFieldPaths = map[string]struct{}{
	"name":              {},
	"code":              {},
	"domain":            {},
	"logo_url":          {},
	"industry":          {},
	"type":              {},
	"remark":            {},
	"admin_user_id":     {},
	"subscription_at":   {},
	"unsubscribe_at":    {},
	"expired_at":        {},
	"subscription_plan": {},
	"status":            {},
	"audit_status":      {},
	"updated_by":        {},
}

func sanitizeTenantUpdateMask(mask *fieldmaskpb.FieldMask) {
	if mask == nil || len(mask.Paths) == 0 {
		return
	}

	cleaned := make([]string, 0, len(mask.Paths))
	seen := make(map[string]struct{}, len(mask.Paths))
	for _, path := range mask.Paths {
		path = stringcase.ToSnakeCase(path)
		if path == "id_" || path == "_id" {
			path = "id"
		}

		if _, ok := tenantUpdatableFieldPaths[path]; !ok {
			continue
		}
		if _, exists := seen[path]; exists {
			continue
		}

		seen[path] = struct{}{}
		cleaned = append(cleaned, path)
	}
	mask.Paths = cleaned
}

// NewTenantService creates a new instance.
func NewTenantService(
	ctx *bootstrap.Context,
	tenantRepo data.TenantRepository,
	userRepo data.UserRepo,
	userCredentialsRepo data.UserCredentialRepository,
	roleRepo data.RoleRepository,
	authorizer *authorizer.Authorizer,
) *TenantService {
	return &TenantService{
		log:                 ctx.NewLoggerHelper("tenant/service/admin-service"),
		tenantRepo:          tenantRepo,
		userRepo:            userRepo,
		userCredentialsRepo: userCredentialsRepo,
		roleRepo:            roleRepo,
		authorizer:          authorizer,
	}
}

func (s *TenantService) extractRelationIDs(
	tenants []*identityV1.Tenant,
	userSet aggregator.ResourceMap[uint32, *identityV1.User],
) {
	for _, t := range tenants {
		if t.GetAdminUserId() > 0 {
			userSet[t.GetAdminUserId()] = nil
		}
	}
}

func (s *TenantService) fetchRelationInfo(
	ctx context.Context,
	userSet aggregator.ResourceMap[uint32, *identityV1.User],
) error {
	if len(userSet) > 0 {
		userIds := make([]uint32, 0, len(userSet))
		for id := range userSet {
			userIds = append(userIds, id)
		}

		users, err := s.userRepo.ListUsersByIds(ctx, userIds)
		if err != nil {
			s.log.Errorf("query users err: %v", err)
			return err
		}

		for _, u := range users {
			userSet[u.GetId()] = u
		}
	}

	return nil
}

func (s *TenantService) bindRelations(
	tenants []*identityV1.Tenant,
	userSet aggregator.ResourceMap[uint32, *identityV1.User],
) {
	aggregator.Populate(
		tenants,
		userSet,
		func(ou *identityV1.Tenant) uint32 { return ou.GetAdminUserId() },
		func(ou *identityV1.Tenant, r *identityV1.User) {
			ou.AdminUserName = r.Username
		},
	)
}

func (s *TenantService) enrichRelations(ctx context.Context, tenants []*identityV1.Tenant) error {
	var userSet = make(aggregator.ResourceMap[uint32, *identityV1.User])
	s.extractRelationIDs(tenants, userSet)
	if err := s.fetchRelationInfo(ctx, userSet); err != nil {
		return err
	}
	s.bindRelations(tenants, userSet)
	return nil
}

// List implements the List method.
func (s *TenantService) List(ctx context.Context, req *paginationV1.PagingRequest) (*identityV1.ListTenantResponse, error) {
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	if !isPlatformAdminPayload(operator) {
		tenantID := operator.GetTenantId()
		if tenantID == 0 {
			return &identityV1.ListTenantResponse{
				Items: []*identityV1.Tenant{},
				Total: 0,
			}, nil
		}

		item, getErr := s.tenantRepo.Get(ctx, &identityV1.GetTenantRequest{
			QueryBy: &identityV1.GetTenantRequest_Id{Id: tenantID},
		})
		if getErr != nil {
			return nil, getErr
		}
		_ = s.enrichRelations(ctx, []*identityV1.Tenant{item})
		return &identityV1.ListTenantResponse{
			Items: []*identityV1.Tenant{item},
			Total: 1,
		}, nil
	}

	resp, err := s.tenantRepo.List(ctx, req)
	if err != nil {
		return nil, err
	}

	_ = s.enrichRelations(ctx, resp.Items)

	return resp, nil
}

// Count implements the Count method.
func (s *TenantService) Count(ctx context.Context, req *paginationV1.PagingRequest) (*identityV1.CountTenantResponse, error) {
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	if !isPlatformAdminPayload(operator) {
		if operator.GetTenantId() == 0 {
			return &identityV1.CountTenantResponse{
				Count: 0,
			}, nil
		}
		return &identityV1.CountTenantResponse{
			Count: 1,
		}, nil
	}

	count, err := s.tenantRepo.Count(ctx, req)
	if err != nil {
		return nil, err
	}

	return &identityV1.CountTenantResponse{
		Count: uint64(count),
	}, nil
}

// Get implements the Get method.
func (s *TenantService) Get(ctx context.Context, req *identityV1.GetTenantRequest) (*identityV1.Tenant, error) {
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	if !isPlatformAdminPayload(operator) {
		tenantID := operator.GetTenantId()
		if tenantID == 0 {
			return nil, adminV1.ErrorForbidden("tenant context is required")
		}
		req = &identityV1.GetTenantRequest{
			QueryBy: &identityV1.GetTenantRequest_Id{Id: tenantID},
		}
	}

	resp, err := s.tenantRepo.Get(ctx, req)
	if err != nil {
		return nil, err
	}

	fakeItems := []*identityV1.Tenant{resp}
	_ = s.enrichRelations(ctx, fakeItems)

	return resp, nil
}

// Create implements the Create method.
func (s *TenantService) Create(ctx context.Context, req *identityV1.CreateTenantRequest) (*emptypb.Empty, error) {
	if req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// Get operator information
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	if !isPlatformAdminPayload(operator) {
		return nil, adminV1.ErrorForbidden("platform admin is required")
	}

	req.Data.CreatedBy = trans.Ptr(operator.UserId)

	if _, err = s.tenantRepo.Create(ctx, req.Data); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// Update implements the Update method.
func (s *TenantService) Update(ctx context.Context, req *identityV1.UpdateTenantRequest) (*emptypb.Empty, error) {
	if req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// Get operator information
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	if !isPlatformAdminPayload(operator) {
		if operator.GetTenantId() == 0 || req.GetId() != operator.GetTenantId() {
			return nil, adminV1.ErrorForbidden("cannot update other tenant")
		}
	}

	req.Data.UpdatedBy = trans.Ptr(operator.UserId)
	if req.UpdateMask != nil {
		req.UpdateMask.Paths = append(req.UpdateMask.Paths, "updated_by")
		sanitizeTenantUpdateMask(req.UpdateMask)
	}

	if err = s.tenantRepo.Update(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// Delete implements the Delete method.
func (s *TenantService) Delete(ctx context.Context, req *identityV1.DeleteTenantRequest) (*emptypb.Empty, error) {
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	if !isPlatformAdminPayload(operator) {
		return nil, adminV1.ErrorForbidden("platform admin is required")
	}

	if err := s.tenantRepo.Delete(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// TenantExists implements the TenantExists method.
func (s *TenantService) TenantExists(ctx context.Context, req *identityV1.TenantExistsRequest) (*identityV1.TenantExistsResponse, error) {
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	if !isPlatformAdminPayload(operator) {
		return nil, adminV1.ErrorForbidden("platform admin is required")
	}

	return s.tenantRepo.TenantExists(ctx, req)
}

// ListDatabaseMappings returns control-plane tenant DB override mappings.
func (s *TenantService) ListDatabaseMappings(ctx context.Context) ([]*data.TenantDBMapping, error) {
	if _, err := requirePlatformAdmin(ctx); err != nil {
		return nil, err
	}
	return data.ListTenantDBMappings(ctx)
}

// GetDatabaseMapping returns a single tenant DB override mapping by tenant id.
func (s *TenantService) GetDatabaseMapping(ctx context.Context, tenantID uint32) (*data.TenantDBMapping, error) {
	if _, err := requirePlatformAdmin(ctx); err != nil {
		return nil, err
	}
	if tenantID == 0 {
		return nil, adminV1.ErrorBadRequest("invalid tenant id")
	}
	return data.GetTenantDBMapping(ctx, tenantID)
}

// UpsertDatabaseMapping creates or updates tenant DB override mapping.
func (s *TenantService) UpsertDatabaseMapping(ctx context.Context, tenantID uint32, dsn string) error {
	operator, err := requirePlatformAdmin(ctx)
	if err != nil {
		return err
	}
	if tenantID == 0 {
		return adminV1.ErrorBadRequest("invalid tenant id")
	}
	if strings.TrimSpace(dsn) == "" {
		return adminV1.ErrorBadRequest("dsn is required")
	}

	if _, err := s.tenantRepo.Get(ctx, &identityV1.GetTenantRequest{
		QueryBy: &identityV1.GetTenantRequest_Id{Id: tenantID},
	}); err != nil {
		return err
	}

	return data.UpsertTenantDBMapping(ctx, tenantID, dsn, uint32(operator.GetUserId()))
}

// DeleteDatabaseMapping removes tenant DB override mapping.
func (s *TenantService) DeleteDatabaseMapping(ctx context.Context, tenantID uint32) error {
	if _, err := requirePlatformAdmin(ctx); err != nil {
		return err
	}
	if tenantID == 0 {
		return adminV1.ErrorBadRequest("invalid tenant id")
	}
	return data.DeleteTenantDBMapping(ctx, tenantID)
}

// ReloadDatabaseMappings reloads mappings from control-plane table into in-memory resolver cache.
func (s *TenantService) ReloadDatabaseMappings(ctx context.Context) error {
	if _, err := requirePlatformAdmin(ctx); err != nil {
		return err
	}
	return data.ReloadTenantDBMappings(ctx)
}

func requirePlatformAdmin(ctx context.Context) (*authenticationV1.UserTokenPayload, error) {
	payload, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	if isPlatformAdminPayload(payload) {
		return payload, nil
	}
	return nil, adminV1.ErrorForbidden("platform admin is required")
}

func isPlatformAdminPayload(payload *authenticationV1.UserTokenPayload) bool {
	if payload == nil {
		return false
	}
	if payload.GetIsPlatformAdmin() {
		return true
	}
	for _, code := range payload.GetRoles() {
		if code == constants.PlatformAdminRoleCode || code == "super_admin" || code == "sys:platform_admin" {
			return true
		}
	}
	return false
}

// CreateTenantWithAdminUser creates a tenant, its core role, and an initializing administrator user in a single atomic database transaction.
func (s *TenantService) CreateTenantWithAdminUser(ctx context.Context, req *identityV1.CreateTenantWithAdminUserRequest) (*emptypb.Empty, error) {
	// NOTE(redhare-ai): WHY: Bootstrapping a tenant requires multiple dependent inserts
	// (Tenant -> Role Template Copy -> Admin User -> User Credential -> Tenant-User Association).
	// We run these operations under a single `WithTx` transaction so that if any step
	// fails (e.g. invalid credential format), the entire tenant creation is rolled back
	// and no orphaned records are left in the database.
	if req.Tenant == nil || req.User == nil {
		s.log.Error("invalid parameter: tenant or user is nil", req)
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// Get operator information
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	if !isPlatformAdminPayload(operator) {
		return nil, adminV1.ErrorForbidden("platform admin is required")
	}

	req.Tenant.CreatedBy = trans.Ptr(operator.UserId)
	req.User.CreatedBy = trans.Ptr(operator.UserId)

	// Check if tenant code or admin username already exists
	tenantExistsResp, err := s.tenantRepo.TenantExists(ctx, &identityV1.TenantExistsRequest{
		Code: req.GetTenant().GetCode(),
		Name: req.GetTenant().GetName(),
	})
	if err != nil {
		s.log.Errorf("check tenant code exists err: %v", err)
		return nil, err
	}
	if tenantExistsResp.GetExist() {
		return nil, adminV1.ErrorBadRequest("tenant already exists")
	}

	// Check if admin user exists
	userExistsResp, err := s.userRepo.UserExists(ctx, &identityV1.UserExistsRequest{
		QueryBy: &identityV1.UserExistsRequest_Username{Username: req.GetUser().GetUsername()},
	})
	if err != nil {
		s.log.Errorf("check admin user exists err: %v", err)
		return nil, err
	}
	if userExistsResp.GetExist() {
		return nil, adminV1.ErrorBadRequest("admin username already exists")
	}

	err = s.tenantRepo.WithTx(ctx, func(tx *ent.Tx) error {
		// Create tenant
		tenant, createTenantErr := s.tenantRepo.CreateWithTx(ctx, tx, req.Tenant)
		if createTenantErr != nil {
			s.log.Errorf("create tenant err: %v", createTenantErr)
			return createTenantErr
		}

		req.User.TenantId = tenant.Id

		// copy tenant manager role to tenant
		role, createRoleErr := s.roleRepo.CreateTenantRoleFromTemplate(ctx, tx, tenant.GetId(), operator.GetUserId())
		if createRoleErr != nil {
			s.log.Errorf("copy tenant admin role template to tenant err: %v", createRoleErr)
			return createRoleErr
		}

		// Create tenant admin user
		req.User.RoleId = role.Id
		adminUser, createUserErr := s.userRepo.CreateWithTx(ctx, tx, req.User)
		if createUserErr != nil {
			s.log.Errorf("create tenant admin user err: %v", createUserErr)
			return createUserErr
		}

		// Create user credential
		if createCredErr := s.userCredentialsRepo.CreateWithTx(ctx, tx, &authenticationV1.UserCredential{
			UserId:         adminUser.Id,
			TenantId:       tenant.Id,
			IdentityType:   authenticationV1.UserCredential_USERNAME.Enum(),
			Identifier:     adminUser.Username,
			CredentialType: authenticationV1.UserCredential_PASSWORD_HASH.Enum(),
			Credential:     trans.Ptr(req.GetPassword()),
			IsPrimary:      trans.Ptr(true),
			Status:         authenticationV1.UserCredential_ENABLED.Enum(),
		}); createCredErr != nil {
			s.log.Errorf("create tenant admin user credential err: %v", createCredErr)
			return createCredErr
		}

		// assign admin user id to tenant
		if assignAdminErr := s.tenantRepo.AssignTenantAdmin(ctx, tx, *tenant.Id, *adminUser.Id); assignAdminErr != nil {
			s.log.Errorf("assign admin user id to tenant err: %v", assignAdminErr)
			return assignAdminErr
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	_ = s.authorizer.ResetPolicies(ctx)

	return &emptypb.Empty{}, nil
}
