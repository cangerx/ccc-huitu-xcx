package router

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/casbin/casbin/v3"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"ai-xcx-admin/internal/config"
	"ai-xcx-admin/internal/handler"
	"ai-xcx-admin/internal/middleware"
	"ai-xcx-admin/internal/payment"
	"ai-xcx-admin/internal/pkg"
	"ai-xcx-admin/internal/provider"
	"ai-xcx-admin/internal/service"
	"ai-xcx-admin/internal/worker"
)

func Setup(db *gorm.DB, jwtManager *pkg.JWTManager, enforcer *casbin.Enforcer, enqueuer *worker.Enqueuer, payRegistry ...*payment.Registry) *gin.Engine {
	return SetupWithAppJWT(db, jwtManager, jwtManager, enforcer, enqueuer, payRegistry...)
}

func SetupWithAppJWT(db *gorm.DB, adminJWT *pkg.JWTManager, appJWT *pkg.JWTManager, enforcer *casbin.Enforcer, enqueuer *worker.Enqueuer, payRegistry ...*payment.Registry) *gin.Engine {
	return setupWithConfig(db, adminJWT, appJWT, enforcer, enqueuer, config.StorageConfig{}, payRegistry...)
}

func SetupWithAppJWTAndStorage(db *gorm.DB, adminJWT *pkg.JWTManager, appJWT *pkg.JWTManager, enforcer *casbin.Enforcer, enqueuer *worker.Enqueuer, storageCfg config.StorageConfig, payRegistry ...*payment.Registry) *gin.Engine {
	cfg := config.Config{Storage: storageCfg}
	cfg.WechatMiniApp.AllowMockLogin = true
	return SetupWithConfig(db, adminJWT, appJWT, enforcer, enqueuer, cfg, payRegistry...)
}

func setupWithConfig(db *gorm.DB, adminJWT *pkg.JWTManager, appJWT *pkg.JWTManager, enforcer *casbin.Enforcer, enqueuer *worker.Enqueuer, storageCfg config.StorageConfig, payRegistry ...*payment.Registry) *gin.Engine {
	cfg := config.Config{Storage: storageCfg}
	cfg.WechatMiniApp.AllowMockLogin = true
	return SetupWithConfig(db, adminJWT, appJWT, enforcer, enqueuer, cfg, payRegistry...)
}

