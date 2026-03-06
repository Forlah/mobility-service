package transactions

import (
	"fmt"
	"mobility-app/app/api"
	"mobility-app/app/repository"
	"net/http"
	"strings"
	"time"
)

type TransactionResponse struct {
	ID                   uint      `json:"id" `
	CustomerID           string    `json:"customer_id" `
	AccountID            uint      `json:"account_id" `
	Amount               int64     `json:"amount" `
	Status               string    `json:"status" `
	TransactionReference string    `json:"transaction_reference" `
	RepaymentDate        string    `json:"repayment_date"`
	CreatedAt            time.Time `json:"created_at"`
}

type TransactionsHandler struct {
	transactionsStore repository.TransactionStore
}

func NewTransactionsHandler(transactionsStore repository.TransactionStore) *TransactionsHandler {
	return &TransactionsHandler{
		transactionsStore: transactionsStore,
	}
}

func (h *TransactionsHandler) HandleGetByTransactionReference(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/transactions/")
	transactionReference := strings.Split(path, "/")[0]
	if transactionReference == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "Transaction reference is required")
		return
	}

	transaction, err := h.transactionsStore.GetTransactionByReference(transactionReference)
	if err != nil {
		fmt.Println("Error fetching transactions:", err)
		api.ErrorResponse(w, http.StatusInternalServerError, "Error fetching transactions")
		return
	}

	result := TransactionResponse{
		ID:                   transaction.ID,
		CustomerID:           transaction.CustomerID,
		AccountID:            transaction.AccountID,
		Amount:               transaction.Amount,
		Status:               transaction.Status,
		TransactionReference: transaction.TransactionReference,
		RepaymentDate:        transaction.RepaymentDate,
		CreatedAt:            transaction.CreatedAt,
	}

	api.OKResponse(w, result)
}
