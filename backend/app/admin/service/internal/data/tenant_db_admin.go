package data

import (
	"context"
	sqlstd "database/sql"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	log "redhare-admin/pkg/applog"
	"redhare-admin/pkg/bootstrap"
	"redhare-admin/pkg/crypto"
)

const tenantDSNEncryptKeyEnv = "GWA_TENANT_DSN_ENCRYPT_KEY"

// TenantDBMapping stores control-plane tenant DB override mapping.
type TenantDBMapping struct {
	TenantID  uint32    `json:"tenant_id"`
	DSN       string    `json:"dsn"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
	UpdatedBy uint32    `json:"updated_by,omitempty"`
}

type tenantDBAdmin struct {
	log       *log.Helper
	db        *sqlstd.DB
	dialect   string
	resolver  *TenantDBResolver
	encryptor *crypto.Encryptor
}

var (
	tenantDBAdminMu   sync.RWMutex
	tenantDBAdminInst *tenantDBAdmin
)

func initTenantDBAdmin(ctx *bootstrap.Context, drv *entsql.Driver, resolver *TenantDBResolver) {
	if ctx == nil || drv == nil || resolver == nil {
		return
	}

	admin := &tenantDBAdmin{
		log:      ctx.NewLoggerHelper("tenant-db/admin"),
		db:       drv.DB(),
		dialect:  drv.Dialect(),
		resolver: resolver,
	}
	if key := strings.TrimSpace(os.Getenv(tenantDSNEncryptKeyEnv)); key != "" {
		encryptor, err := crypto.NewEncryptor(key)
		if err != nil {
			admin.log.Warnf("init tenant dsn encryptor failed: %v", err)
		} else {
			admin.encryptor = encryptor
		}
	}
	if admin.db == nil {
		return
	}

	if err := admin.ensureTable(context.Background()); err != nil {
		admin.log.Warnf("ensure tenant db mapping table failed: %v", err)
	} else {
		if err := admin.loadOverrides(context.Background()); err != nil {
			admin.log.Warnf("load tenant db overrides failed: %v", err)
		}
	}

	tenantDBAdminMu.Lock()
	tenantDBAdminInst = admin
	tenantDBAdminMu.Unlock()
}

func getTenantDBAdmin() *tenantDBAdmin {
	tenantDBAdminMu.RLock()
	defer tenantDBAdminMu.RUnlock()
	return tenantDBAdminInst
}

func ListTenantDBMappings(ctx context.Context) ([]*TenantDBMapping, error) {
	admin := getTenantDBAdmin()
	if admin == nil {
		return []*TenantDBMapping{}, nil
	}
	return admin.list(ctx)
}

func GetTenantDBMapping(ctx context.Context, tenantID uint32) (*TenantDBMapping, error) {
	admin := getTenantDBAdmin()
	if admin == nil || tenantID == 0 {
		return nil, nil
	}
	return admin.get(ctx, tenantID)
}

func UpsertTenantDBMapping(ctx context.Context, tenantID uint32, dsn string, updatedBy uint32) error {
	admin := getTenantDBAdmin()
	if admin == nil {
		return nil
	}
	return admin.upsert(ctx, tenantID, dsn, updatedBy)
}

func DeleteTenantDBMapping(ctx context.Context, tenantID uint32) error {
	admin := getTenantDBAdmin()
	if admin == nil {
		return nil
	}
	return admin.delete(ctx, tenantID)
}

func ReloadTenantDBMappings(ctx context.Context) error {
	admin := getTenantDBAdmin()
	if admin == nil {
		return nil
	}
	return admin.loadOverrides(ctx)
}

func (a *tenantDBAdmin) ensureTable(ctx context.Context) error {
	if a == nil || a.db == nil {
		return nil
	}

	query := `
CREATE TABLE IF NOT EXISTS sys_tenant_databases (
	tenant_id BIGINT PRIMARY KEY,
	dsn TEXT NOT NULL,
	updated_by BIGINT DEFAULT 0,
	updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
)`
	_, err := a.db.ExecContext(WithControlPlaneDB(ctx), query)
	return err
}

func (a *tenantDBAdmin) loadOverrides(ctx context.Context) error {
	if a == nil || a.db == nil || a.resolver == nil {
		return nil
	}

	rows, err := a.db.QueryContext(WithControlPlaneDB(ctx), `SELECT tenant_id, dsn FROM sys_tenant_databases`)
	if err != nil {
		return err
	}
	defer rows.Close()

	overrides := make(map[uint32]string)
	for rows.Next() {
		var (
			tenantID uint32
			dsn      string
		)
		if err := rows.Scan(&tenantID, &dsn); err != nil {
			return err
		}
		dsn, err = a.decryptDSN(dsn)
		if err != nil {
			return err
		}
		if tenantID == 0 || dsn == "" {
			continue
		}
		overrides[tenantID] = dsn
	}
	if err := rows.Err(); err != nil {
		return err
	}

	a.resolver.ReplaceDBOverrides(overrides)
	return nil
}

func (a *tenantDBAdmin) list(ctx context.Context) ([]*TenantDBMapping, error) {
	if a == nil || a.db == nil {
		return []*TenantDBMapping{}, nil
	}

	rows, err := a.db.QueryContext(
		WithControlPlaneDB(ctx),
		`SELECT tenant_id, dsn, updated_at, updated_by FROM sys_tenant_databases`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]*TenantDBMapping, 0, 16)
	for rows.Next() {
		var (
			item      TenantDBMapping
			updatedAt sqlstd.NullTime
			updatedBy sqlstd.NullInt64
		)
		if err := rows.Scan(&item.TenantID, &item.DSN, &updatedAt, &updatedBy); err != nil {
			return nil, err
		}
		item.DSN, err = a.decryptDSN(item.DSN)
		if err != nil {
			return nil, err
		}
		if updatedAt.Valid {
			item.UpdatedAt = updatedAt.Time
		}
		if updatedBy.Valid && updatedBy.Int64 > 0 {
			item.UpdatedBy = uint32(updatedBy.Int64)
		}
		items = append(items, &item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].TenantID < items[j].TenantID
	})
	return items, nil
}

func (a *tenantDBAdmin) get(ctx context.Context, tenantID uint32) (*TenantDBMapping, error) {
	if a == nil || a.db == nil {
		return nil, nil
	}

	row := a.db.QueryRowContext(
		WithControlPlaneDB(ctx),
		`SELECT tenant_id, dsn, updated_at, updated_by FROM sys_tenant_databases WHERE tenant_id = ?`,
		tenantID,
	)
	// postgres uses $1 placeholders.
	if a.dialect == dialect.Postgres {
		row = a.db.QueryRowContext(
			WithControlPlaneDB(ctx),
			`SELECT tenant_id, dsn, updated_at, updated_by FROM sys_tenant_databases WHERE tenant_id = $1`,
			tenantID,
		)
	}

	var (
		item      TenantDBMapping
		updatedAt sqlstd.NullTime
		updatedBy sqlstd.NullInt64
	)
	if err := row.Scan(&item.TenantID, &item.DSN, &updatedAt, &updatedBy); err != nil {
		if err == sqlstd.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	decryptedDSN, err := a.decryptDSN(item.DSN)
	if err != nil {
		return nil, err
	}
	item.DSN = decryptedDSN
	if updatedAt.Valid {
		item.UpdatedAt = updatedAt.Time
	}
	if updatedBy.Valid && updatedBy.Int64 > 0 {
		item.UpdatedBy = uint32(updatedBy.Int64)
	}
	return &item, nil
}

func (a *tenantDBAdmin) upsert(ctx context.Context, tenantID uint32, dsn string, updatedBy uint32) error {
	if a == nil || a.db == nil || a.resolver == nil {
		return nil
	}
	if tenantID == 0 || strings.TrimSpace(dsn) == "" {
		return fmt.Errorf("invalid tenant database mapping input")
	}

	dsn = strings.TrimSpace(dsn)
	encryptedDSN, err := a.encryptDSN(dsn)
	if err != nil {
		return err
	}
	now := time.Now()
	switch a.dialect {
	case dialect.Postgres:
		_, err = a.db.ExecContext(
			WithControlPlaneDB(ctx),
			`INSERT INTO sys_tenant_databases (tenant_id, dsn, updated_by, updated_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT (tenant_id) DO UPDATE
SET dsn = EXCLUDED.dsn, updated_by = EXCLUDED.updated_by, updated_at = EXCLUDED.updated_at`,
			tenantID, encryptedDSN, updatedBy, now,
		)
		if err != nil {
			return err
		}
	case dialect.SQLite:
		_, err = a.db.ExecContext(
			WithControlPlaneDB(ctx),
			`INSERT INTO sys_tenant_databases (tenant_id, dsn, updated_by, updated_at)
VALUES (?, ?, ?, ?)
ON CONFLICT(tenant_id) DO UPDATE SET
dsn = excluded.dsn,
updated_by = excluded.updated_by,
updated_at = excluded.updated_at`,
			tenantID, encryptedDSN, updatedBy, now,
		)
		if err != nil {
			return err
		}
	default: // mysql
		_, err = a.db.ExecContext(
			WithControlPlaneDB(ctx),
			`INSERT INTO sys_tenant_databases (tenant_id, dsn, updated_by, updated_at)
VALUES (?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
dsn = VALUES(dsn),
updated_by = VALUES(updated_by),
updated_at = VALUES(updated_at)`,
			tenantID, encryptedDSN, updatedBy, now,
		)
		if err != nil {
			return err
		}
	}

	a.resolver.SetDBOverride(tenantID, dsn)
	return nil
}

func (a *tenantDBAdmin) delete(ctx context.Context, tenantID uint32) error {
	if a == nil || a.db == nil || a.resolver == nil || tenantID == 0 {
		return nil
	}

	query := `DELETE FROM sys_tenant_databases WHERE tenant_id = ?`
	args := []any{tenantID}
	if a.dialect == dialect.Postgres {
		query = `DELETE FROM sys_tenant_databases WHERE tenant_id = $1`
	}
	if _, err := a.db.ExecContext(WithControlPlaneDB(ctx), query, args...); err != nil {
		return err
	}

	a.resolver.DeleteDBOverride(tenantID)
	return nil
}

func (a *tenantDBAdmin) encryptDSN(dsn string) (string, error) {
	dsn = strings.TrimSpace(dsn)
	if dsn == "" || a == nil || a.encryptor == nil {
		return dsn, nil
	}
	return a.encryptor.Encrypt(dsn)
}

func (a *tenantDBAdmin) decryptDSN(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	if a == nil || a.encryptor == nil {
		if crypto.IsEncrypted(raw) {
			return "", fmt.Errorf("tenant dsn is encrypted but %s is not configured", tenantDSNEncryptKeyEnv)
		}
		return raw, nil
	}
	return a.encryptor.Decrypt(raw)
}
