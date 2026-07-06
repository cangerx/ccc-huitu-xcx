package handler

import (
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/payment"
	"ai-xcx-admin/internal/service"
)

const vipOrderExportLimit = 5000

type VIPHandler struct {
	vipSvc      *service.VIPService
	payRegistry *payment.Registry
	cfg         config.Config
	db          *gorm.DB
	settingSvc  *service.SettingService
}

func NewVIPHandler(db *gorm.DB, payRegistry ...*payment.Registry) *VIPHandler {
	return NewVIPHandlerWithConfig(db, config.Config{}, payRegistry...)
}

func NewVIPHandlerWithConfig(db *gorm.DB, cfg config.Config, payRegistry ...*payment.Registry) *VIPHandler {
	var registry *payment.Registry
	if len(payRegistry) > 0 {
		registry = payRegistry[0]
	}
	if registry == nil {
		registry = payment.NewRegistry(payment.Config{})
	}
	return &VIPHandler{
		vipSvc:      service.NewVIPService(db, registry, service.WithVIPMockPay(!cfg.IsProduction())),
		payRegistry: registry,
		cfg:         cfg,
		db:          db,
	}
}

func NewVIPHandlerWithDynamicConfig(db *gorm.DB, cfg config.Config, settingSvc *service.SettingService, payRegistry ...*payment.Registry) *VIPHandler {
	handler := NewVIPHandlerWithConfig(db, cfg, payRegistry...)
	handler.settingSvc = settingSvc
	return handler
}

type createVIPOrderRequest struct {
	PlanID     uint   `json:"planId" binding:"required"`
	PayChannel string `json:"payChannel"`
}

func (h *VIPHandler) CreateOrder(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)
	var req createVIPOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	vipSvc, payChannel, err := h.currentVIPService(req.PayChannel)
	if err != nil {
		h.writeVIPError(c, err, "读取支付配置失败")
		return
	}

	result, err := vipSvc.CreateOrder(c.Request.Context(), service.CreateVIPOrderInput{
		UserID:     userID,
		PlanID:     req.PlanID,
		PayChannel: payChannel,
	})
	if err != nil {
		h.writeVIPError(c, err, "创建订单失败")
		return
	}

	c.JSON(http.StatusOK, model.Success(result))
}

func (h *VIPHandler) GetOrder(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)
	detail, err := h.vipSvc.GetOrderDetail(userID, c.Param("orderNo"))
	if err != nil {
		h.writeVIPError(c, err, "读取订单失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(detail))
}

func (h *VIPHandler) MockPay(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)
	vipSvc, _, err := h.currentVIPService(payment.ChannelMock)
	if err != nil {
		h.writeVIPError(c, err, "读取支付配置失败")
		return
	}
	result, err := vipSvc.MockPay(userID, c.Param("orderNo"))
	if err != nil {
		h.writeVIPError(c, err, "支付失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(result))
}

func (h *VIPHandler) WechatNotify(c *gin.Context) {
	h.handlePayNotify(c, payment.ChannelWechat)
}

func (h *VIPHandler) AlipayNotify(c *gin.Context) {
	h.handlePayNotify(c, payment.ChannelAlipay)
}

func (h *VIPHandler) handlePayNotify(c *gin.Context, channel string) {
	vipSvc, _, err := h.currentVIPService(channel)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "FAIL", "message": "payment config unavailable"})
		return
	}
	provider, err := vipSvc.PayProvider(channel)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "FAIL", "message": "unsupported payment channel"})
		return
	}
	notify, err := provider.ParseNotify(c.Request)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "FAIL", "message": err.Error()})
		return
	}
	if notify.Channel != channel {
		c.JSON(http.StatusBadRequest, gin.H{"code": "FAIL", "message": "payment channel mismatch"})
		return
	}
	if _, err := vipSvc.CompletePaymentByNotify(*notify); err != nil {
		h.writePayNotifyError(c, err)
		return
	}
	if channel == payment.ChannelAlipay {
		c.String(http.StatusOK, "success")
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": "SUCCESS", "message": "success"})
}

