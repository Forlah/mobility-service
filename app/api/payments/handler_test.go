package payments

import (
	"bytes"
	"encoding/json"
	"mobility-app/app/api"
	"mobility-app/app/mocks"
	"mobility-app/models"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func buildValidPayload() api.PaymentNotificationRequest {
	futureTime := time.Now().UTC().Add(1 * time.Hour)
	return api.PaymentNotificationRequest{
		CustomerID:           "gig-123",
		PaymentStatus:        "COMPLETE",
		TransactionAmount:    "500",
		TransactionDate:      futureTime.Format(time.DateTime),
		TransactionReference: "ref-001",
	}
}

func toJSON(t *testing.T, v any) []byte {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("failed to marshal JSON: %v", err)
	}
	return data
}

func TestPaymentsHandler_HandleCustomerPaymentNotification_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	accountsStoreMock := mocks.NewMockAccountsStore(ctrl)
	transactionsStoreMock := mocks.NewMockTransactionStore(ctrl)

	paymentQueue := make(chan api.PaymentNotificationRequest, 1)

	handler := NewPaymentsHandler(accountsStoreMock, transactionsStoreMock, paymentQueue)

	payload := buildValidPayload()

	accountMock := models.Account{
		ID:         1,
		CustomerID: payload.CustomerID,
	}

	accountsStoreMock.EXPECT().
		GetAccountByCustomerID(payload.CustomerID).
		Return(&accountMock, nil)

	transactionsStoreMock.EXPECT().
		GetTransactionByReference(payload.TransactionReference).
		Return(nil, nil)

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/payments", bytes.NewReader(toJSON(t, payload)))

	handler.HandleCustomerPaymentNotification(w, r)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestPaymentsHandler_HandleCustomerPaymentNotification_InvalidAmount(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	accountsStoreMock := mocks.NewMockAccountsStore(ctrl)
	transactionsStoreMock := mocks.NewMockTransactionStore(ctrl)

	paymentQueue := make(chan api.PaymentNotificationRequest, 1)

	handler := NewPaymentsHandler(accountsStoreMock, transactionsStoreMock, paymentQueue)

	payload := buildValidPayload()
	payload.TransactionAmount = "invalid"

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/payments", bytes.NewReader(toJSON(t, payload)))

	handler.HandleCustomerPaymentNotification(w, r)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestPaymentsHandler_HandleCustomerPaymentNotification_AccountNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	accountsStoreMock := mocks.NewMockAccountsStore(ctrl)
	transactionsStoreMock := mocks.NewMockTransactionStore(ctrl)

	paymentQueue := make(chan api.PaymentNotificationRequest, 1)

	handler := NewPaymentsHandler(accountsStoreMock, transactionsStoreMock, paymentQueue)

	payload := buildValidPayload()

	accountsStoreMock.EXPECT().
		GetAccountByCustomerID(payload.CustomerID).
		Return(nil, nil)

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/payments", bytes.NewReader(toJSON(t, payload)))

	handler.HandleCustomerPaymentNotification(w, r)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestPaymentsHandler_HandleCustomerPaymentNotification_DuplicateReference(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	accountsStoreMock := mocks.NewMockAccountsStore(ctrl)
	transactionsStoreMock := mocks.NewMockTransactionStore(ctrl)

	paymentQueue := make(chan api.PaymentNotificationRequest, 1)

	handler := NewPaymentsHandler(accountsStoreMock, transactionsStoreMock, paymentQueue)

	payload := buildValidPayload()

	accountMock := models.Account{
		ID:         1,
		CustomerID: payload.CustomerID,
	}

	existingTransaction := models.Transaction{
		ID:                   1,
		AccountID:            accountMock.ID,
		Amount:               500,
		TransactionReference: payload.TransactionReference,
	}

	accountsStoreMock.EXPECT().
		GetAccountByCustomerID(payload.CustomerID).
		Return(&accountMock, nil)

	transactionsStoreMock.EXPECT().
		GetTransactionByReference(payload.TransactionReference).
		Return(&existingTransaction, nil)

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/payments", bytes.NewReader(toJSON(t, payload)))

	handler.HandleCustomerPaymentNotification(w, r)

	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestPaymentsHandler_HandleCustomerPaymentNotification_InvalidDate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	accountsStoreMock := mocks.NewMockAccountsStore(ctrl)
	transactionsStoreMock := mocks.NewMockTransactionStore(ctrl)

	paymentQueue := make(chan api.PaymentNotificationRequest, 1)

	handler := NewPaymentsHandler(accountsStoreMock, transactionsStoreMock, paymentQueue)

	payload := buildValidPayload()
	payload.TransactionDate = time.Now().UTC().AddDate(0, 0, -1).Format(time.DateTime)

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/payments", bytes.NewReader(toJSON(t, payload)))

	handler.HandleCustomerPaymentNotification(w, r)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
