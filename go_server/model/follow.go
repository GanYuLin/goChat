package model

import "time"

// Follow 关注关系表
// 对应 follows 表

type Follow struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement"`
	FollowerID  uint64    `gorm:"not null;index"`
	FollowingID uint64    `gorm:"not null;index"`
	CreatedAt   time.Time `gorm:"autoCreateTime"`
}
