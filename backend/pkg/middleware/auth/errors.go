package auth

import errors "redhare-admin/pkg/apperrors"

const (
	reason string = "UNAUTHORIZED"
)

var (
	ErrWrongContext        = errors.Unauthorized(reason, "wrong context for middleware")
	ErrMissingBearerToken  = errors.Unauthorized(reason, "missing bearer token")
	ErrValidateTokenFailed = errors.Unauthorized(reason, "validate token failed")

	ErrMissingJwtToken                 = errors.Unauthorized(reason, "no jwt token in context")
	ErrExtractUserInfoFailed           = errors.Unauthorized(reason, "extract user info failed")
	ErrExtractSubjectFailed            = errors.Unauthorized(reason, "extract subject failed")
	ErrAccessTokenExpired              = errors.Unauthorized(reason, "access token expired")
	ErrAccessTokenCheckerNotConfigured = errors.Unauthorized(reason, "access token checker is not configured")

	ErrInvalidTenantID          = errors.BadRequest(reason, "invalid X-Tenant-ID header format")
	ErrUnauthorizedTenantAccess = errors.Forbidden(reason, "unauthorized access to requested tenant context")
	ErrTenantUnavailable        = errors.Forbidden(reason, "tenant is unavailable")
)
