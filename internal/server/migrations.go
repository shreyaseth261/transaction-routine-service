package server

import "database/sql"

// runMigrations keeps startup self-contained by creating the schema and seeding fixed reference data.
func runMigrations(db *sql.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS accounts (
			account_id BIGINT AUTO_INCREMENT PRIMARY KEY,
			document_number VARCHAR(32) NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS operation_types (
			operation_type_id BIGINT PRIMARY KEY,
			description VARCHAR(64) NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS transactions (
			transaction_id BIGINT AUTO_INCREMENT PRIMARY KEY,
			account_id BIGINT NOT NULL,
			operation_type_id BIGINT NOT NULL,
			amount DECIMAL(10,2) NOT NULL,
			event_date DATETIME(6) NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			CONSTRAINT fk_transactions_account FOREIGN KEY (account_id) REFERENCES accounts(account_id),
			CONSTRAINT fk_transactions_operation_type FOREIGN KEY (operation_type_id) REFERENCES operation_types(operation_type_id)
		);`,
		`CREATE TABLE IF NOT EXISTS idempotency_keys (
			idempotency_key VARCHAR(128) PRIMARY KEY,
			request_fingerprint CHAR(64) NOT NULL,
			transaction_id BIGINT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			CONSTRAINT fk_idempotency_transaction FOREIGN KEY (transaction_id) REFERENCES transactions(transaction_id)
		);`,
		`INSERT INTO operation_types (operation_type_id, description) VALUES
			(1, 'Normal Purchase'),
			(2, 'Purchase with installments'),
			(3, 'Withdrawal'),
			(4, 'Credit Voucher')
		ON DUPLICATE KEY UPDATE description = VALUES(description);`,
	}

	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			return err
		}
	}

	return nil
}
