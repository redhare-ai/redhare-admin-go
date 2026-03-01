package business

import (
	"net/http"
	"strconv"
	"strings"

	identityV1 "redhare-admin/api/gen/go/identity/service/v1"
	"redhare-admin/app/admin/service/internal/transport/httpx"

	"github.com/gin-gonic/gin"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
)

func (h *HTTPHandler) registerTenantRoutes(api *gin.RouterGroup) {
	if h.tenantService == nil || api == nil {
		return
	}

	api.GET("/tenants", httpx.ProtoHandler(
		func() *paginationV1.PagingRequest { return &paginationV1.PagingRequest{} },
		h.tenantService.List,
	))
	api.GET("/tenants/:id", httpx.ProtoHandler(
		func() *identityV1.GetTenantRequest { return &identityV1.GetTenantRequest{} },
		h.tenantService.Get,
		httpx.WithPathVars(),
	))
	api.POST("/tenants", httpx.ProtoHandler(
		func() *identityV1.CreateTenantRequest { return &identityV1.CreateTenantRequest{} },
		h.tenantService.Create,
	))
	api.PUT("/tenants/:id", httpx.ProtoHandler(
		func() *identityV1.UpdateTenantRequest { return &identityV1.UpdateTenantRequest{} },
		h.tenantService.Update,
		httpx.WithPathVars(),
	))
	api.DELETE("/tenants/:id", httpx.ProtoHandler(
		func() *identityV1.DeleteTenantRequest { return &identityV1.DeleteTenantRequest{} },
		h.tenantService.Delete,
		httpx.WithPathVars(),
	))
	api.POST("/tenants:with-admin", httpx.ProtoHandler(
		func() *identityV1.CreateTenantWithAdminUserRequest {
			return &identityV1.CreateTenantWithAdminUserRequest{}
		},
		h.tenantService.CreateTenantWithAdminUser,
	))
	api.GET("/tenants:exists", httpx.ProtoHandler(
		func() *identityV1.TenantExistsRequest { return &identityV1.TenantExistsRequest{} },
		h.tenantService.TenantExists,
	))

	api.GET("/tenants/databases", h.listTenantDatabases)
	api.GET("/tenants/:id/database", h.getTenantDatabase)
	api.PUT("/tenants/:id/database", h.upsertTenantDatabase)
	api.DELETE("/tenants/:id/database", h.deleteTenantDatabase)
	api.POST("/tenants/databases:reload", h.reloadTenantDatabases)
}

type upsertTenantDatabaseRequest struct {
	DSN string `json:"dsn"`
}

func parseTenantIDFromPath(c *gin.Context) (uint32, error) {
	idStr := strings.TrimSpace(c.Param("id"))
	id64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil || id64 == 0 {
		return 0, identityV1.ErrorBadRequest("invalid tenant id")
	}
	return uint32(id64), nil
}

func (h *HTTPHandler) listTenantDatabases(c *gin.Context) {
	items, err := h.tenantService.ListDatabaseMappings(c.Request.Context())
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": len(items),
	})
}

func (h *HTTPHandler) getTenantDatabase(c *gin.Context) {
	tenantID, err := parseTenantIDFromPath(c)
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	item, err := h.tenantService.GetDatabaseMapping(c.Request.Context(), tenantID)
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	if item == nil {
		c.JSON(http.StatusOK, gin.H{})
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *HTTPHandler) upsertTenantDatabase(c *gin.Context) {
	tenantID, err := parseTenantIDFromPath(c)
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}

	req := &upsertTenantDatabaseRequest{}
	if err := c.ShouldBindJSON(req); err != nil {
		httpx.WriteProtoError(c, identityV1.ErrorBadRequest("invalid request body"))
		return
	}
	if err := h.tenantService.UpsertDatabaseMapping(c.Request.Context(), tenantID, req.DSN); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *HTTPHandler) deleteTenantDatabase(c *gin.Context) {
	tenantID, err := parseTenantIDFromPath(c)
	if err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	if err := h.tenantService.DeleteDatabaseMapping(c.Request.Context(), tenantID); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *HTTPHandler) reloadTenantDatabases(c *gin.Context) {
	if err := h.tenantService.ReloadDatabaseMappings(c.Request.Context()); err != nil {
		httpx.WriteProtoError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
