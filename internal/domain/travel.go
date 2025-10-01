package domain

import (
	"gorm.io/gorm"
	"time"
)

type Travel struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Title       string         `gorm:"not null" json:"title" binding:"required"`
	Description string         `json:"description"`
	Price       float64        `gorm:"not null;check:price >= 0" json:"price" binding:"required,min=0"`
	Stock       int            `gorm:"not null;default:0;check:stock >= 0" json:"stock" binding:"required,min=0"`
	IsActive    bool           `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Travel) TableName() string {
	return "travels"
}
