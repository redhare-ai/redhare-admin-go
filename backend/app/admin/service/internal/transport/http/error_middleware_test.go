package httptransport

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"redhare-admin/app/admin/service/internal/transport/httpx"
)

// TestRequestIDMiddleware provides functionality for TestRequestIDMiddleware.
func TestRequestIDMiddleware(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(newRequestIDMiddleware())
	engine.GET("/ping", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	t.Run("keep incoming request id", func(t *testing.T) {
		t.Parallel()
		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		req.Header.Set(httpx.RequestIDHeader, "req-abc")
		rec := httptest.NewRecorder()

		engine.ServeHTTP(rec, req)

		if got := rec.Header().Get(httpx.RequestIDHeader); got != "req-abc" {
			t.Fatalf("request id header = %q, want %q", got, "req-abc")
		}
	})

	t.Run("generate request id", func(t *testing.T) {
		t.Parallel()
		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		rec := httptest.NewRecorder()

		engine.ServeHTTP(rec, req)

		if got := rec.Header().Get(httpx.RequestIDHeader); got == "" {
			t.Fatalf("request id header should not be empty")
		}
	})
}

// TestProtoErrorMiddleware provides functionality for TestProtoErrorMiddleware.
func TestProtoErrorMiddleware(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(newRequestIDMiddleware(), newRecoveryMiddleware(nil), newUnhandledErrorMiddleware(nil))

	engine.GET("/panic", func(c *gin.Context) {
		panic("boom")
	})
	engine.GET("/error", func(c *gin.Context) {
		_ = c.Error(errors.New("oops"))
	})

	t.Run("panic is converted to proto error payload", func(t *testing.T) {
		t.Parallel()
		req := httptest.NewRequest(http.MethodGet, "/panic", nil)
		rec := httptest.NewRecorder()

		engine.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}

		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}
		if got := body["reason"]; got != "INTERNAL_SERVER_ERROR" {
			t.Fatalf("reason = %v, want INTERNAL_SERVER_ERROR", got)
		}
	})

	t.Run("unhandled gin error is converted to proto error payload", func(t *testing.T) {
		t.Parallel()
		req := httptest.NewRequest(http.MethodGet, "/error", nil)
		rec := httptest.NewRecorder()

		engine.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}

		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}
		if got := body["message"]; got != "oops" {
			t.Fatalf("message = %v, want %q", got, "oops")
		}
	})
}
