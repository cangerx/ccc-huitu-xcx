package service

import (
	"errors"

	"github.com/casbin/casbin/v3"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
)

// RoleService 封装角色写操作：角色的增删改，以及角色-菜单/角色-按钮授权的整体替换
type RoleService struct {
	db       *gorm.DB
	enforcer *casbin.Enforcer
}

var ErrLastSuperRole = errors.New("不能删除最后一个超级管理员角色")

func NewRoleService(db *gorm.DB, enforcer *casbin.Enforcer) *RoleService {
	return &RoleService{db: db, enforcer: enforcer}
}

func (s *RoleService) Create(role *model.Role) error {
	return s.db.Create(role).Error
}

func (s *RoleService) Update(role *model.Role) error {
	return s.db.Model(&model.Role{}).Where("id = ?", role.ID).Updates(map[string]any{
		"role_name": role.RoleName,
		"role_code": role.RoleCode,
		"role_desc": role.RoleDesc,
		"status":    role.Status,
	}).Error
}

// Delete 批量删除角色，同步清理该角色的用户绑定/菜单授权/按钮授权
func (s *RoleService) Delete(ids []uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var roles []model.Role
		if err := tx.Where("id IN ?", ids).Find(&roles).Error; err != nil {
			return err
		}
		if deletesRoleCode(roles, "R_SUPER") {
			var remaining int64
			if err := tx.Model(&model.Role{}).Where("role_code = ? AND id NOT IN ?", "R_SUPER", ids).Count(&remaining).Error; err != nil {
				return err
			}
			if remaining == 0 {
				return ErrLastSuperRole
			}
		}

		if err := tx.Delete(&model.Role{}, ids).Error; err != nil {
			return err
		}
		if err := tx.Where("role_id IN ?", ids).Delete(&model.UserRole{}).Error; err != nil {
			return err
		}
		if err := tx.Where("role_id IN ?", ids).Delete(&model.RoleMenu{}).Error; err != nil {
			return err
		}
		if err := tx.Where("role_id IN ?", ids).Delete(&model.RoleButton{}).Error; err != nil {
			return err
		}

		for _, role := range roles {
			if _, err := s.enforcer.RemoveFilteredGroupingPolicy(1, role.RoleCode); err != nil {
				return err
			}
		}
		return nil
	})
}

func deletesRoleCode(roles []model.Role, roleCode string) bool {
	for _, role := range roles {
		if role.RoleCode == roleCode {
			return true
		}
	}
	return false
}

// SaveRoleMenu 整体替换某角色的菜单授权（覆盖式：先清空再写入）
func (s *RoleService) SaveRoleMenu(roleID uint, menuIDs []uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("role_id = ?", roleID).Delete(&model.RoleMenu{}).Error; err != nil {
			return err
		}
		for _, menuID := range menuIDs {
			if err := tx.Create(&model.RoleMenu{RoleID: roleID, MenuID: menuID}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

type RoleButtonInput struct {
	MenuID     uint
	ButtonCode string
}

// SaveRoleButton 整体替换某角色的按钮授权
func (s *RoleService) SaveRoleButton(roleID uint, buttons []RoleButtonInput) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("role_id = ?", roleID).Delete(&model.RoleButton{}).Error; err != nil {
			return err
		}
		for _, b := range buttons {
			if err := tx.Create(&model.RoleButton{RoleID: roleID, MenuID: b.MenuID, ButtonCode: b.ButtonCode}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
