package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/model"
)

var (
	ErrInviteCodeInvalid = errors.New("邀请码无效")
	ErrInviteSelf        = errors.New("不能绑定自己的邀请码")
	ErrInviteBound       = errors.New("已绑定邀请关系")
	ErrFeedbackNotFound  = errors.New("反馈不存在")
)

const (
	defaultInviteRewardBindWindowDays   = 7
	defaultInviteRewardDailyLimit       = 20
	defaultInviteRewardDailyIPLimit     = 5
	defaultInviteRewardDailyDeviceLimit = 3
	defaultInviteRewardDailyPayerLimit  = 2
)

type EngagementService struct {
	db               *gorm.DB
	pointsSvc        *PointsService
	notificationSvc  *NotificationService
	wechatCfg        config.WechatMiniAppConfig
	settingSvc       *SettingService
	subscribeFactory func(config.WechatMiniAppConfig) wechatSubscribeSender
}

func NewEngagementService(db *gorm.DB) *EngagementService {
	return NewEngagementServiceWithConfig(db, config.WechatMiniAppConfig{}, nil)
}

func NewEngagementServiceWithConfig(db *gorm.DB, cfg config.WechatMiniAppConfig, settingSvc *SettingService) *EngagementService {
	return &EngagementService{
		db:              db,
		pointsSvc:       NewPointsService(db),
		notificationSvc: NewNotificationService(db),
		wechatCfg:       cfg,
		settingSvc:      settingSvc,
		subscribeFactory: func(cfg config.WechatMiniAppConfig) wechatSubscribeSender {
			return NewWechatSubscribeMessageClient(cfg)
		},
	}
}

type CreateFeedbackInput struct {
	UserID  uint
	Content string
	Images  string
	Contact string
}

type FeedbackSubscribeConfig struct {
	Enabled                 bool   `json:"enabled"`
	FeedbackReplyTemplateID string `json:"feedbackReplyTemplateId"`
}

type FeedbackDetail struct {
	model.UserFeedback
	ExternalChannel string     `json:"externalChannel"`
	ExternalStatus  string     `json:"externalStatus"`
	ExternalError   string     `json:"externalError"`
	ExternalSentAt  *time.Time `json:"externalSentAt"`
}

type FeedbackSubscribeRetryInput struct {
	Limit  int
	Before time.Time
}

type FeedbackSubscribeRetryResult struct {
	Scanned   int                            `json:"scanned"`
	Retried   int                            `json:"retried"`
	Sent      int                            `json:"sent"`
	Failed    int                            `json:"failed"`
	Skipped   int                            `json:"skipped"`
	StartedAt time.Time                      `json:"startedAt"`
	Records   []FeedbackSubscribeRetryRecord `json:"records"`
}

type FeedbackSubscribeRetryRecord struct {
	NotificationID uint   `json:"notificationId"`
	FeedbackID     uint   `json:"feedbackId"`
	UserID         uint   `json:"userId"`
	Status         string `json:"status"`
	Error          string `json:"error"`
}

type wechatSubscribeSender interface {
	Send(ctx context.Context, in WechatSubscribeMessageInput) error
}

type feedbackSubscribeDeliveryResult struct {
	Status string
	Error  string
}

func (s *EngagementService) CreateFeedback(in CreateFeedbackInput) (*model.UserFeedback, error) {
	feedback := model.UserFeedback{
		UserID:  in.UserID,
		Content: strings.TrimSpace(in.Content),
		Images:  in.Images,
		Contact: strings.TrimSpace(in.Contact),
		Status:  model.FeedbackStatusPending,
	}
	if feedback.Content == "" {
		return nil, errors.New("反馈内容不能为空")
	}
	if err := s.db.Create(&feedback).Error; err != nil {
		return nil, err
	}
	return &feedback, nil
}

func (s *EngagementService) FeedbackSubscribeConfig() (FeedbackSubscribeConfig, error) {
	cfg, err := s.currentMiniappConfig()
	if err != nil {
		return FeedbackSubscribeConfig{}, err
	}
	templateID := strings.TrimSpace(cfg.FeedbackReplyTemplateID)
	return FeedbackSubscribeConfig{
		Enabled:                 cfg.EnableSubscribeMessage && templateID != "",
		FeedbackReplyTemplateID: templateID,
	}, nil
}

