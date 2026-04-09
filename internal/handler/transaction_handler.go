package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/shreyaseth/transaction-routine/internal/apperrors"
	"github.com/shreyaseth/transaction-routine/internal/model"
	"github.com/shreyaseth/transaction-routine/internal/service"
)

type TransactionHandler struct {
	service *service.TransactionService
}

// TransactionHandler owns HTTP binding/error mapping for transaction endpoints.
func NewTransactionHandler(service *service.TransactionService) *TransactionHandler {
	return &TransactionHandler{service: service}
}

func (h *TransactionHandler) Create(c *gin.Context) {
	var request model.CreateTransactionRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		writeError(c, http.StatusBadRequest, "invalid request body")
		return
	}
	request.IdempotencyKey = c.GetHeader("Idempotency-Key")

	transaction, replayed, err := h.service.Create(c.Request.Context(), request)
	if err != nil {
		switch {
		case errors.Is(err, apperrors.ErrAccountNotFound), errors.Is(err, apperrors.ErrOperationTypeInvalid), errors.Is(err, apperrors.ErrAmountMustBeNonZero):
			writeError(c, http.StatusBadRequest, err.Error())
			return
		case errors.Is(err, apperrors.ErrIdempotencyKeyConflict):
			writeError(c, http.StatusConflict, err.Error())
			return
		default:
			writeError(c, http.StatusInternalServerError, "unable to create transaction")
			return
		}
	}

	statusCode := http.StatusCreated
	if replayed {
		statusCode = http.StatusOK
	}

	c.JSON(statusCode, transaction)
}
