package payments

import (
	"encoding/json"
	"io"
	"log"
	"mobility-app/app/api"
	"mobility-app/app/repository"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type PaymentsHandler struct {
	accountsStore     repository.AccountsStore
	transactionsStore repository.TransactionStore
	paymentQueue      chan api.PaymentNotificationRequest
}

func NewPaymentsHandler(accountsStore repository.AccountsStore, transactionsStore repository.TransactionStore, paymentQueue chan api.PaymentNotificationRequest) *PaymentsHandler {
	return &PaymentsHandler{
		accountsStore:     accountsStore,
		transactionsStore: transactionsStore,
		paymentQueue:      paymentQueue,
	}
}

func (h *PaymentsHandler) validateTransactionDate(transactionDate string) bool {
	dateTime, err := time.Parse(time.DateTime, transactionDate)
	if err != nil {
		log.Printf("Error parsing transaction date: %s", err)
		return false
	}

	now := time.Now().UTC()
	if dateTime.Year() != now.Year() || dateTime.Month() != now.Month() || dateTime.Day() != now.Day() {
		log.Printf("Transaction date is not the current date: %s", transactionDate)
		return false
	}

	if dateTime.Before(time.Now().UTC()) {
		log.Printf("Transaction date is older than current date: %s", transactionDate)
		return false
	}

	return true
}

func (h *PaymentsHandler) HandleCustomerPaymentNotification(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Println("Error reading request body")
		api.ErrorResponse(w, http.StatusBadRequest, "Invalid request body")

		return
	}

	defer func() {
		if err := r.Body.Close(); err != nil {
			log.Println("Error closing request body")
		}
	}()

	var payload api.PaymentNotificationRequest
	err = json.Unmarshal(body, &payload)
	if err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, "Invalid JSON payload")

		return
	}

	amount, err := strconv.ParseInt(payload.TransactionAmount, 10, 64)
	if err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, "Invalid transaction amount")
		return
	}

	if amount < 1 {
		api.ErrorResponse(w, http.StatusBadRequest, "Transaction amount must be greater than zero")
		return
	}

	if strings.ToLower(payload.PaymentStatus) != "complete" {
		api.ErrorResponse(w, http.StatusBadRequest, "Payment status must be 'complete'")
		return
	}

	if !h.validateTransactionDate(payload.TransactionDate) {
		api.ErrorResponse(w, http.StatusBadRequest, "Invalid transaction date")
		return
	}

	account, err := h.accountsStore.GetAccountByCustomerID(payload.CustomerID)
	if err != nil || account == nil {
		api.ErrorResponse(w, http.StatusNotFound, "Account not found")
		return
	}

	transaction, err := h.transactionsStore.GetTransactionByReference(payload.TransactionReference)
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, "Error checking transaction reference")
		return
	}

	if transaction != nil {
		api.ErrorResponse(w, http.StatusConflict, "Transaction reference already exists")
		return
	}

	select {
	case h.paymentQueue <- payload:
		api.OKResponse(w, map[string]string{"message": "Payment notification received"})
	default:
		log.Println("Payment queue is full. Unable to process payment notification.")
		api.ErrorResponse(w, http.StatusServiceUnavailable, "Payment processing is currently unavailable. Please try again later.")
	}
}
