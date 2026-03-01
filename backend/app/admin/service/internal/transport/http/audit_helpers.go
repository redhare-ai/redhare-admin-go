package httptransport

// audit_helpers.go — Small utility functions shared across audit files:
// path classification, action type mapping, resource extraction, text helpers.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	auditV1 "redhare-admin/api/gen/go/audit/service/v1"

	"github.com/gin-gonic/gin"
	"github.com/tx7do/go-utils/trans"
)

func shouldAuditRequestPath(path string) bool {
	if !strings.HasPrefix(path, "/admin/v1") {
		return false
	}

	skipPrefixes := []string{
		"/admin/v1/swagger",
		"/admin/v1/permission-audit-logs",
		"/admin/v1/login-audit-logs",
		"/admin/v1/api-audit-logs",
		"/admin/v1/operation-audit-logs",
		"/admin/v1/data-access-audit-logs",
		"/admin/v1/policy-evaluation-logs",
	}
	for _, prefix := range skipPrefixes {
		if strings.HasPrefix(path, prefix) {
			return false
		}
	}

	return true
}

func resolveAuditReason(c *gin.Context, statusCode int, responseBody string) string {
	if c != nil && len(c.Errors) > 0 {
		if last := c.Errors.Last(); last != nil && last.Err != nil {
			return limitAuditText(last.Err.Error())
		}
	}

	if statusCode >= http.StatusBadRequest {
		if msg := extractMessageField(responseBody); msg != "" {
			return limitAuditText(msg)
		}
		return http.StatusText(statusCode)
	}

	return ""
}

func extractMessageField(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return ""
	}

	if msg, ok := payload["message"].(string); ok {
		return strings.TrimSpace(msg)
	}
	if msg, ok := payload["error"].(string); ok {
		return strings.TrimSpace(msg)
	}
	return ""
}

func sanitizeAuditRequestBody(path, body string) string {
	if strings.TrimSpace(body) == "" {
		return ""
	}
	if isLoginPath(path) || isRefreshTokenPath(path) {
		return ""
	}
	return body
}

func isLoginPath(path string) bool {
	return strings.HasSuffix(path, "/login")
}

func isRefreshTokenPath(path string) bool {
	return strings.HasSuffix(path, "/refresh-token")
}

func isLoginAuditPath(path string) bool {
	return strings.HasSuffix(path, "/login") ||
		strings.HasSuffix(path, "/logout") ||
		strings.HasSuffix(path, "/refresh-token")
}

func isPermissionPath(path string) bool {
	keywords := []string{"/roles", "/permissions", "/permission-groups"}
	for _, keyword := range keywords {
		if strings.Contains(path, keyword) {
			return true
		}
	}
	return false
}

func shouldWriteOperationLog(method string) bool {
	switch strings.ToUpper(strings.TrimSpace(method)) {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func toOperationActionType(method string) auditV1.OperationAuditLog_ActionType {
	switch strings.ToUpper(strings.TrimSpace(method)) {
	case http.MethodPost:
		return auditV1.OperationAuditLog_CREATE
	case http.MethodPut, http.MethodPatch:
		return auditV1.OperationAuditLog_UPDATE
	case http.MethodDelete:
		return auditV1.OperationAuditLog_DELETE
	case http.MethodGet:
		return auditV1.OperationAuditLog_READ
	default:
		return auditV1.OperationAuditLog_OTHER
	}
}

func toPermissionActionType(method string) auditV1.PermissionAuditLog_ActionType {
	switch strings.ToUpper(strings.TrimSpace(method)) {
	case http.MethodPost:
		return auditV1.PermissionAuditLog_CREATE
	case http.MethodPut, http.MethodPatch:
		return auditV1.PermissionAuditLog_UPDATE
	case http.MethodDelete:
		return auditV1.PermissionAuditLog_DELETE
	default:
		return auditV1.PermissionAuditLog_OTHER
	}
}

func toDataAccessType(method string) auditV1.DataAccessAuditLog_AccessType {
	switch strings.ToUpper(strings.TrimSpace(method)) {
	case http.MethodGet:
		return auditV1.DataAccessAuditLog_VIEW
	case http.MethodPost:
		return auditV1.DataAccessAuditLog_INSERT
	case http.MethodPut, http.MethodPatch:
		return auditV1.DataAccessAuditLog_UPDATE
	case http.MethodDelete:
		return auditV1.DataAccessAuditLog_DELETE
	default:
		return auditV1.DataAccessAuditLog_OTHER
	}
}

func auditResourceType(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}

	trimmed := strings.TrimPrefix(path, "/")
	parts := strings.Split(trimmed, "/")
	if len(parts) >= 3 {
		return strings.TrimSpace(parts[2])
	}
	if len(parts) > 0 {
		return strings.TrimSpace(parts[len(parts)-1])
	}
	return ""
}

func auditResourceID(c *gin.Context) string {
	if c == nil {
		return ""
	}

	for _, p := range c.Params {
		if p.Value == "" {
			continue
		}
		if strings.HasPrefix(strings.ToLower(p.Key), "id") || strings.HasSuffix(strings.ToLower(p.Key), "id") {
			return strings.TrimSpace(p.Value)
		}
	}

	id := strings.TrimSpace(c.Param("id"))
	if id != "" {
		return id
	}

	return ""
}

func defaultAuditText(value, fallback string) string {
	if v := strings.TrimSpace(value); v != "" {
		return v
	}
	return fallback
}

func maybeUint32Ptr(v uint32) *uint32 {
	if v == 0 {
		return nil
	}
	return trans.Ptr(v)
}

func maybeStringPtr(v string) *string {
	v = strings.TrimSpace(v)
	if v == "" {
		return nil
	}
	return trans.Ptr(v)
}

func limitAuditText(s string) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxAuditBodyLength {
		return s
	}
	return strings.TrimSpace(fmt.Sprintf("%s...(truncated)", s[:maxAuditBodyLength]))
}
