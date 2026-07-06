package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"encoding/csv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/service"
)

const appUserPointsLedgerExportLimit = 5000
const globalPointsLedgerExportLimit = 10000

type AppUserAdminHandler struct {
	db         *gorm.DB
	appUserSvc *service.AppUserService
	pointsSvc  *service.PointsService
}

func NewAppUserAdminHandler(db *gorm.DB) *AppUserAdminHandler {
	return &AppUserAdminHandler{db: db, appUserSvc: service.NewAppUserService(db), pointsSvc: service.NewPointsService(db)}
}

func (h *AppUserAdminHandler) List(c *gin.Context) {
	current, size := paginate(c)
	id, _ := strconv.ParseUint(c.Query("id"), 10, 64)
	records, total, err := h.appUserSvc.List(current, size, service.AppUserListFilter{
		ID:       uint(id),
		OpenID:   c.Query("openid"),
		Phone:    c.Query("phone"),
		Nickname: c.Query("nickname"),
		Status:   c.Query("status"),
	})
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取C端用户列表失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(pageResult{Current: current, Size: size, Total: total, Records: records}))
}

func (h *AppUserAdminHandler) Detail(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "无效的用户ID"))
		return
	}
	user, err := h.appUserSvc.Get(uint(id))
	if err != nil {
		h.writeAppUserAdminError(c, err, "读取C端用户详情失败")
		return
	}
	detail, err := h.buildDetail(*user)
	if err != nil {
		h.writeAppUserAdminError(c, err, "读取C端用户详情失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(detail))
}

type updateAppUserStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

func (h *AppUserAdminHandler) UpdateStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "无效的用户ID"))
		return
	}
	var req updateAppUserStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	if err := h.appUserSvc.UpdateStatus(uint(id), req.Status); err != nil {
		h.writeAppUserAdminError(c, err, "更新C端用户状态失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

type adjustAppUserPointsRequest struct {
	Direction string `json:"direction" binding:"required"`
	Amount    int64  `json:"amount" binding:"required"`
	Remark    string `json:"remark" binding:"required"`
}

func (h *AppUserAdminHandler) AdjustPoints(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "无效的用户ID"))
		return
	}
	var req adjustAppUserPointsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	req.Direction = strings.TrimSpace(req.Direction)
	req.Remark = strings.TrimSpace(req.Remark)
	if req.Amount <= 0 {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "调整算力必须大于0"))
		return
	}
	if req.Remark == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "调整原因不能为空"))
		return
	}
	if len([]rune(req.Remark)) > 120 {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "调整原因不能超过120个字符"))
		return
	}
	if req.Direction != "credit" && req.Direction != "debit" {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "调整方向无效"))
		return
	}
	user, err := h.appUserSvc.Get(uint(id))
	if err != nil {
		h.writeAppUserAdminError(c, err, "调整算力失败")
		return
	}

	var account *model.UserPointsAccount
	err = h.db.Transaction(func(tx *gorm.DB) error {
		bizID := fmt.Sprintf("manual:%d:%d", user.ID, time.Now().UnixNano())
		remark := "后台手工调整：" + req.Remark
		if req.Direction == "credit" {
			var err error
			account, err = h.pointsSvc.Credit(tx, user.ID, req.Amount, service.PointsBizManual, bizID, remark)
			return err
		}
		var err error
		account, err = h.pointsSvc.Debit(tx, user.ID, req.Amount, service.PointsBizManual, bizID, remark)
		return err
	})
	if err != nil {
		h.writeAppUserAdminError(c, err, "调整算力失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(account))
}

func (h *AppUserAdminHandler) ExportPointsLedgers(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "无效的用户ID"))
		return
	}
	user, err := h.appUserSvc.Get(uint(id))
	if err != nil {
		h.writeAppUserAdminError(c, err, "导出算力流水失败")
		return
	}
	records, err := h.pointsSvc.ExportLedger(user.ID, appUserPointsLedgerExportLimit)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "导出算力流水失败"))
		return
	}

	filename := fmt.Sprintf("app-user-%d-points-ledgers-%s.csv", user.ID, time.Now().Format("20060102150405"))
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	c.Header("X-Export-Limit", strconv.Itoa(appUserPointsLedgerExportLimit))
	c.Status(http.StatusOK)
	_, _ = c.Writer.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(c.Writer)
	_ = writer.Write([]string{"流水ID", "用户ID", "业务类型", "业务ID", "变动", "变动后余额", "备注", "创建时间"})
	for _, item := range records {
		_ = writer.Write([]string{
			strconv.FormatUint(uint64(item.ID), 10),
			strconv.FormatUint(uint64(item.UserID), 10),
			item.BizType,
			item.BizID,
			strconv.FormatInt(item.ChangeAmount, 10),
			strconv.FormatInt(item.BalanceAfter, 10),
			item.Remark,
			item.CreatedAt.Format(time.RFC3339),
		})
	}
	writer.Flush()
}

