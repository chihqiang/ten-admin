package admin

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/chihqiang/ten-go/rest"
	"gorm.io/gorm"

	"chihqiang/ten-admin/core/kit"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

var (
	// ErrRegionNotFound 表示行政区划不存在。
	ErrRegionNotFound = rest.NewStatusError(http.StatusNotFound, "行政区划不存在")
	// ErrRegionCodeExists 表示行政区划代码重复。
	ErrRegionCodeExists = rest.NewStatusError(http.StatusConflict, "行政区划代码已存在")
	// ErrRegionHasChildren 表示行政区划仍有下级，不能删除或移动。
	ErrRegionHasChildren = rest.NewStatusError(http.StatusConflict, "行政区划存在下级，请先处理下级")
	// ErrRegionParentInvalid 表示上级行政区划不合法。
	ErrRegionParentInvalid = rest.NewStatusError(http.StatusBadRequest, "上级行政区划不合法")
	// ErrRegionLevelInvalid 表示层级不合法。
	ErrRegionLevelInvalid = rest.NewStatusError(http.StatusBadRequest, "行政区划层级不合法")
	// ErrRegionInUse 表示行政区划已被收货地址引用。
	ErrRegionInUse = rest.NewStatusError(http.StatusConflict, "行政区划已被收货地址使用")
)

var regionCodePattern = regexp.MustCompile(`^\d{6}$`)

// RegionLogic 处理后台省/市/区县三级行政区划管理。
type RegionLogic struct {
	db *gorm.DB
}

// NewRegionLogic 创建后台 RegionLogic。
func NewRegionLogic(core *svc.ServiceContext) *RegionLogic {
	return &RegionLogic{db: core.DB}
}

// Tree 返回完整行政区划树，供管理端使用。
func (l *RegionLogic) Tree(ctx context.Context) ([]model.Region, error) {
	var rows []model.Region
	if err := l.db.WithContext(ctx).Order("level ASC, sort ASC, id ASC").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("region: 查询行政区划失败: %w", err)
	}
	return kit.BuildTreeBy(rows,
		func(region model.Region) string { return region.Code },
		func(region model.Region) string { return region.ParentCode },
		func(parentCode string) bool { return parentCode == "0" },
		func(region *model.Region, children []model.Region) {
			region.Children = children
			region.HasChildren = len(children) > 0
		},
	), nil
}

// Get 按 ID 查询行政区划。
func (l *RegionLogic) Get(ctx context.Context, id int64) (*model.Region, error) {
	var region model.Region
	err := l.db.WithContext(ctx).First(&region, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrRegionNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("region: 查询行政区划失败: %w", err)
	}
	return &region, nil
}

// CreateRegionRequest 是新增行政区划的入参。
type CreateRegionRequest struct {
	Code       string `json:"code"`
	ParentCode string `json:"parentCode"`
	Name       string `json:"name"`
	Sort       int    `json:"sort"`
	Status     *int8  `json:"status"`
}

// Validate 做基础校验。
func (r *CreateRegionRequest) Validate() error {
	r.Code = strings.TrimSpace(r.Code)
	r.ParentCode = strings.TrimSpace(r.ParentCode)
	r.Name = strings.TrimSpace(r.Name)
	if r.ParentCode == "" {
		r.ParentCode = "0"
	}
	if !regionCodePattern.MatchString(r.Code) {
		return rest.NewStatusError(http.StatusBadRequest, "行政区划代码必须是 6 位数字")
	}
	if r.Name == "" || !kit.WithinRunes(r.Name, 64) {
		return rest.NewStatusError(http.StatusBadRequest, "行政区划名称不能为空且不能超过 64 个字符")
	}
	if r.Sort < 0 {
		return rest.NewStatusError(http.StatusBadRequest, "排序不能为负数")
	}
	if r.Status != nil && !model.ValidStatus(*r.Status) {
		return rest.ErrBadRequest
	}
	return nil
}

// Create 新增行政区划。层级由上级推导。
func (l *RegionLogic) Create(ctx context.Context, req *CreateRegionRequest) (*model.Region, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	var count int64
	if err := l.db.WithContext(ctx).Model(&model.Region{}).
		Where("code = ?", req.Code).Count(&count).Error; err != nil {
		return nil, fmt.Errorf("region: 检查行政区划代码失败: %w", err)
	}
	if count > 0 {
		return nil, ErrRegionCodeExists
	}

	level, err := l.resolveLevel(ctx, req.ParentCode, 0)
	if err != nil {
		return nil, err
	}
	status := model.StatusEnabled
	if req.Status != nil {
		status = *req.Status
	}
	region := model.Region{
		Code: req.Code, ParentCode: req.ParentCode, Name: req.Name,
		Level: level, Sort: req.Sort, Status: status,
	}
	if err := l.db.WithContext(ctx).Create(&region).Error; err != nil {
		return nil, fmt.Errorf("region: 创建行政区划失败: %w", err)
	}
	return &region, nil
}

