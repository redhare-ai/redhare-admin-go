package data

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	gjwt "github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
	crudViewer "github.com/tx7do/go-crud/viewer"
	"redhare-admin/pkg/applog"
	"redhare-admin/pkg/bootstrap"
	appJWT "redhare-admin/pkg/jwt"
	appAuth "redhare-admin/pkg/middleware/auth"

	authenticationV1 "redhare-admin/api/gen/go/authentication/service/v1"
)

const (
	// TenantScopedAccessTokenKeyFormat is the tenant-scoped key:
	// tenant:{tenantID}:at:{clientType}:{userID}
	TenantScopedAccessTokenKeyFormat = "tenant:%d:at:%d:%d"
	// TenantScopedRefreshTokenKeyFormat is the tenant-scoped key:
	// tenant:{tenantID}:rt:{clientType}:{userID}
	TenantScopedRefreshTokenKeyFormat = "tenant:%d:rt:%d:%d"
	// TenantScopedBlacklistKeyFormat is the tenant-scoped key:
	// tenant:{tenantID}:bl:{jti}
	TenantScopedBlacklistKeyFormat = "tenant:%d:bl:%s"

	// Legacy key formats are kept for backward-compatible reads while old tokens expire.
	legacyAccessTokenKeyFormat  = "at:%d:%d"
	legacyRefreshTokenKeyFormat = "rt:%d:%d"
	legacyBlacklistKeyFormat    = "bl:%s"
)

// UserTokenCache
type UserTokenCache struct {
	log *log.Helper
	rdb *redis.Client
}

// NewUserTokenCache creates a new instance.
func NewUserTokenCache(ctx *bootstrap.Context, rdb *redis.Client) *UserTokenCache {
	utc := &UserTokenCache{
		rdb: rdb,
		log: ctx.NewLoggerHelper("user-token/cache"),
	}
	return utc
}

// AddTokenPair
func (r *UserTokenCache) AddTokenPair(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId uint32,
	jti string,
	accessToken string,
	refreshToken string,
	accessTokenExpires time.Duration,
	refreshTokenExpires time.Duration,
) error {
	var err error
	pipe := r.rdb.TxPipeline()

	tenantID := r.resolveTenantID(ctx)
	if tenantID == 0 {
		tenantID = resolveTenantIDFromAccessToken(accessToken)
	}

	atKey := r.makeAccessTokenKey(tenantID, clientType, userId)
	pipe.HSet(ctx, atKey, jti, accessToken)
	if accessTokenExpires > 0 {
		// WARN: HExpire，redis。
		pipe.HExpire(ctx, atKey, accessTokenExpires, jti)
	}

	rtKey := r.makeRefreshTokenKey(tenantID, clientType, userId)
	pipe.HSet(ctx, rtKey, jti, refreshToken)
	if refreshTokenExpires > 0 {
		// WARN: HExpire，redis。
		pipe.HExpire(ctx, rtKey, refreshTokenExpires, jti)
	}

	_, err = pipe.Exec(ctx)

	return err
}

// AddAccessToken
func (r *UserTokenCache) AddAccessToken(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId uint32,
	jti string,
	accessToken string,
	expires time.Duration,
) error {
	tenantID := r.resolveTenantID(ctx)
	if tenantID == 0 {
		tenantID = resolveTenantIDFromAccessToken(accessToken)
	}
	key := r.makeAccessTokenKey(tenantID, clientType, userId)
	return r.hset(ctx, key, jti, accessToken, expires)
}

// AddRefreshToken
func (r *UserTokenCache) AddRefreshToken(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId uint32,
	jti string,
	refreshToken string,
	expires time.Duration,
) error {
	tenantID := r.resolveTenantID(ctx)
	key := r.makeRefreshTokenKey(tenantID, clientType, userId)
	return r.hset(ctx, key, jti, refreshToken, expires)
}

// AddBlockedAccessToken
func (r *UserTokenCache) AddBlockedAccessToken(ctx context.Context, jti string, reason string, expires time.Duration) error {
	tenantID := r.resolveTenantID(ctx)
	key := r.makeBlacklistKey(tenantID, jti)
	return r.set(ctx, key, reason, expires)
}