func (h *VIPHandler) currentVIPService(requestedChannel string) (*service.VIPService, string, error) {
	cfg := h.cfg.Payment
	defaultChannel := strings.TrimSpace(requestedChannel)
	if h.settingSvc != nil {
		var payload PaymentConfigPayload
		found, err := h.settingSvc.Get(service.SettingGroupPayment, &payload)
		if err != nil {
			return nil, "", err
		}
		if found {
			cfg = paymentConfigFromPayload(payload)
			if defaultChannel == "" {
				defaultChannel = strings.TrimSpace(payload.DefaultChannel)
			}
		}
	}
	if defaultChannel == "" {
		defaultChannel = payment.ChannelMock
	}
	registry := payment.NewRegistry(cfg)
	return service.NewVIPService(h.db, registry, service.WithVIPMockPay(!h.cfg.IsProduction())), strings.ToLower(defaultChannel), nil
}

func paymentConfigFromPayload(payload PaymentConfigPayload) payment.Config {
	return payment.Config{
		Wechat: paymentProviderConfigFromPayload(payload.Wechat),
		Alipay: paymentProviderConfigFromPayload(payload.Alipay),
	}
}

func paymentProviderConfigFromPayload(payload PaymentProviderPayload) payment.ProviderConfig {
	return payment.ProviderConfig{
		AppID:                  payload.AppID,
		Merchant:               payload.Merchant,
		Secret:                 payload.Secret,
		NotifyURL:              payload.NotifyURL,
		Enabled:                payload.Enabled,
		AllowUnsignedDevNotify: payload.AllowUnsignedDevNotify,
		NotifyToleranceSeconds: payload.NotifyToleranceSeconds,
		Protocol:               payload.Protocol,
		MchID:                  payload.MchID,
		CertificateSerialNo:    payload.CertificateSerialNo,
		PrivateKeyPath:         payload.PrivateKeyPath,
		PrivateKeyPEM:          payload.PrivateKeyPEM,
		APIv3Key:               payload.APIv3Key,
		BaseURL:                payload.BaseURL,
		PlatformSerialNo:       payload.PlatformSerialNo,
		PlatformCertPath:       payload.PlatformCertPath,
		PlatformCertPEM:        payload.PlatformCertPEM,
		PlatformPublicKeyPath:  payload.PlatformPublicKeyPath,
		PlatformPublicKeyPEM:   payload.PlatformPublicKeyPEM,
	}
}

func (h *VIPHandler) GetAdminOrderList(c *gin.Context) {
	current, size := paginate(c)
	filter := h.vipOrderListFilterFromQuery(c)
	records, total, err := h.vipSvc.ListOrders(current, size, filter)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取订单列表失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(pageResult{Current: current, Size: size, Total: total, Records: records}))
}

type vipOrderExportRequest struct {
	OrderNo      string `json:"orderNo"`
	UserID       uint   `json:"userId"`
	PlanID       uint   `json:"planId"`
	PayChannel   string `json:"payChannel"`
	Status       string `json:"status"`
	RefundStatus string `json:"refundStatus"`
}

