package pkg

import "strconv"

func FmtUint(v uint) string {
	return strconv.FormatUint(uint64(v), 10)
}

// StrPtr 空字符串转 nil，非空字符串转指针。用于把可选枚举字段（性别/状态等）
// 序列化为 JSON null 而不是空字符串，以对齐前端 `Type | null` 的类型契约。
func StrPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
