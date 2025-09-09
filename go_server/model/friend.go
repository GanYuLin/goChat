package model

import "time"

// Friend 好友/好友申请表
// 对应 friends 表

type Friend struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement"`
	UserID    uint64    `gorm:"not null;index"`
	FriendID  uint64    `gorm:"not null;index"`
	Status    string    `gorm:"type:enum('pending','accepted','blocked');default:'pending'"`
	Remark    string    `gorm:"size:255"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}
