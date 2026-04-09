package handler

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/shreyaseth/transaction-routine/internal/apperrors"
	"github.com/shreyaseth/transaction-routine/internal/model"
	"github.com/shreyaseth/transaction-routine/internal/service"
)

func TestAccountHandlerCreate(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	accountService := service.NewAccountService(stubAccountRepositoryForHandler{})
	handler := NewAccountHandler(accountService)

	router := gin.New()
	router.POST("/accounts", handler.Create)

	request := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBufferString(`{"document_number":"12345678900"}`))
	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status code = %d, want %d", recorder.Code, http.StatusCreated)
	}
}

func TestAccountHandlerGetByIDNotFound(t *testing.T) {
	t.Parallel()

	gin.SetMode(gin.TestMode)

	accountService := service.NewAccountService(stubAccountRepositoryForHandler{getErr: apperrors.ErrAccountNotFound})
	handler := NewAccountHandler(accountService)

	router := gin.New()
	router.GET("/accounts/:accountId", handler.GetByID)

	request := httptest.NewRequest(http.MethodGet, "/accounts/99", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status code = %d, want %d", recorder.Code, http.StatusNotFound)
	}
}

type stubAccountRepositoryForHandler struct {
	createResult model.Account
	createErr    error
	getResult    model.Account
	getErr       error
	existsResult bool
	existsErr    error
}

func (s stubAccountRepositoryForHandler) Create(_ context.Context, account model.Account) (model.Account, error) {
	if s.createErr != nil {
		return model.Account{}, s.createErr
	}
	if s.createResult.AccountID != 0 {
		return s.createResult, nil
	}
	account.AccountID = 1
	return account, nil
}

func (s stubAccountRepositoryForHandler) GetByID(_ context.Context, _ int64) (model.Account, error) {
	if s.getErr != nil {
		return model.Account{}, s.getErr
	}
	if s.getResult.AccountID != 0 {
		return s.getResult, nil
	}
	return model.Account{AccountID: 1, DocumentNumber: "12345678900"}, nil
}

func (s stubAccountRepositoryForHandler) Exists(_ context.Context, _ int64) (bool, error) {
	return s.existsResult, s.existsErr
}
