package httptransport

import (
	"sort"

	"github.com/gin-gonic/gin"

	"redhare-admin/app/admin/service/internal/service"
)

type routeWalker struct {
	engine *gin.Engine
}

func newRouteWalker(engine *gin.Engine) *routeWalker {
	return &routeWalker{engine: engine}
}

// WalkRoute implements the WalkRoute method.
func (w *routeWalker) WalkRoute(fn service.WalkRouteFunc) error {
	if w == nil || w.engine == nil || fn == nil {
		return nil
	}

	routes := w.engine.Routes()
	sort.SliceStable(routes, func(i, j int) bool {
		if routes[i].Path == routes[j].Path {
			return routes[i].Method < routes[j].Method
		}
		return routes[i].Path < routes[j].Path
	})

	for _, route := range routes {
		if err := fn(service.RouteInfo{
			Path:   route.Path,
			Method: route.Method,
		}); err != nil {
			return err
		}
	}

	return nil
}
