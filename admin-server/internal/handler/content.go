package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/service"
	"ai-xcx-admin/internal/worker"
)

type ContentHandler struct {
	db       *gorm.DB
	enqueuer *worker.Enqueuer
}

func NewContentHandler(db *gorm.DB, enqueuer ...*worker.Enqueuer) *ContentHandler {
	var q *worker.Enqueuer
	if len(enqueuer) > 0 {
		q = enqueuer[0]
	}
	return &ContentHandler{db: db, enqueuer: q}
}

type pageResult struct {
	Current int   `json:"current"`
	Size    int   `json:"size"`
	Total   int64 `json:"total"`
	Records any   `json:"records"`
}

func paginate(c *gin.Context) (int, int) {
	current, _ := strconv.Atoi(c.DefaultQuery("current", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	if current < 1 {
		current = 1
	}
	if size < 1 {
		size = 10
	}
	return current, size
}

func intQueryInRange(c *gin.Context, key string, fallback, minValue, maxValue int) int {
	value, err := strconv.Atoi(c.Query(key))
	if err != nil {
		value = fallback
	}
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}

func boolQuery(v string) (bool, bool) {
	if v == "" {
		return false, false
	}
	switch strings.ToLower(v) {
	case "1", "true", "yes", "on":
		return true, true
	case "0", "false", "no", "off":
		return false, true
	default:
		return false, false
	}
}

func boolQueryAny(c *gin.Context, keys ...string) (bool, bool) {
	for _, key := range keys {
		if value, ok := boolQuery(c.Query(key)); ok {
			return value, true
		}
	}
	return false, false
}

func moneyString(cents int64) string {
	if cents%100 == 0 {
		return fmt.Sprintf("%d", cents/100)
	}
	value := fmt.Sprintf("%d.%02d", cents/100, cents%100)
	value = strings.TrimRight(value, "0")
	value = strings.TrimRight(value, ".")
	return value
}

func commaSplit(src string) []string {
	if strings.TrimSpace(src) == "" {
		return nil
	}
	parts := strings.Split(src, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}

func commaJoin(values []string) string {
	filtered := make([]string, 0, len(values))
	for _, v := range values {
		v = strings.TrimSpace(v)
		if v != "" {
			filtered = append(filtered, v)
		}
	}
	return strings.Join(filtered, ",")
}

// -------------------- Tool --------------------

type toolCategoryRequest struct {
	ID      uint   `json:"id"`
	Name    string `json:"name" binding:"required"`
	Code    string `json:"code" binding:"required"`
	Sort    int    `json:"sort"`
	Enabled bool   `json:"enabled"`
}

type toolRequest struct {
	ID                 uint   `json:"id"`
	CategoryID         uint   `json:"categoryId"`
	CategoryCode       string `json:"categoryCode"`
	ToolKey            string `json:"key" binding:"required"`
	Label              string `json:"label" binding:"required"`
	Icon               string `json:"icon"`
	CoverURL           string `json:"coverUrl"`
	Bg                 string `json:"bg"`
	Preview            string `json:"preview"`
	Art                string `json:"art"`
	URL                string `json:"url"`
	Type               string `json:"type"`
	Description        string `json:"description"`
	IntroTitle         string `json:"introTitle"`
	IntroContent       string `json:"introContent"`
	ParamsSchema       string `json:"paramsSchema"`
	CostPoints         int64  `json:"costPoints"`
	Sort               int    `json:"sort"`
	IsHot              bool   `json:"isHot"`
	IsNew              bool   `json:"new"`
	IsHD               bool   `json:"hd"`
	VIPOnly            bool   `json:"vipOnly"`
	RequiredMemberType string `json:"requiredMemberType"`
	Status             string `json:"status"`
}

func (h *ContentHandler) GetToolCategoryList(c *gin.Context) {
	var records []model.AppToolCategory
	query := h.db.Model(&model.AppToolCategory{})
	if v := c.Query("name"); v != "" {
		query = query.Where("name LIKE ?", "%"+v+"%")
	}
	if v := c.Query("code"); v != "" {
		query = query.Where("code LIKE ?", "%"+v+"%")
	}
	if v, ok := boolQueryAny(c, "enabled"); ok {
		query = query.Where("enabled = ?", v)
	}
	query.Order("sort_order asc, id desc").Find(&records)
	c.JSON(http.StatusOK, model.Success(records))
}

func (h *ContentHandler) AddToolCategory(c *gin.Context) {
	var req toolCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	category := model.AppToolCategory{Name: req.Name, Code: req.Code, Sort: req.Sort, Enabled: req.Enabled}
	if err := h.db.Create(&category).Error; err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "创建工具分类失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *ContentHandler) UpdateToolCategory(c *gin.Context) {
	var req toolCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.ID == 0 {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	var current model.AppToolCategory
	if err := h.db.First(&current, req.ID).Error; err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "工具分类不存在"))
		return
	}
	updates := map[string]any{
		"name":       req.Name,
		"code":       req.Code,
		"sort_order": req.Sort,
		"enabled":    req.Enabled,
	}
	err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.AppToolCategory{}).Where("id = ?", req.ID).Updates(updates).Error; err != nil {
			return err
		}
		if current.Code != req.Code {
			return tx.Model(&model.AppTool{}).Where("category_id = ?", req.ID).Update("category_code", req.Code).Error
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "更新工具分类失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *ContentHandler) GetToolList(c *gin.Context) {
	current, size := paginate(c)
	query := h.db.Model(&model.AppTool{})
	if v := c.Query("key"); v != "" {
		query = query.Where("tool_key LIKE ?", "%"+v+"%")
	}
	if v := c.Query("label"); v != "" {
		query = query.Where("label LIKE ?", "%"+v+"%")
	}
	if v := c.Query("type"); v != "" {
		query = query.Where("type = ?", v)
	}
	if v := c.Query("categoryCode"); v != "" {
		query = query.Where("category_code = ?", v)
	}
	if v := c.Query("status"); v != "" {
		query = query.Where("status = ?", v)
	}
	if v, ok := boolQueryAny(c, "vipOnly"); ok {
		query = query.Where("vip_only = ?", v)
	}
	if v, ok := boolQueryAny(c, "isHot"); ok {
		query = query.Where("is_hot = ?", v)
	}
	if v, ok := boolQueryAny(c, "new", "isNew"); ok {
		query = query.Where("is_new = ?", v)
	}

	var total int64
	query.Count(&total)

	var records []model.AppTool
	query.Order("sort_order asc, id desc").Offset((current - 1) * size).Limit(size).Find(&records)

	c.JSON(http.StatusOK, model.Success(pageResult{Current: current, Size: size, Total: total, Records: records}))
}

func (h *ContentHandler) GetPublicTools(c *gin.Context) {
	var records []model.AppTool
	query := h.db.Where("status = ?", model.ContentStatusEnabled)
	if v := c.Query("categoryCode"); v != "" {
		query = query.Where("category_code = ?", v)
	}
	query.Order("sort_order asc, id desc").Find(&records)
	var categories []model.AppToolCategory
	h.db.Where("enabled = ?", true).Order("sort_order asc, id desc").Find(&categories)
	c.JSON(http.StatusOK, model.Success(gin.H{"categories": categories, "records": records}))
}

func (h *ContentHandler) GetPublicToolDetail(c *gin.Context) {
	code := strings.TrimSpace(c.Param("code"))
	if code == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "工具不存在"))
		return
	}
	var tool model.AppTool
	err := h.db.Where("tool_key = ? AND status = ?", code, model.ContentStatusEnabled).First(&tool).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusOK, model.Fail(model.CodeFail, "工具不存在"))
			return
		}
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取工具失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(tool))
}

