package service

import (
	"mobility-app/app/api"
	"mobility-app/app/mocks"
	"mobility-app/models"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func Test_PaymentService_ProcessRepaymentRequest(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	accountsStoreMock := mocks.NewMockAccountsStore(ctrl)
	transactionsStoreMock := mocks.NewMockTransactionStore(ctrl)

	paymentService := NewPaymentService(accountsStoreMock, transactionsStoreMock)

	repaymentRequest := api.PaymentNotificationRequest{
		CustomerID:           "gig12345",
		TransactionAmount:    "10000",
		TransactionReference: "txn123",
		TransactionDate:      time.Now().Format(time.DateTime),
		PaymentStatus:        "completed",
	}

	mockAccount := models.Account{
		ID:         1,
		CustomerID: "gig12345",
		Balance:    100000000, // N1,000,000.00 in kobos
	}

	t.Run("success", func(t *testing.T) {
		accountsStoreMock.EXPECT().
			GetAccountByCustomerID(repaymentRequest.CustomerID).
			Return(&mockAccount, nil)

		accountsStoreMock.EXPECT().
			UpdateAccountBalance(mockAccount.ID, gomock.Any()).
			Return(nil)

		transactionsStoreMock.EXPECT().
			CreateTransaction(gomock.Any()).
			Return(nil)

		err := paymentService.ProcessRepaymentRequest(repaymentRequest)
		assert.NoError(t, err)

	})

	t.Run("account retrieval error", func(t *testing.T) {
		accountsStoreMock.EXPECT().
			GetAccountByCustomerID(repaymentRequest.CustomerID).
			Return(nil, assert.AnError)

		err := paymentService.ProcessRepaymentRequest(repaymentRequest)
		assert.Error(t, err)
	})

	t.Run("transaction amount parsing error", func(t *testing.T) {
		badRepaymentRequest := repaymentRequest
		badRepaymentRequest.TransactionAmount = "invalid_amount"

		accountsStoreMock.EXPECT().
			GetAccountByCustomerID(repaymentRequest.CustomerID).
			Return(&mockAccount, nil)

		err := paymentService.ProcessRepaymentRequest(badRepaymentRequest)
		assert.Error(t, err)
	})
}
