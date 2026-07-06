package handler

import (
	"fmt"
	"strings"

	"ai-xcx-admin/internal/model"
)

func normalizeAIAssetIDs(ids []uint) ([]uint, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	seen := make(map[uint]bool, len(ids))
	out := make([]uint, 0, len(ids))
	for _, id := range ids {
		if id == 0 {
			return nil, fmt.Errorf("%w: 素材ID无效", ErrAIParamSchemaInvalid)
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out, nil
}

func (h *AIHandler) validateTaskAssets(userID uint, schemaText string, assetIDs []uint) ([]uint, error) {
	assetIDs, err := normalizeAIAssetIDs(assetIDs)
	if err != nil {
		return nil, err
	}
	if len(assetIDs) == 0 {
		return nil, nil
	}
	if h.db == nil {
		return assetIDs, nil
	}
	rules, err := parseAIParamSchema(schemaText)
	if err != nil {
		return nil, err
	}
	allowedTypes := allowedAIAssetTypes(rules)
	var assets []model.UserAsset
	if err := h.db.
		Where("user_id = ? AND id IN ? AND deleted_at IS NULL", userID, assetIDs).
		Find(&assets).Error; err != nil {
		return nil, fmt.Errorf("%w: 读取素材失败", ErrAIParamSchemaInvalid)
	}
	if len(assets) != len(assetIDs) {
		return nil, fmt.Errorf("%w: 素材不存在或无权使用", ErrAIParamSchemaInvalid)
	}
	assetByID := make(map[uint]model.UserAsset, len(assets))
	for _, asset := range assets {
		assetByID[asset.ID] = asset
	}
	for _, id := range assetIDs {
		asset, ok := assetByID[id]
		if !ok {
			return nil, fmt.Errorf("%w: 素材不存在或无权使用", ErrAIParamSchemaInvalid)
		}
		if asset.AuditStatus == model.AssetAuditRejected {
			return nil, fmt.Errorf("%w: 素材审核未通过", ErrAIParamSchemaInvalid)
		}
		if len(allowedTypes) > 0 && !allowedTypes[normalizeAIParamAssetType(asset.AssetType)] {
			return nil, fmt.Errorf("%w: 素材类型不符合工具要求", ErrAIParamSchemaInvalid)
		}
	}
	return assetIDs, nil
}

func allowedAIAssetTypes(rules map[string]aiParamFieldRule) map[string]bool {
	if len(rules) == 0 {
		return nil
	}
	allowed := make(map[string]bool)
	for name, rule := range rules {
		if !isAIAssetParamName(name) {
			continue
		}
		for _, assetType := range rule.AssetTypes {
			if normalized := normalizeAIParamAssetType(assetType); normalized != "" {
				allowed[normalized] = true
			}
		}
	}
	if len(allowed) == 0 {
		return nil
	}
	return allowed
}

func isAIAssetParamName(name string) bool {
	normalized := strings.ToLower(strings.TrimSpace(name))
	return normalized == "assetid" || normalized == "assetids" || normalized == "materials"
}
