package data

import (
	"context"
	"os"
	"strconv"
	"strings"
	"sync"

	"entgo.io/ent/dialect/sql"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-crud/viewer"

	appEnt "redhare-admin/app/admin/service/internal/data/ent"
	tenantEnt "redhare-admin/app/admin/service/internal/data/ent/tenant"
	"redhare-admin/pkg/applog"
	"redhare-admin/pkg/bootstrap"
	appAuth "redhare-admin/pkg/middleware/auth"
)

const (
	tenantDBModeEnv        = "GWA_TENANT_DB_MODE"
	tenantDSNMapEnv        = "GWA_TENANT_DSN_MAP"
	tenantDSNTemplateEnv   = "GWA_TENANT_DSN_TEMPLATE"
	tenantDBDisableMigrate = "GWA_TENANT_DB_DISABLE_MIGRATE"
)

// TenantDBResolver resolves SQL drivers by tenant context.
// It keeps a shared control-plane driver and lazily opens per-tenant drivers.
type TenantDBResolver struct {
	log *log.Helper

	enabled        bool
	driverName     string
	enableTrace    bool
	enableMetrics  bool
	enableMigrate  bool
	defaultDriver  *sql.Driver
	controlPlaneDB *appEnt.Client

	tenantDSNEnvMap map[uint32]string
	tenantDSNDBMap  map[uint32]string
	tenantTemplate  string

	mu            sync.RWMutex
	tenantDrivers map[uint32]*sql.Driver
	closed        bool
}

type tenantMeta struct {
	id     uint32
	code   string
	domain string
}

func newTenantDBResolver(ctx *bootstrap.Context, defaultDriver *sql.Driver) *TenantDBResolver {
	if ctx == nil || defaultDriver == nil {
		return nil
	}

	cfg := ctx.GetConfig()
	if cfg == nil || cfg.Data == nil || cfg.Data.Database == nil {
		return nil
	}

	dbCfg := cfg.Data.Database
	mode := strings.TrimSpace(strings.ToLower(os.Getenv(tenantDBModeEnv)))
	enabled := mode == "1" || mode == "on" || mode == "true" || mode == "enabled"

	resolver := &TenantDBResolver{
		log:             ctx.NewLoggerHelper("tenant-db/resolver"),
		enabled:         enabled,
		driverName:      normalizeDBDriver(dbCfg.GetDriver()),
		enableTrace:     dbCfg.GetEnableTrace(),
		enableMetrics:   dbCfg.GetEnableMetrics(),
		enableMigrate:   dbCfg.GetMigrate() && !isTruthy(os.Getenv(tenantDBDisableMigrate)),
		defaultDriver:   defaultDriver,
		controlPlaneDB:  appEnt.NewClient(appEnt.Driver(defaultDriver)),
		tenantDSNEnvMap: parseTenantDSNMap(os.Getenv(tenantDSNMapEnv)),
		tenantDSNDBMap:  make(map[uint32]string),
		tenantTemplate:  strings.TrimSpace(os.Getenv(tenantDSNTemplateEnv)),
		tenantDrivers:   make(map[uint32]*sql.Driver),
	}

	if !resolver.enabled {
		resolver.log.Info("tenant DB mode is disabled, using control-plane DB only")
		return resolver
	}

	if len(resolver.tenantDSNEnvMap) == 0 && resolver.tenantTemplate == "" {
		// Keep mode on but gracefully fall back if nothing is configured yet.
		resolver.log.Warn("tenant DB mode enabled but no tenant DSN map/template configured; falling back to control-plane DB")
	}

	return resolver
}