func (s *EngagementService) ListFeedback(current, size int, status string, userID uint, ids ...uint) ([]model.UserFeedback, int64, error) {
	if current < 1 {
		current = 1
	}
	if size < 1 {
		size = 10
	}
	query := s.db.Model(&model.UserFeedback{})
	if len(ids) > 0 && ids[0] > 0 {
		query = query.Where("id = ?", ids[0])
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if userID > 0 {
		query = query.Where("user_id = ?", userID)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var records []model.UserFeedback
	err := query.Order("id desc").Offset((current - 1) * size).Limit(size).Find(&records).Error
	return records, total, err
}

func (s *EngagementService) ListFeedbackDetails(current, size int, status string, userID uint, ids ...uint) ([]FeedbackDetail, int64, error) {
	records, total, err := s.ListFeedback(current, size, status, userID, ids...)
	if err != nil {
		return nil, 0, err
	}
	details := make([]FeedbackDetail, 0, len(records))
	feedbackIDs := make([]uint, 0, len(records))
	for _, record := range records {
		details = append(details, FeedbackDetail{UserFeedback: record})
		feedbackIDs = append(feedbackIDs, record.ID)
	}
	if len(feedbackIDs) == 0 {
		return details, total, nil
	}
	var notifications []model.UserNotification
	if err := s.db.Where("source_type = ? AND source_id IN ?", "feedback", feedbackIDs).Find(&notifications).Error; err != nil {
		return nil, 0, err
	}
	notificationMap := make(map[uint]model.UserNotification, len(notifications))
	for _, notification := range notifications {
		if existing, ok := notificationMap[notification.SourceID]; ok && existing.ID > notification.ID {
			continue
		}
		notificationMap[notification.SourceID] = notification
	}
	for index := range details {
		if notification, ok := notificationMap[details[index].ID]; ok {
			details[index].ExternalChannel = notification.ExternalChannel
			details[index].ExternalStatus = notification.ExternalStatus
			details[index].ExternalError = notification.ExternalError
			details[index].ExternalSentAt = notification.ExternalSentAt
		}
	}
	return details, total, nil
}

func (s *EngagementService) HandleFeedback(id, handlerID uint, reply string) error {
	return s.HandleFeedbackWithContext(context.Background(), id, handlerID, reply)
}

func (s *EngagementService) HandleFeedbackWithContext(ctx context.Context, id, handlerID uint, reply string) error {
	now := time.Now()
	reply = strings.TrimSpace(reply)
	var feedback model.UserFeedback
	var notification *model.UserNotification
	if err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", id).First(&feedback).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrFeedbackNotFound
			}
			return err
		}
		if err := tx.Model(&model.UserFeedback{}).Where("id = ?", id).Updates(map[string]any{
			"status":     model.FeedbackStatusHandled,
			"reply":      reply,
			"handled_by": handlerID,
			"handled_at": &now,
		}).Error; err != nil {
			return err
		}
		content := reply
		if content == "" {
			content = "你的反馈已处理，可在意见与反馈页面查看处理状态。"
		}
		created, err := s.notificationSvc.Create(tx, CreateNotificationInput{
			UserID:     feedback.UserID,
			Type:       model.NotificationTypeFeedbackReply,
			Title:      "你的反馈有新回复",
			Content:    content,
			Link:       "/pages/feedback/feedback",
			SourceType: "feedback",
			SourceID:   feedback.ID,
		})
		if err != nil {
			return err
		}
		notification = created
		return nil
	}); err != nil {
		return err
	}
	_ = s.deliverFeedbackReplySubscribeMessage(ctx, feedback, notification, reply)
	return nil
}

func (s *EngagementService) RetryFeedbackSubscribeMessages(ctx context.Context, in FeedbackSubscribeRetryInput) (*FeedbackSubscribeRetryResult, error) {
	limit := in.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	before := in.Before
	if before.IsZero() {
		before = time.Now().Add(-10 * time.Minute)
	}
	cfg, err := s.currentMiniappConfig()
	if err != nil {
		return nil, err
	}
	if !cfg.EnableSubscribeMessage || strings.TrimSpace(cfg.FeedbackReplyTemplateID) == "" {
		return &FeedbackSubscribeRetryResult{
			StartedAt: time.Now(),
			Records:   []FeedbackSubscribeRetryRecord{},
		}, nil
	}
	var notifications []model.UserNotification
	err = s.db.Where("type = ? AND source_type = ? AND source_id > 0 AND updated_at <= ? AND (external_status = ? OR external_status = '' OR external_status IS NULL)",
		model.NotificationTypeFeedbackReply,
		"feedback",
		before,
		model.NotificationExternalStatusFailed,
	).Order("updated_at asc, id asc").Limit(limit).Find(&notifications).Error
	if err != nil {
		return nil, err
	}
	result := &FeedbackSubscribeRetryResult{
		Scanned:   len(notifications),
		StartedAt: time.Now(),
		Records:   make([]FeedbackSubscribeRetryRecord, 0, len(notifications)),
	}
	for _, notification := range notifications {
		if ctx.Err() != nil {
			return result, ctx.Err()
		}
		record := FeedbackSubscribeRetryRecord{
			NotificationID: notification.ID,
			FeedbackID:     notification.SourceID,
			UserID:         notification.UserID,
		}
		var feedback model.UserFeedback
		err := s.db.Where("id = ?", notification.SourceID).First(&feedback).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				delivery := s.markNotificationExternalStatus(notification.ID, model.NotificationExternalStatusSkipped, "反馈不存在", nil)
				record.Status = delivery.Status
				record.Error = delivery.Error
				result.Skipped++
				result.Records = append(result.Records, record)
				continue
			}
			return result, err
		}
		result.Retried++
		delivery := s.deliverFeedbackReplySubscribeMessage(ctx, feedback, &notification, feedback.Reply)
		record.Status = delivery.Status
		record.Error = delivery.Error
		switch delivery.Status {
		case model.NotificationExternalStatusSent:
			result.Sent++
		case model.NotificationExternalStatusSkipped:
			result.Skipped++
		case model.NotificationExternalStatusFailed:
			result.Failed++
		}
		result.Records = append(result.Records, record)
	}
	return result, nil
}

