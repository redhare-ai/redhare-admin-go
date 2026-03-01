package data

import (
	"context"
	"testing"
)

func TestTenantDBContextHelpers(t *testing.T) {
	base := context.Background()

	if got := TenantDBRouteFromContext(base); got != 0 {
		t.Fatalf("TenantDBRouteFromContext() = %d, want 0", got)
	}
	if IsControlPlaneDBContext(base) {
		t.Fatal("IsControlPlaneDBContext() = true, want false")
	}

	tenantCtx := WithTenantDBRoute(base, 42)
	if got := TenantDBRouteFromContext(tenantCtx); got != 42 {
		t.Fatalf("TenantDBRouteFromContext() = %d, want 42", got)
	}

	controlCtx := WithControlPlaneDB(base)
	if !IsControlPlaneDBContext(controlCtx) {
		t.Fatal("IsControlPlaneDBContext() = false, want true")
	}
}
