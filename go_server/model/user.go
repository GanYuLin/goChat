package model

// User 用户表
// 对应 users 表

type User struct {
	ID            uint64 `gorm:"primaryKey;autoIncrement"`
	UserID        string `gorm:"column:user_id;size:64;uniqueIndex;not null"`
	NickName      string `gorm:"column:nickname;size:64;not null"`
	Email         string `gorm:"column:email;size:100"`
	Phone         string `gorm:"column:phone;size:32"`
	PasswordHash  string `gorm:"column:password_hash;size:255;not null"`
	Gender        int8   `gorm:"column:gender;default:0"`
	AvatarURL     string `gorm:"column:avatar_url;size:255"`
	Bio           string `gorm:"column:bio;size:200"` // 个性签名
	Status        int    `gorm:"column:status;default:0"`
	IsVerified    int8   `gorm:"column:is_verified;default:0"`
	LoginIP       string `gorm:"column:login_ip;size:45"`
	LastLoginTime int64  `gorm:"column:last_login_time"`
	CreatedTime   int64  `gorm:"column:created_time"`
	UpdatedTime   int64  `gorm:"column:updated_time"`
	DeletedTime   int64  `gorm:"column:deleted_time"`
}
