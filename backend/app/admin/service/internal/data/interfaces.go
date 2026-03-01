package data

// interfaces.go — Repository interfaces for dependency inversion.
// Services consume these interfaces instead of concrete repo structs.
// Naming: XxxRepository = interface (contract), XxxRepo = struct (implementation).

import (
	"context"

	"entgo.io/ent/dialect/sql"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"google.golang.org/protobuf/types/known/emptypb"

	auditV1 "redhare-admin/api/gen/go/audit/service/v1"
	authenticationV1 "redhare-admin/api/gen/go/authentication/service/v1"
	dictV1 "redhare-admin/api/gen/go/dict/service/v1"
	identityV1 "redhare-admin/api/gen/go/identity/service/v1"
	internalMessageV1 "redhare-admin/api/gen/go/internal_message/service/v1"
	permissionV1 "redhare-admin/api/gen/go/permission/service/v1"
	resourceV1 "redhare-admin/api/gen/go/resource/service/v1"
	storageV1 "redhare-admin/api/gen/go/storage/service/v1"
	taskV1 "redhare-admin/api/gen/go/task/service/v1"

	"redhare-admin/app/admin/service/internal/data/ent"
)

// ---------------------------------------------------------------------------
// Core domain repositories
// ---------------------------------------------------------------------------

// RoleRepository defines the role data access contract for services.
type RoleRepository interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*permissionV1.ListRoleResponse, error)
	Count(ctx context.Context, req *paginationV1.PagingRequest) (int, error)
	Get(ctx context.Context, req *permissionV1.GetRoleRequest) (*permissionV1.Role, error)
	Create(ctx context.Context, req *permissionV1.CreateRoleRequest) error
	Update(ctx context.Context, req *permissionV1.UpdateRoleRequest) error
	Delete(ctx context.Context, req *permissionV1.DeleteRoleRequest) error
	ListRoleCodesByRoleIds(ctx context.Context, roleIds []uint32) ([]string, error)
	ListRolesByRoleCodes(ctx context.Context, roleCodes []string) ([]*permissionV1.Role, error)
	ListRolesByRoleIds(ctx context.Context, roleIds []uint32) ([]*permissionV1.Role, error)
	ListPermissionIDsByRoleCodes(ctx context.Context, roleCodes []string) ([]uint32, error)
	GetRolePermissionApiIDs(ctx context.Context, roleID uint32) ([]uint32, error)
	ListPermissionIDsByRoleIDs(ctx context.Context, roleIDs []uint32) ([]uint32, error)
	GetRolesPermissionMenuIDs(ctx context.Context, roleIDs []uint32) ([]uint32, error)
	CreateTenantRoleFromTemplate(ctx context.Context, tx *ent.Tx, tenantID, operatorID uint32) (dto *permissionV1.Role, err error)
}

// TenantRepository defines the tenant data access contract for services.
type TenantRepository interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*identityV1.ListTenantResponse, error)
	Count(ctx context.Context, req *paginationV1.PagingRequest) (int, error)
	Get(ctx context.Context, req *identityV1.GetTenantRequest) (*identityV1.Tenant, error)
	Create(ctx context.Context, data *identityV1.Tenant) (tenant *identityV1.Tenant, err error)
	Update(ctx context.Context, req *identityV1.UpdateTenantRequest) error
	Delete(ctx context.Context, req *identityV1.DeleteTenantRequest) error
	ListTenantsByIds(ctx context.Context, ids []uint32) ([]*identityV1.Tenant, error)
	TenantExists(ctx context.Context, req *identityV1.TenantExistsRequest) (*identityV1.TenantExistsResponse, error)
	WithTx(ctx context.Context, fn func(tx *ent.Tx) error) error
	CreateWithTx(ctx context.Context, tx *ent.Tx, data *identityV1.Tenant) (*identityV1.Tenant, error)
	AssignTenantAdmin(ctx context.Context, tx *ent.Tx, tenantId uint32, userId uint32) error
}