// GetAccessTokens Get/Fetch
func (r *UserTokenCache) GetAccessTokens(ctx context.Context, clientType authenticationV1.ClientType, userId uint32) []string {
	keys := r.accessKeyCandidates(ctx, clientType, userId, "")
	values := r.hgetValuesByKeys(ctx, keys)
	if len(values) > 0 {
		return values
	}
	scannedKeys, err := r.scanTenantAccessKeysByUser(ctx, clientType, userId)
	if err != nil {
		return []string{}
	}
	return r.hgetValuesByKeys(ctx, append(keys, scannedKeys...))
}

// GetRefreshTokens Get/Fetch
func (r *UserTokenCache) GetRefreshTokens(ctx context.Context, clientType authenticationV1.ClientType, userId uint32) []string {
	keys := r.refreshKeyCandidates(ctx, clientType, userId)
	values := r.hgetValuesByKeys(ctx, keys)
	if len(values) > 0 {
		return values
	}
	scannedKeys, err := r.scanTenantRefreshKeysByUser(ctx, clientType, userId)
	if err != nil {
		return []string{}
	}
	return r.hgetValuesByKeys(ctx, append(keys, scannedKeys...))
}

// RevokeToken All
func (r *UserTokenCache) RevokeToken(ctx context.Context, clientType authenticationV1.ClientType, userId uint32) error {
	var err error
	if err = r.RevokeUserAllAccessToken(ctx, clientType, userId); err != nil {
		r.log.Errorf("remove user access token failed: [%v]", err)
	}

	if err = r.RevokeUserAllRefreshToken(ctx, clientType, userId); err != nil {
		r.log.Errorf("remove user refresh token failed: [%v]", err)
	}

	return err
}

// RevokeTokenByJti implements the RevokeTokenByJti method.
func (r *UserTokenCache) RevokeTokenByJti(ctx context.Context, clientType authenticationV1.ClientType, userId uint32, jti string) error {
	var err error
	if err = r.RevokeAccessToken(ctx, clientType, userId, jti); err != nil {
		r.log.Errorf("remove user access token failed: [%v]", err)
	}

	if err = r.RevokeRefreshToken(ctx, clientType, userId, jti); err != nil {
		r.log.Errorf("remove user refresh token failed: [%v]", err)
	}

	return err
}

// RevokeAccessToken
func (r *UserTokenCache) RevokeAccessToken(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId uint32,
	jti string,
) error {
	keys := r.accessKeyCandidates(ctx, clientType, userId, "")
	scannedKeys, err := r.scanTenantAccessKeysByUser(ctx, clientType, userId)
	if err == nil {
		keys = append(keys, scannedKeys...)
	}
	return r.hdelByKeys(ctx, keys, jti)
}

// RevokeRefreshToken
func (r *UserTokenCache) RevokeRefreshToken(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId uint32,
	jti string,
) error {
	keys := r.refreshKeyCandidates(ctx, clientType, userId)
	scannedKeys, err := r.scanTenantRefreshKeysByUser(ctx, clientType, userId)
	if err == nil {
		keys = append(keys, scannedKeys...)
	}
	return r.hdelByKeys(ctx, keys, jti)
}

// RevokeBlockedAccessToken
func (r *UserTokenCache) RevokeBlockedAccessToken(ctx context.Context, jti string) error {
	keys := r.blacklistKeyCandidates(ctx, jti)
	return r.delByKeys(ctx, keys)
}

// IsValidAccessToken
func (r *UserTokenCache) IsValidAccessToken(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId uint32,
	jti string,
	uploadedToken string,
) (bool, error) {
	keys := r.accessKeyCandidates(ctx, clientType, userId, uploadedToken)
	storedToken, err := r.hgetByKeys(ctx, keys, jti)
	if err != nil {
		return false, err
	}
	if storedToken == "" {
		return false, nil
	}
	if storedToken != uploadedToken {
		return false, nil
	}
	return true, nil
}

