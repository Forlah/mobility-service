package accounts

import (
	"fmt"
	"mobility-app/app/api"
	"mobility-app/app/repository"
	"net/http"
	"strings"
	"time"
)

type AccountResponse struct {
	ID         uint      `json:"id"`
	CustomerID string    `json:"customer_id"`
	Term       int       `json:"term"`
	Balance    int64     `json:"balance"`
	CreatedAt  time.Time `json:"created_at"`
}

type AccountsHandler struct {
	accountsStore repository.AccountsStore
}

func NewAccountsHandler(accountsStore repository.AccountsStore) *AccountsHandler {
	return &AccountsHandler{
		accountsStore: accountsStore,
	}
}

func (h *AccountsHandler) HandleGetByCustomerID(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/accounts/")
	customerID := strings.Split(path, "/")[0]
	if customerID == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "Customer ID is required")
		return
	}

	account, err := h.accountsStore.GetAccountByCustomerID(customerID)
	if err != nil {
		fmt.Println("Error fetching account:", err)
		api.ErrorResponse(w, http.StatusInternalServerError, "Error fetching account")
		return
	}

	result := AccountResponse{
		ID:         account.ID,
		CustomerID: account.CustomerID,
		Term:       account.Term,
		Balance:    (account.Balance / 100),
		CreatedAt:  account.CreatedAt,
	}

	api.OKResponse(w, result)
}