// OrgUnitRepository defines the organization unit data access contract.
type OrgUnitRepository interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*identityV1.ListOrgUnitResponse, error)
	Count(ctx context.Context, req *paginationV1.PagingRequest) (int, error)
	Get(ctx context.Context, req *identityV1.GetOrgUnitRequest) (*identityV1.OrgUnit, error)
	Create(ctx context.Context, req *identityV1.CreateOrgUnitRequest) error
	Update(ctx context.Context, req *identityV1.UpdateOrgUnitRequest) error
	Delete(ctx context.Context, req *identityV1.DeleteOrgUnitRequest) error
	ListOrgUnitsByIds(ctx context.Context, ids []uint32) ([]*identityV1.OrgUnit, error)
}

// PositionRepository defines the position data access contract.
type PositionRepository interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*identityV1.ListPositionResponse, error)
	Count(ctx context.Context, req *paginationV1.PagingRequest) (int, error)
	Get(ctx context.Context, req *identityV1.GetPositionRequest) (*identityV1.Position, error)
	Create(ctx context.Context, req *identityV1.CreatePositionRequest) error
	Update(ctx context.Context, req *identityV1.UpdatePositionRequest) error
	Delete(ctx context.Context, req *identityV1.DeletePositionRequest) error
	ListPositionByIds(ctx context.Context, ids []uint32) ([]*identityV1.Position, error)
}

// MenuRepository defines the menu data access contract.
type MenuRepository interface {
	List(ctx context.Context, req *paginationV1.PagingRequest, treeTravel bool) (*resourceV1.ListMenuResponse, error)
	Count(ctx context.Context, whereCond []func(s *sql.Selector)) (int, error)
	Get(ctx context.Context, req *resourceV1.GetMenuRequest) (*resourceV1.Menu, error)
	Create(ctx context.Context, req *resourceV1.CreateMenuRequest) error
	Update(ctx context.Context, req *resourceV1.UpdateMenuRequest) error
	Delete(ctx context.Context, req *resourceV1.DeleteMenuRequest) error
}

// PermissionRepository defines the permission data access contract.
type PermissionRepository interface {
	List(ctx context.Context, req *paginationV1.PagingRequest, limitPermissionIDs []uint32) (*permissionV1.ListPermissionResponse, error)
	Count(ctx context.Context, req *paginationV1.PagingRequest) (*permissionV1.CountPermissionResponse, error)
	Get(ctx context.Context, req *permissionV1.GetPermissionRequest) (*permissionV1.Permission, error)
	Create(ctx context.Context, req *permissionV1.CreatePermissionRequest) error
	BatchCreate(ctx context.Context, permissions []*permissionV1.Permission) error
	Update(ctx context.Context, req *permissionV1.UpdatePermissionRequest) error
	Delete(ctx context.Context, req *permissionV1.DeletePermissionRequest) error
	Truncate(ctx context.Context) error
	CleanPermissionsByCodes(ctx context.Context, codes []string) error
	CleanApiPermissions(ctx context.Context) error
	CleanDataPermissions(ctx context.Context) error
	CleanMenuPermissions(ctx context.Context) error
	TruncateBizPermissions(ctx context.Context) error
	ListApiIDsByPermissionIDs(ctx context.Context, permissionIDs []uint32) ([]uint32, error)
	ListMenuIDsByPermissionIDs(ctx context.Context, permissionIDs []uint32) ([]uint32, error)
	GetPermissionCodesByIDs(ctx context.Context, ids []uint32) ([]string, error)
}

// PermissionGroupRepository defines the permission group data access contract.
type PermissionGroupRepository interface {
	List(ctx context.Context, req *paginationV1.PagingRequest, treeTravel bool) (*permissionV1.ListPermissionGroupResponse, error)
	Count(ctx context.Context, whereCond []func(s *sql.Selector)) (int, error)
	Get(ctx context.Context, req *permissionV1.GetPermissionGroupRequest) (*permissionV1.PermissionGroup, error)
	Create(ctx context.Context, req *permissionV1.CreatePermissionGroupRequest) (*permissionV1.PermissionGroup, error)
	BatchCreate(ctx context.Context, permissionGroups []*permissionV1.PermissionGroup) ([]*permissionV1.PermissionGroup, error)
	Update(ctx context.Context, req *permissionV1.UpdatePermissionGroupRequest) error
	UpdateParentIDs(ctx context.Context, parentIDs map[uint32]uint32) error
	Delete(ctx context.Context, req *permissionV1.DeletePermissionGroupRequest) error
	Truncate(ctx context.Context) error
	TruncateBizGroup(ctx context.Context) error
	ListByIDs(ctx context.Context, ids []uint32) ([]*permissionV1.PermissionGroup, error)
	IsExist(ctx context.Context, id uint32) (bool, error)
}