func (s *EngagementService) deliverFeedbackReplySubscribeMessage(ctx context.Context, feedback model.UserFeedback, notification *model.UserNotification, reply string) feedbackSubscribeDeliveryResult {
	if notification == nil || notification.ID == 0 {
		return feedbackSubscribeDeliveryResult{Status: model.NotificationExternalStatusSkipped, Error: "通知不存在"}
	}
	cfg, err := s.currentMiniappConfig()
	if err != nil {
		return s.markNotificationExternalStatus(notification.ID, model.NotificationExternalStatusFailed, "读取小程序配置失败: "+err.Error(), nil)
	}
	if !cfg.EnableSubscribeMessage {
		return s.markNotificationExternalStatus(notification.ID, model.NotificationExternalStatusSkipped, "订阅消息未开启", nil)
	}
	if strings.TrimSpace(cfg.FeedbackReplyTemplateID) == "" {
		return s.markNotificationExternalStatus(notification.ID, model.NotificationExternalStatusSkipped, "缺少反馈回复模板ID", nil)
	}
	var user model.AppUser
	if err := s.db.Where("id = ?", feedback.UserID).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return s.markNotificationExternalStatus(notification.ID, model.NotificationExternalStatusSkipped, "用户不存在", nil)
		}
		return s.markNotificationExternalStatus(notification.ID, model.NotificationExternalStatusFailed, "读取用户openid失败: "+err.Error(), nil)
	}
	if strings.TrimSpace(user.OpenID) == "" {
		return s.markNotificationExternalStatus(notification.ID, model.NotificationExternalStatusSkipped, "用户缺少openid", nil)
	}
	sender := s.subscribeFactory
	if sender == nil {
		sender = func(cfg config.WechatMiniAppConfig) wechatSubscribeSender {
			return NewWechatSubscribeMessageClient(cfg)
		}
	}
	err = sender(cfg).Send(ctx, WechatSubscribeMessageInput{
		ToUser: strings.TrimSpace(user.OpenID),
		Page:   "/pages/feedback/feedback",
		Data:   feedbackReplySubscribeData(feedback, reply),
	})
	if err != nil {
		if isWechatSubscribeUserNotAuthorizedError(err) {
			return s.markNotificationExternalStatus(notification.ID, model.NotificationExternalStatusSkipped, "用户未授权订阅或已拒收: "+err.Error(), nil)
		}
		return s.markNotificationExternalStatus(notification.ID, model.NotificationExternalStatusFailed, err.Error(), nil)
	}
	sentAt := time.Now()
	return s.markNotificationExternalStatus(notification.ID, model.NotificationExternalStatusSent, "", &sentAt)
}

func (s *EngagementService) markNotificationExternalStatus(notificationID uint, status, errMsg string, sentAt *time.Time) feedbackSubscribeDeliveryResult {
	_ = s.notificationSvc.UpdateExternalStatus(notificationID, UpdateNotificationExternalStatusInput{
		Channel: model.NotificationExternalChannelWechatSubscribe,
		Status:  status,
		Error:   errMsg,
		SentAt:  sentAt,
	})
	return feedbackSubscribeDeliveryResult{Status: status, Error: errMsg}
}

func isWechatSubscribeUserNotAuthorizedError(err error) bool {
	return err != nil && strings.Contains(err.Error(), "errcode=43101")
}

func (s *EngagementService) currentMiniappConfig() (config.WechatMiniAppConfig, error) {
	cfg := s.wechatCfg
	if s.settingSvc == nil {
		return cfg, nil
	}
	var payload miniappRuntimeSetting
	found, err := s.settingSvc.Get(SettingGroupMiniapp, &payload)
	if err != nil || !found {
		return cfg, err
	}
	if strings.TrimSpace(payload.AppID) != "" {
		cfg.AppID = strings.TrimSpace(payload.AppID)
	}
	if strings.TrimSpace(payload.AppSecret) != "" {
		cfg.Secret = strings.TrimSpace(payload.AppSecret)
	}
	if strings.TrimSpace(payload.Code2SessionURL) != "" {
		cfg.Code2SessionURL = strings.TrimSpace(payload.Code2SessionURL)
	}
	cfg.AllowMockLogin = payload.AllowMockLogin
	cfg.HTTPTimeoutSeconds = payload.HTTPTimeoutSeconds
	cfg.Code2SessionMaxRetries = payload.Code2SessionMaxRetries
	cfg.EnableSubscribeMessage = payload.EnableSubscribeMessage
	cfg.FeedbackReplyTemplateID = strings.TrimSpace(payload.FeedbackReplyTemplateID)
	return cfg, nil
}

func feedbackReplySubscribeData(feedback model.UserFeedback, reply string) map[string]WechatSubscribeMessageDataValue {
	content := strings.TrimSpace(feedback.Content)
	if content == "" {
		content = "用户反馈"
	}
	reply = strings.TrimSpace(reply)
	if reply == "" {
		reply = "你的反馈已处理"
	}
	return map[string]WechatSubscribeMessageDataValue{
		"thing1": {Value: truncateWechatSubscribeValue(content, 20)},
		"thing2": {Value: truncateWechatSubscribeValue(reply, 20)},
		"time3":  {Value: time.Now().Format("2006-01-02 15:04")},
	}
}