func (h *ContentHandler) AddTool(c *gin.Context) {
	var req toolRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	categoryID, categoryCode, err := h.resolveToolCategory(req.CategoryID, req.CategoryCode)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, err.Error()))
		return
	}

	tool := model.AppTool{
		CategoryID:         categoryID,
		CategoryCode:       categoryCode,
		ToolKey:            req.ToolKey,
		Label:              req.Label,
		Icon:               req.Icon,
		CoverURL:           req.CoverURL,
		Bg:                 req.Bg,
		Preview:            req.Preview,
		Art:                req.Art,
		URL:                req.URL,
		Type:               req.Type,
		Description:        req.Description,
		IntroTitle:         req.IntroTitle,
		IntroContent:       req.IntroContent,
		ParamsSchema:       req.ParamsSchema,
		CostPoints:         req.CostPoints,
		Sort:               req.Sort,
		IsHot:              req.IsHot,
		IsNew:              req.IsNew,
		IsHD:               req.IsHD,
		VIPOnly:            req.VIPOnly,
		RequiredMemberType: strings.TrimSpace(req.RequiredMemberType),
		Status:             req.Status,
	}
	if tool.Status == "" {
		tool.Status = model.ContentStatusEnabled
	}

	if err := h.db.Create(&tool).Error; err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "创建工具失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *ContentHandler) UpdateTool(c *gin.Context) {
	var req toolRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.ID == 0 {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	categoryID, categoryCode, err := h.resolveToolCategory(req.CategoryID, req.CategoryCode)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, err.Error()))
		return
	}

	updates := map[string]any{
		"category_id":          categoryID,
		"category_code":        categoryCode,
		"tool_key":             req.ToolKey,
		"label":                req.Label,
		"icon":                 req.Icon,
		"cover_url":            req.CoverURL,
		"bg":                   req.Bg,
		"preview":              req.Preview,
		"art":                  req.Art,
		"url":                  req.URL,
		"type":                 req.Type,
		"description":          req.Description,
		"intro_title":          req.IntroTitle,
		"intro_content":        req.IntroContent,
		"params_schema":        req.ParamsSchema,
		"cost_points":          req.CostPoints,
		"sort_order":           req.Sort,
		"is_hot":               req.IsHot,
		"is_new":               req.IsNew,
		"is_hd":                req.IsHD,
		"vip_only":             req.VIPOnly,
		"required_member_type": strings.TrimSpace(req.RequiredMemberType),
		"status":               req.Status,
	}
	if updates["status"] == "" {
		updates["status"] = model.ContentStatusEnabled
	}
	if err := h.db.Model(&model.AppTool{}).Where("id = ?", req.ID).Updates(updates).Error; err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "更新工具失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *ContentHandler) resolveToolCategory(categoryID uint, categoryCode string) (uint, string, error) {
	categoryCode = strings.TrimSpace(categoryCode)
	if categoryID == 0 && categoryCode == "" {
		return 0, "", nil
	}

	var category model.AppToolCategory
	query := h.db.Model(&model.AppToolCategory{})
	var err error
	if categoryID > 0 {
		err = query.Where("id = ?", categoryID).First(&category).Error
	} else {
		err = query.Where("code = ?", categoryCode).First(&category).Error
	}
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, "", errors.New("工具分类不存在")
		}
		return 0, "", err
	}
	if categoryCode != "" && category.Code != categoryCode {
		return 0, "", errors.New("分类ID与分类编码不一致")
	}
	return category.ID, category.Code, nil
}

