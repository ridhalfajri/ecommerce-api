package model

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	Id           uuid.UUID `gorm:"primary_key"`
	Email        string
	PasswordHash string `gorm:"size:255" gorm:"column:password_hash"`
	Name         string
	Role         string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
