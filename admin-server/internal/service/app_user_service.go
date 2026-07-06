package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ai-xcx-admin/internal/model"
)

const AppUserIDBase uint = 1000000

var (
	ErrAppUserNotFound = errors.New("C端用户不存在")
	ErrAppUserDisabled = errors.New("C端用户已禁用")
)

type AppUserService struct {
	db *gorm.DB
}

func NewAppUserService(db *gorm.DB) *AppUserService {
	return &AppUserService{db: db}
}

type WechatLoginInput struct {
	Code      string
	Nickname  string
	Avatar    string
	Gender    string
	OpenID    string
	UnionID   string
	Mock      bool
	IP        string
	UserAgent string
}

func (s *AppUserService) WechatLogin(in WechatLoginInput) (*model.AppUser, error) {
	openID := strings.TrimSpace(in.OpenID)
	unionID := strings.TrimSpace(in.UnionID)
	provider := model.AppAuthProviderWechat
	if in.Mock {
		provider = model.AppAuthProviderMock
		if openID == "" {
			openID = mockOpenID(in.Code)
		}
	}
	if openID == "" {
		return nil, errors.New("微信登录openid不能为空")
	}

	now := time.Now()
	var user model.AppUser
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var auth model.AppUserAuth
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("provider = ? AND provider_user_id = ?", provider, openID).
			First(&auth).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		if err == nil {
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, auth.UserID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return ErrAppUserNotFound
				}
				return err
			}
			if user.Status == model.AppUserStatusDisabled {
				return ErrAppUserDisabled
			}
			updates := map[string]any{"last_login_at": &now}
			if strings.TrimSpace(in.Nickname) != "" {
				updates["nickname"] = strings.TrimSpace(in.Nickname)
			}
			if strings.TrimSpace(in.Avatar) != "" {
				updates["avatar"] = strings.TrimSpace(in.Avatar)
			}
			if strings.TrimSpace(in.Gender) != "" {
				updates["gender"] = strings.TrimSpace(in.Gender)
			}
			if err := tx.Model(&model.AppUser{}).Where("id = ?", user.ID).Updates(updates).Error; err != nil {
				return err
			}
			return tx.First(&user, user.ID).Error
		}

		user = model.AppUser{
			ID:          s.nextUserID(tx),
			OpenID:      openID,
			UnionID:     unionID,
			Nickname:    defaultNickname(in.Nickname),
			Avatar:      strings.TrimSpace(in.Avatar),
			Gender:      strings.TrimSpace(in.Gender),
			Status:      model.AppUserStatusEnabled,
			LastLoginAt: &now,
		}
		if err := tx.Create(&user).Error; err != nil {
			return err
		}

		snapshot, _ := json.Marshal(map[string]any{
			"code":      in.Code,
			"mock":      provider == model.AppAuthProviderMock,
			"openid":    openID,
			"unionid":   unionID,
			"ip":        in.IP,
			"userAgent": in.UserAgent,
		})
		auth = model.AppUserAuth{
			UserID:             user.ID,
			Provider:           provider,
			ProviderUserID:     openID,
			CredentialSnapshot: string(snapshot),
		}
		return tx.Create(&auth).Error
	})
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *AppUserService) GetActive(userID uint) (*model.AppUser, error) {
	var user model.AppUser
	err := s.db.First(&user, userID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrAppUserNotFound
	}
	if err != nil {
		return nil, err
	}
	if user.Status == model.AppUserStatusDisabled {
		return nil, ErrAppUserDisabled
	}
	return &user, nil
}

func (s *AppUserService) UpdateProfile(userID uint, nickname, avatar, gender string) (*model.AppUser, error) {
	if _, err := s.GetActive(userID); err != nil {
		return nil, err
	}
	updates := map[string]any{}
	if strings.TrimSpace(nickname) != "" {
		updates["nickname"] = strings.TrimSpace(nickname)
	}
	if strings.TrimSpace(avatar) != "" {
		updates["avatar"] = strings.TrimSpace(avatar)
	}
	if strings.TrimSpace(gender) != "" {
		updates["gender"] = strings.TrimSpace(gender)
	}
	if len(updates) > 0 {
		if err := s.db.Model(&model.AppUser{}).Where("id = ?", userID).Updates(updates).Error; err != nil {
			return nil, err
		}
	}
	return s.GetActive(userID)
}

func (s *AppUserService) BindPhone(userID uint, phone string) (*model.AppUser, error) {
	if _, err := s.GetActive(userID); err != nil {
		return nil, err
	}
	phone = normalizePhone(phone)
	if phone == "" {
		return nil, errors.New("手机号不能为空")
	}
	if err := s.db.Model(&model.AppUser{}).Where("id = ?", userID).Update("phone", phone).Error; err != nil {
		return nil, err
	}
	return s.GetActive(userID)
}

type AppUserListFilter struct {
	ID       uint
	OpenID   string
	Phone    string
	Nickname string
	Status   string
}

func (s *AppUserService) List(current, size int, filter AppUserListFilter) ([]model.AppUser, int64, error) {
	if current < 1 {
		current = 1
	}
	if size < 1 {
		size = 10
	}
	query := s.db.Model(&model.AppUser{})
	if filter.ID > 0 {
		query = query.Where("id = ?", filter.ID)
	}
	if strings.TrimSpace(filter.OpenID) != "" {
		query = query.Where("open_id LIKE ?", "%"+strings.TrimSpace(filter.OpenID)+"%")
	}
	if strings.TrimSpace(filter.Phone) != "" {
		query = query.Where("phone LIKE ?", "%"+strings.TrimSpace(filter.Phone)+"%")
	}
	if strings.TrimSpace(filter.Nickname) != "" {
		query = query.Where("nickname LIKE ?", "%"+strings.TrimSpace(filter.Nickname)+"%")
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var records []model.AppUser
	err := query.Order("id desc").Offset((current - 1) * size).Limit(size).Find(&records).Error
	return records, total, err
}

func (s *AppUserService) Get(userID uint) (*model.AppUser, error) {
	var user model.AppUser
	err := s.db.First(&user, userID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrAppUserNotFound
	}
	return &user, err
}

func (s *AppUserService) UpdateStatus(userID uint, status string) error {
	if status != model.AppUserStatusEnabled && status != model.AppUserStatusDisabled {
		return errors.New("无效状态")
	}
	res := s.db.Model(&model.AppUser{}).Where("id = ?", userID).Update("status", status)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrAppUserNotFound
	}
	return nil
}

func (s *AppUserService) nextUserID(tx *gorm.DB) uint {
	var maxID uint
	tx.Model(&model.AppUser{}).Select("COALESCE(MAX(id), 0)").Scan(&maxID)
	if maxID < AppUserIDBase {
		return AppUserIDBase
	}
	return maxID + 1
}

func mockOpenID(code string) string {
	code = strings.TrimSpace(code)
	if code == "" {
		code = "local"
	}
	return "mock_" + code
}

func defaultNickname(nickname string) string {
	nickname = strings.TrimSpace(nickname)
	if nickname != "" {
		return nickname
	}
	return "创作者"
}

func normalizePhone(phone string) string {
	phone = strings.TrimSpace(phone)
	replacer := strings.NewReplacer(" ", "", "-", "")
	return replacer.Replace(phone)
}

func AppUserName(user model.AppUser) string {
	if user.Nickname != "" {
		return user.Nickname
	}
	if user.Phone != "" {
		return user.Phone
	}
	return fmt.Sprintf("app_%d", user.ID)
}
