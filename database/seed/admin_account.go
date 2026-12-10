package seed

import (
	"context"
	"fmt"
	"time"

	"github.com/chihqiang/ten-go/core/hash"
	"github.com/chihqiang/ten-go/core/logger"
	"gorm.io/gorm"

	"chihqiang/ten-admin/config"
	"chihqiang/ten-admin/model"
)

// AdminAccount 确保引导管理员账号存在。
type AdminAccount struct {
	State *State
	Admin config.Admin
}

// Name 返回步骤名。
func (s *AdminAccount) Name() string { return "admin account" }

// Run 执行管理员账号初始化，所有逻辑都在实现 Seed 接口的类型上。
func (s *AdminAccount) Run(ctx context.Context, database *gorm.DB) error {
	var count int64
	if err := database.Model(&model.Account{}).Count(&count).Error; err != nil {
		return fmt.Errorf("统计账号失败: %w", err)
	}
	if count > 0 {
		return nil
	}
	// 首次启动必须显式设置初始密码，避免空密码/示例密码直接成为超管。
	if s.Admin.Password == "" {
		return fmt.Errorf("admin.password 为空：请通过 ADMIN_PASSWORD 设置初始管理员密码")
	}

	encoded, err := hash.BcryptHashDefault(s.Admin.Password)
	if err != nil {
		return fmt.Errorf("加密初始密码失败: %w", err)
	}
	now := time.Now()
	account := model.Account{
		Username:           s.Admin.Username,
		Password:           encoded,
		Nickname:           "超级管理员",
		Status:             model.StatusEnabled,
		MustChangePassword: s.Admin.MustChangePassword,
		PasswordChangedAt:  &now,
		Roles:              []model.Role{*s.State.Role},
	}
	if err := database.WithContext(ctx).Create(&account).Error; err != nil {
		return fmt.Errorf("创建管理员账号失败: %w", err)
	}
	logger.Warn("已创建引导管理员账号，请及时修改密码",
		logger.String("username", s.Admin.Username))
	return nil
}
