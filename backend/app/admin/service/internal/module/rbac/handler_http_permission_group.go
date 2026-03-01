package rbac

import (
	"strconv"

	permissionV1 "redhare-admin/api/gen/go/permission/service/v1"
	"redhare-admin/app/admin/service/internal/transport/httpx"

	"github.com/gin-gonic/gin"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
)

func (h *HTTPHandler) registerPermissionGroupRoutes(api *gin.RouterGroup) {
	if h.permissionGroupService == nil || api == nil {
		return
	}

	api.GET("/permission-groups", httpx.ProtoHandler(
		func() *paginationV1.PagingRequest { return &paginationV1.PagingRequest{} },
		h.permissionGroupService.List,
	))
	api.POST("/permission-groups", httpx.ProtoHandler(
		func() *permissionV1.CreatePermissionGroupRequest { return &permissionV1.CreatePermissionGroupRequest{} },
		h.permissionGroupService.Create,
	))
	api.PUT("/permission-groups/:id", httpx.ProtoHandler(
		func() *permissionV1.UpdatePermissionGroupRequest { return &permissionV1.UpdatePermissionGroupRequest{} },
		h.permissionGroupService.Update,
		httpx.WithPathVars(),
	))
	api.DELETE("/permission-groups/:id", httpx.ProtoHandler(
		func() *permissionV1.DeletePermissionGroupRequest { return &permissionV1.DeletePermissionGroupRequest{} },
		h.permissionGroupService.Delete,
		httpx.WithPathVars(),
	))

	// GET uses oneof field that BindProtoVars cannot set automatically.
	api.GET("/permission-groups/:id", func(c *gin.Context) {
		req := &permissionV1.GetPermissionGroupRequest{}
		if err := httpx.BindProtoRequest(c, req); err != nil {
			httpx.WriteProtoError(c, err)
			return
		}
		if idStr := c.Param("id"); idStr != "" {
			id, err := strconv.ParseUint(idStr, 10, 32)
			if err != nil {
				httpx.WriteProtoError(c, permissionV1.ErrorBadRequest("invalid id"))
				return
			}
			req.QueryBy = &permissionV1.GetPermissionGroupRequest_Id{Id: uint32(id)}
		}
		resp, err := h.permissionGroupService.Get(c.Request.Context(), req)
		if err != nil {
			httpx.WriteProtoError(c, err)
			return
		}
		httpx.WriteProtoResponse(c, 200, resp)
	})
}
