package data

import (
	"context"
	"testing"

	"github.com/tx7do/go-crud/viewer"

	authenticationV1 "redhare-admin/api/gen/go/authentication/service/v1"
	identityV1 "redhare-admin/api/gen/go/identity/service/v1"
	appViewer "redhare-admin/pkg/entgo/viewer"
	appAuth "redhare-admin/pkg/middleware/auth"
)

func TestParseTenantDSNMap(t *testing.T) {
	in := "1001=dsn_a|1002=dsn_b|bad|0=ignore|abc=ignore|1003="
	got := parseTenantDSNMap(in)

	if len(got) != 2 {
		t.Fatalf("len(parseTenantDSNMap) = %d, want 2", len(got))
	}
	if got[1001] != "dsn_a" {
		t.Fatalf("tenant 1001 dsn = %q, want dsn_a", got[1001])
	}
	if got[1002] != "dsn_b" {
		t.Fatalf("tenant 1002 dsn = %q, want dsn_b", got[1002])
	}
}

func TestResolveTenantIDForDriver(t *testing.T) {
	base := context.Background()

	tenantID := uint32(9)
	authCtx := appAuth.NewContext(base, &authenticationV1.UserTokenPayload{
		UserId:   7,
		TenantId: &tenantID,
	})
	if got := resolveTenantIDForDriver(authCtx); got != tenantID {
		t.Fatalf("resolveTenantIDForDriver(authCtx) = %d, want %d", got, tenantID)
	}

	vc := appViewer.NewUserViewer(1, 11, 0, "", identityV1.DataScope_ALL)
	viewerCtx := viewer.WithContext(base, vc)
	if got := resolveTenantIDForDriver(viewerCtx); got != 11 {
		t.Fatalf("resolveTenantIDForDriver(viewerCtx) = %d, want 11", got)
	}
}