// ApiRepository defines the API resource data access contract.
type ApiRepository interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*resourceV1.ListApiResponse, error)
	Count(ctx context.Context, req *paginationV1.PagingRequest) (*resourceV1.CountApiResponse, error)
	Get(ctx context.Context, req *resourceV1.GetApiRequest) (*resourceV1.Api, error)
	GetApiByEndpoint(ctx context.Context, path, method string) (*resourceV1.Api, error)
	GetApiByIDs(ctx context.Context, ids []uint32) ([]*resourceV1.Api, error)
	Create(ctx context.Context, req *resourceV1.CreateApiRequest) error
	BatchCreate(ctx context.Context, apis []*resourceV1.Api) error
	Update(ctx context.Context, req *resourceV1.UpdateApiRequest) error
	Delete(ctx context.Context, req *resourceV1.DeleteApiRequest) error
	Truncate(ctx context.Context) error
}

// UserCredentialRepository defines the user credential data access contract.
type UserCredentialRepository interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*authenticationV1.ListUserCredentialResponse, error)
	Create(ctx context.Context, req *authenticationV1.CreateUserCredentialRequest) error
	CreateWithTx(ctx context.Context, tx *ent.Tx, data *authenticationV1.UserCredential) error
	Get(ctx context.Context, req *authenticationV1.GetUserCredentialRequest) (*authenticationV1.UserCredential, error)
	GetByIdentifier(ctx context.Context, req *authenticationV1.GetUserCredentialByIdentifierRequest) (*authenticationV1.UserCredential, error)
	VerifyCredential(ctx context.Context, req *authenticationV1.VerifyCredentialRequest) (*authenticationV1.VerifyCredentialResponse, error)
	ChangeCredential(ctx context.Context, req *authenticationV1.ChangeCredentialRequest) error
	ResetCredential(ctx context.Context, req *authenticationV1.ResetCredentialRequest) error
	Update(ctx context.Context, req *authenticationV1.UpdateUserCredentialRequest) error
	Delete(ctx context.Context, id uint32) error
}

// MembershipRepository defines the membership data access contract.
type MembershipRepository interface {
	AssignTenantMembershipWith(ctx context.Context, data *identityV1.Membership) error
	AssignTenantMembershipWithTx(ctx context.Context, tx *ent.Tx, data *identityV1.Membership) error
	GetMembershipByUserTenant(ctx context.Context, userID uint32) (*identityV1.Membership, error)
	GetUserActiveMemberships(ctx context.Context, userID uint32) ([]*identityV1.Membership, error)
	ListMembershipRoleIDs(ctx context.Context, userID uint32) ([]uint32, error)
	GetRoleIDsByMembership(ctx context.Context, membershipID uint32) ([]uint32, error)
	ListMembershipOrgUnitIDs(ctx context.Context, userID uint32) ([]uint32, error)
	ListMembershipPositionIDs(ctx context.Context, userID uint32) ([]uint32, error)
	ListMembershipRelationIDs(ctx context.Context, userID uint32) (roleIDs []uint32, positionIDs []uint32, orgUnitIDs []uint32, err error)
	ListUserIDsByOrgUnitIDs(ctx context.Context, orgUnitIDs []uint32, excludeExpired bool) ([]uint32, error)
	ListUserIDsByPositionIDs(ctx context.Context, positionIDs []uint32, excludeExpired bool) ([]uint32, error)
	ListUserIDsByRoleIDs(ctx context.Context, roleIDs []uint32, excludeExpired bool) ([]uint32, error)
	CleanRelationsByUserID(ctx context.Context, tx *ent.Tx, userID uint32) error
}

// ---------------------------------------------------------------------------
// Operational repositories
// ---------------------------------------------------------------------------

