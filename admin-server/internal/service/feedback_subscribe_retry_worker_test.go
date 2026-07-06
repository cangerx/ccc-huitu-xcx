package service

import (
	"context"
	"testing"
	"time"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/model"
)

func TestFeedbackSubscribeRetryWorkerRetriesOldFailuresOnly(t *testing.T) {
	db := engagementServiceTestDB(t)
	now := time.Now()
	if err := db.Create(&model.AppUser{ID: 1000001, OpenID: "openid-old", Status: model.AppUserStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.AppUser{ID: 1000002, OpenID: "openid-recent", Status: model.AppUserStatusEnabled}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&[]model.UserFeedback{
		{ID: 1, UserID: 1000001, Content: "old feedback", Status: model.FeedbackStatusHandled, Reply: "old reply"},
		{ID: 2, UserID: 1000002, Content: "recent feedback", Status: model.FeedbackStatusHandled, Reply: "recent reply"},
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&[]model.UserNotification{
		{
			ID:             10,
			UserID:         1000001,
			Type:           model.NotificationTypeFeedbackReply,
			Title:          "你的反馈有新回复",
			Content:        "old reply",
			SourceType:     "feedback",
			SourceID:       1,
			ExternalStatus: model.NotificationExternalStatusFailed,
			UpdatedAt:      now.Add(-time.Hour),
		},
		{
			ID:             11,
			UserID:         1000002,
			Type:           model.NotificationTypeFeedbackReply,
			Title:          "你的反馈有新回复",
			Content:        "recent reply",
			SourceType:     "feedback",
			SourceID:       2,
			ExternalStatus: model.NotificationExternalStatusFailed,
			UpdatedAt:      now.Add(-time.Minute),
		},
	}).Error; err != nil {
		t.Fatal(err)
	}
	sender := &fakeWechatSubscribeSender{}
	svc := NewEngagementServiceWithConfig(db, testSubscribeWechatConfig(), nil)
	svc.subscribeFactory = func(cfg config.WechatMiniAppConfig) wechatSubscribeSender {
		return sender
	}
	worker := &feedbackSubscribeRetryWorker{
		engagementSvc: svc,
		interval:      time.Hour,
		now:           func() time.Time { return now },
	}

	worker.retryOnce(context.Background())

	if len(sender.calls) != 1 || sender.calls[0].ToUser != "openid-old" {
		t.Fatalf("unexpected send calls: %+v", sender.calls)
	}
	var oldNotification, recentNotification model.UserNotification
	if err := db.First(&oldNotification, 10).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.First(&recentNotification, 11).Error; err != nil {
		t.Fatal(err)
	}
	if oldNotification.ExternalStatus != model.NotificationExternalStatusSent {
		t.Fatalf("old notification status = %s", oldNotification.ExternalStatus)
	}
	if recentNotification.ExternalStatus != model.NotificationExternalStatusFailed {
		t.Fatalf("recent notification status = %s", recentNotification.ExternalStatus)
	}
}
