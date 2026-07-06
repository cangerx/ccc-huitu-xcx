package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/casbin/casbin/v3"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/service"
)

type SystemUserHandler struct {
	db       *gorm.DB
	enforcer *casbin.Enforcer
	userSvc  *service.UserService
}

func NewSystemUserHandler(db *gorm.DB, enforcer *casbin.Enforcer, userSvc *service.UserService) *SystemUserHandler {
	return &SystemUserHandler{db: db, enforcer: enforcer, userSvc: userSvc}
}

// GetUserList 对应前端 fetchGetUserList，分页+搜索
func (h *SystemUserHandler) GetUserList(c *gin.Context) {
	current, _ := strconv.Atoi(c.DefaultQuery("current", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	if current < 1 {
		current = 1
	}
	if size < 1 {
		size = 10
	}

	query := h.db.Model(&model.User{})
	if v := c.Query("userName"); v != "" {
		query = query.Where("username LIKE ?", "%"+v+"%")
	}
	if v := c.Query("userGender"); v != "" {
		query = query.Where("user_gender = ?", v)
	}
	if v := c.Query("nickName"); v != "" {
		query = query.Where("nickname LIKE ?", "%"+v+"%")
	}
	if v := c.Query("userPhone"); v != "" {
		query = query.Where("user_phone LIKE ?", "%"+v+"%")
	}
	if v := c.Query("userEmail"); v != "" {
		query = query.Where("user_email LIKE ?", "%"+v+"%")
	}
	if v := c.Query("status"); v != "" {
		query = query.Where("status = ?", v)
	}

	var total int64
	query.Count(&total)

	var users []model.User
	query.Order("id desc").Offset((current - 1) * size).Limit(size).Find(&users)

	for i := range users {
		roles, _ := h.enforcer.GetRolesForUser(fmtUint(users[i].ID))
		users[i].Roles = roles
	}

	c.JSON(http.StatusOK, model.Success(gin.H{
		"current": current,
		"size":    size,
		"total":   total,
		"records": users,
	}))
}

type userRequest struct {
	ID         uint     `json:"id"`
	UserName   string   `json:"userName" binding:"required"`
	Password   string   `json:"password"`
	UserGender string   `json:"userGender"`
	NickName   string   `json:"nickName"`
	UserPhone  string   `json:"userPhone"`
	UserEmail  string   `json:"userEmail"`
	Status     string   `json:"status"`
	UserRoles  []string `json:"userRoles"`
}

// AddUser 对应前端 fetchAddUser（写接口，example分支未提供，本次补齐）
func (h *SystemUserHandler) AddUser(c *gin.Context) {
	var req userRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	_, err := h.userSvc.Create(service.CreateUserInput{
		UserName:   req.UserName,
		Password:   req.Password,
		UserGender: req.UserGender,
		NickName:   req.NickName,
		UserPhone:  req.UserPhone,
		UserEmail:  req.UserEmail,
		Status:     req.Status,
		RoleCodes:  req.UserRoles,
	})
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "创建用户失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

// UpdateUser 对应前端 fetchUpdateUser
func (h *SystemUserHandler) UpdateUser(c *gin.Context) {
	var req userRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.ID == 0 {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}

	err := h.userSvc.Update(service.UpdateUserInput{
		ID:         req.ID,
		UserGender: req.UserGender,
		NickName:   req.NickName,
		UserPhone:  req.UserPhone,
		UserEmail:  req.UserEmail,
		Status:     req.Status,
		RoleCodes:  req.UserRoles,
	})
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "更新用户失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

type deleteRequest struct {
	IDs []uint `json:"ids" binding:"required"`
}

// DeleteUser 对应前端 fetchDeleteUser，支持批量
func (h *SystemUserHandler) DeleteUser(c *gin.Context) {
	var req deleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}

	if err := h.userSvc.Delete(req.IDs); err != nil {
		h.writeUserError(c, err, "删除用户失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

type updateUserStatusRequest struct {
	ID     uint   `json:"id" binding:"required"`
	Status string `json:"status" binding:"required"`
}

func (h *SystemUserHandler) UpdateUserStatus(c *gin.Context) {
	var req updateUserStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	if err := h.userSvc.UpdateStatus(req.ID, req.Status); err != nil {
		h.writeUserError(c, err, "更新用户状态失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

type resetUserPasswordRequest struct {
	ID       uint   `json:"id" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *SystemUserHandler) ResetUserPassword(c *gin.Context) {
	var req resetUserPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	if err := h.userSvc.ResetPassword(req.ID, req.Password); err != nil {
		h.writeUserError(c, err, "重置密码失败")
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *SystemUserHandler) writeUserError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrAdminUserNotFound):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "用户不存在"))
	case errors.Is(err, service.ErrInvalidUserStatus):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "无效用户状态"))
	case errors.Is(err, service.ErrLastSuperAdminUser):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "不能删除或禁用最后一个超级管理员"))
	case errors.Is(err, service.ErrPasswordRequired):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "密码不能为空"))
	case errors.Is(err, service.ErrPasswordWeak):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "密码强度不足，需8-64位且同时包含字母和数字"))
	default:
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, fallback+": "+err.Error()))
	}
}
