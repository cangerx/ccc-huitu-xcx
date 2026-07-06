package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
)

func TestNotificationListAndMarkReadAreScopedToCurrentUser(t *testing.T) {
	db := notificationHandlerTestDB(t)
	if err := db.Create(&[]model.UserNotification{
		{UserID: 1001, Type: model.NotificationTypeFeedbackReply, Title: "我的消息", Content: "reply", SourceType: "feedback", SourceID: 1},
		{UserID: 1002, Type: model.NotificationTypeFeedbackReply, Title: "其他用户消息", Content: "other", SourceType: "feedback", SourceID: 2},
	}).Error; err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.GET("/api/v1/notifications", func(c *gin.Context) {
		c.Set(middlewareUserIDKey, uint(1001))
		NewNotificationHandler(db).GetNotifications(c)
	})
	router.PUT("/api/v1/notifications/:id/read", func(c *gin.Context) {
		c.Set(middlewareUserIDKey, uint(1001))
		NewNotificationHandler(db).MarkNotificationRead(c)
	})

	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/notifications?current=1&size=10", nil)
	listResp := httptest.NewRecorder()
	router.ServeHTTP(listResp, listReq)

	var out struct {
		Code string `json:"code"`
		Data struct {
			Total       int64 `json:"total"`
			UnreadCount int64 `json:"unreadCount"`
			Records     []struct {
				ID      uint   `json:"id"`
				UserID  uint   `json:"userId"`
				Title   string `json:"title"`
				Content string `json:"content"`
				ReadAt  string `json:"readAt"`
			} `json:"records"`
		} `json:"data"`
	}
	if err := json.Unmarshal(listResp.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Code != model.CodeSuccess || out.Data.Total != 1 || out.Data.UnreadCount != 1 || len(out.Data.Records) != 1 {
		t.Fatalf("unexpected notification list: %s", listResp.Body.String())
	}
	if out.Data.Records[0].UserID != 1001 || out.Data.Records[0].Title == "其他用户消息" {
		t.Fatalf("returned notification outside current user scope: %#v", out.Data.Records)
	}

	readOtherReq := httptest.NewRequest(http.MethodPut, "/api/v1/notifications/2/read", nil)
	readOtherResp := httptest.NewRecorder()
	router.ServeHTTP(readOtherResp, readOtherReq)
	var readOtherOut struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(readOtherResp.Body.Bytes(), &readOtherOut); err != nil {
		t.Fatal(err)
	}
	if readOtherOut.Code == model.CodeSuccess {
		t.Fatalf("should not mark another user's notification read: %s", readOtherResp.Body.String())
	}

	readOwnReq := httptest.NewRequest(http.MethodPut, "/api/v1/notifications/1/read", nil)
	readOwnResp := httptest.NewRecorder()
	router.ServeHTTP(readOwnResp, readOwnReq)
	var readOwnOut struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(readOwnResp.Body.Bytes(), &readOwnOut); err != nil {
		t.Fatal(err)
	}
	if readOwnOut.Code != model.CodeSuccess {
		t.Fatalf("mark own notification read failed: %s", readOwnResp.Body.String())
	}
	var saved model.UserNotification
	if err := db.First(&saved, 1).Error; err != nil {
		t.Fatal(err)
	}
	if saved.ReadAt == nil {
		t.Fatal("expected own notification readAt to be set")
	}
}

func TestNotificationMarkAllReadOnlyAffectsCurrentUser(t *testing.T) {
	db := notificationHandlerTestDB(t)
	if err := db.Create(&[]model.UserNotification{
		{UserID: 1001, Type: model.NotificationTypeFeedbackReply, Title: "我的消息", Content: "reply"},
		{UserID: 1002, Type: model.NotificationTypeFeedbackReply, Title: "其他用户消息", Content: "other"},
	}).Error; err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.PUT("/api/v1/notifications/read-all", func(c *gin.Context) {
		c.Set(middlewareUserIDKey, uint(1001))
		NewNotificationHandler(db).MarkAllNotificationsRead(c)
	})
	req := httptest.NewRequest(http.MethodPut, "/api/v1/notifications/read-all", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	var own, other model.UserNotification
	if err := db.First(&own, 1).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.First(&other, 2).Error; err != nil {
		t.Fatal(err)
	}
	if own.ReadAt == nil {
		t.Fatal("expected current user's notification readAt to be set")
	}
	if other.ReadAt != nil {
		t.Fatal("other user's notification should stay unread")
	}
}

func notificationHandlerTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.UserNotification{}); err != nil {
		t.Fatal(err)
	}
	return db
}
