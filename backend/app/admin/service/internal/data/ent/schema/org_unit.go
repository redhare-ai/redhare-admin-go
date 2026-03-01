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

type OrgUnit struct {
	ent.Schema
}

func (OrgUnit) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "sys_org_units",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("OrgUnit单元表"),
	}
}

func (OrgUnit) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").
			NotEmpty().
			Nillable().
			Comment("Name"),

		field.String("code").
			Optional().
			Nillable().
			Comment("唯一编码（可用于导入/识别）"),

		field.Uint32("leader_id").
			Optional().
			Nillable().
			Comment("负责人User ID"),

		field.Enum("type").
			NamedValues(
				"Company", "COMPANY",
				"Division", "DIVISION",
				"Department", "DEPARTMENT",
				"Team", "TEAM",
				"Project", "PROJECT",
				"Committee", "COMMITTEE",
				"Region", "REGION",
				"Other", "OTHER",
			).
			Nillable().
			Default("DEPARTMENT").
			Comment("OrgUnitType"),

		field.Strings("business_scopes").
			Optional().
			Comment("OrgUnit的业务范围/服务条线"),

		field.String("external_id").
			Optional().
			Nillable().
			Comment("外部System ID"),

		field.Bool("is_legal_entity").
			Optional().
			Nillable().
			Default(false).
			Comment("是否为法定主体"),

		field.String("registration_number").
			Optional().
			Nillable().
			Comment("注册号/统一社会信用Code"),

		field.String("tax_id").
			Optional().
			Nillable().
			Comment("税号"),

		field.Uint32("legal_entity_org_id").
			Optional().
			Nillable().
			Comment("关联的法定主体Org Unit ID"),

		field.String("address").
			Optional().
			Nillable().
			Comment("详细地址"),

		field.String("phone").
			Optional().
			Nillable().
			Comment("联系电话"),

		field.String("email").
			Optional().
			Nillable().
			Comment("联系邮箱"),

		field.String("timezone").
			Optional().
			Nillable().
			Comment("时区"),

		field.String("country").
			Optional().
			Nillable().
			Comment("国家/地区Code"),

		field.Float("latitude").
			Optional().
			Nillable().
			Comment("纬度"),

		field.Float("longitude").
			Optional().
			Nillable().
			Comment("经度"),

		field.Time("start_at").
			Comment("生效时间（UTC）").
			Optional().
			Nillable(),

		field.Time("end_at").
			Comment("结束有效期（UTC）").
			Optional().
			Nillable(),

		field.Uint32("contact_user_id").
			Optional().
			Nillable().
			Comment("业务联系人User ID"),

		field.Strings("permission_tags").
			Optional().
			Comment("与权限/Role映射的标签"),
	}
}

func (OrgUnit) Mixin() []ent.Mixin {
	return []ent.Mixin{
		tenantMixin.TenantMixin{},
		mixin.AutoIncrementId{},
		mixin.TimeAt{},
		mixin.OperatorID{},
		mixin.SwitchStatus{},
		mixin.SortOrder{},
		mixin.Remark{},
		mixin.Description{},
		mixin.Tree[OrgUnit]{},
		mixin.TreePath{},
	}
}

func (OrgUnit) Indexes() []ent.Index {
	return []ent.Index{
		// Tenant

		// Tenant +  name （Name）
		index.Fields("tenant_id", "parent_id", "name").
			Unique().
			StorageKey("uix_org_tenant_parent_name"),

		// Tenant +  path （）
		index.Fields("tenant_id", "parent_id", "path").
			Unique().
			StorageKey("uix_org_tenant_parent_path"),

		// （）
		index.Fields("tenant_id", "path").
			StorageKey("idx_org_tenant_path"),

		// Parent ID index for tree structure and child node queries
		index.Fields("parent_id").
			StorageKey("idx_org_parent_id"),

		// /，
		index.Fields("leader_id").
			StorageKey("idx_org_leader_id"),
		index.Fields("contact_user_id").
			StorageKey("idx_org_contact_user_id"),

		// Type、ID、
		index.Fields("type").
			StorageKey("idx_org_type"),
		index.Fields("external_id").
			StorageKey("idx_org_external_id"),
		index.Fields("is_legal_entity").
			StorageKey("idx_org_is_legal_entity"),

		// /
		index.Fields("start_at").
			StorageKey("idx_org_start_at"),
		index.Fields("end_at").
			StorageKey("idx_org_end_at"),

		// tenant + code ，Tenant（）
		index.Fields("tenant_id", "code").
			Unique().
			StorageKey("uix_org_tenant_code"),

		// （）
		index.Fields("created_by", "created_at").
			StorageKey("idx_org_created_by_created_at"),
		index.Fields("tenant_id", "created_at").
			StorageKey("idx_org_tenant_created_at"),
		index.Fields("created_at").
			StorageKey("idx_org_created_at"),
	}
}
