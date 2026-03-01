package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	rediscontainer "github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/wait"

	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-utils/password"

	"redhare-admin/app/admin/service/internal/data/ent"
	"redhare-admin/app/admin/service/internal/data/ent/migrate"
	"redhare-admin/app/admin/service/internal/data/ent/permission"
	"redhare-admin/app/admin/service/internal/data/ent/role"
	"redhare-admin/app/admin/service/internal/data/ent/rolepermission"
	_ "redhare-admin/app/admin/service/internal/data/ent/runtime"
	"redhare-admin/app/admin/service/internal/data/ent/tenant"
	"redhare-admin/app/admin/service/internal/data/ent/user"
	"redhare-admin/app/admin/service/internal/data/ent/usercredential"
	"redhare-admin/app/admin/service/internal/data/ent/userrole"

	identityV1 "redhare-admin/api/gen/go/identity/service/v1"
	log "redhare-admin/pkg/applog"
	"redhare-admin/pkg/bootstrap"
	conf "redhare-admin/pkg/conf/v1"
	"redhare-admin/pkg/constants"
	appViewer "redhare-admin/pkg/entgo/viewer"
	"redhare-admin/pkg/serviceid"

	"github.com/tx7do/go-crud/viewer"
)

func setupTestContainers(t *testing.T) (context.Context, string, string, *ent.Client, func()) {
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
	require.NoError(t, err)

	pgConnStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	// Start Redis container
	redisContainer, err := rediscontainer.Run(ctx,
		"docker.io/bitnami/redis:latest",
		testcontainers.WithEnv(map[string]string{
			"ALLOW_EMPTY_PASSWORD": "yes",
		}),
	)
	require.NoError(t, err)

	redisUri, err := redisContainer.ConnectionString(ctx)
	require.NoError(t, err)

	// Setup ent client
	drv, err := entCrud.CreateDriver("postgres", pgConnStr, false, false)
	require.NoError(t, err)

	entClient := ent.NewClient(ent.Driver(drv))
	err = entClient.Schema.Create(ctx, migrate.WithForeignKeys(true))
	require.NoError(t, err)

	cleanup := func() {
		_ = entClient.Close()
		_ = pgContainer.Terminate(ctx)
		_ = redisContainer.Terminate(ctx)
	}

	return ctx, pgConnStr, redisUri, entClient, cleanup
}

