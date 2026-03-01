import os
import re

patterns = {
    r'创建时间索引用于列表分页与时间区间查询': 'Create time index for list pagination and time range queries',
    r'父节点索引，用于树结构查询及子节点检索': 'Parent ID index for tree structure and child node queries',
    r'时间范围查询索引（生效/结束/分配时间）': 'Time range query index (effective/end/assign time)',
    r'主标志与状态索引': 'Primary flag and status index',
    r'分配者索引，用于查询由谁分配': 'Assigner index, used to query who assigned',
    r'常用复合索引：按租户 \+ org_unit 快速定位某组织下的成员关联': 'Common composite index: quickly locate member associations under an org unit by tenant + org_unit',
    r'注意：如果希望只允许 is_primary = true 唯一（Postgres），需在迁移脚本使用 partial unique index（例如 WHERE is_primary = true）': 'Note: if you want to allow only is_primary = true to be unique (Postgres), you need to use a partial unique index in the migration script (e.g. WHERE is_primary = true)',
    r'标记当前是否为主要所属（用于单一场景）': 'Mark whether it is currently the primary affiliation (used for single scenarios)',
    r'分配审计字段（记录分配时刻与分配者）': 'Allocation audit fields (records allocation time and assigner)',
    r'可选：该关联的生效/结束时间': 'Optional: effective/end time of the association',
    r'可选：在该组织内的岗位/角色引用（冗余）': 'Optional: position/role reference within the org unit (redundant)',
    r'关联到组织单元（必填）': 'Associated with org unit (required)',
    r'租户维度唯一：同一租户下 code 唯一': 'Tenant dimension unique: code is unique under the same tenant',
    r'关联到 membership（必填）': 'Associated with membership (required)',
    r'按租户 \+ 状态 \+ 创建时间，用于状态过滤与统计': 'By tenant + status + create time, used for status filtering and statistics',
    r'快速查找某成员在租户下的主岗位': 'Quickly find the primary position of a member under a tenant',
    r'常用查询：在租户范围内按 position 查所有成员': 'Common query: find all members by position within the tenant scope',
    r'在 tenant 维度上保证唯一性，避免全局记录冲突': 'Ensure uniqueness on the tenant dimension to avoid global record conflicts',
    r'关联到岗位（必填）': 'Associated with position (required)',
    r'按租户 \+ 创建时间，用于租户范围的时间区间查询与分页': 'By tenant + create time, used for tenant-scoped time range queries and pagination',
    r'按租户 \+ 操作者，用于审计与变更追溯': 'By tenant + operator, used for audit and change traceability',
    r'常用查询：快速查找某成员在租户下的主角色': 'Common query: quickly find the primary role of a member under a tenant',
    r'常用查询：在租户范围内按 role 查所有成员': 'Common query: find all members by role within the tenant scope',
    r'关联到角色（必填）': 'Associated with role (required)',
    r'按租户 \+ user，用于查找用户的所有成员资格': 'By tenant + user, used to find all memberships of a user',
    r'关联到用户（必填）': 'Associated with user (required)',
    r'复合索引：按字典类型内的唯一值域查询（如："gender" 下的 "M"）': 'Composite index: query by unique value domain within dict type (e.g. "M" under "gender")',
    r'同一字典类型下的 name 也通常要求唯一（如："gender" 下的 "Male"）': 'Name under the same dict type is also usually required to be unique (e.g. "Male" under "gender")',
    r'用于同类型内的排序与顺序展示': 'Used for sorting and ordered display within the same type',
    r'用于按语言代码快速查询可用语言': 'Used to quickly query available languages by language code',
    r'时间段内的登录日志查询': 'Login log query within a time period',
    r'特定用户的登录历史': 'Login history of a specific user',
    r'特定租户和用户的历史记录': 'History records of a specific tenant and user',
    r'通过会话追踪同一登录下的所有访问': 'Track all accesses under the same login via session',
    r'按用户与状态过滤': 'Filter by user and status',
    r'按时间范围查询并分页': 'Query by time range and paginate',
    r'按组织结构展示或过滤时的索引': 'Index when displaying or filtering by organizational structure',
    r'由于树形结构的特性，name 不一定全局唯一，但通常在一个 parent 下唯一可以由业务层或增加组合约束保证（此处仅作索引）': 'Due to the characteristics of the tree structure, name is not necessarily globally unique, but usually uniqueness under a parent can be guaranteed by the business layer or adding composite constraints (here only as an index)',
    r'查询某应用的根组织或列表': 'Query the root organization or list of an app',
    r'复合唯一约束：确保同一租户下 username 唯一，避免重复注册': 'Composite unique constraint: ensure username is unique under the same tenant to avoid duplicate registration',
    r'同一租户下 email 也需要唯一': 'Email also needs to be unique under the same tenant',
    r'同一租户下 phone 也需要唯一': 'Phone also needs to be unique under the same tenant',
    r'在同一租户下，确保 credential_type, identifier 的唯一性': 'Ensure uniqueness of credential_type, identifier under the same tenant',
    r'快速定位具体的 credential（常用于登录）': 'Quickly locate specific credential (commonly used for login)',
    r'租户维度的查询过滤': 'Tenant dimension query filtering',
    r'快速查询主凭证/按装填过滤': 'Quick query of primary credentials/filter by status',
    r'确保同一用户不能有多个同类型的主凭证（利用部分唯一索引，如果 RDBMS 支持）': 'Ensure the same user cannot have multiple primary credentials of the same type (using partial unique index, if supported by RDBMS)',
    r'唯一约束：同一租户下 code 唯一': 'Unique constraint: code is unique under the same tenant',
    r'单列索引：按 name 快速查询（全局或模糊搜索场景）': 'Single-column index: quickly query by name (global or fuzzy search scenarios)',
    r'单列索引：按 group_id 快速查询': 'Single-column index: quickly query by group_id',
    r'常用于按用户查询': 'Commonly used to query by user',
    r'按 IP 查询与追踪': 'Query and trace by IP',
    r'会话与请求追踪': 'Session and request tracing',
    r'事件类型与状态常用于过滤': 'Event type and status are commonly used for filtering',
    r'多租户与时间范围查询': 'Multi-tenant and time range queries',
    r'唯一约束：同一租户下同一类型的 entry_value 唯一': 'Unique constraint: entry_value of the same type is unique under the same tenant',
    r'常用查询：按租户\+类型 查询该类型下所有条目': 'Common query: quickly find all entries by tenant + type',
    r'常用查询：按租户\+值 查询条目（租户范围内的快速定位）': 'Common query: quickly find entry by tenant + value (tenant-scoped rapid positioning)',
    r'单列索引：按 entry_value 快速查询（全局或模糊搜索）': 'Single-column index: quickly query by entry_value (global or fuzzy search)',
    r'单列索引：按数值字段快速查询/排序': 'Single-column index: quickly query/sort by numeric field',
    
    # Common short fields
    r'租户ID': 'Tenant ID',
    r'创建者ID': 'Creator ID',
    r'更新者ID': 'Updater ID',
    r'创建时间': 'Create Time',
    r'更新时间': 'Update Time',
    r'删除时间': 'Delete Time',
    r'备注': 'Remark',
    r'状态': 'Status',
    r'记录ID': 'Record ID',
    r'名称': 'Name',
    r'代码': 'Code',
    r'操作者ID': 'Operator ID',
    r'日志内容': 'Log Content',
    r'类型': 'Type',
    
    r'// 菜单信息': '// Menu information',
    r'// 角色信息': '// Role information',
    r'// 组织单元信息': '// OrgUnit information',
    r'// 用户信息': '// User information',
    r'// 租户信息': '// Tenant information',
    r'// 权限信息': '// Permission information',
    r'// 权限组信息': '// PermissionGroup information',
    r'// 字典类型信息': '// DictType information',
    r'// 字典项信息': '// DictEntry information',
    r'// 岗位信息': '// Position information',
    r'// 任务信息': '// Task information',
    r'// API信息': '// API information',
    r'// 内部消息信息': '// InternalMessage information',
    r'// 内部消息类别信息': '// InternalMessageCategory information',
    r'// 内部消息接收者信息': '// InternalMessageRecipient information',
    r'// 语言信息': '// Language information',
    r'// 登录策略信息': '// LoginPolicy information',
    r'// 文件信息': '// File information',
    r'// 权限审计日志': '// Permission Audit Log',
    r'// 操作审计日志': '// Operation Audit Log',
    r'// 数据访问审计日志': '// Data Access Audit Log',
    r'// 登录审计日志': '// Login Audit Log',
    r'// API审计日志': '// API Audit Log',
    r'// 成员资格': '// Membership',
    r'// 用户凭证': '// UserCredential',
}

def translate_file(filepath):
    with open(filepath, 'r', encoding='utf-8') as f:
        content = f.read()
    
    orig = content
    for pattern, replacement in patterns.items():
        content = re.sub(pattern, replacement, content)
        
    # Generic replacements
    content = re.sub(r'// (.*?)(（必填）|必填)', r'// \1 (required)', content)
    content = re.sub(r'// (.*?)(（可选）|可选)', r'// \1 (optional)', content)
    
    if orig != content:
        with open(filepath, 'w', encoding='utf-8') as f:
            f.write(content)
        return True
    return False

count = 0
for root, dirs, files in os.walk('./app/admin/service/internal'):
    for f in files:
        if f.endswith('.go') and 'data/ent' in root and 'data/ent/schema' not in root and 'data/ent/migrate' not in root:
            continue
        filepath = os.path.join(root, f)
        if translate_file(filepath):
            count += 1
            print(f"Translated: {filepath}")
print(f"Total files updated: {count}")
