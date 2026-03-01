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

// tenant_id  NULL  0 。
// 0 /， NULL 。

// Membership holds the schema definition for the Membership entity.
type Membership struct {
	ent.Schema
}

func (Membership) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "sys_memberships",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("成员关联表"),
	}
}

// Fields of the Membership.
func (Membership) Fields() []ent.Field {
	return []ent.Field{
		field.Uint32("user_id").
			Comment("User ID").
			Nillable(),

		// （：）
		field.Uint32("org_unit_id").
			Optional().
			Nillable().
			Comment("OrgUnit架构ID（单一，冗余/互斥）"),
		field.Uint32("position_id").
			Optional().
			Nillable().
			Comment("Position ID（单一，冗余/互斥）"),
		field.Uint32("role_id").
			Optional().
			Nillable().
			Comment("Role ID（单一，冗余/互斥）"),

		field.Bool("is_primary").
			Default(false).
			Nillable().
			Comment("是否主身份"),

		field.Time("start_at").
			Comment("生效时间").
			Optional().
			Nillable(),

		field.Time("end_at").
			Comment("失效时间").
			Optional().
			Nillable(),

		field.Time("assigned_at").
			Comment("分配时间（UTC）").
			Optional().
			Nillable(),
		field.Uint32("assigned_by").
			Comment("分配者User ID").
			Optional().
			Nillable(),

		field.Time("joined_at").
			Comment("加入时间（UTC）").
			Optional().
			Nillable(),

		field.Enum("status").
			Comment("Status").
			Optional().
			Nillable().
			Default("ACTIVE").
			NamedValues(
				"Active", "ACTIVE",
				"Disabled", "DISABLED",
				"Pending", "PENDING",
				"Invited", "INVITED",
				"Expired", "EXPIRED",
				"Rejected", "REJECTED",
			),
	}
}

// Mixin of the Membership.
func (Membership) Mixin() []ent.Mixin {
	return []ent.Mixin{
		tenantMixin.TenantMixin{},
		mixin.AutoIncrementId{},
		mixin.TimeAt{},
		mixin.OperatorID{},
		mixin.Remark{},
	}
}

// Indexes of the Membership.
func (Membership) Indexes() []ent.Index {
	return []ent.Index{
		// Tenant (user_id, org_unit_id, role_id, position_id)
		// NULL，Postgres  partial unique index
		index.Fields("tenant_id", "user_id").
			Unique().
			StorageKey("uix_sys_membership_tenant_user"),

		// TenantUser（is_primary）
		// is_primary  NULL/false，Postgres  partial unique index（ WHERE is_primary = true）
		index.Fields("tenant_id", "user_id", "is_primary").
			Unique().
			StorageKey("uix_sys_membership_tenant_user_primary"),

		// Tenant + User + Status + （）
		index.Fields("tenant_id", "user_id", "status", "start_at").
			StorageKey("idx_sys_membership_tenant_user_status_start_at"),

		// ，User/Tenant/OrgUnit/Role/Position
		index.Fields("user_id").
			StorageKey("idx_sys_membership_user_id"),
		index.Fields("tenant_id").
			StorageKey("idx_sys_membership_tenant_id"),
		index.Fields("org_unit_id").
			StorageKey("idx_sys_membership_org_unit_id"),
		index.Fields("role_id").
			StorageKey("idx_sys_membership_role_id"),
		index.Fields("position_id").
			StorageKey("idx_sys_membership_position_id"),

		//
		index.Fields("assigned_by").
			StorageKey("idx_sys_membership_assigned_by"),

		// Status
		index.Fields("status").
			StorageKey("idx_sys_membership_status"),
		index.Fields("start_at").
			StorageKey("idx_sys_membership_start_at"),
		index.Fields("end_at").
			StorageKey("idx_sys_membership_end_at"),

		// （）
		index.Fields("created_by", "created_at").
			StorageKey("idx_sys_membership_created_by_created_at"),
		index.Fields("created_at").
			StorageKey("idx_sys_membership_created_at"),
	}
}
