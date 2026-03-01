package httptransport

import (
	"context"
	"testing"

	"github.com/tx7do/go-crud/viewer"
	auditV1 "redhare-admin/api/gen/go/audit/service/v1"
	identityV1 "redhare-admin/api/gen/go/identity/service/v1"
	appViewer "redhare-admin/pkg/entgo/viewer"
)

// TestDetachedRequestContextAddsSystemViewerWhenMissing provides functionality for TestDetachedRequestContextAddsSystemViewerWhenMissing.
func TestDetachedRequestContextAddsSystemViewerWhenMissing(t *testing.T) {
	t.Parallel()

	type contextKey string

	const key contextKey = "request-id"

	parent := context.WithValue(context.Background(), key, "req-123")
	ctx := detachedRequestContext(parent)

	if got := ctx.Value(key); got != "req-123" {
		t.Fatalf("context value = %v, want %q", got, "req-123")
	}

	vc, ok := viewer.FromContext(ctx)
	if !ok || vc == nil {
		t.Fatal("viewer context was not attached")
	}
	if !vc.IsSystemContext() {
		t.Fatal("viewer context should be system viewer")
	}
}

// TestDetachedRequestContextPreservesExistingViewer provides functionality for TestDetachedRequestContextPreservesExistingViewer.
func TestDetachedRequestContextPreservesExistingViewer(t *testing.T) {
	t.Parallel()

	userViewer := appViewer.NewUserViewer(7, 8, 9, "trace-id", identityV1.DataScope_ALL)
	ctx := detachedRequestContext(viewer.WithContext(context.Background(), userViewer))

	vc, ok := viewer.FromContext(ctx)
	if !ok || vc == nil {
		t.Fatal("viewer context was not preserved")
	}
	if vc.UserID() != 7 {
		t.Fatalf("viewer user id = %d, want %d", vc.UserID(), 7)
	}
	if vc.IsSystemContext() {
		t.Fatal("viewer context should not be replaced by system viewer")
	}
}

// TestShouldAuditRequestPath provides functionality for TestShouldAuditRequestPath.
func TestShouldAuditRequestPath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		path string
		want bool
	}{
		{path: "/admin/v1/users", want: true},
		{path: "/admin/v1/login", want: true},
		{path: "/admin/v1/api-audit-logs", want: false},
		{path: "/admin/v1/login-audit-logs", want: false},
		{path: "/admin/v1/swagger/index.html", want: false},
		{path: "/healthz", want: false},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.path, func(t *testing.T) {
			t.Parallel()
			if got := shouldAuditRequestPath(tt.path); got != tt.want {
				t.Fatalf("shouldAuditRequestPath(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}

// TestSanitizeAuditRequestBody provides functionality for TestSanitizeAuditRequestBody.
func TestSanitizeAuditRequestBody(t *testing.T) {
	t.Parallel()

	body := `{"username":"admin","password":"secret"}`

	if got := sanitizeAuditRequestBody("/admin/v1/login", body); got != "" {
		t.Fatalf("login request body = %q, want empty", got)
	}
	if got := sanitizeAuditRequestBody("/admin/v1/refresh-token", body); got != "" {
		t.Fatalf("refresh token request body = %q, want empty", got)
	}
	if got := sanitizeAuditRequestBody("/admin/v1/users", body); got != body {
		t.Fatalf("normal request body = %q, want %q", got, body)
	}
}

// TestResolveLoginAuditAction provides functionality for TestResolveLoginAuditAction.
func TestResolveLoginAuditAction(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		path       string
		statusCode int
		want       auditV1.LoginAuditLog_ActionType
	}{
		{
			name:       "login success",
			path:       "/admin/v1/login",
			statusCode: 200,
			want:       auditV1.LoginAuditLog_LOGIN,
		},
		{
			name:       "logout",
			path:       "/admin/v1/logout",
			statusCode: 200,
			want:       auditV1.LoginAuditLog_LOGOUT,
		},
		{
			name:       "refresh expired",
			path:       "/admin/v1/refresh-token",
			statusCode: 401,
			want:       auditV1.LoginAuditLog_SESSION_EXPIRED,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := resolveLoginAuditAction(tt.path, tt.statusCode); got != tt.want {
				t.Fatalf("resolveLoginAuditAction(%q, %d) = %v, want %v", tt.path, tt.statusCode, got, tt.want)
			}
		})
	}
}

// TestResolveLoginAuditStatus provides functionality for TestResolveLoginAuditStatus.
func TestResolveLoginAuditStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		success    bool
		statusCode int
		reason     string
		want       auditV1.LoginAuditLog_Status
	}{
		{
			name:       "success",
			success:    true,
			statusCode: 200,
			reason:     "",
			want:       auditV1.LoginAuditLog_SUCCESS,
		},
		{
			name:       "locked by status",
			success:    false,
			statusCode: 423,
			reason:     "",
			want:       auditV1.LoginAuditLog_LOCKED,
		},
		{
			name:       "partial by mfa",
			success:    false,
			statusCode: 401,
			reason:     "mfa required",
			want:       auditV1.LoginAuditLog_PARTIAL,
		},
		{
			name:       "failed",
			success:    false,
			statusCode: 401,
			reason:     "invalid password",
			want:       auditV1.LoginAuditLog_FAILED,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := resolveLoginAuditStatus(tt.success, tt.statusCode, tt.reason); got != tt.want {
				t.Fatalf("resolveLoginAuditStatus(%v, %d, %q) = %v, want %v", tt.success, tt.statusCode, tt.reason, got, tt.want)
			}
		})
	}
}
