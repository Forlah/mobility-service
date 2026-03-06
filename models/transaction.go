package models

import "time"

type Transaction struct {
	ID                   uint      `json:"id" gorm:"primaryKey"`
	CustomerID           string    `json:"customer_id" gorm:"not null"`
	AccountID            uint      `json:"account_id" gorm:"not null"`
	Amount               int64     `json:"amount" gorm:"not null"`
	Status               string    `json:"status" gorm:"not null"`
	TransactionReference string    `json:"transaction_reference" gorm:"unique;not null"`
	RepaymentDate        string    `json:"repayment_date" gorm:"not null"`
	CreatedAt            time.Time `json:"created_at"`
}

func (Transaction) TableName() string {
	return "transactions"
}
