package httptransport

// audit_middleware.go — Core audit middleware: request interception, body capture,
// audit bundle construction, and async dispatch.

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	auditV1 "redhare-admin/api/gen/go/audit/service/v1"
	"redhare-admin/app/admin/service/internal/transport/httpx"
	log "redhare-admin/pkg/applog"
	appViewer "redhare-admin/pkg/entgo/viewer"

	"github.com/gin-gonic/gin"
	"github.com/tx7do/go-crud/viewer"

	"github.com/tx7do/go-utils/trans"
)

const (
	maxAuditBodyLength = 4096
	auditWriteTimeout  = 3 * time.Second
)

type auditWriteBundle struct {
	apiRequest        *auditV1.CreateApiAuditLogRequest
	dataAccessRequest *auditV1.CreateDataAccessAuditLogRequest
	operationRequest  *auditV1.CreateOperationAuditLogRequest
	permissionRequest *auditV1.CreatePermissionAuditLogRequest
	loginRequest      *auditV1.CreateLoginAuditLogRequest
}

type auditBodyWriter struct {
	gin.ResponseWriter
	body bytes.Buffer
}

// Write implements the Write method.
func (w *auditBodyWriter) Write(data []byte) (int, error) {
	_, _ = w.body.Write(data)
	return w.ResponseWriter.Write(data)
}

// WriteString implements the WriteString method.
func (w *auditBodyWriter) WriteString(s string) (int, error) {
	_, _ = w.body.WriteString(s)
	return w.ResponseWriter.WriteString(s)
}

