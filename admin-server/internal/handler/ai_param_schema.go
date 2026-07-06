package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

var ErrAIParamSchemaInvalid = errors.New("AI工具参数不符合配置")

type aiParamFieldRule struct {
	Type       string
	Required   bool
	Min        *float64
	Max        *float64
	MinLen     *int
	MaxLen     *int
	Enum       []any
	AssetTypes []string
}

func validateAIParamsWithSchema(schemaText string, prompt string, extra map[string]any, assetIDs []uint) error {
	rules, err := parseAIParamSchema(schemaText)
	if err != nil {
		return err
	}
	if len(rules) == 0 {
		return nil
	}
	params := make(map[string]any, len(extra)+2)
	for key, value := range extra {
		params[key] = value
	}
	params["prompt"] = strings.TrimSpace(prompt)
	if len(assetIDs) > 0 {
		values := make([]any, 0, len(assetIDs))
		for _, id := range assetIDs {
			values = append(values, float64(id))
		}
		params["assetIds"] = values
		if _, exists := params["assetId"]; !exists && len(assetIDs) == 1 {
			params["assetId"] = float64(assetIDs[0])
		}
	}

	for name, rule := range rules {
		value, exists := params[name]
		if !exists || isEmptyAIParamValue(value) {
			if rule.Required {
				return fmt.Errorf("%w: %s不能为空", ErrAIParamSchemaInvalid, name)
			}
			continue
		}
		if err := validateAIParamValue(name, value, rule); err != nil {
			return err
		}
	}
	return nil
}

func validateToolSpecificAIParams(toolCode string, extra map[string]any) error {
	switch strings.TrimSpace(toolCode) {
	case "commerce_set":
		return validateCommerceSuiteParams(extra)
	default:
		return nil
	}
}

func validateCommerceSuiteParams(extra map[string]any) error {
	if extra == nil {
		return nil
	}
	structureMode := strings.TrimSpace(fmt.Sprint(extra["structureMode"]))
	outputCount, ok := toFloat(extra["outputCount"])
	if !ok || outputCount < 7 || math.Trunc(outputCount) != outputCount {
		return fmt.Errorf("%w: outputCount必须是不小于7的整数", ErrAIParamSchemaInvalid)
	}
	structure := toAnySlice(extra["structure"])
	if len(structure) == 0 {
		return fmt.Errorf("%w: structure不能为空", ErrAIParamSchemaInvalid)
	}
	total := 0
	seen := make(map[string]bool, len(structure))
	for index, raw := range structure {
		item, ok := raw.(map[string]any)
		if !ok {
			return fmt.Errorf("%w: structure第%d项必须是对象", ErrAIParamSchemaInvalid, index+1)
		}
		key := strings.TrimSpace(fmt.Sprint(item["key"]))
		label := strings.TrimSpace(fmt.Sprint(item["label"]))
		if key == "" {
			return fmt.Errorf("%w: structure第%d项key不能为空", ErrAIParamSchemaInvalid, index+1)
		}
		if label == "" {
			return fmt.Errorf("%w: structure第%d项label不能为空", ErrAIParamSchemaInvalid, index+1)
		}
		if seen[key] {
			return fmt.Errorf("%w: structure存在重复key", ErrAIParamSchemaInvalid)
		}
		seen[key] = true
		count, ok := toFloat(item["count"])
		if !ok || math.Trunc(count) != count || count <= 0 || count > 12 {
			return fmt.Errorf("%w: structure第%d项count必须是1到12的整数", ErrAIParamSchemaInvalid, index+1)
		}
		total += int(count)
	}
	if total != int(outputCount) {
		return fmt.Errorf("%w: structure数量总和必须等于outputCount", ErrAIParamSchemaInvalid)
	}
	if structureMode == "smart" && total < 7 {
		return fmt.Errorf("%w: 智能匹配至少生成7张", ErrAIParamSchemaInvalid)
	}
	return nil
}

