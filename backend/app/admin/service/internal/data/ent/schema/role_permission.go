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

// RolePermission Role
type RolePermission struct {
	ent.Schema
}

func (RolePermission) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "sys_role_permissions",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("Role与权限关联表"),
	}
}

// Fields of the RolePermission.
func (RolePermission) Fields() []ent.Field {
	return []ent.Field{

		field.Uint32("role_id").
			Comment("API资源ID（关联sys_apis.id）").
			Nillable(),

		field.Uint32("permission_id").
			Comment("权限ID（关联sys_permissions.id）").
			Nillable(),

		field.Enum("effect").
			NamedValues(
				"Allow", "ALLOW",
				"Deny", "DENY",
			).
			Default("ALLOW").
			Comment("生效方式").
			Optional().
			Nillable(),

		field.Int32("priority").
			Comment("优先级（-100~100，值越大优先级越高）").
			Default(0).
			Optional().
			Nillable(),
	}
}

// Mixin of the RolePermission.
func (RolePermission) Mixin() []ent.Mixin {
	return []ent.Mixin{
		tenantMixin.TenantMixin{},
		mixin.AutoIncrementId{},
		mixin.TimeAt{},
		mixin.OperatorID{},
		mixin.SwitchStatus{},
	}
}

// Indexes of the RolePermission.
func (RolePermission) Indexes() []ent.Index {
	return []ent.Index{
		// Tenant：Tenant role + permission
		index.Fields("tenant_id", "role_id", "permission_id").
			Unique().
			StorageKey("uix_rp_tenant_role_permission"),

		// role + permission （ (optional)，Tenant）
		index.Fields("role_id", "permission_id").
			Unique().
			StorageKey("uix_rp_role_permission"),

		// /，Tenant/Role/
		index.Fields("tenant_id", "role_id").
			StorageKey("idx_rp_tenant_role"),
		index.Fields("tenant_id", "permission_id").
			StorageKey("idx_rp_tenant_permission"),
		index.Fields("role_id").
			StorageKey("idx_rp_role_id"),
		index.Fields("permission_id").
			StorageKey("idx_rp_permission_id"),
		index.Fields("tenant_id").
			StorageKey("idx_rp_tenant_id"),

		// /
		index.Fields("created_at").
			StorageKey("idx_rp_created_at"),
		index.Fields("created_by").
			StorageKey("idx_rp_created_by"),
	}
}
