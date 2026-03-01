package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/tx7do/go-crud/entgo/mixin"

	resourceV1 "redhare-admin/api/gen/go/resource/service/v1"
)

// Menu holds the schema definition for the Menu entity.
type Menu struct {
	ent.Schema
}

func (Menu) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "sys_menus",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("菜单资源表"),
	}
}

// Fields of the Menu.
func (Menu) Fields() []ent.Field {
	return []ent.Field{
		field.Enum("type").
			Comment("菜单Type CATALOG: 目录 MENU: 菜单 BUTTON: 按钮 EMBEDDED: 内嵌 LINK: 外链").
			NamedValues(
				"Catalog", "CATALOG",
				"Menu", "MENU",
				"Button", "BUTTON",
				"Embedded", "EMBEDDED",
				"Link", "LINK",
			).
			Default("MENU").
			Optional().
			Nillable(),

		field.String("path").
			Comment("路径,当其Type为'按钮'的时候对应的数据操作名,例如:/identity.service.v1.UserService/Login").
			Default("").
			Optional().
			Nillable(),

		field.String("redirect").
			Comment("重定向地址").
			Optional().
			Nillable(),

		field.String("alias").
			Comment("路由别名").
			Optional().
			Nillable(),

		field.String("name").
			Comment("路由命名，然后我们可以使用 name 而不是 path 来传递 to 属性给 <router-link>。").
			Optional().
			Nillable(),

		field.String("component").
			Comment("前端页面组件").
			Default("").
			Optional().
			Nillable(),

		field.JSON("meta", &resourceV1.MenuMeta{}).
			Comment("路由元信息").
			Optional().
			Annotations(
				entsql.Annotation{ /* 选填 */ },
			),
	}
}

func (Menu) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.AutoIncrementId{},
		mixin.TimeAt{},
		mixin.OperatorID{},
		mixin.Tree[Menu]{},
		//mixin.TreePath{},
		mixin.Remark{},
		mixin.SwitchStatus{},
	}
}

// Indexes of the Menu.
func (Menu) Indexes() []ent.Index {
	return []ent.Index{
		// name （Name）
		index.Fields("parent_id", "name").
			Unique().
			StorageKey("idx_sys_menu_parent_name"),

		// path （）
		index.Fields("parent_id", "path").
			Unique().
			StorageKey("idx_sys_menu_parent_path"),

		// （）
		index.Fields("path").
			StorageKey("idx_sys_menu_path"),

		// ， alias
		index.Fields("alias").
			StorageKey("idx_sys_menu_alias"),

		// （）
		index.Fields("component").
			StorageKey("idx_sys_menu_component"),

		// Type（//）
		index.Fields("type").
			StorageKey("idx_sys_menu_type"),

		// Status（/）
		index.Fields("status").
			StorageKey("idx_sys_menu_status"),

		// Parent ID index for tree structure and child node queries
		index.Fields("parent_id").
			StorageKey("idx_sys_menu_parent"),

		// + Create Time，（）
		index.Fields("created_by", "created_at").
			StorageKey("idx_sys_menu_created_by_created_at"),

		// Create time index for list pagination and time range queries
		index.Fields("created_at").
			StorageKey("idx_sys_menu_created_at"),
	}
}
