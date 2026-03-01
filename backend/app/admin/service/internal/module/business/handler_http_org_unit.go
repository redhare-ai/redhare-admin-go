package business

import (
	identityV1 "redhare-admin/api/gen/go/identity/service/v1"
	"redhare-admin/app/admin/service/internal/transport/httpx"

	"github.com/gin-gonic/gin"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
)

func (h *HTTPHandler) registerOrgUnitRoutes(api *gin.RouterGroup) {
	if h.orgUnitService == nil || api == nil {
		return
	}

	api.GET("/org-units", httpx.ProtoHandler(
		func() *paginationV1.PagingRequest { return &paginationV1.PagingRequest{} },
		h.orgUnitService.List,
	))
	api.GET("/org-units/:id", httpx.ProtoHandler(
		func() *identityV1.GetOrgUnitRequest { return &identityV1.GetOrgUnitRequest{} },
		h.orgUnitService.Get,
		httpx.WithPathVars(),
	))
	api.POST("/org-units", httpx.ProtoHandler(
		func() *identityV1.CreateOrgUnitRequest { return &identityV1.CreateOrgUnitRequest{} },
		h.orgUnitService.Create,
	))
	api.PUT("/org-units/:id", httpx.ProtoHandler(
		func() *identityV1.UpdateOrgUnitRequest { return &identityV1.UpdateOrgUnitRequest{} },
		h.orgUnitService.Update,
		httpx.WithPathVars(),
	))
	api.DELETE("/org-units/:id", httpx.ProtoHandler(
		func() *identityV1.DeleteOrgUnitRequest { return &identityV1.DeleteOrgUnitRequest{} },
		h.orgUnitService.Delete,
		httpx.WithPathVars(),
	))
}
