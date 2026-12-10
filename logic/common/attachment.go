package common

import (
	"context"
	"errors"
	"fmt"

	tenstorage "github.com/chihqiang/ten-go/core/storage"
	"gorm.io/gorm"

	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

// AttachmentLogic 提供附件记录与对象存储的共享底层能力。
//
// 后台附件列表/删除在 logic/admin，C 端上传在 logic/user；本类型只保留
// 两边都需要且没有调用方差异的存储读写、秒传查询和访问地址生成。
type AttachmentLogic struct {
	db     *gorm.DB
	store  tenstorage.Storage
	driver string
}

// NewAttachmentLogic 创建共享附件存储服务。
func NewAttachmentLogic(core *svc.ServiceContext) *AttachmentLogic {
	return &AttachmentLogic{
		db:     core.DB,
		store:  core.Storage,
		driver: string(core.Config.Storage.Driver),
	}
}

// Create 写入一条附件记录。
func (l *AttachmentLogic) Create(ctx context.Context, attachment *model.Attachment) error {
	if err := l.db.WithContext(ctx).Create(attachment).Error; err != nil {
		return fmt.Errorf("attachment: 创建附件记录失败: %w", err)
	}
	return nil
}

// FindReusable 查找可复用的相同内容附件，用于秒传。
func (l *AttachmentLogic) FindReusable(ctx context.Context, hash string, size int64, mimeType, driver, bucket string) (*model.Attachment, error) {
	var attachment model.Attachment
	err := l.db.WithContext(ctx).
		Where("hash = ? AND size = ? AND mime = ? AND driver = ? AND bucket = ?", hash, size, mimeType, driver, bucket).
		Order("id ASC").First(&attachment).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("attachment: 查询可复用附件失败: %w", err)
	}
	return &attachment, nil
}

// URLFor 根据记录保存的驱动和相对路径生成访问地址。记录所属驱动不在
// 当前配置中时，返回空地址而不是用错误的前缀拼接。
func (l *AttachmentLogic) URLFor(ctx context.Context, driver, objectPath string) (string, error) {
	if l.store == nil || objectPath == "" {
		return "", nil
	}
	if driver != "" && l.driver != "" && driver != l.driver {
		return "", nil
	}
	url, err := l.store.URL(ctx, objectPath)
	if err != nil {
		return "", fmt.Errorf("attachment: 生成访问地址失败: %w", err)
	}
	return url, nil
}

// ExistsByPath 报告存储路径是否仍对应一条未删除的附件记录。
func (l *AttachmentLogic) ExistsByPath(ctx context.Context, path, driver string) (bool, error) {
	var count int64
	if err := l.db.WithContext(ctx).Model(&model.Attachment{}).
		Where("path = ? AND driver = ?", path, driver).Count(&count).Error; err != nil {
		return false, fmt.Errorf("attachment: 查询附件路径失败: %w", err)
	}
	return count > 0, nil
}
