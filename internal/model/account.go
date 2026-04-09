package model

type Account struct {
	AccountID      int64  `json:"account_id"`
	DocumentNumber string `json:"document_number"`
}

type CreateAccountRequest struct {
	DocumentNumber string `json:"document_number" binding:"required"`
}
