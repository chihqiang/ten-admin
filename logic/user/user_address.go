package user

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/chihqiang/ten-go/rest"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"chihqiang/ten-admin/core/kit"
	"chihqiang/ten-admin/model"
	"chihqiang/ten-admin/svc"
)

const maxUserAddresses = 20

var (
	// ErrUserAddressNotFound 表示当前用户不存在该收货地址。
	ErrUserAddressNotFound = rest.NewStatusError(http.StatusNotFound, "收货地址不存在")
	// ErrUserAddressLimit 表示收货地址数量达到上限。
	ErrUserAddressLimit = rest.NewStatusError(http.StatusConflict, "收货地址数量已达上限")
	// ErrUserAddressInvalid 表示收货地址字段不完整或超长。
	ErrUserAddressInvalid = rest.NewStatusError(http.StatusBadRequest, "收货地址信息不完整")
)

// UserAddressLogic 处理 C 端用户收货地址。
type UserAddressLogic struct {
	db      *gorm.DB
	regions *RegionLogic
}

// NewUserAddressLogic 创建 UserAddressLogic。
func NewUserAddressLogic(core *svc.ServiceContext) *UserAddressLogic {
	return &UserAddressLogic{db: core.DB, regions: NewRegionLogic(core)}
}

// List 返回当前用户的全部收货地址，默认地址排在前面。
func (l *UserAddressLogic) List(ctx context.Context, userID int64) ([]model.UserAddress, error) {
	var rows []model.UserAddress
	if err := l.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("is_default DESC, id ASC").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("user-address: 查询地址失败: %w", err)
	}
	return rows, nil
}

// Get 查询当前用户自己的收货地址。
func (l *UserAddressLogic) Get(ctx context.Context, userID, id int64) (*model.UserAddress, error) {
	var address model.UserAddress
	err := l.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).First(&address).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrUserAddressNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("user-address: 查询地址失败: %w", err)
	}
	return &address, nil
}

// CreateUserAddressRequest 是新增收货地址的入参。
type CreateUserAddressRequest struct {
	Receiver     string `json:"receiver"`
	Phone        string `json:"phone"`
	ProvinceCode string `json:"provinceCode"`
	CityCode     string `json:"cityCode"`
	DistrictCode string `json:"districtCode"`
	Detail       string `json:"detail"`
	PostalCode   string `json:"postalCode"`
	IsDefault    bool   `json:"isDefault"`
}

// Validate 规范化并校验收货地址文本字段。
func (r *CreateUserAddressRequest) Validate() error {
	r.Receiver = strings.TrimSpace(r.Receiver)
	r.Phone = strings.TrimSpace(r.Phone)
	r.ProvinceCode = strings.TrimSpace(r.ProvinceCode)
	r.CityCode = strings.TrimSpace(r.CityCode)
	r.DistrictCode = strings.TrimSpace(r.DistrictCode)
	r.Detail = strings.TrimSpace(r.Detail)
	r.PostalCode = strings.TrimSpace(r.PostalCode)
	if err := r.validateText(); err != nil {
		return err
	}
	if r.ProvinceCode == "" || r.CityCode == "" || r.DistrictCode == "" {
		return ErrUserAddressInvalid
	}
	return nil
}

// UpdateUserAddressRequest 是编辑收货地址的入参。是否默认由独立接口设置。
type UpdateUserAddressRequest struct {
	Receiver     string `json:"receiver"`
	Phone        string `json:"phone"`
	ProvinceCode string `json:"provinceCode"`
	CityCode     string `json:"cityCode"`
	DistrictCode string `json:"districtCode"`
	Detail       string `json:"detail"`
	PostalCode   string `json:"postalCode"`
}

// Validate 规范化并校验收货地址文本字段。
func (r *UpdateUserAddressRequest) Validate() error {
	r.Receiver = strings.TrimSpace(r.Receiver)
	r.Phone = strings.TrimSpace(r.Phone)
	r.ProvinceCode = strings.TrimSpace(r.ProvinceCode)
	r.CityCode = strings.TrimSpace(r.CityCode)
	r.DistrictCode = strings.TrimSpace(r.DistrictCode)
	r.Detail = strings.TrimSpace(r.Detail)
	r.PostalCode = strings.TrimSpace(r.PostalCode)
	if err := r.validateText(); err != nil {
		return err
	}
	if r.ProvinceCode == "" || r.CityCode == "" || r.DistrictCode == "" {
		return ErrUserAddressInvalid
	}
	return nil
}

func (r *CreateUserAddressRequest) validateText() error {
	if r.Receiver == "" || !kit.WithinRunes(r.Receiver, 32) {
		return ErrUserAddressInvalid
	}
	if r.Phone == "" || !kit.WithinRunes(r.Phone, 32) {
		return ErrUserAddressInvalid
	}
	if r.Detail == "" || !kit.WithinRunes(r.Detail, 255) {
		return ErrUserAddressInvalid
	}
	if !kit.WithinRunes(r.PostalCode, 16) {
		return ErrUserAddressInvalid
	}
	return nil
}

func (r *UpdateUserAddressRequest) validateText() error {
	if r.Receiver == "" || !kit.WithinRunes(r.Receiver, 32) {
		return ErrUserAddressInvalid
	}
	if r.Phone == "" || !kit.WithinRunes(r.Phone, 32) {
		return ErrUserAddressInvalid
	}
	if r.Detail == "" || !kit.WithinRunes(r.Detail, 255) {
		return ErrUserAddressInvalid
	}
	if !kit.WithinRunes(r.PostalCode, 16) {
		return ErrUserAddressInvalid
	}
	return nil
}

