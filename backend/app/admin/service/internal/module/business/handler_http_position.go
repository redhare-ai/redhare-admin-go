package business

import (
	identityV1 "redhare-admin/api/gen/go/identity/service/v1"
	"redhare-admin/app/admin/service/internal/transport/httpx"

	"github.com/gin-gonic/gin"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
)

func (h *HTTPHandler) registerPositionRoutes(api *gin.RouterGroup) {
	if h.positionService == nil || api == nil {
		return
	}

	api.GET("/positions", httpx.ProtoHandler(
		func() *paginationV1.PagingRequest { return &paginationV1.PagingRequest{} },
		h.positionService.List,
	))
	api.GET("/positions/:id", httpx.ProtoHandler(
		func() *identityV1.GetPositionRequest { return &identityV1.GetPositionRequest{} },
		h.positionService.Get,
		httpx.WithPathVars(),
	))
	api.POST("/positions", httpx.ProtoHandler(
		func() *identityV1.CreatePositionRequest { return &identityV1.CreatePositionRequest{} },
		h.positionService.Create,
	))
	api.PUT("/positions/:id", httpx.ProtoHandler(
		func() *identityV1.UpdatePositionRequest { return &identityV1.UpdatePositionRequest{} },
		h.positionService.Update,
		httpx.WithPathVars(),
	))
	api.DELETE("/positions/:id", httpx.ProtoHandler(
		func() *identityV1.DeletePositionRequest { return &identityV1.DeletePositionRequest{} },
		h.positionService.Delete,
		httpx.WithPathVars(),
	))
}
