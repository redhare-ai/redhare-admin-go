package httptransport

import (
	"runtime/debug"
	"strings"

	kerrors "redhare-admin/pkg/apperrors"
	log "redhare-admin/pkg/applog"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"redhare-admin/app/admin/service/internal/transport/httpx"
)

func newRequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := strings.TrimSpace(c.GetHeader(httpx.RequestIDHeader))
		if requestID == "" {
			requestID = uuid.NewString()
		}

		c.Set(httpx.RequestIDContextKey, requestID)
		c.Header(httpx.RequestIDHeader, requestID)
		c.Next()
	}
}

// newRecoveryMiddleware catches panics and returns a structured proto error
// while logging the full stack trace for debugging.
func newRecoveryMiddleware(logger *log.Helper) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				stack := string(debug.Stack())
				if logger != nil {
					logger.Errorf("[HTTP] panic recovered path=%s error=%v\n%s",
						c.FullPath(), recovered, stack)
				}
				if !c.Writer.Written() {
					httpx.WriteProtoError(c, kerrors.Internal("INTERNAL_SERVER_ERROR", "internal server error"))
				}
				c.Abort()
			}
		}()
		c.Next()
	}
}

// newUnhandledErrorMiddleware catches any Gin errors that were not handled by
// route handlers and converts them to structured proto error responses.
func newUnhandledErrorMiddleware(logger *log.Helper) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if c.Writer.Written() || len(c.Errors) == 0 {
			return
		}

		lastErr := c.Errors.Last()
		if lastErr == nil || lastErr.Err == nil {
			return
		}

		if logger != nil {
			logger.Warnf("[HTTP] unhandled error path=%s error=%v", c.FullPath(), lastErr.Err)
		}

		httpx.WriteProtoError(c, lastErr.Err)
		c.Abort()
	}
}
