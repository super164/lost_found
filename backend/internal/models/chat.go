package models

import "time"

type ChatRoom struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	PostID    uint      `gorm:"index;not null" json:"postId"`
	UserAID   uint      `gorm:"index;not null" json:"userAId"`
	UserBID   uint      `gorm:"index;not null" json:"userBId"`
	CreatedAt time.Time `json:"createdAt"`
}

type ChatMessage struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	RoomID     uint      `gorm:"index;not null" json:"roomId"`
	FromUserID uint      `gorm:"index;not null" json:"fromUserId"`
	Text       string    `gorm:"type:text;not null" json:"text"`
	CreatedAt  time.Time `json:"createdAt"`
}