func SetupWithConfig(db *gorm.DB, adminJWT *pkg.JWTManager, appJWT *pkg.JWTManager, enforcer *casbin.Enforcer, enqueuer *worker.Enqueuer, cfg config.Config, payRegistry ...*payment.Registry) *gin.Engine {
	r := gin.Default()
	if err := r.SetTrustedProxies(normalizeTrustedProxies(cfg.Server.TrustedProxies)); err != nil {
		log.Printf("配置 trusted proxies 失败: %v", err)
	}

	r.Use(corsMiddleware(cfg.Server.AllowedOrigins))
	registerHealthRoutes(r, db, cfg.Redis)
	staticDir := strings.TrimSpace(cfg.Storage.LocalDir)
	if staticDir == "" {
		staticDir = "uploads"
	}
	r.Static("/uploads", staticDir)

	userSvc := service.NewUserService(db, enforcer)
	roleSvc := service.NewRoleService(db, enforcer)
	aiTaskSvc := service.NewAITaskService(db)
	aiProviderFactory := provider.NewFromConfig
	aiProviderSvc := service.NewAIProviderService(db, aiProviderFactory)
	var registry *payment.Registry
	if len(payRegistry) > 0 {
		registry = payRegistry[0]
	}
	if registry == nil {
		registry = payment.NewRegistry(payment.Config{})
	}

	authHandler := handler.NewAuthHandler(db, adminJWT, enforcer)
	settingSvc := service.NewSettingService(db)
	appAuthHandler := handler.NewAppAuthHandlerWithWechatConfig(db, appJWT, cfg.WechatMiniApp, settingSvc)
	routeHandler := handler.NewRouteHandler(db, enforcer)
	sysUserHandler := handler.NewSystemUserHandler(db, enforcer, userSvc)
	sysRoleHandler := handler.NewSystemRoleHandler(db, roleSvc)
	sysMenuHandler := handler.NewSystemMenuHandler(db)
	contentHandler := handler.NewContentHandler(db, enqueuer)
	aiHandler := handler.NewAIHandler(aiTaskSvc, enqueuer, db)
	adminAIHandler := handler.NewAdminAIHandlerWithSettings(db, aiProviderSvc, cfg, settingSvc, enqueuer)
	profileHandler := handler.NewProfileHandler(db)
	vipHandler := handler.NewVIPHandlerWithDynamicConfig(db, cfg, settingSvc, registry)
	assetHandler := handler.NewAssetHandlerWithSettings(db, settingSvc, cfg.Storage)
	engagementHandler := handler.NewEngagementHandlerWithConfig(db, cfg.WechatMiniApp, settingSvc)
	notificationHandler := handler.NewNotificationHandler(db)
	adminOpsHandler := handler.NewAdminOpsHandlerWithConfig(db, cfg)
	qualityHandler := handler.NewQualityHandler(db, enqueuer)
	appUserAdminHandler := handler.NewAppUserAdminHandler(db)
	adminSettingHandler := handler.NewAdminSettingHandler(db, cfg, settingSvc)

	auth := r.Group("/auth")
	{
		auth.POST("/login", authHandler.Login)
		auth.POST("/refreshToken", authHandler.RefreshToken)
		auth.GET("/getUserInfo", middleware.AuthActiveAdmin(adminJWT, db), authHandler.GetUserInfo)
		auth.PUT("/changePassword", middleware.AuthActiveAdmin(adminJWT, db), authHandler.ChangePassword)
	}

	route := r.Group("/route")
	{
		route.GET("/getConstantRoutes", routeHandler.GetConstantRoutes)
		route.GET("/getUserRoutes", middleware.AuthActiveAdmin(adminJWT, db), routeHandler.GetUserRoutes)
		route.GET("/isRouteExist", middleware.AuthActiveAdmin(adminJWT, db), routeHandler.IsRouteExist)
	}

	sys := r.Group("/systemManage", middleware.AuthActiveAdmin(adminJWT, db), middleware.AdminAudit(db))
	{
		sys.GET("/getUserList", adminPerm(db, "manage_user", "query"), sysUserHandler.GetUserList)
		sys.POST("/addUser", adminPerm(db, "manage_user", "add"), sysUserHandler.AddUser)
		sys.PUT("/updateUser", adminPerm(db, "manage_user", "edit"), sysUserHandler.UpdateUser)
		sys.PUT("/updateUserStatus", adminPerm(db, "manage_user", "status"), sysUserHandler.UpdateUserStatus)
		sys.PUT("/resetUserPassword", adminPerm(db, "manage_user", "edit"), sysUserHandler.ResetUserPassword)
		sys.DELETE("/deleteUser", adminPerm(db, "manage_user", "delete"), sysUserHandler.DeleteUser)

		sys.GET("/getRoleList", adminPerm(db, "manage_role", "query"), sysRoleHandler.GetRoleList)
		sys.GET("/getAllRoles", adminAnyPerm(db, adminRule("manage_role", "query"), adminRule("manage_user", "add"), adminRule("manage_user", "edit")), sysRoleHandler.GetAllRoles)
		sys.POST("/addRole", adminPerm(db, "manage_role", "add"), sysRoleHandler.AddRole)
		sys.PUT("/updateRole", adminPerm(db, "manage_role", "edit"), sysRoleHandler.UpdateRole)
		sys.DELETE("/deleteRole", adminPerm(db, "manage_role", "delete"), sysRoleHandler.DeleteRole)
		sys.GET("/getMenuTree", adminPerm(db, "manage_role", "menuAuth"), sysRoleHandler.GetMenuTree)
		sys.GET("/getRoleMenuIds", adminPerm(db, "manage_role", "menuAuth"), sysRoleHandler.GetRoleMenuIDs)
		sys.POST("/saveRoleMenu", adminPerm(db, "manage_role", "menuAuth"), sysRoleHandler.SaveRoleMenu)
		sys.GET("/getAllButtons", adminPerm(db, "manage_role", "buttonAuth"), sysRoleHandler.GetAllButtons)
		sys.GET("/getRoleButtons", adminPerm(db, "manage_role", "buttonAuth"), sysRoleHandler.GetRoleButtons)
		sys.POST("/saveRoleButton", adminPerm(db, "manage_role", "buttonAuth"), sysRoleHandler.SaveRoleButton)

		sys.GET("/getMenuList/v2", adminPerm(db, "manage_menu", "query"), sysMenuHandler.GetMenuListV2)
		sys.GET("/getAllPages", adminAnyPerm(db, adminRule("manage_menu", "query"), adminRule("manage_menu", "add"), adminRule("manage_menu", "edit")), sysMenuHandler.GetAllPages)
		sys.POST("/addMenu", adminPerm(db, "manage_menu", "add"), sysMenuHandler.AddMenu)
		sys.PUT("/updateMenu", adminPerm(db, "manage_menu", "edit"), sysMenuHandler.UpdateMenu)
		sys.DELETE("/deleteMenu", adminPerm(db, "manage_menu", "delete"), sysMenuHandler.DeleteMenu)

		sys.GET("/getToolList", adminPerm(db, "manage_tool", "query"), contentHandler.GetToolList)
		sys.POST("/addTool", adminPerm(db, "manage_tool", "add"), contentHandler.AddTool)
		sys.PUT("/updateTool", adminPerm(db, "manage_tool", "edit"), contentHandler.UpdateTool)
		sys.DELETE("/deleteTool", adminPerm(db, "manage_tool", "delete"), contentHandler.DeleteTool)
		sys.GET("/getToolCategoryList", adminAnyPerm(db, adminRule("manage_tool", "query"), adminRule("manage_tool", "add"), adminRule("manage_tool", "edit")), contentHandler.GetToolCategoryList)
		sys.POST("/addToolCategory", adminPerm(db, "manage_tool", "add"), contentHandler.AddToolCategory)
		sys.PUT("/updateToolCategory", adminPerm(db, "manage_tool", "edit"), contentHandler.UpdateToolCategory)

		sys.GET("/getTemplateList", adminPerm(db, "manage_template", "query"), contentHandler.GetTemplateList)
		sys.POST("/addTemplate", adminPerm(db, "manage_template", "add"), contentHandler.AddTemplate)
		sys.PUT("/updateTemplate", adminPerm(db, "manage_template", "edit"), contentHandler.UpdateTemplate)
		sys.DELETE("/deleteTemplate", adminPerm(db, "manage_template", "delete"), contentHandler.DeleteTemplate)
		sys.GET("/getTemplateCategoryList", adminAnyPerm(db, adminRule("manage_template", "query"), adminRule("manage_template", "add"), adminRule("manage_template", "edit")), contentHandler.GetTemplateCategoryList)
		sys.POST("/addTemplateCategory", adminPerm(db, "manage_template", "add"), contentHandler.AddTemplateCategory)
		sys.PUT("/updateTemplateCategory", adminPerm(db, "manage_template", "edit"), contentHandler.UpdateTemplateCategory)

		sys.GET("/getVIPPlanList", adminPerm(db, "manage_vip-plan", "query"), contentHandler.GetVIPPlanList)
		sys.POST("/addVIPPlan", adminPerm(db, "manage_vip-plan", "add"), contentHandler.AddVIPPlan)
		sys.PUT("/updateVIPPlan", adminPerm(db, "manage_vip-plan", "edit"), contentHandler.UpdateVIPPlan)
		sys.DELETE("/deleteVIPPlan", adminPerm(db, "manage_vip-plan", "delete"), contentHandler.DeleteVIPPlan)

		sys.GET("/getAIProviderList", adminPerm(db, "manage_ai-provider", "query"), adminAIHandler.GetProviderList)
		sys.GET("/commerceSuiteReadiness", adminPerm(db, "manage_ai-provider", "query"), adminAIHandler.GetCommerceSuiteReadiness)
		sys.POST("/addAIProvider", adminPerm(db, "manage_ai-provider", "add"), adminAIHandler.AddProvider)
		sys.PUT("/updateAIProvider", adminPerm(db, "manage_ai-provider", "edit"), adminAIHandler.UpdateProvider)
		sys.DELETE("/deleteAIProvider", adminPerm(db, "manage_ai-provider", "delete"), adminAIHandler.DeleteProvider)
		sys.POST("/testAIProvider/:id", adminPerm(db, "manage_ai-provider", "test"), adminAIHandler.TestProvider)
		sys.POST("/healthCheckAIProvider/:id", adminPerm(db, "manage_ai-provider", "healthCheck"), adminAIHandler.HealthCheckProvider)
		sys.POST("/listAIProviderModels", adminAnyPerm(db, adminRule("manage_ai-provider", "add"), adminRule("manage_ai-provider", "edit"), adminRule("manage_ai-provider", "test")), adminAIHandler.ListProviderModels)
		sys.GET("/getAITaskList", adminPerm(db, "manage_ai-task", "query"), adminAIHandler.GetTaskList)
		sys.GET("/getAITaskDetail/:id", adminPerm(db, "manage_ai-task", "query"), adminAIHandler.GetTaskDetail)
		sys.POST("/refundAITask/:id", adminPerm(db, "manage_ai-task", "refund"), adminAIHandler.RefundTask)
		sys.POST("/retryAITask/:id", adminPerm(db, "manage_ai-task", "retry"), adminAIHandler.RetryTask)
		sys.POST("/retryAITaskSuiteItem/:id", adminPerm(db, "manage_ai-task", "retry"), adminAIHandler.RetryTaskSuiteItem)
		sys.GET("/getProviderCallLogList", adminPerm(db, "manage_provider-call-log", "query"), adminAIHandler.GetCallLogList)
		sys.GET("/getCommerceSuiteCostSummary", adminPerm(db, "manage_provider-call-log", "query"), adminAIHandler.GetCommerceSuiteCostSummary)
		sys.POST("/reconcileVIPOrderPayments", adminPerm(db, "manage_vip-order", "reconcilePayment"), vipHandler.ReconcileAdminOrderPayments)
		sys.GET("/auditLogs", adminPerm(db, "manage_audit-log", "query"), adminOpsHandler.AuditLogs)
		sys.POST("/auditLogs/export", adminPerm(db, "manage_audit-log", "export"), adminOpsHandler.ExportAuditLogs)
		sys.POST("/auditLogs/cleanup", adminPerm(db, "manage_audit-log", "cleanup"), adminOpsHandler.CleanupAuditLogs)
		sys.GET("/miniappConfig", adminPerm(db, "manage_miniapp-config", "query"), adminSettingHandler.GetMiniappConfig)
		sys.PUT("/miniappConfig", adminPerm(db, "manage_miniapp-config", "edit"), adminSettingHandler.SaveMiniappConfig)
		sys.POST("/miniappConfig/test", adminPerm(db, "manage_miniapp-config", "test"), adminSettingHandler.TestMiniappConfig)
		sys.GET("/paymentConfig", adminPerm(db, "manage_payment-config", "query"), adminSettingHandler.GetPaymentConfig)
		sys.PUT("/paymentConfig", adminPerm(db, "manage_payment-config", "edit"), adminSettingHandler.SavePaymentConfig)
		sys.POST("/paymentConfig/test", adminPerm(db, "manage_payment-config", "test"), adminSettingHandler.TestPaymentConfig)
		sys.GET("/storageConfig", adminPerm(db, "manage_storage-config", "query"), adminSettingHandler.GetStorageConfig)
		sys.PUT("/storageConfig", adminPerm(db, "manage_storage-config", "edit"), adminSettingHandler.SaveStorageConfig)
		sys.POST("/storageConfig/check", adminPerm(db, "manage_storage-config", "test"), adminSettingHandler.CheckStorageConfig)
		sys.GET("/systemSetting", adminPerm(db, "manage_system-setting", "query"), adminSettingHandler.GetSystemSetting)
		sys.PUT("/systemSetting", adminPerm(db, "manage_system-setting", "edit"), adminSettingHandler.SaveSystemSetting)
		sys.POST("/systemSetting/check", adminPerm(db, "manage_system-setting", "test"), adminSettingHandler.CheckSystemSetting)
		sys.POST("/systemSetting/content-safety/test", adminPerm(db, "manage_system-setting", "test"), adminSettingHandler.TestContentSafetyGateway)
	}

	adminAI := r.Group("/admin/ai", middleware.AuthActiveAdmin(adminJWT, db), middleware.AdminAudit(db))
	{
		adminAI.GET("/providers", adminPerm(db, "manage_ai-provider", "query"), adminAIHandler.GetProviderList)
		adminAI.GET("/commerce-suite-readiness", adminPerm(db, "manage_ai-provider", "query"), adminAIHandler.GetCommerceSuiteReadiness)
		adminAI.POST("/providers", adminPerm(db, "manage_ai-provider", "add"), adminAIHandler.AddProvider)
		adminAI.PUT("/providers/:id", adminPerm(db, "manage_ai-provider", "edit"), adminAIHandler.UpdateProvider)
		adminAI.DELETE("/providers", adminPerm(db, "manage_ai-provider", "delete"), adminAIHandler.DeleteProvider)
		adminAI.POST("/providers/:id/test", adminPerm(db, "manage_ai-provider", "test"), adminAIHandler.TestProvider)
		adminAI.POST("/providers/:id/health-check", adminPerm(db, "manage_ai-provider", "healthCheck"), adminAIHandler.HealthCheckProvider)
		adminAI.POST("/providers/:id/models", adminAnyPerm(db, adminRule("manage_ai-provider", "add"), adminRule("manage_ai-provider", "edit"), adminRule("manage_ai-provider", "test")), adminAIHandler.ListProviderModels)
		adminAI.GET("/tasks/:id", adminPerm(db, "manage_ai-task", "query"), adminAIHandler.GetTaskDetail)
		adminAI.POST("/tasks/:id/refund", adminPerm(db, "manage_ai-task", "refund"), adminAIHandler.RefundTask)
		adminAI.POST("/tasks/:id/retry", adminPerm(db, "manage_ai-task", "retry"), adminAIHandler.RetryTask)
		adminAI.POST("/tasks/:id/retry-suite-item", adminPerm(db, "manage_ai-task", "retry"), adminAIHandler.RetryTaskSuiteItem)
		adminAI.GET("/provider-call-logs", adminPerm(db, "manage_provider-call-log", "query"), adminAIHandler.GetCallLogList)
		adminAI.GET("/commerce-suite-cost-summary", adminPerm(db, "manage_provider-call-log", "query"), adminAIHandler.GetCommerceSuiteCostSummary)
	}

	app := r.Group("/api/v1/content")
	{
		app.GET("/tools", contentHandler.GetPublicTools)
		app.GET("/tools/:code", contentHandler.GetPublicToolDetail)
		app.GET("/templates", contentHandler.GetPublicTemplates)
		app.GET("/templates/:code", contentHandler.GetPublicTemplateDetail)
		app.POST("/templates/:code/use", middleware.AuthActiveApp(appJWT, db), contentHandler.UsePublicTemplate)
		app.GET("/vip-plans", contentHandler.GetPublicVIPPlans)
	}

	api := r.Group("/api/v1")
	{
		api.GET("/tools", contentHandler.GetPublicTools)
		api.GET("/tools/:code", contentHandler.GetPublicToolDetail)
		api.GET("/templates", contentHandler.GetPublicTemplates)
		api.GET("/templates/:code", contentHandler.GetPublicTemplateDetail)
		api.POST("/templates/:code/use", middleware.AuthActiveApp(appJWT, db), contentHandler.UsePublicTemplate)
		api.GET("/vip/plans", contentHandler.GetPublicVIPPlans)
	}

	appAuth := r.Group("/api/v1/auth")
	{
		appAuth.POST("/wechat-login", appAuthHandler.WechatLogin)
		appAuth.POST("/refresh-token", appAuthHandler.RefreshToken)
		appAuth.POST("/logout", appAuthHandler.Logout)
		appAuth.POST("/bind-phone", middleware.AuthActiveApp(appJWT, db), appAuthHandler.BindPhone)
	}

	me := r.Group("/api/v1/me", middleware.AuthActiveApp(appJWT, db))
	{
		me.GET("", appAuthHandler.GetMe)
		me.PUT("", appAuthHandler.UpdateMe)
	}

	profile := r.Group("/api/v1/profile", middleware.AuthActiveApp(appJWT, db))
	{
		profile.GET("/summary", profileHandler.GetSummary)
		profile.GET("/points", profileHandler.GetPoints)
		profile.GET("/points-ledger", profileHandler.GetPointsLedger)
		profile.PUT("", profileHandler.UpdateProfile)
	}

	assets := r.Group("/api/v1/assets", middleware.AuthActiveApp(appJWT, db))
	{
		assets.POST("/upload-token", assetHandler.GetUploadToken)
		assets.POST("/upload", assetHandler.Upload)
		assets.POST("/complete", assetHandler.CompleteUpload)
		assets.GET("", assetHandler.GetAssets)
		assets.GET("/:id", assetHandler.GetAsset)
		assets.DELETE("/:id", assetHandler.DeleteAsset)
	}

	quality := r.Group("/api/v1/quality", middleware.AuthActiveApp(appJWT, db))
	{
		quality.POST("/tasks", qualityHandler.SubmitTask)
		quality.GET("/tasks", qualityHandler.GetTasks)
		quality.GET("/tasks/:id", qualityHandler.GetTask)
	}

	favorites := r.Group("/api/v1/favorites", middleware.AuthActiveApp(appJWT, db))
	{
		favorites.GET("", assetHandler.GetFavorites)
		favorites.POST("", assetHandler.AddFavorite)
		favorites.DELETE("/:id", assetHandler.DeleteFavorite)
	}

	notifications := r.Group("/api/v1/notifications", middleware.AuthActiveApp(appJWT, db))
	{
		notifications.GET("", notificationHandler.GetNotifications)
		notifications.PUT("/read-all", notificationHandler.MarkAllNotificationsRead)
		notifications.PUT("/:id/read", notificationHandler.MarkNotificationRead)
	}

	feedback := r.Group("/api/v1/feedback", middleware.AuthActiveApp(appJWT, db))
	{
		feedback.GET("/subscribe-config", engagementHandler.GetFeedbackSubscribeConfig)
		feedback.GET("", engagementHandler.GetMyFeedbackList)
		feedback.POST("", engagementHandler.CreateFeedback)
	}

	invite := r.Group("/api/v1/invite", middleware.AuthActiveApp(appJWT, db))
	{
		invite.GET("/code", engagementHandler.GetInviteCode)
		invite.POST("/bind", engagementHandler.BindInvite)
		invite.GET("/summary", engagementHandler.InviteSummary)
	}

	adminContent := r.Group("/admin/content", middleware.AuthActiveAdmin(adminJWT, db), middleware.AdminAudit(db))
	{
		adminContent.GET("/tool-categories", adminAnyPerm(db, adminRule("manage_tool", "query"), adminRule("manage_tool", "add"), adminRule("manage_tool", "edit")), contentHandler.GetToolCategoryList)
		adminContent.POST("/tool-categories", adminPerm(db, "manage_tool", "add"), contentHandler.AddToolCategory)
		adminContent.PUT("/tool-categories/:id", adminPerm(db, "manage_tool", "edit"), contentHandler.UpdateToolCategory)
		adminContent.GET("/tools", adminPerm(db, "manage_tool", "query"), contentHandler.GetToolList)
		adminContent.POST("/tools", adminPerm(db, "manage_tool", "add"), contentHandler.AddTool)
		adminContent.PUT("/tools", adminPerm(db, "manage_tool", "edit"), contentHandler.UpdateTool)
		adminContent.DELETE("/tools", adminPerm(db, "manage_tool", "delete"), contentHandler.DeleteTool)
		adminContent.POST("/media/upload-token", adminAnyPerm(db, adminRule("manage_tool", "add"), adminRule("manage_tool", "edit"), adminRule("manage_template", "add"), adminRule("manage_template", "edit")), assetHandler.GetAdminContentMediaUploadToken)
		adminContent.POST("/media/upload", adminAnyPerm(db, adminRule("manage_tool", "add"), adminRule("manage_tool", "edit"), adminRule("manage_template", "add"), adminRule("manage_template", "edit")), assetHandler.UploadAdminContentMedia)

		adminContent.GET("/templates", adminPerm(db, "manage_template", "query"), contentHandler.GetTemplateList)
		adminContent.GET("/template-categories", adminAnyPerm(db, adminRule("manage_template", "query"), adminRule("manage_template", "add"), adminRule("manage_template", "edit")), contentHandler.GetTemplateCategoryList)
		adminContent.POST("/template-categories", adminPerm(db, "manage_template", "add"), contentHandler.AddTemplateCategory)
		adminContent.PUT("/template-categories/:id", adminPerm(db, "manage_template", "edit"), contentHandler.UpdateTemplateCategory)
		adminContent.POST("/templates", adminPerm(db, "manage_template", "add"), contentHandler.AddTemplate)
		adminContent.PUT("/templates", adminPerm(db, "manage_template", "edit"), contentHandler.UpdateTemplate)
		adminContent.DELETE("/templates", adminPerm(db, "manage_template", "delete"), contentHandler.DeleteTemplate)
	}

	adminVIP := r.Group("/admin/vip", middleware.AuthActiveAdmin(adminJWT, db), middleware.AdminAudit(db))
	{
		adminVIP.GET("/plans", adminPerm(db, "manage_vip-plan", "query"), contentHandler.GetVIPPlanList)
		adminVIP.POST("/plans", adminPerm(db, "manage_vip-plan", "add"), contentHandler.AddVIPPlan)
		adminVIP.PUT("/plans", adminPerm(db, "manage_vip-plan", "edit"), contentHandler.UpdateVIPPlan)
		adminVIP.DELETE("/plans", adminPerm(db, "manage_vip-plan", "delete"), contentHandler.DeleteVIPPlan)
		adminVIP.GET("/orders", adminPerm(db, "manage_vip-order", "query"), vipHandler.GetAdminOrderList)
		adminVIP.POST("/orders/export", adminPerm(db, "manage_vip-order", "export"), vipHandler.ExportAdminOrders)
		adminVIP.POST("/orders/close-expired", adminPerm(db, "manage_vip-order", "closeExpired"), vipHandler.CloseExpiredAdminOrders)
		adminVIP.POST("/orders/reconcile-payments", adminPerm(db, "manage_vip-order", "reconcilePayment"), vipHandler.ReconcileAdminOrderPayments)
		adminVIP.POST("/orders/:orderNo/sync-payment", adminPerm(db, "manage_vip-order", "syncPayment"), vipHandler.SyncAdminOrderPayment)
		adminVIP.POST("/orders/:orderNo/refund", adminPerm(db, "manage_vip-order", "refund"), vipHandler.RefundAdminOrderPayment)
		adminVIP.POST("/orders/:orderNo/sync-refund", adminPerm(db, "manage_vip-order", "syncRefund"), vipHandler.SyncAdminOrderRefund)
	}

	adminMembership := r.Group("/admin/memberships", middleware.AuthActiveAdmin(adminJWT, db), middleware.AdminAudit(db))
	{
		adminMembership.GET("", adminPerm(db, "manage_membership", "query"), vipHandler.GetAdminMembershipList)
		adminMembership.POST("/sync-expired", adminPerm(db, "manage_membership", "syncExpired"), vipHandler.SyncExpiredAdminMemberships)
	}

	adminAssets := r.Group("/admin/assets", middleware.AuthActiveAdmin(adminJWT, db), middleware.AdminAudit(db))
	{
		adminAssets.GET("", adminPerm(db, "manage_asset", "query"), assetHandler.GetAdminAssets)
		adminAssets.POST("/export", adminPerm(db, "manage_asset", "export"), assetHandler.ExportAdminAssets)
		adminAssets.POST("/cleanup", adminPerm(db, "manage_asset", "cleanup"), assetHandler.CleanupDeletedAssets)
		adminAssets.DELETE("", adminPerm(db, "manage_asset", "delete"), assetHandler.AdminDeleteAssets)
		adminAssets.PUT("/restore", adminPerm(db, "manage_asset", "restore"), assetHandler.AdminRestoreAssets)
		adminAssets.PUT("/audit", adminPerm(db, "manage_asset", "audit"), assetHandler.AdminAuditAssets)
	}

	adminFeedback := r.Group("/admin/feedback", middleware.AuthActiveAdmin(adminJWT, db), middleware.AdminAudit(db))
	{
		adminFeedback.GET("", adminPerm(db, "manage_feedback", "query"), engagementHandler.GetAdminFeedbackList)
		adminFeedback.POST("/subscribe-messages/retry", adminPerm(db, "manage_feedback", "retrySubscribe"), engagementHandler.RetryFeedbackSubscribeMessages)
		adminFeedback.PUT("/:id/handle", adminPerm(db, "manage_feedback", "handle"), engagementHandler.HandleFeedback)
	}

	adminInvite := r.Group("/admin", middleware.AuthActiveAdmin(adminJWT, db), middleware.AdminAudit(db))
	{
		adminInvite.GET("/invites", adminPerm(db, "manage_invite", "query"), engagementHandler.GetAdminInviteList)
		adminInvite.POST("/invites/export", adminPerm(db, "manage_invite", "export"), engagementHandler.ExportAdminInvites)
		adminInvite.GET("/invite-reward-rules", adminPerm(db, "manage_invite-reward-rule", "query"), engagementHandler.GetInviteRewardRules)
		adminInvite.PUT("/invite-reward-rules/:id", adminPerm(db, "manage_invite-reward-rule", "edit"), engagementHandler.UpdateInviteRewardRule)
	}

	adminAppUsers := r.Group("/admin/app-users", middleware.AuthActiveAdmin(adminJWT, db), middleware.AdminAudit(db))
	{
		adminAppUsers.GET("", adminPerm(db, "manage_app-user", "query"), appUserAdminHandler.List)
		adminAppUsers.GET("/:id", adminPerm(db, "manage_app-user", "query"), appUserAdminHandler.Detail)
		adminAppUsers.PUT("/:id/status", adminPerm(db, "manage_app-user", "status"), appUserAdminHandler.UpdateStatus)
		adminAppUsers.POST("/:id/points-adjust", adminPerm(db, "manage_user-detail", "pointsAdjust"), appUserAdminHandler.AdjustPoints)
		adminAppUsers.POST("/:id/points-ledgers/export", adminPerm(db, "manage_user-detail", "export"), appUserAdminHandler.ExportPointsLedgers)
	}
	adminPointsLedgers := r.Group("/admin/points-ledgers", middleware.AuthActiveAdmin(adminJWT, db), middleware.AdminAudit(db))
	{
		adminPointsLedgers.GET("", adminPerm(db, "manage_points-ledger", "query"), appUserAdminHandler.ListPointsLedgers)
		adminPointsLedgers.POST("/export", adminPerm(db, "manage_points-ledger", "export"), appUserAdminHandler.ExportGlobalPointsLedgers)
		adminPointsLedgers.GET("/anomalies", adminPerm(db, "manage_points-ledger", "query"), appUserAdminHandler.PointsLedgerAnomalies)
		adminPointsLedgers.GET("/balance-drifts", adminPerm(db, "manage_points-ledger", "query"), appUserAdminHandler.PointsBalanceDrifts)
		adminPointsLedgers.POST("/balance-drifts/:userId/reconcile", adminPerm(db, "manage_points-ledger", "reconcile"), appUserAdminHandler.ReconcilePointsBalance)
	}

	adminDashboard := r.Group("/admin/dashboard", middleware.AuthActiveAdmin(adminJWT, db))
	{
		adminDashboard.GET("/summary", adminOpsHandler.DashboardSummary)
		adminDashboard.GET("/trends", adminOpsHandler.DashboardTrends)
		adminDashboard.GET("/ai-stats", adminOpsHandler.AIStats)
		adminDashboard.GET("/payment-stats", adminOpsHandler.PaymentStats)
		adminDashboard.GET("/production-check", adminOpsHandler.ProductionCheck)
	}

	adminAudit := r.Group("/admin/audit-logs", middleware.AuthActiveAdmin(adminJWT, db), middleware.AdminAudit(db))
	{
		adminAudit.GET("", adminPerm(db, "manage_audit-log", "query"), adminOpsHandler.AuditLogs)
		adminAudit.POST("/export", adminPerm(db, "manage_audit-log", "export"), adminOpsHandler.ExportAuditLogs)
		adminAudit.POST("/cleanup", adminPerm(db, "manage_audit-log", "cleanup"), adminOpsHandler.CleanupAuditLogs)
	}

	vip := r.Group("/api/v1/vip", middleware.AuthActiveApp(appJWT, db))
	{
		vip.POST("/orders", vipHandler.CreateOrder)
		vip.GET("/orders/:orderNo", vipHandler.GetOrder)
		vip.POST("/orders/:orderNo/mock-pay", vipHandler.MockPay)
	}

	pay := r.Group("/api/v1/pay")
	{
		pay.POST("/wechat/notify", vipHandler.WechatNotify)
		pay.POST("/alipay/notify", vipHandler.AlipayNotify)
	}

	ai := r.Group("/api/v1/ai", middleware.AuthActiveApp(appJWT, db))
	{
		ai.POST("/tasks", aiHandler.SubmitTask)
		ai.GET("/tasks", aiHandler.GetTasks)
		ai.POST("/text/generate", aiHandler.GenerateText)
		ai.POST("/image/generate", aiHandler.GenerateImage)
		ai.POST("/video/generate", aiHandler.GenerateVideo)
		ai.POST("/tts/generate", aiHandler.GenerateTTS)
		ai.GET("/tasks/:id", aiHandler.GetTask)
		ai.POST("/tasks/:id/cancel", aiHandler.CancelTask)
		ai.POST("/tasks/:id/retry-suite-item", aiHandler.RetrySuiteItem)
	}

	return r
}

