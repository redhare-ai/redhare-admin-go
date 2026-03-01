package httptransport

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/tx7do/go-crud/viewer"

	"redhare-admin/app/admin/service/internal/transport/httpx"
	appViewer "redhare-admin/pkg/entgo/viewer"
	appAuth "redhare-admin/pkg/middleware/auth"
)

func newAccessTokenMiddleware(accessTokenChecker appAuth.AccessTokenChecker) gin.HandlerFunc {
	return func(c *gin.Context) {
		if accessTokenChecker == nil {
			httpx.WriteProtoError(c, appAuth.ErrAccessTokenCheckerNotConfigured)
			c.Abort()
			return
		}

		token := extractBearerToken(c.GetHeader("Authorization"))
		if token == "" {
			httpx.WriteProtoError(c, appAuth.ErrMissingBearerToken)
			c.Abort()
			return
		}

		valid, payload := accessTokenChecker.IsValidAccessToken(c.Request.Context(), token, false)
		if !valid || payload == nil {
			httpx.WriteProtoError(c, appAuth.ErrAccessTokenExpired)
			c.Abort()
			return
		}

		ctx := appAuth.NewContext(c.Request.Context(), payload)
		ctx = viewer.WithContext(ctx, appViewer.NewUserViewer(
			uint64(payload.GetUserId()),
			uint64(payload.GetTenantId()),
			uint64(payload.GetOrgUnitId()),
			"",
			payload.GetDataScope(),
		))

		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

func extractBearerToken(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return ""
	}

	const prefix = "bearer "
	if len(v) < len(prefix) || !strings.EqualFold(v[:len(prefix)], prefix) {
		return ""
	}

	return strings.TrimSpace(v[len(prefix):])
}
