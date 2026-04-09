package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shreyaseth/transaction-routine/internal/apperrors"
	"github.com/shreyaseth/transaction-routine/internal/model"
	"github.com/shreyaseth/transaction-routine/internal/service"
)

type AccountHandler struct {
	service *service.AccountService
}

// AccountHandler translates HTTP requests into account service calls.
func NewAccountHandler(service *service.AccountService) *AccountHandler {
	return &AccountHandler{service: service}
}

func (h *AccountHandler) Create(c *gin.Context) {
	var request model.CreateAccountRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		writeError(c, http.StatusBadRequest, "invalid request body")
		return
	}

	account, err := h.service.Create(c.Request.Context(), request)
	if err != nil {
		if errors.Is(err, apperrors.ErrDocumentRequired) {
			writeError(c, http.StatusBadRequest, err.Error())
			return
		}

		writeError(c, http.StatusInternalServerError, "unable to create account")
		return
	}

	c.JSON(http.StatusCreated, account)
}

func (h *AccountHandler) GetByID(c *gin.Context) {
	accountID, err := strconv.ParseInt(c.Param("accountId"), 10, 64)
	if err != nil {
		writeError(c, http.StatusBadRequest, "account id must be a number")
		return
	}

	account, err := h.service.GetByID(c.Request.Context(), accountID)
	if err != nil {
		if errors.Is(err, apperrors.ErrAccountNotFound) {
			writeError(c, http.StatusNotFound, err.Error())
			return
		}

		writeError(c, http.StatusInternalServerError, "unable to retrieve account")
		return
	}

	c.JSON(http.StatusOK, account)
}
