package service

import (
	"errors"
	"strings"
	"unicode"

	"github.com/casbin/casbin/v3"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/pkg"
)

// UserService 封装用户写操作，保证 sys_user_role 与 casbin g策略的一致性
type UserService struct {
	db       *gorm.DB
	enforcer *casbin.Enforcer
}

var (
	ErrAdminUserNotFound  = errors.New("管理用户不存在")
	ErrInvalidUserStatus  = errors.New("无效用户状态")
	ErrLastSuperAdminUser = errors.New("不能删除或禁用最后一个超级管理员")
	ErrPasswordRequired   = errors.New("密码不能为空")
	ErrPasswordWeak       = errors.New("密码强度不足")
)

func NewUserService(db *gorm.DB, enforcer *casbin.Enforcer) *UserService {
	return &UserService{db: db, enforcer: enforcer}
}

type CreateUserInput struct {
	UserName   string
	Password   string
	UserGender string
	NickName   string
	UserPhone  string
	UserEmail  string
	Status     string
	RoleCodes  []string
}

// Create 建用户 + 写 sys_user_role + 同步 casbin g策略，三步失败任一步都要整体回滚
func (s *UserService) Create(in CreateUserInput) (*model.User, error) {
	if err := ValidateAdminPassword(in.Password); err != nil {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Username:   in.UserName,
		Password:   string(hash),
		UserGender: pkg.StrPtr(in.UserGender),
		Nickname:   in.NickName,
		UserPhone:  in.UserPhone,
		UserEmail:  in.UserEmail,
		Status:     pkg.StrPtr(in.Status),
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return err
		}
		return assignRoleCodes(tx, s.enforcer, user.ID, in.RoleCodes)
	})
	if err != nil {
		return nil, err
	}
	return user, nil
}

type UpdateUserInput struct {
	ID         uint
	UserGender string
	NickName   string
	UserPhone  string
	UserEmail  string
	Status     string
	RoleCodes  []string
}

func (s *UserService) Update(in UpdateUserInput) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if in.Status == "2" {
			if err := s.ensureNotLastSuperAdminUser(tx, in.ID); err != nil {
				return err
			}
		}
		updates := map[string]any{
			"user_gender": pkg.StrPtr(in.UserGender),
			"nickname":    in.NickName,
			"user_phone":  in.UserPhone,
			"user_email":  in.UserEmail,
			"status":      pkg.StrPtr(in.Status),
		}
		if err := tx.Model(&model.User{}).Where("id = ?", in.ID).Updates(updates).Error; err != nil {
			return err
		}
		return assignRoleCodes(tx, s.enforcer, in.ID, in.RoleCodes)
	})
}

// Delete 支持批量删除，同步清理 sys_user_role 和 casbin g策略
func (s *UserService) Delete(ids []uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.ensureDeleteKeepsSuperAdmin(tx, ids); err != nil {
			return err
		}
		if err := tx.Delete(&model.User{}, ids).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id IN ?", ids).Delete(&model.UserRole{}).Error; err != nil {
			return err
		}
		for _, id := range ids {
			if _, err := s.enforcer.DeleteRolesForUser(pkg.FmtUint(id)); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *UserService) UpdateStatus(userID uint, status string) error {
	if status != "1" && status != "2" {
		return ErrInvalidUserStatus
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		if status == "2" {
			if err := s.ensureNotLastSuperAdminUser(tx, userID); err != nil {
				return err
			}
		}
		res := tx.Model(&model.User{}).Where("id = ?", userID).Update("status", pkg.StrPtr(status))
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrAdminUserNotFound
		}
		return nil
	})
}

func (s *UserService) ResetPassword(userID uint, password string) error {
	if err := ValidateAdminPassword(password); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	res := s.db.Model(&model.User{}).Where("id = ?", userID).Update("password", string(hash))
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrAdminUserNotFound
	}
	return nil
}

func ValidateAdminPassword(password string) error {
	password = strings.TrimSpace(password)
	if password == "" {
		return ErrPasswordRequired
	}
	if len(password) < 8 || len(password) > 64 {
		return ErrPasswordWeak
	}
	lower := strings.ToLower(password)
	switch lower {
	case "123456", "12345678", "admin123", "admin123456", "password", "password123":
		return ErrPasswordWeak
	}
	hasLetter := false
	hasDigit := false
	for _, r := range password {
		if unicode.IsLetter(r) {
			hasLetter = true
		}
		if unicode.IsDigit(r) {
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return ErrPasswordWeak
	}
	return nil
}

func (s *UserService) ensureDeleteKeepsSuperAdmin(tx *gorm.DB, ids []uint) error {
	if len(ids) == 0 {
		return nil
	}
	var superRole model.Role
	if err := tx.Where("role_code = ?", "R_SUPER").First(&superRole).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	var total int64
	if err := tx.Model(&model.UserRole{}).
		Joins("JOIN sys_user ON sys_user.id = sys_user_role.user_id").
		Where("sys_user_role.role_id = ? AND (sys_user.status IS NULL OR sys_user.status <> ?)", superRole.ID, "2").
		Count(&total).Error; err != nil {
		return err
	}
	var deleting int64
	if err := tx.Model(&model.UserRole{}).
		Joins("JOIN sys_user ON sys_user.id = sys_user_role.user_id").
		Where("sys_user_role.role_id = ? AND sys_user_role.user_id IN ? AND (sys_user.status IS NULL OR sys_user.status <> ?)", superRole.ID, ids, "2").
		Count(&deleting).Error; err != nil {
		return err
	}
	if total > 0 && deleting >= total {
		return ErrLastSuperAdminUser
	}
	return nil
}

func (s *UserService) ensureNotLastSuperAdminUser(tx *gorm.DB, userID uint) error {
	var superRole model.Role
	if err := tx.Where("role_code = ?", "R_SUPER").First(&superRole).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	var isSuper int64
	if err := tx.Model(&model.UserRole{}).Where("user_id = ? AND role_id = ?", userID, superRole.ID).Count(&isSuper).Error; err != nil {
		return err
	}
	if isSuper == 0 {
		return nil
	}
	var activeSuperCount int64
	if err := tx.Model(&model.UserRole{}).
		Joins("JOIN sys_user ON sys_user.id = sys_user_role.user_id").
		Where("sys_user_role.role_id = ? AND (sys_user.status IS NULL OR sys_user.status <> ?)", superRole.ID, "2").
		Count(&activeSuperCount).Error; err != nil {
		return err
	}
	if activeSuperCount <= 1 {
		return ErrLastSuperAdminUser
	}
	return nil
}

// assignRoleCodes 用 sys_role_code 名单覆盖式设置某用户的角色：先清空旧关联(表+casbin)，再写入新的
func assignRoleCodes(tx *gorm.DB, enforcer *casbin.Enforcer, userID uint, roleCodes []string) error {
	if err := tx.Where("user_id = ?", userID).Delete(&model.UserRole{}).Error; err != nil {
		return err
	}
	if _, err := enforcer.DeleteRolesForUser(pkg.FmtUint(userID)); err != nil {
		return err
	}

	if len(roleCodes) == 0 {
		return nil
	}

	var roles []model.Role
	if err := tx.Where("role_code IN ?", roleCodes).Find(&roles).Error; err != nil {
		return err
	}

	for _, role := range roles {
		if err := tx.Create(&model.UserRole{UserID: userID, RoleID: role.ID}).Error; err != nil {
			return err
		}
		if _, err := enforcer.AddGroupingPolicy(pkg.FmtUint(userID), role.RoleCode); err != nil {
			return err
		}
	}
	return nil
}
