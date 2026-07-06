package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"ai-xcx-admin/internal/model"
)

func normalizeTemplateAssetIDs(ids []uint) ([]uint, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	seen := make(map[uint]bool, len(ids))
	out := make([]uint, 0, len(ids))
	for _, id := range ids {
		if id == 0 {
			return nil, errors.New("素材ID无效")
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out, nil
}

func validateTemplateMaterialAssets(schemaText string, assetIDs []uint) error {
	requirement, err := parseTemplateMaterialRequirement(schemaText)
	if err != nil {
		return err
	}
	count := len(assetIDs)
	label := strings.TrimSpace(requirement.Label)
	if label == "" {
		label = "参考素材"
	}
	if requirement.Min > 0 && count < requirement.Min {
		return fmt.Errorf("至少需要%d张%s", requirement.Min, label)
	}
	if requirement.Required && requirement.Min == 0 && count == 0 {
		return fmt.Errorf("请上传%s", label)
	}
	if requirement.Max > 0 && count > requirement.Max {
		return fmt.Errorf("%s不能超过%d张", label, requirement.Max)
	}
	return nil
}

func validateTemplateMaterialSchemaText(schemaText string) error {
	_, err := parseTemplateMaterialRequirement(schemaText)
	return err
}

func (h *ContentHandler) validateTemplateAssetOwnership(userID uint, assetIDs []uint) error {
	if len(assetIDs) == 0 {
		return nil
	}
	var count int64
	err := h.db.Model(&model.UserAsset{}).
		Where("user_id = ? AND id IN ? AND deleted_at IS NULL", userID, assetIDs).
		Count(&count).Error
	if err != nil {
		return fmt.Errorf("读取素材失败: %w", err)
	}
	if int(count) != len(assetIDs) {
		return errors.New("素材不存在或无权使用")
	}
	return nil
}

func parseTemplateMaterialRequirement(schemaText string) (templateMaterialRequirement, error) {
	schemaText = strings.TrimSpace(schemaText)
	if schemaText == "" {
		return templateMaterialRequirement{}, nil
	}
	var raw map[string]any
	if err := json.Unmarshal([]byte(schemaText), &raw); err != nil {
		return templateMaterialRequirement{}, errors.New("模板素材配置不是合法JSON")
	}
	if len(raw) == 0 {
		return templateMaterialRequirement{}, nil
	}
	return parseTemplateMaterialRule(raw), nil
}

func parseTemplateMaterialRule(raw map[string]any) templateMaterialRequirement {
	if materials, ok := raw["materials"].(map[string]any); ok {
		return parseTemplateMaterialRule(materials)
	}
	if rule, ok := raw["assetIds"].(map[string]any); ok {
		return parseTemplateMaterialObjectRule(rule, schemaRequired(raw, "assetIds"))
	}
	if props, ok := raw["properties"].(map[string]any); ok {
		for _, name := range []string{"assetIds", "assetId", "materials"} {
			if rule, ok := props[name].(map[string]any); ok {
				return parseTemplateMaterialObjectRule(rule, schemaRequired(raw, name))
			}
		}
	}
	if slots := toAnySlice(raw["slots"]); len(slots) > 0 {
		return parseTemplateMaterialSlots(raw, slots)
	}
	return parseTemplateMaterialObjectRule(raw, false)
}

func parseTemplateMaterialObjectRule(raw map[string]any, requiredByParent bool) templateMaterialRequirement {
	min := optionalInt(raw["min"], raw["minimum"], raw["minItems"], raw["minLen"], raw["minCount"])
	max := optionalInt(raw["max"], raw["maximum"], raw["maxItems"], raw["maxLen"], raw["maxCount"])
	if count := optionalInt(raw["count"], raw["length"]); count != nil {
		min = count
		max = count
	}
	req := templateMaterialRequirement{
		Required: requiredByParent || truthyAIParamRule(raw["required"]),
		Label:    materialRuleLabel(raw),
	}
	if min != nil {
		req.Min = sanitizeMaterialCount(*min)
	}
	if max != nil {
		req.Max = sanitizeMaterialCount(*max)
	}
	if req.Min > 0 {
		req.Required = true
	}
	if req.Required && req.Min == 0 {
		req.Min = 1
	}
	if req.Max > 0 && req.Min > req.Max {
		req.Max = req.Min
	}
	return req
}

func parseTemplateMaterialSlots(raw map[string]any, slots []any) templateMaterialRequirement {
	req := parseTemplateMaterialObjectRule(raw, false)
	requiredSlots := 0
	slotMax := 0
	for _, item := range slots {
		slot, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if truthyAIParamRule(slot["required"]) {
			requiredSlots++
		}
		if max := optionalInt(slot["max"], slot["maxItems"], slot["maxCount"], slot["count"]); max != nil {
			slotMax += sanitizeMaterialCount(*max)
		} else {
			slotMax++
		}
	}
	if req.Min == 0 && requiredSlots > 0 {
		req.Min = requiredSlots
		req.Required = true
	}
	if req.Max == 0 && slotMax > 0 {
		req.Max = slotMax
	}
	return req
}

func schemaRequired(raw map[string]any, name string) bool {
	for _, value := range toAnySlice(raw["required"]) {
		if strings.TrimSpace(fmt.Sprint(value)) == name {
			return true
		}
	}
	return false
}

func materialRuleLabel(raw map[string]any) string {
	for _, key := range []string{"label", "title", "name"} {
		if text := strings.TrimSpace(fmt.Sprint(raw[key])); text != "" && text != "<nil>" {
			return text
		}
	}
	return ""
}

func sanitizeMaterialCount(value int) int {
	if value < 0 {
		return 0
	}
	return value
}