func parseAIParamSchema(schemaText string) (map[string]aiParamFieldRule, error) {
	schemaText = strings.TrimSpace(schemaText)
	if schemaText == "" {
		return nil, nil
	}
	var raw map[string]any
	if err := json.Unmarshal([]byte(schemaText), &raw); err != nil {
		return nil, fmt.Errorf("%w: 参数Schema不是合法JSON", ErrAIParamSchemaInvalid)
	}
	if props, ok := raw["properties"].(map[string]any); ok {
		required := make(map[string]bool)
		for _, value := range toAnySlice(raw["required"]) {
			if name := strings.TrimSpace(fmt.Sprint(value)); name != "" {
				required[name] = true
			}
		}
		return parseAIParamProperties(props, required), nil
	}
	return parseAIParamProperties(raw, nil), nil
}

func parseAIParamProperties(props map[string]any, required map[string]bool) map[string]aiParamFieldRule {
	rules := make(map[string]aiParamFieldRule, len(props))
	for name, value := range props {
		ruleMap, ok := value.(map[string]any)
		if !ok {
			continue
		}
		rule := aiParamFieldRule{
			Type:     strings.ToLower(strings.TrimSpace(fmt.Sprint(ruleMap["type"]))),
			Required: required[name] || truthyAIParamRule(ruleMap["required"]),
			Enum:     toAnySlice(ruleMap["enum"]),
		}
		rule.Min = optionalFloat(ruleMap["min"], ruleMap["minimum"])
		rule.Max = optionalFloat(ruleMap["max"], ruleMap["maximum"])
		rule.MinLen = optionalInt(ruleMap["minLength"], ruleMap["minLen"], ruleMap["minItems"])
		rule.MaxLen = optionalInt(ruleMap["maxLength"], ruleMap["maxLen"], ruleMap["maxItems"])
		rule.AssetTypes = normalizeAIParamAssetTypes(ruleMap["assetType"], ruleMap["assetTypes"], ruleMap["accept"], ruleMap["accepts"])
		rules[name] = rule
	}
	return rules
}

func validateAIParamValue(name string, value any, rule aiParamFieldRule) error {
	switch rule.Type {
	case "", "any":
	case "string":
		text, ok := value.(string)
		if !ok {
			return fmt.Errorf("%w: %s必须是字符串", ErrAIParamSchemaInvalid, name)
		}
		length := len([]rune(strings.TrimSpace(text)))
		if rule.MinLen != nil && length < *rule.MinLen {
			return fmt.Errorf("%w: %s长度不能小于%d", ErrAIParamSchemaInvalid, name, *rule.MinLen)
		}
		if rule.MaxLen != nil && length > *rule.MaxLen {
			return fmt.Errorf("%w: %s长度不能超过%d", ErrAIParamSchemaInvalid, name, *rule.MaxLen)
		}
	case "number", "integer":
		number, ok := toFloat(value)
		if !ok {
			return fmt.Errorf("%w: %s必须是数字", ErrAIParamSchemaInvalid, name)
		}
		if rule.Type == "integer" && math.Trunc(number) != number {
			return fmt.Errorf("%w: %s必须是整数", ErrAIParamSchemaInvalid, name)
		}
		if rule.Min != nil && number < *rule.Min {
			return fmt.Errorf("%w: %s不能小于%s", ErrAIParamSchemaInvalid, name, formatRuleNumber(*rule.Min))
		}
		if rule.Max != nil && number > *rule.Max {
			return fmt.Errorf("%w: %s不能大于%s", ErrAIParamSchemaInvalid, name, formatRuleNumber(*rule.Max))
		}
	case "array":
		values := toAnySlice(value)
		if values == nil {
			return fmt.Errorf("%w: %s必须是数组", ErrAIParamSchemaInvalid, name)
		}
		if rule.MinLen != nil && len(values) < *rule.MinLen {
			return fmt.Errorf("%w: %s数量不能小于%d", ErrAIParamSchemaInvalid, name, *rule.MinLen)
		}
		if rule.MaxLen != nil && len(values) > *rule.MaxLen {
			return fmt.Errorf("%w: %s数量不能超过%d", ErrAIParamSchemaInvalid, name, *rule.MaxLen)
		}
	case "boolean", "bool":
		if _, ok := value.(bool); !ok {
			return fmt.Errorf("%w: %s必须是布尔值", ErrAIParamSchemaInvalid, name)
		}
	default:
		return fmt.Errorf("%w: %s类型配置不支持", ErrAIParamSchemaInvalid, name)
	}
	if len(rule.Enum) > 0 && !enumContainsAIParamValue(rule.Enum, value) {
		return fmt.Errorf("%w: %s不在允许范围内", ErrAIParamSchemaInvalid, name)
	}
	return nil
}