func newAuditLogMiddleware(deps *AuditDeps, logger *log.Helper) gin.HandlerFunc {
	return func(c *gin.Context) {
		if strings.EqualFold(c.Request.Method, http.MethodOptions) {
			c.Next()
			return
		}

		rawPath := strings.TrimSpace(c.Request.URL.Path)
		if !shouldAuditRequestPath(rawPath) {
			c.Next()
			return
		}

		requestBody := readAndRestoreRequestBody(c)
		requestHeaders := marshalAuditHeaders(c.Request.Header)

		writer := &auditBodyWriter{ResponseWriter: c.Writer}
		c.Writer = writer

		startedAt := time.Now()
		c.Next()

		statusCode := c.Writer.Status()
		if statusCode <= 0 {
			statusCode = http.StatusOK
		}
		success := statusCode < http.StatusBadRequest
		latencyMs := uint32(max(0, time.Since(startedAt).Milliseconds()))

		path := strings.TrimSpace(c.FullPath())
		if path == "" {
			path = rawPath
		}
		requestURI := strings.TrimSpace(c.Request.RequestURI)
		if requestURI == "" {
			requestURI = rawPath
		}

		requestID := strings.TrimSpace(c.GetString(httpx.RequestIDContextKey))
		ipAddress := resolveAuditIPAddress(c)
		userAgent := strings.TrimSpace(c.Request.UserAgent())
		referer := strings.TrimSpace(c.Request.Referer())
		responseBody := limitAuditText(writer.body.String())
		reason := resolveAuditReason(c, statusCode, responseBody)

		ctx := c.Request.Context()
		userID, tenantID, username := extractAuditOperator(ctx)
		username = resolveAuditUsername(path, requestBody, username)
		userID, tenantID, username = enrichLoginAuditOperator(
			ctx, deps, path, requestBody, responseBody,
			userID, tenantID, username,
		)

		resourceType := auditResourceType(path)
		resourceID := auditResourceID(c)

		deviceInfo := buildAuditDeviceInfo(c, userAgent)
		geoLocation := buildAuditGeoLocation(c, ipAddress)

		bundle := &auditWriteBundle{}
		if deps != nil && deps.ApiAuditLogService != nil {
			bundle.apiRequest = &auditV1.CreateApiAuditLogRequest{
				Data: &auditV1.ApiAuditLog{
					TenantId:      maybeUint32Ptr(tenantID),
					UserId:        maybeUint32Ptr(userID),
					Username:      maybeStringPtr(username),
					IpAddress:     maybeStringPtr(ipAddress),
					GeoLocation:   geoLocation,
					DeviceInfo:    deviceInfo,
					Referer:       maybeStringPtr(referer),
					HttpMethod:    maybeStringPtr(c.Request.Method),
					Path:          maybeStringPtr(path),
					RequestUri:    maybeStringPtr(requestURI),
					RequestId:     maybeStringPtr(requestID),
					LatencyMs:     trans.Ptr(latencyMs),
					Success:       trans.Ptr(success),
					StatusCode:    trans.Ptr(uint32(statusCode)),
					Reason:        maybeStringPtr(reason),
					RequestHeader: maybeStringPtr(requestHeaders),
					RequestBody:   maybeStringPtr(sanitizeAuditRequestBody(path, requestBody)),
					Response:      maybeStringPtr(responseBody),
				},
			}
		}

		if deps != nil && deps.DataAccessAuditLogService != nil {
			bundle.dataAccessRequest = &auditV1.CreateDataAccessAuditLogRequest{
				Data: &auditV1.DataAccessAuditLog{
					TenantId:        maybeUint32Ptr(tenantID),
					UserId:          maybeUint32Ptr(userID),
					Username:        maybeStringPtr(username),
					IpAddress:       maybeStringPtr(ipAddress),
					RequestId:       maybeStringPtr(requestID),
					DataSource:      trans.Ptr("http_api"),
					TableName:       maybeStringPtr(resourceType),
					DataId:          maybeStringPtr(resourceID),
					AccessType:      trans.Ptr(toDataAccessType(c.Request.Method)),
					LatencyMs:       trans.Ptr(latencyMs),
					Success:         trans.Ptr(success),
					BusinessPurpose: maybeStringPtr(path),
					DbUser:          maybeStringPtr(username),
				},
			}
		}

		if deps != nil && deps.OperationAuditLogService != nil && shouldWriteOperationLog(c.Request.Method) {
			bundle.operationRequest = &auditV1.CreateOperationAuditLogRequest{
				Data: &auditV1.OperationAuditLog{
					TenantId:      maybeUint32Ptr(tenantID),
					UserId:        maybeUint32Ptr(userID),
					Username:      maybeStringPtr(username),
					ResourceType:  maybeStringPtr(resourceType),
					ResourceId:    maybeStringPtr(resourceID),
					Action:        trans.Ptr(toOperationActionType(c.Request.Method)),
					RequestId:     maybeStringPtr(requestID),
					Success:       trans.Ptr(success),
					FailureReason: maybeStringPtr(reason),
					IpAddress:     maybeStringPtr(ipAddress),
					GeoLocation:   geoLocation,
				},
			}
		}

		if deps != nil && deps.PermissionAuditLogService != nil && isPermissionPath(path) && shouldWriteOperationLog(c.Request.Method) {
			bundle.permissionRequest = &auditV1.CreatePermissionAuditLogRequest{
				Data: &auditV1.PermissionAuditLog{
					TenantId:   maybeUint32Ptr(tenantID),
					OperatorId: maybeUint32Ptr(userID),
					TargetType: maybeStringPtr(resourceType),
					TargetId:   maybeStringPtr(resourceID),
					Action:     trans.Ptr(toPermissionActionType(c.Request.Method)),
					IpAddress:  maybeStringPtr(ipAddress),
					RequestId:  maybeStringPtr(requestID),
					Reason:     maybeStringPtr(reason),
				},
			}
		}

		if deps != nil && deps.LoginAuditLogService != nil && isLoginAuditPath(path) {
			actionType := resolveLoginAuditAction(path, statusCode)
			status := resolveLoginAuditStatus(success, statusCode, reason)
			loginMethod := resolveLoginAuditMethod(path)
			var lmPtr *auditV1.LoginAuditLog_LoginMethod
			if loginMethod != auditV1.LoginAuditLog_LOGIN_METHOD_UNSPECIFIED {
				lmPtr = trans.Ptr(loginMethod)
			}
			bundle.loginRequest = &auditV1.CreateLoginAuditLogRequest{
				Data: &auditV1.LoginAuditLog{
					TenantId:      maybeUint32Ptr(tenantID),
					UserId:        maybeUint32Ptr(userID),
					Username:      maybeStringPtr(username),
					IpAddress:     maybeStringPtr(ipAddress),
					GeoLocation:   geoLocation,
					DeviceInfo:    deviceInfo,
					RequestId:     maybeStringPtr(requestID),
					ActionType:    trans.Ptr(actionType),
					Status:        trans.Ptr(status),
					FailureReason: maybeStringPtr(reason),
					LoginMethod:   lmPtr,
				},
			}
		}

		writeAuditBundleAsync(detachedRequestContext(ctx), deps, logger, path, bundle)
	}
}

func detachedRequestContext(ctx context.Context) context.Context {
	if ctx == nil {
		return appViewer.NewSystemViewerContext(context.Background())
	}
	ctx = context.WithoutCancel(ctx)
	if _, exist := viewer.FromContext(ctx); !exist {
		return appViewer.NewSystemViewerContext(ctx)
	}
	return ctx
}

func readAndRestoreRequestBody(c *gin.Context) string {
	if c == nil || c.Request == nil || c.Request.Body == nil {
		return ""
	}

	contentType := strings.ToLower(strings.TrimSpace(c.GetHeader("Content-Type")))
	if strings.HasPrefix(contentType, "multipart/form-data") {
		return ""
	}

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return ""
	}
	c.Request.Body = io.NopCloser(bytes.NewBuffer(body))

	return limitAuditText(string(body))
}

func marshalAuditHeaders(header http.Header) string {
	if len(header) == 0 {
		return ""
	}

	safe := map[string]string{}
	for key, values := range header {
		if len(values) == 0 {
			continue
		}

		if strings.EqualFold(key, "Authorization") || strings.EqualFold(key, "Cookie") {
			safe[key] = "***"
			continue
		}

		safe[key] = strings.Join(values, ",")
	}

	buf, err := json.Marshal(safe)
	if err != nil {
		return ""
	}
	return limitAuditText(string(buf))
}
