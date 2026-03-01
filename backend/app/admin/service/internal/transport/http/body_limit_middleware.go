package httptransport

// body_limit_middleware.go — Request body size limiting middleware.

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"redhare-admin/app/admin/service/internal/transport/httpx"
	kerrors "redhare-admin/pkg/apperrors"
)

const (
	// defaultMaxBodySize is 10 MB — enough for JSON payloads and small uploads.
	// File uploads use multipart streaming and bypass this limit via transfer routes.
	defaultMaxBodySize int64 = 10 << 20
)

// newBodyLimitMiddleware caps the request body size to prevent OOM from
// excessively large payloads. Returns 413 Payload Too Large if exceeded.
func newBodyLimitMiddleware(maxBytes int64) gin.HandlerFunc {
	if maxBytes <= 0 {
		maxBytes = defaultMaxBodySize
	}

	return func(c *gin.Context) {
		if c.Request.Body == nil {
			c.Next()
			return
		}

		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)

		c.Next()

		// Check if the body was too large (MaxBytesReader sets this).
		if c.Request.Body != nil {
			if err := c.Request.Body.Close(); err != nil {
				if err.Error() == "http: request body too large" {
					c.Abort()
					httpx.WriteProtoError(c, kerrors.New(
						http.StatusRequestEntityTooLarge,
						"PAYLOAD_TOO_LARGE",
						"request body exceeds maximum allowed size",
					))
					return
				}
			}
		}
	}
}