// IsExistAccessTokenByJti implements the IsExistAccessTokenByJti method.
func (r *UserTokenCache) IsExistAccessTokenByJti(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId uint32,
	jti string,
) (bool, error) {
	keys := r.accessKeyCandidates(ctx, clientType, userId, "")
	value, err := r.hgetByKeys(ctx, keys, jti)
	if err != nil {
		return false, err
	}
	if value != "" {
		return true, nil
	}

	scannedKeys, scanErr := r.scanTenantAccessKeysByUser(ctx, clientType, userId)
	if scanErr != nil {
		return false, scanErr
	}
	value, err = r.hgetByKeys(ctx, scannedKeys, jti)
	if err != nil {
		return false, err
	}
	return value != "", nil
}

// IsExistAccessToken
func (r *UserTokenCache) IsExistAccessToken(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId uint32,
	uploadedToken string,
) (exist bool, jti string, err error) {
	keys := r.accessKeyCandidates(ctx, clientType, userId, uploadedToken)

	for _, key := range keys {
		all, getErr := r.rdb.HGetAll(ctx, key).Result()
		if getErr != nil {
			if errors.Is(getErr, redis.Nil) {
				continue
			}
			r.log.Errorf("hgetall key[%s] failed: %v", key, getErr)
			return false, "", getErr
		}

		for k, v := range all {
			if v == uploadedToken {
				return true, k, nil
			}
		}
	}

	scannedKeys, scanErr := r.scanTenantAccessKeysByUser(ctx, clientType, userId)
	if scanErr != nil {
		return false, "", scanErr
	}
	for _, key := range scannedKeys {
		all, getErr := r.rdb.HGetAll(ctx, key).Result()
		if getErr != nil {
			if errors.Is(getErr, redis.Nil) {
				continue
			}
			r.log.Errorf("hgetall key[%s] failed: %v", key, getErr)
			return false, "", getErr
		}

		for k, v := range all {
			if v == uploadedToken {
				return true, k, nil
			}
		}
	}

	return false, "", nil
}

// IsExistRefreshToken
func (r *UserTokenCache) IsExistRefreshToken(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId uint32,
	uploadedToken string,
) (exist bool, jti string, err error) {
	keys := r.refreshKeyCandidates(ctx, clientType, userId)

	for _, key := range keys {
		all, getErr := r.rdb.HGetAll(ctx, key).Result()
		if getErr != nil {
			if errors.Is(getErr, redis.Nil) {
				continue
			}
			r.log.Errorf("hgetall key[%s] failed: %v", key, getErr)
			return false, "", getErr
		}

		for k, v := range all {
			if v == uploadedToken {
				return true, k, nil
			}
		}
	}

	scannedKeys, scanErr := r.scanTenantRefreshKeysByUser(ctx, clientType, userId)
	if scanErr != nil {
		return false, "", scanErr
	}
	for _, key := range scannedKeys {
		all, getErr := r.rdb.HGetAll(ctx, key).Result()
		if getErr != nil {
			if errors.Is(getErr, redis.Nil) {
				continue
			}
			r.log.Errorf("hgetall key[%s] failed: %v", key, getErr)
			return false, "", getErr
		}

		for k, v := range all {
			if v == uploadedToken {
				return true, k, nil
			}
		}
	}

	return false, "", nil
}

// FindRefreshToken scans refresh-token hashes for a client type and returns the matched user/jti.
func (r *UserTokenCache) FindRefreshToken(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	uploadedToken string,
) (userId uint32, jti string, exist bool, err error) {
	if uploadedToken == "" {
		return 0, "", false, nil
	}

	keys, err := r.scanRefreshKeys(ctx, clientType)
	if err != nil {
		return 0, "", false, err
	}

	for _, key := range keys {
		all, getErr := r.rdb.HGetAll(ctx, key).Result()
		if getErr != nil {
			if errors.Is(getErr, redis.Nil) {
				continue
			}
			r.log.Errorf("hgetall key[%s] failed: %v", key, getErr)
			return 0, "", false, getErr
		}

		for field, token := range all {
			if token != uploadedToken {
				continue
			}

			uid, parseErr := parseUserIDFromRefreshKey(key)
			if parseErr != nil {
				r.log.Errorf("parse user id from key[%s] failed: %v", key, parseErr)
				return 0, "", false, parseErr
			}
			return uid, field, true, nil
		}
	}

	return 0, "", false, nil
}

