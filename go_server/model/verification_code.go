package model

import "time"

// VerificationCode 表示手机验证码信息
// 对应数据库表 verification_codes
// 注意：gorm.Model 默认包含 ID、CreatedAt、UpdatedAt、DeletedAt 字段
// 这里根据 SQL 建表语句自定义字段

type VerificationCode struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement"`
	PhoneNumber string    `gorm:"size:20;not null;index:idx_phone_type"`                       // 手机号
	Code        string    `gorm:"size:10;not null"`                                            // 验证码
	Type        string    `gorm:"type:enum('login','register');not null;index:idx_phone_type"` // 验证码类型
	IsUsed      bool      `gorm:"default:false"`                                               // 是否已使用
	ExpiresAt   time.Time `gorm:"not null;index:idx_expires"`                                  // 过期时间
	CreatedAt   time.Time `gorm:"autoCreateTime"`                                              // 创建时间
}
