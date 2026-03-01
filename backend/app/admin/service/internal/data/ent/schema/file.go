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

// File holds the schema definition for the File entity.
type File struct {
	ent.Schema
}

func (File) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "files",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("文件表"),
	}
}

// Fields of the File.
func (File) Fields() []ent.Field {
	return []ent.Field{
		field.Enum("provider").
			Comment("OSS供应商").
			NamedValues(
				"Unknown", "UNKNOWN",
				"MinIO", "MINIO",
				"Aliyun", "ALIYUN",
				"Qiniu", "QINIU",
				"Tencent", "TENCENT",
				"AWS", "AWS",
				"Google", "GOOGLE",
				"Azure", "AZURE",
				"Baidu", "BAIDU",
				"Huawei", "HUAWEI",
				"Local", "LOCAL",
			).
			Default("MINIO").
			Optional().
			Nillable(),

		field.String("bucket_name").
			Comment("存储桶Name").
			Optional().
			Nillable(),

		field.String("file_directory").
			Comment("文件目录").
			Optional().
			Nillable(),

		field.String("file_guid").
			Comment("文件Guid").
			Optional().
			Nillable(),

		field.String("save_file_name").
			Comment("实际存储文件名").
			Optional().
			Nillable(),

		field.String("file_name").
			Comment("原始文件名").
			Optional().
			Nillable(),

		field.String("extension").
			Comment("文件扩展名").
			Optional().
			Nillable(),

		field.Uint64("size").
			Comment("文件长度，单位：字节").
			Optional().
			Nillable(),

		field.String("size_format").
			Comment("格式化后的文件长度字符串").
			Optional().
			Nillable(),

		field.String("link_url").
			Comment("链接地址").
			Optional().
			Nillable(),

		field.String("content_hash").
			Comment("文件内容hash值，防止上传重复文件").
			Optional().
			Nillable(),
	}
}

// Mixin of the File.
func (File) Mixin() []ent.Mixin {
	return []ent.Mixin{
		tenantMixin.TenantMixin{},
		mixin.AutoIncrementId{},
		mixin.TimeAt{},
		mixin.OperatorID{},
		mixin.Remark{},
	}
}

func (File) Indexes() []ent.Index {
	return []ent.Index{
		// Tenant
		index.Fields("tenant_id").
			StorageKey("idx_files_tenant_id"),

		// Tenant： GUID Tenant
		index.Fields("tenant_id", "file_guid").
			Unique().
			StorageKey("uix_files_tenant_file_guid"),

		// Tenant content_hash /（， Unique）
		index.Fields("tenant_id", "content_hash").
			StorageKey("idx_files_tenant_content_hash"),
		// content_hash （/Tenant）
		index.Fields("content_hash").
			StorageKey("idx_files_content_hash"),

		//
		index.Fields("bucket_name").
			StorageKey("idx_files_bucket_name"),
		index.Fields("file_name").
			StorageKey("idx_files_file_name"),
		index.Fields("extension").
			StorageKey("idx_files_extension"),
		index.Fields("size").
			StorageKey("idx_files_size"),

		// Create Time/（ mixin  created_at）
		index.Fields("created_at").
			StorageKey("idx_files_created_at"),
	}
}