// UpdateRegionRequest 是编辑行政区划的入参。Code 不可修改。
type UpdateRegionRequest struct {
	ParentCode *string `json:"parentCode"`
	Name       *string `json:"name"`
	Sort       *int    `json:"sort"`
	Status     *int8   `json:"status"`
}

// Validate 校验编辑字段。
func (r *UpdateRegionRequest) Validate() error {
	if r.Name != nil {
		name := strings.TrimSpace(*r.Name)
		if name == "" || !kit.WithinRunes(name, 64) {
			return rest.NewStatusError(http.StatusBadRequest, "行政区划名称不能为空且不能超过 64 个字符")
		}
	}
	if r.Sort != nil && *r.Sort < 0 {
		return rest.NewStatusError(http.StatusBadRequest, "排序不能为负数")
	}
	if r.Status != nil && !model.ValidStatus(*r.Status) {
		return rest.ErrBadRequest
	}
	return nil
}

// Update 编辑行政区划。Code 创建后不可修改。
func (l *RegionLogic) Update(ctx context.Context, id int64, req *UpdateRegionRequest) (*model.Region, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	region, err := l.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	updates := map[string]any{}
	if req.ParentCode != nil {
		parentCode := strings.TrimSpace(*req.ParentCode)
		if parentCode == "" {
			parentCode = "0"
		}
		if parentCode != region.ParentCode {
			hasChildren, err := l.hasChildren(ctx, region.Code)
			if err != nil {
				return nil, err
			}
			if hasChildren {
				return nil, ErrRegionHasChildren
			}
			if parentCode == region.Code {
				return nil, ErrRegionParentInvalid
			}
			level, err := l.resolveLevel(ctx, parentCode, region.Level)
			if err != nil {
				return nil, err
			}
			if level != region.Level {
				return nil, ErrRegionLevelInvalid
			}
			updates["parent_code"] = parentCode
		}
	}
	if req.Name != nil {
		updates["name"] = strings.TrimSpace(*req.Name)
	}
	if req.Sort != nil {
		updates["sort"] = *req.Sort
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if len(updates) == 0 {
		return region, nil
	}
	if err := l.db.WithContext(ctx).Model(region).Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("region: 更新行政区划失败: %w", err)
	}
	return l.Get(ctx, id)
}

// Delete 删除无下级的行政区划。
func (l *RegionLogic) Delete(ctx context.Context, id int64) error {
	region, err := l.Get(ctx, id)
	if err != nil {
		return err
	}
	hasChildren, err := l.hasChildren(ctx, region.Code)
	if err != nil {
		return err
	}
	if hasChildren {
		return ErrRegionHasChildren
	}
	var refs int64
	if err := l.db.WithContext(ctx).Model(&model.UserAddress{}).
		Where("province_code = ? OR city_code = ? OR district_code = ?", region.Code, region.Code, region.Code).
		Count(&refs).Error; err != nil {
		return fmt.Errorf("region: 查询地址引用失败: %w", err)
	}
	if refs > 0 {
		return ErrRegionInUse
	}
	if err := l.db.WithContext(ctx).Delete(&model.Region{}, id).Error; err != nil {
		return fmt.Errorf("region: 删除行政区划失败: %w", err)
	}
	return nil
}

// resolveLevel 根据上级代码推导层级。
func (l *RegionLogic) resolveLevel(ctx context.Context, parentCode string, currentLevel int8) (int8, error) {
	parentCode = strings.TrimSpace(parentCode)
	if parentCode == "" || parentCode == "0" {
		return model.RegionLevelProvince, nil
	}
	var parent model.Region
	err := l.db.WithContext(ctx).Where("code = ?", parentCode).First(&parent).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, ErrRegionParentInvalid
	}
	if err != nil {
		return 0, fmt.Errorf("region: 查询上级行政区划失败: %w", err)
	}
	if parent.Status != model.StatusEnabled {
		return 0, rest.NewStatusError(http.StatusBadRequest, "上级行政区划已停用")
	}
	if parent.Level >= model.RegionLevelDistrict {
		return 0, ErrRegionLevelInvalid
	}
	level := parent.Level + 1
	if currentLevel != 0 && level != currentLevel {
		return 0, ErrRegionLevelInvalid
	}
	return level, nil
}

func (l *RegionLogic) hasChildren(ctx context.Context, code string) (bool, error) {
	var count int64
	if err := l.db.WithContext(ctx).Model(&model.Region{}).
		Where("parent_code = ?", code).Count(&count).Error; err != nil {
		return false, fmt.Errorf("region: 查询下级行政区划失败: %w", err)
	}
	return count > 0, nil
}
