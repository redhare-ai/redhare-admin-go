package httptransport

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	conf "redhare-admin/pkg/conf/v1"
)

// TestCORSMiddlewarePreflightAllowed provides functionality for TestCORSMiddlewarePreflightAllowed.
func TestCORSMiddlewarePreflightAllowed(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	engine := gin.New()
	engine.Use(newCORSMiddleware(&conf.Server_REST_CORS{
		Origins: []string{"http://localhost:5666"},
		Methods: []string{"POST", "OPTIONS"},
		Headers: []string{"Content-Type", "X-Requested-With", "X-Request-ID"},
	}))
	engine.POST("/admin/v1/login", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodOptions, "/admin/v1/login", nil)
	req.Header.Set("Origin", "http://localhost:5666")
	req.Header.Set("Access-Control-Request-Method", http.MethodPost)
	req.Header.Set("Access-Control-Request-Headers", "content-type,x-requested-with,x-request-id")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5666" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want %q", got, "http://localhost:5666")
	}
	if got := rec.Header().Get("Access-Control-Allow-Methods"); !strings.Contains(got, http.MethodPost) {
		t.Fatalf("Access-Control-Allow-Methods = %q, want contains %q", got, http.MethodPost)
	}
	if got := rec.Header().Get("Access-Control-Allow-Headers"); !strings.Contains(strings.ToLower(got), "x-requested-with") {
		t.Fatalf("Access-Control-Allow-Headers = %q, want contains %q", got, "x-requested-with")
	}
}

// TestCORSMiddlewarePreflightForbiddenForDisallowedOrigin provides functionality for TestCORSMiddlewarePreflightForbiddenForDisallowedOrigin.
func TestCORSMiddlewarePreflightForbiddenForDisallowedOrigin(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	engine := gin.New()
	engine.Use(newCORSMiddleware(&conf.Server_REST_CORS{
		Origins: []string{"http://localhost:5666"},
	}))

	req := httptest.NewRequest(http.MethodOptions, "/admin/v1/login", nil)
	req.Header.Set("Origin", "http://127.0.0.1:5666")
	req.Header.Set("Access-Control-Request-Method", http.MethodPost)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
	}
}

// TestCORSMiddlewarePreflightAllowAllByDefault provides functionality for TestCORSMiddlewarePreflightAllowAllByDefault.
func TestCORSMiddlewarePreflightAllowAllByDefault(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	engine := gin.New()
	engine.Use(newCORSMiddleware(nil))

	req := httptest.NewRequest(http.MethodOptions, "/admin/v1/login", nil)
	req.Header.Set("Origin", "http://localhost:5666")
	req.Header.Set("Access-Control-Request-Method", http.MethodPost)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want %q", got, "*")
	}
	if got := rec.Header().Get("Access-Control-Allow-Headers"); !strings.Contains(strings.ToLower(got), "x-tenant-id") {
		t.Fatalf("Access-Control-Allow-Headers = %q, want contains %q", got, "x-tenant-id")
	}
}
