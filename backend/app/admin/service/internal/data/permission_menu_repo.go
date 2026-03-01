package data

import (
	"context"
	"time"

	entCrud "github.com/tx7do/go-crud/entgo"
	"redhare-admin/pkg/applog"
	"redhare-admin/pkg/bootstrap"

	"redhare-admin/app/admin/service/internal/data/ent"
	"redhare-admin/app/admin/service/internal/data/ent/permissionmenu"

	permissionV1 "redhare-admin/api/gen/go/permission/service/v1"
)

// PermissionMenuRepo defines the data structure.
type PermissionMenuRepo struct {
	log       *log.Helper
	entClient *entCrud.EntClient[*ent.Client]
}

// NewPermissionMenuRepo creates a new instance.
func NewPermissionMenuRepo(ctx *bootstrap.Context, entClient *entCrud.EntClient[*ent.Client]) *PermissionMenuRepo {
	return &PermissionMenuRepo{
		log:       ctx.NewLoggerHelper("permission-menu/repo/admin-service"),
		entClient: entClient,
	}
}

// CleanMenus All
func (r *PermissionMenuRepo) CleanMenus(
	ctx context.Context,
	tx *ent.Tx,
	permissionIDs []uint32,
) error {
	if _, err := tx.PermissionMenu.Delete().
		Where(
			permissionmenu.PermissionIDIn(permissionIDs...),
		).
		Exec(ctx); err != nil {
		r.log.Errorf("delete old permission menus failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("delete old permission menus failed")
	}
	return nil
}

// CleanNotExistMenus
func (r *PermissionMenuRepo) CleanNotExistMenus(
	ctx context.Context,
	tx *ent.Tx,
	permissionID uint32,
	menuIDs []uint32,
) error {
	if _, err := tx.PermissionMenu.Delete().
		Where(
			permissionmenu.MenuIDNotIn(menuIDs...),
			permissionmenu.PermissionIDEQ(permissionID),
		).
		Exec(ctx); err != nil {
		r.log.Errorf("clean not exists permission menus failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("clean not exists permission menus failed")
	}
	return nil
}

// AssignMenus Assign
func (r *PermissionMenuRepo) AssignMenus(ctx context.Context, permissionID uint32, menuIDs []uint32) (err error) {
	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				r.log.Errorf("transaction rollback failed: %s", rollbackErr.Error())
			}
			return
		}
		if commitErr := tx.Commit(); commitErr != nil {
			r.log.Errorf("transaction commit failed: %s", commitErr.Error())
			err = permissionV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	if err = r.CleanNotExistMenus(ctx, tx, permissionID, menuIDs); err != nil {
		return err
	}

	return r.AssignMenusWithTx(ctx, tx, permissionID, menuIDs)
}

// AssignMenusWithTx Assign
func (r *PermissionMenuRepo) AssignMenusWithTx(ctx context.Context, tx *ent.Tx, permissionID uint32, menuIDs []uint32) error {
	if len(menuIDs) == 0 {
		return nil
	}

	now := time.Now()

	for _, menuID := range menuIDs {
		pm := tx.PermissionMenu.
			Create().
			SetPermissionID(permissionID).
			SetMenuID(menuID).
			SetCreatedAt(now).
			OnConflictColumns(
				permissionmenu.FieldPermissionID,
				permissionmenu.FieldMenuID,
			).
			UpdateNewValues().
			SetUpdatedAt(now)
		if err := pm.Exec(ctx); err != nil {
			r.log.Errorf("assign permission menuIDs failed: %s", err.Error())
			return permissionV1.ErrorInternalServerError("assign permission menuIDs failed")
		}
	}

	return nil
}

// ListMenuIDs AssociateID
func (r *PermissionMenuRepo) ListMenuIDs(ctx context.Context, permissionIDs []uint32) ([]uint32, error) {
	q := r.entClient.Client().PermissionMenu.
		Query().
		Where(
			permissionmenu.PermissionIDIn(permissionIDs...),
		)

	intIDs, err := q.
		Select(permissionmenu.FieldMenuID).
		Ints(ctx)
	if err != nil {
		r.log.Errorf("list permission menus by permission id failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("list permission menus by permission id failed")
	}

	ids := make([]uint32, len(intIDs))
	for i, v := range intIDs {
		ids[i] = uint32(v)
	}
	return ids, nil
}

// Truncate Clear
func (r *PermissionMenuRepo) Truncate(ctx context.Context) error {
	builder := r.entClient.Client().PermissionMenu.Delete().
		Where(
			permissionmenu.PermissionIDNotIn(1, 2, 3),
		)

	if _, err := builder.Exec(ctx); err != nil {
		r.log.Errorf("failed to truncate permission menu table: %s", err.Error())
		return permissionV1.ErrorInternalServerError("truncate failed")
	}

	return nil
}

// Delete deletesAssociate
func (r *PermissionMenuRepo) Delete(ctx context.Context, permissionID uint32) error {
	if _, err := r.entClient.Client().PermissionMenu.Delete().
		Where(
			permissionmenu.PermissionIDEQ(permissionID),
		).
		Exec(ctx); err != nil {
		r.log.Errorf("failed to delete permission menu by permission id: %s", err.Error())
		return permissionV1.ErrorInternalServerError("delete failed")
	}

	return nil
}

// DeleteByPermissionIDs implements the DeleteByPermissionIDs method.
func (r *PermissionMenuRepo) DeleteByPermissionIDs(ctx context.Context, permissionIDs []uint32) error {
	if _, err := r.entClient.Client().PermissionMenu.Delete().
		Where(
			permissionmenu.PermissionIDIn(permissionIDs...),
		).
		Exec(ctx); err != nil {
		r.log.Errorf("delete permission menus by permission ids failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("delete permission menus by permission ids failed")
	}
	return nil
}

// AssignMenu Assign
// PermissionMenuRepo defines the data structure.

// NewPermissionMenuRepo creates a new instance.

// DeleteByPermissionIDs implements the DeleteByPermissionIDs method.

func (r *PermissionMenuRepo) AssignMenu(ctx context.Context, permissionID uint32, menuID uint32) error {
	now := time.Now()

	pm := r.entClient.Client().PermissionMenu.
		Create().
		SetPermissionID(permissionID).
		SetMenuID(menuID).
		SetCreatedAt(now).
		OnConflictColumns(
			permissionmenu.FieldPermissionID,
			permissionmenu.FieldMenuID,
		).
		UpdateNewValues().
		SetUpdatedAt(now)
	if err := pm.Exec(ctx); err != nil {
		return permissionV1.ErrorInternalServerError("assign permission menu failed")
	}

	return nil
}
