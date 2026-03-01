package data

import (
	"context"

	"redhare-admin/app/admin/service/internal/data/ent"
	"redhare-admin/pkg/applog"
)

// WithTx executes fn in a transaction and guarantees rollback/commit handling.
func WithTx(
	ctx context.Context,
	beginTx func(context.Context) (*ent.Tx, error),
	internalError func(string) error,
	logger *log.Helper,
	fn func(*ent.Tx) error,
) (err error) {
	if beginTx == nil {
		return internalError("start transaction failed")
	}
	if internalError == nil {
		return nil
	}

	tx, err := beginTx(ctx)
	if err != nil {
		if logger != nil {
			logger.Errorf("start transaction failed: %s", err.Error())
		}
		return internalError("start transaction failed")
	}

	defer func() {
		if p := recover(); p != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil && logger != nil {
				logger.Errorf("transaction rollback failed after panic: %s", rollbackErr.Error())
			}
			panic(p)
		}

		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil && logger != nil {
				logger.Errorf("transaction rollback failed: %s", rollbackErr.Error())
			}
			return
		}

		if commitErr := tx.Commit(); commitErr != nil {
			if logger != nil {
				logger.Errorf("transaction commit failed: %s", commitErr.Error())
			}
			err = internalError("transaction commit failed")
		}
	}()

	err = fn(tx)
	return err
}
