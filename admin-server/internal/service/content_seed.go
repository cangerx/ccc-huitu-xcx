package service

import (
	"encoding/json"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ai-xcx-admin/internal/model"
)

// SeedDefaultContent 写入小程序首批可配置内容，避免前端只能展示硬编码默认数据。
func SeedDefaultContent(db *gorm.DB) error {
	if err := migrateToolCompatibility(db); err != nil {
		return err
	}
	if err := migrateAIProviderCompatibility(db); err != nil {
		return err
	}
	if err := seedToolCategories(db); err != nil {
		return err
	}
	if err := seedTools(db); err != nil {
		return err
	}
	if err := seedTemplateCategories(db); err != nil {
		return err
	}
	if err := seedTemplates(db); err != nil {
		return err
	}
	if err := seedVIPPlans(db); err != nil {
		return err
	}
	return seedAIProviders(db)
}

func migrateAIProviderCompatibility(db *gorm.DB) error {
	if !db.Migrator().HasTable(&model.AIProvider{}) || !db.Migrator().HasColumn(&model.AIProvider{}, "channel_type") {
		return nil
	}
	return db.Model(&model.AIProvider{}).
		Where("base_url = ? OR name LIKE ?", "https://mock.local", "Mock%").
		Update("channel_type", model.ChannelMock).Error
}

func migrateToolCompatibility(db *gorm.DB) error {
	if !db.Migrator().HasTable(&model.AppTool{}) {
		return nil
	}
	if db.Migrator().HasColumn(&model.AppTool{}, "v_ip_only") && db.Migrator().HasColumn(&model.AppTool{}, "vip_only") {
		if err := db.Exec("UPDATE app_tool SET vip_only = v_ip_only WHERE vip_only = 0 AND v_ip_only = 1").Error; err != nil {
			return err
		}
	}
	if db.Migrator().HasTable(&model.AppTemplate{}) &&
		db.Migrator().HasColumn(&model.AppTemplate{}, "v_ip_only") &&
		db.Migrator().HasColumn(&model.AppTemplate{}, "vip_only") {
		return db.Exec("UPDATE app_template SET vip_only = v_ip_only WHERE vip_only = 0 AND v_ip_only = 1").Error
	}
	return nil
}

func seedToolCategories(db *gorm.DB) error {
	categories := []model.AppToolCategory{
		{Name: "热门工具", Code: "hot", Sort: 10, Enabled: true},
		{Name: "图片创作", Code: "image", Sort: 20, Enabled: true},
		{Name: "视频音频", Code: "media", Sort: 30, Enabled: true},
		{Name: "电商营销", Code: "commerce", Sort: 40, Enabled: true},
	}
	return upsertSlice(db, categories, []clause.Column{{Name: "code"}})
}