func (h *ContentHandler) DeleteTool(c *gin.Context) {
	var req deleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	if err := h.db.Delete(&model.AppTool{}, req.IDs).Error; err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "删除工具失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

// -------------------- Template --------------------

type templateRequest struct {
	ID                 uint     `json:"id"`
	CategoryID         uint     `json:"categoryId"`
	CategoryCode       string   `json:"categoryCode"`
	TemplateKey        string   `json:"key" binding:"required"`
	Title              string   `json:"title" binding:"required"`
	Category           string   `json:"category"`
	Tone               string   `json:"tone"`
	Variant            string   `json:"variant"`
	CoverURL           string   `json:"coverUrl"`
	PreviewURLs        string   `json:"previewUrls"`
	TaskType           string   `json:"taskType"`
	PromptTemplate     string   `json:"promptTemplate"`
	MaterialSchema     string   `json:"materialSchema"`
	Tags               []string `json:"tags"`
	IsFree             bool     `json:"free"`
	VIPOnly            bool     `json:"vipOnly"`
	RequiredMemberType string   `json:"requiredMemberType"`
	UseCount           int64    `json:"useCount"`
	Sort               int      `json:"sort"`
	Status             string   `json:"status"`
}

type useTemplateRequest struct {
	Prompt   string         `json:"prompt"`
	Extra    map[string]any `json:"extra"`
	AssetIDs []uint         `json:"assetIds"`
}

type templateMaterialRequirement struct {
	Required bool
	Min      int
	Max      int
	Label    string
}

func (h *ContentHandler) GetTemplateCategoryList(c *gin.Context) {
	var records []model.AppTemplateCategory
	query := h.db.Model(&model.AppTemplateCategory{})
	if v := c.Query("name"); v != "" {
		query = query.Where("name LIKE ?", "%"+v+"%")
	}
	if v := c.Query("code"); v != "" {
		query = query.Where("code LIKE ?", "%"+v+"%")
	}
	if v, ok := boolQueryAny(c, "enabled"); ok {
		query = query.Where("enabled = ?", v)
	}
	query.Order("sort_order asc, id desc").Find(&records)
	c.JSON(http.StatusOK, model.Success(records))
}

func (h *ContentHandler) AddTemplateCategory(c *gin.Context) {
	var req toolCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	category := model.AppTemplateCategory{Name: req.Name, Code: req.Code, Sort: req.Sort, Enabled: req.Enabled}
	if err := h.db.Create(&category).Error; err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "创建模板分类失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *ContentHandler) UpdateTemplateCategory(c *gin.Context) {
	var req toolCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.ID == 0 {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	var current model.AppTemplateCategory
	if err := h.db.First(&current, req.ID).Error; err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "模板分类不存在"))
		return
	}
	updates := map[string]any{
		"name":       req.Name,
		"code":       req.Code,
		"sort_order": req.Sort,
		"enabled":    req.Enabled,
	}
	err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.AppTemplateCategory{}).Where("id = ?", req.ID).Updates(updates).Error; err != nil {
			return err
		}
		if current.Code != req.Code {
			return tx.Model(&model.AppTemplate{}).Where("category_id = ?", req.ID).Update("category_code", req.Code).Error
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "更新模板分类失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *ContentHandler) GetTemplateList(c *gin.Context) {
	current, size := paginate(c)
	query := h.db.Model(&model.AppTemplate{})
	if v := c.Query("key"); v != "" {
		query = query.Where("template_key LIKE ?", "%"+v+"%")
	}
	if v := c.Query("title"); v != "" {
		query = query.Where("title LIKE ?", "%"+v+"%")
	}
	if v := c.Query("category"); v != "" {
		query = query.Where("category = ?", v)
	}
	if v := c.Query("categoryCode"); v != "" {
		query = query.Where("category_code = ?", v)
	}
	if v := c.Query("tag"); v != "" {
		query = query.Where("tags LIKE ?", "%"+v+"%")
	}
	if v := c.Query("keyword"); v != "" {
		kw := "%" + v + "%"
		query = query.Where("title LIKE ? OR template_key LIKE ? OR tags LIKE ?", kw, kw, kw)
	}
	if v := c.Query("status"); v != "" {
		query = query.Where("status = ?", v)
	}
	if v, ok := boolQueryAny(c, "free", "isFree"); ok {
		query = query.Where("is_free = ?", v)
	}
	if v, ok := boolQueryAny(c, "vipOnly"); ok {
		query = query.Where("vip_only = ?", v)
	}

	var total int64
	query.Count(&total)

	var records []model.AppTemplate
	query.Order("sort_order asc, id desc").Offset((current - 1) * size).Limit(size).Find(&records)

	c.JSON(http.StatusOK, model.Success(pageResult{Current: current, Size: size, Total: total, Records: records}))
}

