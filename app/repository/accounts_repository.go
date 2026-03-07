package repository

import (
	"mobility-app/models"

	"gorm.io/gorm"
)

type accountsRepository struct {
	db *gorm.DB
}

//go:generate mockgen -source=accounts_repository.go -destination=../mocks/accounts_repository_mock.go -package=mocks
type AccountsStore interface {
	GetAccountByCustomerID(customer_id string) (*models.Account, error)
	UpdateAccountBalance(id uint, balance int64) error
}

func NewAccountsRepository(db *gorm.DB) *accountsRepository {
	return &accountsRepository{
		db: db,
	}
}

func (r *accountsRepository) GetAccountByCustomerID(customer_id string) (*models.Account, error) {
	var account models.Account
	if err := r.db.
		Where("customer_id = ?", customer_id).
		First(&account).Error; err != nil {

		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}

		return nil, err
	}

	return &account, nil
}

func (r *accountsRepository) UpdateAccountBalance(id uint, balance int64) error {
	var account models.Account

	err := r.db.Model(&account).
		Where("id = ?", id).
		UpdateColumn("balance", balance).
		Error

	return err
}
