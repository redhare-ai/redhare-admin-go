package httptransport

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/assert"

	authenticationV1 "redhare-admin/api/gen/go/authentication/service/v1"
	"redhare-admin/app/admin/service/internal/data/ent/enttest"
	tenantEnt "redhare-admin/app/admin/service/internal/data/ent/tenant"
	appAuth "redhare-admin/pkg/middleware/auth"
)

func TestTenantContextMiddleware(t *testing.T) {
	// Setup in-memory sqlite DB for Ent
	client := enttest.Open(t, "sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	defer client.Close()

	ctx := context.Background()

	// Create some tenant and user
	tenantA := client.Tenant.Create().
		SetName("Tenant A").
		SetCode("alpha").
		SetDomain("alpha.example.com").
		SetStatus(tenantEnt.StatusOn).
		SaveX(ctx)
	tenantB := client.Tenant.Create().
		SetName("Tenant B").
		SetCode("beta").
		SetDomain("beta.example.com").
		SetStatus(tenantEnt.StatusOn).
		SaveX(ctx)
	tenantCustom := client.Tenant.Create().
		SetName("Tenant Custom").
		SetCode("acme").
		SetDomain("acme.custom.com").
		SetStatus(tenantEnt.StatusOn).
		SaveX(ctx)
	tenantSubdomain := client.Tenant.Create().
		SetName("Tenant Subdomain").
		SetCode("delta").
		SetStatus(tenantEnt.StatusOn).
		SaveX(ctx)
	tenantFreeze := client.Tenant.Create().
		SetName("Tenant Freeze").
		SetCode("frozen").
		SetStatus(tenantEnt.StatusFreeze).
		SaveX(ctx)
	tenantExpired := client.Tenant.Create().
		SetName("Tenant Expired").
		SetCode("expired").
		SetStatus(tenantEnt.StatusExpired).
		SaveX(ctx)
	tenantPlanExpired := client.Tenant.Create().
		SetName("Tenant Plan Expired").
		SetCode("plan-expired").
		SetStatus(tenantEnt.StatusOn).
		SetExpiredAt(time.Now().Add(-1 * time.Hour)).
		SaveX(ctx)
	tenantUnsubscribed := client.Tenant.Create().
		SetName("Tenant Unsubscribed").
		SetCode("unsubscribed").
		SetStatus(tenantEnt.StatusOn).
		SetUnsubscribeAt(time.Now().Add(-1 * time.Hour)).
		SaveX(ctx)

	user1 := client.User.Create().SetUsername("user1").SaveX(ctx)

	roleA := client.Role.Create().
		SetName("Tenant A Manager").
		SetCode("tenant:manager").
		SetTenantID(tenantA.ID).
		SaveX(ctx)
	roleCustom := client.Role.Create().
		SetName("Tenant Custom Manager").
		SetCode("tenant:custom_manager").
		SetTenantID(tenantCustom.ID).
		SaveX(ctx)
	roleSubdomain := client.Role.Create().
		SetName("Tenant Subdomain Manager").
		SetCode("tenant:subdomain_manager").
		SetTenantID(tenantSubdomain.ID).
		SaveX(ctx)
	roleFreeze := client.Role.Create().
		SetName("Tenant Freeze Manager").
		SetCode("tenant:freeze_manager").
		SetTenantID(tenantFreeze.ID).
		SaveX(ctx)
	roleExpired := client.Role.Create().
		SetName("Tenant Expired Manager").
		SetCode("tenant:expired_manager").
		SetTenantID(tenantExpired.ID).
		SaveX(ctx)
	rolePlanExpired := client.Role.Create().
		SetName("Tenant Plan Expired Manager").
		SetCode("tenant:plan_expired_manager").
		SetTenantID(tenantPlanExpired.ID).
		SaveX(ctx)
	roleUnsubscribed := client.Role.Create().
		SetName("Tenant Unsubscribed Manager").
		SetCode("tenant:unsubscribed_manager").
		SetTenantID(tenantUnsubscribed.ID).
		SaveX(ctx)

	// Create memberships for user1
	client.Membership.Create().
		SetUserID(user1.ID).
		SetTenantID(tenantA.ID).
		SetRoleID(roleA.ID).
		SaveX(ctx)
	client.Membership.Create().
		SetUserID(user1.ID).
		SetTenantID(tenantCustom.ID).
		SetRoleID(roleCustom.ID).
		SaveX(ctx)
	client.Membership.Create().
		SetUserID(user1.ID).
		SetTenantID(tenantSubdomain.ID).
		SetRoleID(roleSubdomain.ID).
		SaveX(ctx)
	client.Membership.Create().
		SetUserID(user1.ID).
		SetTenantID(tenantFreeze.ID).
		SetRoleID(roleFreeze.ID).
		SaveX(ctx)
	client.Membership.Create().
		SetUserID(user1.ID).
		SetTenantID(tenantExpired.ID).
		SetRoleID(roleExpired.ID).
		SaveX(ctx)
	client.Membership.Create().
		SetUserID(user1.ID).
		SetTenantID(tenantPlanExpired.ID).
		SetRoleID(rolePlanExpired.ID).
		SaveX(ctx)
	client.Membership.Create().
		SetUserID(user1.ID).
		SetTenantID(tenantUnsubscribed.ID).
		SetRoleID(roleUnsubscribed.ID).
		SaveX(ctx)

	// Setup Gin Engine
	gin.SetMode(gin.TestMode)
	engine := gin.New()

	// Mock Authentication Middleware
	engine.Use(func(c *gin.Context) {
		// Mock payload: User authenticated, strictly bounded to Tenant A
		payload := &authenticationV1.UserTokenPayload{
			UserId:   user1.ID,
			TenantId: &tenantA.ID,
			Roles:    []string{*roleA.Code},
		}
		authCtx := appAuth.NewContext(c.Request.Context(), payload)
		c.Request = c.Request.WithContext(authCtx)
		c.Next()
	})

	// Add Tenant Middleware
	engine.Use(newTenantContextMiddleware(client))

	engine.GET("/test", func(c *gin.Context) {
		// Output the currently evaluated tenant ID from Context
		payload, err := appAuth.FromContext(c.Request.Context())
		if err != nil {
			c.String(http.StatusInternalServerError, "error")
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"tenant_id": payload.GetTenantId(),
			"roles":     payload.GetRoles(),
		})
	})

	tests := []struct {
		name           string
		tenantHeader   string
		host           string
		expect200      bool
		expectedTenant uint32
		expectedRole   string
	}{
		{
			name:           "No Header - Remains Default",
			tenantHeader:   "",
			host:           "",
			expect200:      true,
			expectedTenant: tenantA.ID,
			expectedRole:   *roleA.Code,
		},
		{
			name:           "Valid Membership Header",
			tenantHeader:   strconv.FormatUint(uint64(tenantA.ID), 10), // Tenant A
			host:           "",
			expect200:      true,
			expectedTenant: tenantA.ID,
			expectedRole:   *roleA.Code,
		},
		{
			name:         "Invalid Membership Header (Manual Switch Blocked)",
			tenantHeader: strconv.FormatUint(uint64(tenantB.ID), 10), // Tenant B (Unauthorized)
			host:         "",
			expect200:    false,
		},
		{
			name:         "Frozen Tenant Is Blocked",
			tenantHeader: strconv.FormatUint(uint64(tenantFreeze.ID), 10),
			host:         "",
			expect200:    false,
		},
		{
			name:         "Expired Tenant Is Blocked",
			tenantHeader: strconv.FormatUint(uint64(tenantExpired.ID), 10),
			host:         "",
			expect200:    false,
		},
		{
			name:         "Plan Expired Tenant Is Blocked",
			tenantHeader: strconv.FormatUint(uint64(tenantPlanExpired.ID), 10),
			host:         "",
			expect200:    false,
		},
		{
			name:         "Unsubscribed Tenant Is Blocked",
			tenantHeader: strconv.FormatUint(uint64(tenantUnsubscribed.ID), 10),
			host:         "",
			expect200:    false,
		},
		{
			name:           "Resolve By Custom Domain",
			tenantHeader:   "",
			host:           "acme.custom.com",
			expect200:      true,
			expectedTenant: tenantCustom.ID,
			expectedRole:   *roleCustom.Code,
		},
		{
			name:         "Custom Domain Without Membership Is Blocked",
			tenantHeader: "",
			host:         "beta.example.com",
			expect200:    false,
		},
		{
			name:           "Resolve By Subdomain",
			tenantHeader:   "",
			host:           "delta.example.com",
			expect200:      true,
			expectedTenant: tenantSubdomain.ID,
			expectedRole:   *roleSubdomain.Code,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			if tt.tenantHeader != "" {
				req.Header.Set("X-Tenant-ID", tt.tenantHeader)
			}
			if tt.host != "" {
				req.Host = tt.host
			}
			rec := httptest.NewRecorder()

			engine.ServeHTTP(rec, req)

			if tt.expect200 {
				assert.Equal(t, http.StatusOK, rec.Code)
				assert.Contains(t, rec.Body.String(), `"tenant_id":`+strconv.FormatUint(uint64(tt.expectedTenant), 10))
				assert.Contains(t, rec.Body.String(), tt.expectedRole)
			} else {
				assert.NotEqual(t, http.StatusOK, rec.Code)
			}
		})
	}
}
