package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/pkg"
	"ai-xcx-admin/internal/service"
)

type SystemRoleHandler struct {
	db      *gorm.DB
	roleSvc *service.RoleService
}

func NewSystemRoleHandler(db *gorm.DB, roleSvc *service.RoleService) *SystemRoleHandler {
	return &SystemRoleHandler{db: db, roleSvc: roleSvc}
}

// GetRoleList 对应前端 fetchGetRoleList，分页+搜索
func (h *SystemRoleHandler) GetRoleList(c *gin.Context) {
	current, _ := strconv.Atoi(c.DefaultQuery("current", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	if current < 1 {
		current = 1
	}
	if size < 1 {
		size = 10
	}

	query := h.db.Model(&model.Role{})
	if v := c.Query("roleName"); v != "" {
		query = query.Where("role_name LIKE ?", "%"+v+"%")
	}
	if v := c.Query("roleCode"); v != "" {
		query = query.Where("role_code LIKE ?", "%"+v+"%")
	}
	if v := c.Query("status"); v != "" {
		query = query.Where("status = ?", v)
	}

	var total int64
	query.Count(&total)

	var roles []model.Role
	query.Order("id desc").Offset((current - 1) * size).Limit(size).Find(&roles)

	c.JSON(http.StatusOK, model.Success(gin.H{
		"current": current,
		"size":    size,
		"total":   total,
		"records": roles,
	}))
}

// GetAllRoles 对应前端 fetchGetAllRoles，下拉选项用
func (h *SystemRoleHandler) GetAllRoles(c *gin.Context) {
	var roles []model.Role
	h.db.Select("id", "role_name", "role_code").Find(&roles)
	c.JSON(http.StatusOK, model.Success(roles))
}

type roleRequest struct {
	ID       uint   `json:"id"`
	RoleName string `json:"roleName" binding:"required"`
	RoleCode string `json:"roleCode" binding:"required"`
	RoleDesc string `json:"roleDesc"`
	Status   string `json:"status"`
}

// AddRole 对应前端 fetchAddRole
func (h *SystemRoleHandler) AddRole(c *gin.Context) {
	var req roleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}

	role := &model.Role{RoleName: req.RoleName, RoleCode: req.RoleCode, RoleDesc: req.RoleDesc, Status: pkg.StrPtr(req.Status)}
	if err := h.roleSvc.Create(role); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "创建角色失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

// UpdateRole 对应前端 fetchUpdateRole
func (h *SystemRoleHandler) UpdateRole(c *gin.Context) {
	var req roleRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.ID == 0 {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}

	role := &model.Role{ID: req.ID, RoleName: req.RoleName, RoleCode: req.RoleCode, RoleDesc: req.RoleDesc, Status: pkg.StrPtr(req.Status)}
	if err := h.roleSvc.Update(role); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "更新角色失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

// DeleteRole 对应前端 fetchDeleteRole，支持批量
func (h *SystemRoleHandler) DeleteRole(c *gin.Context) {
	var req deleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}

	if err := h.roleSvc.Delete(req.IDs); err != nil {
		if errors.Is(err, service.ErrLastSuperRole) {
			c.JSON(http.StatusOK, model.Fail(model.CodeFail, "不能删除最后一个超级管理员角色"))
			return
		}
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "删除角色失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

// GetMenuTree 对应前端 fetchGetMenuTree，角色-菜单授权弹窗用
func (h *SystemRoleHandler) GetMenuTree(c *gin.Context) {
	var menus []model.Menu
	h.db.Order("`order` asc").Find(&menus)

	tree := buildMenuTree(menus, 0)
	c.JSON(http.StatusOK, model.Success(tree))
}

func (h *SystemRoleHandler) GetRoleMenuIDs(c *gin.Context) {
	roleID, err := strconv.ParseUint(c.Query("roleId"), 10, 64)
	if err != nil || roleID == 0 {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}

	var menuIDs []uint
	h.db.Model(&model.RoleMenu{}).Where("role_id = ?", uint(roleID)).Pluck("menu_id", &menuIDs)
	c.JSON(http.StatusOK, model.Success(menuIDs))
}

func buildMenuTree(menus []model.Menu, parentID uint) []model.MenuTree {
	var result []model.MenuTree
	for _, m := range menus {
		if m.ParentID != parentID {
			continue
		}
		node := model.MenuTree{ID: m.ID, Label: m.MenuName, PID: m.ParentID}
		node.Children = buildMenuTree(menus, m.ID)
		result = append(result, node)
	}
	return result
}

type roleMenuRequest struct {
	RoleID  uint   `json:"roleId" binding:"required"`
	MenuIDs []uint `json:"menuIds"`
}

// SaveRoleMenu 保存角色的菜单授权（新增接口，example分支前端未提供但页面需要）
func (h *SystemRoleHandler) SaveRoleMenu(c *gin.Context) {
	var req roleMenuRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	if err := h.roleSvc.SaveRoleMenu(req.RoleID, req.MenuIDs); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "保存菜单授权失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

// GetAllButtons 对应前端 fetchGetAllButtons，按钮权限树（新增接口，数据源来自 sys_menu_button）
func (h *SystemRoleHandler) GetAllButtons(c *gin.Context) {
	var buttons []model.MenuButton
	h.db.Find(&buttons)
	c.JSON(http.StatusOK, model.Success(buttons))
}

func (h *SystemRoleHandler) GetRoleButtons(c *gin.Context) {
	roleID, err := strconv.ParseUint(c.Query("roleId"), 10, 64)
	if err != nil || roleID == 0 {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}

	var buttons []model.RoleButton
	h.db.Where("role_id = ?", uint(roleID)).Find(&buttons)
	c.JSON(http.StatusOK, model.Success(buttons))
}

type roleButtonRequest struct {
	RoleID  uint `json:"roleId" binding:"required"`
	Buttons []struct {
		MenuID     uint   `json:"menuId"`
		ButtonCode string `json:"buttonCode"`
	} `json:"buttons"`
}

// SaveRoleButton 保存角色的按钮授权（新增接口）
func (h *SystemRoleHandler) SaveRoleButton(c *gin.Context) {
	var req roleButtonRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}

	inputs := make([]service.RoleButtonInput, 0, len(req.Buttons))
	for _, b := range req.Buttons {
		inputs = append(inputs, service.RoleButtonInput{MenuID: b.MenuID, ButtonCode: b.ButtonCode})
	}

	if err := h.roleSvc.SaveRoleButton(req.RoleID, inputs); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "保存按钮授权失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}
