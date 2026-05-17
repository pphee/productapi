package model

import "time"

type Product struct {
	ID          uint     `gorm:"primaryKey;autoIncrement"`
	Name        string   `gorm:"not null"`
	Description *string
	SalePrice   *float64
	Price       float64 `gorm:"not null"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
