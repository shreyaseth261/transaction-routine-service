package mysql

import (
	"context"
	"database/sql"
)

type OperationTypeRepository struct {
	db *sql.DB
}

func NewOperationTypeRepository(db *sql.DB) *OperationTypeRepository {
	return &OperationTypeRepository{db: db}
}

func (r *OperationTypeRepository) Exists(ctx context.Context, operationTypeID int64) (bool, error) {
	var exists bool

	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1
			FROM operation_types
			WHERE operation_type_id = ?
		)
	`, operationTypeID).Scan(&exists)

	return exists, err
}
