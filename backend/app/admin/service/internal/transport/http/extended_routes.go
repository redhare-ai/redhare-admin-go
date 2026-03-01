package httptransport

import (
	"github.com/gin-gonic/gin"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"

	auditV1 "redhare-admin/api/gen/go/audit/service/v1"
	authenticationV1 "redhare-admin/api/gen/go/authentication/service/v1"
	internalMessageV1 "redhare-admin/api/gen/go/internal_message/service/v1"
	permissionV1 "redhare-admin/api/gen/go/permission/service/v1"
	storageV1 "redhare-admin/api/gen/go/storage/service/v1"
	"redhare-admin/app/admin/service/internal/service"
	"redhare-admin/app/admin/service/internal/transport/httpx"
)

func registerNativeExtendedRoutes(
	engine *gin.Engine,
	loginPolicyService *service.LoginPolicyService,
	permissionAuditLogService *service.PermissionAuditLogService,
	policyEvaluationLogService *service.PolicyEvaluationLogService,
	loginAuditLogService *service.LoginAuditLogService,
	apiAuditLogService *service.ApiAuditLogService,
	operationAuditLogService *service.OperationAuditLogService,
	dataAccessAuditLogService *service.DataAccessAuditLogService,
	uEditorService *service.UEditorService,
	internalMessageService *service.InternalMessageService,
	internalMessageCategoryService *service.InternalMessageCategoryService,
	internalMessageRecipientService *service.InternalMessageRecipientService,
	middlewares ...gin.HandlerFunc,
) {
	if engine == nil || len(middlewares) == 0 {
		return
	}

	api := engine.Group("/admin/v1")
	api.Use(middlewares...)

	registerNativeLoginPolicyRoutes(api, loginPolicyService)
	registerNativeAuditLogRoutes(
		api,
		permissionAuditLogService,
		policyEvaluationLogService,
		loginAuditLogService,
		apiAuditLogService,
		operationAuditLogService,
		dataAccessAuditLogService,
	)
	registerNativeUEditorRoutes(api, uEditorService)
	registerNativeInternalMessageRoutes(
		api,
		internalMessageService,
		internalMessageCategoryService,
		internalMessageRecipientService,
	)
}

func registerNativeLoginPolicyRoutes(api *gin.RouterGroup, svc *service.LoginPolicyService) {
	if api == nil || svc == nil {
		return
	}

	api.GET("/login-policies", httpx.ProtoHandler(
		func() *paginationV1.PagingRequest { return &paginationV1.PagingRequest{} },
		svc.List,
	))
	api.GET("/login-policies/:id", httpx.ProtoHandler(
		func() *authenticationV1.GetLoginPolicyRequest { return &authenticationV1.GetLoginPolicyRequest{} },
		svc.Get,
		httpx.WithPathVars(),
	))
	api.POST("/login-policies", httpx.ProtoHandler(
		func() *authenticationV1.CreateLoginPolicyRequest { return &authenticationV1.CreateLoginPolicyRequest{} },
		svc.Create,
	))
	api.PUT("/login-policies/:id", httpx.ProtoHandler(
		func() *authenticationV1.UpdateLoginPolicyRequest { return &authenticationV1.UpdateLoginPolicyRequest{} },
		svc.Update,
		httpx.WithPathVars(),
	))
	api.DELETE("/login-policies/:id", httpx.ProtoHandler(
		func() *authenticationV1.DeleteLoginPolicyRequest { return &authenticationV1.DeleteLoginPolicyRequest{} },
		svc.Delete,
		httpx.WithPathVars(),
	))
}