func (h *ContentHandler) GetPublicTemplates(c *gin.Context) {
	var records []model.AppTemplate
	query := h.db.Where("status = ?", model.ContentStatusEnabled)
	if v := c.Query("category"); v != "" {
		query = query.Where("category = ?", v)
	}
	if v := c.Query("categoryCode"); v != "" {
		query = query.Where("category_code = ?", v)
	}
	if v := c.Query("tag"); v != "" {
		query = query.Where("tags LIKE ?", "%"+v+"%")
	}
	if v := c.Query("keyword"); v != "" {
		kw := "%" + v + "%"
		query = query.Where("title LIKE ? OR template_key LIKE ? OR tags LIKE ?", kw, kw, kw)
	}
	if v, ok := boolQueryAny(c, "free", "isFree"); ok {
		query = query.Where("is_free = ?", v)
	}
	if v, ok := boolQueryAny(c, "vipOnly"); ok {
		query = query.Where("vip_only = ?", v)
	}
	query.Order("sort_order asc, id desc").Find(&records)

	type publicTemplate struct {
		ID                 uint     `json:"id"`
		CategoryID         uint     `json:"categoryId"`
		CategoryCode       string   `json:"categoryCode"`
		Key                string   `json:"key"`
		Title              string   `json:"title"`
		Category           string   `json:"category,omitempty"`
		Tone               string   `json:"tone"`
		Variant            string   `json:"variant"`
		CoverURL           string   `json:"coverUrl,omitempty"`
		PreviewURLs        string   `json:"previewUrls,omitempty"`
		TaskType           string   `json:"taskType"`
		PromptTemplate     string   `json:"promptTemplate,omitempty"`
		MaterialSchema     string   `json:"materialSchema,omitempty"`
		Tags               []string `json:"tags,omitempty"`
		Free               bool     `json:"free"`
		VIPOnly            bool     `json:"vipOnly"`
		RequiredMemberType string   `json:"requiredMemberType"`
		UseCount           int64    `json:"useCount"`
		Sort               int      `json:"sort"`
		Status             string   `json:"status"`
	}

	result := make([]publicTemplate, 0, len(records))
	for _, tpl := range records {
		result = append(result, publicTemplate{
			ID:                 tpl.ID,
			CategoryID:         tpl.CategoryID,
			CategoryCode:       tpl.CategoryCode,
			Key:                tpl.TemplateKey,
			Title:              tpl.Title,
			Category:           tpl.Category,
			Tone:               tpl.Tone,
			Variant:            tpl.Variant,
			CoverURL:           tpl.CoverURL,
			PreviewURLs:        tpl.PreviewURLs,
			TaskType:           tpl.TaskType,
			PromptTemplate:     tpl.PromptTemplate,
			MaterialSchema:     tpl.MaterialSchema,
			Tags:               commaSplit(tpl.Tags),
			Free:               tpl.IsFree,
			VIPOnly:            tpl.VIPOnly,
			RequiredMemberType: tpl.RequiredMemberType,
			UseCount:           tpl.UseCount,
			Sort:               tpl.Sort,
			Status:             tpl.Status,
		})
	}
	var categories []model.AppTemplateCategory
	h.db.Where("enabled = ?", true).Order("sort_order asc, id desc").Find(&categories)
	c.JSON(http.StatusOK, model.Success(gin.H{"categories": categories, "records": result}))
}

