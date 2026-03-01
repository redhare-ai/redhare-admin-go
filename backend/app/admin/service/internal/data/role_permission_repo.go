package data

import (
	"context"
	"time"

	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-utils/copierutil"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/timeutil"
	"github.com/tx7do/go-utils/trans"
	"redhare-admin/pkg/applog"
	"redhare-admin/pkg/bootstrap"

	"redhare-admin/app/admin/service/internal/data/ent"
	"redhare-admin/app/admin/service/internal/data/ent/rolepermission"

	permissionV1 "redhare-admin/api/gen/go/permission/service/v1"
)

// RolePermissionRepo defines the data structure.
type RolePermissionRepo struct {
	log       *log.Helper
	entClient *entCrud.EntClient[*ent.Client]

	mapper          *mapper.CopierMapper[permissionV1.RolePermission, ent.RolePermission]
	statusConverter *mapper.EnumTypeConverter[permissionV1.RolePermission_Status, rolepermission.Status]
	effectConverter *mapper.EnumTypeConverter[permissionV1.RolePermission_EffectiveStatus, rolepermission.Effect]
}

// NewRolePermissionRepo creates a new instance.
func NewRolePermissionRepo(ctx *bootstrap.Context, entClient *entCrud.EntClient[*ent.Client]) *RolePermissionRepo {
	repo := &RolePermissionRepo{
		log:       ctx.NewLoggerHelper("role-permission/repo/admin-service"),
		entClient: entClient,
		mapper:    mapper.NewCopierMapper[permissionV1.RolePermission, ent.RolePermission](),
		statusConverter: mapper.NewEnumTypeConverter[permissionV1.RolePermission_Status, rolepermission.Status](
			permissionV1.RolePermission_Status_name,
			permissionV1.RolePermission_Status_value,
		),
		effectConverter: mapper.NewEnumTypeConverter[permissionV1.RolePermission_EffectiveStatus, rolepermission.Effect](
			permissionV1.RolePermission_EffectiveStatus_name,
			permissionV1.RolePermission_EffectiveStatus_value,
		),
	}

	repo.init()

	return repo
}

func (r *RolePermissionRepo) init() {
	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())

	r.mapper.AppendConverters(r.statusConverter.NewConverterPair())
	r.mapper.AppendConverters(r.effectConverter.NewConverterPair())
}

// CleanPermissions All
func (r *RolePermissionRepo) CleanPermissions(
	ctx context.Context,
	tx *ent.Tx,
	roleID uint32,
) error {
	if _, err := tx.RolePermission.Delete().
		Where(
			rolepermission.RoleIDEQ(roleID),
		).
		Exec(ctx); err != nil {
		r.log.Errorf("delete old role [%d] permissions failed: %s", roleID, err.Error())
		return permissionV1.ErrorInternalServerError("delete old role permissions failed")
	}
	return nil
}

