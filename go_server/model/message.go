package model

import "time"

// Message 消息正文与元数据表
// 对应 messages 表

type Message struct {
	ID             uint64    `gorm:"primaryKey;autoIncrement"`
	ConversationID uint64    `gorm:"not null;index"`
	SenderID       uint64    `gorm:"not null;index"`
	Type           string    `gorm:"type:enum('text','image','file','system');not null;default:'text';index"`
	Content        string    `gorm:"type:text"`
	Status         string    `gorm:"type:enum('normal','revoked');default:'normal'"`
	Extra          string    `gorm:"type:json"`
	CreatedAt      time.Time `gorm:"autoCreateTime"`
}
