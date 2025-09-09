package model

import "time"

// MessageReceipt 消息送达/已读状态表
// 对应 message_receipts 表

type MessageReceipt struct {
	ID          uint64 `gorm:"primaryKey;autoIncrement"`
	MessageID   uint64 `gorm:"not null;index"`
	UserID      uint64 `gorm:"not null;index"`
	DeliveredAt *time.Time
	ReadAt      *time.Time
}
