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

// MembershipPosition
type MembershipPosition struct {
	ent.Schema
}

func (MembershipPosition) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "sys_membership_positions",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("成员与岗位关联表"),
	}
}

// Fields of the MembershipPosition.
func (MembershipPosition) Fields() []ent.Field {
	return []ent.Field{
		// Associated with membership (required)
		field.Uint32("membership_id").
			Comment("membership ID").
			Nillable(),

		// Associated with position (required)
		field.Uint32("position_id").
			Comment("岗位ID").
			Nillable(),

		field.Bool("is_primary").
			Comment("是否主岗位").
			Optional().
			Nillable().
			Default(false),

		field.Time("start_at").
			Comment("生效时间").
			Optional().
			Nillable(),

		field.Time("end_at").
			Comment("失效时间").
			Optional().
			Nillable(),

		field.Time("assigned_at").
			Comment("岗位分配时间").
			Optional().
			Nillable(),

		field.Uint32("assigned_by").
			Comment("分配者User ID").
			Optional().
			Nillable(),

		field.Enum("status").
			NamedValues(
				"Probation", "PROBATION",
				"Active", "ACTIVE",
				"Leave", "LEAVE",
				"Terminated", "TERMINATED",
				"Expired", "EXPIRED",
			).
			Default("ACTIVE").
			Comment("岗位Status"),
	}
}

// Mixin of the MembershipPosition.
func (MembershipPosition) Mixin() []ent.Mixin {
	return []ent.Mixin{
		tenantMixin.TenantMixin{},
		mixin.AutoIncrementId{},
		mixin.TimeAt{},
		mixin.OperatorID{},
		mixin.Remark{},
	}
}

// Indexes of the MembershipPosition.
func (MembershipPosition) Indexes() []ent.Index {
	return []ent.Index{
		// Ensure uniqueness on the tenant dimension to avoid global record conflicts
		index.Fields("tenant_id", "membership_id", "position_id").
			Unique().
			StorageKey("uix_mp_tenant_membership_pos"),

		// ：Tenant membership
		index.Fields("tenant_id", "membership_id").
			StorageKey("idx_mp_tenant_membership"),

		// Common query: find all members by position within the tenant scope
		index.Fields("tenant_id", "position_id").
			StorageKey("idx_mp_tenant_position"),

		// Quickly find the primary position of a member under a tenant
		index.Fields("tenant_id", "membership_id", "is_primary").
			StorageKey("idx_mp_tenant_membership_primary"),

		// （Tenant）
		index.Fields("tenant_id", "assigned_by").
			StorageKey("idx_mp_tenant_assigned_by"),
		index.Fields("assigned_by").
			StorageKey("idx_mp_assigned_by"),

		// /
		index.Fields("membership_id").
			StorageKey("idx_mp_membership_id"),
		index.Fields("position_id").
			StorageKey("idx_mp_position_id"),
		index.Fields("tenant_id").
			StorageKey("idx_mp_tenant_id"),
		index.Fields("is_primary").
			StorageKey("idx_mp_is_primary"),
		index.Fields("status").
			StorageKey("idx_mp_status"),
	}
}