// BatchCreate implements the BatchCreate method.
func (r *RolePermissionRepo) BatchCreate(ctx context.Context, tx *ent.Tx, datas []*permissionV1.RolePermission) error {
	if len(datas) == 0 {
		return nil
	}

	now := time.Now()

	builders := make([]*ent.RolePermissionCreate, 0, len(datas))
	for _, data := range datas {
		builder := tx.RolePermission.Create().
			SetNillableTenantID(data.TenantId).
			SetRoleID(data.GetRoleId()).
			SetPermissionID(data.GetPermissionId()).
			SetNillableStatus(r.statusConverter.ToEntity(data.Status)).
			SetNillableEffect(r.effectConverter.ToEntity(data.Effect)).
			SetNillablePriority(data.Priority).
			SetNillableCreatedBy(data.CreatedBy).
			SetCreatedAt(now)

		builders = append(builders, builder)
	}

	err := tx.RolePermission.CreateBulk(builders...).Exec(ctx)
	if err != nil {
		r.log.Errorf("batch create role permissions failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("batch create role permissions failed")
	}

	return nil
}

// Upsert CreateUpdateAssociate
func (r *RolePermissionRepo) Upsert(ctx context.Context, tx *ent.Tx, data *permissionV1.RolePermission) error {
	var operatorID *uint32
	if data.UpdatedBy != nil {
		operatorID = data.UpdatedBy
	} else {
		operatorID = data.CreatedBy
	}
	if operatorID == nil {
		r.log.Errorf("operator ID is nil for upsert role permission")
		return permissionV1.ErrorInternalServerError("operator ID is required for upsert role permission")
	}

	var now *time.Time
	if data.UpdatedAt != nil {
		t := timeutil.TimestamppbToTime(data.UpdatedAt)
		now = t
	} else if data.CreatedAt != nil {
		t := timeutil.TimestamppbToTime(data.CreatedAt)
		now = t
	}
	if now == nil {
		now = trans.Ptr(time.Now())
	}

	builder := tx.RolePermission.Create().
		SetNillableTenantID(data.TenantId).
		SetRoleID(data.GetRoleId()).
		SetPermissionID(data.GetPermissionId()).
		SetNillableStatus(r.statusConverter.ToEntity(data.Status)).
		SetNillableEffect(r.effectConverter.ToEntity(data.Effect)).
		SetNillablePriority(data.Priority).
		SetNillableCreatedBy(operatorID).
		SetNillableCreatedAt(now).
		OnConflictColumns(
			rolepermission.FieldTenantID,
			rolepermission.FieldPermissionID,
			rolepermission.FieldRoleID,
		).
		UpdateNewValues().
		SetUpdatedBy(*operatorID).
		SetUpdatedAt(*now)

	if data.Status != nil {
		builder.SetStatus(*r.statusConverter.ToEntity(data.Status))
	}
	if data.Effect != nil {
		builder.SetEffect(*r.effectConverter.ToEntity(data.Effect))
	}
	if data.Priority != nil {
		builder.SetPriority(*data.Priority)
	}

	err := builder.Exec(ctx)
	if err != nil {
		r.log.Errorf("create role permission failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("create role permission failed")
	}

	return nil
}

// AssignPermissions Assign
func (r *RolePermissionRepo) AssignPermissions(ctx context.Context, tx *ent.Tx,
	tenantID, operatorID uint32,
	roleID uint32, permissionIDs []uint32,
) error {
	if len(permissionIDs) == 0 {
		return nil
	}

	now := time.Now()

	for _, permissionID := range permissionIDs {
		rp := tx.RolePermission.
			Create().
			SetTenantID(tenantID).
			SetPermissionID(permissionID).
			SetRoleID(roleID).
			SetCreatedBy(operatorID).
			SetCreatedAt(now).
			OnConflictColumns(
				rolepermission.FieldTenantID,
				rolepermission.FieldPermissionID,
				rolepermission.FieldRoleID,
			).
			UpdateNewValues().
			SetUpdatedBy(operatorID).
			SetUpdatedAt(now)

		if err := rp.Exec(ctx); err != nil {
			r.log.Errorf("assign permission to role failed: %s", err.Error())
			return permissionV1.ErrorInternalServerError("assign permission to role failed")
		}
	}

	return nil
}

// ListPermissionIDs ID
func (r *RolePermissionRepo) ListPermissionIDs(ctx context.Context, roleID uint32) ([]uint32, error) {
	q := r.entClient.Client().RolePermission.Query().
		Where(
			rolepermission.RoleIDEQ(roleID),
		)

	intIDs, err := q.
		Select(rolepermission.FieldPermissionID).
		Ints(ctx)
	if err != nil {
		r.log.Errorf("query permission ids by role id failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query permission ids by role id failed")
	}
	ids := make([]uint32, len(intIDs))
	for i, v := range intIDs {
		ids[i] = uint32(v)
	}
	return ids, nil
}

// ListPermissionIDsByRoleIDs IDGet/FetchID
func (r *RolePermissionRepo) ListPermissionIDsByRoleIDs(ctx context.Context, roleIDs []uint32) ([]uint32, error) {
	q := r.entClient.Client().RolePermission.Query().
		Where(
			rolepermission.RoleIDIn(roleIDs...),
		)

	intIDs, err := q.
		Select(rolepermission.FieldPermissionID).
		Ints(ctx)
	if err != nil {
		r.log.Errorf("query permission ids by role ids failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query permission ids by role ids failed")
	}
	ids := make([]uint32, len(intIDs))
	for i, v := range intIDs {
		ids[i] = uint32(v)
	}
	return ids, nil
}

// RemovePermissions
// RolePermissionRepo defines the data structure.

// NewRolePermissionRepo creates a new instance.

// BatchCreate implements the BatchCreate method.

func (r *RolePermissionRepo) RemovePermissions(ctx context.Context, tenantID, roleID uint32, permissionIDs []uint32) error {
	_, err := r.entClient.Client().RolePermission.Delete().
		Where(
			rolepermission.And(
				rolepermission.RoleIDEQ(roleID),
				rolepermission.TenantIDEQ(tenantID),
				rolepermission.PermissionIDIn(permissionIDs...),
			),
		).
		Exec(ctx)
	if err != nil {
		r.log.Errorf("remove roles by role id failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("remove roles by role id failed")
	}
	return nil
}

// ListPermissionsByRoleID implements the ListPermissionsByRoleID method.
func (r *RolePermissionRepo) ListPermissionsByRoleID(ctx context.Context, roleID uint32) ([]*permissionV1.RolePermission, error) {
	entities, err := r.entClient.Client().RolePermission.Query().
		Where(
			rolepermission.RoleIDEQ(roleID),
		).
		All(ctx)
	if err != nil {
		r.log.Errorf("list role permissions by role id failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("list role permissions by role id failed")
	}

	results := make([]*permissionV1.RolePermission, 0, len(entities))
	for _, entity := range entities {
		results = append(results, r.mapper.ToDTO(entity))
	}

	return results, nil
}