// TaskRepository defines the task data access contract.
type TaskRepository interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*taskV1.ListTaskResponse, error)
	Get(ctx context.Context, req *taskV1.GetTaskRequest) (*taskV1.Task, error)
	Create(ctx context.Context, req *taskV1.CreateTaskRequest) (*taskV1.Task, error)
	Update(ctx context.Context, req *taskV1.UpdateTaskRequest) (*taskV1.Task, error)
	Delete(ctx context.Context, req *taskV1.DeleteTaskRequest) error
}

// LoginPolicyRepository defines the login policy data access contract.
type LoginPolicyRepository interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*authenticationV1.ListLoginPolicyResponse, error)
	Get(ctx context.Context, req *authenticationV1.GetLoginPolicyRequest) (*authenticationV1.LoginPolicy, error)
	Create(ctx context.Context, req *authenticationV1.CreateLoginPolicyRequest) error
	Update(ctx context.Context, req *authenticationV1.UpdateLoginPolicyRequest) error
	Delete(ctx context.Context, req *authenticationV1.DeleteLoginPolicyRequest) error
}

// DictTypeRepository defines the dictionary type data access contract.
type DictTypeRepository interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*dictV1.ListDictTypeResponse, error)
	Get(ctx context.Context, req *dictV1.GetDictTypeRequest) (*dictV1.DictType, error)
	Create(ctx context.Context, req *dictV1.CreateDictTypeRequest) error
	Update(ctx context.Context, req *dictV1.UpdateDictTypeRequest) error
	Delete(ctx context.Context, id uint32) error
	BatchDelete(ctx context.Context, ids []uint32) error
}

// DictEntryRepository defines the dictionary entry data access contract.
type DictEntryRepository interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*dictV1.ListDictEntryResponse, error)
	Get(ctx context.Context, req *dictV1.GetDictEntryRequest) (*dictV1.DictEntry, error)
	Create(ctx context.Context, req *dictV1.CreateDictEntryRequest) error
	Update(ctx context.Context, req *dictV1.UpdateDictEntryRequest) error
	Delete(ctx context.Context, id uint32) error
	BatchDelete(ctx context.Context, ids []uint32) error
}

// LanguageRepository defines the language data access contract.
type LanguageRepository interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*dictV1.ListLanguageResponse, error)
	Get(ctx context.Context, req *dictV1.GetLanguageRequest) (*dictV1.Language, error)
	Count(ctx context.Context, whereCond []func(s *sql.Selector)) (int, error)
	ListLanguageByIds(ctx context.Context, ids []uint32) ([]*dictV1.Language, error)
	Create(ctx context.Context, req *dictV1.CreateLanguageRequest) error
	Update(ctx context.Context, req *dictV1.UpdateLanguageRequest) error
	Delete(ctx context.Context, req *dictV1.DeleteLanguageRequest) error
}

// FileRepository defines the file data access contract.
type FileRepository interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*storageV1.ListFileResponse, error)
	Get(ctx context.Context, req *storageV1.GetFileRequest) (*storageV1.File, error)
	Create(ctx context.Context, req *storageV1.CreateFileRequest) error
	Update(ctx context.Context, req *storageV1.UpdateFileRequest) error
	Delete(ctx context.Context, req *storageV1.DeleteFileRequest) error
}

// ---------------------------------------------------------------------------
// Audit log repositories
// ---------------------------------------------------------------------------

// LoginAuditLogRepository defines the login audit log data access contract.
type LoginAuditLogRepository interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*auditV1.ListLoginAuditLogResponse, error)
	Get(ctx context.Context, req *auditV1.GetLoginAuditLogRequest) (*auditV1.LoginAuditLog, error)
	Create(ctx context.Context, req *auditV1.CreateLoginAuditLogRequest) error
}

// OperationAuditLogRepository defines the operation audit log data access contract.
type OperationAuditLogRepository interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*auditV1.ListOperationAuditLogResponse, error)
	Get(ctx context.Context, req *auditV1.GetOperationAuditLogRequest) (*auditV1.OperationAuditLog, error)
	Create(ctx context.Context, req *auditV1.CreateOperationAuditLogRequest) error
}

