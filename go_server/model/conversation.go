package model

import "time"

// Conversation 会话元信息表
// 对应 conversations 表

type Conversation struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement"`
	Type          string    `gorm:"type:enum('single','group');not null;default:'single';index"`
	Title         string    `gorm:"size:255"`
	OwnerID       uint64    `gorm:"index"`
	LastMessageID uint64    `gorm:"index"`
	CreatedTime   time.Time `gorm:"autoCreateTime"`
	UpdatedTime   time.Time `gorm:"autoUpdateTime"`
}
