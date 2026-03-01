package httptransport

import (
	"context"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tx7do/go-crud/viewer"
	"google.golang.org/protobuf/proto"

	authenticationV1 "redhare-admin/api/gen/go/authentication/service/v1"
	"redhare-admin/app/admin/service/internal/data"
	"redhare-admin/app/admin/service/internal/data/ent"
	"redhare-admin/app/admin/service/internal/data/ent/membership"
	"redhare-admin/app/admin/service/internal/data/ent/membershiprole"
	"redhare-admin/app/admin/service/internal/data/ent/role"
	tenantEnt "redhare-admin/app/admin/service/internal/data/ent/tenant"
	"redhare-admin/app/admin/service/internal/data/ent/userrole"
	"redhare-admin/app/admin/service/internal/transport/httpx"
	"redhare-admin/pkg/constants"
	appViewer "redhare-admin/pkg/entgo/viewer"
	appAuth "redhare-admin/pkg/middleware/auth"
)

// newTenantContextMiddleware resolves the tenant context from:
// 1) X-Tenant-ID header
// 2) custom domain
// 3) subdomain
// and finally falls back to the tenant embedded in JWT payload.
//
// It validates tenant status and membership ownership to prevent cross-tenant access.
func newTenantContextMiddleware(entClient *ent.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		if entClient == nil {
			c.Next()
			return
		}

		payload, err := appAuth.FromContext(c.Request.Context())
		if err != nil || payload == nil {
			c.Next()
			return
		}

		targetTenant, targetTenantID, err := resolveTargetTenant(c, entClient, payload)
		if err != nil {
			httpx.WriteProtoError(c, err)
			c.Abort()
			return
		}

		// Platform context without requested tenant: keep global visibility.
		if targetTenantID == 0 {
			c.Next()
			return
		}

		if !isTenantActive(targetTenant) {
			httpx.WriteProtoError(c, appAuth.ErrTenantUnavailable)
			c.Abort()
			return
		}

		isPlatformAdmin := isPlatformAdminPayload(payload)
		currentTenantID := payload.GetTenantId()

		if !isPlatformAdmin {
			roleCodes, membershipErr := ensureTenantMembershipAndRoles(entClient, payload.GetUserId(), targetTenantID)
			if membershipErr != nil {
				// Compatibility fallback for one-to-one user-tenant setups:
				// allow staying on current tenant even without membership records.
				if currentTenantID == 0 || currentTenantID != targetTenantID {
					httpx.WriteProtoError(c, appAuth.ErrUnauthorizedTenantAccess)
					c.Abort()
					return
				}
			} else if currentTenantID != targetTenantID {
				overrideTenantContext(c, payload, targetTenantID, roleCodes)
			}
		} else if currentTenantID != targetTenantID {
			overrideTenantContext(c, payload, targetTenantID, nil)
		}
		attachTenantDBRoute(c, targetTenantID)

		c.Next()
	}
}

func resolveTargetTenant(c *gin.Context, entClient *ent.Client, payload *authenticationV1.UserTokenPayload) (*ent.Tenant, uint32, error) {
	ctx := data.WithControlPlaneDB(c.Request.Context())
	tenantHeader := strings.TrimSpace(c.GetHeader("X-Tenant-ID"))
	if tenantHeader != "" {
		targetTenantID, err := strconv.ParseUint(tenantHeader, 10, 32)
		if err != nil || targetTenantID == 0 {
			return nil, 0, appAuth.ErrInvalidTenantID
		}

		targetTenant, err := queryTenantByID(ctx, entClient, uint32(targetTenantID))
		if err != nil {
			return nil, 0, appAuth.ErrUnauthorizedTenantAccess
		}
		return targetTenant, targetTenant.ID, nil
	}

	host := normalizeHost(c.Request.Host)
	if host != "" {
		if tenantByDomain, err := queryTenantByDomain(ctx, entClient, host); err == nil && tenantByDomain != nil {
			return tenantByDomain, tenantByDomain.ID, nil
		} else if err != nil && !ent.IsNotFound(err) {
			return nil, 0, appAuth.ErrUnauthorizedTenantAccess
		}

		if subdomain := extractSubdomain(host); subdomain != "" {
			if tenantByCode, err := queryTenantByCode(ctx, entClient, subdomain); err == nil && tenantByCode != nil {
				return tenantByCode, tenantByCode.ID, nil
			} else if err != nil && !ent.IsNotFound(err) {
				return nil, 0, appAuth.ErrUnauthorizedTenantAccess
			}
		}
	}

	if payload.GetTenantId() > 0 {
		targetTenant, err := queryTenantByID(ctx, entClient, payload.GetTenantId())
		if err != nil {
			return nil, 0, appAuth.ErrUnauthorizedTenantAccess
		}
		return targetTenant, payload.GetTenantId(), nil
	}

	return nil, 0, nil
}

