package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	tenantMixin "redhare-admin/app/admin/service/internal/data/ent/schema/mixin"

	"github.com/tx7do/go-crud/entgo/mixin"

	permissionV1 "redhare-admin/api/gen/go/permission/service/v1"
)

// RoleMetadata Role（//）
type RoleMetadata struct {
	ent.Schema
}

func (RoleMetadata) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "sys_role_metadata",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("Role元数据"),
	}
}

// Fields of the RoleMetadata.
func (RoleMetadata) Fields() []ent.Field {
	return []ent.Field{
		field.Uint32("role_id").
			Comment("Role ID").
			Optional().
			Nillable(),

		field.Bool("is_template").
			Comment("是否是模版").
			Optional().
			Default(false).
			Nillable(),

		field.String("template_for").
			Comment("模板适用对象").
			Optional().
			Nillable(),

		field.Int32("template_version").
			Comment("模板版本号").
			Default(1).
			Optional().
			Nillable(),

		field.Int32("last_synced_version").
			Comment("上次同步的版本号").
			Optional().
			Nillable(),

		field.Time("last_synced_at").
			Comment("最后同步时间").
			Optional().
			Nillable(),

		field.Enum("sync_policy").
			Comment("同步策略").
			NamedValues(
				"Auto", "AUTO",
				"Manual", "MANUAL",
				"Blocked", "BLOCKED",
			).
			Default("AUTO").
			Optional().
			Nillable(),

		field.Enum("scope").
			Comment("作用域").
			NamedValues(
				"Platform", "PLATFORM",
				"Tenant", "TENANT",
			).
			Default("TENANT").
			Optional().
			Nillable(),

		field.JSON("custom_overrides", &permissionV1.RoleOverride{}).
			Comment("Tenant自定义覆盖项").
			Default(&permissionV1.RoleOverride{}),
	}
}

// Mixin of the RoleMetadata.
func (RoleMetadata) Mixin() []ent.Mixin {
	return []ent.Mixin{
		tenantMixin.TenantMixin{},
		mixin.AutoIncrementId{},
		mixin.TimeAt{},
		mixin.OperatorID{},
	}
}

// Indexes of the RoleMetadata.
func (RoleMetadata) Indexes() []ent.Index {
	return []ent.Index{
		// Tenant role_id （Tenant）
		index.Fields("tenant_id", "role_id").
			Unique().
			StorageKey("idx_role_metadata_tenant_role"),

		// Tenant/
		index.Fields("tenant_id", "is_template", "template_for", "template_version", "scope").
			Unique().
			StorageKey("idx_role_metadata_unique_template"),

		// （Tenant +  + ）
		index.Fields("tenant_id", "is_template", "template_for").
			StorageKey("idx_role_metadata_template_lookup"),

		// Role（Tenant）
		index.Fields("tenant_id", "scope", "role_id").
			StorageKey("idx_role_metadata_scope_role"),

		// （，Tenant）
		index.Fields("tenant_id", "last_synced_version").
			StorageKey("idx_role_metadata_last_synced_version"),

		// /（Tenant）
		index.Fields("tenant_id", "last_synced_at").
			StorageKey("idx_role_metadata_last_synced_at"),
	}
}
