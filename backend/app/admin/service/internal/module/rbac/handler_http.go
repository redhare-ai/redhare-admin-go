package rbac

import "github.com/gin-gonic/gin"

// HTTPHandler handles RBAC HTTP routes.
type HTTPHandler struct {
	roleService            RoleService
	menuService            MenuService
	permissionService      PermissionService
	permissionGroupService PermissionGroupService
}

// NewHTTPHandler creates a new instance.
func NewHTTPHandler(
	roleSvc RoleService,
	menuSvc MenuService,
	permissionSvc PermissionService,
	permissionGroupSvc PermissionGroupService,
) *HTTPHandler {
	return &HTTPHandler{
		roleService:            roleSvc,
		menuService:            menuSvc,
		permissionService:      permissionSvc,
		permissionGroupService: permissionGroupSvc,
	}
}

// RegisterRoutes implements the RegisterRoutes method.
func (h *HTTPHandler) RegisterRoutes(api *gin.RouterGroup) {
	if h == nil || api == nil {
		return
	}

	h.registerRoleRoutes(api)
	h.registerMenuRoutes(api)
	h.registerPermissionRoutes(api)
	h.registerPermissionGroupRoutes(api)
}