func seedTools(db *gorm.DB) error {
	tools := []model.AppTool{
		{CategoryCode: "image", ToolKey: "ai_erase", Label: "AI消除", Icon: "⌫", Bg: "#FCE2EA", Preview: "#D34571", Art: "product", Type: model.TaskTypeImageGen, CostPoints: 5, Sort: 10, IsHot: true, Status: model.ContentStatusEnabled, IntroTitle: "AI消除", IntroContent: "上传图片并描述要移除的区域，生成自然补全结果。", ParamsSchema: `{"prompt":{"type":"string","required":true},"assetIds":{"type":"array"}}`},
		{CategoryCode: "image", ToolKey: "cutout", Label: "智能抠图", Icon: "◌", Bg: "#FCE9E0", Preview: "#D9D1C9", Art: "cutout", Type: model.TaskTypeImageGen, CostPoints: 5, Sort: 20, IsHot: true, Status: model.ContentStatusEnabled, IntroTitle: "智能抠图", IntroContent: "自动识别主体并输出透明背景素材。", ParamsSchema: `{"assetIds":{"type":"array","required":true}}`},
		{CategoryCode: "image", ToolKey: "quality", Label: "画质修复", Icon: "HD", Bg: "#F1F7DB", Preview: "#5E8F66", Art: "quality", URL: "/pages/quality/quality", Type: model.TaskTypeQualityRepair, CostPoints: 8, Sort: 30, IsHot: true, IsHD: true, Status: model.ContentStatusEnabled, IntroTitle: "画质修复", IntroContent: "提升图片或视频清晰度，修复模糊和压缩痕迹。", ParamsSchema: `{"assetId":{"type":"number","required":true},"sourceType":{"type":"string"}}`},
		{CategoryCode: "image", ToolKey: "canvas", Label: "空白画布", Icon: "□", Bg: "#E2F4DE", Preview: "#77B05A", Art: "canvas", Type: model.TaskTypeImageGen, CostPoints: 0, Sort: 40, Status: model.ContentStatusEnabled, IntroTitle: "空白画布", IntroContent: "从空白提示词开始生成图片。", ParamsSchema: `{"prompt":{"type":"string","required":true}}`},
		{CategoryCode: "image", ToolKey: "image_edit", Label: "图片编辑", Icon: "▧", Bg: "#DFF1FF", Preview: "#8BBFE8", Art: "portrait", Type: model.TaskTypeImageGen, CostPoints: 3, Sort: 50, Status: model.ContentStatusEnabled, IntroTitle: "图片编辑", IntroContent: "基于原图进行风格、背景和局部内容编辑。", ParamsSchema: `{"prompt":{"type":"string","required":true},"assetIds":{"type":"array"}}`},
		{CategoryCode: "commerce", ToolKey: "commerce_set", Label: "电商套图", Icon: "▣", Bg: "#FCE8DF", Preview: "#F39B68", Art: "commerce", Type: model.TaskTypeImageGen, CostPoints: 10, Sort: 60, IsNew: true, Status: model.ContentStatusEnabled, IntroTitle: "电商套图", IntroContent: "生成主图、详情氛围图和营销卖点图。", ParamsSchema: `{"prompt":{"type":"string","required":true},"assetIds":{"type":"array","minItems":1,"maxItems":3,"assetType":"image"},"mode":{"type":"string","enum":["commerce"]},"platform":{"type":"string","maxLength":32},"market":{"type":"string","maxLength":32},"language":{"type":"string","maxLength":16},"ratio":{"type":"string","enum":["1:1","3:4","4:5","9:16","16:9"]},"structureMode":{"type":"string","enum":["smart","custom"]},"outputCount":{"type":"integer","min":7,"max":22},"productImageCount":{"type":"integer","min":1,"max":3},"sellingPoints":{"type":"string","maxLength":500},"structure":{"type":"array","minItems":1,"maxItems":8}}`},
		{CategoryCode: "media", ToolKey: "viral_video", Label: "爆款视频", Icon: "◉", Bg: "#E8F8D8", Preview: "#A5D9C6", Art: "video", Type: model.TaskTypeVideoGen, CostPoints: 20, Sort: 70, IsNew: true, Status: model.ContentStatusEnabled, IntroTitle: "爆款视频", IntroContent: "根据商品或文案生成短视频脚本和素材。", ParamsSchema: `{"prompt":{"type":"string","required":true}}`},
		{CategoryCode: "commerce", ToolKey: "detail_a_plus", Label: "详情页A+", Icon: "▤", Bg: "#F3F8DA", Preview: "#31593A", Art: "detail", Type: model.TaskTypeTextGen, CostPoints: 4, Sort: 80, Status: model.ContentStatusEnabled, IntroTitle: "详情页A+", IntroContent: "生成电商详情页卖点结构和营销文案。", ParamsSchema: `{"prompt":{"type":"string","required":true},"assetIds":{"type":"array","minItems":1,"maxItems":3,"assetType":"image"},"mode":{"type":"string","enum":["aplus"]},"platform":{"type":"string","maxLength":32},"market":{"type":"string","maxLength":32},"language":{"type":"string","maxLength":16},"ratio":{"type":"string","enum":["1:1","3:4","4:5","9:16","16:9"]},"selectedModuleCount":{"type":"integer","min":1,"max":10},"productImageCount":{"type":"integer","min":1,"max":3},"sellingPoints":{"type":"string","maxLength":500},"modules":{"type":"array","minItems":1,"maxItems":10}}`},
		{CategoryCode: "image", ToolKey: "replicate", Label: "爆款图复刻", Icon: "▧", Bg: "#F8DDF3", Preview: "#C2A4D9", Art: "generic", URL: "/pages/tool-intro/replicate", Type: model.TaskTypeImageGen, CostPoints: 12, Sort: 90, VIPOnly: true, Status: model.ContentStatusEnabled, IntroTitle: "爆款图复刻", IntroContent: "参考爆款构图生成相似风格图片。", ParamsSchema: `{"prompt":{"type":"string","required":true},"assetIds":{"type":"array"}}`},
		{CategoryCode: "commerce", ToolKey: "outfit", Label: "AI模特", Icon: "♙", Bg: "#E5F3FF", Preview: "#9FC1E7", Art: "cutout", URL: "/pages/tool-intro/outfit", Type: model.TaskTypeImageGen, CostPoints: 15, Sort: 100, VIPOnly: true, Status: model.ContentStatusEnabled, IntroTitle: "AI模特", IntroContent: "将服装商品图合成到 AI 模特场景。", ParamsSchema: `{"prompt":{"type":"string","required":true},"assetIds":{"type":"array"}}`},
	}
	if err := upsertSlice(db, tools, []clause.Column{{Name: "tool_key"}}); err != nil {
		return err
	}
	if err := backfillSeedToolFields(db, tools); err != nil {
		return err
	}
	return backfillToolCategoryIDs(db)
}

