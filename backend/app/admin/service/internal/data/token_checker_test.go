package data

import (
	"testing"

	authenticationV1 "redhare-admin/api/gen/go/authentication/service/v1"
)

// TestTokenChecker_ValidateAndDetectBlockedToken provides functionality for TestTokenChecker_ValidateAndDetectBlockedToken.
func TestTokenChecker_ValidateAndDetectBlockedToken(t *testing.T) {
	t.Parallel()

	ctx, authenticator, bctx, cleanup := newTestAuthenticator(t)
	defer cleanup()

	const userID uint32 = 99

	payload, accessToken, _ := issueStoredTokenPair(t, ctx, authenticator, authenticationV1.ClientType_admin, userID)

	checker, ok := NewTokenChecker(bctx, authenticator, authenticationV1.ClientType_admin).(*TokenChecker)
	if !ok || checker == nil {
		t.Fatal("NewTokenChecker() did not return *TokenChecker")
	}

	valid, claims := checker.IsValidAccessToken(ctx, accessToken, false)
	if !valid || claims == nil {
		t.Fatalf("IsValidAccessToken() = (%v, %v), want valid claims", valid, claims)
	}
	if claims.GetUserId() != userID {
		t.Fatalf("claims user id = %d, want %d", claims.GetUserId(), userID)
	}

	if err := authenticator.BlockToken(ctx, &authenticationV1.BlockTokenRequest{
		UserId:     userID,
		ClientType: authenticationV1.ClientType_admin,
		Target: &authenticationV1.BlockTokenRequest_Jti{
			Jti: payload.GetJti(),
		},
		Reason: "test",
	}); err != nil {
		t.Fatalf("BlockToken() error = %v", err)
	}

	valid, claims = checker.IsValidAccessToken(ctx, accessToken, false)
	if valid || claims != nil {
		t.Fatalf("blocked token should be invalid, got (%v, %+v)", valid, claims)
	}
	if !checker.IsBlockedAccessToken(ctx, accessToken) {
		t.Fatal("IsBlockedAccessToken() should return true for blocked token")
	}
}
