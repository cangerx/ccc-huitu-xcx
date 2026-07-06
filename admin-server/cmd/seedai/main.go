package main

import (
	"context"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/dbmigrate"
	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/service"
	"ai-xcx-admin/migrations"
)

// 一次性种子脚本：为 AI 模块准备数据 —— 给 admin(id=1) 充算力 + 为各项能力补齐 Mock 渠道
func main() {
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	db, err := gorm.Open(mysql.Open(cfg.MySQL.DSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}

	if applied, err := dbmigrate.ApplyUp(context.Background(), db, migrations.FS, "."); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	} else {
		for _, migration := range applied {
			log.Printf("数据库迁移完成: version=%06d name=%s", migration.Version, migration.Name)
		}
	}

	// 给 admin 补足到 10000 算力，同时写入账户流水
	pointsSvc := service.NewPointsService(db)
	account, err := pointsSvc.GetAccount(1)
	if err != nil {
		log.Fatalf("读取算力账户失败: %v", err)
	}
	if account.Balance < 10000 {
		delta := int64(10000) - account.Balance
		if err := db.Transaction(func(tx *gorm.DB) error {
			_, err := pointsSvc.Credit(tx, 1, delta, "seed", "admin", "初始化测试算力")
			return err
		}); err != nil {
			log.Fatalf("充值算力失败: %v", err)
		}
	}
	log.Printf("已确保 admin 算力不少于 10000")

	// 为各项能力各建一个 Mock 渠道
	caps := []struct {
		cap  string
		name string
	}{
		{model.TaskTypeTextGen, "Mock文案渠道"},
		{model.TaskTypeImageGen, "Mock绘画渠道"},
		{model.TaskTypeVideoGen, "Mock视频渠道"},
		{model.TaskTypeTTS, "Mock配音渠道"},
		{model.TaskTypeQualityRepair, "Mock画质修复渠道"},
	}
	for _, c := range caps {
		p := model.AIProvider{
			Name:         c.name,
			Capability:   c.cap,
			ChannelType:  model.ChannelMock,
			BaseURL:      "https://mock.local",
			APIKey:       "mock-key",
			CostPerCall:  0.01,
			Priority:     0,
			Enabled:      true,
			HealthStatus: model.HealthHealthy,
		}
		if err := db.Create(&p).Error; err != nil {
			log.Fatalf("创建渠道失败: %v", err)
		}
		log.Printf("渠道创建成功: id=%d name=%s cap=%s", p.ID, p.Name, p.Capability)
	}
}
