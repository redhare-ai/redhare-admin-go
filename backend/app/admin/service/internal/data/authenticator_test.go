package data

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	authenticationV1 "redhare-admin/api/gen/go/authentication/service/v1"
	identityV1 "redhare-admin/api/gen/go/identity/service/v1"
	"redhare-admin/pkg/applog"
	"redhare-admin/pkg/bootstrap"
	conf "redhare-admin/pkg/conf/v1"
)

// TestAuthenticator_AuthenticateAndRefreshLifecycle provides functionality for TestAuthenticator_AuthenticateAndRefreshLifecycle.
func TestAuthenticator_AuthenticateAndRefreshLifecycle(t *testing.T) {
	t.Parallel()

	ctx, authenticator, _, cleanup := newTestAuthenticator(t)
	defer cleanup()

	const userID uint32 = 42

	payload, accessToken, refreshToken := issueStoredTokenPair(t, ctx, authenticator, authenticationV1.ClientType_admin, userID)

	resp, err := authenticator.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		Token:         accessToken,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
		ClientType:    authenticationV1.ClientType_admin,
	})
	if err != nil {
		t.Fatalf("Authenticate() error = %v, want nil", err)
	}
	if resp == nil || !resp.GetIsValid() {
		t.Fatalf("Authenticate() response = %+v, want valid response", resp)
	}
	if resp.GetPayload().GetUserId() != userID {
		t.Fatalf("payload user id = %d, want %d", resp.GetPayload().GetUserId(), userID)
	}
	if resp.GetPayload().GetJti() != payload.GetJti() {
		t.Fatalf("payload jti = %q, want %q", resp.GetPayload().GetJti(), payload.GetJti())
	}

	resolvedUserID, resolvedJTI, err := authenticator.ResolveRefreshToken(
		ctx,
		authenticationV1.ClientType_admin,
		0,
		refreshToken,
	)
	if err != nil {
		t.Fatalf("ResolveRefreshToken() error = %v, want nil", err)
	}
	if resolvedUserID != userID {
		t.Fatalf("resolved user id = %d, want %d", resolvedUserID, userID)
	}
	if resolvedJTI != payload.GetJti() {
		t.Fatalf("resolved jti = %q, want %q", resolvedJTI, payload.GetJti())
	}

	if err := authenticator.VerifyRefreshToken(
		ctx,
		authenticationV1.ClientType_admin,
		resolvedUserID,
		resolvedJTI,
		refreshToken,
	); err != nil {
		t.Fatalf("VerifyRefreshToken() error = %v, want nil", err)
	}

	resp, err = authenticator.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		Token:         accessToken,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
		ClientType:    authenticationV1.ClientType_admin,
	})
	if err == nil {
		t.Fatal("Authenticate() should fail after refresh token revokes the old access token")
	}
	if resp == nil || resp.GetIsValid() {
		t.Fatalf("Authenticate() response after revoke = %+v, want invalid response", resp)
	}

	validRefresh, err := authenticator.userTokenCache.IsValidRefreshToken(
		ctx,
		authenticationV1.ClientType_admin,
		userID,
		payload.GetJti(),
		refreshToken,
	)
	if err != nil {
		t.Fatalf("IsValidRefreshToken() error = %v, want nil", err)
	}
	if validRefresh {
		t.Fatal("refresh token should be revoked after VerifyRefreshToken")
	}
}