func backfillSeedToolFields(db *gorm.DB, tools []model.AppTool) error {
	for _, tool := range tools {
		updates := map[string]any{
			"category_code": tool.CategoryCode,
			"cover_url":     tool.CoverURL,
			"type":          tool.Type,
			"intro_title":   tool.IntroTitle,
			"intro_content": tool.IntroContent,
			"params_schema": tool.ParamsSchema,
		}
		if err := db.Model(&model.AppTool{}).Where("tool_key = ?", tool.ToolKey).Updates(updates).Error; err != nil {
			return err
		}
	}
	return nil
}

func backfillToolCategoryIDs(db *gorm.DB) error {
	var categories []model.AppToolCategory
	if err := db.Find(&categories).Error; err != nil {
		return err
	}
	ids := make(map[string]uint, len(categories))
	for _, category := range categories {
		ids[category.Code] = category.ID
	}
	for code, id := range ids {
		if err := db.Model(&model.AppTool{}).Where("category_code = ?", code).Update("category_id", id).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedTemplates(db *gorm.DB) error {
	templates := []model.AppTemplate{
		{CategoryCode: "social", TemplateKey: "self_media_question", Title: "不懂就问\n25年做自媒体\n来得及吗?", Category: "社交媒体", Tone: "paper", Variant: "note", TaskType: model.TaskTypeTextGen, PromptTemplate: "生成一篇小红书问答式自媒体文案，主题：{{prompt}}", Tags: "自媒体,问答,小红书", Sort: 10, Status: model.ContentStatusEnabled},
		{CategoryCode: "social", TemplateKey: "romantic_poem", Title: "浪漫絮语", Category: "社交媒体", Tone: "sky", Variant: "poem", TaskType: model.TaskTypeTextGen, PromptTemplate: "围绕“{{prompt}}”写一段浪漫、轻盈、适合配图发布的短文。", Tags: "情绪,文字,海报", Sort: 20, Status: model.ContentStatusEnabled},
		{CategoryCode: "wechat", TemplateKey: "baby_care", Title: "宝宝发烧\n护理\n全攻略!", Category: "微信", Tone: "pink", Variant: "bold", TaskType: model.TaskTypeTextGen, PromptTemplate: "生成一篇微信图文护理攻略，主题：{{prompt}}，结构清晰、语言可靠。", Tags: "育儿,护理,攻略", Sort: 30, Status: model.ContentStatusEnabled},
		{CategoryCode: "social", TemplateKey: "birthday", Title: "Happy\nBirthday", Category: "社交媒体", Tone: "white", Variant: "portrait", TaskType: model.TaskTypeImageGen, PromptTemplate: "生日祝福海报，主题：{{prompt}}，温暖、明亮、适合社交平台。", MaterialSchema: `{"label":"参考照片","required":true,"min":1,"max":3}`, Tags: "生日,人像,祝福", Sort: 40, Status: model.ContentStatusEnabled},
		{CategoryCode: "education", TemplateKey: "cet_guide", Title: "英语四六级\n开挂指南", Category: "教育", Tone: "blue", Variant: "course", TaskType: model.TaskTypeTextGen, PromptTemplate: "生成一份英语四六级备考指南，重点：{{prompt}}。", IsFree: true, Tags: "课程,教育,招生", Sort: 50, Status: model.ContentStatusEnabled},
		{CategoryCode: "education", TemplateKey: "summer_camp", Title: "暑假\n特训营", Category: "教育", Tone: "cyan", Variant: "summer", TaskType: model.TaskTypeTextGen, PromptTemplate: "生成暑假特训营招生文案，主题：{{prompt}}，突出卖点和行动号召。", Tags: "暑假,招生,课程", Sort: 60, Status: model.ContentStatusEnabled},
		{CategoryCode: "social", TemplateKey: "graduation", Title: "GRADUATION", Category: "社交媒体", Tone: "green", Variant: "photo", TaskType: model.TaskTypeImageGen, PromptTemplate: "毕业纪念海报，主题：{{prompt}}，青春、纪念感、照片拼贴风格。", MaterialSchema: `{"label":"毕业照片","required":true,"min":1,"max":3}`, IsFree: true, Tags: "毕业,纪念,照片", Sort: 70, Status: model.ContentStatusEnabled},
		{CategoryCode: "education", TemplateKey: "exam_success", Title: "高考必胜", Category: "教育", Tone: "red", Variant: "exam", TaskType: model.TaskTypeImageGen, PromptTemplate: "考试加油海报，主题：{{prompt}}，红色、鼓舞、强视觉标题。", Tags: "考试,祝福,红色", Sort: 80, Status: model.ContentStatusEnabled},
	}
	if err := upsertSlice(db, templates, []clause.Column{{Name: "template_key"}}); err != nil {
		return err
	}
	if err := backfillSeedTemplateFields(db, templates); err != nil {
		return err
	}
	return backfillTemplateCategoryIDs(db)
}

func seedTemplateCategories(db *gorm.DB) error {
	categories := []model.AppTemplateCategory{
		{Name: "社交媒体", Code: "social", Sort: 10, Enabled: true},
		{Name: "微信", Code: "wechat", Sort: 20, Enabled: true},
		{Name: "教育", Code: "education", Sort: 30, Enabled: true},
		{Name: "电商", Code: "commerce", Sort: 40, Enabled: true},
		{Name: "爆款视频", Code: "viral_video", Sort: 50, Enabled: true},
	}
	return upsertSlice(db, categories, []clause.Column{{Name: "code"}})
}

func backfillSeedTemplateFields(db *gorm.DB, templates []model.AppTemplate) error {
	for _, tpl := range templates {
		updates := map[string]any{
			"category_code":   tpl.CategoryCode,
			"category":        tpl.Category,
			"task_type":       tpl.TaskType,
			"prompt_template": tpl.PromptTemplate,
			"material_schema": tpl.MaterialSchema,
		}
		if err := db.Model(&model.AppTemplate{}).Where("template_key = ?", tpl.TemplateKey).Updates(updates).Error; err != nil {
			return err
		}
	}
	return nil
}

func backfillTemplateCategoryIDs(db *gorm.DB) error {
	var categories []model.AppTemplateCategory
	if err := db.Find(&categories).Error; err != nil {
		return err
	}
	ids := make(map[string]uint, len(categories))
	for _, category := range categories {
		ids[category.Code] = category.ID
	}
	for code, id := range ids {
		if err := db.Model(&model.AppTemplate{}).Where("category_code = ?", code).Update("category_id", id).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedVIPPlans(db *gorm.DB) error {
	benefits, _ := json.Marshal([]string{"每月330美豆", "会员多端通用", "商用模板与素材"})
	plans := []model.VIPPlan{
		{PlanKey: "basic_month", Name: "连续包月", MemberType: "basic", PriceCents: 3000, OriginalPriceCents: 4800, DurationDays: 31, Points: 330, UnitLabel: "¥1/天", BenefitsJSON: string(benefits), Sort: 10, Status: model.ContentStatusEnabled},
		{PlanKey: "basic_year_trial", Name: "连续包年", MemberType: "basic", PriceCents: 110, OriginalPriceCents: 35800, DurationDays: 365, Points: 330, UnitLabel: "¥0.6/天", Tag: "¥1.1试用7天", TrialDays: 7, TrialPriceCents: 110, AutoRenewPriceCents: 21800, BenefitsJSON: string(benefits), Sort: 20, Status: model.ContentStatusEnabled},
		{PlanKey: "basic_quarter", Name: "连续包季", MemberType: "basic", PriceCents: 6800, OriginalPriceCents: 12800, DurationDays: 93, Points: 990, UnitLabel: "¥0.73/天", BenefitsJSON: string(benefits), Sort: 30, Status: model.ContentStatusEnabled},
	}
	return upsertSlice(db, plans, []clause.Column{{Name: "plan_key"}})
}

func seedAIProviders(db *gorm.DB) error {
	providers := []model.AIProvider{
		{Name: "Mock文案渠道", Capability: model.TaskTypeTextGen},
		{Name: "Mock绘画渠道", Capability: model.TaskTypeImageGen},
		{Name: "Mock视频渠道", Capability: model.TaskTypeVideoGen},
		{Name: "Mock配音渠道", Capability: model.TaskTypeTTS},
		{Name: "Mock画质修复渠道", Capability: model.TaskTypeQualityRepair},
	}
	for _, provider := range providers {
		var count int64
		if err := db.Model(&model.AIProvider{}).Where("capability = ?", provider.Capability).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		provider.ChannelType = model.ChannelMock
		provider.BaseURL = "https://mock.local"
		provider.APIKey = "mock-key"
		provider.CostPerCall = 0.01
		provider.Priority = 0
		provider.Enabled = true
		provider.HealthStatus = model.HealthHealthy
		if err := db.Create(&provider).Error; err != nil {
			return err
		}
	}
	return nil
}

func upsertSlice[T any](db *gorm.DB, values []T, columns []clause.Column) error {
	if len(values) == 0 {
		return nil
	}
	return db.Clauses(clause.OnConflict{
		Columns:   columns,
		DoNothing: true,
	}).Create(&values).Error
}
