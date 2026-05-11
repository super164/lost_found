package models

import (
	"time"

	"gorm.io/gorm"
)

type Post struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Title     string         `gorm:"size:200;not null" json:"title"`
	Type      string         `gorm:"size:16;not null" json:"type"`
	Desc      string         `gorm:"type:text;not null" json:"desc"`
	Contact   string         `gorm:"size:120" json:"contact"`
	Time      string         `gorm:"size:16" json:"time"`
	AuthorID  uint           `gorm:"index;not null" json:"authorId"`
	Author    User           `gorm:"foreignKey:AuthorID" json:"author"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

