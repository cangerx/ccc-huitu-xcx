package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/service"
)

type NotificationHandler struct {
	notificationSvc *service.NotificationService
}

func NewNotificationHandler(db *gorm.DB) *NotificationHandler {
	return &NotificationHandler{notificationSvc: service.NewNotificationService(db)}
}

func (h *NotificationHandler) GetNotifications(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)
	current, size := paginate(c)
	records, total, err := h.notificationSvc.List(userID, current, size)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取消息列表失败"))
		return
	}
	unreadCount, err := h.notificationSvc.UnreadCount(userID)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取未读消息失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(gin.H{
		"current":     current,
		"size":        size,
		"total":       total,
		"unreadCount": unreadCount,
		"records":     records,
	}))
}

func (h *NotificationHandler) MarkNotificationRead(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "无效的消息ID"))
		return
	}
	if err := h.notificationSvc.MarkRead(c.GetUint(middlewareUserIDKey), uint(id)); err != nil {
		if errors.Is(err, service.ErrNotificationNotFound) {
			c.JSON(http.StatusOK, model.Fail(model.CodeFail, "消息不存在"))
			return
		}
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "标记已读失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *NotificationHandler) MarkAllNotificationsRead(c *gin.Context) {
	if err := h.notificationSvc.MarkAllRead(c.GetUint(middlewareUserIDKey)); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "全部已读失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}
