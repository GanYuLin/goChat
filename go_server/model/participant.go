package model

import "time"

// Participant 会话成员表
// 对应 participants 表

type Participant struct {
	ID                uint64    `gorm:"primaryKey;autoIncrement"`
	ConversationID    uint64    `gorm:"not null;index"`
	UserID            uint64    `gorm:"not null;index"`
	Role              int8      `gorm:"default:0"`
	JoinedAt          time.Time `gorm:"autoCreateTime"`
	LastReadMessageID uint64    `gorm:"default:null"`
}
