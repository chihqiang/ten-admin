package seed

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"chihqiang/ten-admin/model"
)

// AdminRoleCode 是引导账号使用的超级角色编码。
const AdminRoleCode = "admin"

// AdminRole 确保超级管理员角色存在。
type AdminRole struct {
	State *State
}

// Name 返回步骤名。
func (s *AdminRole) Name() string { return "admin role" }

// Run 执行管理员角色初始化，所有逻辑都在实现 Seed 接口的类型上。
func (s *AdminRole) Run(_ context.Context, database *gorm.DB) error {
	var role model.Role
	err := database.Where("code = ?", AdminRoleCode).First(&role).Error
	switch {
	case err == nil:
		s.State.Role = &role
		s.State.RoleCreated = false
		return nil
	case errors.Is(err, gorm.ErrRecordNotFound):
		role = model.Role{
			Code:   AdminRoleCode,
			Name:   "超级管理员",
			Remark: "内置角色，拥有全部权限",
			Status: model.StatusEnabled,
		}
		if err := database.Create(&role).Error; err != nil {
			return fmt.Errorf("创建管理员角色失败: %w", err)
		}
		s.State.Role = &role
		s.State.RoleCreated = true
		return nil
	default:
		return fmt.Errorf("查询管理员角色失败: %w", err)
	}
}
