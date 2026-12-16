package admin

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/chihqiang/ten-go/core/logger"
	tenstorage "github.com/chihqiang/ten-go/core/storage"
	"github.com/chihqiang/ten-go/rest"
	"gorm.io/gorm"

	"chihqiang/ten-admin/core/httpx"
	"chihqiang/ten-admin/core/repository/authz"
	commonlogic "chihqiang/ten-admin/logic/common"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

// ErrAttachmentNotFound 表示附件记录不存在。
var ErrAttachmentNotFound = rest.NewStatusError(http.StatusNotFound, "附件不存在")

// ListAttachmentsQuery 是后台附件列表查询条件。
type ListAttachmentsQuery struct {
	Page    int
	Size    int
	Keyword string
	Mime    string
}

// AttachmentLogic 负责后台附件记录查询、删除与存储清理。
type AttachmentLogic struct {
	db     *gorm.DB
	store  tenstorage.Storage
	driver string
	authz  *authz.Authorizer
	shared *commonlogic.AttachmentLogic
}

// NewAttachmentLogic 创建后台附件逻辑。core.Authz 用于按数据范围过滤列表。
func NewAttachmentLogic(core *svc.ServiceContext) *AttachmentLogic {
	return &AttachmentLogic{
		db:     core.DB,
		store:  core.Storage,
		driver: string(core.Config.Storage.Driver),
		authz:  core.Authz,
		shared: commonlogic.NewAttachmentLogic(core),
	}
}

// List 分页查询后台账号上传的附件，并按操作者的数据范围过滤。
func (l *AttachmentLogic) List(ctx context.Context, operatorID int64, query ListAttachmentsQuery) (*httpx.PageResult[model.Attachment], error) {
	db := l.db.WithContext(ctx).Model(&model.Attachment{})
	if l.authz != nil {
		sub, all, err := l.authz.VisibleAccountsQuery(ctx, operatorID)
		if err != nil {
			return nil, err
		}
		if !all {
			// 受限管理员仍只看到数据范围内后台账号上传的附件。
			db = db.Where("uploader_type = ? AND uploader_id IN (?)", model.UploaderTypeAccount, sub)
		}
	}
	return l.paginate(ctx, db, query)
}

// paginate 统一处理筛选、分页、上传人名称和访问地址。
func (l *AttachmentLogic) paginate(ctx context.Context, db *gorm.DB, query ListAttachmentsQuery) (*httpx.PageResult[model.Attachment], error) {
	page, size := httpx.NormalizePage(query.Page, query.Size, 10)
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where("name LIKE ? OR path LIKE ?", like, like)
	}
	if mimeType := strings.TrimSpace(query.Mime); mimeType != "" {
		db = db.Where("mime = ?", mimeType)
	}
	var total int64
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("attachment: 统计附件失败: %w", err)
	}
	var attachments []model.Attachment
	if err := db.Order("id DESC").
		Offset((page - 1) * size).Limit(size).
		Find(&attachments).Error; err != nil {
		return nil, fmt.Errorf("attachment: 查询附件失败: %w", err)
	}
	if attachments == nil {
		attachments = []model.Attachment{}
	}
	if err := l.fillUploaderNames(ctx, attachments); err != nil {
		return nil, fmt.Errorf("attachment: 查询上传人失败: %w", err)
	}
	if err := l.fillURLs(ctx, attachments); err != nil {
		return nil, fmt.Errorf("attachment: 生成访问地址失败: %w", err)
	}
	return &httpx.PageResult[model.Attachment]{List: attachments, Page: page, Size: size, Total: total}, nil
}

// fillURLs 在返回列表前根据相对路径生成访问地址，避免把绝对地址落库。
func (l *AttachmentLogic) fillURLs(ctx context.Context, attachments []model.Attachment) error {
	for i := range attachments {
		url, err := l.shared.URLFor(ctx, attachments[i].Driver, attachments[i].Path)
		if err != nil {
			return err
		}
		attachments[i].URL = url
	}
	return nil
}

// fillUploaderNames 批量填充上传人名称，支持后台账号和 C 端用户。
func (l *AttachmentLogic) fillUploaderNames(ctx context.Context, attachments []model.Attachment) error {
	accountIDs := make([]int64, 0, len(attachments))
	userIDs := make([]int64, 0, len(attachments))
	seenAccounts := make(map[int64]struct{}, len(attachments))
	seenUsers := make(map[int64]struct{}, len(attachments))
	for _, attachment := range attachments {
		if attachment.UploaderID == 0 {
			continue
		}
		switch attachment.UploaderType {
		case model.UploaderTypeAccount:
			if _, ok := seenAccounts[attachment.UploaderID]; !ok {
				seenAccounts[attachment.UploaderID] = struct{}{}
				accountIDs = append(accountIDs, attachment.UploaderID)
			}
		case model.UploaderTypeUser:
			if _, ok := seenUsers[attachment.UploaderID]; !ok {
				seenUsers[attachment.UploaderID] = struct{}{}
				userIDs = append(userIDs, attachment.UploaderID)
			}
		}
	}
	accountNames := make(map[int64]string, len(accountIDs))
	if len(accountIDs) > 0 {
		var accounts []model.Account
		if err := l.db.WithContext(ctx).Unscoped().Select("id", "username").
			Where("id IN ?", accountIDs).Find(&accounts).Error; err != nil {
			return err
		}
		for _, account := range accounts {
			accountNames[account.ID] = account.Username
		}
	}
	userNames := make(map[int64]string, len(userIDs))
	if len(userIDs) > 0 {
		var users []model.User
		if err := l.db.WithContext(ctx).Unscoped().Select("id", "username", "nickname").
			Where("id IN ?", userIDs).Find(&users).Error; err != nil {
			return err
		}
		for _, user := range users {
			if user.Nickname != "" {
				userNames[user.ID] = user.Nickname
			} else {
				userNames[user.ID] = user.Username
			}
		}
	}
	for i := range attachments {
		if attachments[i].UploaderType == model.UploaderTypeUser {
			attachments[i].UploaderName = userNames[attachments[i].UploaderID]
		} else {
			attachments[i].UploaderName = accountNames[attachments[i].UploaderID]
		}
	}
	return nil
}