func (h *VIPHandler) ExportAdminOrders(c *gin.Context) {
	var req vipOrderExportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	records, err := h.vipSvc.ExportOrders(service.VIPOrderListFilter{
		OrderNo:      req.OrderNo,
		UserID:       req.UserID,
		PlanID:       req.PlanID,
		PayChannel:   req.PayChannel,
		Status:       req.Status,
		RefundStatus: req.RefundStatus,
	}, vipOrderExportLimit)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "VIP订单导出失败"))
		return
	}

	filename := fmt.Sprintf("vip-orders-%s.csv", time.Now().Format("20060102150405"))
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	c.Header("X-Export-Limit", strconv.Itoa(vipOrderExportLimit))
	c.Status(http.StatusOK)
	_, _ = c.Writer.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(c.Writer)
	_ = writer.Write([]string{"订单ID", "订单号", "用户ID", "套餐ID", "套餐名称", "支付渠道", "金额(分)", "状态", "退款状态", "退款单号", "平台退款号", "退款金额(分)", "退款原因", "交易号", "支付账号", "支付时间", "退款时间", "创建时间"})
	for _, item := range records {
		planName := ""
		if item.Plan != nil {
			planName = item.Plan.Name
		}
		paidAt := ""
		if item.PaidAt != nil {
			paidAt = item.PaidAt.Format(time.RFC3339)
		}
		refundedAt := ""
		if item.RefundedAt != nil {
			refundedAt = item.RefundedAt.Format(time.RFC3339)
		}
		_ = writer.Write([]string{
			strconv.FormatUint(uint64(item.ID), 10),
			item.OrderNo,
			strconv.FormatUint(uint64(item.UserID), 10),
			strconv.FormatUint(uint64(item.PlanID), 10),
			planName,
			item.PayChannel,
			strconv.FormatInt(item.AmountCents, 10),
			item.Status,
			item.RefundStatus,
			item.RefundNo,
			item.RefundID,
			strconv.FormatInt(item.RefundAmount, 10),
			item.RefundReason,
			item.TransactionID,
			item.PayerAccount,
			paidAt,
			refundedAt,
			item.CreatedAt.Format(time.RFC3339),
		})
	}
	writer.Flush()
}

type vipOrderCloseExpiredRequest struct {
	ExpireHours int `json:"expireHours"`
}

func (h *VIPHandler) CloseExpiredAdminOrders(c *gin.Context) {
	var req vipOrderCloseExpiredRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	result, err := h.vipSvc.CloseExpiredOrders(req.ExpireHours, time.Now())
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "关闭超时订单失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(result))
}

