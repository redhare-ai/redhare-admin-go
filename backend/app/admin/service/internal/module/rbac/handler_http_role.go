package rbac

import (
	permissionV1 "redhare-admin/api/gen/go/permission/service/v1"
	"redhare-admin/app/admin/service/internal/transport/httpx"

	"github.com/gin-gonic/gin"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
)

func (h *HTTPHandler) registerRoleRoutes(api *gin.RouterGroup) {
	if h.roleService == nil || api == nil {
		return
	}

	api.GET("/roles", httpx.ProtoHandler(
		func() *paginationV1.PagingRequest { return &paginationV1.PagingRequest{} },
		h.roleService.List,
	))
	api.GET("/roles/:id", httpx.ProtoHandler(
		func() *permissionV1.GetRoleRequest { return &permissionV1.GetRoleRequest{} },
		h.roleService.Get,
		httpx.WithPathVars(),
	))
	api.POST("/roles", httpx.ProtoHandler(
		func() *permissionV1.CreateRoleRequest { return &permissionV1.CreateRoleRequest{} },
		h.roleService.Create,
	))
	api.PUT("/roles/:id", httpx.ProtoHandler(
		func() *permissionV1.UpdateRoleRequest { return &permissionV1.UpdateRoleRequest{} },
		h.roleService.Update,
		httpx.WithPathVars(),
	))
	api.DELETE("/roles/:id", httpx.ProtoHandler(
		func() *permissionV1.DeleteRoleRequest { return &permissionV1.DeleteRoleRequest{} },
		h.roleService.Delete,
		httpx.WithPathVars(),
	))
}