// Create 新增收货地址。第一条地址自动成为默认地址。
func (l *UserAddressLogic) Create(ctx context.Context, userID int64, req *CreateUserAddressRequest) (*model.UserAddress, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	province, city, district, err := l.regions.ResolveAddressCodes(ctx, req.ProvinceCode, req.CityCode, req.DistrictCode)
	if err != nil {
		return nil, err
	}

	var address model.UserAddress
	err = l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 锁定用户行，串行化同一用户的地址写入，避免并发创建突破数量上限
		// 或同时产生多个默认地址。
		if err := l.lockAddressOwner(tx, userID); err != nil {
			return err
		}
		var count int64
		if err := tx.Model(&model.UserAddress{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
			return fmt.Errorf("user-address: 查询地址数量失败: %w", err)
		}
		if count >= maxUserAddresses {
			return ErrUserAddressLimit
		}
		isDefault := req.IsDefault || count == 0
		if isDefault {
			if err := tx.Model(&model.UserAddress{}).Where("user_id = ?", userID).
				Update("is_default", false).Error; err != nil {
				return fmt.Errorf("user-address: 重置默认地址失败: %w", err)
			}
		}
		address = model.UserAddress{
			UserID:       userID,
			ProvinceCode: province.Code, CityCode: city.Code, DistrictCode: district.Code,
			Province: province.Name, City: city.Name, District: district.Name,
			Receiver: req.Receiver, Phone: req.Phone, Detail: req.Detail,
			PostalCode: req.PostalCode, IsDefault: isDefault,
		}
		return tx.Create(&address).Error
	})
	if err != nil {
		if errors.Is(err, ErrUserAddressLimit) {
			return nil, ErrUserAddressLimit
		}
		return nil, fmt.Errorf("user-address: 创建地址失败: %w", err)
	}
	return &address, nil
}

// Update 编辑当前用户的收货地址。地区名称由服务端重新填充。
func (l *UserAddressLogic) Update(ctx context.Context, userID, id int64, req *UpdateUserAddressRequest) (*model.UserAddress, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if _, err := l.Get(ctx, userID, id); err != nil {
		return nil, err
	}
	province, city, district, err := l.regions.ResolveAddressCodes(ctx, req.ProvinceCode, req.CityCode, req.DistrictCode)
	if err != nil {
		return nil, err
	}
	updates := map[string]any{
		"receiver": req.Receiver, "phone": req.Phone,
		"province_code": province.Code, "city_code": city.Code, "district_code": district.Code,
		"province": province.Name, "city": city.Name, "district": district.Name,
		"detail": req.Detail, "postal_code": req.PostalCode,
	}
	if err := l.db.WithContext(ctx).Model(&model.UserAddress{}).
		Where("id = ? AND user_id = ?", id, userID).Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("user-address: 更新地址失败: %w", err)
	}
	return l.Get(ctx, userID, id)
}

// SetDefault 将当前用户的某个地址设为默认地址。
func (l *UserAddressLogic) SetDefault(ctx context.Context, userID, id int64) error {
	if _, err := l.Get(ctx, userID, id); err != nil {
		return err
	}
	err := l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := l.lockAddressOwner(tx, userID); err != nil {
			return err
		}
		if err := tx.Model(&model.UserAddress{}).Where("user_id = ?", userID).
			Update("is_default", false).Error; err != nil {
			return fmt.Errorf("user-address: 重置默认地址失败: %w", err)
		}
		result := tx.Model(&model.UserAddress{}).
			Where("id = ? AND user_id = ?", id, userID).Update("is_default", true)
		if result.Error != nil {
			return fmt.Errorf("user-address: 设置默认地址失败: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return ErrUserAddressNotFound
		}
		return nil
	})
	return err
}

// lockAddressOwner 锁定用户行，作为同一用户地址写入的串行化锁。
func (l *UserAddressLogic) lockAddressOwner(tx *gorm.DB, userID int64) error {
	var user model.User
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Select("id").First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUserAddressNotFound
		}
		return fmt.Errorf("user-address: 锁定用户失败: %w", err)
	}
	return nil
}

// Delete 删除当前用户的收货地址；删除默认地址后自动把最早创建的一条设为默认。
func (l *UserAddressLogic) Delete(ctx context.Context, userID, id int64) error {
	address, err := l.Get(ctx, userID, id)
	if err != nil {
		return err
	}
	return l.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := l.lockAddressOwner(tx, userID); err != nil {
			return err
		}
		result := tx.Where("id = ? AND user_id = ?", id, userID).
			Delete(&model.UserAddress{})
		if result.Error != nil {
			return fmt.Errorf("user-address: 删除地址失败: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return ErrUserAddressNotFound
		}
		if !address.IsDefault {
			return nil
		}
		var next model.UserAddress
		err := tx.Where("user_id = ? AND id <> ?", userID, id).Order("id ASC").First(&next).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("user-address: 查询默认地址候选失败: %w", err)
		}
		if err := tx.Model(&next).Update("is_default", true).Error; err != nil {
			return fmt.Errorf("user-address: 更新默认地址失败: %w", err)
		}
		return nil
	})
}