func registerNativeAuditLogRoutes(
	api *gin.RouterGroup,
	permissionAuditLogService *service.PermissionAuditLogService,
	policyEvaluationLogService *service.PolicyEvaluationLogService,
	loginAuditLogService *service.LoginAuditLogService,
	apiAuditLogService *service.ApiAuditLogService,
	operationAuditLogService *service.OperationAuditLogService,
	dataAccessAuditLogService *service.DataAccessAuditLogService,
) {
	if api == nil {
		return
	}

	if permissionAuditLogService != nil {
		api.GET("/permission-audit-logs", httpx.ProtoHandler(
			func() *paginationV1.PagingRequest { return &paginationV1.PagingRequest{} },
			permissionAuditLogService.List,
		))
		api.GET("/permission-audit-logs/:id", httpx.ProtoHandler(
			func() *auditV1.GetPermissionAuditLogRequest { return &auditV1.GetPermissionAuditLogRequest{} },
			permissionAuditLogService.Get,
			httpx.WithPathVars(),
		))
	}

	if policyEvaluationLogService != nil {
		api.GET("/policy-evaluation-logs", httpx.ProtoHandler(
			func() *paginationV1.PagingRequest { return &paginationV1.PagingRequest{} },
			policyEvaluationLogService.List,
		))
		api.GET("/policy-evaluation-logs/:id", httpx.ProtoHandler(
			func() *permissionV1.GetPolicyEvaluationLogRequest {
				return &permissionV1.GetPolicyEvaluationLogRequest{}
			},
			policyEvaluationLogService.Get,
			httpx.WithPathVars(),
		))
	}

	if loginAuditLogService != nil {
		api.GET("/login-audit-logs", httpx.ProtoHandler(
			func() *paginationV1.PagingRequest { return &paginationV1.PagingRequest{} },
			loginAuditLogService.List,
		))
		api.GET("/login-audit-logs/:id", httpx.ProtoHandler(
			func() *auditV1.GetLoginAuditLogRequest { return &auditV1.GetLoginAuditLogRequest{} },
			loginAuditLogService.Get,
			httpx.WithPathVars(),
		))
	}

	if apiAuditLogService != nil {
		api.GET("/api-audit-logs", httpx.ProtoHandler(
			func() *paginationV1.PagingRequest { return &paginationV1.PagingRequest{} },
			apiAuditLogService.List,
		))
		api.GET("/api-audit-logs/:id", httpx.ProtoHandler(
			func() *auditV1.GetApiAuditLogRequest { return &auditV1.GetApiAuditLogRequest{} },
			apiAuditLogService.Get,
			httpx.WithPathVars(),
		))
	}

	if operationAuditLogService != nil {
		api.GET("/operation-audit-logs", httpx.ProtoHandler(
			func() *paginationV1.PagingRequest { return &paginationV1.PagingRequest{} },
			operationAuditLogService.List,
		))
		api.GET("/operation-audit-logs/:id", httpx.ProtoHandler(
			func() *auditV1.GetOperationAuditLogRequest { return &auditV1.GetOperationAuditLogRequest{} },
			operationAuditLogService.Get,
			httpx.WithPathVars(),
		))
	}

	if dataAccessAuditLogService != nil {
		api.GET("/data-access-audit-logs", httpx.ProtoHandler(
			func() *paginationV1.PagingRequest { return &paginationV1.PagingRequest{} },
			dataAccessAuditLogService.List,
		))
		api.GET("/data-access-audit-logs/:id", httpx.ProtoHandler(
			func() *auditV1.GetDataAccessAuditLogRequest { return &auditV1.GetDataAccessAuditLogRequest{} },
			dataAccessAuditLogService.Get,
			httpx.WithPathVars(),
		))
	}
}

func registerNativeUEditorRoutes(api *gin.RouterGroup, svc *service.UEditorService) {
	if api == nil || svc == nil {
		return
	}

	api.GET("/ueditor", httpx.ProtoHandler(
		func() *storageV1.UEditorRequest { return &storageV1.UEditorRequest{} },
		svc.UEditorAPI,
	))
}

