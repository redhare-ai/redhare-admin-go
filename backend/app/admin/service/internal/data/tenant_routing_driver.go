package data

import (
	"context"

	"entgo.io/ent/dialect"
)

// tenantRoutingDriver routes SQL operations to tenant-specific drivers.
// It keeps Ent APIs unchanged and resolves the actual SQL driver from context.
type tenantRoutingDriver struct {
	resolver *TenantDBResolver
}

func newTenantRoutingDriver(resolver *TenantDBResolver) dialect.Driver {
	if resolver == nil {
		return nil
	}
	return &tenantRoutingDriver{resolver: resolver}
}

func (d *tenantRoutingDriver) Exec(ctx context.Context, query string, args, v any) error {
	drv, err := d.resolver.ResolveDriver(ctx)
	if err != nil {
		return err
	}
	return drv.Exec(ctx, query, args, v)
}

func (d *tenantRoutingDriver) Query(ctx context.Context, query string, args, v any) error {
	drv, err := d.resolver.ResolveDriver(ctx)
	if err != nil {
		return err
	}
	return drv.Query(ctx, query, args, v)
}

func (d *tenantRoutingDriver) Tx(ctx context.Context) (dialect.Tx, error) {
	drv, err := d.resolver.ResolveDriver(ctx)
	if err != nil {
		return nil, err
	}
	return drv.Tx(ctx)
}

func (d *tenantRoutingDriver) Close() error {
	return d.resolver.Close()
}

func (d *tenantRoutingDriver) Dialect() string {
	return d.resolver.Dialect()
}
