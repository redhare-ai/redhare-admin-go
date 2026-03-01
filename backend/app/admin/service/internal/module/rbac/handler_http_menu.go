package rbac

import (
	resourceV1 "redhare-admin/api/gen/go/resource/service/v1"
	"redhare-admin/app/admin/service/internal/transport/httpx"

	"github.com/gin-gonic/gin"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
)

func (h *HTTPHandler) registerMenuRoutes(api *gin.RouterGroup) {
	if h.menuService == nil || api == nil {
		return
	}

	api.GET("/menus", httpx.ProtoHandler(
		func() *paginationV1.PagingRequest { return &paginationV1.PagingRequest{} },
		h.menuService.List,
	))
	api.GET("/menus/:id", httpx.ProtoHandler(
		func() *resourceV1.GetMenuRequest { return &resourceV1.GetMenuRequest{} },
		h.menuService.Get,
		httpx.WithPathVars(),
	))
	api.POST("/menus", httpx.ProtoHandler(
		func() *resourceV1.CreateMenuRequest { return &resourceV1.CreateMenuRequest{} },
		h.menuService.Create,
	))
	api.PUT("/menus/:id", httpx.ProtoHandler(
		func() *resourceV1.UpdateMenuRequest { return &resourceV1.UpdateMenuRequest{} },
		h.menuService.Update,
		httpx.WithPathVars(),
	))
	api.DELETE("/menus/:id", httpx.ProtoHandler(
		func() *resourceV1.DeleteMenuRequest { return &resourceV1.DeleteMenuRequest{} },
		h.menuService.Delete,
		httpx.WithPathVars(),
	))
}
