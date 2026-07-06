package service

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
)

var ErrNotificationNotFound = errors.New("通知不存在")

type NotificationService struct {
	db *gorm.DB
}

func NewNotificationService(db *gorm.DB) *NotificationService {
	return &NotificationService{db: db}
}

type CreateNotificationInput struct {
	UserID     uint
	Type       string
	Title      string
	Content    string
	Link       string
	SourceType string
	SourceID   uint
}

type UpdateNotificationExternalStatusInput struct {
	Channel string
	Status  string
	Error   string
	SentAt  *time.Time
}

func (s *NotificationService) Create(tx *gorm.DB, in CreateNotificationInput) (*model.UserNotification, error) {
	if tx == nil {
		tx = s.db
	}
	notification := model.UserNotification{
		UserID:     in.UserID,
		Type:       strings.TrimSpace(in.Type),
		Title:      strings.TrimSpace(in.Title),
		Content:    strings.TrimSpace(in.Content),
		Link:       strings.TrimSpace(in.Link),
		SourceType: strings.TrimSpace(in.SourceType),
		SourceID:   in.SourceID,
	}
	if notification.UserID == 0 {
		return nil, errors.New("通知用户不能为空")
	}
	if notification.Type == "" {
		return nil, errors.New("通知类型不能为空")
	}
	if notification.Title == "" {
		return nil, errors.New("通知标题不能为空")
	}
	if notification.SourceType != "" && notification.SourceID > 0 {
		var existing model.UserNotification
		err := tx.Where("user_id = ? AND source_type = ? AND source_id = ?", notification.UserID, notification.SourceType, notification.SourceID).
			First(&existing).Error
		if err == nil {
			updates := map[string]any{
				"type":             notification.Type,
				"title":            notification.Title,
				"content":          notification.Content,
				"link":             notification.Link,
				"read_at":          nil,
				"external_channel": "",
				"external_status":  "",
				"external_error":   "",
				"external_sent_at": nil,
				"updated_at":       time.Now(),
			}
			if err := tx.Model(&model.UserNotification{}).Where("id = ?", existing.ID).Updates(updates).Error; err != nil {
				return nil, err
			}
			if err := tx.First(&existing, existing.ID).Error; err != nil {
				return nil, err
			}
			return &existing, nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}
	if err := tx.Create(&notification).Error; err != nil {
		return nil, err
	}
	return &notification, nil
}

func (s *NotificationService) UpdateExternalStatus(id uint, in UpdateNotificationExternalStatusInput) error {
	if id == 0 {
		return errors.New("通知ID不能为空")
	}
	status := strings.TrimSpace(in.Status)
	if status == "" {
		return errors.New("通知外部投递状态不能为空")
	}
	updates := map[string]any{
		"external_channel": strings.TrimSpace(in.Channel),
		"external_status":  status,
		"external_error":   truncateString(strings.TrimSpace(in.Error), 255),
		"external_sent_at": in.SentAt,
	}
	return s.db.Model(&model.UserNotification{}).Where("id = ?", id).Updates(updates).Error
}

func (s *NotificationService) List(userID uint, current, size int) ([]model.UserNotification, int64, error) {
	if current < 1 {
		current = 1
	}
	if size < 1 {
		size = 10
	}
	query := s.db.Model(&model.UserNotification{}).Where("user_id = ?", userID)
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var records []model.UserNotification
	err := query.Order("id desc").Offset((current - 1) * size).Limit(size).Find(&records).Error
	return records, total, err
}

func (s *NotificationService) UnreadCount(userID uint) (int64, error) {
	var total int64
	err := s.db.Model(&model.UserNotification{}).Where("user_id = ? AND read_at IS NULL", userID).Count(&total).Error
	return total, err
}

func (s *NotificationService) MarkRead(userID, id uint) error {
	now := time.Now()
	res := s.db.Model(&model.UserNotification{}).
		Where("id = ? AND user_id = ?", id, userID).
		Update("read_at", &now)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotificationNotFound
	}
	return nil
}

func (s *NotificationService) MarkAllRead(userID uint) error {
	now := time.Now()
	return s.db.Model(&model.UserNotification{}).
		Where("user_id = ? AND read_at IS NULL", userID).
		Update("read_at", &now).Error
}
