package httptransport

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	crudviewer "github.com/tx7do/go-crud/viewer"
	authenticationV1 "redhare-admin/api/gen/go/authentication/service/v1"
	identityV1 "redhare-admin/api/gen/go/identity/service/v1"
	appAuth "redhare-admin/pkg/middleware/auth"
)

// TestAccessTokenMiddleware_RejectsWhenCheckerMissing provides functionality for TestAccessTokenMiddleware_RejectsWhenCheckerMissing.
func TestAccessTokenMiddleware_RejectsWhenCheckerMissing(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	engine := gin.New()
	handlerCalled := false
	engine.GET("/me", newAccessTokenMiddleware(nil), func(c *gin.Context) {
		handlerCalled = true
		c.Status(http.StatusNoContent)
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if handlerCalled {
		t.Fatal("handler should not run when checker is missing")
	}

	body := decodeErrorResponse(t, rec)
	if got := body["reason"]; got != "UNAUTHORIZED" {
		t.Fatalf("reason = %v, want %q", got, "UNAUTHORIZED")
	}
}

// TestAccessTokenMiddleware_RejectsMissingBearerToken provides functionality for TestAccessTokenMiddleware_RejectsMissingBearerToken.
func TestAccessTokenMiddleware_RejectsMissingBearerToken(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	checker := appAuth.NewAccessTokenCheckerFromFuncs(
		func(context.Context, string, bool) (bool, *authenticationV1.UserTokenPayload) {
			t.Fatal("access token checker should not run when header is missing")
			return false, nil
		},
		nil,
	)

	engine := gin.New()
	handlerCalled := false
	engine.GET("/me", newAccessTokenMiddleware(checker), func(c *gin.Context) {
		handlerCalled = true
		c.Status(http.StatusNoContent)
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if handlerCalled {
		t.Fatal("handler should not run without bearer token")
	}

	body := decodeErrorResponse(t, rec)
	if got := body["message"]; got != "missing bearer token" {
		t.Fatalf("message = %v, want %q", got, "missing bearer token")
	}
}

// TestAccessTokenMiddleware_RejectsInvalidToken provides functionality for TestAccessTokenMiddleware_RejectsInvalidToken.
func TestAccessTokenMiddleware_RejectsInvalidToken(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	var gotToken string
	checker := appAuth.NewAccessTokenCheckerFromFuncs(
		func(_ context.Context, accessToken string, skipRedis bool) (bool, *authenticationV1.UserTokenPayload) {
			gotToken = accessToken
			if skipRedis {
				t.Fatal("skipRedis should be false for HTTP access token checks")
			}
			return false, nil
		},
		nil,
	)

	engine := gin.New()
	handlerCalled := false
	engine.GET("/me", newAccessTokenMiddleware(checker), func(c *gin.Context) {
		handlerCalled = true
		c.Status(http.StatusNoContent)
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "Bearer expired-token")
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if handlerCalled {
		t.Fatal("handler should not run with invalid token")
	}
	if gotToken != "expired-token" {
		t.Fatalf("token = %q, want %q", gotToken, "expired-token")
	}

	body := decodeErrorResponse(t, rec)
	if got := body["message"]; got != "access token expired" {
		t.Fatalf("message = %v, want %q", got, "access token expired")
	}
}

// TestAccessTokenMiddleware_AttachesClaimsAndViewer provides functionality for TestAccessTokenMiddleware_AttachesClaimsAndViewer.
func TestAccessTokenMiddleware_AttachesClaimsAndViewer(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	var claims *authenticationV1.UserTokenPayload
	var vc crudviewer.Context
	checker := appAuth.NewAccessTokenCheckerFromFuncs(
		func(_ context.Context, accessToken string, skipRedis bool) (bool, *authenticationV1.UserTokenPayload) {
			if accessToken != "valid-token" {
				t.Fatalf("token = %q, want %q", accessToken, "valid-token")
			}
			if skipRedis {
				t.Fatal("skipRedis should be false for HTTP access token checks")
			}
			return true, &authenticationV1.UserTokenPayload{
				UserId:    7,
				TenantId:  uint32Ptr(8),
				OrgUnitId: uint32Ptr(9),
				DataScope: dataScopePtr(identityV1.DataScope_ALL),
			}
		},
		nil,
	)

	engine := gin.New()
	engine.GET("/me", newAccessTokenMiddleware(checker), func(c *gin.Context) {
		var err error
		claims, err = appAuth.FromContext(c.Request.Context())
		if err != nil {
			t.Fatalf("claims missing from context: %v", err)
		}

		var ok bool
		vc, ok = crudviewer.FromContext(c.Request.Context())
		if !ok || vc == nil {
			t.Fatal("viewer missing from context")
		}

		c.Status(http.StatusNoContent)
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "Bearer valid-token")
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
	if claims == nil {
		t.Fatal("claims were not captured")
	}
	if claims.GetUserId() != 7 || claims.GetTenantId() != 8 || claims.GetOrgUnitId() != 9 {
		t.Fatalf("claims = %+v, want user=7 tenant=8 org=9", claims)
	}
	if vc.UserID() != 7 || vc.TenantID() != 8 || vc.OrgUnitID() != 9 {
		t.Fatalf("viewer = user:%d tenant:%d org:%d, want 7/8/9", vc.UserID(), vc.TenantID(), vc.OrgUnitID())
	}
}

func decodeErrorResponse(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal error response: %v", err)
	}
	return body
}

func uint32Ptr(v uint32) *uint32 {
	return &v
}

func dataScopePtr(v identityV1.DataScope) *identityV1.DataScope {
	return &v
}