// IsValidRefreshToken
func (r *UserTokenCache) IsValidRefreshToken(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId uint32,
	jti string,
	uploadedToken string,
) (bool, error) {
	keys := r.refreshKeyCandidates(ctx, clientType, userId)
	storedToken, err := r.hgetByKeys(ctx, keys, jti)
	if err != nil {
		return false, err
	}
	if storedToken != "" {
		return storedToken == uploadedToken, nil
	}

	scannedKeys, scanErr := r.scanTenantRefreshKeysByUser(ctx, clientType, userId)
	if scanErr != nil {
		return false, scanErr
	}
	storedToken, err = r.hgetByKeys(ctx, scannedKeys, jti)
	if err != nil {
		return false, err
	}
	if storedToken == "" {
		return false, nil
	}
	return storedToken == uploadedToken, nil
}

// IsBlockedAccessToken
func (r *UserTokenCache) IsBlockedAccessToken(ctx context.Context, jti string) bool {
	keys := r.blacklistKeyCandidates(ctx, jti)
	return r.existsByKeys(ctx, keys)
}

// RevokeUserAllAccessToken Delete
func (r *UserTokenCache) RevokeUserAllAccessToken(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId uint32,
) error {
	keys := r.accessKeyCandidates(ctx, clientType, userId, "")
	scannedKeys, err := r.scanTenantAccessKeysByUser(ctx, clientType, userId)
	if err == nil {
		keys = append(keys, scannedKeys...)
	}
	return r.delByKeys(ctx, keys)
}

// RevokeUserAllRefreshToken Delete
func (r *UserTokenCache) RevokeUserAllRefreshToken(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId uint32,
) error {
	keys := r.refreshKeyCandidates(ctx, clientType, userId)
	scannedKeys, err := r.scanTenantRefreshKeysByUser(ctx, clientType, userId)
	if err == nil {
		keys = append(keys, scannedKeys...)
	}
	return r.delByKeys(ctx, keys)
}

// makeAccessTokenKey
func (r *UserTokenCache) makeAccessTokenKey(tenantID uint32, clientType authenticationV1.ClientType, userId uint32) string {
	return fmt.Sprintf(TenantScopedAccessTokenKeyFormat, tenantID, clientType.Number(), userId)
}

// makeRefreshTokenKey
func (r *UserTokenCache) makeRefreshTokenKey(tenantID uint32, clientType authenticationV1.ClientType, userId uint32) string {
	return fmt.Sprintf(TenantScopedRefreshTokenKeyFormat, tenantID, clientType.Number(), userId)
}

// makeBlacklistKey
func (r *UserTokenCache) makeBlacklistKey(tenantID uint32, jti string) string {
	return fmt.Sprintf(TenantScopedBlacklistKeyFormat, tenantID, jti)
}

func (r *UserTokenCache) set(ctx context.Context, key string, value string, expires time.Duration) error {
	if err := r.rdb.Set(ctx, key, value, expires).Err(); err != nil {
		r.log.Errorf("set key[%s] value[%s] failed: %v", key, value, err)
		return err
	}
	return nil
}

// del Delete
func (r *UserTokenCache) del(ctx context.Context, key string) error {
	if err := r.rdb.Del(ctx, key).Err(); err != nil {
		r.log.Errorf("del key[%s] failed: %v", key, err)
		return err
	}
	return nil
}

func (r *UserTokenCache) exists(ctx context.Context, key string) bool {
	n, err := r.rdb.Exists(ctx, key).Result()
	if err != nil {
		r.log.Errorf("exists key[%s] failed: %v", key, err)
		return false
	}
	return n > 0
}

// hset Fields
func (r *UserTokenCache) hset(ctx context.Context, key string, field, value string, expires time.Duration) error {
	var err error
	if err = r.rdb.HSet(ctx, key, field, value).Err(); err != nil {
		r.log.Errorf("hset key[%s] field[%s] failed: %v", key, field, err)
		return err
	}

	if expires > 0 {
		// WARN: HExpire，redis。
		if err = r.rdb.HExpire(ctx, key, expires, field).Err(); err != nil {
			r.log.Errorf("hexpire key[%s] field[%s] failed: %v", key, field, err)
			return err
		}
	}

	return nil
}

