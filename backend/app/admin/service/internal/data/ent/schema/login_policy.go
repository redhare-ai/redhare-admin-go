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

// LoginPolicy holds the schema definition for the LoginPolicy entity.
type LoginPolicy struct {
	ent.Schema
}

func (LoginPolicy) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "sys_login_policies",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("登录策略表"),
	}
}

// Fields of the LoginPolicy.
func (LoginPolicy) Fields() []ent.Field {
	return []ent.Field{
		field.Uint32("target_id").
			Comment("目标User ID").
			Optional().
			Nillable(),

		field.String("value").
			Comment("限制值（如IP地址、MAC地址或地区Code）").
			Optional().
			Nillable(),

		field.String("reason").
			Comment("限制原因").
			Optional().
			Nillable(),

		field.Enum("type").
			Comment("限制Type").
			NamedValues(
				"Blacklist", "BLACKLIST",
				"Whitelist", "WHITELIST",
			).
			Default("BLACKLIST").
			Optional().
			Nillable(),

		field.Enum("method").
			Comment("限制方式").
			NamedValues(
				"Ip", "IP",
				"Mac", "MAC",
				"Region", "REGION",
				"Time", "TIME",
				"Device", "DEVICE",
			).
			Default("IP").
			Optional().
			Nillable(),
	}
}

// Mixin of the LoginPolicy.
func (LoginPolicy) Mixin() []ent.Mixin {
	return []ent.Mixin{
		tenantMixin.TenantMixin{},
		mixin.AutoIncrementId{},
		mixin.TimeAt{},
		mixin.OperatorID{},
	}
}

// Indexes of the LoginPolicy.
func (LoginPolicy) Indexes() []ent.Index {
	return []ent.Index{
		// Tenant + Type +  ，
		index.Fields("tenant_id", "target_id", "type", "method").Unique().
			StorageKey("uidx_sys_login_policy_tenant_target_type_method"),

		// ：Tenant + Type +
		index.Fields("tenant_id", "type", "method").
			StorageKey("idx_sys_login_policy_tenant_type_method"),

		// value （ IP、MAC、），Tenant
		index.Fields("tenant_id", "value").
			StorageKey("idx_sys_login_policy_tenant_value"),
	}
}
