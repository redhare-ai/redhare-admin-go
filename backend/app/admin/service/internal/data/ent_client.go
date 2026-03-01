package data

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"redhare-admin/pkg/applog"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "github.com/lib/pq"
	_ "modernc.org/sqlite"

	entCrud "github.com/tx7do/go-crud/entgo"

	"redhare-admin/pkg/bootstrap"

	"redhare-admin/app/admin/service/internal/data/ent"
	"redhare-admin/app/admin/service/internal/data/ent/migrate"
	_ "redhare-admin/app/admin/service/internal/data/ent/runtime"
)

// NewEntClient CreateEnt ORM
func NewEntClient(ctx *bootstrap.Context) (*entCrud.EntClient[*ent.Client], func(), error) {
	l := ctx.NewLoggerHelper("ent/data/admin-service")

	cfg := ctx.GetConfig()
	if cfg == nil || cfg.Data == nil || cfg.Data.Database == nil {
		l.Fatalf("[ENT] failed getting config")
		return nil, func() {}, nil
	}

	dbCfg := cfg.Data.Database
	driver := normalizeDBDriver(dbCfg.GetDriver())
	dsn := strings.TrimSpace(dbCfg.GetSource())
	if driver == "" || dsn == "" {
		l.Fatalf("[ENT] invalid database config, driver/source is empty")
		return nil, func() {}, nil
	}

	defaultDriver, err := entCrud.CreateDriver(driver, dsn, dbCfg.GetEnableTrace(), dbCfg.GetEnableMetrics())
	if err != nil {
		log.Fatalf("[ENT] failed creating driver: %v", err)
		return nil, func() {}, err
	}

	resolver := newTenantDBResolver(ctx, defaultDriver)
	routingDriver := newTenantRoutingDriver(resolver)
	if routingDriver == nil {
		log.Fatalf("[ENT] failed creating tenant routing driver")
		return nil, func() {}, nil
	}
	initTenantDBAdmin(ctx, defaultDriver, resolver)

	client := ent.NewClient(
		ent.Driver(routingDriver),
		ent.Log(func(a ...any) {
			l.Debug(a...)
		}),
	)
	if client == nil {
		l.Fatalf("[ENT] failed creating ent client")
		return nil, func() {}, nil
	}

	applyTenantGuards(client)

	cli := entCrud.NewEntClient[*ent.Client](client, defaultDriver)

	maxIdle := int(dbCfg.GetMaxIdleConnections())
	if maxIdle <= 0 {
		maxIdle = 10
	}
	maxOpen := int(dbCfg.GetMaxOpenConnections())
	if maxOpen <= 0 {
		maxOpen = 100
	}
	maxLifetime := time.Hour
	if dbCfg.GetConnectionMaxLifetime() != nil {
		maxLifetime = dbCfg.GetConnectionMaxLifetime().AsDuration()
	}
	cli.SetConnectionOption(maxIdle, maxOpen, maxLifetime)

	if err = waitForDBReady(ctx.Context(), defaultDriver.DB(), l); err != nil {
		l.Fatalf("[ENT] database is not ready: %v", err)
		return nil, func() {}, err
	}

	// run the auto migration tool
	if dbCfg.GetMigrate() {
		if err := createSchemaWithRetry(ctx.Context(), client, l); err != nil {
			l.Fatalf("[ENT] failed creating schema resources: %v", err)
			return nil, func() {}, err
		}
	}

	return cli, func() {
		if cleanErr := cli.Close(); cleanErr != nil {
			log.Errorf("[ENT] failed closing ent client: %v", cleanErr)
		}
	}, nil
}

func normalizeDBDriver(driver string) string {
	switch strings.ToLower(strings.TrimSpace(driver)) {
	case "postgres", "postgresql":
		return "postgres"
	case "mysql":
		return "mysql"
	case "sqlite", "sqlite3":
		return "sqlite"
	default:
		return strings.TrimSpace(driver)
	}
}

func waitForDBReady(ctx context.Context, db *sql.DB, l *log.Helper) error {
	const (
		maxAttempts = 30
		retryDelay  = time.Second
		pingTimeout = 3 * time.Second
	)

	var err error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		pingCtx, cancel := context.WithTimeout(ctx, pingTimeout)
		err = db.PingContext(pingCtx)
		cancel()
		if err == nil {
			return nil
		}

		if attempt == maxAttempts {
			break
		}

		l.Warnf("[ENT] database not ready (attempt %d/%d): %v", attempt, maxAttempts, err)

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(retryDelay):
		}
	}

	return err
}

func createSchemaWithRetry(ctx context.Context, client *ent.Client, l *log.Helper) error {
	const (
		maxAttempts = 20
		retryDelay  = time.Second
	)

	var err error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		err = client.Schema.Create(ctx, migrate.WithForeignKeys(true))
		if err == nil {
			return nil
		}

		if attempt == maxAttempts {
			break
		}

		l.Warnf("[ENT] schema migration retry (%d/%d): %v", attempt, maxAttempts, err)

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(retryDelay):
		}
	}

	return err
}
