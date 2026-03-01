package httptransport

// audit_login.go — Login-specific audit logic: operator enrichment, JWT extraction,
// and login audit status/action resolution.

import (
	"context"
	"encoding/json"
	"strings"

	identityV1 "redhare-admin/api/gen/go/identity/service/v1"
	appJWT "redhare-admin/pkg/jwt"
	appAuth "redhare-admin/pkg/middleware/auth"

	gjwt "github.com/golang-jwt/jwt/v5"

	auditV1 "redhare-admin/api/gen/go/audit/service/v1"
)

func extractAuditOperator(ctx context.Context) (userID uint32, tenantID uint32, username string) {
	operator, err := appAuth.FromContext(ctx)
	if err != nil || operator == nil {
		return 0, 0, ""
	}

	return operator.GetUserId(), operator.GetTenantId(), strings.TrimSpace(operator.GetUsername())
}

func extractUsernameFromBody(body string) string {
	if strings.TrimSpace(body) == "" {
		return ""
	}

	var payload map[string]any
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		return ""
	}

	raw, ok := payload["username"]
	if !ok {
		return ""
	}

	name, ok := raw.(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(name)
}

func resolveAuditUsername(path, requestBody, username string) string {
	if v := strings.TrimSpace(username); v != "" {
		return v
	}

	if isLoginPath(path) {
		if v := extractUsernameFromBody(requestBody); v != "" {
			return v
		}
	}

	return "anonymous"
}

func enrichLoginAuditOperator(
	ctx context.Context,
	deps *AuditDeps,
	path string,
	requestBody string,
	responseBody string,
	userID uint32,
	tenantID uint32,
	username string,
) (uint32, uint32, string) {
	if !isLoginAuditPath(path) {
		return userID, tenantID, username
	}

	if payload := resolveLoginAuditPayloadFromResponse(responseBody); payload != nil {
		if payload.GetUserId() > 0 {
			userID = payload.GetUserId()
		}
		if payload.GetTenantId() > 0 {
			tenantID = payload.GetTenantId()
		}
		if name := strings.TrimSpace(payload.GetUsername()); name != "" {
			username = name
		}
	}

	if deps == nil || deps.UserService == nil {
		return userID, tenantID, username
	}

	lookupUsername := strings.TrimSpace(username)
	if lookupUsername == "" || lookupUsername == "anonymous" {
		lookupUsername = extractUsernameFromBody(requestBody)
	}
	if lookupUsername == "" {
		return userID, tenantID, username
	}

	lookupCtx := detachedRequestContext(ctx)
	user, err := deps.UserService.Get(lookupCtx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Username{Username: lookupUsername},
	})
	if err != nil || user == nil {
		return userID, tenantID, username
	}

	if userID == 0 {
		userID = user.GetId()
	}
	if tenantID == 0 {
		tenantID = user.GetTenantId()
	}
	if strings.TrimSpace(username) == "" || username == "anonymous" {
		username = strings.TrimSpace(user.GetUsername())
	}

	return userID, tenantID, username
}

type identityAwareLoginPayload struct {
	userID   uint32
	tenantID uint32
	username string
}

// GetTenantId implements the GetTenantId method.
func (p *identityAwareLoginPayload) GetTenantId() uint32 {
	if p == nil {
		return 0
	}
	return p.tenantID
}

// GetUserId implements the GetUserId method.
func (p *identityAwareLoginPayload) GetUserId() uint32 {
	if p == nil {
		return 0
	}
	return p.userID
}

// GetUsername implements the GetUsername method.
func (p *identityAwareLoginPayload) GetUsername() string {
	if p == nil {
		return ""
	}
	return p.username
}

func resolveLoginAuditPayloadFromResponse(responseBody string) *identityAwareLoginPayload {
	accessToken := extractAccessTokenFromAuditResponse(responseBody)
	if accessToken == "" {
		return nil
	}

	parser := gjwt.NewParser()
	claims := gjwt.MapClaims{}
	if _, _, err := parser.ParseUnverified(accessToken, claims); err != nil {
		return nil
	}

	payload, err := appJWT.NewUserTokenPayloadWithJwtMapClaims(claims)
	if err != nil || payload == nil {
		return nil
	}

	return &identityAwareLoginPayload{
		userID:   payload.GetUserId(),
		tenantID: payload.GetTenantId(),
		username: payload.GetUsername(),
	}
}

func extractAccessTokenFromAuditResponse(responseBody string) string {
	if strings.TrimSpace(responseBody) == "" {
		return ""
	}

	var payload map[string]any
	if err := json.Unmarshal([]byte(responseBody), &payload); err != nil {
		return ""
	}

	raw, ok := payload["access_token"]
	if !ok {
		raw, ok = payload["accessToken"]
		if !ok {
			return ""
		}
	}

	token, ok := raw.(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(token)
}

func resolveLoginAuditAction(path string, statusCode int) auditV1.LoginAuditLog_ActionType {
	if strings.HasSuffix(path, "/logout") {
		return auditV1.LoginAuditLog_LOGOUT
	}
	if strings.HasSuffix(path, "/refresh-token") && statusCode == 401 {
		return auditV1.LoginAuditLog_SESSION_EXPIRED
	}
	return auditV1.LoginAuditLog_LOGIN
}

func resolveLoginAuditMethod(path string) auditV1.LoginAuditLog_LoginMethod {
	if strings.HasSuffix(path, "/login") {
		return auditV1.LoginAuditLog_PASSWORD
	}
	return auditV1.LoginAuditLog_LOGIN_METHOD_UNSPECIFIED
}

func resolveLoginAuditStatus(success bool, statusCode int, reason string) auditV1.LoginAuditLog_Status {
	if success {
		return auditV1.LoginAuditLog_SUCCESS
	}

	normalized := strings.ToLower(strings.TrimSpace(reason))
	if statusCode == 423 || strings.Contains(normalized, "locked") || strings.Contains(normalized, "lock") {
		return auditV1.LoginAuditLog_LOCKED
	}
	if strings.Contains(normalized, "mfa") || strings.Contains(normalized, "otp") || strings.Contains(normalized, "two-factor") {
		return auditV1.LoginAuditLog_PARTIAL
	}
	return auditV1.LoginAuditLog_FAILED
}
