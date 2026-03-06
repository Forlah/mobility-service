package service

import (
	"log"
	"mobility-app/app/api"
	"mobility-app/app/repository"
	"mobility-app/models"
	"strconv"
	"time"
)

type PaymentService struct {
	accountsStore     repository.AccountsStore
	transactionsStore repository.TransactionStore
}

func NewPaymentService(accountsStore repository.AccountsStore, transactionsStore repository.TransactionStore) *PaymentService {
	return &PaymentService{
		accountsStore:     accountsStore,
		transactionsStore: transactionsStore,
	}
}

func (p PaymentService) mapRequestToTransaction(accountID uint, amount int64, repaymentRequest api.PaymentNotificationRequest) *models.Transaction {
	return &models.Transaction{
		CustomerID:           repaymentRequest.CustomerID,
		AccountID:            accountID,
		Amount:               amount,
		Status:               repaymentRequest.PaymentStatus,
		TransactionReference: repaymentRequest.TransactionReference,
		RepaymentDate:        repaymentRequest.TransactionDate,
		CreatedAt:            time.Now().UTC(),
	}
}

func (p PaymentService) ProcessRepaymentRequest(repaymentRequest api.PaymentNotificationRequest) error {
	customerAccount, err := p.accountsStore.GetAccountByCustomerID(repaymentRequest.CustomerID)
	if err != nil {
		log.Printf("Error retrieving customer account: %s", err)
		return err
	}

	transactionAmountInt, transactionAmountErr := strconv.ParseInt(repaymentRequest.TransactionAmount, 10, 64)
	if transactionAmountErr != nil {
		log.Printf("Error parsing transaction amount transaction_reference: %s", repaymentRequest.TransactionReference)

		return err
	}

	newBalance := customerAccount.Balance - (transactionAmountInt * 100)

	p.accountsStore.UpdateAccountBalance(customerAccount.ID, newBalance)

	return p.transactionsStore.CreateTransaction(p.mapRequestToTransaction(customerAccount.ID, transactionAmountInt, repaymentRequest))
}
