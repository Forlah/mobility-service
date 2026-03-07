package models

import "time"

type Account struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	CustomerID string    `json:"customer_id" gorm:"unique;not null"`
	Term       int       `json:"term" gorm:"not null"`
	Balance    int64     `json:"balance" gorm:"not null"`
	CreatedAt  time.Time `json:"created_at" gorm:"autoCreateTime"`
}

func (Account) TableName() string {
	return "accounts"
}
