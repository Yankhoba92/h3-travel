package domain

import (
	"gorm.io/gorm"
	"time"
)

type OrderStatus string

const (
	StatusPaid      OrderStatus = "paid"
	StatusCancelled OrderStatus = "cancelled"
)

type Order struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	UserID         uint           `gorm:"not null" json:"user_id"`
	User           User           `gorm:"foreignKey:UserID" json:"user,omitempty"`
	TravelID       uint           `gorm:"not null" json:"travel_id"`
	Travel         Travel         `gorm:"foreignKey:TravelID" json:"travel,omitempty"`
	Quantity       int            `gorm:"not null;default:1;check:quantity > 0" json:"quantity" binding:"required,min=1"`
	TotalPrice     float64        `gorm:"not null" json:"total_price"`
	CardLastDigits string         `gorm:"size:4" json:"card_last_digits,omitempty"`
	Status         OrderStatus    `gorm:"type:order_status;default:'paid'" json:"status"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Order) TableName() string {
	return "orders"
}
