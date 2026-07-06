package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/payment"
	"ai-xcx-admin/internal/pkg"
	"ai-xcx-admin/internal/provider"
	"ai-xcx-admin/internal/router"
	"ai-xcx-admin/internal/service"
	"ai-xcx-admin/internal/worker"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet("ai-xcx-admin-server", flag.ContinueOnError)
	configPath := flags.String("config", "config.yaml", "配置文件路径")
	checkConfig := flags.Bool("check-config", false, "仅加载并校验配置，不启动服务")
	productionCheck := flags.Bool("production-check", false, "执行生产上线自检并输出JSON，不启动服务")
	if err := flags.Parse(args); err != nil {
		return err
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		return fmt.Errorf("加载配置失败: %w", err)
	}
	if *productionCheck {
		return runProductionCheck(*cfg)
	}
	if err := cfg.ValidateRuntime(); err != nil {
		return fmt.Errorf("配置校验失败: %w", err)
	}
	if *checkConfig {
		log.Printf("配置校验通过: %s", *configPath)
		return nil
	}

	db, err := gorm.Open(mysql.Open(cfg.MySQL.DSN), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("连接数据库失败: %w", err)
	}

	if err := db.AutoMigrate(
		&model.User{},
		&model.Menu{},
		&model.MenuButton{},
		&model.Role{},
		&model.UserRole{},
		&model.RoleMenu{},
		&model.RoleButton{},
		&model.AppUser{},
		&model.AppUserAuth{},
		&model.UserPointsAccount{},
		&model.UserPointsLedger{},
		&model.AITask{},
		&model.AITaskEvent{},
		&model.AIProvider{},
		&model.ProviderCallLog{},
		&model.AppToolCategory{},
		&model.AppTool{},
		&model.AppTemplateCategory{},
		&model.AppTemplate{},
		&model.AppTemplateUsage{},
		&model.VIPPlan{},
		&model.VIPOrder{},
		&model.UserMembership{},
		&model.UserAsset{},
		&model.UserFavorite{},
		&model.UserFeedback{},
		&model.UserNotification{},
		&model.InviteRelation{},
		&model.InviteRewardRule{},
		&model.AdminAuditLog{},
		&model.DashboardDailyStat{},
		&model.SystemSetting{},
		&model.SystemSettingAudit{},
	); err != nil {
		return fmt.Errorf("数据库迁移失败: %w", err)
	}

	if err := service.SeedDefaultContent(db); err != nil {
		return fmt.Errorf("初始化内容种子失败: %w", err)
	}
	if err := service.SeedSystemMenus(db); err != nil {
		return fmt.Errorf("同步系统菜单失败: %w", err)
	}
	if err := service.NewEngagementService(db).SeedDefaultRewardRule(); err != nil {
		return fmt.Errorf("初始化邀请奖励规则失败: %w", err)
	}
	settingSvc := service.NewSettingService(db)
	service.StartAuditLogCleanupWorker(context.Background(), db, settingSvc)
	service.StartMembershipExpireSyncWorker(context.Background(), db)
	service.StartDashboardStatRefreshWorker(context.Background(), db)
	service.StartFeedbackSubscribeRetryWorker(context.Background(), db, cfg.WechatMiniApp, settingSvc)

	enforcer, err := pkg.NewCasbinEnforcer(db)
	if err != nil {
		return fmt.Errorf("初始化casbin失败: %w", err)
	}

	adminJWT := pkg.NewJWTManagerWithIssuer(cfg.JWT.Secret, cfg.JWT.ExpireHour, "admin")
	appJWT := pkg.NewJWTManagerWithIssuer(cfg.JWT.Secret, cfg.JWT.ExpireHour, "app")

	// AI 任务：按后台渠道配置实例化 Provider；mock 渠道保留开发演示链路。
	aiProviderFactory := provider.NewFromConfig
	aiRouter := provider.NewRouter(db, aiProviderFactory)
	aiTaskSvc := service.NewAITaskService(db)
	aiProviderSvc := service.NewAIProviderService(db, aiProviderFactory)
	service.StartAIProviderHealthCheckWorker(context.Background(), db, aiProviderFactory)

	enqueuer := worker.NewEnqueuer(cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)
	defer enqueuer.Close()

	// 启动 asynq worker（独立 goroutine，与 HTTP server 并存）
	aiGenHandler := worker.NewAIGenerateHandler(db, aiRouter, aiTaskSvc, aiProviderSvc)
	aiGenHandler.SetGeneratedAssetStorage(service.NewGeneratedAssetStorage(cfg.Storage, settingSvc))
	workerSrv := worker.NewServer(cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB, aiGenHandler)
	go func() {
		log.Printf("asynq worker starting")
		if err := workerSrv.Run(); err != nil {
			log.Fatalf("启动worker失败: %v", err)
		}
	}()

	payRegistry := payment.NewRegistry(cfg.Payment)
	r := router.SetupWithConfig(db, adminJWT, appJWT, enforcer, enqueuer, *cfg, payRegistry)

	log.Printf("server starting on :%s", cfg.Server.Port)
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		return fmt.Errorf("启动服务失败: %w", err)
	}
	return nil
}

func runProductionCheck(cfg config.Config) error {
	db, dbErr := gorm.Open(mysql.Open(cfg.MySQL.DSN), &gorm.Config{})
	var report service.ProductionCheckReport
	if dbErr != nil {
		report = service.NewProductionCheckService(cfg, nil).Run(context.Background())
		annotateDatabaseOpenError(&report, dbErr)
	} else {
		report = service.NewProductionCheckServiceWithSettings(cfg, db, service.NewSettingService(db)).Run(context.Background())
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(report); err != nil {
		return err
	}
	if report.Status == service.CheckStatusFail {
		return fmt.Errorf("生产上线自检失败")
	}
	return nil
}

func annotateDatabaseOpenError(report *service.ProductionCheckReport, err error) {
	if report == nil || err == nil {
		return
	}
	for i := range report.Items {
		if report.Items[i].Key == "database" {
			report.Items[i].Status = service.CheckStatusFail
			report.Items[i].Message = "连接数据库失败: " + err.Error()
			return
		}
	}
}
