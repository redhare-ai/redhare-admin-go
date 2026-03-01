package auth

import (
	"context"

	authenticationV1 "redhare-admin/api/gen/go/authentication/service/v1"
)

// AccessTokenChecker defines access token validation behavior.
type AccessTokenChecker interface {
	IsValidAccessToken(ctx context.Context, accessToken string, skipRedis bool) (valid bool, payload *authenticationV1.UserTokenPayload)
	IsBlockedAccessToken(ctx context.Context, accessToken string) (blocked bool)
}

// AccessTokenCheckerFunc defines the data structure.
type AccessTokenCheckerFunc func(ctx context.Context, accessToken string, skipRedis bool) (bool, *authenticationV1.UserTokenPayload)

// IsValidAccessToken implements the IsValidAccessToken method.
func (f AccessTokenCheckerFunc) IsValidAccessToken(ctx context.Context, accessToken string, skipRedis bool) (bool, *authenticationV1.UserTokenPayload) {
	return f(ctx, accessToken, skipRedis)
}

// AccessTokenBlockerFunc defines the data structure.
type AccessTokenBlockerFunc func(ctx context.Context, accessToken string) bool

// IsBlockedAccessToken implements the IsBlockedAccessToken method.
func (f AccessTokenBlockerFunc) IsBlockedAccessToken(ctx context.Context, accessToken string) bool {
	return f(ctx, accessToken)
}

type composedChecker struct {
	valid   AccessTokenCheckerFunc
	blocker AccessTokenBlockerFunc
}

// NewAccessTokenCheckerFromFuncs creates a new instance.
func NewAccessTokenCheckerFromFuncs(valid AccessTokenCheckerFunc, blocker AccessTokenBlockerFunc) AccessTokenChecker {
	return &composedChecker{
		valid:   valid,
		blocker: blocker,
	}
}

// IsValidAccessToken implements the IsValidAccessToken method.
func (c *composedChecker) IsValidAccessToken(ctx context.Context, accessToken string, skipRedis bool) (bool, *authenticationV1.UserTokenPayload) {
	if c.valid == nil {
		return true, nil
	}
	return c.valid(ctx, accessToken, skipRedis)
}

// IsBlockedAccessToken implements the IsBlockedAccessToken method.
func (c *composedChecker) IsBlockedAccessToken(ctx context.Context, accessToken string) bool {
	if c.blocker == nil {
		return false
	}
	return c.blocker(ctx, accessToken)
}
