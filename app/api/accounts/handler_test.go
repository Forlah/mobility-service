package accounts

import (
	"encoding/json"
	"fmt"
	"mobility-app/app/mocks"
	"mobility-app/models"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func Test_Handler_HandleGetByCustomerID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	customerID := "gig12345"
	accountsStoreMock := mocks.NewMockAccountsStore(ctrl)
	handler := NewAccountsHandler(accountsStoreMock)

	mockAccount := models.Account{
		ID:         1,
		CustomerID: customerID,
		Term:       30,
		Balance:    50000,
		CreatedAt:  time.Now(),
	}

	accountsStoreMock.
		EXPECT().
		GetAccountByCustomerID(customerID).
		Return(&mockAccount, nil)

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, fmt.Sprintf("%s/%s", "/accounts", customerID), nil)

	handler.HandleGetByCustomerID(w, r)

	assert.Equal(t, http.StatusOK, w.Code)

	responseBody := new(AccountResponse)
	decodeErr := json.NewDecoder(w.Result().Body).Decode(responseBody)
	assert.NoError(t, decodeErr)

	response := w.Result()

	// Check the response status code
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, http.StatusOK, response.StatusCode)
	assert.Equal(t, mockAccount.CustomerID, responseBody.CustomerID)
}