// TestAuthenticator_BlockAndUnblockToken provides functionality for TestAuthenticator_BlockAndUnblockToken.
func TestAuthenticator_BlockAndUnblockToken(t *testing.T) {
	t.Parallel()

	ctx, authenticator, _, cleanup := newTestAuthenticator(t)
	defer cleanup()

	const userID uint32 = 7

	payload, accessToken, _ := issueStoredTokenPair(t, ctx, authenticator, authenticationV1.ClientType_admin, userID)

	if err := authenticator.BlockToken(ctx, &authenticationV1.BlockTokenRequest{
		UserId:     userID,
		ClientType: authenticationV1.ClientType_admin,
		Target: &authenticationV1.BlockTokenRequest_Token{
			Token: accessToken,
		},
		Reason: "manual test block",
	}); err != nil {
		t.Fatalf("BlockToken() error = %v, want nil", err)
	}

	if !authenticator.userTokenCache.IsBlockedAccessToken(ctx, payload.GetJti()) {
		t.Fatal("blocklist entry should exist after BlockToken")
	}

	resp, err := authenticator.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		Token:         accessToken,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
		ClientType:    authenticationV1.ClientType_admin,
	})
	if err == nil {
		t.Fatal("Authenticate() should fail for blocked token")
	}
	if resp == nil || resp.GetIsValid() {
		t.Fatalf("Authenticate() response for blocked token = %+v, want invalid response", resp)
	}

	if err := authenticator.UnblockToken(ctx, &authenticationV1.UnblockTokenRequest{
		UserId:     userID,
		ClientType: authenticationV1.ClientType_admin,
		Target: &authenticationV1.UnblockTokenRequest_Jti{
			Jti: payload.GetJti(),
		},
	}); err != nil {
		t.Fatalf("UnblockToken() error = %v, want nil", err)
	}

	if authenticator.userTokenCache.IsBlockedAccessToken(ctx, payload.GetJti()) {
		t.Fatal("blocklist entry should be removed after UnblockToken")
	}

	validAccess, err := authenticator.userTokenCache.IsValidAccessToken(
		ctx,
		authenticationV1.ClientType_admin,
		userID,
		payload.GetJti(),
		accessToken,
	)
	if err != nil {
		t.Fatalf("IsValidAccessToken() error = %v, want nil", err)
	}
	if !validAccess {
		t.Fatal("access token should remain valid after unblock")
	}

	resp, err = authenticator.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		Token:         accessToken,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
		ClientType:    authenticationV1.ClientType_admin,
	})
	if err != nil {
		t.Fatalf("Authenticate() after unblock error = %v, want nil", err)
	}
	if resp == nil || !resp.GetIsValid() {
		t.Fatalf("Authenticate() after unblock response = %+v, want valid response", resp)
	}
}

func newTestAuthenticator(t *testing.T) (context.Context, *Authenticator, *bootstrap.Context, func()) {
	t.Helper()

	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("start miniredis: %v", err)
	}

	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})

	cfg := &conf.Bootstrap{
		Authn: &conf.Authentication{
			Type: "jwt",
			Jwt: &conf.Authentication_Jwt{
				Method: "HS256",
				Key:    "unit-test-secret",
			},
		},
	}

	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, cfg, log.DefaultLogger)
	cache := NewUserTokenCache(bctx, rdb)
	authenticator := NewAuthenticator(bctx, cache)
	if authenticator == nil {
		t.Fatal("NewAuthenticator() returned nil")
	}

	cleanup := func() {
		_ = rdb.Close()
		mr.Close()
	}

	return context.Background(), authenticator, bctx, cleanup
}

func issueStoredTokenPair(
	t *testing.T,
	ctx context.Context,
	authenticator *Authenticator,
	clientType authenticationV1.ClientType,
	userID uint32,
) (*authenticationV1.UserTokenPayload, string, string) {
	t.Helper()

	tenantID := uint32(100)
	username := "demo-admin"
	dataScope := identityV1.DataScope_ALL
	jti := authenticator.newJwtId()

	payload := &authenticationV1.UserTokenPayload{
		UserId:    userID,
		TenantId:  &tenantID,
		Username:  &username,
		DataScope: &dataScope,
		Jti:       &jti,
	}

	accessToken, err := authenticator.newAccessToken(clientType, payload)
	if err != nil {
		t.Fatalf("newAccessToken() error = %v", err)
	}

	refreshToken, err := authenticator.newRefreshToken()
	if err != nil {
		t.Fatalf("newRefreshToken() error = %v", err)
	}

	if err := authenticator.userTokenCache.AddTokenPair(
		ctx,
		clientType,
		userID,
		jti,
		accessToken,
		refreshToken,
		0,
		0,
	); err != nil {
		t.Fatalf("AddTokenPair() error = %v", err)
	}

	return payload, accessToken, refreshToken
}
