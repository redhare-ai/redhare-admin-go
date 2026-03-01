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

// MembershipRole Role
type MembershipRole struct {
	ent.Schema
}

func (MembershipRole) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "sys_membership_roles",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("成员与Role关联表"),
	}
}

func (MembershipRole) Fields() []ent.Field {
	return []ent.Field{
		field.Uint32("membership_id").
			Comment("membership ID").
			Nillable(),

		// Associated with role (required)
		field.Uint32("role_id").
			Comment("Role ID").
			Nillable(),

		// （UTC）
		field.Time("start_at").
			Optional().
			Nillable().
			Comment("生效时间（UTC）"),

		// （UTC）
		field.Time("end_at").
			Optional().
			Nillable().
			Comment("失效时间（UTC）"),

		// ：（UTC）
		field.Time("assigned_at").
			Comment("分配时间（UTC）").
			Optional().
			Nillable(),
		field.Uint32("assigned_by").
			Comment("分配者User ID").
			Optional().
			Nillable(),

		// Role（Role）
		field.Bool("is_primary").
			Comment("是否为主Role").
			Nillable().
			Default(false),

		field.Enum("status").
			NamedValues(
				"Pending", "PENDING",
				"Active", "ACTIVE",
				"Disabled", "DISABLED",
				"Expired", "EXPIRED",
			).
			Default("ACTIVE").
			Comment("岗位Status"),
	}
}

func (MembershipRole) Mixin() []ent.Mixin {
	return []ent.Mixin{
		tenantMixin.TenantMixin{},
		mixin.AutoIncrementId{},
		mixin.TimeAt{},
		mixin.OperatorID{},
	}
}

func (MembershipRole) Indexes() []ent.Index {
	return []ent.Index{
		// ：Tenant membership  role
		index.Fields("tenant_id", "membership_id", "role_id").
			Unique().
			StorageKey("uix_mr_tenant_membership_role"),

		// ：Tenant membership Role
		index.Fields("tenant_id", "membership_id").
			StorageKey("idx_mr_tenant_membership"),

		// Common query: find all members by role within the tenant scope
		index.Fields("tenant_id", "role_id").
			StorageKey("idx_mr_tenant_role"),

		// Common query: quickly find the primary role of a member under a tenant
		index.Fields("tenant_id", "membership_id", "is_primary").
			StorageKey("idx_mr_tenant_membership_primary"),

		// （Tenant）
		index.Fields("tenant_id", "assigned_by").
			StorageKey("idx_mr_tenant_assigned_by"),
		index.Fields("assigned_by").
			StorageKey("idx_mr_assigned_by"),

		// /
		index.Fields("role_id").
			StorageKey("idx_mr_role_id"),
		index.Fields("membership_id").
			StorageKey("idx_mr_membership_id"),
		index.Fields("tenant_id").
			StorageKey("idx_mr_tenant_id"),
		index.Fields("is_primary").
			StorageKey("idx_mr_is_primary"),
		index.Fields("status").
			StorageKey("idx_mr_status"),
	}
}
