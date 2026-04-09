package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/shreyaseth/transaction-routine/internal/apperrors"
	"github.com/shreyaseth/transaction-routine/internal/model"
	"github.com/shreyaseth/transaction-routine/internal/service/strategy"
)

type stubTransactionRepository struct {
	created            model.Transaction
	idempotencyKey     string
	requestFingerprint string
	replayed           bool
	err                error
}

func (s *stubTransactionRepository) Create(_ context.Context, transaction model.Transaction, idempotencyKey, requestFingerprint string) (model.Transaction, bool, error) {
	if s.err != nil {
		return model.Transaction{}, false, s.err
	}
	s.created = transaction
	s.idempotencyKey = idempotencyKey
	s.requestFingerprint = requestFingerprint
	if s.replayed {
		transaction.TransactionID = 41
		return transaction, true, nil
	}
	transaction.TransactionID = 99
	return transaction, false, nil
}

func TestDefaultAmountNormalizerNormalize(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name            string
		operationTypeID int64
		amount          float64
		want            float64
	}{
		{name: "normal purchase becomes negative", operationTypeID: model.OperationNormalPurchase, amount: 50, want: -50},
		{name: "installment purchase becomes negative", operationTypeID: model.OperationPurchaseWithInstallments, amount: 50, want: -50},
		{name: "withdrawal becomes negative", operationTypeID: model.OperationWithdrawal, amount: 50, want: -50},
		{name: "credit voucher becomes positive", operationTypeID: model.OperationCreditVoucher, amount: -50, want: 50},
	}

	normalizer := strategy.NewDefaultAmountNormalizer()

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := normalizer.Normalize(testCase.operationTypeID, testCase.amount)
			if err != nil {
				t.Fatalf("Normalize() error = %v", err)
			}
			if got != testCase.want {
				t.Fatalf("Normalize() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestTransactionServiceCreate(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 4, 7, 12, 0, 0, 0, time.UTC)
	transactionRepo := &stubTransactionRepository{}
	service := NewTransactionService(
		transactionRepo,
		strategy.NewDefaultAmountNormalizer(),
	)
	service.now = func() time.Time { return now }

	request := model.CreateTransactionRequest{
		AccountID:       1,
		OperationTypeID: model.OperationNormalPurchase,
		Amount:          10,
	}

	got, replayed, err := service.Create(context.Background(), request)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if replayed {
		t.Fatalf("Create() replayed = true, want false")
	}

	if got.TransactionID != 99 {
		t.Fatalf("Create() transaction ID = %d, want %d", got.TransactionID, 99)
	}
	if got.Amount != -10 {
		t.Fatalf("Create() amount = %v, want -10", got.Amount)
	}
	if !got.EventDate.Equal(now) {
		t.Fatalf("Create() event date = %v, want %v", got.EventDate, now)
	}
}

func TestTransactionServiceCreateErrors(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		request model.CreateTransactionRequest
		wantErr error
	}{
		{
			name:    "zero amount rejected",
			request: model.CreateTransactionRequest{AccountID: 1, OperationTypeID: 1, Amount: 0},
			wantErr: apperrors.ErrAmountMustBeNonZero,
		},
		{
			name:    "invalid operation type rejected",
			request: model.CreateTransactionRequest{AccountID: 1, OperationTypeID: 999, Amount: 10},
			wantErr: apperrors.ErrOperationTypeInvalid,
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			service := NewTransactionService(
				&stubTransactionRepository{},
				strategy.NewDefaultAmountNormalizer(),
			)

			_, _, err := service.Create(context.Background(), testCase.request)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Create() error = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}

func TestTransactionServiceCreateWithIdempotencyKey(t *testing.T) {
	t.Parallel()

	transactionRepo := &stubTransactionRepository{}
	service := NewTransactionService(
		transactionRepo,
		strategy.NewDefaultAmountNormalizer(),
	)

	_, _, err := service.Create(context.Background(), model.CreateTransactionRequest{
		AccountID:       1,
		OperationTypeID: model.OperationCreditVoucher,
		Amount:          123.45,
		IdempotencyKey:  "retry-123",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if transactionRepo.idempotencyKey != "retry-123" {
		t.Fatalf("idempotency key = %q, want %q", transactionRepo.idempotencyKey, "retry-123")
	}
	if transactionRepo.requestFingerprint == "" {
		t.Fatal("request fingerprint should not be empty")
	}
}