func truncateWechatSubscribeValue(value string, maxRunes int) string {
	value = strings.TrimSpace(strings.ReplaceAll(value, "\n", " "))
	if maxRunes <= 0 {
		return value
	}
	runes := []rune(value)
	if len(runes) <= maxRunes {
		return value
	}
	return string(runes[:maxRunes])
}

type miniappRuntimeSetting struct {
	AppID                   string `json:"appId"`
	AppSecret               string `json:"appSecret,omitempty"`
	Code2SessionURL         string `json:"code2SessionUrl"`
	AllowMockLogin          bool   `json:"allowMockLogin"`
	HTTPTimeoutSeconds      int    `json:"httpTimeoutSeconds"`
	Code2SessionMaxRetries  int    `json:"code2SessionMaxRetries"`
	EnableSubscribeMessage  bool   `json:"enableSubscribeMessage"`
	FeedbackReplyTemplateID string `json:"feedbackReplyTemplateId"`
}

func (s *EngagementService) InviteCode(userID uint) string {
	return fmt.Sprintf("AI%06d", userID)
}

func (s *EngagementService) UserIDFromInviteCode(code string) (uint, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if !strings.HasPrefix(code, "AI") {
		return 0, ErrInviteCodeInvalid
	}
	raw := strings.TrimPrefix(code, "AI")
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		return 0, ErrInviteCodeInvalid
	}
	var count int64
	if err := s.db.Model(&model.AppUser{}).Where("id = ? AND status = ?", id, model.AppUserStatusEnabled).Count(&count).Error; err != nil {
		return 0, err
	}
	if count == 0 {
		return 0, ErrInviteCodeInvalid
	}
	return uint(id), nil
}

func (s *EngagementService) BindInvite(inviteeID uint, code string) (*model.InviteRelation, error) {
	return s.BindInviteWithIP(inviteeID, code, "")
}

func (s *EngagementService) BindInviteWithIP(inviteeID uint, code, bindIP string) (*model.InviteRelation, error) {
	return s.BindInviteWithRisk(inviteeID, code, bindIP, "")
}

