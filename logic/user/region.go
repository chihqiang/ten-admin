package user

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/chihqiang/ten-go/rest"
	"gorm.io/gorm"

	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

var (
	// ErrRegionAddressInvalid 表示省/市/区代码不构成合法层级。
	ErrRegionAddressInvalid = rest.NewStatusError(http.StatusBadRequest, "省市区选择不正确")
)

// RegionLogic 处理 C 端省/市/区县查询与地址校验。
type RegionLogic struct {
	db *gorm.DB
}

// NewRegionLogic 创建 C 端 RegionLogic。
func NewRegionLogic(core *svc.ServiceContext) *RegionLogic {
	return &RegionLogic{db: core.DB}
}

// Children 返回指定上级下的启用行政区划，供 C 端级联下拉使用。
func (l *RegionLogic) Children(ctx context.Context, parentCode string) ([]model.Region, error) {
	parentCode = strings.TrimSpace(parentCode)
	if parentCode == "" {
		parentCode = "0"
	}
	var rows []model.Region
	if err := l.db.WithContext(ctx).
		Where("parent_code = ? AND status = ?", parentCode, model.StatusEnabled).
		Order("sort ASC, id ASC").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("region: 查询下级行政区划失败: %w", err)
	}
	for i := range rows {
		rows[i].HasChildren = rows[i].Level < model.RegionLevelDistrict
	}
	return rows, nil
}

// ResolveAddressCodes 校验省/市/区三级代码并返回对应行政区划。
func (l *RegionLogic) ResolveAddressCodes(ctx context.Context, provinceCode, cityCode, districtCode string) (*model.Region, *model.Region, *model.Region, error) {
	provinceCode = strings.TrimSpace(provinceCode)
	cityCode = strings.TrimSpace(cityCode)
	districtCode = strings.TrimSpace(districtCode)
	if provinceCode == "" || cityCode == "" || districtCode == "" {
		return nil, nil, nil, ErrRegionAddressInvalid
	}
	var rows []model.Region
	if err := l.db.WithContext(ctx).Where("code IN ?", []string{provinceCode, cityCode, districtCode}).
		Find(&rows).Error; err != nil {
		return nil, nil, nil, fmt.Errorf("region: 查询地址行政区划失败: %w", err)
	}
	byCode := make(map[string]model.Region, len(rows))
	for _, row := range rows {
		byCode[row.Code] = row
	}
	province, ok := byCode[provinceCode]
	if !ok || province.Level != model.RegionLevelProvince || province.Status != model.StatusEnabled {
		return nil, nil, nil, ErrRegionAddressInvalid
	}
	city, ok := byCode[cityCode]
	if !ok || city.Level != model.RegionLevelCity || city.ParentCode != province.Code ||
		city.Status != model.StatusEnabled {
		return nil, nil, nil, ErrRegionAddressInvalid
	}
	district, ok := byCode[districtCode]
	if !ok || district.Level != model.RegionLevelDistrict || district.ParentCode != city.Code ||
		district.Status != model.StatusEnabled {
		return nil, nil, nil, ErrRegionAddressInvalid
	}
	return &province, &city, &district, nil
}
