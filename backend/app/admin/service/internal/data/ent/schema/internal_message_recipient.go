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

// InternalMessageRecipient holds the schema definition for the InternalMessageRecipient entity.
type InternalMessageRecipient struct {
	ent.Schema
}

func (InternalMessageRecipient) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "internal_message_recipients",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("站内信消息User接收信息表"),
	}
}

// Fields of the InternalMessageRecipient.
func (InternalMessageRecipient) Fields() []ent.Field {
	return []ent.Field{
		field.Uint32("message_id").
			Comment("站内信内容ID").
			Optional().
			Nillable(),

		field.Uint32("recipient_user_id").
			Comment("接收者User ID").
			Optional().
			Nillable(),

		field.Enum("status").
			Comment("消息Status").
			NamedValues(
				"Sent", "SENT",
				"Received", "RECEIVED",
				"Read", "READ",
				"Revoked", "REVOKED",
				"Deleted", "DELETED",
			).
			Optional().
			Nillable(),

		field.Time("received_at").
			Comment("消息到达User收件箱的时间").
			Optional().
			Nillable(),

		field.Time("read_at").
			Comment("User阅读消息的时间").
			Optional().
			Nillable(),
	}
}

// Mixin of the InternalMessageRecipient.
func (InternalMessageRecipient) Mixin() []ent.Mixin {
	return []ent.Mixin{
		tenantMixin.TenantMixin{},
		mixin.AutoIncrementId{},
		mixin.TimeAt{},
	}
}

func (InternalMessageRecipient) Indexes() []ent.Index {
	return []ent.Index{
		// Tenant + Create Time，Tenant
		index.Fields("tenant_id", "created_at").
			StorageKey("idx_internal_msg_recipient_tenant_created_at"),

		// Tenant + ID，（Tenant）
		index.Fields("tenant_id", "message_id").
			StorageKey("idx_internal_msg_recipient_tenant_message"),

		// Tenant +  + Create Time，User（）
		index.Fields("tenant_id", "recipient_user_id", "created_at").
			StorageKey("idx_internal_msg_recipient_tenant_recipient_created_at"),

		// By tenant + status + create time, used for status filtering and statistics
		index.Fields("tenant_id", "status", "created_at").
			StorageKey("idx_internal_msg_recipient_tenant_status_created_at"),

		// + Status + Create Time，UserStatus（Tenant， tenant_id）
		index.Fields("recipient_user_id", "status", "created_at").
			StorageKey("idx_internal_msg_recipient_recipient_status_created_at"),

		// + ，-
		index.Fields("message_id", "recipient_user_id").
			StorageKey("idx_internal_msg_recipient_message_recipient"),
	}
}
