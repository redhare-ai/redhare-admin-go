package rbac

import (
	"strconv"

	permissionV1 "redhare-admin/api/gen/go/permission/service/v1"
	"redhare-admin/app/admin/service/internal/transport/httpx"

	"github.com/gin-gonic/gin"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (h *HTTPHandler) registerPermissionRoutes(api *gin.RouterGroup) {
	if h.permissionService == nil || api == nil {
		return
	}

	api.GET("/permissions", httpx.ProtoHandler(
		func() *paginationV1.PagingRequest { return &paginationV1.PagingRequest{} },
		h.permissionService.List,
	))
	api.POST("/permissions", httpx.ProtoHandler(
		func() *permissionV1.CreatePermissionRequest { return &permissionV1.CreatePermissionRequest{} },
		h.permissionService.Create,
	))
	api.PUT("/permissions/:id", httpx.ProtoHandler(
		func() *permissionV1.UpdatePermissionRequest { return &permissionV1.UpdatePermissionRequest{} },
		h.permissionService.Update,
		httpx.WithPathVars(),
	))
	api.POST("/permissions/sync:perms", httpx.ProtoHandler(
		func() *emptypb.Empty { return &emptypb.Empty{} },
		h.permissionService.SyncPermissions,
	))

	// GET and DELETE use oneof fields that BindProtoVars cannot set automatically,
	// so they require custom path parameter extraction.
	api.GET("/permissions/:id", func(c *gin.Context) {
		req := &permissionV1.GetPermissionRequest{}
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
			req.QueryBy = &permissionV1.GetPermissionRequest_Id{Id: uint32(id)}
		}
		resp, err := h.permissionService.Get(c.Request.Context(), req)
		if err != nil {
			httpx.WriteProtoError(c, err)
			return
		}
		httpx.WriteProtoResponse(c, 200, resp)
	})

	api.DELETE("/permissions/:id", func(c *gin.Context) {
		req := &permissionV1.DeletePermissionRequest{}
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
			req.DeleteBy = &permissionV1.DeletePermissionRequest_Id{Id: uint32(id)}
		}
		resp, err := h.permissionService.Delete(c.Request.Context(), req)
		if err != nil {
			httpx.WriteProtoError(c, err)
			return
		}
		httpx.WriteProtoResponse(c, 200, resp)
	})
}
