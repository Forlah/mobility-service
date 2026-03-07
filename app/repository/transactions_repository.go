package repository

import (
	"mobility-app/models"

	"gorm.io/gorm"
)

type transactionRepository struct {
	db *gorm.DB
}

//go:generate mockgen -source=transactions_repository.go -destination=../mocks/transactions_repository_mock.go -package=mocks
type TransactionStore interface {
	CreateTransaction(dbTransaction *models.Transaction) error
	GetTransactionByReference(transaction_reference string) (*models.Transaction, error)
}

func NewTransactionsRepository(db *gorm.DB) *transactionRepository {
	return &transactionRepository{
		db: db,
	}
}

func (r *transactionRepository) CreateTransaction(dbTransaction *models.Transaction) error {
	if err := r.db.Create(dbTransaction).Error; err != nil {
		return err
	}

	return nil
}

func (r *transactionRepository) GetTransactionByReference(transaction_reference string) (*models.Transaction, error) {
	var transaction models.Transaction

	if err := r.db.
		Where("transaction_reference = ?", transaction_reference).
		First(&transaction).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}

		return nil, err
	}

	return &transaction, nil
}
