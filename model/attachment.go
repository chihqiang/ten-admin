package model

import (
	"time"

	"gorm.io/gorm"
)

// 附件上传人类型。
const (
	UploaderTypeAccount int8 = 1
	UploaderTypeUser    int8 = 2
)

// Attachment 记录一次上传的附件元数据。
type Attachment struct {
	ID   int64  `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	Name string `gorm:"size:255;comment:原始附件名" json:"name"` // 原始附件名
	// Path 是存储桶内的相对对象路径，例如 2026/11/27/<hash>.png。
	Path string `gorm:"size:255;index:idx_ten_attachments_path_driver,priority:1;comment:相对存储路径" json:"path"`
	// URL 由 Driver + Path 在读取时动态生成，不写入数据库。
	URL string `gorm:"-" json:"url"`
	// Driver 是存储驱动，例如 local / oss / cos / kodo。
	Driver string `gorm:"size:32;index:idx_ten_attachments_path_driver,priority:2;comment:存储驱动" json:"driver"`
	// Bucket 是附件写入时的存储桶快照；local 驱动为空。
	Bucket string `gorm:"size:128;index;default:'';comment:存储桶" json:"bucket"`
	Mime   string `gorm:"size:128;index;comment:MIME 类型" json:"mime"`
	Size   int64  `gorm:"comment:文件大小（字节）" json:"size"`
	// Hash 是附件内容的 SHA-256，便于去重与校验。
	Hash string `gorm:"size:64;index;comment:文件 SHA-256" json:"hash"`
	// Width/Height 仅图片文件有值。
	Width  int `gorm:"comment:图片宽度" json:"width"`
	Height int `gorm:"comment:图片高度" json:"height"`
	// UploaderType 标识上传人是后台账号还是 C 端用户。
	UploaderType int8  `gorm:"not null;default:1;index:idx_attachment_uploader,priority:1;comment:上传人类型：1 账号 2 用户" json:"uploaderType"`
	UploaderID   int64 `gorm:"not null;default:0;index:idx_attachment_uploader,priority:2;comment:上传人 ID" json:"uploaderId"`
	// UploaderName 仅用于接口展示，不写入数据库。
	UploaderName string `gorm:"-" json:"uploaderName,omitempty"`
	// Deduplicated 表示本次上传命中了相同内容的已有附件，未重复写入存储。
	Deduplicated bool           `gorm:"-" json:"deduplicated,omitempty"`
	CreatedAt    time.Time      `gorm:"comment:创建时间" json:"createdAt"`
	UpdatedAt    time.Time      `gorm:"comment:更新时间" json:"updatedAt"`
	DeletedAt    gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`
}

// TableName 返回附件表名。
func (Attachment) TableName() string { return TableAttachments }