func queryTenantByID(ctx context.Context, entClient *ent.Client, tenantID uint32) (*ent.Tenant, error) {
	return entClient.Tenant.Query().
		Where(tenantEnt.IDEQ(tenantID)).
		First(ctx)
}

func queryTenantByDomain(ctx context.Context, entClient *ent.Client, domain string) (*ent.Tenant, error) {
	return entClient.Tenant.Query().
		Where(tenantEnt.DomainEQ(domain)).
		First(ctx)
}

func queryTenantByCode(ctx context.Context, entClient *ent.Client, code string) (*ent.Tenant, error) {
	return entClient.Tenant.Query().
		Where(tenantEnt.CodeEQ(code)).
		First(ctx)
}

func normalizeHost(rawHost string) string {
	host := strings.TrimSpace(strings.ToLower(rawHost))
	if host == "" {
		return ""
	}

	host = strings.TrimSuffix(host, ".")
	if strings.Contains(host, ":") {
		if parsedHost, _, err := net.SplitHostPort(host); err == nil {
			host = parsedHost
		} else if strings.Count(host, ":") == 1 {
			host = strings.Split(host, ":")[0]
		}
	}

	host = strings.Trim(host, "[]")
	return host
}

func extractSubdomain(host string) string {
	if host == "" || host == "localhost" || net.ParseIP(host) != nil {
		return ""
	}

	parts := strings.Split(host, ".")
	if len(parts) < 2 {
		return ""
	}

	// Local development: tenant.localhost
	if parts[len(parts)-1] == "localhost" {
		return strings.TrimSpace(parts[0])
	}

	// Production: tenant.example.com
	if len(parts) >= 3 {
		return strings.TrimSpace(parts[0])
	}

	return ""
}

func isPlatformAdminPayload(payload *authenticationV1.UserTokenPayload) bool {
	if payload == nil {
		return false
	}
	if payload.GetIsPlatformAdmin() {
		return true
	}
	for _, code := range payload.GetRoles() {
		if code == constants.PlatformAdminRoleCode || code == "super_admin" || code == "sys:platform_admin" {
			return true
		}
	}
	return false
}

func isTenantActive(targetTenant *ent.Tenant) bool {
	if targetTenant == nil || targetTenant.Status == nil || *targetTenant.Status != tenantEnt.StatusOn {
		return false
	}

	now := time.Now()
	if targetTenant.ExpiredAt != nil && !targetTenant.ExpiredAt.After(now) {
		return false
	}
	if targetTenant.UnsubscribeAt != nil && !targetTenant.UnsubscribeAt.After(now) {
		return false
	}

	return true
}

