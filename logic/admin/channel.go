package admin

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/chihqiang/ten-go/rest"
	"gorm.io/gorm"

	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

// ChannelLogic 处理全局渠道。
type ChannelLogic struct {
	db *gorm.DB
}

// NewChannelLogic 创建渠道逻辑。
func NewChannelLogic(core *svc.ServiceContext) *ChannelLogic {
	return &ChannelLogic{db: core.DB}
}

// ChannelRequest 是渠道新增/编辑请求。
type ChannelRequest struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Sort   int    `json:"sort"`
	Status *int8  `json:"status"`
}

func (r *ChannelRequest) validate() error {
	r.Code = strings.ToLower(strings.TrimSpace(r.Code))
	r.Name = strings.TrimSpace(r.Name)
	if r.Code == "" || len(r.Code) > 32 {
		return rest.NewStatusError(http.StatusBadRequest, "渠道编码不能为空且不能超过 32 个字符")
	}
	if r.Name == "" || len([]rune(r.Name)) > 64 {
		return rest.NewStatusError(http.StatusBadRequest, "渠道名称不能为空且不能超过 64 个字符")
	}
	if r.Status != nil && !model.ValidStatus(*r.Status) {
		return rest.NewStatusError(http.StatusBadRequest, "渠道状态不合法")
	}
	return nil
}

// List 返回渠道列表。
func (l *ChannelLogic) List(ctx context.Context) ([]model.Channel, error) {
	var rows []model.Channel
	if err := l.db.WithContext(ctx).Order("sort ASC, id ASC").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("channel: 查询渠道失败: %w", err)
	}
	return rows, nil
}

// Create 新增渠道。
func (l *ChannelLogic) Create(ctx context.Context, req *ChannelRequest) (*model.Channel, error) {
	if err := req.validate(); err != nil {
		return nil, err
	}
	var count int64
	if err := l.db.WithContext(ctx).Model(&model.Channel{}).Where("code = ?", req.Code).Count(&count).Error; err != nil {
		return nil, fmt.Errorf("channel: 校验渠道失败: %w", err)
	}
	if count > 0 {
		return nil, rest.NewStatusError(http.StatusBadRequest, "渠道编码已存在")
	}
	status := model.StatusEnabled
	if req.Status != nil {
		status = *req.Status
	}
	channel := model.Channel{Code: req.Code, Name: req.Name, Sort: req.Sort, Status: status}
	if err := l.db.WithContext(ctx).Create(&channel).Error; err != nil {
		return nil, fmt.Errorf("channel: 创建渠道失败: %w", err)
	}
	return &channel, nil
}

// Update 编辑渠道。
func (l *ChannelLogic) Update(ctx context.Context, id int64, req *ChannelRequest) (*model.Channel, error) {
	if err := req.validate(); err != nil {
		return nil, err
	}
	var channel model.Channel
	if err := l.db.WithContext(ctx).First(&channel, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, rest.NewStatusError(http.StatusNotFound, "渠道不存在")
		}
		return nil, fmt.Errorf("channel: 查询渠道失败: %w", err)
	}
	var count int64
	if err := l.db.WithContext(ctx).Model(&model.Channel{}).
		Where("code = ? AND id <> ?", req.Code, id).Count(&count).Error; err != nil {
		return nil, fmt.Errorf("channel: 校验渠道失败: %w", err)
	}
	if count > 0 {
		return nil, rest.NewStatusError(http.StatusBadRequest, "渠道编码已存在")
	}
	updates := map[string]any{"code": req.Code, "name": req.Name, "sort": req.Sort}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if err := l.db.WithContext(ctx).Model(&channel).Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("channel: 更新渠道失败: %w", err)
	}
	if err := l.db.WithContext(ctx).First(&channel, id).Error; err != nil {
		return nil, fmt.Errorf("channel: 查询渠道失败: %w", err)
	}
	return &channel, nil
}

// Delete 删除渠道。
func (l *ChannelLogic) Delete(ctx context.Context, id int64) error {
	result := l.db.WithContext(ctx).Delete(&model.Channel{}, id)
	if result.Error != nil {
		return fmt.Errorf("channel: 删除渠道失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return rest.NewStatusError(http.StatusNotFound, "渠道不存在")
	}
	return nil
}
