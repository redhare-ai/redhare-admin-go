package httptransport

// audit_geo.go — IP address resolution and geo-location extraction for audit logs.

import (
	"net"
	"strings"

	auditV1 "redhare-admin/api/gen/go/audit/service/v1"

	"github.com/gin-gonic/gin"
)

func resolveAuditIPAddress(c *gin.Context) string {
	if c == nil || c.Request == nil {
		return "0.0.0.0"
	}

	ipAddress := strings.TrimSpace(c.ClientIP())
	if ipAddress == "" {
		ipAddress = extractHostFromRemoteAddr(c.Request.RemoteAddr)
	}
	if strings.TrimSpace(ipAddress) == "" {
		return "0.0.0.0"
	}

	return strings.TrimSpace(ipAddress)
}

func extractHostFromRemoteAddr(remoteAddr string) string {
	remoteAddr = strings.TrimSpace(remoteAddr)
	if remoteAddr == "" {
		return ""
	}

	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		return remoteAddr
	}
	return strings.TrimSpace(host)
}

func buildAuditGeoLocation(c *gin.Context, ipAddress string) *auditV1.GeoLocation {
	if c == nil || c.Request == nil {
		return nil
	}

	geo := &auditV1.GeoLocation{}
	hasData := false

	if v := firstNonEmptyHeader(c,
		"CF-IPCountry",
		"X-Country-Code",
		"X-Geo-Country",
	); v != "" {
		geo.CountryCode = maybeStringPtr(v)
		hasData = true
	}

	if v := firstNonEmptyHeader(c,
		"X-Region",
		"X-Geo-Region",
		"CF-Region",
	); v != "" {
		geo.Province = maybeStringPtr(v)
		hasData = true
	}

	if v := firstNonEmptyHeader(c,
		"X-City",
		"X-Geo-City",
		"CF-IPCity",
	); v != "" {
		geo.City = maybeStringPtr(v)
		hasData = true
	}

	if v := firstNonEmptyHeader(c,
		"X-ISP",
		"X-Geo-ISP",
	); v != "" {
		geo.Isp = maybeStringPtr(v)
		hasData = true
	}

	if !hasData {
		return nil
	}
	return geo
}

func firstNonEmptyHeader(c *gin.Context, keys ...string) string {
	if c == nil || c.Request == nil {
		return ""
	}
	for _, key := range keys {
		if v := strings.TrimSpace(c.GetHeader(key)); v != "" {
			return v
		}
	}
	return ""
}
