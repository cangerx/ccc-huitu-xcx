package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/model"
)

var sensitiveAuditFields = map[string]bool{
	"authorization":  true,
	"apiKey":         true,
	"api_key":        true,
	"accessToken":    true,
	"access_token":   true,
	"credential":     true,
	"privateKey":     true,
	"private_key":    true,
	"refreshToken":   true,
	"refresh_token":  true,
	"secret":         true,
	"secretRef":      true,
	"secret_ref":     true,
	"token":          true,
	"password":       true,
	"transactionKey": true,
}

func AdminAudit(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		if method != "POST" && method != "PUT" && method != "DELETE" {
			c.Next()
			return
		}
		path := c.Request.URL.Path
		if !strings.HasPrefix(path, "/systemManage") && !strings.HasPrefix(path, "/admin") {
			c.Next()
			return
		}

		body := readAuditBody(c)
		c.Next()

		userID := c.GetUint(CtxUserIDKey)
		userName, _ := c.Get(CtxUsernameKey)
		_ = db.Create(&model.AdminAuditLog{
			AdminUserID:   userID,
			AdminUserName: toString(userName),
			Action:        method,
			ResourceType:  resourceTypeFromPath(path),
			RequestPath:   path,
			RequestMethod: method,
			RequestBody:   maskAuditBody(body),
			IP:            c.ClientIP(),
			UserAgent:     c.GetHeader("User-Agent"),
		}).Error
	}
}

func readAuditBody(c *gin.Context) string {
	if isMultipartRequest(c.GetHeader("Content-Type")) {
		return "[multipart/form-data omitted]"
	}
	return readAndRestoreBody(c)
}

func isMultipartRequest(contentType string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(contentType)), "multipart/form-data")
}

func readAndRestoreBody(c *gin.Context) string {
	if c.Request.Body == nil {
		return ""
	}
	raw, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return ""
	}
	c.Request.Body = io.NopCloser(bytes.NewBuffer(raw))
	return string(raw)
}

func maskAuditBody(body string) string {
	if strings.TrimSpace(body) == "" {
		return ""
	}
	var payload any
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		if len(body) > 2000 {
			return body[:2000]
		}
		return body
	}
	masked := maskAuditValue(payload)
	raw, _ := json.Marshal(masked)
	if len(raw) > 2000 {
		return string(raw[:2000])
	}
	return string(raw)
}

func maskAuditValue(value any) any {
	switch v := value.(type) {
	case map[string]any:
		result := make(map[string]any, len(v))
		for key, item := range v {
			if isSensitiveAuditField(key) {
				result[key] = "***"
			} else {
				result[key] = maskAuditValueWithKey(key, item)
			}
		}
		return result
	case []any:
		result := make([]any, 0, len(v))
		for _, item := range v {
			result = append(result, maskAuditValue(item))
		}
		return result
	default:
		return value
	}
}

func maskAuditValueWithKey(key string, value any) any {
	if text, ok := value.(string); ok && mayContainStructuredSensitiveData(key) {
		return maskAuditJSONString(text)
	}
	return maskAuditValue(value)
}

func mayContainStructuredSensitiveData(key string) bool {
	normalized := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(key), "_", ""), "-", ""))
	return strings.Contains(normalized, "config") ||
		strings.Contains(normalized, "payload") ||
		strings.Contains(normalized, "metadata") ||
		strings.Contains(normalized, "params") ||
		strings.Contains(normalized, "extra")
}

func maskAuditJSONString(value string) string {
	if strings.TrimSpace(value) == "" {
		return value
	}
	var payload any
	if err := json.Unmarshal([]byte(value), &payload); err != nil {
		return value
	}
	masked := maskAuditValue(payload)
	raw, err := json.Marshal(masked)
	if err != nil {
		return value
	}
	return string(raw)
}

func isSensitiveAuditField(key string) bool {
	normalized := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(key), "_", ""), "-", ""))
	for sensitive := range sensitiveAuditFields {
		candidate := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(sensitive, "_", ""), "-", ""))
		if normalized == candidate {
			return true
		}
	}
	return strings.Contains(normalized, "password") ||
		strings.Contains(normalized, "secret") ||
		strings.Contains(normalized, "token") ||
		strings.Contains(normalized, "apikey") ||
		strings.Contains(normalized, "apiv3key") ||
		strings.Contains(normalized, "keypem") ||
		strings.Contains(normalized, "privatekey") ||
		strings.Contains(normalized, "publickey") ||
		strings.Contains(normalized, "credential") ||
		strings.Contains(normalized, "certificate") ||
		strings.Contains(normalized, "certpem") ||
		strings.Contains(normalized, "accesskey") ||
		strings.Contains(normalized, "secretkey")
}

func resourceTypeFromPath(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 {
		return ""
	}
	if parts[0] == "admin" && len(parts) > 1 {
		return parts[1]
	}
	if parts[0] == "systemManage" && len(parts) > 1 {
		return parts[1]
	}
	return parts[0]
}

func toString(value any) string {
	if s, ok := value.(string); ok {
		return s
	}
	return ""
}
