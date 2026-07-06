package main

import (
	"errors"
	"log"
	"os"
	"strings"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/model"
	"ai-xcx-admin/internal/pkg"
	"ai-xcx-admin/internal/service"
)

// 一次性种子脚本：创建 R_SUPER 角色 + admin 用户并绑定该角色，走 service 层保证 casbin 同步
func main() {
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	db, err := gorm.Open(mysql.Open(cfg.MySQL.DSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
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
		&model.InviteRelation{},
		&model.InviteRewardRule{},
		&model.AdminAuditLog{},
		&model.DashboardDailyStat{},
	); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	enforcer, err := pkg.NewCasbinEnforcer(db)
	if err != nil {
		log.Fatalf("初始化casbin失败: %v", err)
	}

	role := &model.Role{RoleName: "超级管理员", RoleCode: "R_SUPER", RoleDesc: "系统内置超级管理员角色", Status: pkg.StrPtr("1")}
	if err := db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "role_code"}},
		DoUpdates: clause.Assignments(map[string]any{
			"role_name": role.RoleName,
			"role_desc": role.RoleDesc,
			"status":    role.Status,
		}),
	}).Create(role).Error; err != nil {
		log.Fatalf("创建角色失败: %v", err)
	}
	if err := db.Where("role_code = ?", "R_SUPER").First(role).Error; err != nil {
		log.Fatalf("读取角色失败: %v", err)
	}
	log.Printf("角色创建成功: id=%d code=%s", role.ID, role.RoleCode)

	userSvc := service.NewUserService(db, enforcer)
	var user model.User
	err = db.Where("username = ?", "admin").First(&user).Error
	if err == nil {
		if err := userSvc.Update(service.UpdateUserInput{
			ID:         user.ID,
			UserGender: "1",
			NickName:   "管理员",
			Status:     "1",
			RoleCodes:  []string{"R_SUPER"},
		}); err != nil {
			log.Fatalf("更新用户失败: %v", err)
		}
	} else if errors.Is(err, gorm.ErrRecordNotFound) {
		password := strings.TrimSpace(os.Getenv("ADMIN_INITIAL_PASSWORD"))
		if password == "" {
			log.Fatalf("创建admin用户必须通过ADMIN_INITIAL_PASSWORD提供初始强密码")
		}
		created, err := userSvc.Create(service.CreateUserInput{
			UserName:   "admin",
			Password:   password,
			UserGender: "1",
			NickName:   "管理员",
			Status:     "1",
			RoleCodes:  []string{"R_SUPER"},
		})
		if err != nil {
			log.Fatalf("创建用户失败: %v", err)
		}
		user = *created
	} else {
		log.Fatalf("读取用户失败: %v", err)
	}
	log.Printf("用户创建成功: id=%d username=%s", user.ID, user.Username)

	if err := service.SeedSystemMenus(db); err != nil {
		log.Fatalf("同步系统菜单失败: %v", err)
	}
	log.Printf("系统菜单同步成功")

	if err := service.SeedDefaultContent(db); err != nil {
		log.Fatalf("初始化内容种子失败: %v", err)
	}
	log.Printf("内容种子数据创建成功")
}