func (h *AppUserAdminHandler) ListPointsLedgers(c *gin.Context) {
	current, size := paginate(c)
	filter, err := parsePointsLedgerFilter(c)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, err.Error()))
		return
	}
	records, total, err := h.pointsSvc.ListLedgers(filter, current, size)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取算力流水失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(pageResult{Current: current, Size: size, Total: total, Records: records}))
}

func (h *AppUserAdminHandler) ExportGlobalPointsLedgers(c *gin.Context) {
	filter, err := parsePointsLedgerFilter(c)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, err.Error()))
		return
	}
	records, err := h.pointsSvc.ExportLedgers(filter, globalPointsLedgerExportLimit)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "导出算力流水失败"))
		return
	}

	filename := fmt.Sprintf("points-ledgers-%s.csv", time.Now().Format("20060102150405"))
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	c.Header("X-Export-Limit", strconv.Itoa(globalPointsLedgerExportLimit))
	c.Status(http.StatusOK)
	_, _ = c.Writer.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(c.Writer)
	_ = writer.Write([]string{"流水ID", "用户ID", "业务类型", "业务ID", "变动", "变动后余额", "备注", "创建时间"})
	for _, item := range records {
		_ = writer.Write([]string{
			strconv.FormatUint(uint64(item.ID), 10),
			strconv.FormatUint(uint64(item.UserID), 10),
			item.BizType,
			item.BizID,
			strconv.FormatInt(item.ChangeAmount, 10),
			strconv.FormatInt(item.BalanceAfter, 10),
			item.Remark,
			item.CreatedAt.Format(time.RFC3339),
		})
	}
	writer.Flush()
}

func (h *AppUserAdminHandler) PointsLedgerAnomalies(c *gin.Context) {
	threshold, _ := strconv.ParseInt(c.DefaultQuery("threshold", "1000"), 10, 64)
	summary, err := h.pointsSvc.AnomalySummary(threshold)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取异常账户摘要失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(summary))
}

func (h *AppUserAdminHandler) PointsBalanceDrifts(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	items, err := h.pointsSvc.ListBalanceDrifts(limit)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取余额异常明细失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(items))
}

type reconcilePointsBalanceRequest struct {
	Remark string `json:"remark"`
}

func (h *AppUserAdminHandler) ReconcilePointsBalance(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("userId"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "无效的用户ID"))
		return
	}
	var req reconcilePointsBalanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	if len([]rune(strings.TrimSpace(req.Remark))) > 120 {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "处理备注不能超过120个字符"))
		return
	}
	result, err := h.pointsSvc.ReconcileBalanceToLatestLedger(uint(id), req.Remark)
	if err != nil {
		h.writeAppUserAdminError(c, err, "校准算力余额失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(result))
}

func (h *AppUserAdminHandler) writeAppUserAdminError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrAppUserNotFound), errors.Is(err, service.ErrUserNotFound):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "C端用户不存在"))
	case errors.Is(err, service.ErrInsufficientPoints):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "算力余额不足"))
	case errors.Is(err, service.ErrInvalidPointsChange):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "无效的算力变动"))
	default:
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, fallback+": "+err.Error()))
	}
}

func parsePointsLedgerFilter(c *gin.Context) (service.PointsLedgerFilter, error) {
	filter := service.PointsLedgerFilter{
		BizType:   c.Query("bizType"),
		BizID:     c.Query("bizId"),
		Direction: c.Query("direction"),
		Keyword:   c.Query("keyword"),
	}
	if raw := strings.TrimSpace(c.Query("userId")); raw != "" {
		id, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			return filter, errors.New("无效的用户ID")
		}
		filter.UserID = uint(id)
	}
	if raw := strings.TrimSpace(c.Query("startAt")); raw != "" {
		t, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			return filter, errors.New("开始时间格式无效")
		}
		filter.StartAt = &t
	}
	if raw := strings.TrimSpace(c.Query("endAt")); raw != "" {
		t, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			return filter, errors.New("结束时间格式无效")
		}
		filter.EndAt = &t
	}
	return filter, nil
}

