package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	tenantMixin "redhare-admin/app/admin/service/internal/data/ent/schema/mixin"

	"github.com/tx7do/go-crud/entgo/mixin"
)

// DictEntry holds the schema definition for the DictEntry entity.
type DictEntry struct {
	ent.Schema
}

func (DictEntry) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "sys_dict_entries",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("字典项表"),
	}
}

// Fields of the DictEntry.
func (DictEntry) Fields() []ent.Field {
	return []ent.Field{
		field.String("entry_value").
			Comment("字典项的实际值").
			NotEmpty().
			Nillable(),

		field.Int32("numeric_value").
			Comment("数值型值").
			Optional().
			Nillable(),
	}
}

// Mixin of the DictEntry.
func (DictEntry) Mixin() []ent.Mixin {
	return []ent.Mixin{
		tenantMixin.TenantMixin{},
		mixin.AutoIncrementId{},
		mixin.TimeAt{},
		mixin.OperatorID{},
		mixin.SortOrder{},
		mixin.IsEnabled{},
	}
}

// Edges of the DictEntry.
func (DictEntry) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("dict_type", DictType.Type).
			Ref("entries").
			Unique(),

		edge.To("i18ns", DictEntryI18n.Type).
			Required().
			Annotations(entsql.Annotation{
				OnDelete: entsql.Cascade,
			}).
			StorageKey(edge.Column("entry_id")),
	}
}

// Indexes of the DictEntry.
func (DictEntry) Indexes() []ent.Index {
	return []ent.Index{
		// Unique constraint: entry_value of the same type is unique under the same tenant
		index.Fields("tenant_id", "id", "entry_value").
			Unique().
			StorageKey("uix_sys_dict_entries_tenant_type_value"),

		// Common query: quickly find all entries by tenant + type
		index.Fields("tenant_id", "id").
			StorageKey("idx_sys_dict_entries_tenant_type"),

		// Common query: quickly find entry by tenant + value (tenant-scoped rapid positioning)
		index.Fields("tenant_id", "entry_value").
			StorageKey("idx_sys_dict_entries_tenant_entry_value"),

		// Single-column index: quickly query by entry_value (global or fuzzy search)
		index.Fields("entry_value").
			StorageKey("idx_sys_dict_entries_entry_value"),

		// Single-column index: quickly query/sort by numeric field
		index.Fields("numeric_value").
			StorageKey("idx_sys_dict_entries_numeric_value"),

		// Tenant
		index.Fields("tenant_id").
			StorageKey("idx_sys_dict_entries_tenant_id"),
	}
}
