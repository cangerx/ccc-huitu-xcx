package handler

import (
	"context"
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

type AdminOpsHandler struct {
	db                    *gorm.DB
	cfg                   config.Config
	productionCheckRunner ProductionCheckRunner
}

type ProductionCheckRunner func(context.Context) service.ProductionCheckReport

const auditLogExportLimit = 5000

func NewAdminOpsHandler(db *gorm.DB) *AdminOpsHandler {
	return NewAdminOpsHandlerWithConfig(db, config.Config{})
}

func NewAdminOpsHandlerWithConfig(db *gorm.DB, cfg config.Config) *AdminOpsHandler {
	return NewAdminOpsHandlerWithProductionCheckRunner(db, cfg, nil)
}

func NewAdminOpsHandlerWithProductionCheckRunner(db *gorm.DB, cfg config.Config, runner ProductionCheckRunner) *AdminOpsHandler {
	return &AdminOpsHandler{db: db, cfg: cfg, productionCheckRunner: runner}
}

type dashboardSummary struct {
	Users             int64   `json:"users"`
	Memberships       int64   `json:"memberships"`
	PaidOrders        int64   `json:"paidOrders"`
	RevenueCents      int64   `json:"revenueCents"`
	GrossRevenueCents int64   `json:"grossRevenueCents"`
	RefundCents       int64   `json:"refundCents"`
	AITasks           int64   `json:"aiTasks"`
	AISuccessTasks    int64   `json:"aiSuccessTasks"`
	AIFailedTasks     int64   `json:"aiFailedTasks"`
	AISuccessRate     float64 `json:"aiSuccessRate"`
	ProviderCost      float64 `json:"providerCost"`
	AvgLatencyMS      int64   `json:"avgLatencyMs"`
	FeedbackPending   int64   `json:"feedbackPending"`
}

func (h *AdminOpsHandler) DashboardSummary(c *gin.Context) {
	var summary dashboardSummary
	h.db.Model(&model.AppUser{}).Count(&summary.Users)
	h.db.Model(&model.UserMembership{}).Where("status = ? AND expire_at > ?", model.MembershipStatusActive, time.Now()).Count(&summary.Memberships)
	h.db.Model(&model.VIPOrder{}).Where("status = ?", model.VIPOrderStatusPaid).Count(&summary.PaidOrders)
	summary.GrossRevenueCents, summary.RefundCents, summary.RevenueCents = scanVIPRevenue(h.db.Model(&model.VIPOrder{}).Where("status = ?", model.VIPOrderStatusPaid))
	h.db.Model(&model.AITask{}).Count(&summary.AITasks)
	h.db.Model(&model.AITask{}).Where("status = ?", model.TaskStatusSucceeded).Count(&summary.AISuccessTasks)
	h.db.Model(&model.AITask{}).Where("status = ?", model.TaskStatusFailed).Count(&summary.AIFailedTasks)
	if summary.AITasks > 0 {
		summary.AISuccessRate = float64(summary.AISuccessTasks) / float64(summary.AITasks)
	}
	h.db.Model(&model.ProviderCallLog{}).Select("COALESCE(SUM(actual_cost), 0)").Scan(&summary.ProviderCost)
	summary.AvgLatencyMS = scanAvgLatencyMS(h.db)
	h.db.Model(&model.UserFeedback{}).Where("status = ?", model.FeedbackStatusPending).Count(&summary.FeedbackPending)
	c.JSON(http.StatusOK, model.Success(summary))
}

type trendItem struct {
	Date              string  `json:"date"`
	NewUsers          int64   `json:"newUsers"`
	PaidOrders        int64   `json:"paidOrders"`
	RevenueCents      int64   `json:"revenueCents"`
	GrossRevenueCents int64   `json:"grossRevenueCents"`
	RefundCents       int64   `json:"refundCents"`
	AITasks           int64   `json:"aiTasks"`
	AISuccessTasks    int64   `json:"aiSuccessTasks"`
	ProviderCost      float64 `json:"providerCost"`
}

func (h *AdminOpsHandler) DashboardTrends(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "7"))
	days = service.NormalizeDashboardTrendDays(days)
	stats, err := service.NewDashboardStatService(h.db).Trends(days)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取趋势统计失败: "+err.Error()))
		return
	}
	items := make([]trendItem, 0, len(stats))
	for _, stat := range stats {
		items = append(items, trendItem(stat))
	}
	c.JSON(http.StatusOK, model.Success(items))
}

func (h *AdminOpsHandler) AIStats(c *gin.Context) {
	var total, success, failed int64
	var avgLatency int64
	var cost float64
	h.db.Model(&model.AITask{}).Count(&total)
	h.db.Model(&model.AITask{}).Where("status = ?", model.TaskStatusSucceeded).Count(&success)
	h.db.Model(&model.AITask{}).Where("status = ?", model.TaskStatusFailed).Count(&failed)
	avgLatency = scanAvgLatencyMS(h.db)
	h.db.Model(&model.ProviderCallLog{}).Select("COALESCE(SUM(actual_cost), 0)").Scan(&cost)
	successRate := 0.0
	if total > 0 {
		successRate = float64(success) / float64(total)
	}
	c.JSON(http.StatusOK, model.Success(gin.H{
		"total":        total,
		"success":      success,
		"failed":       failed,
		"successRate":  successRate,
		"avgLatencyMs": avgLatency,
		"providerCost": cost,
	}))
}

