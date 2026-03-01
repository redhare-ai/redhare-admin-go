package data

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	rediscontainer "github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/wait"

	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-crud/viewer"

	"redhare-admin/app/admin/service/internal/data/ent"
	"redhare-admin/app/admin/service/internal/data/ent/migrate"
	_ "redhare-admin/app/admin/service/internal/data/ent/runtime"

	log "redhare-admin/pkg/applog"
	"redhare-admin/pkg/bootstrap"
	conf "redhare-admin/pkg/conf/v1"

	authenticationV1 "redhare-admin/api/gen/go/authentication/service/v1"
	identityV1 "redhare-admin/api/gen/go/identity/service/v1"
	appViewer "redhare-admin/pkg/entgo/viewer"
)

func setupTestContainers(t *testing.T) (context.Context, *ent.Client, *redis.Client, func()) {
	ctx := context.Background()

	// Start Postgres container
	pgContainer, err := postgres.Run(ctx,
		"docker.io/timescale/timescaledb:latest-pg18",
		postgres.WithDatabase("gwa_test"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).WithStartupTimeout(60*time.Second)),
	)
	if err != nil {
		t.Fatalf("failed to start postgres container: %v", err)
	}

	pgConnStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("failed to get postgres connection string: %v", err)
	}

	// Start Redis container
	redisContainer, err := rediscontainer.Run(ctx,
		"docker.io/bitnami/redis:latest",
		testcontainers.WithEnv(map[string]string{
			"ALLOW_EMPTY_PASSWORD": "yes",
		}),
	)
	if err != nil {
		t.Fatalf("failed to start redis container: %v", err)
	}

	redisUri, err := redisContainer.ConnectionString(ctx)
	if err != nil {
		t.Fatalf("failed to get redis connection string: %v", err)
	}

	// Setup ent client
	drv, err := entCrud.CreateDriver("postgres", pgConnStr, false, false)
	if err != nil {
		t.Fatalf("failed to create ent driver: %v", err)
	}

	entClient := ent.NewClient(ent.Driver(drv))
	if err := entClient.Schema.Create(ctx, migrate.WithForeignKeys(true)); err != nil {
		t.Fatalf("failed creating schema resources: %v", err)
	}

	// Setup redis client
	opts, err := redis.ParseURL(redisUri)
	if err != nil {
		t.Fatalf("failed parsing redis uri: %v", err)
	}
	redisClient := redis.NewClient(opts)
	if err := redisClient.Ping(ctx).Err(); err != nil {
		t.Fatalf("failed starting redis client: %v", err)
	}

	cleanup := func() {
		_ = entClient.Close()
		_ = redisClient.Close()
		_ = pgContainer.Terminate(ctx)
		_ = redisContainer.Terminate(ctx)
	}

	return ctx, entClient, redisClient, cleanup
}

// TestDataLayer_Integration provides functionality for TestDataLayer_Integration.
func TestDataLayer_Integration(t *testing.T) {
	ctx, entClient, redisClient, cleanup := setupTestContainers(t)
	defer cleanup()

	// Inject a dummy ViewerContext
	ctx = viewer.WithContext(ctx, appViewer.NewUserViewer(
		uint64(1),
		uint64(100),
		uint64(0),
		"",
		identityV1.DataScope_ALL,
	))

	// Test Ent User logic with real DB
	username := "integration_test_user"

	// Create user
	user, err := entClient.User.Create().
		SetUsername(username).
		SetTenantID(100).
		Save(ctx)

	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}
	assert.NotNil(t, user)
	assert.NotNil(t, user.Username)
	assert.Equal(t, username, *user.Username)

	// Fetch user
	fetchedUser, err := entClient.User.Get(ctx, user.ID)
	if err != nil {
		t.Fatalf("failed to fetch user: %v", err)
	}
	assert.NotNil(t, fetchedUser.Username)
	assert.Equal(t, username, *fetchedUser.Username)

	// Test Redis cache logic
	// TestDataLayer_Integration provides functionality for TestDataLayer_Integration.

	logger := log.DefaultLogger
	bctx := bootstrap.NewContextWithParam(ctx, &conf.AppInfo{}, &conf.Bootstrap{}, logger)
	cache := NewUserTokenCache(bctx, redisClient)
	assert.NotNil(t, cache)

	clientType := authenticationV1.ClientType_app
	userId := uint32(user.ID)
	jti := "sample-jti"
	token := "sample-token"

	err = cache.AddAccessToken(ctx, clientType, userId, jti, token, 1*time.Minute)
	if err != nil {
		t.Fatalf("failed to add access token: %v", err)
	}

	valid, err := cache.IsValidAccessToken(ctx, clientType, userId, jti, token)
	if err != nil {
		t.Fatalf("failed to validate access token: %v", err)
	}
	assert.True(t, valid)
}
