package models

import "gorm.io/gorm"

type BidHistory struct {
	gorm.Model
	ProductID string  `json:"product_id" gorm:"index;not null"`
	UserID    string  `json:"user_id" gorm:"not null"`
	UserName  string  `json:"user_name" gorm:"not null"`
	Amount    float64 `json:"amount" gorm:"type:decimal(10,2);not null"`
}