func (h *ContentHandler) GetPublicTemplateDetail(c *gin.Context) {
	code := strings.TrimSpace(c.Param("code"))
	if code == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "模板不存在"))
		return
	}
	var tpl model.AppTemplate
	err := h.db.Where("template_key = ? AND status = ?", code, model.ContentStatusEnabled).First(&tpl).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusOK, model.Fail(model.CodeFail, "模板不存在"))
			return
		}
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取模板失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(publicTemplateDTO(tpl)))
}

func (h *ContentHandler) UsePublicTemplate(c *gin.Context) {
	code := strings.TrimSpace(c.Param("code"))
	if code == "" {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "模板不存在"))
		return
	}
	var req useTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	var tpl model.AppTemplate
	err := h.db.Where("template_key = ? AND status = ?", code, model.ContentStatusEnabled).First(&tpl).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusOK, model.Fail(model.CodeFail, "模板不存在"))
			return
		}
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取模板失败: "+err.Error()))
		return
	}

	userID := c.GetUint(middlewareUserIDKey)
	if tpl.VIPOnly || strings.TrimSpace(tpl.RequiredMemberType) != "" {
		ok, err := h.hasMembershipLevel(userID, tpl.RequiredMemberType)
		if err != nil {
			c.JSON(http.StatusOK, model.Fail(model.CodeFail, "读取会员状态失败: "+err.Error()))
			return
		}
		if !ok {
			c.JSON(http.StatusOK, model.Fail(model.CodeFail, membershipRequiredMessage("模板", tpl.RequiredMemberType)))
			return
		}
	}
	assetIDs, err := normalizeTemplateAssetIDs(req.AssetIDs)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, err.Error()))
		return
	}
	if err := validateTemplateMaterialAssets(tpl.MaterialSchema, assetIDs); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, err.Error()))
		return
	}
	if err := h.validateTemplateAssetOwnership(userID, assetIDs); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, err.Error()))
		return
	}

	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" {
		prompt = strings.TrimSpace(tpl.Title)
	}
	finalPrompt := buildTemplatePrompt(tpl, prompt)
	taskType := strings.TrimSpace(tpl.TaskType)
	if taskType == "" {
		taskType = model.TaskTypeTextGen
	}
	cost := taskCost[taskType]
	taskSvc := service.NewAITaskService(h.db)
	task, err := taskSvc.Submit(service.SubmitInput{
		UserID:   userID,
		ToolCode: "template:" + tpl.TemplateKey,
		TaskType: taskType,
		Prompt:   finalPrompt,
		Extra: map[string]any{
			"templateCode": tpl.TemplateKey,
			"templateId":   tpl.ID,
			"userPrompt":   prompt,
			"assetIds":     assetIDs,
		},
		AssetIDs: assetIDs,
		Cost:     cost,
	})
	if err != nil {
		writeContentAIError(c, err, "使用模板失败")
		return
	}

	err = h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&model.AppTemplateUsage{TemplateID: tpl.ID, UserID: userID, TaskID: task.ID}).Error; err != nil {
			return err
		}
		return tx.Model(&model.AppTemplate{}).Where("id = ?", tpl.ID).UpdateColumn("use_count", gorm.Expr("use_count + ?", 1)).Error
	})
	if err != nil {
		_ = taskSvc.MarkFailedAndRefund(task.ID, "模板使用记录失败: "+err.Error())
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "记录模板使用失败，算力已退还"))
		return
	}
	if h.enqueuer != nil {
		if err := h.enqueuer.EnqueueAIGenerate(task.ID); err != nil {
			_ = taskSvc.MarkFailedAndRefund(task.ID, "任务入队失败: "+err.Error())
			_ = taskSvc.RecordEvent(task.ID, "enqueue_failed", "任务入队失败", map[string]any{"error": err.Error()})
			c.JSON(http.StatusOK, model.Fail(model.CodeFail, "任务入队失败，算力已退还"))
			return
		}
		_ = taskSvc.RecordEvent(task.ID, "enqueued", "任务已入队", nil)
	}
	c.JSON(http.StatusOK, model.Success(gin.H{"taskId": task.ID, "task": task}))
}

