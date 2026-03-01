package mixin

import (
	"context"

	"entgo.io/ent"
	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"entgo.io/ent/schema/mixin"

	"redhare-admin/pkg/middleware/auth"
)

// TenantMixin defines the data structure for enabling multi-tenancy on an Ent schema.
// It injects a `tenant_id` column and an automated query interceptor.
type TenantMixin struct {
	mixin.Schema
}

// Fields of the TenantMixin.
func (TenantMixin) Fields() []ent.Field {
	return []ent.Field{
		field.Uint32("tenant_id").
			Optional().
			Nillable().
			Comment("Tenant ID"),
	}
}

// Indexes of the TenantMixin.
func (TenantMixin) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id"),
	}
}

// TenantFilter is a custom modifier that applies the tenant constraint to the SQL query
func TenantFilter(tenantID uint32) func(*sql.Selector) {
	return func(s *sql.Selector) {
		s.Where(sql.EQ(s.C("tenant_id"), tenantID))
	}
}

// Interceptors of the TenantMixin.
func (TenantMixin) Interceptors() []ent.Interceptor {
	return []ent.Interceptor{
		ent.InterceptFunc(func(next ent.Querier) ent.Querier {
			return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
				// 1. Skip if there's no operator context (e.g. system background jobs or unauthenticated routes)
				operator, err := auth.FromContext(ctx)
				if err != nil || operator == nil {
					return next.Query(ctx, q)
				}

				// 2. We skip if the operator belongs to the platform (TenantID == 0)
				// Or if they explicitly bypass the tenant filter for a global operation
				if operator.GetTenantId() == 0 {
					return next.Query(ctx, q)
				}

				// 3. Inject the WHERE tenant_id = X clause into the query dynamically
				if filterable, ok := q.(interface {
					Modify(...func(*sql.Selector))
				}); ok {
					filterable.Modify(TenantFilter(operator.GetTenantId()))
				}

				return next.Query(ctx, q)
			})
		}),
	}
}

// Hooks enforces tenant safety for write operations.
// Create: force-inject tenant_id from auth context for tenant users.
// Update/Delete: auto-append tenant predicate to prevent cross-tenant writes.
func (TenantMixin) Hooks() []ent.Hook {
	return []ent.Hook{
		func(next ent.Mutator) ent.Mutator {
			return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
				operator, err := auth.FromContext(ctx)
				if err != nil || operator == nil {
					return next.Mutate(ctx, m)
				}

				tenantID := operator.GetTenantId()
				if tenantID == 0 {
					return next.Mutate(ctx, m)
				}

				switch op := m.Op(); {
				case op.Is(ent.OpCreate):
					if value, exists := m.Field("tenant_id"); exists {
						if parsed, ok := parseTenantFieldValue(value); ok && parsed != 0 && parsed != tenantID {
							return nil, auth.ErrUnauthorizedTenantAccess
						}
					}
					if err = m.SetField("tenant_id", tenantID); err != nil {
						return nil, err
					}

				case op.Is(ent.OpUpdate | ent.OpUpdateOne | ent.OpDelete | ent.OpDeleteOne):
					if scopedMutation, ok := m.(interface{ WhereP(...func(*sql.Selector)) }); ok {
						scopedMutation.WhereP(TenantFilter(tenantID))
					}

					// Prevent malicious tenant_id reassignment in updates.
					if op.Is(ent.OpUpdate | ent.OpUpdateOne) {
						if value, exists := m.Field("tenant_id"); exists {
							if parsed, ok := parseTenantFieldValue(value); ok && parsed != 0 && parsed != tenantID {
								return nil, auth.ErrUnauthorizedTenantAccess
							}
							if err = m.SetField("tenant_id", tenantID); err != nil {
								return nil, err
							}
						}
					}
				}

				return next.Mutate(ctx, m)
			})
		},
	}
}

func parseTenantFieldValue(v any) (uint32, bool) {
	switch value := v.(type) {
	case uint8:
		return uint32(value), true
	case uint16:
		return uint32(value), true
	case uint32:
		return value, true
	case uint64:
		return uint32(value), true
	case int8:
		return uint32(value), value >= 0
	case int16:
		return uint32(value), value >= 0
	case int32:
		return uint32(value), value >= 0
	case int:
		return uint32(value), value >= 0
	case int64:
		return uint32(value), value >= 0
	case *uint32:
		if value == nil {
			return 0, false
		}
		return *value, true
	}
	return 0, false
}
