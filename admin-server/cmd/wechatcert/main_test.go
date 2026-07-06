package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCertPathWithSerial(t *testing.T) {
	got := certPathWithSerial("/etc/ai-xcx/wechatpay/platform_cert.pem", "SERIAL1")
	if got != "/etc/ai-xcx/wechatpay/platform_cert.SERIAL1.pem" {
		t.Fatalf("unexpected path: %s", got)
	}
}

func TestWriteCertFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "certs", "platform.pem")
	if err := writeCertFile(path, "  CERT\n"); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "CERT\n" {
		t.Fatalf("unexpected content: %q", raw)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("unexpected file mode: %v", info.Mode().Perm())
	}
}

func TestWriteCertFileRejectsEmptyContent(t *testing.T) {
	err := writeCertFile(filepath.Join(t.TempDir(), "platform.pem"), " ")
	if err == nil || !strings.Contains(err.Error(), "证书内容为空") {
		t.Fatalf("expected empty cert error, got %v", err)
	}
}
