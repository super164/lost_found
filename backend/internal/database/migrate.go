package database

import (
	"lost-found-server/internal/models"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&models.User{}, &models.Post{}, &models.ChatRoom{}, &models.ChatMessage{})
}