func (r *UserTokenCache) hgetValuesByKeys(ctx context.Context, keys []string) []string {
	if len(keys) == 0 {
		return []string{}
	}

	seen := make(map[string]struct{}, len(keys))
	values := make([]string, 0, len(keys))
	for _, key := range dedupeKeys(keys) {
		all, err := r.rdb.HGetAll(ctx, key).Result()
		if err != nil {
			if errors.Is(err, redis.Nil) {
				continue
			}
			r.log.Errorf("hgetall key[%s] failed: %v", key, err)
			continue
		}
		for _, v := range all {
			if _, ok := seen[v]; ok {
				continue
			}
			seen[v] = struct{}{}
			values = append(values, v)
		}
	}
	return values
}

func (r *UserTokenCache) hgetByKeys(ctx context.Context, keys []string, field string) (string, error) {
	for _, key := range dedupeKeys(keys) {
		value, err := r.rdb.HGet(ctx, key, field).Result()
		if errors.Is(err, redis.Nil) {
			continue
		}
		if err != nil {
			r.log.Errorf("hget key[%s] field[%s] failed: %v", key, field, err)
			return "", err
		}
		if value != "" {
			return value, nil
		}
	}
	return "", nil
}

// hdel DeleteFields
// NewUserTokenCache creates a new instance.

// RevokeTokenByJti implements the RevokeTokenByJti method.

// IsExistAccessTokenByJti implements the IsExistAccessTokenByJti method.

func (r *UserTokenCache) hdel(ctx context.Context, key string, field string) error {
	if err := r.rdb.HDel(ctx, key, field).Err(); err != nil {
		r.log.Errorf("hdel key[%s] field[%s] failed: %v", key, field, err)
		return err
	}
	return nil
}

