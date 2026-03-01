package httptransport

import (
	"redhare-admin/app/admin/service/internal/data/ent"
	"redhare-admin/app/admin/service/internal/service"

	entCrud "github.com/tx7do/go-crud/entgo"
)

// AuditDeps holds only the services required by the audit middleware.
// Keeping this separate gives the middleware a narrow, explicit contract.
type AuditDeps struct {
	ApiAuditLogService        *service.ApiAuditLogService
	DataAccessAuditLogService *service.DataAccessAuditLogService
	OperationAuditLogService  *service.OperationAuditLogService
	PermissionAuditLogService *service.PermissionAuditLogService
	LoginAuditLogService      *service.LoginAuditLogService
	UserService               *service.UserService // used by login audit enrichment
}

// RouteDeps holds the services consumed directly by route handlers.
type RouteDeps struct {
	AuthenticationService           *service.AuthenticationService
	LoginPolicyService              *service.LoginPolicyService
	UserProfileService              *service.UserProfileService
	PortalService                   *service.AdminPortalService
	TaskService                     *service.TaskService
	UEditorService                  *service.UEditorService
	UserService                     *service.UserService
	RoleService                     *service.RoleService
	MenuService                     *service.MenuService
	ApiService                      *service.ApiService
	OrgUnitService                  *service.OrgUnitService
	PositionService                 *service.PositionService
	TenantService                   *service.TenantService
	DictTypeService                 *service.DictTypeService
	DictEntryService                *service.DictEntryService
	LanguageService                 *service.LanguageService
	FileService                     *service.FileService
	FileTransferService             *service.FileTransferService
	PermissionService               *service.PermissionService
	PermissionGroupService          *service.PermissionGroupService
	PermissionAuditLogService       *service.PermissionAuditLogService
	PolicyEvaluationLogService      *service.PolicyEvaluationLogService
	LoginAuditLogService            *service.LoginAuditLogService
	ApiAuditLogService              *service.ApiAuditLogService
	OperationAuditLogService        *service.OperationAuditLogService
	DataAccessAuditLogService       *service.DataAccessAuditLogService
	InternalMessageService          *service.InternalMessageService
	InternalMessageCategoryService  *service.InternalMessageCategoryService
	InternalMessageRecipientService *service.InternalMessageRecipientService
}

// ServerDeps aggregates all HTTP transport dependencies. Wire builds this
// once; the server then passes focused slices to each subsystem.
type ServerDeps struct {
	EntClient *entCrud.EntClient[*ent.Client]
	Audit     *AuditDeps
	Routes    *RouteDeps
}

// NewServerDeps is the Wire provider that aggregates HTTP dependencies.
func NewServerDeps(
	entClient *entCrud.EntClient[*ent.Client],
	authenticationService *service.AuthenticationService,
	loginPolicyService *service.LoginPolicyService,
	userProfileService *service.UserProfileService,
	portalService *service.AdminPortalService,
	taskService *service.TaskService,
	uEditorService *service.UEditorService,
	userService *service.UserService,
	roleService *service.RoleService,
	menuService *service.MenuService,
	apiService *service.ApiService,
	orgUnitService *service.OrgUnitService,
	positionService *service.PositionService,
	tenantService *service.TenantService,
	dictTypeService *service.DictTypeService,
	dictEntryService *service.DictEntryService,
	languageService *service.LanguageService,
	fileService *service.FileService,
	fileTransferService *service.FileTransferService,
	permissionService *service.PermissionService,
	permissionGroupService *service.PermissionGroupService,
	permissionAuditLogService *service.PermissionAuditLogService,
	policyEvaluationLogService *service.PolicyEvaluationLogService,
	loginAuditLogService *service.LoginAuditLogService,
	apiAuditLogService *service.ApiAuditLogService,
	operationAuditLogService *service.OperationAuditLogService,
	dataAccessAuditLogService *service.DataAccessAuditLogService,
	internalMessageService *service.InternalMessageService,
	internalMessageCategoryService *service.InternalMessageCategoryService,
	internalMessageRecipientService *service.InternalMessageRecipientService,
) *ServerDeps {
	return &ServerDeps{
		EntClient: entClient,
		Audit: &AuditDeps{
			ApiAuditLogService:        apiAuditLogService,
			DataAccessAuditLogService: dataAccessAuditLogService,
			OperationAuditLogService:  operationAuditLogService,
			PermissionAuditLogService: permissionAuditLogService,
			LoginAuditLogService:      loginAuditLogService,
			UserService:               userService,
		},
		Routes: &RouteDeps{
			AuthenticationService:           authenticationService,
			LoginPolicyService:              loginPolicyService,
			UserProfileService:              userProfileService,
			PortalService:                   portalService,
			TaskService:                     taskService,
			UEditorService:                  uEditorService,
			UserService:                     userService,
			RoleService:                     roleService,
			MenuService:                     menuService,
			ApiService:                      apiService,
			OrgUnitService:                  orgUnitService,
			PositionService:                 positionService,
			TenantService:                   tenantService,
			DictTypeService:                 dictTypeService,
			DictEntryService:                dictEntryService,
			LanguageService:                 languageService,
			FileService:                     fileService,
			FileTransferService:             fileTransferService,
			PermissionService:               permissionService,
			PermissionGroupService:          permissionGroupService,
			PermissionAuditLogService:       permissionAuditLogService,
			PolicyEvaluationLogService:      policyEvaluationLogService,
			LoginAuditLogService:            loginAuditLogService,
			ApiAuditLogService:              apiAuditLogService,
			OperationAuditLogService:        operationAuditLogService,
			DataAccessAuditLogService:       dataAccessAuditLogService,
			InternalMessageService:          internalMessageService,
			InternalMessageCategoryService:  internalMessageCategoryService,
			InternalMessageRecipientService: internalMessageRecipientService,
		},
	}
}
