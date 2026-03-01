package httptransport

// audit_device.go — User-agent parsing for device info in audit logs.

import (
	"strings"

	auditV1 "redhare-admin/api/gen/go/audit/service/v1"

	"github.com/gin-gonic/gin"
)

func buildAuditDeviceInfo(c *gin.Context, userAgent string) *auditV1.DeviceInfo {
	userAgent = strings.TrimSpace(userAgent)
	uaLower := strings.ToLower(userAgent)

	osName, osVersion := detectAuditOS(uaLower, userAgent)
	browserName, browserVersion := detectAuditBrowser(uaLower, userAgent)
	platform := detectAuditPlatform(uaLower)

	clientID := ""
	clientName := ""
	if c != nil {
		clientID = strings.TrimSpace(c.GetHeader("X-Client-Id"))
		clientName = strings.TrimSpace(c.GetHeader("X-Client-Name"))
		if platformHint := strings.Trim(strings.TrimSpace(c.GetHeader("Sec-CH-UA-Platform")), "\""); platformHint != "" {
			platform = platformHint
		}
	}

	return &auditV1.DeviceInfo{
		UserAgent:      maybeStringPtr(defaultAuditText(userAgent, "Unknown")),
		Platform:       maybeStringPtr(defaultAuditText(platform, "Unknown")),
		BrowserName:    maybeStringPtr(defaultAuditText(browserName, "Unknown")),
		BrowserVersion: maybeStringPtr(defaultAuditText(browserVersion, "Unknown")),
		OsName:         maybeStringPtr(defaultAuditText(osName, "Unknown")),
		OsVersion:      maybeStringPtr(defaultAuditText(osVersion, "Unknown")),
		ClientId:       maybeStringPtr(clientID),
		ClientName:     maybeStringPtr(clientName),
	}
}

func detectAuditPlatform(uaLower string) string {
	switch {
	case strings.Contains(uaLower, "iphone") || strings.Contains(uaLower, "ipad"):
		return "iOS"
	case strings.Contains(uaLower, "android"):
		return "Android"
	case strings.Contains(uaLower, "macintosh") || strings.Contains(uaLower, "mac os"):
		return "macOS"
	case strings.Contains(uaLower, "windows"):
		return "Windows"
	case strings.Contains(uaLower, "linux"):
		return "Linux"
	case strings.Contains(uaLower, "cros"):
		return "ChromeOS"
	default:
		return ""
	}
}

func detectAuditOS(uaLower, ua string) (name string, version string) {
	switch {
	case strings.Contains(uaLower, "windows"):
		return "Windows", extractVersionFromUA(ua, "Windows NT")
	case strings.Contains(uaLower, "mac os x") || strings.Contains(uaLower, "macos"):
		return "macOS", extractVersionFromUA(ua, "Mac OS X")
	case strings.Contains(uaLower, "iphone os") || strings.Contains(uaLower, "cpu os"):
		return "iOS", extractVersionFromUA(ua, "iPhone OS")
	case strings.Contains(uaLower, "android"):
		return "Android", extractVersionFromUA(ua, "Android")
	case strings.Contains(uaLower, "linux"):
		return "Linux", ""
	case strings.Contains(uaLower, "cros"):
		return "ChromeOS", ""
	default:
		return "", ""
	}
}

func detectAuditBrowser(uaLower, ua string) (name string, version string) {
	switch {
	case strings.Contains(uaLower, "edg/"):
		return "Edge", extractVersionFromUA(ua, "Edg/")
	case strings.Contains(uaLower, "opr/") || strings.Contains(uaLower, "opera"):
		return "Opera", extractVersionFromUA(ua, "OPR/")
	case strings.Contains(uaLower, "chrome/") && !strings.Contains(uaLower, "chromium"):
		return "Chrome", extractVersionFromUA(ua, "Chrome/")
	case strings.Contains(uaLower, "firefox/"):
		return "Firefox", extractVersionFromUA(ua, "Firefox/")
	case strings.Contains(uaLower, "safari/") && !strings.Contains(uaLower, "chrome"):
		return "Safari", extractVersionFromUA(ua, "Version/")
	default:
		return "", ""
	}
}

func extractVersionFromUA(ua, token string) string {
	ua = strings.TrimSpace(ua)
	token = strings.TrimSpace(token)
	if ua == "" || token == "" {
		return ""
	}

	idx := strings.Index(ua, token)
	if idx < 0 {
		return ""
	}

	start := idx + len(token)
	if start >= len(ua) {
		return ""
	}
	if ua[start] == ' ' || ua[start] == '/' {
		start++
	}
	if start >= len(ua) {
		return ""
	}

	end := start
	for end < len(ua) {
		ch := ua[end]
		if (ch >= '0' && ch <= '9') || ch == '.' || ch == '_' {
			end++
		} else {
			break
		}
	}

	if end == start {
		return ""
	}
	return strings.ReplaceAll(ua[start:end], "_", ".")
}
