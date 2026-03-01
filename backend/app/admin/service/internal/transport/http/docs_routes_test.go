package httptransport

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"redhare-admin/app/admin/service/cmd/server/assets"
)

// TestRegisterNativeDocsRoutes provides functionality for TestRegisterNativeDocsRoutes.
func TestRegisterNativeDocsRoutes(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	engine := gin.New()
	registerNativeDocsRoutes(engine, true)

	t.Run("redirect docs root", func(t *testing.T) {
		t.Parallel()
		req := httptest.NewRequest(http.MethodGet, "/docs", nil)
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)

		if rec.Code != http.StatusMovedPermanently {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusMovedPermanently)
		}
		if got := rec.Header().Get("Location"); got != "/docs/" {
			t.Fatalf("location = %q, want %q", got, "/docs/")
		}
	})

	t.Run("serve docs index", func(t *testing.T) {
		t.Parallel()
		req := httptest.NewRequest(http.MethodGet, "/docs/", nil)
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if !bytes.Contains(rec.Body.Bytes(), []byte("SwaggerUIBundle")) {
			t.Fatalf("response does not contain swagger ui bootstrap script")
		}
	})

	t.Run("serve openapi yaml", func(t *testing.T) {
		t.Parallel()
		req := httptest.NewRequest(http.MethodGet, "/docs/openapi.yaml", nil)
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if !bytes.Equal(rec.Body.Bytes(), assets.OpenApiData) {
			t.Fatalf("openapi payload mismatch")
		}
	})
}

// TestRegisterNativeDocsRoutesDisabled provides functionality for TestRegisterNativeDocsRoutesDisabled.
func TestRegisterNativeDocsRoutesDisabled(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	engine := gin.New()
	registerNativeDocsRoutes(engine, false)

	req := httptest.NewRequest(http.MethodGet, "/docs/openapi.yaml", nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