type appUserAdminDetail struct {
	User          model.AppUser            `json:"user"`
	Points        appUserAdminPoints       `json:"points"`
	Membership    *model.UserMembership    `json:"membership"`
	Stats         appUserAdminStats        `json:"stats"`
	RecentLedgers []model.UserPointsLedger `json:"recentLedgers"`
	RecentOrders  []model.VIPOrder         `json:"recentOrders"`
	RecentTasks   []model.AITask           `json:"recentTasks"`
	RecentAssets  []model.UserAsset        `json:"recentAssets"`
	GeneratedAt   time.Time                `json:"generatedAt"`
}

type appUserAdminPoints struct {
	Balance int64 `json:"balance"`
	Frozen  int64 `json:"frozen"`
}

type appUserAdminStats struct {
	Assets         int64 `json:"assets"`
	Favorites      int64 `json:"favorites"`
	Tasks          int64 `json:"tasks"`
	SucceededTasks int64 `json:"succeededTasks"`
	FailedTasks    int64 `json:"failedTasks"`
	Orders         int64 `json:"orders"`
	PaidOrders     int64 `json:"paidOrders"`
	RevenueCents   int64 `json:"revenueCents"`
}

func (h *AppUserAdminHandler) buildDetail(user model.AppUser) (appUserAdminDetail, error) {
	detail := appUserAdminDetail{
		User:        user,
		GeneratedAt: time.Now(),
	}

	var account model.UserPointsAccount
	err := h.db.Where("user_id = ?", user.ID).First(&account).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return detail, err
	}
	if err == nil {
		detail.Points = appUserAdminPoints{Balance: account.Balance, Frozen: account.Frozen}
	}

	var membership model.UserMembership
	err = h.db.Preload("Plan").
		Where("user_id = ?", user.ID).
		Order("expire_at desc, id desc").
		First(&membership).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return detail, err
	}
	if err == nil {
		detail.Membership = &membership
	}

	if err := h.loadStats(user.ID, &detail.Stats); err != nil {
		return detail, err
	}
	if err := h.db.Where("user_id = ?", user.ID).Order("id desc").Limit(8).Find(&detail.RecentLedgers).Error; err != nil {
		return detail, err
	}
	if err := h.db.Preload("Plan").Where("user_id = ?", user.ID).Order("id desc").Limit(5).Find(&detail.RecentOrders).Error; err != nil {
		return detail, err
	}
	if err := h.db.Where("user_id = ?", user.ID).Order("id desc").Limit(5).Find(&detail.RecentTasks).Error; err != nil {
		return detail, err
	}
	if err := h.db.Where("user_id = ? AND deleted_at IS NULL", user.ID).Order("id desc").Limit(5).Find(&detail.RecentAssets).Error; err != nil {
		return detail, err
	}

	return detail, nil
}

func (h *AppUserAdminHandler) loadStats(userID uint, stats *appUserAdminStats) error {
	if err := h.db.Model(&model.UserAsset{}).Where("user_id = ? AND deleted_at IS NULL", userID).Count(&stats.Assets).Error; err != nil {
		return err
	}
	if err := h.db.Model(&model.UserFavorite{}).Where("user_id = ?", userID).Count(&stats.Favorites).Error; err != nil {
		return err
	}
	if err := h.db.Model(&model.AITask{}).Where("user_id = ?", userID).Count(&stats.Tasks).Error; err != nil {
		return err
	}
	if err := h.db.Model(&model.AITask{}).Where("user_id = ? AND status = ?", userID, model.TaskStatusSucceeded).Count(&stats.SucceededTasks).Error; err != nil {
		return err
	}
	if err := h.db.Model(&model.AITask{}).Where("user_id = ? AND status = ?", userID, model.TaskStatusFailed).Count(&stats.FailedTasks).Error; err != nil {
		return err
	}
	if err := h.db.Model(&model.VIPOrder{}).Where("user_id = ?", userID).Count(&stats.Orders).Error; err != nil {
		return err
	}
	if err := h.db.Model(&model.VIPOrder{}).Where("user_id = ? AND status = ?", userID, model.VIPOrderStatusPaid).Count(&stats.PaidOrders).Error; err != nil {
		return err
	}
	return h.db.Model(&model.VIPOrder{}).
		Where("user_id = ? AND status = ?", userID, model.VIPOrderStatusPaid).
		Select("COALESCE(SUM(amount_cents), 0)").
		Scan(&stats.RevenueCents).Error
}
