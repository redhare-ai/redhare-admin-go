package httpx

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	auditV1 "redhare-admin/api/gen/go/audit/service/v1"
	apperrors "redhare-admin/pkg/apperrors"
)

// TestValidateProtoMessage provides functionality for TestValidateProtoMessage.
func TestValidateProtoMessage(t *testing.T) {
	t.Parallel()

	businessPurpose := "bad"
	msg := &auditV1.DataAccessAuditLog{
		BusinessPurpose: &businessPurpose,
	}

	err := ValidateProtoMessage(msg)
	if err == nil {
		t.Fatalf("ValidateProtoMessage() should fail for invalid payload")
	}

	typedErr := apperrors.FromError(err)
	if typedErr == nil || typedErr.Code != 400 {
		t.Fatalf("error code = %v, want 400", typedErr)
	}
}

// TestWriteProtoError_AttachesRequestIDMetadata provides functionality for TestWriteProtoError_AttachesRequestIDMetadata.
func TestWriteProtoError_AttachesRequestIDMetadata(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/any", nil)
	c.Set(RequestIDContextKey, "req-1")

	WriteProtoError(c, apperrors.BadRequest("BAD_REQUEST", "invalid"))

	if got := rec.Header().Get(RequestIDHeader); got != "req-1" {
		t.Fatalf("request id header = %q, want %q", got, "req-1")
	}

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	metadata, ok := body["metadata"].(map[string]any)
	if !ok {
		t.Fatalf("metadata missing in response: %v", body["metadata"])
	}
	if got := metadata["request_id"]; got != "req-1" {
		t.Fatalf("metadata.request_id = %v, want req-1", got)
	}
}

// TestBindProtoRequest_DefersValidationForPathRoutes provides functionality for TestBindProtoRequest_DefersValidationForPathRoutes.
func TestBindProtoRequest_DefersValidationForPathRoutes(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.POST("/items/:id", func(c *gin.Context) {
		businessPurpose := "bad"
		req := &auditV1.DataAccessAuditLog{
			BusinessPurpose: &businessPurpose,
		}

		if err := BindProtoRequest(c, req); err != nil {
			c.JSON(418, map[string]any{"stage": "body"})
			return
		}
		if err := BindProtoVars(c, req); err != nil {
			c.JSON(419, map[string]any{"stage": "vars"})
			return
		}
		c.Status(http.StatusNoContent)
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/items/123", nil)
	engine.ServeHTTP(rec, req)

	if rec.Code != 419 {
		t.Fatalf("status = %d, want 419 (validation should run at vars stage)", rec.Code)
	}
}