// DataAccessAuditLogRepository defines the data access audit log data access contract.
type DataAccessAuditLogRepository interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*auditV1.ListDataAccessAuditLogResponse, error)
	Get(ctx context.Context, req *auditV1.GetDataAccessAuditLogRequest) (*auditV1.DataAccessAuditLog, error)
	Create(ctx context.Context, req *auditV1.CreateDataAccessAuditLogRequest) error
}

// ApiAuditLogRepository defines the API audit log data access contract.
type ApiAuditLogRepository interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*auditV1.ListApiAuditLogResponse, error)
	Get(ctx context.Context, req *auditV1.GetApiAuditLogRequest) (*auditV1.ApiAuditLog, error)
	Create(ctx context.Context, req *auditV1.CreateApiAuditLogRequest) error
}

// PermissionAuditLogRepository defines the permission audit log data access contract.
type PermissionAuditLogRepository interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*auditV1.ListPermissionAuditLogResponse, error)
	Get(ctx context.Context, req *auditV1.GetPermissionAuditLogRequest) (*auditV1.PermissionAuditLog, error)
	Create(ctx context.Context, req *auditV1.CreatePermissionAuditLogRequest) error
}

// PolicyEvaluationLogRepository defines the policy evaluation log data access contract.
type PolicyEvaluationLogRepository interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*permissionV1.ListPolicyEvaluationLogResponse, error)
	Get(ctx context.Context, req *permissionV1.GetPolicyEvaluationLogRequest) (*permissionV1.PolicyEvaluationLog, error)
	Create(ctx context.Context, req *permissionV1.CreatePolicyEvaluationLogRequest) error
}

// ---------------------------------------------------------------------------
// Internal message repositories
// ---------------------------------------------------------------------------

// InternalMessageRepository defines the internal message data access contract.
type InternalMessageRepository interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*internalMessageV1.ListInternalMessageResponse, error)
	Get(ctx context.Context, req *internalMessageV1.GetInternalMessageRequest) (*internalMessageV1.InternalMessage, error)
	Create(ctx context.Context, req *internalMessageV1.CreateInternalMessageRequest) (*internalMessageV1.InternalMessage, error)
	Update(ctx context.Context, req *internalMessageV1.UpdateInternalMessageRequest) error
	Delete(ctx context.Context, id uint32) error
}

// InternalMessageCategoryRepository defines the internal message category data access contract.
type InternalMessageCategoryRepository interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*internalMessageV1.ListInternalMessageCategoryResponse, error)
	Get(ctx context.Context, req *internalMessageV1.GetInternalMessageCategoryRequest) (*internalMessageV1.InternalMessageCategory, error)
	ListCategoriesByIds(ctx context.Context, ids []uint32) ([]*internalMessageV1.InternalMessageCategory, error)
	Create(ctx context.Context, req *internalMessageV1.CreateInternalMessageCategoryRequest) error
	Update(ctx context.Context, req *internalMessageV1.UpdateInternalMessageCategoryRequest) error
	Delete(ctx context.Context, req *internalMessageV1.DeleteInternalMessageCategoryRequest) error
}

// InternalMessageRecipientRepository defines the internal message recipient data access contract.
type InternalMessageRecipientRepository interface {
	List(ctx context.Context, req *paginationV1.PagingRequest) (*internalMessageV1.ListUserInboxResponse, error)
	Get(ctx context.Context, req *internalMessageV1.GetInternalMessageRecipientRequest) (*internalMessageV1.InternalMessageRecipient, error)
	Create(ctx context.Context, req *internalMessageV1.InternalMessageRecipient) (*internalMessageV1.InternalMessageRecipient, error)
	Update(ctx context.Context, req *internalMessageV1.UpdateInternalMessageRecipientRequest) error
	Delete(ctx context.Context, id uint32) error
	DeleteNotificationFromInbox(ctx context.Context, req *internalMessageV1.DeleteNotificationFromInboxRequest) error
	MarkNotificationAsRead(ctx context.Context, req *internalMessageV1.MarkNotificationAsReadRequest) error
	MarkNotificationsStatus(ctx context.Context, req *internalMessageV1.MarkNotificationsStatusRequest) error
	RevokeMessage(ctx context.Context, req *internalMessageV1.RevokeMessageRequest) error
}

// Ensure unused imports are referenced.
var (
	_ *emptypb.Empty = nil
)
