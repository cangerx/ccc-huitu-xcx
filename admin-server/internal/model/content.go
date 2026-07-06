package model

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

const (
	ContentStatusEnabled  = "1"
	ContentStatusDisabled = "2"
)

type AppToolCategory struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:64;not null" json:"name"`
	Code      string    `gorm:"uniqueIndex;size:64;not null" json:"code"`
	Sort      int       `gorm:"column:sort_order;default:0" json:"sort"`
	Enabled   bool      `gorm:"default:true" json:"enabled"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (AppToolCategory) TableName() string {
	return "app_tool_category"
}

// AppTool 是小程序工具中心的后台配置。
type AppTool struct {
	ID                 uint      `gorm:"primaryKey" json:"id"`
	CategoryID         uint      `gorm:"index;default:0" json:"categoryId"`
	CategoryCode       string    `gorm:"size:64;index" json:"categoryCode"`
	ToolKey            string    `gorm:"uniqueIndex;size:64" json:"key"`
	Label              string    `gorm:"size:64;not null" json:"label"`
	Icon               string    `gorm:"size:32" json:"icon"`
	CoverURL           string    `gorm:"size:255" json:"coverUrl"`
	Bg                 string    `gorm:"size:32" json:"bg"`
	Preview            string    `gorm:"size:32" json:"preview"`
	Art                string    `gorm:"size:32" json:"art"`
	URL                string    `gorm:"size:255" json:"url"`
	Type               string    `gorm:"size:32" json:"type"`
	Description        string    `gorm:"size:255" json:"description"`
	IntroTitle         string    `gorm:"size:128" json:"introTitle"`
	IntroContent       string    `gorm:"type:text" json:"introContent"`
	ParamsSchema       string    `gorm:"type:text" json:"paramsSchema"`
	CostPoints         int64     `gorm:"default:0" json:"costPoints"`
	Sort               int       `gorm:"column:sort_order;default:0" json:"sort"`
	IsHot              bool      `gorm:"default:false" json:"isHot"`
	IsNew              bool      `gorm:"default:false" json:"new"`
	IsHD               bool      `gorm:"default:false" json:"hd"`
	VIPOnly            bool      `gorm:"column:vip_only;default:false" json:"vipOnly"`
	RequiredMemberType string    `gorm:"size:32" json:"requiredMemberType"`
	Status             string    `gorm:"size:8;default:1" json:"status"`
	CreatedAt          time.Time `json:"createTime"`
	UpdatedAt          time.Time `json:"updateTime"`
}

func (AppTool) TableName() string {
	return "app_tool"
}

type AppTemplateCategory struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:64;not null" json:"name"`
	Code      string    `gorm:"uniqueIndex;size:64;not null" json:"code"`
	Sort      int       `gorm:"column:sort_order;default:0" json:"sort"`
	Enabled   bool      `gorm:"default:true" json:"enabled"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (AppTemplateCategory) TableName() string {
	return "app_template_category"
}

// AppTemplate 是小程序模板中心的后台配置。
type AppTemplate struct {
	ID                 uint      `gorm:"primaryKey" json:"id"`
	CategoryID         uint      `gorm:"index;default:0" json:"categoryId"`
	CategoryCode       string    `gorm:"size:64;index" json:"categoryCode"`
	TemplateKey        string    `gorm:"uniqueIndex;size:64" json:"key"`
	Title              string    `gorm:"size:255;not null" json:"title"`
	Category           string    `gorm:"size:64" json:"category"`
	Tone               string    `gorm:"size:32" json:"tone"`
	Variant            string    `gorm:"size:32" json:"variant"`
	CoverURL           string    `gorm:"size:255" json:"coverUrl"`
	PreviewURLs        string    `gorm:"type:text" json:"previewUrls"`
	TaskType           string    `gorm:"size:32;default:text_gen" json:"taskType"`
	PromptTemplate     string    `gorm:"type:text" json:"promptTemplate"`
	MaterialSchema     string    `gorm:"type:text" json:"materialSchema"`
	Tags               string    `gorm:"size:255" json:"tags"`
	IsFree             bool      `gorm:"default:false" json:"free"`
	VIPOnly            bool      `gorm:"column:vip_only;default:false" json:"vipOnly"`
	RequiredMemberType string    `gorm:"size:32" json:"requiredMemberType"`
	UseCount           int64     `gorm:"default:0" json:"useCount"`
	Sort               int       `gorm:"column:sort_order;default:0" json:"sort"`
	Status             string    `gorm:"size:8;default:1" json:"status"`
	CreatedAt          time.Time `json:"createTime"`
	UpdatedAt          time.Time `json:"updateTime"`
}

func (AppTemplate) TableName() string {
	return "app_template"
}

type AppTemplateUsage struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	TemplateID uint      `gorm:"index;not null" json:"templateId"`
	UserID     uint      `gorm:"index;not null" json:"userId"`
	TaskID     uint      `gorm:"index" json:"taskId"`
	CreatedAt  time.Time `json:"createdAt"`
}

func (AppTemplateUsage) TableName() string {
	return "app_template_usage"
}

// VIPPlan 是会员购买页的套餐配置。
type VIPPlan struct {
	ID                  uint      `gorm:"primaryKey" json:"id"`
	PlanKey             string    `gorm:"uniqueIndex;size:64" json:"key"`
	Name                string    `gorm:"size:64;not null" json:"name"`
	MemberType          string    `gorm:"size:32;default:basic" json:"memberType"`
	PriceCents          int64     `gorm:"default:0" json:"priceCents"`
	OriginalPriceCents  int64     `gorm:"default:0" json:"originalPriceCents"`
	DurationDays        int       `gorm:"default:0" json:"durationDays"`
	Points              int64     `gorm:"default:0" json:"points"`
	UnitLabel           string    `gorm:"size:64" json:"unit"`
	Tag                 string    `gorm:"size:64" json:"tag"`
	TrialDays           int       `gorm:"default:0" json:"trialDays"`
	TrialPriceCents     int64     `gorm:"default:0" json:"trialPriceCents"`
	AutoRenewPriceCents int64     `gorm:"default:0" json:"autoRenewPriceCents"`
	BenefitsJSON        string    `gorm:"type:text" json:"-"`
	Benefits            []string  `gorm:"-" json:"benefits,omitempty"`
	Sort                int       `gorm:"column:sort_order;default:0" json:"sort"`
	Status              string    `gorm:"size:8;default:1" json:"status"`
	CreatedAt           time.Time `json:"createTime"`
	UpdatedAt           time.Time `json:"updateTime"`
}

func (VIPPlan) TableName() string {
	return "vip_plan"
}

func (p *VIPPlan) AfterFind(_ *gorm.DB) error {
	if p == nil || p.BenefitsJSON == "" {
		return nil
	}
	var benefits []string
	if err := json.Unmarshal([]byte(p.BenefitsJSON), &benefits); err != nil {
		return nil
	}
	p.Benefits = benefits
	return nil
}
