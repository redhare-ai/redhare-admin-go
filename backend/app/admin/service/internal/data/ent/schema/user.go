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

// User holds the schema definition for the User entity.
type User struct {
	ent.Schema
}

func (User) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "sys_users",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("User表"),
	}
}

// Fields of the User.
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.String("username").
			Comment("User名").
			//Unique().
			NotEmpty().
			Immutable().
			Optional().
			Nillable(),

		field.String("nickname").
			Comment("昵称").
			Optional().
			Nillable(),

		field.String("realname").
			Comment("真实名字").
			Optional().
			Nillable(),

		field.String("email").
			Comment("电子邮箱").
			MaxLen(320).
			Optional().
			Nillable(),

		field.String("mobile").
			Comment("手机号码").
			Default("").
			MaxLen(255).
			Optional().
			Nillable(),

		field.String("telephone").
			Comment("座机号码").
			Default("").
			MaxLen(255).
			Optional().
			Nillable(),

		field.String("avatar").
			Comment("头像").
			Optional().
			Nillable(),

		field.String("address").
			Comment("地址").
			Default("").
			Optional().
			Nillable(),

		field.String("region").
			Comment("国家地区").
			Default("").
			Optional().
			Nillable(),

		field.String("description").
			Comment("个人说明").
			MaxLen(1023).
			Optional().
			Nillable(),

		field.Enum("gender").
			Comment("性别").
			NamedValues(
				"Secret", "SECRET",
				"Male", "MALE",
				"Female", "FEMALE",
			).
			Default("SECRET").
			Optional().
			Nillable(),

		field.Time("last_login_at").
			Comment("最后一次登录的时间").
			Optional().
			Nillable(),

		field.String("last_login_ip").
			Comment("最后一次登录的IP").
			Optional().
			Nillable(),

		field.Time("locked_until").
			Comment("锁定截止时间").
			Optional().
			Nillable(),

		field.Enum("status").
			Comment("Status").
			Optional().
			Nillable().
			Default("NORMAL").
			NamedValues(
				"Normal", "NORMAL",
				"Disabled", "DISABLED",
				"Pending", "PENDING",
				"Locked", "LOCKED",
				"Expired", "EXPIRED",
				"Closed", "CLOSED",
			),
	}
}

// Mixin of the User.
func (User) Mixin() []ent.Mixin {
	return []ent.Mixin{
		tenantMixin.TenantMixin{},
		mixin.AutoIncrementId{},
		mixin.OperatorID{},
		mixin.TimeAt{},
		mixin.Remark{},
	}
}

// Indexes of the User.
func (User) Indexes() []ent.Index {
	return []ent.Index{
		// Tenant username
		index.Fields("tenant_id", "username").Unique().StorageKey("idx_sys_user_tenant_username"),

		// Tenant email （email ，DB  NULL）
		index.Fields("tenant_id", "email").Unique().StorageKey("idx_sys_user_tenant_email"),

		// Tenant + ，（，/）
		index.Fields("tenant_id", "mobile").StorageKey("idx_sys_user_tenant_mobile"),

		// Tenant + ，User
		index.Fields("tenant_id", "last_login_at").StorageKey("idx_sys_user_tenant_last_login_at"),

		// Tenant +  IP，
		index.Fields("tenant_id", "last_login_ip").StorageKey("idx_sys_user_tenant_last_login_ip"),

		// By tenant + operator, used for audit and change traceability
		index.Fields("tenant_id", "created_by").StorageKey("idx_sys_user_tenant_created_by"),

		// By tenant + create time, used for tenant-scoped time range queries and pagination
		index.Fields("tenant_id", "created_at").StorageKey("idx_sys_user_tenant_created_at"),
	}
}
