package auth

import (
	"context"

	authenticationV1 "redhare-admin/api/gen/go/authentication/service/v1"
)

type ctxKey string

var (
	authClaimsContextKey = ctxKey("authn-claims")
)

// NewContext creates a new instance.
func NewContext(parent context.Context, claims *authenticationV1.UserTokenPayload) context.Context {
	return context.WithValue(parent, authClaimsContextKey, claims)
}

// FromContext provides functionality for FromContext.
func FromContext(ctx context.Context) (*authenticationV1.UserTokenPayload, error) {
	claims, ok := ctx.Value(authClaimsContextKey).(*authenticationV1.UserTokenPayload)
	if !ok {
		return nil, ErrMissingJwtToken
	}
	return claims, nil
}
