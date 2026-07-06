package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/payment"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet("wechatcert", flag.ContinueOnError)
	configPath := flags.String("config", "config.yaml", "配置文件路径")
	outputPath := flags.String("out", "", "平台证书输出路径，默认使用payment.wechat.platform_cert_path")
	writeAll := flags.Bool("all", false, "写入全部平台证书，文件名追加证书序列号")
	timeout := flags.Duration("timeout", 15*time.Second, "下载超时时间")
	if err := flags.Parse(args); err != nil {
		return err
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		return fmt.Errorf("加载配置失败: %w", err)
	}
	wechat := cfg.Payment.Wechat
	out := strings.TrimSpace(*outputPath)
	if out == "" {
		out = strings.TrimSpace(wechat.PlatformCertPath)
	}
	if out == "" {
		return fmt.Errorf("缺少输出路径，请设置-out或payment.wechat.platform_cert_path")
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	provider := payment.NewWechatV3Provider(wechat)
	certs, err := provider.DownloadPlatformCertificates(ctx)
	if err != nil {
		return err
	}
	sort.Slice(certs, func(i, j int) bool {
		return certs[i].ExpireAt.After(certs[j].ExpireAt)
	})
	if *writeAll {
		for _, cert := range certs {
			path := certPathWithSerial(out, cert.SerialNo)
			if err := writeCertFile(path, cert.Certificate); err != nil {
				return err
			}
			log.Printf("已写入微信支付平台证书 serial=%s expire=%s path=%s", cert.SerialNo, cert.ExpireAt.Format(time.RFC3339), path)
		}
		return nil
	}

	cert := certs[0]
	if err := writeCertFile(out, cert.Certificate); err != nil {
		return err
	}
	log.Printf("已写入微信支付平台证书 serial=%s expire=%s path=%s", cert.SerialNo, cert.ExpireAt.Format(time.RFC3339), out)
	if configuredSerial := strings.TrimSpace(wechat.PlatformSerialNo); configuredSerial != "" && configuredSerial != cert.SerialNo {
		log.Printf("提示：当前payment.wechat.platform_serial_no=%s，新证书serial=%s，请同步更新配置", configuredSerial, cert.SerialNo)
	}
	return nil
}

func writeCertFile(path string, cert string) error {
	if strings.TrimSpace(cert) == "" {
		return fmt.Errorf("证书内容为空")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("创建证书目录失败: %w", err)
	}
	content := strings.TrimSpace(cert) + "\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		return fmt.Errorf("写入证书失败: %w", err)
	}
	return nil
}

func certPathWithSerial(path, serial string) string {
	serial = strings.TrimSpace(serial)
	if serial == "" {
		serial = "unknown"
	}
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)
	if ext == "" {
		ext = ".pem"
	}
	return base + "." + serial + ext
}
