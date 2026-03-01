package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/tx7do/go-crud/entgo/mixin"
)

// PermissionMenu holds the schema definition for the PermissionMenu entity.
type PermissionMenu struct {
	ent.Schema
}

func (PermissionMenu) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "sys_permission_menus",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("权限点与前端菜单关联表"),
	}
}

// Fields of the PermissionMenu.
func (PermissionMenu) Fields() []ent.Field {
	return []ent.Field{
		field.Uint32("permission_id").
			Comment("权限ID（关联sys_permissions.id）").
			Nillable(),

		field.Uint32("menu_id").
			Comment("菜单ID（关联sys_menus.id）").
			Nillable(),
	}
}

// Mixin of the PermissionMenu.
func (PermissionMenu) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.AutoIncrementId{},
		mixin.TimeAt{},
		mixin.OperatorID{},
	}
}

// Indexes of the PermissionMenu.
func (PermissionMenu) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("permission_id", "menu_id").
			Unique().
			StorageKey("uix_perm_menu_permission_menu_id"),

		// ： permission_id
		index.Fields("permission_id").
			StorageKey("idx_perm_menu_permission_id"),

		// ： menu_id
		index.Fields("menu_id").
			StorageKey("idx_perm_menu_menu_id"),
	}
}