func ensureTenantMembershipAndRoles(entClient *ent.Client, userID, tenantID uint32) ([]string, error) {
	if entClient == nil || userID == 0 || tenantID == 0 {
		return nil, appAuth.ErrUnauthorizedTenantAccess
	}

	controlCtx := data.WithControlPlaneDB(context.Background())
	now := time.Now()
	memberships, err := entClient.Membership.Query().
		Where(
			membership.UserIDEQ(userID),
			membership.TenantIDEQ(tenantID),
			membership.StatusEQ(membership.StatusActive),
			membership.Or(
				membership.EndAtIsNil(),
				membership.EndAtGT(now),
			),
		).
		All(controlCtx) // bypass tenant interceptor; this is an authorization pre-check
	if err != nil || len(memberships) == 0 {
		return nil, appAuth.ErrUnauthorizedTenantAccess
	}

	roleIDSet := make(map[uint32]struct{}, 8)
	membershipIDs := make([]uint32, 0, len(memberships))
	for _, m := range memberships {
		if m == nil {
			continue
		}
		membershipIDs = append(membershipIDs, m.ID)
		if m.RoleID != nil && *m.RoleID > 0 {
			roleIDSet[*m.RoleID] = struct{}{}
		}
	}

	if len(membershipIDs) > 0 {
		var relationRoleIDs []uint32
		roleQuery := entClient.MembershipRole.Query().
			Where(
				membershiprole.MembershipIDIn(membershipIDs...),
				membershiprole.TenantIDEQ(tenantID),
				membershiprole.StatusEQ(membershiprole.StatusActive),
				membershiprole.Or(
					membershiprole.EndAtIsNil(),
					membershiprole.EndAtGT(now),
				),
			).
			Select(membershiprole.FieldRoleID)
		if err := roleQuery.Scan(controlCtx, &relationRoleIDs); err == nil {
			for _, roleID := range relationRoleIDs {
				if roleID > 0 {
					roleIDSet[roleID] = struct{}{}
				}
			}
		}
	}

	var userRoleIDs []uint32
	userRoleQuery := entClient.UserRole.Query().
		Where(
			userrole.UserIDEQ(userID),
			userrole.TenantIDEQ(tenantID),
			userrole.StatusEQ(userrole.StatusActive),
			userrole.Or(
				userrole.EndAtIsNil(),
				userrole.EndAtGT(now),
			),
		).
		Select(userrole.FieldRoleID)
	if err := userRoleQuery.Scan(controlCtx, &userRoleIDs); err == nil {
		for _, roleID := range userRoleIDs {
			if roleID > 0 {
				roleIDSet[roleID] = struct{}{}
			}
		}
	}

	if len(roleIDSet) == 0 {
		return nil, appAuth.ErrUnauthorizedTenantAccess
	}

	roleIDs := make([]uint32, 0, len(roleIDSet))
	for roleID := range roleIDSet {
		roleIDs = append(roleIDs, roleID)
	}

	var roleCodes []string
	err = entClient.Role.Query().
		Where(
			role.IDIn(roleIDs...),
			role.TenantIDEQ(tenantID),
			role.StatusEQ(role.StatusOn),
		).
		Select(role.FieldCode).
		Scan(controlCtx, &roleCodes)
	if err != nil || len(roleCodes) == 0 {
		return nil, appAuth.ErrUnauthorizedTenantAccess
	}

	return roleCodes, nil
}

// overrideTenantContext patches the Gin request context with the new tenant ID.
func overrideTenantContext(c *gin.Context, origPayload *authenticationV1.UserTokenPayload, newTenantID uint32, roleCodes []string) {
	clone := proto.Clone(origPayload).(*authenticationV1.UserTokenPayload)
	clone.TenantId = &newTenantID
	if roleCodes != nil {
		clone.Roles = roleCodes
	}

	ctx := appAuth.NewContext(c.Request.Context(), clone)
	ctx = data.WithTenantDBRoute(ctx, clone.GetTenantId())
	ctx = viewer.WithContext(ctx, appViewer.NewUserViewer(
		uint64(clone.GetUserId()),
		uint64(clone.GetTenantId()),
		uint64(clone.GetOrgUnitId()),
		"",
		clone.GetDataScope(),
	))

	c.Request = c.Request.WithContext(ctx)
}

func attachTenantDBRoute(c *gin.Context, tenantID uint32) {
	if c == nil || c.Request == nil || tenantID == 0 {
		return
	}
	ctx := data.WithTenantDBRoute(c.Request.Context(), tenantID)
	c.Request = c.Request.WithContext(ctx)
}