func (r *TenantDBResolver) ResolveDriver(ctx context.Context) (*sql.Driver, error) {
	if r == nil || r.defaultDriver == nil {
		return nil, nil
	}
	if !r.enabled {
		return r.defaultDriver, nil
	}
	if IsControlPlaneDBContext(ctx) {
		return r.defaultDriver, nil
	}

	tenantID := TenantDBRouteFromContext(ctx)
	if tenantID == 0 {
		tenantID = resolveTenantIDForDriver(ctx)
	}
	if tenantID == 0 {
		return r.defaultDriver, nil
	}

	drv, err := r.getOrCreateTenantDriver(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	if drv == nil {
		return r.defaultDriver, nil
	}
	return drv, nil
}

func (r *TenantDBResolver) Dialect() string {
	if r == nil || r.defaultDriver == nil {
		return "unknown"
	}
	return r.defaultDriver.Dialect()
}

func (r *TenantDBResolver) Close() error {
	if r == nil {
		return nil
	}

	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return nil
	}
	r.closed = true

	drivers := make([]*sql.Driver, 0, len(r.tenantDrivers)+1)
	for _, drv := range r.tenantDrivers {
		drivers = append(drivers, drv)
	}
	if r.defaultDriver != nil {
		drivers = append(drivers, r.defaultDriver)
	}
	r.mu.Unlock()

	var firstErr error
	for _, drv := range drivers {
		if drv == nil {
			continue
		}
		if err := drv.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}

	return firstErr
}

func (r *TenantDBResolver) getOrCreateTenantDriver(ctx context.Context, tenantID uint32) (*sql.Driver, error) {
	r.mu.RLock()
	if drv, ok := r.tenantDrivers[tenantID]; ok {
		r.mu.RUnlock()
		return drv, nil
	}
	r.mu.RUnlock()

	dsn, err := r.resolveTenantDSN(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(dsn) == "" {
		return nil, nil
	}

	drv, err := entCrud.CreateDriver(r.driverName, dsn, r.enableTrace, r.enableMetrics)
	if err != nil {
		return nil, err
	}

	if err := waitForDBReady(context.Background(), drv.DB(), r.log); err != nil {
		_ = drv.Close()
		return nil, err
	}

	if r.enableMigrate {
		migrateClient := appEnt.NewClient(appEnt.Driver(drv))
		if err := createSchemaWithRetry(context.Background(), migrateClient, r.log); err != nil {
			_ = migrateClient.Close()
			_ = drv.Close()
			return nil, err
		}
		if err := migrateClient.Close(); err != nil {
			r.log.Warnf("close migrate client failed for tenant %d: %v", tenantID, err)
		}
	}

	r.mu.Lock()
	if existed, ok := r.tenantDrivers[tenantID]; ok {
		r.mu.Unlock()
		_ = drv.Close()
		return existed, nil
	}
	r.tenantDrivers[tenantID] = drv
	r.mu.Unlock()

	r.log.Infof("opened tenant DB connection for tenant %d", tenantID)
	return drv, nil
}

func (r *TenantDBResolver) resolveTenantDSN(ctx context.Context, tenantID uint32) (string, error) {
	r.mu.RLock()
	if dsn, ok := r.tenantDSNDBMap[tenantID]; ok {
		r.mu.RUnlock()
		return strings.TrimSpace(dsn), nil
	}
	if dsn, ok := r.tenantDSNEnvMap[tenantID]; ok {
		r.mu.RUnlock()
		return strings.TrimSpace(dsn), nil
	}
	template := r.tenantTemplate
	r.mu.RUnlock()

	if template == "" {
		return "", nil
	}

	meta, err := r.lookupTenantMeta(ctx, tenantID)
	if err != nil {
		return "", err
	}

	tenantIDStr := strconv.FormatUint(uint64(tenantID), 10)
	replacer := strings.NewReplacer(
		"{tenant_id}", tenantIDStr,
		"{tenant_code}", meta.code,
		"{tenant_domain}", meta.domain,
		"{database_name}", meta.code,
	)
	return strings.TrimSpace(replacer.Replace(template)), nil
}

func (r *TenantDBResolver) lookupTenantMeta(ctx context.Context, tenantID uint32) (*tenantMeta, error) {
	controlCtx := WithControlPlaneDB(ctx)
	row, err := r.controlPlaneDB.Tenant.Query().
		Where(tenantEnt.IDEQ(tenantID)).
		First(controlCtx)
	if err != nil {
		return nil, err
	}

	meta := &tenantMeta{
		id: tenantID,
	}
	if row.Code != nil {
		meta.code = strings.TrimSpace(*row.Code)
	}
	if row.Domain != nil {
		meta.domain = strings.TrimSpace(*row.Domain)
	}
	if meta.code == "" {
		meta.code = strconv.FormatUint(uint64(tenantID), 10)
	}
	return meta, nil
}

func parseTenantDSNMap(raw string) map[uint32]string {
	out := make(map[uint32]string)
	for _, entry := range strings.Split(strings.TrimSpace(raw), "|") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		parts := strings.SplitN(entry, "=", 2)
		if len(parts) != 2 {
			continue
		}
		id, err := strconv.ParseUint(strings.TrimSpace(parts[0]), 10, 32)
		if err != nil || id == 0 {
			continue
		}
		dsn := strings.TrimSpace(parts[1])
		if dsn == "" {
			continue
		}
		out[uint32(id)] = dsn
	}
	return out
}

