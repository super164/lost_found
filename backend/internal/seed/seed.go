package seed

import (
	"lost-found-server/internal/app"
	"lost-found-server/internal/models"

	"gorm.io/gorm"
)

func EnsureSeedUsers(db *gorm.DB) error {
	var count int64
	if err := db.Model(&models.User{}).Where("username = ?", "admin").Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	pw, err := app.HashPassword("admin123")
	if err != nil {
		return err
	}
	admin := models.User{
		Username:     "admin",
		PasswordHash: pw,
		Role:         "admin",
		SID:          "A0001",
		Disabled:     false,
		TokenVersion: 0,
	}
	if err := db.Create(&admin).Error; err != nil {
		return err
	}
	userPw, err := app.HashPassword("123456")
	if err != nil {
		return err
	}
	u := models.User{
		Username:     "user",
		PasswordHash: userPw,
		Role:         "user",
		SID:          "U0001",
		Disabled:     false,
		TokenVersion: 0,
	}
	return db.Create(&u).Error
}

