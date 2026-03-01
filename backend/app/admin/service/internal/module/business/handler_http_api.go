package business

import (
	resourceV1 "redhare-admin/api/gen/go/resource/service/v1"
	"redhare-admin/app/admin/service/internal/transport/httpx"

	"github.com/gin-gonic/gin"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (h *HTTPHandler) registerAPIRoutes(api *gin.RouterGroup) {
	if h.apiService == nil || api == nil {
		return
	}

	api.GET("/apis", httpx.ProtoHandler(
		func() *paginationV1.PagingRequest { return &paginationV1.PagingRequest{} },
		h.apiService.List,
	))
	api.GET("/apis/:id", httpx.ProtoHandler(
		func() *resourceV1.GetApiRequest { return &resourceV1.GetApiRequest{} },
		h.apiService.Get,
		httpx.WithPathVars(),
	))
	api.POST("/apis", httpx.ProtoHandler(
		func() *resourceV1.CreateApiRequest { return &resourceV1.CreateApiRequest{} },
		h.apiService.Create,
	))
	api.PUT("/apis/:id", httpx.ProtoHandler(
		func() *resourceV1.UpdateApiRequest { return &resourceV1.UpdateApiRequest{} },
		h.apiService.Update,
		httpx.WithPathVars(),
	))
	api.DELETE("/apis/:id", httpx.ProtoHandler(
		func() *resourceV1.DeleteApiRequest { return &resourceV1.DeleteApiRequest{} },
		h.apiService.Delete,
		httpx.WithPathVars(),
	))
	api.POST("/apis/sync", httpx.ProtoHandler(
		func() *emptypb.Empty { return &emptypb.Empty{} },
		h.apiService.SyncApis,
	))
	api.GET("/apis/walk-route", httpx.ProtoHandler(
		func() *emptypb.Empty { return &emptypb.Empty{} },
		h.apiService.GetWalkRouteData,
	))
}