func (h *ContentHandler) AddTemplate(c *gin.Context) {
	var req templateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	categoryID, categoryCode, categoryName, err := h.resolveTemplateCategory(req.CategoryID, req.CategoryCode, req.Category)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, err.Error()))
		return
	}
	if err := validateTemplateMaterialSchemaText(req.MaterialSchema); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, err.Error()))
		return
	}

	tpl := model.AppTemplate{
		CategoryID:         categoryID,
		CategoryCode:       categoryCode,
		TemplateKey:        req.TemplateKey,
		Title:              req.Title,
		Category:           categoryName,
		Tone:               req.Tone,
		Variant:            req.Variant,
		CoverURL:           req.CoverURL,
		PreviewURLs:        req.PreviewURLs,
		TaskType:           req.TaskType,
		PromptTemplate:     req.PromptTemplate,
		MaterialSchema:     strings.TrimSpace(req.MaterialSchema),
		Tags:               commaJoin(req.Tags),
		IsFree:             req.IsFree,
		VIPOnly:            req.VIPOnly,
		RequiredMemberType: strings.TrimSpace(req.RequiredMemberType),
		UseCount:           req.UseCount,
		Sort:               req.Sort,
		Status:             req.Status,
	}
	if tpl.Status == "" {
		tpl.Status = model.ContentStatusEnabled
	}
	if tpl.TaskType == "" {
		tpl.TaskType = model.TaskTypeTextGen
	}
	if err := h.db.Create(&tpl).Error; err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "创建模板失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *ContentHandler) UpdateTemplate(c *gin.Context) {
	var req templateRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.ID == 0 {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	categoryID, categoryCode, categoryName, err := h.resolveTemplateCategory(req.CategoryID, req.CategoryCode, req.Category)
	if err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, err.Error()))
		return
	}
	if err := validateTemplateMaterialSchemaText(req.MaterialSchema); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, err.Error()))
		return
	}
	if req.TaskType == "" {
		req.TaskType = model.TaskTypeTextGen
	}

	updates := map[string]any{
		"category_id":          categoryID,
		"category_code":        categoryCode,
		"template_key":         req.TemplateKey,
		"title":                req.Title,
		"category":             categoryName,
		"tone":                 req.Tone,
		"variant":              req.Variant,
		"cover_url":            req.CoverURL,
		"preview_urls":         req.PreviewURLs,
		"task_type":            req.TaskType,
		"prompt_template":      req.PromptTemplate,
		"material_schema":      strings.TrimSpace(req.MaterialSchema),
		"tags":                 commaJoin(req.Tags),
		"is_free":              req.IsFree,
		"vip_only":             req.VIPOnly,
		"required_member_type": strings.TrimSpace(req.RequiredMemberType),
		"use_count":            req.UseCount,
		"sort_order":           req.Sort,
		"status":               req.Status,
	}
	if updates["status"] == "" {
		updates["status"] = model.ContentStatusEnabled
	}
	if err := h.db.Model(&model.AppTemplate{}).Where("id = ?", req.ID).Updates(updates).Error; err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "更新模板失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *ContentHandler) DeleteTemplate(c *gin.Context) {
	var req deleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	if err := h.db.Delete(&model.AppTemplate{}, req.IDs).Error; err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "删除模板失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func publicTemplateDTO(tpl model.AppTemplate) gin.H {
	return gin.H{
		"id":                 tpl.ID,
		"categoryId":         tpl.CategoryID,
		"categoryCode":       tpl.CategoryCode,
		"key":                tpl.TemplateKey,
		"title":              tpl.Title,
		"category":           tpl.Category,
		"tone":               tpl.Tone,
		"variant":            tpl.Variant,
		"coverUrl":           tpl.CoverURL,
		"previewUrls":        tpl.PreviewURLs,
		"taskType":           tpl.TaskType,
		"promptTemplate":     tpl.PromptTemplate,
		"materialSchema":     tpl.MaterialSchema,
		"tags":               commaSplit(tpl.Tags),
		"free":               tpl.IsFree,
		"vipOnly":            tpl.VIPOnly,
		"requiredMemberType": tpl.RequiredMemberType,
		"useCount":           tpl.UseCount,
		"sort":               tpl.Sort,
		"status":             tpl.Status,
		"createTime":         tpl.CreatedAt,
		"updateTime":         tpl.UpdatedAt,
	}
}