func (s *EngagementService) BindInviteWithRisk(inviteeID uint, code, bindIP, deviceFingerprint string) (*model.InviteRelation, error) {
	inviterID, err := s.UserIDFromInviteCode(code)
	if err != nil {
		return nil, err
	}
	if inviterID == inviteeID {
		return nil, ErrInviteSelf
	}
	bindIP = normalizeInviteIP(bindIP)
	deviceFingerprint = normalizeInviteDeviceFingerprint(deviceFingerprint)

	var relation model.InviteRelation
	err = s.db.Transaction(func(tx *gorm.DB) error {
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("invitee_id = ?", inviteeID).First(&relation).Error
		if err == nil {
			return ErrInviteBound
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		relation = model.InviteRelation{
			InviterID:         inviterID,
			InviteeID:         inviteeID,
			InviteCode:        s.InviteCode(inviterID),
			BindIP:            bindIP,
			DeviceFingerprint: deviceFingerprint,
			RewardStatus:      model.InviteRewardPending,
		}
		if err := tx.Create(&relation).Error; err != nil {
			return err
		}

		rule, err := s.enabledRewardRule(tx)
		if err != nil {
			return err
		}
		if rule != nil && rule.RewardPoints > 0 {
			blockReason, err := s.inviteRewardBlockReason(tx, inviterID, inviteeID, bindIP, deviceFingerprint, *rule, time.Now())
			if err != nil {
				return err
			}
			if blockReason != "" {
				relation.RewardStatus = model.InviteRewardBlocked
				relation.RewardBlockReason = blockReason
				if err := tx.Model(&model.InviteRelation{}).Where("id = ?", relation.ID).Updates(map[string]any{
					"reward_status":       relation.RewardStatus,
					"reward_block_reason": relation.RewardBlockReason,
				}).Error; err != nil {
					return err
				}
				return nil
			}
			if _, err := s.pointsSvc.Credit(tx, inviterID, rule.RewardPoints, PointsBizInvite, strconv.FormatUint(uint64(relation.ID), 10), "邀请新用户奖励"); err != nil {
				return err
			}
			relation.RewardStatus = model.InviteRewardGranted
			if err := tx.Model(&model.InviteRelation{}).Where("id = ?", relation.ID).Update("reward_status", relation.RewardStatus).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &relation, nil
}

func (s *EngagementService) inviteRewardBlockReason(tx *gorm.DB, inviterID, inviteeID uint, bindIP, deviceFingerprint string, rule model.InviteRewardRule, now time.Time) (string, error) {
	var users []model.AppUser
	if err := tx.Where("id IN ?", []uint{inviterID, inviteeID}).Find(&users).Error; err != nil {
		return "", err
	}
	userMap := make(map[uint]model.AppUser, len(users))
	for _, user := range users {
		userMap[user.ID] = user
	}
	inviter, inviterOK := userMap[inviterID]
	invitee, inviteeOK := userMap[inviteeID]
	if !inviterOK || !inviteeOK {
		return "用户不存在", nil
	}
	if inviteUserBlocked(rule.BlockedUserIDs, inviterID) {
		return "邀请人命中用户黑名单", nil
	}
	if inviteUserBlocked(rule.BlockedUserIDs, inviteeID) {
		return "被邀请人命中用户黑名单", nil
	}
	if invitePhoneBlocked(rule.BlockedPhones, inviter.Phone) {
		return "邀请人手机号命中黑名单", nil
	}
	if invitePhoneBlocked(rule.BlockedPhones, invitee.Phone) {
		return "被邀请人手机号命中黑名单", nil
	}

	bindWindowDays := normalizedInviteBindWindowDays(rule.BindWindowDays)
	if invitee.CreatedAt.Before(now.AddDate(0, 0, -bindWindowDays)) {
		return fmt.Sprintf("被邀请人注册超过%d天", bindWindowDays), nil
	}
	if rule.BlockSamePhone {
		inviterPhone := strings.TrimSpace(inviter.Phone)
		inviteePhone := strings.TrimSpace(invitee.Phone)
		if inviterPhone != "" && inviteePhone != "" && inviterPhone == inviteePhone {
			return "邀请人与被邀请人手机号相同", nil
		}
	}
	inviterPayerAccounts, err := s.userPaidPayerAccounts(tx, inviterID)
	if err != nil {
		return "", err
	}
	inviteePayerAccounts, err := s.userPaidPayerAccounts(tx, inviteeID)
	if err != nil {
		return "", err
	}
	if blocked := invitePayerAccountBlocked(rule.BlockedPayerAccounts, inviterPayerAccounts); blocked != "" {
		return "邀请人支付账号命中黑名单", nil
	}
	if blocked := invitePayerAccountBlocked(rule.BlockedPayerAccounts, inviteePayerAccounts); blocked != "" {
		return "被邀请人支付账号命中黑名单", nil
	}
	if rule.BlockSamePayerAccount {
		if same := firstSharedPayerAccount(inviterPayerAccounts, inviteePayerAccounts); same != "" {
			return "邀请人与被邀请人支付账号相同", nil
		}
	}
	payerDailyLimit := normalizedInviteDailyPayerLimit(rule.DailyPayerAccountLimit)
	if payerDailyLimit > 0 {
		for _, account := range inviteePayerAccounts {
			todayPayerGranted, err := s.countTodayGrantedByPayerAccount(tx, account, now)
			if err != nil {
				return "", err
			}
			if todayPayerGranted >= int64(payerDailyLimit) {
				return "支付账号当日奖励已达上限", nil
			}
		}
	}
	if rule.RequireInviterPaidVIPOrder {
		hasPaid, err := s.hasPaidVIPOrder(tx, inviterID)
		if err != nil {
			return "", err
		}
		if !hasPaid {
			return "邀请人无已支付会员订单", nil
		}
	}
	if bindIP != "" {
		if inviteIPBlocked(rule.BlockedIPs, bindIP) {
			return "绑定IP命中黑名单", nil
		}
		ipDailyLimit := normalizedInviteDailyIPLimit(rule.DailyIPRewardLimit)
		var todayIPGranted int64
		beginOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		if err := tx.Model(&model.InviteRelation{}).
			Where("bind_ip = ? AND reward_status = ? AND created_at >= ?", bindIP, model.InviteRewardGranted, beginOfDay).
			Count(&todayIPGranted).Error; err != nil {
			return "", err
		}
		if todayIPGranted >= int64(ipDailyLimit) {
			return "绑定IP当日奖励已达上限", nil
		}
	}
	if deviceFingerprint != "" {
		if inviteDeviceBlocked(rule.BlockedDeviceFingerprints, deviceFingerprint) {
			return "设备指纹命中黑名单", nil
		}
		deviceDailyLimit := normalizedInviteDailyDeviceLimit(rule.DailyDeviceRewardLimit)
		var todayDeviceGranted int64
		beginOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		if err := tx.Model(&model.InviteRelation{}).
			Where("device_fingerprint = ? AND reward_status = ? AND created_at >= ?", deviceFingerprint, model.InviteRewardGranted, beginOfDay).
			Count(&todayDeviceGranted).Error; err != nil {
			return "", err
		}
		if todayDeviceGranted >= int64(deviceDailyLimit) {
			return "设备当日奖励已达上限", nil
		}
	}

	dailyLimit := normalizedInviteDailyLimit(rule.DailyRewardLimit)
	beginOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	var todayGranted int64
	if err := tx.Model(&model.InviteRelation{}).
		Where("inviter_id = ? AND reward_status = ? AND created_at >= ?", inviterID, model.InviteRewardGranted, beginOfDay).
		Count(&todayGranted).Error; err != nil {
		return "", err
	}
	if todayGranted >= int64(dailyLimit) {
		return "邀请人当日奖励已达上限", nil
	}

	return "", nil
}

type InviteSummary struct {
	InviteCode   string `json:"inviteCode"`
	InviteCount  int64  `json:"inviteCount"`
	RewardPoints int64  `json:"rewardPoints"`
	Bound        bool   `json:"bound"`
}

func (s *EngagementService) InviteSummary(userID uint) (*InviteSummary, error) {
	var inviteCount int64
	if err := s.db.Model(&model.InviteRelation{}).Where("inviter_id = ?", userID).Count(&inviteCount).Error; err != nil {
		return nil, err
	}
	rule, err := s.enabledRewardRule(s.db)
	if err != nil {
		return nil, err
	}
	rewardPoints := int64(0)
	if rule != nil {
		rewardPoints = rule.RewardPoints
	}
	var boundCount int64
	if err := s.db.Model(&model.InviteRelation{}).Where("invitee_id = ?", userID).Count(&boundCount).Error; err != nil {
		return nil, err
	}
	return &InviteSummary{
		InviteCode:   s.InviteCode(userID),
		InviteCount:  inviteCount,
		RewardPoints: rewardPoints,
		Bound:        boundCount > 0,
	}, nil
}

func (s *EngagementService) ListInvites(current, size int) ([]model.InviteRelation, int64, error) {
	if current < 1 {
		current = 1
	}
	if size < 1 {
		size = 10
	}
	query := s.db.Model(&model.InviteRelation{})
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var records []model.InviteRelation
	err := query.Order("id desc").Offset((current - 1) * size).Limit(size).Find(&records).Error
	return records, total, err
}

func (s *EngagementService) ExportInvites(limit int) ([]model.InviteRelation, error) {
	if limit < 1 {
		limit = 1000
	}
	var records []model.InviteRelation
	err := s.db.Order("id desc").Limit(limit).Find(&records).Error
	return records, err
}

func (s *EngagementService) ListRewardRules() ([]model.InviteRewardRule, error) {
	var rules []model.InviteRewardRule
	err := s.db.Order("id asc").Find(&rules).Error
	return rules, err
}

type UpdateInviteRewardRuleInput struct {
	RewardPoints               int64
	BindWindowDays             int
	DailyRewardLimit           int
	DailyIPRewardLimit         int
	DailyDeviceRewardLimit     int
	DailyPayerAccountLimit     int
	BlockedIPs                 string
	BlockedUserIDs             string
	BlockedPhones              string
	BlockedDeviceFingerprints  string
	BlockedPayerAccounts       string
	BlockSamePhone             bool
	BlockSamePayerAccount      bool
	RequireInviterPaidVIPOrder bool
	Enabled                    bool
}

func (s *EngagementService) UpdateRewardRule(id uint, in UpdateInviteRewardRuleInput) error {
	return s.db.Model(&model.InviteRewardRule{}).Where("id = ?", id).Updates(map[string]any{
		"reward_points":                  in.RewardPoints,
		"bind_window_days":               normalizedInviteBindWindowDays(in.BindWindowDays),
		"daily_reward_limit":             normalizedInviteDailyLimit(in.DailyRewardLimit),
		"daily_ip_reward_limit":          normalizedInviteDailyIPLimit(in.DailyIPRewardLimit),
		"daily_device_reward_limit":      normalizedInviteDailyDeviceLimit(in.DailyDeviceRewardLimit),
		"daily_payer_account_limit":      normalizedInviteDailyPayerLimit(in.DailyPayerAccountLimit),
		"blocked_ips":                    normalizeInviteIPList(in.BlockedIPs),
		"blocked_user_ids":               normalizeInviteUserIDList(in.BlockedUserIDs),
		"blocked_phones":                 normalizeInvitePhoneList(in.BlockedPhones),
		"blocked_device_fingerprints":    normalizeInviteDeviceList(in.BlockedDeviceFingerprints),
		"blocked_payer_accounts":         normalizeInvitePayerAccountList(in.BlockedPayerAccounts),
		"block_same_phone":               in.BlockSamePhone,
		"block_same_payer_account":       in.BlockSamePayerAccount,
		"require_inviter_paid_vip_order": in.RequireInviterPaidVIPOrder,
		"enabled":                        in.Enabled,
	}).Error
}

func (s *EngagementService) SeedDefaultRewardRule() error {
	rule := model.InviteRewardRule{
		Name:                       "默认邀请奖励",
		RewardPoints:               30,
		BindWindowDays:             defaultInviteRewardBindWindowDays,
		DailyRewardLimit:           defaultInviteRewardDailyLimit,
		DailyIPRewardLimit:         defaultInviteRewardDailyIPLimit,
		DailyDeviceRewardLimit:     defaultInviteRewardDailyDeviceLimit,
		DailyPayerAccountLimit:     defaultInviteRewardDailyPayerLimit,
		BlockSamePhone:             true,
		BlockSamePayerAccount:      true,
		RequireInviterPaidVIPOrder: false,
		Enabled:                    true,
	}
	if err := s.db.Clauses(clause.OnConflict{DoNothing: true}).Create(&rule).Error; err != nil {
		return err
	}
	return s.db.Model(&model.InviteRewardRule{}).Where("name = ?", rule.Name).Updates(map[string]any{
		"bind_window_days":          gorm.Expr("CASE WHEN bind_window_days <= 0 THEN ? ELSE bind_window_days END", defaultInviteRewardBindWindowDays),
		"daily_reward_limit":        gorm.Expr("CASE WHEN daily_reward_limit <= 0 THEN ? ELSE daily_reward_limit END", defaultInviteRewardDailyLimit),
		"daily_ip_reward_limit":     gorm.Expr("CASE WHEN daily_ip_reward_limit <= 0 THEN ? ELSE daily_ip_reward_limit END", defaultInviteRewardDailyIPLimit),
		"daily_device_reward_limit": gorm.Expr("CASE WHEN daily_device_reward_limit <= 0 THEN ? ELSE daily_device_reward_limit END", defaultInviteRewardDailyDeviceLimit),
		"daily_payer_account_limit": gorm.Expr("CASE WHEN daily_payer_account_limit <= 0 THEN ? ELSE daily_payer_account_limit END", defaultInviteRewardDailyPayerLimit),
	}).Error
}

func (s *EngagementService) enabledRewardRule(tx *gorm.DB) (*model.InviteRewardRule, error) {
	var rule model.InviteRewardRule
	err := tx.Where("enabled = ?", true).Order("id asc").First(&rule).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rule.BindWindowDays = normalizedInviteBindWindowDays(rule.BindWindowDays)
	rule.DailyRewardLimit = normalizedInviteDailyLimit(rule.DailyRewardLimit)
	rule.DailyIPRewardLimit = normalizedInviteDailyIPLimit(rule.DailyIPRewardLimit)
	rule.DailyDeviceRewardLimit = normalizedInviteDailyDeviceLimit(rule.DailyDeviceRewardLimit)
	rule.DailyPayerAccountLimit = normalizedInviteDailyPayerLimit(rule.DailyPayerAccountLimit)
	rule.BlockedIPs = normalizeInviteIPList(rule.BlockedIPs)
	rule.BlockedUserIDs = normalizeInviteUserIDList(rule.BlockedUserIDs)
	rule.BlockedPhones = normalizeInvitePhoneList(rule.BlockedPhones)
	rule.BlockedDeviceFingerprints = normalizeInviteDeviceList(rule.BlockedDeviceFingerprints)
	rule.BlockedPayerAccounts = normalizeInvitePayerAccountList(rule.BlockedPayerAccounts)
	return &rule, nil
}

func (s *EngagementService) hasPaidVIPOrder(tx *gorm.DB, userID uint) (bool, error) {
	var count int64
	if err := tx.Model(&model.VIPOrder{}).
		Where("user_id = ? AND status = ?", userID, model.VIPOrderStatusPaid).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *EngagementService) userPaidPayerAccounts(tx *gorm.DB, userID uint) ([]string, error) {
	var rows []string
	if err := tx.Model(&model.VIPOrder{}).
		Where("user_id = ? AND status = ? AND payer_account <> ''", userID, model.VIPOrderStatusPaid).
		Pluck("payer_account", &rows).Error; err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(rows))
	accounts := make([]string, 0, len(rows))
	for _, row := range rows {
		account := normalizeInvitePayerAccount(row)
		if account == "" {
			continue
		}
		if _, ok := seen[account]; ok {
			continue
		}
		seen[account] = struct{}{}
		accounts = append(accounts, account)
	}
	return accounts, nil
}

func (s *EngagementService) countTodayGrantedByPayerAccount(tx *gorm.DB, payerAccount string, now time.Time) (int64, error) {
	payerAccount = normalizeInvitePayerAccount(payerAccount)
	if payerAccount == "" {
		return 0, nil
	}
	beginOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	var count int64
	err := tx.Model(&model.InviteRelation{}).
		Joins("JOIN vip_order ON vip_order.user_id = invite_relation.invitee_id").
		Where("invite_relation.reward_status = ? AND invite_relation.created_at >= ?", model.InviteRewardGranted, beginOfDay).
		Where("vip_order.status = ? AND vip_order.payer_account = ?", model.VIPOrderStatusPaid, payerAccount).
		Count(&count).Error
	return count, err
}

func normalizedInviteBindWindowDays(days int) int {
	if days <= 0 {
		return defaultInviteRewardBindWindowDays
	}
	return days
}

func normalizedInviteDailyLimit(limit int) int {
	if limit <= 0 {
		return defaultInviteRewardDailyLimit
	}
	return limit
}

func normalizedInviteDailyIPLimit(limit int) int {
	if limit <= 0 {
		return defaultInviteRewardDailyIPLimit
	}
	return limit
}

func normalizedInviteDailyDeviceLimit(limit int) int {
	if limit <= 0 {
		return defaultInviteRewardDailyDeviceLimit
	}
	return limit
}

func normalizedInviteDailyPayerLimit(limit int) int {
	if limit <= 0 {
		return defaultInviteRewardDailyPayerLimit
	}
	return limit
}

func normalizeInviteIP(ip string) string {
	return strings.ToLower(strings.TrimSpace(ip))
}

func normalizeInviteIPList(value string) string {
	parts := strings.FieldsFunc(value, func(r rune) bool {
		return r == ',' || r == '\n' || r == '\r' || r == '\t' || r == ' ' || r == ';'
	})
	seen := make(map[string]struct{}, len(parts))
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		ip := normalizeInviteIP(part)
		if ip == "" {
			continue
		}
		if _, ok := seen[ip]; ok {
			continue
		}
		seen[ip] = struct{}{}
		out = append(out, ip)
	}
	return strings.Join(out, "\n")
}

func inviteIPBlocked(blockedIPs, bindIP string) bool {
	bindIP = normalizeInviteIP(bindIP)
	if bindIP == "" {
		return false
	}
	for _, blocked := range strings.Split(normalizeInviteIPList(blockedIPs), "\n") {
		if blocked == bindIP {
			return true
		}
	}
	return false
}

func normalizeInviteUserIDList(value string) string {
	parts := strings.FieldsFunc(value, inviteListSeparator)
	seen := make(map[uint64]struct{}, len(parts))
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		id, err := strconv.ParseUint(strings.TrimSpace(part), 10, 64)
		if err != nil || id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, strconv.FormatUint(id, 10))
	}
	return strings.Join(out, "\n")
}

