package service

import (
	"log"
	"mobility-app/api"
	"mobility-app/app/repository"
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

func (p PaymentService) ProcessRepaymentRequest(repaymentRequest api.PaymentNotificationRequest) error {
	log.Printf("Processing payment notification for transaction reference: %s", repaymentRequest.TransactionReference)
	return nil
}
