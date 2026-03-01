package httptransport

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"redhare-admin/app/admin/service/internal/service"
	"redhare-admin/app/admin/service/internal/transport/httpx"

	"google.golang.org/protobuf/types/known/emptypb"
)

func registerNativePortalRoutes(
	engine *gin.Engine,
	portalService *service.AdminPortalService,
	middlewares ...gin.HandlerFunc,
) {
	if engine == nil || len(middlewares) == 0 {
		return
	}

	api := engine.Group("/admin/v1")
	api.Use(middlewares...)

	if portalService != nil {
		api.GET("/routes", func(c *gin.Context) {
			resp, err := portalService.GetNavigation(c.Request.Context(), &emptypb.Empty{})
			if err != nil {
				httpx.WriteProtoError(c, err)
				return
			}
			httpx.WriteProtoResponse(c, http.StatusOK, resp)
		})

		api.GET("/perm-codes", func(c *gin.Context) {
			resp, err := portalService.GetMyPermissionCode(c.Request.Context(), &emptypb.Empty{})
			if err != nil {
				httpx.WriteProtoError(c, err)
				return
			}
			httpx.WriteProtoResponse(c, http.StatusOK, resp)
		})

		api.GET("/initial-context", func(c *gin.Context) {
			resp, err := portalService.GetInitialContext(c.Request.Context(), &emptypb.Empty{})
			if err != nil {
				httpx.WriteProtoError(c, err)
				return
			}
			httpx.WriteProtoResponse(c, http.StatusOK, resp)
		})
	}
}