func inviteUserBlocked(blockedUserIDs string, userID uint) bool {
	if userID == 0 {
		return false
	}
	target := strconv.FormatUint(uint64(userID), 10)
	for _, blocked := range strings.Split(normalizeInviteUserIDList(blockedUserIDs), "\n") {
		if blocked == target {
			return true
		}
	}
	return false
}

func normalizeInvitePhoneList(value string) string {
	parts := strings.FieldsFunc(value, inviteListSeparator)
	seen := make(map[string]struct{}, len(parts))
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		phone := normalizeInvitePhone(part)
		if phone == "" {
			continue
		}
		if _, ok := seen[phone]; ok {
			continue
		}
		seen[phone] = struct{}{}
		out = append(out, phone)
	}
	return strings.Join(out, "\n")
}

func invitePhoneBlocked(blockedPhones, phone string) bool {
	phone = normalizeInvitePhone(phone)
	if phone == "" {
		return false
	}
	for _, blocked := range strings.Split(normalizeInvitePhoneList(blockedPhones), "\n") {
		if blocked == phone {
			return true
		}
	}
	return false
}

func normalizeInvitePhone(phone string) string {
	replacer := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "")
	return replacer.Replace(strings.TrimSpace(phone))
}

func normalizeInviteDeviceFingerprint(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, " ", "")
	value = strings.ReplaceAll(value, "\t", "")
	value = strings.ReplaceAll(value, "\r", "")
	value = strings.ReplaceAll(value, "\n", "")
	if len(value) > 128 {
		return value[:128]
	}
	return value
}

