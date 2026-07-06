package service

import (
	"strings"
	"testing"
)

func TestAppUserWechatLoginRequiresOpenIDWithoutMock(t *testing.T) {
	svc := NewAppUserService(nil)
	_, err := svc.WechatLogin(WechatLoginInput{Code: "login-code"})
	if err == nil || !strings.Contains(err.Error(), "openid") {
		t.Fatalf("expected openid error, got %v", err)
	}
}
