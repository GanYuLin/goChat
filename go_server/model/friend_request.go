package model

import "time"

// FriendRequest 好友请求记录表
// 对应 friend_requests 表

type FriendRequest struct {
	ID         uint64    `gorm:"primaryKey;autoIncrement"`
	FromUserID uint64    `gorm:"not null;index"`
	ToUserID   uint64    `gorm:"not null;index"`
	Message    string    `gorm:"size:512"`
	Status     string    `gorm:"type:enum('pending','accepted','rejected','ignored');default:'pending'"`
	CreatedAt  time.Time `gorm:"autoCreateTime"`
	UpdatedAt  time.Time `gorm:"autoUpdateTime"`
}
