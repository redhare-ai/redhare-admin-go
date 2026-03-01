package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	tenantMixin "redhare-admin/app/admin/service/internal/data/ent/schema/mixin"

	"github.com/tx7do/go-crud/entgo/mixin"

	auditV1 "redhare-admin/api/gen/go/audit/service/v1"
)

// DataAccessAuditLog holds the schema definition for the DataAccessAuditLog entity.
type DataAccessAuditLog struct {
	ent.Schema
}

func (DataAccessAuditLog) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "sys_data_access_audit_logs",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("Data Access Audit Log表"),
	}
}

// Fields of the DataAccessAuditLog.
func (DataAccessAuditLog) Fields() []ent.Field {
	return []ent.Field{
		field.Uint32("user_id").
			Comment("操作者User ID").
			Optional().
			Nillable(),

		field.String("username").
			Comment("操作者账号名").
			Optional().
			Nillable(),

		field.String("ip_address").
			Comment("IP地址").
			Optional().
			Nillable(),

		field.JSON("geo_location", &auditV1.GeoLocation{}).
			Comment("地理位置(来自IP库)").
			Optional(),

		field.JSON("device_info", &auditV1.DeviceInfo{}).
			Comment("设备信息").
			Optional(),

		field.String("request_id").
			Comment("全局请求ID").
			Optional().
			Nillable(),

		field.String("trace_id").
			Comment("全局链路追踪ID").
			Optional().
			Nillable(),

		field.String("data_source").
			Comment("数据源Type").
			Optional().
			Nillable(),

		field.String("table_name").
			Comment("数据表名").
			Optional().
			Nillable(),

		field.String("data_id").
			Comment("数据主键ID").
			Optional().
			Nillable(),

		field.Enum("access_type").
			Comment("数据访问Type").
			NamedValues(
				"Select", "SELECT",
				"Insert", "INSERT",
				"Update", "UPDATE",
				"Delete", "DELETE",
				"View", "VIEW",
				"BulkRead", "BULK_READ",
				"Export", "EXPORT",
				"import", "IMPORT",
				"DDLCreate", "DDL_CREATE",
				"DDLAlter", "DDL_ALTER",
				"DDLDrop", "DDL_DROP",
				"MetadataRead", "METADATA_READ",
				"Scan", "SCAN",
				"AdminOperation", "ADMIN_OPERATION",
				"Other", "OTHER",
			).
			Optional().
			Nillable(),

		field.String("sql_digest").
			Comment("执行的SQL语句摘要").
			Optional().
			Nillable(),

		field.String("sql_text").
			Comment("执行的SQL语句").
			Optional().
			Nillable(),

		field.Uint32("affected_rows").
			Comment("影响行数").
			Optional().
			Nillable(),

		field.Uint32("latency_ms").
			Comment("延迟时间（毫秒）").
			Optional().
			Nillable(),

		field.Bool("success").
			Comment("操作结果").
			Optional().
			Nillable(),

		field.Enum("sensitive_level").
			Comment("数据敏感级别").
			NamedValues(
				"Public", "PUBLIC",
				"Internal", "INTERNAL",
				"Confidential", "CONFIDENTIAL",
				"Secret", "SECRET",
			).
			Optional().
			Nillable(),

		field.Bool("data_masked").
			Comment("是否已脱敏").
			Optional().
			Nillable(),

		field.String("masking_rules").
			Comment("脱敏规则").
			Optional().
			Nillable(),

		field.String("business_purpose").
			Comment("业务处理目的").
			Optional().
			Nillable(),

		field.String("data_category").
			Comment("数据分类标签").
			Optional().
			Nillable(),

		field.String("db_user").
			Comment("数据库User").
			Optional().
			Nillable(),

		field.String("log_hash").
			Comment("Log Content哈希（SHA256，十六进制字符串）").
			Optional().
			Nillable(),

		field.Bytes("signature").
			Comment("日志数字签名").
			Optional().
			Nillable(),
	}
}

// Mixin of the DataAccessAuditLog.
func (DataAccessAuditLog) Mixin() []ent.Mixin {
	return []ent.Mixin{
		tenantMixin.TenantMixin{},
		mixin.AutoIncrementId{},
		mixin.CreatedAt{},
	}
}

// Indexes
func (DataAccessAuditLog) Indexes() []ent.Index {
	return []ent.Index{
		// ：User//
		index.Fields("user_id"),
		index.Fields("username"),
		index.Fields("request_id"),
		index.Fields("trace_id"),

		// IP  IP+
		index.Fields("ip_address"),
		index.Fields("ip_address", "created_at"),

		// Tenant + （）
		index.Fields("created_at"),
		index.Fields("tenant_id", "created_at"),
		// Tenant+User+（/）
		index.Fields("tenant_id", "user_id", "created_at"),

		// ：、/、ID
		index.Fields("data_source", "table_name", "data_id"),

		// Type（/）
		index.Fields("access_type"),
		index.Fields("access_type", "success", "created_at"),

		// SQL ： SQL /
		index.Fields("sql_digest"),

		//
		index.Fields("data_masked"),
	}
}