func (h *AdminOpsHandler) PaymentStats(c *gin.Context) {
	var paidOrders int64
	h.db.Model(&model.VIPOrder{}).Where("status = ?", model.VIPOrderStatusPaid).Count(&paidOrders)
	grossRevenueCents, refundCents, revenueCents := scanVIPRevenue(h.db.Model(&model.VIPOrder{}).Where("status = ?", model.VIPOrderStatusPaid))
	c.JSON(http.StatusOK, model.Success(gin.H{
		"paidOrders":        paidOrders,
		"revenueCents":      revenueCents,
		"grossRevenueCents": grossRevenueCents,
		"refundCents":       refundCents,
	}))
}

func (h *AdminOpsHandler) ProductionCheck(c *gin.Context) {
	runner := h.productionCheckRunner
	if runner == nil {
		runner = func(ctx context.Context) service.ProductionCheckReport {
			return service.NewProductionCheckServiceWithSettings(h.cfg, h.db, service.NewSettingService(h.db)).Run(ctx)
		}
	}
	report := runner(c.Request.Context())
	c.JSON(http.StatusOK, model.Success(report))
}

func (h *AdminOpsHandler) AuditLogs(c *gin.Context) {
	current, size := paginate(c)
	query := h.applyAuditLogFilter(h.db.Model(&model.AdminAuditLog{}), auditLogFilter{
		AdminUserName: c.Query("adminUserName"),
		Action:        c.Query("action"),
		ResourceType:  c.Query("resourceType"),
	})
	var total int64
	query.Count(&total)
	var records []model.AdminAuditLog
	query.Order("id desc").Offset((current - 1) * size).Limit(size).Find(&records)
	c.JSON(http.StatusOK, model.Success(pageResult{Current: current, Size: size, Total: total, Records: records}))
}

type auditLogFilter struct {
	AdminUserName string `json:"adminUserName"`
	Action        string `json:"action"`
	ResourceType  string `json:"resourceType"`
}

type auditLogCleanupRequest struct {
	RetentionDays int `json:"retentionDays" binding:"required"`
}

func (h *AdminOpsHandler) CleanupAuditLogs(c *gin.Context) {
	var req auditLogCleanupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	if req.RetentionDays < 7 {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "审计日志至少保留7天"))
		return
	}
	result, err := service.NewAuditLogService(h.db).Cleanup(req.RetentionDays, time.Now())
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "审计日志清理失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(result))
}

func (h *AdminOpsHandler) ExportAuditLogs(c *gin.Context) {
	var req auditLogFilter
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	query := h.applyAuditLogFilter(h.db.Model(&model.AdminAuditLog{}), req)
	var records []model.AdminAuditLog
	if err := query.Order("id desc").Limit(auditLogExportLimit).Find(&records).Error; err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "审计日志导出失败"))
		return
	}

	filename := fmt.Sprintf("audit-logs-%s.csv", time.Now().Format("20060102150405"))
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	c.Header("X-Export-Limit", strconv.Itoa(auditLogExportLimit))
	c.Status(http.StatusOK)
	_, _ = c.Writer.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(c.Writer)
	_ = writer.Write([]string{"日志ID", "操作人ID", "操作人", "动作", "资源", "资源ID", "路径", "方法", "请求体", "IP", "User-Agent", "创建时间"})
	for _, item := range records {
		_ = writer.Write([]string{
			strconv.FormatUint(uint64(item.ID), 10),
			strconv.FormatUint(uint64(item.AdminUserID), 10),
			item.AdminUserName,
			item.Action,
			item.ResourceType,
			item.ResourceID,
			item.RequestPath,
			item.RequestMethod,
			item.RequestBody,
			item.IP,
			item.UserAgent,
			item.CreatedAt.Format(time.RFC3339),
		})
	}
	writer.Flush()
}

func (h *AdminOpsHandler) applyAuditLogFilter(query *gorm.DB, filter auditLogFilter) *gorm.DB {
	if v := strings.TrimSpace(filter.AdminUserName); v != "" {
		query = query.Where("admin_user_name LIKE ?", "%"+v+"%")
	}
	if v := strings.TrimSpace(filter.Action); v != "" {
		query = query.Where("action = ?", v)
	}
	if v := strings.TrimSpace(filter.ResourceType); v != "" {
		query = query.Where("resource_type = ?", v)
	}
	return query
}

func scanAvgLatencyMS(db *gorm.DB) int64 {
	avg, _ := service.ScanDashboardAvgLatencyMS(db.Model(&model.ProviderCallLog{}))
	return avg
}

func scanVIPRevenue(query *gorm.DB) (grossRevenueCents int64, refundCents int64, revenueCents int64) {
	grossRevenueCents, refundCents, revenueCents, _ = service.ScanDashboardVIPRevenue(query)
	return grossRevenueCents, refundCents, revenueCents
}
