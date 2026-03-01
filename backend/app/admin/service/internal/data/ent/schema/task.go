package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	tenantMixin "redhare-admin/app/admin/service/internal/data/ent/schema/mixin"

	"github.com/tx7do/go-crud/entgo/mixin"

	taskV1 "redhare-admin/api/gen/go/task/service/v1"
)

// Task holds the schema definition for the Task entity.
type Task struct {
	ent.Schema
}

func (Task) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "sys_tasks",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("任务表"),
	}
}

// Fields of the Task.
func (Task) Fields() []ent.Field {
	return []ent.Field{
		field.Enum("type").
			Comment("任务Type").
			NamedValues(
				"Periodic", "PERIODIC",
				"Delay", "DELAY",
				"WaitResult", "WAIT_RESULT",
			).
			Default("PERIODIC").
			Optional().
			Nillable(),

		field.String("type_name").
			Comment("任务执行Type名").
			//Unique().
			Optional().
			Nillable(),

		field.String("task_payload").
			Comment("任务数据").
			SchemaType(map[string]string{
				dialect.MySQL:    "json",
				dialect.Postgres: "jsonb",
			}).
			Optional().
			Nillable(),

		field.String("cron_spec").
			Comment("cron表达式").
			Optional().
			Nillable(),

		field.JSON("task_options", &taskV1.TaskOption{}).
			Comment("任务选项").
			Optional(),

		field.Bool("enable").
			Comment("启用/禁用任务").
			Default(false).
			Optional().
			Nillable(),
	}
}

// Mixin of the Task.
func (Task) Mixin() []ent.Mixin {
	return []ent.Mixin{
		tenantMixin.TenantMixin{},
		mixin.AutoIncrementId{},
		mixin.TimeAt{},
		mixin.OperatorID{},
		mixin.Remark{},
	}
}

// Indexes of the Task.
func (Task) Indexes() []ent.Index {
	return []ent.Index{
		// Tenant type_name
		index.Fields("tenant_id", "type_name").
			Unique().
			StorageKey("idx_sys_task_tenant_type_name"),

		// Tenant + type，Type
		index.Fields("tenant_id", "type").
			StorageKey("idx_sys_task_tenant_type"),

		// Tenant + enable + created_at，Status/（）
		index.Fields("tenant_id", "enable", "created_at").
			StorageKey("idx_sys_task_tenant_enable_created_at"),

		// Tenant +  + Create Time，（）
		index.Fields("tenant_id", "created_by", "created_at").
			StorageKey("idx_sys_task_tenant_created_by_created_at"),

		// By tenant + create time, used for tenant-scoped time range queries and pagination
		index.Fields("tenant_id", "created_at").
			StorageKey("idx_sys_task_tenant_created_at"),
	}
}
