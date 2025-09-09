package model

// Attachment 附件元信息表
// 对应 attachments 表

type Attachment struct {
	ID        uint64 `gorm:"primaryKey;autoIncrement"`
	MessageID uint64 `gorm:"not null;index"`
	URL       string `gorm:"size:1024;not null"`
	Filename  string `gorm:"size:255"`
	Mime      string `gorm:"size:128"`
	Size      uint64 `gorm:"default:0"`
}
