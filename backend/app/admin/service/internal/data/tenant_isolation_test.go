package data

import (
	"context"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/assert"

	authenticationV1 "redhare-admin/api/gen/go/authentication/service/v1"
	"redhare-admin/app/admin/service/internal/data/ent"
	"redhare-admin/app/admin/service/internal/data/ent/enttest"
	"redhare-admin/app/admin/service/internal/data/ent/user"
	appAuth "redhare-admin/pkg/middleware/auth"
)

func TestTenantIsolation_QueryAndMutation(t *testing.T) {
	client := enttest.Open(t, "sqlite3", "file:tenant-isolation?mode=memory&cache=shared&_fk=1")
	defer client.Close()
	applyTenantGuards(client)

	baseCtx := context.Background()
	tenantAID := uint32(100)
	tenantBID := uint32(200)

	// Seed cross-tenant users with system context.
	userA := client.User.Create().
		SetUsername("tenant-a-user").
		SetTenantID(tenantAID).
		SaveX(baseCtx)
	userB := client.User.Create().
		SetUsername("tenant-b-user").
		SetTenantID(tenantBID).
		SaveX(baseCtx)

	claims := &authenticationV1.UserTokenPayload{
		UserId:   1,
		TenantId: &tenantAID,
	}
	tenantCtx := appAuth.NewContext(baseCtx, claims)
	if _, err := appAuth.FromContext(tenantCtx); err != nil {
		t.Fatalf("auth context setup failed: %v", err)
	}
	assert.True(t, isTenantScopedQuery(client.User.Query()))

	// Query must be tenant scoped.
	list, err := client.User.Query().All(tenantCtx)
	if err != nil {
		t.Fatalf("query users failed: %v", err)
	}
	if assert.Len(t, list, 1) {
		assert.Equal(t, userA.ID, list[0].ID)
	}
	_, err = client.User.Get(tenantCtx, userB.ID)
	assert.True(t, ent.IsNotFound(err), "tenant scoped Get() should not see cross-tenant record")

	_, err = client.User.Query().
		Where(user.IDEQ(userB.ID)).
		Only(tenantCtx)
	assert.True(t, ent.IsNotFound(err), "tenant scoped Query().Only() should not see cross-tenant record")

	// Update must not be able to touch another tenant's record.
	affected, err := client.User.Update().
		Where(user.IDEQ(userB.ID)).
		SetNickname("cross-tenant-update").
		Save(tenantCtx)
	if err != nil {
		t.Fatalf("update users failed: %v", err)
	}
	assert.Equal(t, 0, affected)

	reloadedB, err := client.User.Get(baseCtx, userB.ID)
	if err != nil {
		t.Fatalf("reload user b failed: %v", err)
	}
	assert.Nil(t, reloadedB.Nickname)

	err = client.User.UpdateOneID(userB.ID).
		SetNickname("cross-tenant-update-one").
		Exec(tenantCtx)
	assert.True(t, ent.IsNotFound(err), "tenant scoped UpdateOneID() should fail with not found")

	// Create must reject forged tenant_id.
	_, err = client.User.Create().
		SetUsername("spoofed-user").
		SetTenantID(tenantBID).
		Save(tenantCtx)
	if err == nil {
		t.Fatal("expected forged tenant_id create to fail")
	}
	assert.Contains(t, err.Error(), "unauthorized access")

	// Create without tenant_id must auto-inject current tenant.
	created, err := client.User.Create().
		SetUsername("tenant-a-created").
		Save(tenantCtx)
	if err != nil {
		t.Fatalf("create user failed: %v", err)
	}
	if assert.NotNil(t, created.TenantID) {
		assert.Equal(t, tenantAID, *created.TenantID)
	}
}
