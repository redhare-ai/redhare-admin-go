package data

import "context"

type tenantDBRouteContextKey struct{}
type controlPlaneDBContextKey struct{}

// WithTenantDBRoute marks request context to route SQL to a tenant database.
func WithTenantDBRoute(ctx context.Context, tenantID uint32) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if tenantID == 0 {
		return ctx
	}
	return context.WithValue(ctx, tenantDBRouteContextKey{}, tenantID)
}

// TenantDBRouteFromContext returns the explicit tenant DB route from context.
func TenantDBRouteFromContext(ctx context.Context) uint32 {
	if ctx == nil {
		return 0
	}
	v := ctx.Value(tenantDBRouteContextKey{})
	tenantID, ok := v.(uint32)
	if !ok {
		return 0
	}
	return tenantID
}

// WithControlPlaneDB marks request context to always use the control-plane DB.
func WithControlPlaneDB(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, controlPlaneDBContextKey{}, true)
}

// IsControlPlaneDBContext reports whether context forces control-plane DB usage.
func IsControlPlaneDBContext(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	v := ctx.Value(controlPlaneDBContextKey{})
	forced, ok := v.(bool)
	return ok && forced
}
