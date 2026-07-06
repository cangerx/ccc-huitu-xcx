package handler

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/model"
)

func TestEngagementExportAdminInvitesWritesCSV(t *testing.T) {
	db := engagementHandlerTestDB(t)
	if err := db.Create(&model.InviteRelation{
		InviterID:         1001,
		InviteeID:         2001,
		InviteCode:        "AI001001",
		BindIP:            "203.0.113.9",
		DeviceFingerprint: "device-export",
		RewardStatus:      model.InviteRewardBlocked,
		RewardBlockReason: "邀请人与被邀请人手机号相同",
	}).Error; err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.POST("/admin/invites/export", NewEngagementHandler(db).ExportAdminInvites)
	req := httptest.NewRequest(http.MethodPost, "/admin/invites/export", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d", resp.Code)
	}
	if got := resp.Header().Get("Content-Type"); !strings.Contains(got, "text/csv") {
		t.Fatalf("content type = %s", got)
	}
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(resp.Body.String(), "\uFEFF"))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0][4] != "绑定IP" || rows[0][5] != "设备指纹" || rows[0][7] != "拦截原因" ||
		rows[1][1] != "1001" || rows[1][3] != "AI001001" || rows[1][4] != "203.0.113.9" ||
		rows[1][5] != "device-export" || rows[1][6] != model.InviteRewardBlocked || rows[1][7] != "邀请人与被邀请人手机号相同" {
		t.Fatalf("unexpected csv rows: %#v", rows)
	}
}

