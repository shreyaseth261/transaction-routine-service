package mysql

import (
	"context"
	"database/sql"
	"errors"

	"github.com/shreyaseth/transaction-routine/internal/apperrors"
	"github.com/shreyaseth/transaction-routine/internal/model"
)

type AccountRepository struct {
	db *sql.DB
}

func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

func (r *AccountRepository) Create(ctx context.Context, account model.Account) (model.Account, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO accounts (document_number)
		VALUES (?)
	`, account.DocumentNumber)
	if err != nil {
		return model.Account{}, err
	}

	accountID, err := result.LastInsertId()
	if err != nil {
		return model.Account{}, err
	}

	account.AccountID = accountID
	return account, nil
}

func (r *AccountRepository) GetByID(ctx context.Context, accountID int64) (model.Account, error) {
	var account model.Account

	err := r.db.QueryRowContext(ctx, `
		SELECT account_id, document_number
		FROM accounts
		WHERE account_id = ?
	`, accountID).Scan(&account.AccountID, &account.DocumentNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Account{}, apperrors.ErrAccountNotFound
		}
		return model.Account{}, err
	}

	return account, nil
}

func (r *AccountRepository) Exists(ctx context.Context, accountID int64) (bool, error) {
	var exists bool

	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1
			FROM accounts
			WHERE account_id = ?
		)
	`, accountID).Scan(&exists)

	return exists, err
}
