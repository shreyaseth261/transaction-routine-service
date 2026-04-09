package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	mysqldriver "github.com/go-sql-driver/mysql"
	"github.com/shreyaseth/transaction-routine/internal/apperrors"
	"github.com/shreyaseth/transaction-routine/internal/model"
)

type TransactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) Create(ctx context.Context, transaction model.Transaction, idempotencyKey, requestFingerprint string) (model.Transaction, bool, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Transaction{}, false, err
	}

	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	if err := ensureAccountLocked(ctx, tx, transaction.AccountID); err != nil {
		return model.Transaction{}, false, err
	}

	if err := ensureOperationTypeExists(ctx, tx, transaction.OperationTypeID); err != nil {
		return model.Transaction{}, false, err
	}

	if idempotencyKey != "" {
		replayedTransaction, replayed, err := r.handleIdempotency(ctx, tx, idempotencyKey, requestFingerprint)
		if err != nil {
			return model.Transaction{}, false, err
		}
		if replayed {
			if err := tx.Commit(); err != nil {
				return model.Transaction{}, false, err
			}
			committed = true
			return replayedTransaction, true, nil
		}
	}

	result, err := tx.ExecContext(ctx, `
		INSERT INTO transactions (account_id, operation_type_id, amount, event_date)
		VALUES (?, ?, ?, ?)
	`, transaction.AccountID, transaction.OperationTypeID, transaction.Amount, transaction.EventDate)
	if err != nil {
		return model.Transaction{}, false, err
	}

	transactionID, err := result.LastInsertId()
	if err != nil {
		return model.Transaction{}, false, err
	}

	transaction.TransactionID = transactionID

	if idempotencyKey != "" {
		if _, err := tx.ExecContext(ctx, `
			UPDATE idempotency_keys
			SET transaction_id = ?
			WHERE idempotency_key = ?
		`, transaction.TransactionID, idempotencyKey); err != nil {
			return model.Transaction{}, false, err
		}
	}

	if err := tx.Commit(); err != nil {
		return model.Transaction{}, false, err
	}
	committed = true

	return transaction, false, nil
}

func ensureAccountLocked(ctx context.Context, tx *sql.Tx, accountID int64) error {
	var lockedAccountID int64
	err := tx.QueryRowContext(ctx, `
		SELECT account_id
		FROM accounts
		WHERE account_id = ?
		FOR UPDATE
	`, accountID).Scan(&lockedAccountID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperrors.ErrAccountNotFound
		}
		return err
	}

	return nil
}

func ensureOperationTypeExists(ctx context.Context, tx *sql.Tx, operationTypeID int64) error {
	var exists bool
	err := tx.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1
			FROM operation_types
			WHERE operation_type_id = ?
		)
	`, operationTypeID).Scan(&exists)
	if err != nil {
		return err
	}
	if !exists {
		return apperrors.ErrOperationTypeInvalid
	}

	return nil
}

func (r *TransactionRepository) handleIdempotency(ctx context.Context, tx *sql.Tx, idempotencyKey, requestFingerprint string) (model.Transaction, bool, error) {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO idempotency_keys (idempotency_key, request_fingerprint)
		VALUES (?, ?)
	`, idempotencyKey, requestFingerprint)
	if err == nil {
		return model.Transaction{}, false, nil
	}
	if !isDuplicateKeyError(err) {
		return model.Transaction{}, false, err
	}

	var storedFingerprint string
	var transactionID sql.NullInt64
	err = tx.QueryRowContext(ctx, `
		SELECT request_fingerprint, transaction_id
		FROM idempotency_keys
		WHERE idempotency_key = ?
		FOR UPDATE
	`, idempotencyKey).Scan(&storedFingerprint, &transactionID)
	if err != nil {
		return model.Transaction{}, false, err
	}
	if storedFingerprint != requestFingerprint {
		return model.Transaction{}, false, apperrors.ErrIdempotencyKeyConflict
	}
	if !transactionID.Valid {
		return model.Transaction{}, false, fmt.Errorf("idempotency key exists without transaction record")
	}

	transaction, err := loadTransactionByID(ctx, tx, transactionID.Int64)
	if err != nil {
		return model.Transaction{}, false, err
	}

	return transaction, true, nil
}

func loadTransactionByID(ctx context.Context, tx *sql.Tx, transactionID int64) (model.Transaction, error) {
	var transaction model.Transaction
	err := tx.QueryRowContext(ctx, `
		SELECT transaction_id, account_id, operation_type_id, amount, event_date
		FROM transactions
		WHERE transaction_id = ?
	`, transactionID).Scan(
		&transaction.TransactionID,
		&transaction.AccountID,
		&transaction.OperationTypeID,
		&transaction.Amount,
		&transaction.EventDate,
	)
	if err != nil {
		return model.Transaction{}, err
	}

	return transaction, nil
}

func isDuplicateKeyError(err error) bool {
	var mysqlErr *mysqldriver.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}
