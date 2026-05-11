package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Username     string         `gorm:"uniqueIndex;size:64;not null" json:"username"`
	PasswordHash string         `gorm:"not null" json:"-"`
	Role         string         `gorm:"size:16;not null;default:user" json:"role"`
	SID          string         `gorm:"size:64" json:"sid"`
	Disabled     bool           `gorm:"not null;default:false" json:"disabled"`
	TokenVersion int64          `gorm:"not null;default:0" json:"tokenVersion"`
	CreatedAt    time.Time      `json:"createdAt"`
	UpdatedAt    time.Time      `json:"updatedAt"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

