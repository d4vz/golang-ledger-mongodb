package ledger

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type (
	LedgerHandler interface {
		CreateLedger(c *gin.Context)
	}
)

type ledgerHandler struct {
	service LedgerService
}

func NewLedgerHandler(service LedgerService) LedgerHandler {
	return &ledgerHandler{service: service}
}

func (h *ledgerHandler) CreateLedger(c *gin.Context) {
	var req CreateLedgerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("invalid request: %v", err)})
		return
	}

	ledger, err := h.service.CreateLedger(c.Request.Context(), req)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusCreated, ledger)
}
