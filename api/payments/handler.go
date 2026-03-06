package payments

import (
	"encoding/json"
	"io"
	"log"
	"mobility-app/api"
	"mobility-app/app/repository"
	"net/http"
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

	select {
	case h.paymentQueue <- payload:
		api.OKResponse(w, map[string]string{"message": "Payment notification received"})
	default:
		log.Println("Payment queue is full. Unable to process payment notification.")
		api.ErrorResponse(w, http.StatusServiceUnavailable, "Payment processing is currently unavailable. Please try again later.")
	}
}
