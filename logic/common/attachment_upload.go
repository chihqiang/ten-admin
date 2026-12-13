package common

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"strings"
	"time"

	tenstorage "github.com/chihqiang/ten-go/core/storage"
	"github.com/chihqiang/ten-go/rest"
	_ "golang.org/x/image/webp"

	"chihqiang/ten-admin/core/kit"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

var (
	// ErrAttachmentTooLarge 表示上传附件超过大小限制。
	ErrAttachmentTooLarge = rest.NewStatusError(http.StatusRequestEntityTooLarge, "附件超过大小限制")
	// ErrAttachmentType 表示上传附件类型不在允许列表。
	ErrAttachmentType = rest.NewStatusError(http.StatusBadRequest, "不支持的附件类型")
	// ErrImageInvalid 表示图片内容无法解析。
	ErrImageInvalid = rest.NewStatusError(http.StatusBadRequest, "图片格式无效")
)

// AttachmentUploadLogic 负责附件上传、去重和记录落库。后台账号与 C 端用户
// 共用同一套上传管线，上传人类型由调用方传入。
type AttachmentUploadLogic struct {
	shared  *AttachmentLogic
	store   tenstorage.Storage
	driver  string
	bucket  string
	maxSize int64
	allowed map[string]string // MIME -> 扩展名
}

// NewAttachmentUploadLogic 创建附件上传逻辑。配置中的 allowedTypes 为空时
// 默认允许常见图片类型。
func NewAttachmentUploadLogic(core *svc.ServiceContext) *AttachmentUploadLogic {
	maxSize := core.Config.Storage.MaxSize
	if maxSize <= 0 {
		maxSize = 5 << 20
	}
	return &AttachmentUploadLogic{
		shared:  NewAttachmentLogic(core),
		store:   core.Storage,
		driver:  string(core.Config.Storage.Driver),
		bucket:  core.Config.Storage.BucketName(),
		maxSize: maxSize,
		allowed: kit.AllowedMimeTypes(core.Config.Storage.AllowedTypes),
	}
}

// MaxSize 返回单次上传允许的最大字节数。
func (l *AttachmentUploadLogic) MaxSize() int64 { return l.maxSize }

// Upload 校验图片内容，命中秒传时复用存储对象，否则写入存储并落库。
func (l *AttachmentUploadLogic) Upload(ctx context.Context, data []byte, filename string, uploaderType int8, uploaderID int64, uploaderName string) (*model.Attachment, error) {
	if l.store == nil {
		return nil, rest.ErrServerUnavailable
	}
	contentType := http.DetectContentType(data)
	ext, ok := l.allowed[contentType]
	if !ok || !strings.HasPrefix(contentType, "image/") {
		return nil, ErrAttachmentType
	}
	imageConfig, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, ErrImageInvalid
	}

	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])
	existing, err := l.shared.FindReusable(ctx, hash, int64(len(data)), contentType, l.driver, l.bucket)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		record := model.Attachment{
			Name: kit.TruncateString(filename, 255), Path: existing.Path,
			Driver: existing.Driver, Bucket: existing.Bucket,
			Mime: contentType, Size: int64(len(data)), Hash: hash,
			Width: imageConfig.Width, Height: imageConfig.Height,
			UploaderType: uploaderType, UploaderID: uploaderID, UploaderName: uploaderName, Deduplicated: true,
		}
		if err := l.shared.Create(ctx, &record); err != nil {
			return nil, err
		}
		record.URL, err = l.shared.URLFor(ctx, record.Driver, record.Path)
		if err != nil {
			return nil, err
		}
		return &record, nil
	}

	var nameBytes [16]byte
	if _, err := rand.Read(nameBytes[:]); err != nil {
		return nil, rest.ErrServerUnavailable
	}
	objectPath := time.Now().Format("2006/01/02") + "/" + hex.EncodeToString(nameBytes[:]) + ext
	writeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := l.store.Write(writeCtx, objectPath, data); err != nil {
		return nil, fmt.Errorf("attachment: 保存附件失败: %w", err)
	}
	accessURL, err := l.shared.URLFor(writeCtx, l.driver, objectPath)
	if err != nil {
		_, _ = l.store.Delete(writeCtx, objectPath)
		return nil, err
	}
	record := model.Attachment{
		Name: kit.TruncateString(filename, 255), Path: objectPath, URL: accessURL,
		Driver: l.driver, Bucket: l.bucket, Mime: contentType, Size: int64(len(data)), Hash: hash,
		Width: imageConfig.Width, Height: imageConfig.Height,
		UploaderType: uploaderType, UploaderID: uploaderID, UploaderName: uploaderName,
	}
	if err := l.shared.Create(ctx, &record); err != nil {
		_, _ = l.store.Delete(writeCtx, objectPath)
		return nil, err
	}
	return &record, nil
}