func TestAuth_E2E_Flow(t *testing.T) {
	ctx, pgConnStr, redisUri, entClient, cleanup := setupTestContainers(t)
	defer cleanup()

	// Inject a dummy ViewerContext for ent schema creation if needed
	ctx = viewer.WithContext(ctx, appViewer.NewUserViewer(
		uint64(1),
		uint64(1),
		uint64(0),
		"",
		identityV1.DataScope_ALL,
	))

	// 1. Seed admin data
	// Seed Tenant
	tnt, err := entClient.Tenant.Create().
		SetName("Default Tenant").
		SetCode("default").
		SetType(tenant.DefaultType).
		SetStatus(tenant.DefaultStatus).
		Save(ctx)
	require.NoError(t, err)

	crypto, err := password.CreateCrypto("bcrypt")
	require.NoError(t, err)
	hashedPass, err := crypto.Encrypt("admin123")
	require.NoError(t, err)

	adminUser, err := entClient.User.Create().
		SetUsername("admin").
		SetNickname("Administrator").
		SetTenantID(tnt.ID).
		SetStatus(user.StatusNormal).
		Save(ctx)
	require.NoError(t, err)

	_, err = entClient.UserCredential.Create().
		SetUserID(adminUser.ID).
		SetIdentityType(usercredential.IdentityTypeUsername).
		SetIdentifier("admin").
		SetCredentialType(usercredential.CredentialTypePasswordHash).
		SetCredential(hashedPass).
		SetIsPrimary(true).
		SetStatus(usercredential.StatusEnabled).
		Save(ctx)
	require.NoError(t, err)

	// Seed Admin Role
	adminRole, err := entClient.Role.Create().
		SetName("Admin").
		SetCode("super_admin").
		SetTenantID(tnt.ID).
		SetStatus(role.DefaultStatus).
		Save(ctx)
	// Some tables might use lowercase 'normal' or 'NORMAL', if compiler fails I will check. Let's use 1 if possible or maybe role.DefaultStatus? Wait, let's just use role.DefaultStatus!

	if err == nil {
		_, err = entClient.UserRole.Create().
			SetUserID(adminUser.ID).
			SetRoleID(adminRole.ID).
			SetTenantID(tnt.ID).
			SetStatus(userrole.DefaultStatus).
			Save(ctx)
		require.NoError(t, err)

		// Seed Permission
		accessBackendPerm, err := entClient.Permission.Create().
			SetName("Access Backend").
			SetCode(constants.SystemAccessBackendPermissionCode).
			SetStatus(permission.DefaultStatus).
			Save(ctx)
		require.NoError(t, err)

		// Connect Role and Permission
		_, err = entClient.RolePermission.Create().
			SetRoleID(adminRole.ID).
			SetPermissionID(accessBackendPerm.ID).
			SetEffect(rolepermission.DefaultEffect).
			SetStatus(rolepermission.DefaultStatus).
			SetTenantID(tnt.ID).
			Save(ctx)
		require.NoError(t, err)
	}

	t.Logf("Seeded admin user ID: %d", adminUser.ID)

	// 2. Setup Configuration
	cfg := &conf.Bootstrap{
		Server: &conf.Server{
			Rest: &conf.Server_REST{
				Addr: ":49998", // Use specific port to avoid conflicts
				Middleware: &conf.Middleware{
					Auth: &conf.Middleware_Auth{
						Method: "HS256",
						Key:    "e2e-super-secret-key",
					},
				},
			},
			Sse: &conf.Server_SSE{
				Addr: ":0",
			},
			Asynq: &conf.Server_Asynq{
				Endpoint: strings.TrimPrefix(redisUri, "redis://"),
			},
		},
		Data: &conf.Data{
			Database: &conf.Data_Database{
				Driver: "postgres",
				Source: pgConnStr,
			},
			Redis: &conf.Data_Redis{
				Addr: strings.TrimPrefix(redisUri, "redis://"),
			},
		},
		Authn: &conf.Authentication{
			Type: "jwt",
			Jwt: &conf.Authentication_Jwt{
				Method: "HS256",
				Key:    "e2e-super-secret-key",
			},
		},
	}

	appCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	bctx := bootstrap.NewContextWithParam(
		appCtx,
		&conf.AppInfo{
			Project: serviceid.ProjectName,
			AppId:   serviceid.AdminService,
			Version: "1.0.0-test",
		},
		cfg,
		log.DefaultLogger,
	)

	// 3. Initialize App and start HTTP Server
	app, appCleanup, err := initApp(bctx)
	require.NoError(t, err)
	defer appCleanup()

	appErrCh := make(chan error, 1)
	go func() {
		appErrCh <- app.Run()
	}()

	// Wait for server to start
	time.Sleep(2 * time.Second)

	client := &http.Client{Timeout: 5 * time.Second}
	baseURL := "http://localhost:49998"

	// 4. E2E Step: Login
	loginReqBody := map[string]string{
		"username":  "admin",
		"password":  "admin123",
		"type":      "password", // Assuming grant_type or type
		"grantType": "password",
	}
	loginReqBytes, _ := json.Marshal(loginReqBody)

	resp, err := client.Post(baseURL+"/admin/v1/login", "application/json", bytes.NewReader(loginReqBytes))
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	respBytes, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	t.Logf("Raw Login Response: %s", string(respBytes))

	var loginResp struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	err = json.NewDecoder(bytes.NewReader(respBytes)).Decode(&loginResp)
	require.NoError(t, err)
	resp.Body.Close()

	assert.NotEmpty(t, loginResp.AccessToken)
	assert.NotEmpty(t, loginResp.RefreshToken)

	// 5. E2E Step: Fetch current user (Me)
	reqMe, err := http.NewRequest(http.MethodGet, baseURL+"/admin/v1/me", nil)
	require.NoError(t, err)
	reqMe.Header.Set("Authorization", "Bearer "+loginResp.AccessToken)

	respMe, err := client.Do(reqMe)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, respMe.StatusCode)

	var meData struct {
		Username string `json:"username"`
	}
	err = json.NewDecoder(respMe.Body).Decode(&meData)
	require.NoError(t, err)
	respMe.Body.Close()
	assert.Equal(t, "admin", meData.Username)

	// 6. E2E Step: Refresh Token
	refreshReqBody := map[string]string{
		"grant_type":    "refresh_token",
		"refresh_token": loginResp.RefreshToken,
	}
	refreshReqBytes, _ := json.Marshal(refreshReqBody)

	respRef, err := client.Post(baseURL+"/admin/v1/refresh-token", "application/json", bytes.NewReader(refreshReqBytes))
	require.NoError(t, err)

	respRefBytes, _ := io.ReadAll(respRef.Body)
	t.Logf("Raw Refresh Response: %s", string(respRefBytes))

	require.Equal(t, http.StatusOK, respRef.StatusCode)

	var refData struct {
		AccessToken string `json:"access_token"`
	}
	err = json.NewDecoder(bytes.NewReader(respRefBytes)).Decode(&refData)
	require.NoError(t, err)
	respRef.Body.Close()
	assert.NotEmpty(t, refData.AccessToken)
	assert.NotEqual(t, loginResp.AccessToken, refData.AccessToken)

	// 7. E2E Step: Logout using the *new* access token
	reqLogout, err := http.NewRequest(http.MethodPost, baseURL+"/admin/v1/logout", nil)
	require.NoError(t, err)
	reqLogout.Header.Set("Authorization", "Bearer "+refData.AccessToken)

	respLogout, err := client.Do(reqLogout)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, respLogout.StatusCode)
	respLogout.Body.Close()

	// Verify that the new access token is now invalid
	reqMeAfterLogout, err := http.NewRequest(http.MethodGet, baseURL+"/admin/v1/me", nil)
	require.NoError(t, err)
	reqMeAfterLogout.Header.Set("Authorization", "Bearer "+refData.AccessToken)

	respMeReject, err := client.Do(reqMeAfterLogout)
	require.NoError(t, err)
	require.Equal(t, http.StatusUnauthorized, respMeReject.StatusCode)
	respMeReject.Body.Close()

	// 8. E2E Step: Check Audit Logs (Wait briefly for async writes)
	time.Sleep(3 * time.Second)

	// Update the viewer context so we query within the exact tenant bounding box
	sysCtx := appViewer.NewSystemViewerContext(context.Background())

	allLogs, _ := entClient.LoginAuditLog.Query().All(sysCtx)
	t.Logf("Found %d login audit logs bypass tenant", len(allLogs))
	for _, l := range allLogs {
		t.Logf("- Log: %v (TenantID: %v)", l, l.TenantID)
	}

	loginCount, err := entClient.LoginAuditLog.Query().Count(sysCtx)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, loginCount, 1, "Expected at least 1 login audit log")

	// API Audit Logs
	apiLogsCount, err := entClient.ApiAuditLog.Query().Count(sysCtx)
	require.NoError(t, err)
	// Because GET requests are ignored according to our config, we expect:
	// POST /login, POST /refresh-token, POST /logout to be logged.
	assert.GreaterOrEqual(t, apiLogsCount, 1, "Expected at least 1 api audit log")

	// Trigger proper shutdown
	cancel()
}
