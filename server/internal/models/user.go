package models

import "time"

type User struct {
	ID             string `gorm:"primaryKey;size:36"`
	Email          string `gorm:"uniqueIndex;not null"`
	Name           string `gorm:"not null"`
	PasswordHash   string `gorm:"not null"`
	IsAdmin        bool   `gorm:"not null;default:false"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
	LastLoginAt    *time.Time
	LastActivityAt *time.Time
}
