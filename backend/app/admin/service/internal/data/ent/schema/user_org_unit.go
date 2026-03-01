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

// UserOrgUnit UserOrgUnit
type UserOrgUnit struct {
	ent.Schema
}

func (UserOrgUnit) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "sys_user_org_units",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("成员与OrgUnit单元关联表"),
	}
}

func (UserOrgUnit) Fields() []ent.Field {
	return []ent.Field{
		// user (required)
		field.Uint32("user_id").
			Comment("User ID").
			Nillable(),

		// Associated with org unit (required)
		field.Uint32("org_unit_id").
			Comment("OrgUnit单元 ID").
			Nillable(),

		// Optional: position/role reference within the org unit (redundant)
		field.Uint32("position_id").
			Optional().
			Nillable().
			Comment("岗位 ID（可选，冗余）"),

		// Optional: effective/end time of the association
		field.Time("start_at").
			Optional().
			Nillable().
			Comment("生效时间（UTC）"),
		field.Time("end_at").
			Optional().
			Nillable().
			Comment("结束时间（UTC）"),

		// Allocation audit fields (records allocation time and assigner)
		field.Time("assigned_at").
			Optional().
			Nillable().
			Comment("分配时间（UTC）"),
		field.Uint32("assigned_by").
			Optional().
			Nillable().
			Comment("分配者User ID"),

		// Mark whether it is currently the primary affiliation (used for single scenarios)
		field.Bool("is_primary").
			Default(false).
			Nillable().
			Comment("是否为主所属"),

		field.Enum("status").
			Comment("关联Status").
			Optional().
			Nillable().
			Default("ACTIVE").
			NamedValues(
				"Active", "ACTIVE",
				"Pending", "PENDING",
				"Inactive", "INACTIVE",
				"Suspended", "SUSPENDED",
				"Expired", "EXPIRED",
			),
	}
}

func (UserOrgUnit) Mixin() []ent.Mixin {
	return []ent.Mixin{
		tenantMixin.TenantMixin{},
		mixin.AutoIncrementId{},
		mixin.TimeAt{},
		mixin.OperatorID{},
		mixin.Remark{},
	}
}

func (UserOrgUnit) Indexes() []ent.Index {
	return []ent.Index{
		// Tenant (user_id, org_unit_id, position_id) ，
		index.Fields("tenant_id", "user_id", "org_unit_id", "position_id").
			Unique().
			StorageKey("uix_uou_tenant_user_org_pos"),

		// Note: if you want to allow only is_primary = true to be unique (Postgres), you need to use a partial unique index in the migration script (e.g. WHERE is_primary = true)
		index.Fields("tenant_id", "user_id", "is_primary").
			Unique().
			StorageKey("uix_uou_tenant_user_primary"),

		// ：Tenant + user
		index.Fields("tenant_id", "user_id").
			StorageKey("idx_uou_tenant_user"),

		// Common composite index: quickly locate member associations under an org unit by tenant + org_unit
		index.Fields("tenant_id", "org_unit_id").
			StorageKey("idx_uou_tenant_org_unit"),

		// ， user/org_unit/position/role
		index.Fields("user_id").
			StorageKey("idx_uou_user_id"),
		index.Fields("org_unit_id").
			StorageKey("idx_uou_org_unit_id"),
		index.Fields("position_id").
			StorageKey("idx_uou_position_id"),

		// Assigner index, used to query who assigned
		index.Fields("assigned_by").
			StorageKey("idx_uou_assigned_by"),

		// Primary flag and status index
		index.Fields("is_primary").
			StorageKey("idx_uou_is_primary"),
		index.Fields("status").
			StorageKey("idx_uou_status"),

		// Time range query index (effective/end/assign time)
		index.Fields("start_at").
			StorageKey("idx_uou_start_at"),
		index.Fields("end_at").
			StorageKey("idx_uou_end_at"),
		index.Fields("assigned_at").
			StorageKey("idx_uou_assigned_at"),

		// （）
		index.Fields("created_by", "created_at").
			StorageKey("idx_uou_created_by_created_at"),
		index.Fields("tenant_id", "created_at").
			StorageKey("idx_uou_tenant_created_at"),
		index.Fields("created_at").
			StorageKey("idx_uou_created_at"),
	}
}