func normalizeTrustedProxies(proxies []string) []string {
	normalized := make([]string, 0, len(proxies))
	for _, proxy := range proxies {
		proxy = strings.TrimSpace(proxy)
		if proxy != "" {
			normalized = append(normalized, proxy)
		}
	}
	return normalized
}

func adminPerm(db *gorm.DB, routeName, buttonCode string) gin.HandlerFunc {
	return middleware.RequireAdminPermission(db, routeName, buttonCode)
}

func adminAnyPerm(db *gorm.DB, rules ...middleware.AdminPermissionRule) gin.HandlerFunc {
	return middleware.RequireAnyAdminPermission(db, rules...)
}

func adminRule(routeName, buttonCode string) middleware.AdminPermissionRule {
	return middleware.AdminPermission(routeName, buttonCode)
}

func corsMiddleware(allowedOrigins []string) gin.HandlerFunc {
	allowed := normalizeAllowedOrigins(allowedOrigins)
	allowAll := len(allowed) == 0 || allowed["*"]
	return func(c *gin.Context) {
		origin := strings.TrimSpace(c.GetHeader("Origin"))
		if origin == "" {
			c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			if c.Request.Method == http.MethodOptions {
				c.AbortWithStatus(http.StatusNoContent)
				return
			}
			c.Next()
			return
		}
		if allowAll || allowed[origin] {
			if allowAll {
				c.Header("Access-Control-Allow-Origin", "*")
			} else {
				c.Header("Access-Control-Allow-Origin", origin)
				c.Header("Vary", "Origin")
			}
			c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			if c.Request.Method == http.MethodOptions {
				c.AbortWithStatus(http.StatusNoContent)
				return
			}
			c.Next()
			return
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}
		c.Next()
	}
}