func TestEngagementBindInviteStoresClientIPAndDeviceFingerprint(t *testing.T) {
	db := engagementHandlerTestDB(t)
	now := time.Now()
	if err := db.Create(&model.AppUser{ID: 1000001, OpenID: "openid-inviter", Phone: "13800000001", Status: model.AppUserStatusEnabled, CreatedAt: now}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.AppUser{ID: 1000002, OpenID: "openid-invitee", Phone: "13800000002", Status: model.AppUserStatusEnabled, CreatedAt: now}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.InviteRewardRule{Name: "默认邀请奖励", RewardPoints: 0, Enabled: true}).Error; err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.POST("/api/v1/invite/bind", func(c *gin.Context) {
		c.Set(middlewareUserIDKey, uint(1000002))
		NewEngagementHandler(db).BindInvite(c)
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/invite/bind", strings.NewReader(`{"inviteCode":"AI1000001","deviceFingerprint":" Device-X "}`))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "203.0.113.9:1234"
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d", resp.Code)
	}
	var out struct {
		Code string `json:"code"`
		Data struct {
			BindIP            string `json:"bindIp"`
			DeviceFingerprint string `json:"deviceFingerprint"`
		} `json:"data"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Code != model.CodeSuccess || out.Data.BindIP != "203.0.113.9" || out.Data.DeviceFingerprint != "device-x" {
		t.Fatalf("unexpected response: %s", resp.Body.String())
	}
}

func TestEngagementGetMyFeedbackListOnlyReturnsCurrentUserReplies(t *testing.T) {
	db := engagementHandlerTestDB(t)
	handledAt := time.Now()
	if err := db.Create(&[]model.UserFeedback{
		{
			UserID:    1001,
			Content:   "my handled feedback",
			Status:    model.FeedbackStatusHandled,
			Reply:     "客服已处理",
			HandledBy: 9,
			HandledAt: &handledAt,
		},
		{
			UserID:  1002,
			Content: "other feedback",
			Status:  model.FeedbackStatusHandled,
			Reply:   "other reply",
		},
		{
			UserID:  1001,
			Content: "my pending feedback",
			Status:  model.FeedbackStatusPending,
		},
	}).Error; err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.GET("/api/v1/feedback", func(c *gin.Context) {
		c.Set(middlewareUserIDKey, uint(1001))
		NewEngagementHandler(db).GetMyFeedbackList(c)
	})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/feedback?current=1&size=10", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d", resp.Code)
	}
	var out struct {
		Code string `json:"code"`
		Data struct {
			Total   int64 `json:"total"`
			Records []struct {
				UserID    uint   `json:"userId"`
				Content   string `json:"content"`
				Status    string `json:"status"`
				Reply     string `json:"reply"`
				HandledAt string `json:"handledAt"`
			} `json:"records"`
		} `json:"data"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Code != model.CodeSuccess || out.Data.Total != 2 || len(out.Data.Records) != 2 {
		t.Fatalf("unexpected response: %s", resp.Body.String())
	}
	for _, record := range out.Data.Records {
		if record.UserID != 1001 || strings.Contains(record.Content, "other") || strings.Contains(record.Reply, "other") {
			t.Fatalf("returned feedback outside current user scope: %#v", out.Data.Records)
		}
	}
	var handled *struct {
		UserID    uint   `json:"userId"`
		Content   string `json:"content"`
		Status    string `json:"status"`
		Reply     string `json:"reply"`
		HandledAt string `json:"handledAt"`
	}
	for index := range out.Data.Records {
		if out.Data.Records[index].Status == model.FeedbackStatusHandled {
			handled = &out.Data.Records[index]
			break
		}
	}
	if handled == nil || handled.Reply != "客服已处理" || handled.HandledAt == "" {
		t.Fatalf("expected handled feedback reply and handledAt, got %#v", out.Data.Records)
	}
}

func TestEngagementHandleFeedbackCreatesUnreadNotification(t *testing.T) {
	db := engagementHandlerTestDB(t)
	if err := db.Create(&model.UserFeedback{
		UserID:  1001,
		Content: "生成结果异常",
		Status:  model.FeedbackStatusPending,
	}).Error; err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.PUT("/admin/feedback/:id/handle", func(c *gin.Context) {
		c.Set(middlewareUserIDKey, uint(9))
		NewEngagementHandler(db).HandleFeedback(c)
	})
	req := httptest.NewRequest(http.MethodPut, "/admin/feedback/1/handle", strings.NewReader(`{"reply":"已定位问题并修复"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d", resp.Code)
	}
	var notification model.UserNotification
	if err := db.Where("user_id = ? AND source_type = ? AND source_id = ?", 1001, "feedback", 1).First(&notification).Error; err != nil {
		t.Fatal(err)
	}
	if notification.Type != model.NotificationTypeFeedbackReply || notification.Title != "你的反馈有新回复" ||
		notification.Content != "已定位问题并修复" || notification.Link != "/pages/feedback/feedback" || notification.ReadAt != nil {
		t.Fatalf("unexpected notification: %+v", notification)
	}
}

func TestEngagementAdminFeedbackListIncludesSubscribeStatus(t *testing.T) {
	db := engagementHandlerTestDB(t)
	feedback := model.UserFeedback{
		UserID:  1001,
		Content: "生成结果异常",
		Status:  model.FeedbackStatusHandled,
		Reply:   "已处理",
	}
	if err := db.Create(&feedback).Error; err != nil {
		t.Fatal(err)
	}
	sentAt := time.Now()
	if err := db.Create(&model.UserNotification{
		UserID:          1001,
		Type:            model.NotificationTypeFeedbackReply,
		Title:           "你的反馈有新回复",
		Content:         "已处理",
		SourceType:      "feedback",
		SourceID:        feedback.ID,
		ExternalChannel: model.NotificationExternalChannelWechatSubscribe,
		ExternalStatus:  model.NotificationExternalStatusSent,
		ExternalSentAt:  &sentAt,
	}).Error; err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.GET("/admin/feedback", NewEngagementHandler(db).GetAdminFeedbackList)
	req := httptest.NewRequest(http.MethodGet, "/admin/feedback?current=1&size=10", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d", resp.Code)
	}
	var out struct {
		Code string `json:"code"`
		Data struct {
			Records []struct {
				ID              uint   `json:"id"`
				ExternalChannel string `json:"externalChannel"`
				ExternalStatus  string `json:"externalStatus"`
				ExternalSentAt  string `json:"externalSentAt"`
			} `json:"records"`
		} `json:"data"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Code != model.CodeSuccess || len(out.Data.Records) != 1 ||
		out.Data.Records[0].ExternalChannel != model.NotificationExternalChannelWechatSubscribe ||
		out.Data.Records[0].ExternalStatus != model.NotificationExternalStatusSent ||
		out.Data.Records[0].ExternalSentAt == "" {
		t.Fatalf("unexpected response: %s", resp.Body.String())
	}
}

func TestEngagementRetryFeedbackSubscribeMessages(t *testing.T) {
	db := engagementHandlerTestDB(t)
	if err := db.Create(&model.UserNotification{
		UserID:         1001,
		Type:           model.NotificationTypeFeedbackReply,
		Title:          "你的反馈有新回复",
		Content:        "已处理",
		SourceType:     "feedback",
		SourceID:       1,
		ExternalStatus: model.NotificationExternalStatusFailed,
		UpdatedAt:      time.Now().Add(-time.Hour),
	}).Error; err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.POST("/admin/feedback/subscribe-messages/retry", NewEngagementHandlerWithConfig(db, config.WechatMiniAppConfig{EnableSubscribeMessage: false}, nil).RetryFeedbackSubscribeMessages)
	req := httptest.NewRequest(http.MethodPost, "/admin/feedback/subscribe-messages/retry", strings.NewReader(`{"limit":10}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d", resp.Code)
	}
	var out struct {
		Code string `json:"code"`
		Data struct {
			Scanned int `json:"scanned"`
			Retried int `json:"retried"`
		} `json:"data"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Code != model.CodeSuccess || out.Data.Scanned != 0 || out.Data.Retried != 0 {
		t.Fatalf("unexpected response: %s", resp.Body.String())
	}
}

func TestEngagementGetFeedbackSubscribeConfig(t *testing.T) {
	db := engagementHandlerTestDB(t)
	router := gin.New()
	router.GET("/api/v1/feedback/subscribe-config", NewEngagementHandlerWithConfig(db, config.WechatMiniAppConfig{
		EnableSubscribeMessage:  true,
		FeedbackReplyTemplateID: "tmpl-feedback",
	}, nil).GetFeedbackSubscribeConfig)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/feedback/subscribe-config", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d", resp.Code)
	}
	var out struct {
		Code string `json:"code"`
		Data struct {
			Enabled                 bool   `json:"enabled"`
			FeedbackReplyTemplateID string `json:"feedbackReplyTemplateId"`
		} `json:"data"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Code != model.CodeSuccess || !out.Data.Enabled || out.Data.FeedbackReplyTemplateID != "tmpl-feedback" {
		t.Fatalf("unexpected response: %s", resp.Body.String())
	}
}

func engagementHandlerTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.AppUser{}, &model.UserFeedback{}, &model.UserNotification{}, &model.InviteRelation{}, &model.InviteRewardRule{}, &model.UserPointsAccount{}, &model.UserPointsLedger{}); err != nil {
		t.Fatal(err)
	}
	return db
}