func (h *ContentHandler) resolveTemplateCategory(categoryID uint, categoryCode, categoryName string) (uint, string, string, error) {
	categoryCode = strings.TrimSpace(categoryCode)
	categoryName = strings.TrimSpace(categoryName)
	if categoryID == 0 && categoryCode == "" {
		return 0, "", categoryName, nil
	}

	var category model.AppTemplateCategory
	query := h.db.Model(&model.AppTemplateCategory{})
	var err error
	if categoryID > 0 {
		err = query.Where("id = ?", categoryID).First(&category).Error
	} else {
		err = query.Where("code = ?", categoryCode).First(&category).Error
	}
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, "", "", errors.New("模板分类不存在")
		}
		return 0, "", "", err
	}
	if categoryCode != "" && category.Code != categoryCode {
		return 0, "", "", errors.New("分类ID与分类编码不一致")
	}
	if categoryName == "" {
		categoryName = category.Name
	}
	return category.ID, category.Code, categoryName, nil
}

func (h *ContentHandler) hasActiveMembership(userID uint) (bool, error) {
	return service.NewVIPService(h.db, nil).HasActiveMembership(userID, time.Now())
}

func (h *ContentHandler) hasMembershipLevel(userID uint, requiredMemberType string) (bool, error) {
	return service.NewVIPService(h.db, nil).HasMembershipLevel(userID, requiredMemberType, time.Now())
}

func membershipRequiredMessage(resource, requiredMemberType string) string {
	requiredMemberType = strings.TrimSpace(requiredMemberType)
	if requiredMemberType == "" {
		return "该" + resource + "仅会员可用"
	}
	return "该" + resource + "需要 " + requiredMemberType + " 及以上会员"
}

func buildTemplatePrompt(tpl model.AppTemplate, userPrompt string) string {
	base := strings.TrimSpace(tpl.PromptTemplate)
	if base == "" {
		return userPrompt
	}
	if strings.Contains(base, "{{prompt}}") {
		return strings.ReplaceAll(base, "{{prompt}}", userPrompt)
	}
	if userPrompt == "" {
		return base
	}
	return base + "\n\n用户需求：" + userPrompt
}

func writeContentAIError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrInsufficientPoints):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "算力余额不足"))
	case errors.Is(err, service.ErrInvalidTaskType):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "无效的任务类型"))
	case errors.Is(err, service.ErrUserNotFound):
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "用户不存在"))
	default:
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, fallback+": "+err.Error()))
	}
}

// -------------------- VIP Plan --------------------

type vipPlanRequest struct {
	ID                  uint     `json:"id"`
	PlanKey             string   `json:"key" binding:"required"`
	Name                string   `json:"name" binding:"required"`
	MemberType          string   `json:"memberType"`
	PriceCents          int64    `json:"priceCents"`
	OriginalPriceCents  int64    `json:"originalPriceCents"`
	DurationDays        int      `json:"durationDays"`
	Points              int64    `json:"points"`
	UnitLabel           string   `json:"unit"`
	Tag                 string   `json:"tag"`
	TrialDays           int      `json:"trialDays"`
	TrialPriceCents     int64    `json:"trialPriceCents"`
	AutoRenewPriceCents int64    `json:"autoRenewPriceCents"`
	Benefits            []string `json:"benefits"`
	Sort                int      `json:"sort"`
	Status              string   `json:"status"`
}

func (h *ContentHandler) GetVIPPlanList(c *gin.Context) {
	current, size := paginate(c)
	query := h.db.Model(&model.VIPPlan{})
	if v := c.Query("key"); v != "" {
		query = query.Where("plan_key LIKE ?", "%"+v+"%")
	}
	if v := c.Query("name"); v != "" {
		query = query.Where("name LIKE ?", "%"+v+"%")
	}
	if v := c.Query("memberType"); v != "" {
		query = query.Where("member_type = ?", v)
	}
	if v := c.Query("status"); v != "" {
		query = query.Where("status = ?", v)
	}

	var total int64
	query.Count(&total)

	var records []model.VIPPlan
	query.Order("sort_order asc, id desc").Offset((current - 1) * size).Limit(size).Find(&records)

	c.JSON(http.StatusOK, model.Success(pageResult{Current: current, Size: size, Total: total, Records: records}))
}