func (h *VIPHandler) SyncAdminOrderPayment(c *gin.Context) {
	vipSvc, _, err := h.currentVIPService("")
	if err != nil {
		h.writeVIPError(c, err, "读取支付配置失败")
		return
	}
	result, err := vipSvc.SyncOrderPayment(c.Request.Context(), c.Param("orderNo"))
	if err != nil {
		h.writeVIPError(c, err, "同步支付状态失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(result))
}

type vipOrderPaymentReconcileRequest struct {
	Limit      int    `json:"limit"`
	PayChannel string `json:"payChannel"`
	Before     string `json:"before"`
}

func (h *VIPHandler) ReconcileAdminOrderPayments(c *gin.Context) {
	var req vipOrderPaymentReconcileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	var before time.Time
	if strings.TrimSpace(req.Before) != "" {
		parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(req.Before))
		if err != nil {
			c.JSON(http.StatusOK, model.Fail(model.CodeFail, "对账截止时间格式错误"))
			return
		}
		before = parsed
	}
	vipSvc, _, err := h.currentVIPService("")
	if err != nil {
		h.writeVIPError(c, err, "读取支付配置失败")
		return
	}
	result, err := vipSvc.ReconcilePendingOrderPayments(c.Request.Context(), service.VIPOrderPaymentReconcileInput{
		Limit:      req.Limit,
		PayChannel: req.PayChannel,
		Before:     before,
	})
	if err != nil {
		h.writeVIPError(c, err, "批量对账失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(result))
}

type vipOrderRefundRequest struct {
	Reason string `json:"reason"`
}

func (h *VIPHandler) RefundAdminOrderPayment(c *gin.Context) {
	var req vipOrderRefundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	vipSvc, _, err := h.currentVIPService("")
	if err != nil {
		h.writeVIPError(c, err, "读取支付配置失败")
		return
	}
	result, err := vipSvc.RefundOrderPayment(c.Request.Context(), service.VIPOrderRefundInput{
		OrderNo: c.Param("orderNo"),
		Reason:  req.Reason,
	})
	if err != nil {
		h.writeVIPError(c, err, "退款失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(result))
}

func (h *VIPHandler) SyncAdminOrderRefund(c *gin.Context) {
	vipSvc, _, err := h.currentVIPService("")
	if err != nil {
		h.writeVIPError(c, err, "读取支付配置失败")
		return
	}
	result, err := vipSvc.SyncOrderRefund(c.Request.Context(), c.Param("orderNo"))
	if err != nil {
		h.writeVIPError(c, err, "同步退款状态失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(result))
}

func (h *VIPHandler) vipOrderListFilterFromQuery(c *gin.Context) service.VIPOrderListFilter {
	userID, _ := strconv.ParseUint(c.Query("userId"), 10, 64)
	planID, _ := strconv.ParseUint(c.Query("planId"), 10, 64)
	return service.VIPOrderListFilter{
		OrderNo:      c.Query("orderNo"),
		UserID:       uint(userID),
		PlanID:       uint(planID),
		PayChannel:   c.Query("payChannel"),
		Status:       c.Query("status"),
		RefundStatus: c.Query("refundStatus"),
	}
}

func (h *VIPHandler) GetAdminMembershipList(c *gin.Context) {
	current, size := paginate(c)
	userID, _ := strconv.ParseUint(c.Query("userId"), 10, 64)
	planID, _ := strconv.ParseUint(c.Query("planId"), 10, 64)
	records, total, err := h.vipSvc.ListMemberships(current, size, service.MembershipListFilter{
		UserID: uint(userID),
		Level:  c.Query("level"),
		PlanID: uint(planID),
		Status: c.Query("status"),
	})
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取会员列表失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(pageResult{Current: current, Size: size, Total: total, Records: records}))
}

func (h *VIPHandler) SyncExpiredAdminMemberships(c *gin.Context) {
	result, err := h.vipSvc.SyncExpiredMemberships(time.Now())
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "同步过期会员失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(result))
}

func (h *VIPHandler) writeVIPError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrVIPPlanNotFound):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "会员套餐不存在或已下架"))
	case errors.Is(err, service.ErrVIPOrderNotFound):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "会员订单不存在"))
	case errors.Is(err, service.ErrVIPOrderClosed):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "会员订单已关闭"))
	case errors.Is(err, service.ErrVIPOrderAmountMismatch):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "订单金额不匹配"))
	case errors.Is(err, service.ErrVIPOrderChannelMismatch):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "订单支付渠道不匹配"))
	case errors.Is(err, service.ErrVIPMockPayDisabled):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "生产环境禁止模拟支付"))
	case errors.Is(err, service.ErrVIPOrderNotPaid):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "仅已支付会员订单可退款"))
	case errors.Is(err, service.ErrVIPOrderAlreadyRefunded):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "会员订单已退款"))
	case errors.Is(err, service.ErrVIPRefundNotStarted):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "会员订单尚未发起退款"))
	case errors.Is(err, payment.ErrProviderNotFound):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "支付渠道不存在"))
	case errors.Is(err, payment.ErrOrderQueryUnsupported):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "当前支付渠道暂不支持主动查询，请等待回调"))
	case errors.Is(err, payment.ErrRefundUnsupported):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "当前支付渠道暂不支持退款"))
	case errors.Is(err, payment.ErrRefundQueryUnsupported):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "当前支付渠道暂不支持退款查询"))
	default:
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, fallback+": "+err.Error()))
	}
}

func (h *VIPHandler) writePayNotifyError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrVIPOrderNotFound):
		c.JSON(http.StatusBadRequest, gin.H{"code": "FAIL", "message": "order not found"})
	case errors.Is(err, service.ErrVIPOrderClosed):
		c.JSON(http.StatusBadRequest, gin.H{"code": "FAIL", "message": "order closed"})
	case errors.Is(err, service.ErrVIPOrderAmountMismatch):
		c.JSON(http.StatusBadRequest, gin.H{"code": "FAIL", "message": "order amount mismatch"})
	case errors.Is(err, service.ErrVIPOrderChannelMismatch):
		c.JSON(http.StatusBadRequest, gin.H{"code": "FAIL", "message": "order payment channel mismatch"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"code": "FAIL", "message": err.Error()})
	}
}
