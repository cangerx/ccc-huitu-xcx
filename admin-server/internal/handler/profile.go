package handler

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/service"
)

type ProfileHandler struct {
	db         *gorm.DB
	pointsSvc  *service.PointsService
	assetSvc   *service.AssetService
	appUserSvc *service.AppUserService
}

func NewProfileHandler(db *gorm.DB) *ProfileHandler {
	return &ProfileHandler{db: db, pointsSvc: service.NewPointsService(db), assetSvc: service.NewAssetService(db), appUserSvc: service.NewAppUserService(db)}
}

type profileUser struct {
	ID       uint   `json:"id"`
	UserName string `json:"userName"`
	NickName string `json:"nickName"`
	Avatar   string `json:"avatar"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
}

type profilePoints struct {
	Balance int64 `json:"balance"`
	Frozen  int64 `json:"frozen"`
}

type profileMembership struct {
	Level    string  `json:"level"`
	ExpireAt *string `json:"expireAt"`
}

type profileStats struct {
	Works     int64 `json:"works"`
	Favorites int64 `json:"favorites"`
	Tasks     int64 `json:"tasks"`
}

type profileSummary struct {
	User       profileUser       `json:"user"`
	Points     profilePoints     `json:"points"`
	Membership profileMembership `json:"membership"`
	Stats      profileStats      `json:"stats"`
}

func (h *ProfileHandler) GetSummary(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)

	appUser, err := h.appUserSvc.GetActive(userID)
	if err != nil {
		h.writeProfileUserError(c, err)
		return
	}

	account, err := h.pointsSvc.GetAccount(userID)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取算力账户失败"))
		return
	}

	var taskCount int64
	if err := h.db.Model(&model.AITask{}).Where("user_id = ?", userID).Count(&taskCount).Error; err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取任务统计失败"))
		return
	}
	assetCount, err := h.assetSvc.CountAssets(userID)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取作品统计失败"))
		return
	}
	favoriteCount, err := h.assetSvc.CountFavorites(userID)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取收藏统计失败"))
		return
	}

	membership := profileMembership{Level: "free", ExpireAt: nil}
	var userMembership model.UserMembership
	err = h.db.Where("user_id = ? AND status = ? AND expire_at > ?", userID, model.MembershipStatusActive, time.Now()).
		Order("expire_at desc").
		First(&userMembership).Error
	if err == nil {
		expireAt := userMembership.ExpireAt.Format(time.RFC3339)
		membership.Level = userMembership.Level
		membership.ExpireAt = &expireAt
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取会员状态失败"))
		return
	}

	c.JSON(http.StatusOK, model.Success(profileSummary{
		User: profileUser{
			ID:       appUser.ID,
			UserName: service.AppUserName(*appUser),
			NickName: appUser.Nickname,
			Avatar:   appUser.Avatar,
			Phone:    appUser.Phone,
			Email:    "",
		},
		Points: profilePoints{
			Balance: account.Balance,
			Frozen:  account.Frozen,
		},
		Membership: membership,
		Stats: profileStats{
			Works:     assetCount,
			Favorites: favoriteCount,
			Tasks:     taskCount,
		},
	}))
}

func (h *ProfileHandler) GetPoints(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)
	if _, err := h.appUserSvc.GetActive(userID); err != nil {
		h.writeProfileUserError(c, err)
		return
	}
	account, err := h.pointsSvc.GetAccount(userID)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取算力账户失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(profilePoints{
		Balance: account.Balance,
		Frozen:  account.Frozen,
	}))
}

func (h *ProfileHandler) GetPointsLedger(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)
	if _, err := h.appUserSvc.GetActive(userID); err != nil {
		h.writeProfileUserError(c, err)
		return
	}
	current, _ := strconv.Atoi(c.DefaultQuery("current", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))

	records, total, err := h.pointsSvc.ListLedger(userID, current, size)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取算力流水失败"))
		return
	}
	c.JSON(http.StatusOK, model.Success(gin.H{
		"current": current,
		"size":    size,
		"total":   total,
		"records": records,
	}))
}

type updateProfileRequest struct {
	NickName string `json:"nickName"`
	Avatar   string `json:"avatar"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
}

func (h *ProfileHandler) UpdateProfile(c *gin.Context) {
	userID := c.GetUint(middlewareUserIDKey)
	var req updateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}

	if _, err := h.appUserSvc.UpdateProfile(userID, req.NickName, req.Avatar, ""); err != nil {
		h.writeProfileUserError(c, err)
		return
	}
	if req.Phone != "" {
		if _, err := h.appUserSvc.BindPhone(userID, req.Phone); err != nil {
			h.writeProfileUserError(c, err)
			return
		}
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *ProfileHandler) writeProfileUserError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrAppUserDisabled):
		c.JSON(http.StatusOK, model.Fail(model.CodeLogout, "账号已被禁用"))
	case errors.Is(err, service.ErrAppUserNotFound):
		c.JSON(http.StatusOK, model.Fail(model.CodeLogout, "用户不存在"))
	default:
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "更新资料失败"))
	}
}