func isEmptyAIParamValue(value any) bool {
	if value == nil {
		return true
	}
	if text, ok := value.(string); ok {
		return strings.TrimSpace(text) == ""
	}
	values := toAnySlice(value)
	return values != nil && len(values) == 0
}

func truthyAIParamRule(value any) bool {
	switch v := value.(type) {
	case bool:
		return v
	case string:
		return strings.EqualFold(strings.TrimSpace(v), "true")
	default:
		return false
	}
}

func optionalFloat(values ...any) *float64 {
	for _, value := range values {
		if number, ok := toFloat(value); ok {
			return &number
		}
	}
	return nil
}

func optionalInt(values ...any) *int {
	for _, value := range values {
		if number, ok := toFloat(value); ok {
			out := int(number)
			return &out
		}
	}
	return nil
}

func toFloat(value any) (float64, bool) {
	switch v := value.(type) {
	case float64:
		return v, true
	case float32:
		return float64(v), true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case uint:
		return float64(v), true
	case uint64:
		return float64(v), true
	case json.Number:
		number, err := v.Float64()
		return number, err == nil
	case string:
		number, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		return number, err == nil
	default:
		return 0, false
	}
}

func toAnySlice(value any) []any {
	switch v := value.(type) {
	case []any:
		return v
	case []uint:
		out := make([]any, 0, len(v))
		for _, item := range v {
			out = append(out, item)
		}
		return out
	case []string:
		out := make([]any, 0, len(v))
		for _, item := range v {
			out = append(out, item)
		}
		return out
	default:
		return nil
	}
}

func normalizeAIParamAssetTypes(values ...any) []string {
	seen := make(map[string]bool)
	result := make([]string, 0)
	for _, value := range values {
		switch v := value.(type) {
		case string:
			for _, item := range strings.FieldsFunc(v, func(r rune) bool {
				return r == ',' || r == ';' || r == '，' || r == '；' || r == '|' || r == '/'
			}) {
				if normalized := normalizeAIParamAssetType(item); normalized != "" && !seen[normalized] {
					seen[normalized] = true
					result = append(result, normalized)
				}
			}
		default:
			for _, item := range toAnySlice(value) {
				if normalized := normalizeAIParamAssetType(fmt.Sprint(item)); normalized != "" && !seen[normalized] {
					seen[normalized] = true
					result = append(result, normalized)
				}
			}
		}
	}
	return result
}

func normalizeAIParamAssetType(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "image", "img", "photo", "picture":
		return "image"
	case "video", "movie":
		return "video"
	case "audio", "voice", "sound":
		return "audio"
	case "text":
		return "text"
	default:
		return strings.ToLower(strings.TrimSpace(value))
	}
}

func enumContainsAIParamValue(values []any, value any) bool {
	for _, item := range values {
		if fmt.Sprint(item) == fmt.Sprint(value) {
			return true
		}
	}
	return false
}

func formatRuleNumber(value float64) string {
	if math.Trunc(value) == value {
		return strconv.FormatInt(int64(value), 10)
	}
	return strconv.FormatFloat(value, 'f', -1, 64)
}
