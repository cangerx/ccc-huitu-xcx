package handler

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/service"
)

const inviteExportLimit = 5000

type EngagementHandler struct {
	engagementSvc *service.EngagementService
}

func NewEngagementHandler(db *gorm.DB) *EngagementHandler {
	return &EngagementHandler{engagementSvc: service.NewEngagementService(db)}
}

func NewEngagementHandlerWithConfig(db *gorm.DB, cfg config.WechatMiniAppConfig, settingSvc *service.SettingService) *EngagementHandler {
	return &EngagementHandler{engagementSvc: service.NewEngagementServiceWithConfig(db, cfg, settingSvc)}
}

type createFeedbackRequest struct {
	Content string   `json:"content" binding:"required"`
	Images  []string `json:"images"`
	Contact string   `json:"contact"`
}

func (h *EngagementHandler) CreateFeedback(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)
	var req createFeedbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	feedback, err := h.engagementSvc.CreateFeedback(service.CreateFeedbackInput{
		UserID:  userID,
		Content: req.Content,
		Images:  strings.Join(req.Images, ","),
		Contact: req.Contact,
	})
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "提交反馈失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(feedback))
}

func (h *EngagementHandler) GetMyFeedbackList(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)
	current, size := paginate(c)
	records, total, err := h.engagementSvc.ListFeedback(current, size, "", userID)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取反馈列表失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(pageResult{Current: current, Size: size, Total: total, Records: records}))
}

func (h *EngagementHandler) GetFeedbackSubscribeConfig(c *gin.Context) {
	cfg, err := h.engagementSvc.FeedbackSubscribeConfig()
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取订阅消息配置失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(cfg))
}

func (h *EngagementHandler) GetInviteCode(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)
	c.JSON(http.StatusOK, model.Success(gin.H{"inviteCode": h.engagementSvc.InviteCode(userID)}))
}

type bindInviteRequest struct {
	InviteCode        string `json:"inviteCode" binding:"required"`
	DeviceFingerprint string `json:"deviceFingerprint"`
}

func (h *EngagementHandler) BindInvite(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)
	var req bindInviteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	relation, err := h.engagementSvc.BindInviteWithRisk(userID, req.InviteCode, c.ClientIP(), req.DeviceFingerprint)
	if err != nil {
		h.writeInviteError(c, err)
		return
	}
	c.JSON(http.StatusOK, model.Success(relation))
}

func (h *EngagementHandler) InviteSummary(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)
	summary, err := h.engagementSvc.InviteSummary(userID)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取邀请信息失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(summary))
}

func (h *EngagementHandler) GetAdminFeedbackList(c *gin.Context) {
	current, size := paginate(c)
	id, _ := strconv.ParseUint(c.Query("id"), 10, 64)
	userID, _ := strconv.ParseUint(c.Query("userId"), 10, 64)
	records, total, err := h.engagementSvc.ListFeedbackDetails(current, size, c.Query("status"), uint(userID), uint(id))
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取反馈列表失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(pageResult{Current: current, Size: size, Total: total, Records: records}))
}

type retryFeedbackSubscribeRequest struct {
	Limit int `json:"limit"`
}

func (h *EngagementHandler) RetryFeedbackSubscribeMessages(c *gin.Context) {
	var req retryFeedbackSubscribeRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	result, err := h.engagementSvc.RetryFeedbackSubscribeMessages(c.Request.Context(), service.FeedbackSubscribeRetryInput{
		Limit: req.Limit,
	})
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "订阅消息补偿失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(result))
}

type handleFeedbackRequest struct {
	Reply string `json:"reply"`
}

func (h *EngagementHandler) HandleFeedback(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "无效的反馈ID"))
		return
	}
	var req handleFeedbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	if err := h.engagementSvc.HandleFeedbackWithContext(c.Request.Context(), uint(id), c.GetUint(middlewareUserIDKey), req.Reply); err != nil {
		if errors.Is(err, service.ErrFeedbackNotFound) {
			c.JSON(http.StatusOK, model.Fail(model.CodeFail, "反馈不存在"))
			return
		}
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "处理反馈失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *EngagementHandler) GetAdminInviteList(c *gin.Context) {
	current, size := paginate(c)
	records, total, err := h.engagementSvc.ListInvites(current, size)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取邀请列表失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(pageResult{Current: current, Size: size, Total: total, Records: records}))
}

