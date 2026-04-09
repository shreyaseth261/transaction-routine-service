package apperrors

import "errors"

var (
	ErrAccountNotFound        = errors.New("account not found")
	ErrOperationTypeInvalid   = errors.New("operation type is invalid")
	ErrAmountMustBeNonZero    = errors.New("amount must be non-zero")
	ErrDocumentRequired       = errors.New("document number is required")
	ErrIdempotencyKeyConflict = errors.New("idempotency key was already used for a different transaction request")
)