func (r *TenantDBResolver) SetDBOverride(tenantID uint32, dsn string) {
	if r == nil || tenantID == 0 {
		return
	}

	r.mu.Lock()
	r.tenantDSNDBMap[tenantID] = strings.TrimSpace(dsn)
	drv := r.tenantDrivers[tenantID]
	delete(r.tenantDrivers, tenantID)
	r.mu.Unlock()

	if drv != nil {
		if err := drv.Close(); err != nil {
			r.log.Warnf("close tenant driver failed after db override update, tenant=%d err=%v", tenantID, err)
		}
	}
}

func (r *TenantDBResolver) DeleteDBOverride(tenantID uint32) {
	if r == nil || tenantID == 0 {
		return
	}

	r.mu.Lock()
	delete(r.tenantDSNDBMap, tenantID)
	drv := r.tenantDrivers[tenantID]
	delete(r.tenantDrivers, tenantID)
	r.mu.Unlock()

	if drv != nil {
		if err := drv.Close(); err != nil {
			r.log.Warnf("close tenant driver failed after db override delete, tenant=%d err=%v", tenantID, err)
		}
	}
}

func (r *TenantDBResolver) ReplaceDBOverrides(overrides map[uint32]string) {
	if r == nil {
		return
	}

	cleaned := make(map[uint32]string, len(overrides))
	for tenantID, dsn := range overrides {
		trimmed := strings.TrimSpace(dsn)
		if tenantID == 0 || trimmed == "" {
			continue
		}
		cleaned[tenantID] = trimmed
	}

	r.mu.Lock()
	r.tenantDSNDBMap = cleaned

	driversToClose := make([]*sql.Driver, 0, len(r.tenantDrivers))
	for tenantID, drv := range r.tenantDrivers {
		if _, ok := cleaned[tenantID]; !ok {
			driversToClose = append(driversToClose, drv)
			delete(r.tenantDrivers, tenantID)
		}
	}
	r.mu.Unlock()

	for _, drv := range driversToClose {
		if drv == nil {
			continue
		}
		if err := drv.Close(); err != nil {
			r.log.Warnf("close tenant driver failed while replacing db overrides: %v", err)
		}
	}
}

func (r *TenantDBResolver) SnapshotDBOverrides() map[uint32]string {
	if r == nil {
		return map[uint32]string{}
	}
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make(map[uint32]string, len(r.tenantDSNDBMap))
	for tenantID, dsn := range r.tenantDSNDBMap {
		out[tenantID] = dsn
	}
	return out
}

func resolveTenantIDForDriver(ctx context.Context) uint32 {
	if ctx == nil {
		return 0
	}
	if claims, err := appAuth.FromContext(ctx); err == nil && claims != nil {
		if tenantID := claims.GetTenantId(); tenantID > 0 {
			return tenantID
		}
	}
	if vc, ok := viewer.FromContext(ctx); ok {
		tenantID := uint32(vc.TenantID())
		if tenantID > 0 {
			return tenantID
		}
	}
	return 0
}

func isTruthy(v string) bool {
	switch strings.TrimSpace(strings.ToLower(v)) {
	case "1", "true", "on", "yes", "enabled":
		return true
	default:
		return false
	}
}