func (h *EngagementHandler) ExportAdminInvites(c *gin.Context) {
	records, err := h.engagementSvc.ExportInvites(inviteExportLimit)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "邀请关系导出失败"))
		return
	}

	filename := fmt.Sprintf("invites-%s.csv", time.Now().Format("20060102150405"))
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	c.Header("X-Export-Limit", strconv.Itoa(inviteExportLimit))
	c.Status(http.StatusOK)
	_, _ = c.Writer.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(c.Writer)
	_ = writer.Write([]string{"关系ID", "邀请人ID", "被邀请人ID", "邀请码", "绑定IP", "设备指纹", "奖励状态", "拦截原因", "创建时间"})
	for _, item := range records {
		_ = writer.Write([]string{
			strconv.FormatUint(uint64(item.ID), 10),
			strconv.FormatUint(uint64(item.InviterID), 10),
			strconv.FormatUint(uint64(item.InviteeID), 10),
			item.InviteCode,
			item.BindIP,
			item.DeviceFingerprint,
			item.RewardStatus,
			item.RewardBlockReason,
			item.CreatedAt.Format(time.RFC3339),
		})
	}
	writer.Flush()
}

func (h *EngagementHandler) GetInviteRewardRules(c *gin.Context) {
	rules, err := h.engagementSvc.ListRewardRules()
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取邀请奖励规则失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(rules))
}

type updateInviteRewardRuleRequest struct {
	RewardPoints               int64  `json:"rewardPoints"`
	BindWindowDays             int    `json:"bindWindowDays"`
	DailyRewardLimit           int    `json:"dailyRewardLimit"`
	DailyIPRewardLimit         int    `json:"dailyIpRewardLimit"`
	DailyDeviceRewardLimit     int    `json:"dailyDeviceRewardLimit"`
	DailyPayerAccountLimit     int    `json:"dailyPayerAccountLimit"`
	BlockedIPs                 string `json:"blockedIps"`
	BlockedUserIDs             string `json:"blockedUserIds"`
	BlockedPhones              string `json:"blockedPhones"`
	BlockedDeviceFingerprints  string `json:"blockedDeviceFingerprints"`
	BlockedPayerAccounts       string `json:"blockedPayerAccounts"`
	BlockSamePhone             bool   `json:"blockSamePhone"`
	BlockSamePayerAccount      bool   `json:"blockSamePayerAccount"`
	RequireInviterPaidVIPOrder bool   `json:"requireInviterPaidVipOrder"`
	Enabled                    bool   `json:"enabled"`
}

func (h *EngagementHandler) UpdateInviteRewardRule(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "无效的规则ID"))
		return
	}
	var req updateInviteRewardRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	if err := h.engagementSvc.UpdateRewardRule(uint(id), service.UpdateInviteRewardRuleInput{
		RewardPoints:               req.RewardPoints,
		BindWindowDays:             req.BindWindowDays,
		DailyRewardLimit:           req.DailyRewardLimit,
		DailyIPRewardLimit:         req.DailyIPRewardLimit,
		DailyDeviceRewardLimit:     req.DailyDeviceRewardLimit,
		DailyPayerAccountLimit:     req.DailyPayerAccountLimit,
		BlockedIPs:                 req.BlockedIPs,
		BlockedUserIDs:             req.BlockedUserIDs,
		BlockedPhones:              req.BlockedPhones,
		BlockedDeviceFingerprints:  req.BlockedDeviceFingerprints,
		BlockedPayerAccounts:       req.BlockedPayerAccounts,
		BlockSamePhone:             req.BlockSamePhone,
		BlockSamePayerAccount:      req.BlockSamePayerAccount,
		RequireInviterPaidVIPOrder: req.RequireInviterPaidVIPOrder,
		Enabled:                    req.Enabled,
	}); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "更新邀请奖励规则失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *EngagementHandler) writeInviteError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInviteCodeInvalid):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "邀请码无效"))
	case errors.Is(err, service.ErrInviteSelf):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "不能绑定自己的邀请码"))
	case errors.Is(err, service.ErrInviteBound):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "已绑定邀请关系"))
	default:
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "绑定邀请失败: "+err.Error()))
	}
}