func normalizeInviteDeviceList(value string) string {
	parts := strings.FieldsFunc(value, inviteListSeparator)
	seen := make(map[string]struct{}, len(parts))
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		device := normalizeInviteDeviceFingerprint(part)
		if device == "" {
			continue
		}
		if _, ok := seen[device]; ok {
			continue
		}
		seen[device] = struct{}{}
		out = append(out, device)
	}
	return strings.Join(out, "\n")
}

func inviteDeviceBlocked(blockedDevices, deviceFingerprint string) bool {
	deviceFingerprint = normalizeInviteDeviceFingerprint(deviceFingerprint)
	if deviceFingerprint == "" {
		return false
	}
	for _, blocked := range strings.Split(normalizeInviteDeviceList(blockedDevices), "\n") {
		if blocked == deviceFingerprint {
			return true
		}
	}
	return false
}

func normalizeInvitePayerAccount(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, " ", "")
	value = strings.ReplaceAll(value, "\t", "")
	value = strings.ReplaceAll(value, "\r", "")
	value = strings.ReplaceAll(value, "\n", "")
	if len(value) > 128 {
		return value[:128]
	}
	return value
}

func normalizeInvitePayerAccountList(value string) string {
	parts := strings.FieldsFunc(value, inviteListSeparator)
	seen := make(map[string]struct{}, len(parts))
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		account := normalizeInvitePayerAccount(part)
		if account == "" {
			continue
		}
		if _, ok := seen[account]; ok {
			continue
		}
		seen[account] = struct{}{}
		out = append(out, account)
	}
	return strings.Join(out, "\n")
}

func invitePayerAccountBlocked(blockedPayerAccounts string, payerAccounts []string) string {
	blockedSet := map[string]struct{}{}
	for _, blocked := range strings.Split(normalizeInvitePayerAccountList(blockedPayerAccounts), "\n") {
		if blocked != "" {
			blockedSet[blocked] = struct{}{}
		}
	}
	for _, account := range payerAccounts {
		account = normalizeInvitePayerAccount(account)
		if account == "" {
			continue
		}
		if _, ok := blockedSet[account]; ok {
			return account
		}
	}
	return ""
}

func firstSharedPayerAccount(left, right []string) string {
	seen := map[string]struct{}{}
	for _, account := range left {
		account = normalizeInvitePayerAccount(account)
		if account != "" {
			seen[account] = struct{}{}
		}
	}
	for _, account := range right {
		account = normalizeInvitePayerAccount(account)
		if account == "" {
			continue
		}
		if _, ok := seen[account]; ok {
			return account
		}
	}
	return ""
}

func inviteListSeparator(r rune) bool {
	return r == ',' || r == '\n' || r == '\r' || r == '\t' || r == ' ' || r == ';'
}
