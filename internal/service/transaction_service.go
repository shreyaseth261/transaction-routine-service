package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/shreyaseth/transaction-routine/internal/apperrors"
	"github.com/shreyaseth/transaction-routine/internal/model"
	"github.com/shreyaseth/transaction-routine/internal/service/strategy"
)

type TransactionRepository interface {
	Create(context.Context, model.Transaction, string, string) (model.Transaction, bool, error)
}

type TransactionService struct {
	transactionRepo TransactionRepository
	normalizer      strategy.AmountNormalizer
	now             func() time.Time
}

// TransactionService coordinates validation, normalization, and persistence for transaction creation.
func NewTransactionService(
	transactionRepo TransactionRepository,
	normalizer strategy.AmountNormalizer,
) *TransactionService {
	return &TransactionService{
		transactionRepo: transactionRepo,
		normalizer:      normalizer,
		now:             time.Now,
	}
}

func (s *TransactionService) SetNow(now func() time.Time) {
	s.now = now
}

func (s *TransactionService) Create(ctx context.Context, request model.CreateTransactionRequest) (model.Transaction, bool, error) {
	if request.Amount == 0 {
		return model.Transaction{}, false, apperrors.ErrAmountMustBeNonZero
	}

	// The strategy layer owns the sign rule so the service can stay focused on orchestration.
	normalizedAmount, err := s.normalizer.Normalize(request.OperationTypeID, request.Amount)
	if err != nil {
		return model.Transaction{}, false, err
	}

	// EventDate is assigned by the server so clients do not control transaction timestamps.
	transaction := model.Transaction{
		AccountID:       request.AccountID,
		OperationTypeID: request.OperationTypeID,
		Amount:          normalizedAmount,
		EventDate:       s.now().UTC(),
	}

	idempotencyKey := strings.TrimSpace(request.IdempotencyKey)
	requestFingerprint := buildRequestFingerprint(request.AccountID, request.OperationTypeID, normalizedAmount)

	return s.transactionRepo.Create(ctx, transaction, idempotencyKey, requestFingerprint)
}

func buildRequestFingerprint(accountID, operationTypeID int64, amount float64) string {
	payload := fmt.Sprintf("%d|%d|%.2f", accountID, operationTypeID, amount)
	sum := sha256.Sum256([]byte(payload))
	return hex.EncodeToString(sum[:])
}
