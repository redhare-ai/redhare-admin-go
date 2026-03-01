package service

// RouteInfo describes one HTTP route for API synchronization and diagnostics.
type RouteInfo struct {
	Path   string
	Method string
}

// WalkRouteFunc is called for each discovered route.
type WalkRouteFunc func(RouteInfo) error

// RouteWalker abstracts route enumeration for different HTTP engines.
type RouteWalker interface {
	WalkRoute(fn WalkRouteFunc) error
}
