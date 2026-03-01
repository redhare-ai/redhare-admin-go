package httptransport

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	conf "redhare-admin/pkg/conf/v1"
)

var defaultCORSHeaders = []string{
	"Accept",
	"Accept-Language",
	"Authorization",
	"Content-Language",
	"Content-Type",
	"X-Tenant-ID",
	"X-Request-ID",
	"X-Requested-With",
}

var defaultCORSMethods = []string{
	http.MethodGet,
	http.MethodPost,
	http.MethodPut,
	http.MethodPatch,
	http.MethodDelete,
	http.MethodHead,
	http.MethodOptions,
}

func newCORSMiddleware(cfg *conf.Server_REST_CORS) gin.HandlerFunc {
	origins := dedupeStrings(cfg.GetOrigins(), func(v string) string { return v })
	methods := dedupeStrings(cfg.GetMethods(), strings.ToUpper)
	headers := dedupeStrings(cfg.GetHeaders(), strings.ToLower)

	if len(methods) == 0 {
		methods = defaultCORSMethods
	}
	if len(headers) == 0 {
		headers = defaultCORSHeaders
	}

	allowAllOrigins := len(origins) == 0
	allowedOriginSet := make(map[string]struct{}, len(origins))
	for _, origin := range origins {
		if origin == "*" {
			allowAllOrigins = true
			continue
		}
		allowedOriginSet[origin] = struct{}{}
	}

	allowMethods := strings.Join(methods, ", ")
	allowHeaders := strings.Join(headers, ", ")

	return func(c *gin.Context) {
		origin := strings.TrimSpace(c.GetHeader("Origin"))
		if origin == "" {
			c.Next()
			return
		}

		if allowAllOrigins {
			c.Header("Access-Control-Allow-Origin", "*")
		} else {
			if _, ok := allowedOriginSet[origin]; !ok {
				if c.Request.Method == http.MethodOptions {
					c.AbortWithStatus(http.StatusForbidden)
					return
				}
				c.Next()
				return
			}
			c.Header("Access-Control-Allow-Origin", origin)
			appendVaryHeader(c.Writer.Header(), "Origin")
		}

		c.Header("Access-Control-Allow-Methods", allowMethods)
		c.Header("Access-Control-Allow-Headers", allowHeaders)
		c.Header("Access-Control-Max-Age", "600")
		appendVaryHeader(c.Writer.Header(), "Access-Control-Request-Method")
		appendVaryHeader(c.Writer.Header(), "Access-Control-Request-Headers")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func dedupeStrings(values []string, normalize func(string) string) []string {
	if len(values) == 0 {
		return nil
	}

	out := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}

		key := value
		if normalize != nil {
			key = normalize(value)
			value = key
		}

		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, value)
	}
	return out
}

func appendVaryHeader(headers http.Header, key string) {
	if headers == nil || key == "" {
		return
	}

	current := headers.Get("Vary")
	if current == "" {
		headers.Set("Vary", key)
		return
	}

	for _, part := range strings.Split(current, ",") {
		if strings.EqualFold(strings.TrimSpace(part), key) {
			return
		}
	}
	headers.Set("Vary", current+", "+key)
}