// Delete 删除操作者数据范围内的后台附件记录并清理存储对象。
func (l *AttachmentLogic) Delete(ctx context.Context, operatorID, id int64) error {
	var attachment model.Attachment
	if err := l.db.WithContext(ctx).First(&attachment, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrAttachmentNotFound
		}
		return fmt.Errorf("attachment: 查询附件失败: %w", err)
	}
	if l.authz != nil {
		ids, all, err := l.authz.VisibleAccountIDs(ctx, operatorID)
		if err != nil {
			return err
		}
		if !all && (attachment.UploaderType != model.UploaderTypeAccount ||
			!slices.Contains(ids, attachment.UploaderID)) {
			return ErrAttachmentNotFound
		}
	}
	return l.remove(ctx, attachment)
}

// remove 删除记录，并在没有其他有效记录共享路径时清理存储对象。
func (l *AttachmentLogic) remove(ctx context.Context, attachment model.Attachment) error {
	var shared int64
	if err := l.db.WithContext(ctx).Model(&model.Attachment{}).
		Where("path = ? AND driver = ? AND id <> ?", attachment.Path, attachment.Driver, attachment.ID).Count(&shared).Error; err != nil {
		return fmt.Errorf("attachment: 统计共享附件失败: %w", err)
	}
	// 先删记录再删对象：对象删除失败最多留下存储垃圾，不会出现
	// “记录还在、文件已丢”的坏状态。
	if err := l.db.WithContext(ctx).Delete(&model.Attachment{}, attachment.ID).Error; err != nil {
		return fmt.Errorf("attachment: 删除附件记录失败: %w", err)
	}
	if shared == 0 && l.store != nil {
		if _, err := l.store.Delete(ctx, attachment.Path); err != nil {
			logger.WarnCtx(ctx, "attachment: 删除存储对象失败",
				logger.String("path", attachment.Path), logger.Err(err))
		}
	}
	return nil
}

// CleanupDeleted 清理已软删除的附件记录；没有有效记录共享的存储对象一并删除。
const attachmentCleanupBatch = 200

// CleanupDeleted 分批清理已软删除的附件记录与不再被引用的存储对象。
func (l *AttachmentLogic) CleanupDeleted(ctx context.Context) (string, error) {
	var records, objects int64
	for {
		var batch []model.Attachment
		if err := l.db.WithContext(ctx).Unscoped().
			Where("deleted_at IS NOT NULL").Order("id").
			Limit(attachmentCleanupBatch).Find(&batch).Error; err != nil {
			return "", fmt.Errorf("attachment: 查询已删除附件失败: %w", err)
		}
		if len(batch) == 0 {
			return fmt.Sprintf("清理已删除附件 %d 条，删除存储对象 %d 个", records, objects), nil
		}

		paths := make([]string, 0, len(batch))
		ids := make([]int64, 0, len(batch))
		for _, attachment := range batch {
			paths = append(paths, attachment.Path)
			ids = append(ids, attachment.ID)
		}

		// 一次查出这批路径仍被有效记录引用的情况，避免逐条 COUNT。
		type activePath struct {
			Path   string `gorm:"column:path"`
			Driver string `gorm:"column:driver"`
		}
		var active []activePath
		if err := l.db.WithContext(ctx).Model(&model.Attachment{}).
			Select("path", "driver").Where("path IN ?", paths).Find(&active).Error; err != nil {
			return "", fmt.Errorf("attachment: 统计有效附件失败: %w", err)
		}
		referenced := make(map[string]struct{}, len(active))
		for _, item := range active {
			referenced[item.Driver+"\x00"+item.Path] = struct{}{}
		}

		// 先删记录再删对象：对象删除失败最多留下存储垃圾，不会出现
		// “记录还在、文件已丢”的坏状态。
		if err := l.db.WithContext(ctx).Unscoped().Where("id IN ?", ids).
			Delete(&model.Attachment{}).Error; err != nil {
			return "", fmt.Errorf("attachment: 清理附件记录失败: %w", err)
		}
		records += int64(len(ids))

		if l.store != nil {
			for _, attachment := range batch {
				if _, ok := referenced[attachment.Driver+"\x00"+attachment.Path]; ok {
					continue
				}
				if l.driver != "" && attachment.Driver != "" && attachment.Driver != l.driver {
					continue
				}
				removed, err := l.store.Delete(ctx, attachment.Path)
				if err != nil {
					logger.WarnCtx(ctx, "attachment: 删除存储对象失败",
						logger.String("path", attachment.Path), logger.Err(err))
					continue
				}
				objects += removed
			}
		}
	}
}
