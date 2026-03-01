package data

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"redhare-admin/pkg/applog"

	"redhare-admin/pkg/bootstrap"
	conf "redhare-admin/pkg/conf/v1"

	authenticationV1 "redhare-admin/api/gen/go/authentication/service/v1"
	appAuth "redhare-admin/pkg/middleware/auth"
)

// TestUserTokenCache_BasicOperations provides functionality for TestUserTokenCache_BasicOperations.
func TestUserTokenCache_BasicOperations(t *testing.T) {
	// Start in-memory redis
	mr, err := miniredis.Run()
	assert.NoError(t, err)
	defer mr.Close()

	// Construct redis client
	rdb := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})
	ctx := context.Background()

	// Minimal bootstrap cfg, used to construct logger/context
	cfg := &conf.Bootstrap{
		Server: &conf.Server{
			Rest: &conf.Server_REST{
				Middleware: &conf.Middleware{
					Auth: &conf.Middleware_Auth{
						Method: "HS256",
						Key:    "some_api_key",
					},
				},
			},
		},
		Data: &conf.Data{
			Redis: &conf.Data_Redis{
				Addr: mr.Addr(),
			},
		},
	}
	bctx := bootstrap.NewContextWithParam(ctx, &conf.AppInfo{}, cfg, log.DefaultLogger)

	// Use current constructor
	repo := NewUserTokenCache(bctx, rdb)
	assert.NotNil(t, repo)

	clientType := authenticationV1.ClientType_app
	var userId uint32 = 123

	// Used to receive validation results to avoid redefinition due to repeated short declarations
	var valid bool

	// access token ： jti Fields
	jtiAccess := "jti-1"
	accessValue := "access_token_1"
	err = repo.AddAccessToken(ctx, clientType, userId, jtiAccess, accessValue, 0)
	assert.NoError(t, err)

	// ：IsValidAccessToken Fields， jti
	valid, err = repo.IsValidAccessToken(ctx, clientType, userId, jtiAccess, accessValue)
	assert.NoError(t, err)
	assert.True(t, valid)

	tokens := repo.GetAccessTokens(ctx, clientType, userId)
	assert.Contains(t, tokens, accessValue)

	// Delete（ jti Fields）
	err = repo.RevokeAccessToken(ctx, clientType, userId, jtiAccess)
	assert.NoError(t, err)

	valid, err = repo.IsValidAccessToken(ctx, clientType, userId, jtiAccess, accessValue)
	assert.NoError(t, err)
	assert.False(t, valid)

	// refresh token ： jti Fields
	jtiRefresh := "rt-1"
	refreshValue := "refresh_token_1"
	err = repo.AddRefreshToken(ctx, clientType, userId, jtiRefresh, refreshValue, 0)
	assert.NoError(t, err)
	// Correctly handle (bool, error) return value of IsValidRefreshToken
	valid, err = repo.IsValidRefreshToken(ctx, clientType, userId, jtiRefresh, refreshValue)
	assert.NoError(t, err)
	assert.True(t, valid)
	rfs := repo.GetRefreshTokens(ctx, clientType, userId)
	assert.Contains(t, rfs, refreshValue)

	err = repo.RevokeRefreshToken(ctx, clientType, userId, jtiRefresh)
	assert.NoError(t, err)
	valid, err = repo.IsValidRefreshToken(ctx, clientType, userId, jtiRefresh, refreshValue)
	assert.NoError(t, err)
	assert.False(t, valid)

	// Blacklist (blocked token) process
	blockJti := "jti-block"
	err = repo.AddBlockedAccessToken(ctx, blockJti, "test-reason", 0)
	assert.NoError(t, err)
	assert.True(t, repo.IsBlockedAccessToken(ctx, blockJti))

	err = repo.RevokeBlockedAccessToken(ctx, blockJti)
	assert.NoError(t, err)
	assert.False(t, repo.IsBlockedAccessToken(ctx, blockJti))

	// RevokeToken（ClearAll token）， AddTokenPair
	pairJti := "pair-1"
	err = repo.AddTokenPair(ctx, clientType, userId, pairJti, "access2", "refresh2", 0, 0)
	assert.NoError(t, err)

	// Confirm added
	valid, err = repo.IsValidAccessToken(ctx, clientType, userId, pairJti, "access2")
	assert.NoError(t, err)
	assert.True(t, valid)

	valid, err = repo.IsValidRefreshToken(ctx, clientType, userId, pairJti, "refresh2")
	assert.NoError(t, err)
	assert.True(t, valid)

	// ClearAll token
	err = repo.RevokeToken(ctx, clientType, userId)
	assert.NoError(t, err)
	//
	assert.Empty(t, repo.GetAccessTokens(ctx, clientType, userId))
	assert.Empty(t, repo.GetRefreshTokens(ctx, clientType, userId))

	// ： panic（safety check）
	// TestUserTokenCache_BasicOperations provides functionality for TestUserTokenCache_BasicOperations.

	_ = repo.AddBlockedAccessToken(ctx, "tmp-jti", "r", 50*time.Millisecond)
}

func TestUserTokenCache_TenantIsolation(t *testing.T) {
	mr, err := miniredis.Run()
	assert.NoError(t, err)
	defer mr.Close()

	rdb := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})
	ctx := context.Background()

	cfg := &conf.Bootstrap{}
	bctx := bootstrap.NewContextWithParam(ctx, &conf.AppInfo{}, cfg, log.DefaultLogger)
	repo := NewUserTokenCache(bctx, rdb)
	assert.NotNil(t, repo)

	clientType := authenticationV1.ClientType_app
	var userID uint32 = 321
	var tenantA uint32 = 1001
	var tenantB uint32 = 2002
	username := "tenant-user"

	ctxA := appAuth.NewContext(ctx, &authenticationV1.UserTokenPayload{
		UserId:   userID,
		TenantId: &tenantA,
		Username: &username,
	})
	ctxB := appAuth.NewContext(ctx, &authenticationV1.UserTokenPayload{
		UserId:   userID,
		TenantId: &tenantB,
		Username: &username,
	})

	err = repo.AddAccessToken(ctxA, clientType, userID, "same-jti", "token-a", 0)
	assert.NoError(t, err)
	err = repo.AddAccessToken(ctxB, clientType, userID, "same-jti", "token-b", 0)
	assert.NoError(t, err)

	valid, err := repo.IsValidAccessToken(ctxA, clientType, userID, "same-jti", "token-a")
	assert.NoError(t, err)
	assert.True(t, valid)

	valid, err = repo.IsValidAccessToken(ctxB, clientType, userID, "same-jti", "token-b")
	assert.NoError(t, err)
	assert.True(t, valid)

	valid, err = repo.IsValidAccessToken(ctxA, clientType, userID, "same-jti", "token-b")
	assert.NoError(t, err)
	assert.False(t, valid)

	valid, err = repo.IsValidAccessToken(ctxB, clientType, userID, "same-jti", "token-a")
	assert.NoError(t, err)
	assert.False(t, valid)

	keyA := repo.makeAccessTokenKey(tenantA, clientType, userID)
	keyB := repo.makeAccessTokenKey(tenantB, clientType, userID)
	assert.True(t, mr.Exists(keyA))
	assert.True(t, mr.Exists(keyB))

	err = repo.AddBlockedAccessToken(ctxA, "block-jti", "test", 0)
	assert.NoError(t, err)
	assert.True(t, repo.IsBlockedAccessToken(ctxA, "block-jti"))
	assert.False(t, repo.IsBlockedAccessToken(ctxB, "block-jti"))
}