func registerNativeInternalMessageRoutes(
	api *gin.RouterGroup,
	messageService *service.InternalMessageService,
	categoryService *service.InternalMessageCategoryService,
	recipientService *service.InternalMessageRecipientService,
) {
	if api == nil {
		return
	}

	if messageService != nil {
		api.GET("/internal-message/messages", httpx.ProtoHandler(
			func() *paginationV1.PagingRequest { return &paginationV1.PagingRequest{} },
			messageService.ListMessage,
		))
		api.GET("/internal-message/messages/:id", httpx.ProtoHandler(
			func() *internalMessageV1.GetInternalMessageRequest {
				return &internalMessageV1.GetInternalMessageRequest{}
			},
			messageService.GetMessage,
			httpx.WithPathVars(),
		))
		api.PUT("/internal-message/messages/:id", httpx.ProtoHandler(
			func() *internalMessageV1.UpdateInternalMessageRequest {
				return &internalMessageV1.UpdateInternalMessageRequest{}
			},
			messageService.UpdateMessage,
			httpx.WithPathVars(),
		))
		api.DELETE("/internal-message/messages/:id", httpx.ProtoHandler(
			func() *internalMessageV1.DeleteInternalMessageRequest {
				return &internalMessageV1.DeleteInternalMessageRequest{}
			},
			messageService.DeleteMessage,
			httpx.WithPathVars(),
		))
		api.POST("/internal-message/send", httpx.ProtoHandler(
			func() *internalMessageV1.SendMessageRequest { return &internalMessageV1.SendMessageRequest{} },
			messageService.SendMessage,
		))
		api.POST("/internal-message/revoke", httpx.ProtoHandler(
			func() *internalMessageV1.RevokeMessageRequest { return &internalMessageV1.RevokeMessageRequest{} },
			messageService.RevokeMessage,
		))
	}

	if categoryService != nil {
		api.GET("/internal-message/categories", httpx.ProtoHandler(
			func() *paginationV1.PagingRequest { return &paginationV1.PagingRequest{} },
			categoryService.List,
		))
		api.GET("/internal-message/categories/:id", httpx.ProtoHandler(
			func() *internalMessageV1.GetInternalMessageCategoryRequest {
				return &internalMessageV1.GetInternalMessageCategoryRequest{}
			},
			categoryService.Get,
			httpx.WithPathVars(),
		))
		api.POST("/internal-message/categories", httpx.ProtoHandler(
			func() *internalMessageV1.CreateInternalMessageCategoryRequest {
				return &internalMessageV1.CreateInternalMessageCategoryRequest{}
			},
			categoryService.Create,
		))
		api.PUT("/internal-message/categories/:id", httpx.ProtoHandler(
			func() *internalMessageV1.UpdateInternalMessageCategoryRequest {
				return &internalMessageV1.UpdateInternalMessageCategoryRequest{}
			},
			categoryService.Update,
			httpx.WithPathVars(),
		))
		api.DELETE("/internal-message/categories/:id", httpx.ProtoHandler(
			func() *internalMessageV1.DeleteInternalMessageCategoryRequest {
				return &internalMessageV1.DeleteInternalMessageCategoryRequest{}
			},
			categoryService.Delete,
			httpx.WithPathVars(),
		))
	}

	if recipientService != nil {
		api.GET("/internal-message/inbox", httpx.ProtoHandler(
			func() *paginationV1.PagingRequest { return &paginationV1.PagingRequest{} },
			recipientService.ListUserInbox,
		))
		api.POST("/internal-message/inbox/delete", httpx.ProtoHandler(
			func() *internalMessageV1.DeleteNotificationFromInboxRequest {
				return &internalMessageV1.DeleteNotificationFromInboxRequest{}
			},
			recipientService.DeleteNotificationFromInbox,
		))
		api.POST("/internal-message/read", httpx.ProtoHandler(
			func() *internalMessageV1.MarkNotificationAsReadRequest {
				return &internalMessageV1.MarkNotificationAsReadRequest{}
			},
			recipientService.MarkNotificationAsRead,
		))
	}
}
