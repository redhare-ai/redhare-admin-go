package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/tx7do/go-crud/entgo/mixin"
)

// PermissionApi holds the schema definition for the PermissionApi entity.
type PermissionApi struct {
	ent.Schema
}

func (PermissionApi) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "sys_permission_apis",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("权限点与API接口关联表"),
	}
}

// Fields of the PermissionApi.
func (PermissionApi) Fields() []ent.Field {
	return []ent.Field{
		field.Uint32("permission_id").
			Comment("权限ID（关联sys_permissions.id）").
			Nillable(),

		field.Uint32("api_id").
			Comment("API资源ID（关联sys_apis.id）").
			Nillable(),
	}
}

// Mixin of the PermissionApi.
func (PermissionApi) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.AutoIncrementId{},
		mixin.TimeAt{},
		mixin.OperatorID{},
	}
}

// Indexes of the PermissionApi.
func (PermissionApi) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("permission_id", "api_id").
			Unique().
			StorageKey("uix_perm_api_permission_api_id"),

		// ： permission_id
		index.Fields("permission_id").
			StorageKey("idx_perm_api_permission_id"),

		// ： api_id
		index.Fields("api_id").
			StorageKey("idx_perm_api_api_id"),
	}
}
