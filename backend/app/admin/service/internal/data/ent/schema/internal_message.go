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

// InternalMessage holds the schema definition for the InternalMessage entity.
type InternalMessage struct {
	ent.Schema
}

func (InternalMessage) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "internal_messages",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("站内信消息表"),
	}
}

// Fields of the InternalMessage.
func (InternalMessage) Fields() []ent.Field {
	return []ent.Field{
		field.String("title").
			Comment("消息标题").
			Optional().
			Nillable(),

		field.String("content").
			Comment("消息内容").
			Optional().
			Nillable(),

		field.Uint32("sender_id").
			Comment("发送者User ID").
			Nillable(),

		field.Uint32("category_id").
			Comment("分类ID").
			Optional().
			Nillable(),

		field.Enum("status").
			Comment("消息Status").
			NamedValues(
				"Draft", "DRAFT",
				"Published", "PUBLISHED",
				"Scheduled", "SCHEDULED",
				"Revoked", "REVOKED",
				"Archived", "ARCHIVED",
				"Deleted", "DELETED",
			).
			Default("DRAFT").
			Optional().
			Nillable(),

		field.Enum("type").
			Comment("消息Type").
			NamedValues(
				"Notification", "NOTIFICATION",
				"Private", "PRIVATE",
				"Group", "GROUP",
			).
			Default("NOTIFICATION").
			Optional().
			Nillable(),
	}
}

// Mixin of the InternalMessage.
func (InternalMessage) Mixin() []ent.Mixin {
	return []ent.Mixin{
		tenantMixin.TenantMixin{},
		mixin.AutoIncrementId{},
		mixin.TimeAt{},
		mixin.OperatorID{},
	}
}

func (InternalMessage) Indexes() []ent.Index {
	return []ent.Index{
		// Tenant + Create Time，
		index.Fields("tenant_id", "created_at").
			StorageKey("idx_internal_msg_tenant_created_at"),

		// By tenant + status + create time, used for status filtering and statistics
		index.Fields("tenant_id", "status", "created_at").
			StorageKey("idx_internal_msg_tenant_status_created_at"),

		// Tenant +  + Create Time，
		index.Fields("tenant_id", "sender_id", "created_at").
			StorageKey("idx_internal_msg_tenant_sender_created_at"),

		// Tenant + ，
		index.Fields("tenant_id", "category_id").
			StorageKey("idx_internal_msg_tenant_category"),

		// Tenant +  + Create Time，
		index.Fields("tenant_id", "created_by", "created_at").
			StorageKey("idx_internal_msg_tenant_created_by_created_at"),
	}
}
