package models

import "gorm.io/gorm"

type Product struct {
	gorm.Model
	Name         string  `json:"name" gorm:"not null"`
	Description  string  `json:"description"`
	InitialPrice float64 `json:"initial_price" gorm:"type:decimal(10,2);not null"`
	CurrentPrice float64 `json:"current_price" gorm:"type:decimal(10,2);not null"`
	IsActive     bool    `json:"is_active" gorm:"default:true"`
	LastBidder   string  `json:"last_bidder"`
}
