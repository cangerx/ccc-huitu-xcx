package model

// Response 统一响应体，对齐 soybean-admin 前端的 isBackendSuccess 判定逻辑
// 前端约定：code === "0000" 表示成功
type Response struct {
	Code string `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data,omitempty"`
}

const (
	CodeSuccess      = "0000" // 成功
	CodeLogout       = "8888" // 直接登出
	CodeModalLogout  = "7777" // 弹窗登出
	CodeTokenExpired = "9999" // token 过期，前端会自动刷新重试
	CodeFail         = "5000" // 普通业务失败
)

func Success(data any) Response {
	return Response{Code: CodeSuccess, Msg: "success", Data: data}
}

func Fail(code, msg string) Response {
	return Response{Code: code, Msg: msg}
}
