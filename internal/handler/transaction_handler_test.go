package handler

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shreyaseth/transaction-routine/internal/apperrors"
	"github.com/shreyaseth/transaction-routine/internal/model"
	"github.com/shreyaseth/transaction-routine/internal/service"
	"github.com/shreyaseth/transaction-routine/internal/service/strategy"
)

type stubTransactionRepositoryForHandler struct {
	transaction model.Transaction
	replayed    bool
	err         error
}

func (s stubTransactionRepositoryForHandler) Create(_ context.Context, transaction model.Transaction, _, _ string) (model.Transaction, bool, error) {
	if s.err != nil {
		return model.Transaction{}, false, s.err
	}
	if s.transaction.TransactionID != 0 {
		return s.transaction, s.replayed, nil
	}
	transaction.TransactionID = 1
	return transaction, s.replayed, nil
}

func TestTransactionHandlerCreate(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	transactionService := service.NewTransactionService(
		stubTransactionRepositoryForHandler{},
		strategy.NewDefaultAmountNormalizer(),
	)
	transactionService.SetNow(func() time.Time {
		return time.Date(2026, 4, 7, 12, 0, 0, 0, time.UTC)
	})
	handler := NewTransactionHandler(transactionService)

	router := gin.New()
	router.POST("/transactions", handler.Create)

	request := httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewBufferString(`{"account_id":1,"operation_type_id":4,"amount":123.45}`))
	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status code = %d, want %d", recorder.Code, http.StatusCreated)
	}
}

func TestTransactionHandlerCreateIdempotentReplay(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	transactionService := service.NewTransactionService(
		stubTransactionRepositoryForHandler{
			transaction: model.Transaction{
				TransactionID:   1,
				AccountID:       1,
				OperationTypeID: 4,
				Amount:          123.45,
				EventDate:       time.Date(2026, 4, 7, 12, 0, 0, 0, time.UTC),
			},
			replayed: true,
		},
		strategy.NewDefaultAmountNormalizer(),
	)
	handler := NewTransactionHandler(transactionService)

	router := gin.New()
	router.POST("/transactions", handler.Create)

	request := httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewBufferString(`{"account_id":1,"operation_type_id":4,"amount":123.45}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", "retry-123")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status code = %d, want %d", recorder.Code, http.StatusOK)
	}
}

func TestTransactionHandlerCreateIdempotencyConflict(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	transactionService := service.NewTransactionService(
		stubTransactionRepositoryForHandler{err: apperrors.ErrIdempotencyKeyConflict},
		strategy.NewDefaultAmountNormalizer(),
	)
	handler := NewTransactionHandler(transactionService)

	router := gin.New()
	router.POST("/transactions", handler.Create)

	request := httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewBufferString(`{"account_id":1,"operation_type_id":4,"amount":123.45}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", "retry-123")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusConflict {
		t.Fatalf("status code = %d, want %d", recorder.Code, http.StatusConflict)
	}
}
