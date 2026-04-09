package model

import "time"

type Transaction struct {
	TransactionID   int64     `json:"transaction_id"`
	AccountID       int64     `json:"account_id"`
	OperationTypeID int64     `json:"operation_type_id"`
	Amount          float64   `json:"amount"`
	EventDate       time.Time `json:"event_date"`
}

type CreateTransactionRequest struct {
	AccountID       int64   `json:"account_id" binding:"required"`
	OperationTypeID int64   `json:"operation_type_id" binding:"required"`
	Amount          float64 `json:"amount" binding:"required"`
	IdempotencyKey  string  `json:"-"`
}