func (h *ContentHandler) GetPublicVIPPlans(c *gin.Context) {
	var records []model.VIPPlan
	h.db.Where("status = ?", model.ContentStatusEnabled).Order("sort_order asc, id asc").Find(&records)

	type publicVIPPlan struct {
		ID                  uint     `json:"id"`
		Key                 string   `json:"key"`
		Name                string   `json:"name"`
		MemberType          string   `json:"memberType"`
		Price               string   `json:"price"`
		Original            string   `json:"original"`
		Unit                string   `json:"unit"`
		Tag                 string   `json:"tag,omitempty"`
		TrialDays           int      `json:"trialDays,omitempty"`
		TrialPrice          string   `json:"trialPrice,omitempty"`
		AutoRenewPrice      string   `json:"autoRenewPrice,omitempty"`
		Benefits            []string `json:"benefits,omitempty"`
		Points              int64    `json:"points,omitempty"`
		DurationDays        int      `json:"durationDays,omitempty"`
		PriceCents          int64    `json:"priceCents,omitempty"`
		OriginalPriceCents  int64    `json:"originalPriceCents,omitempty"`
		TrialPriceCents     int64    `json:"trialPriceCents,omitempty"`
		AutoRenewPriceCents int64    `json:"autoRenewPriceCents,omitempty"`
	}

	result := make([]publicVIPPlan, 0, len(records))
	for _, plan := range records {
		item := publicVIPPlan{
			ID:                  plan.ID,
			Key:                 plan.PlanKey,
			Name:                plan.Name,
			MemberType:          plan.MemberType,
			Price:               moneyString(plan.PriceCents),
			Original:            "原价¥" + moneyString(plan.OriginalPriceCents),
			Unit:                plan.UnitLabel,
			Tag:                 plan.Tag,
			TrialDays:           plan.TrialDays,
			Benefits:            plan.Benefits,
			Points:              plan.Points,
			DurationDays:        plan.DurationDays,
			PriceCents:          plan.PriceCents,
			OriginalPriceCents:  plan.OriginalPriceCents,
			TrialPriceCents:     plan.TrialPriceCents,
			AutoRenewPriceCents: plan.AutoRenewPriceCents,
		}
		if plan.TrialPriceCents > 0 {
			item.TrialPrice = moneyString(plan.TrialPriceCents)
		}
		if plan.AutoRenewPriceCents > 0 {
			item.AutoRenewPrice = moneyString(plan.AutoRenewPriceCents)
		}
		result = append(result, item)
	}

	c.JSON(http.StatusOK, model.Success(result))
}

func (h *ContentHandler) AddVIPPlan(c *gin.Context) {
	var req vipPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}

	plan := model.VIPPlan{
		PlanKey:             req.PlanKey,
		Name:                req.Name,
		MemberType:          req.MemberType,
		PriceCents:          req.PriceCents,
		OriginalPriceCents:  req.OriginalPriceCents,
		DurationDays:        req.DurationDays,
		Points:              req.Points,
		UnitLabel:           req.UnitLabel,
		Tag:                 req.Tag,
		TrialDays:           req.TrialDays,
		TrialPriceCents:     req.TrialPriceCents,
		AutoRenewPriceCents: req.AutoRenewPriceCents,
		BenefitsJSON:        `[]`,
		Sort:                req.Sort,
		Status:              req.Status,
	}
	if len(req.Benefits) > 0 {
		raw, _ := json.Marshal(req.Benefits)
		plan.BenefitsJSON = string(raw)
	}
	if plan.Status == "" {
		plan.Status = model.ContentStatusEnabled
	}
	if err := h.db.Create(&plan).Error; err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "创建会员套餐失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *ContentHandler) UpdateVIPPlan(c *gin.Context) {
	var req vipPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.ID == 0 {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}

	benefitsJSON := `[]`
	if len(req.Benefits) > 0 {
		raw, _ := json.Marshal(req.Benefits)
		benefitsJSON = string(raw)
	}

	updates := map[string]any{
		"plan_key":               req.PlanKey,
		"name":                   req.Name,
		"member_type":            req.MemberType,
		"price_cents":            req.PriceCents,
		"original_price_cents":   req.OriginalPriceCents,
		"duration_days":          req.DurationDays,
		"points":                 req.Points,
		"unit_label":             req.UnitLabel,
		"tag":                    req.Tag,
		"trial_days":             req.TrialDays,
		"trial_price_cents":      req.TrialPriceCents,
		"auto_renew_price_cents": req.AutoRenewPriceCents,
		"benefits_json":          benefitsJSON,
		"sort_order":             req.Sort,
		"status":                 req.Status,
	}
	if updates["status"] == "" {
		updates["status"] = model.ContentStatusEnabled
	}
	if err := h.db.Model(&model.VIPPlan{}).Where("id = ?", req.ID).Updates(updates).Error; err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "更新会员套餐失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}

func (h *ContentHandler) DeleteVIPPlan(c *gin.Context) {
	var req deleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "参数错误"))
		return
	}
	if err := h.db.Delete(&model.VIPPlan{}, req.IDs).Error; err != nil {
		c.JSON(http.StatusOK, model.Fail(model.CodeFail, "删除会员套餐失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.Success(nil))
}
