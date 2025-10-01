package domain

import (
	"gorm.io/gorm"
	"time"
)

type UserRole string

const (
	RoleAdmin UserRole = "admin"
	RoleUser  UserRole = "user"
)

type User struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Email        string         `gorm:"uniqueIndex;not null" json:"email"`
	PasswordHash string         `gorm:"not null" json:"-"` // Le "-" cache le champ dans les réponses JSON
	Role         UserRole       `gorm:"type:user_role;default:'user'" json:"role"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"` // Soft delete
}

// TableName spécifie le nom de la table (optionnel si déjà "users")
func (User) TableName() string {
	return "users"
}
