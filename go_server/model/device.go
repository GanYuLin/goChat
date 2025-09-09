package model

import "time"

// Device 用户多设备信息表
// 对应 devices 表

type Device struct {
	ID         uint64    `gorm:"primaryKey;autoIncrement"`
	UserID     uint64    `gorm:"not null;index"`
	DeviceID   string    `gorm:"size:255;not null;uniqueIndex"`
	Platform   string    `gorm:"size:64"`
	LastSeenAt time.Time `gorm:"autoCreateTime"`
}
