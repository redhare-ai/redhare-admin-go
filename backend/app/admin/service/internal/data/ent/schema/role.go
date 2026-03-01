package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	tenantMixin "redhare-admin/app/admin/service/internal/data/ent/schema/mixin"

	"github.com/tx7do/go-crud/entgo/mixin"
)

// Role holds the schema definition for the Role entity.
type Role struct {
	ent.Schema
}

func (Role) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "sys_roles",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("Role表"),
	}
}

// Fields of the Role.
func (Role) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").
			Comment("RoleName").
			NotEmpty().
			Optional().
			Nillable(),

		field.String("code").
			Comment("Role标识").
			NotEmpty().
			Optional().
			Nillable(),

		field.Bool("is_protected").
			Comment("是否受保护的Role").
			Default(false).
			Nillable(),

		field.Enum("type").
			Comment("RoleType").
			NamedValues(
				"System", "SYSTEM",
				"Template", "TEMPLATE",
				"Tenant", "TENANT",
			).
			Default("TENANT").
			Nillable(),
	}
}

// Mixin of the Role.
func (Role) Mixin() []ent.Mixin {
	return []ent.Mixin{
		tenantMixin.TenantMixin{},
		mixin.AutoIncrementId{},
		mixin.TimeAt{},
		mixin.OperatorID{},
		mixin.Remark{},
		mixin.Description{},
		mixin.SortOrder{},
		mixin.SwitchStatus{},
	}
}

// Indexes of the Role.
func (Role) Indexes() []ent.Index {
	return []ent.Index{
		// Tenant dimension unique: code is unique under the same tenant
		index.Fields("tenant_id", "code").
			Unique().
			StorageKey("uix_sys_roles_tenant_code"),

		// Tenant name
		index.Fields("tenant_id", "name").
			StorageKey("idx_sys_roles_tenant_name"),
		// name （/）
		index.Fields("name").
			StorageKey("idx_sys_roles_name"),

		// code （Tenant）
		index.Fields("code").
			StorageKey("idx_sys_roles_code"),

		// Tenant
		index.Fields("tenant_id").
			StorageKey("idx_sys_roles_tenant_id"),

		// /Status
		index.Fields("is_protected").
			StorageKey("idx_sys_roles_is_protected"),
		index.Fields("status").
			StorageKey("idx_sys_roles_status"),

		// /
		index.Fields("sort_order").
			StorageKey("idx_sys_roles_sort_order"),
		index.Fields("created_at").
			StorageKey("idx_sys_roles_created_at"),

		// （audit）
		index.Fields("created_by").
			StorageKey("idx_sys_roles_created_by"),
	}
}