func normalizeAllowedOrigins(origins []string) map[string]bool {
	allowed := make(map[string]bool, len(origins))
	for _, origin := range origins {
		origin = strings.TrimRight(strings.TrimSpace(origin), "/")
		if origin != "" {
			allowed[origin] = true
		}
	}
	return allowed
}

type redisPinger func(context.Context, config.RedisConfig) error

func registerHealthRoutes(r *gin.Engine, db *gorm.DB, redisCfg config.RedisConfig) {
	registerHealthRoutesWithRedisPing(r, db, redisCfg, pingRedis)
}

func registerHealthRoutesWithRedisPing(r *gin.Engine, db *gorm.DB, redisCfg config.RedisConfig, redisPing redisPinger) {
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/readyz", func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error", "message": "database handle unavailable"})
			return
		}
		if err := sqlDB.PingContext(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error", "message": "database unavailable"})
			return
		}
		if strings.TrimSpace(redisCfg.Addr) == "" {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error", "message": "redis addr unavailable"})
			return
		}
		if redisPing == nil {
			redisPing = pingRedis
		}
		if err := redisPing(c.Request.Context(), redisCfg); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error", "message": "redis unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
}

func pingRedis(ctx context.Context, cfg config.RedisConfig) error {
	client := redis.NewClient(&redis.Options{
		Addr:     strings.TrimSpace(cfg.Addr),
		Password: cfg.Password,
		DB:       cfg.DB,
	})
	defer client.Close()
	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return client.Ping(pingCtx).Err()
}