func (r *UserTokenCache) hdelByKeys(ctx context.Context, keys []string, field string) error {
	var firstErr error
	for _, key := range dedupeKeys(keys) {
		if err := r.hdel(ctx, key, field); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (r *UserTokenCache) delByKeys(ctx context.Context, keys []string) error {
	var firstErr error
	for _, key := range dedupeKeys(keys) {
		if err := r.del(ctx, key); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (r *UserTokenCache) existsByKeys(ctx context.Context, keys []string) bool {
	for _, key := range dedupeKeys(keys) {
		if r.exists(ctx, key) {
			return true
		}
	}
	return false
}

func (r *UserTokenCache) resolveTenantID(ctx context.Context) uint32 {
	if ctx == nil {
		return 0
	}
	operator, err := appAuth.FromContext(ctx)
	if err == nil && operator != nil {
		return operator.GetTenantId()
	}
	if vc, ok := crudViewer.FromContext(ctx); ok {
		return uint32(vc.TenantID())
	}
	return 0
}

func resolveTenantIDFromAccessToken(accessToken string) uint32 {
	token := strings.TrimSpace(accessToken)
	if token == "" {
		return 0
	}
	claims := gjwt.MapClaims{}
	if _, _, err := gjwt.NewParser().ParseUnverified(token, claims); err != nil {
		return 0
	}
	payload, err := appJWT.NewUserTokenPayloadWithJwtMapClaims(claims)
	if err != nil || payload == nil {
		return 0
	}
	return payload.GetTenantId()
}

func (r *UserTokenCache) accessKeyCandidates(ctx context.Context, clientType authenticationV1.ClientType, userId uint32, accessToken string) []string {
	tenantID := r.resolveTenantID(ctx)
	if tenantID == 0 {
		tenantID = resolveTenantIDFromAccessToken(accessToken)
	}

	keys := []string{
		r.makeAccessTokenKey(tenantID, clientType, userId),
	}
	if tenantID != 0 {
		keys = append(keys, r.makeAccessTokenKey(0, clientType, userId))
	}
	keys = append(keys, fmt.Sprintf(legacyAccessTokenKeyFormat, clientType.Number(), userId))
	return dedupeKeys(keys)
}

func (r *UserTokenCache) refreshKeyCandidates(ctx context.Context, clientType authenticationV1.ClientType, userId uint32) []string {
	tenantID := r.resolveTenantID(ctx)
	keys := []string{
		r.makeRefreshTokenKey(tenantID, clientType, userId),
	}
	if tenantID != 0 {
		keys = append(keys, r.makeRefreshTokenKey(0, clientType, userId))
	}
	keys = append(keys, fmt.Sprintf(legacyRefreshTokenKeyFormat, clientType.Number(), userId))
	return dedupeKeys(keys)
}

func (r *UserTokenCache) blacklistKeyCandidates(ctx context.Context, jti string) []string {
	tenantID := r.resolveTenantID(ctx)
	keys := []string{
		r.makeBlacklistKey(tenantID, jti),
	}
	if tenantID != 0 {
		keys = append(keys, r.makeBlacklistKey(0, jti))
	}
	keys = append(keys, fmt.Sprintf(legacyBlacklistKeyFormat, jti))
	return dedupeKeys(keys)
}

func (r *UserTokenCache) scanTenantRefreshKeysByUser(ctx context.Context, clientType authenticationV1.ClientType, userId uint32) ([]string, error) {
	if userId == 0 {
		return []string{}, nil
	}
	pattern := fmt.Sprintf("tenant:*:rt:%d:%d", clientType.Number(), userId)
	return r.scanKeys(ctx, pattern)
}

func (r *UserTokenCache) scanTenantAccessKeysByUser(ctx context.Context, clientType authenticationV1.ClientType, userId uint32) ([]string, error) {
	if userId == 0 {
		return []string{}, nil
	}
	pattern := fmt.Sprintf("tenant:*:at:%d:%d", clientType.Number(), userId)
	return r.scanKeys(ctx, pattern)
}

func (r *UserTokenCache) scanRefreshKeys(ctx context.Context, clientType authenticationV1.ClientType) ([]string, error) {
	tenantID := r.resolveTenantID(ctx)
	patterns := []string{
		fmt.Sprintf("tenant:*:rt:%d:*", clientType.Number()),
		fmt.Sprintf(legacyRefreshTokenKeyFormat, clientType.Number(), 0),
	}
	// legacyRefreshTokenKeyFormat with userId=0 does not work as wildcard, keep explicit scan pattern.
	patterns[1] = fmt.Sprintf("rt:%d:*", clientType.Number())
	if tenantID > 0 {
		patterns = append([]string{fmt.Sprintf("tenant:%d:rt:%d:*", tenantID, clientType.Number())}, patterns...)
	}

	keys := make([]string, 0, 64)
	for _, p := range patterns {
		matched, err := r.scanKeys(ctx, p)
		if err != nil {
			return nil, err
		}
		keys = append(keys, matched...)
	}
	return dedupeKeys(keys), nil
}

func (r *UserTokenCache) scanKeys(ctx context.Context, pattern string) ([]string, error) {
	var (
		cursor uint64
		all    []string
	)
	for {
		keys, nextCursor, err := r.rdb.Scan(ctx, cursor, pattern, 200).Result()
		if err != nil {
			r.log.Errorf("scan keys by pattern[%s] failed: %v", pattern, err)
			return nil, err
		}
		all = append(all, keys...)
		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}
	return all, nil
}

func parseUserIDFromRefreshKey(key string) (uint32, error) {
	parts := strings.Split(key, ":")
	switch len(parts) {
	case 3: // rt:{clientType}:{userID}
		uid, err := strconv.ParseUint(parts[2], 10, 32)
		if err != nil {
			return 0, err
		}
		return uint32(uid), nil
	case 5: // tenant:{tenantID}:rt:{clientType}:{userID}
		uid, err := strconv.ParseUint(parts[4], 10, 32)
		if err != nil {
			return 0, err
		}
		return uint32(uid), nil
	default:
		return 0, fmt.Errorf("unexpected refresh key format: %s", key)
	}
}

func dedupeKeys(keys []string) []string {
	if len(keys) == 0 {
		return []string{}
	}
	seen := make(map[string]struct{}, len(keys))
	out := make([]string, 0, len(keys))
	for _, key := range keys {
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, key)
	}
	return out
}
