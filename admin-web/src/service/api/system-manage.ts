import { request } from '../request';

/** get role list */
export function fetchGetRoleList(params?: Api.SystemManage.RoleSearchParams) {
  return request<Api.SystemManage.RoleList>({
    url: '/systemManage/getRoleList',
    method: 'get',
    params
  });
}

/**
 * get all roles
 *
 * these roles are all enabled
 */
export function fetchGetAllRoles() {
  return request<Api.SystemManage.AllRole[]>({
    url: '/systemManage/getAllRoles',
    method: 'get'
  });
}

/** add role */
export function fetchAddRole(data: Api.SystemManage.RoleOperateParams) {
  return request<null>({
    url: '/systemManage/addRole',
    method: 'post',
    data
  });
}

/** update role */
export function fetchUpdateRole(data: Api.SystemManage.RoleOperateParams) {
  return request<null>({
    url: '/systemManage/updateRole',
    method: 'put',
    data
  });
}

/** delete role */
export function fetchDeleteRole(ids: number[]) {
  return request<null>({
    url: '/systemManage/deleteRole',
    method: 'delete',
    data: { ids }
  });
}

/** get user list */
export function fetchGetUserList(params?: Api.SystemManage.UserSearchParams) {
  return request<Api.SystemManage.UserList>({
    url: '/systemManage/getUserList',
    method: 'get',
    params
  });
}

/** get app user list */
export function fetchGetAppUserList(params?: Api.SystemManage.AppUserSearchParams) {
  return request<Api.SystemManage.AppUserList>({
    url: '/admin/app-users',
    method: 'get',
    params
  });
}

/** get app user detail */
export function fetchGetAppUserDetail(id: number) {
  return request<Api.SystemManage.AppUserDetail>({
    url: `/admin/app-users/${id}`,
    method: 'get'
  });
}

/** adjust app user points */
export function fetchAdjustAppUserPoints(id: number, data: Api.SystemManage.AppUserPointsAdjustParams) {
  return request<Api.SystemManage.UserPointsAccount>({
    url: `/admin/app-users/${id}/points-adjust`,
    method: 'post',
    data
  });
}

/** export app user points ledgers */
export function fetchExportAppUserPointsLedgers(id: number) {
  return request<Blob, 'blob'>({
    url: `/admin/app-users/${id}/points-ledgers/export`,
    method: 'post',
    responseType: 'blob'
  });
}

/** get global points ledgers */
export function fetchGetPointsLedgerList(params?: Api.SystemManage.PointsLedgerSearchParams) {
  return request<Api.SystemManage.PointsLedgerList>({
    url: '/admin/points-ledgers',
    method: 'get',
    params
  });
}

/** export global points ledgers */
export function fetchExportPointsLedgers(params?: Api.SystemManage.PointsLedgerSearchParams) {
  return request<Blob, 'blob'>({
    url: '/admin/points-ledgers/export',
    method: 'post',
    params,
    responseType: 'blob'
  });
}

/** get points ledger anomaly summary */
export function fetchGetPointsLedgerAnomalies(threshold?: number) {
  return request<Api.SystemManage.PointsLedgerAnomalySummary>({
    url: '/admin/points-ledgers/anomalies',
    method: 'get',
    params: threshold ? { threshold } : undefined
  });
}

/** get points account balance drifts */
export function fetchGetPointsBalanceDrifts(limit?: number) {
  return request<Api.SystemManage.PointsBalanceDriftItem[]>({
    url: '/admin/points-ledgers/balance-drifts',
    method: 'get',
    params: limit ? { limit } : undefined
  });
}

/** reconcile points account balance to latest ledger */
export function fetchReconcilePointsBalance(userId: number, remark?: string) {
  return request<Api.SystemManage.PointsBalanceReconcileResult>({
    url: `/admin/points-ledgers/balance-drifts/${userId}/reconcile`,
    method: 'post',
    data: { remark }
  });
}

/** update app user status */
export function fetchUpdateAppUserStatus(id: number, status: Api.Common.EnableStatus) {
  return request<null>({
    url: `/admin/app-users/${id}/status`,
    method: 'put',
    data: { status }
  });
}

/** add user */
export function fetchAddUser(data: Api.SystemManage.UserOperateParams) {
  return request<null>({
    url: '/systemManage/addUser',
    method: 'post',
    data
  });
}

/** update user */
export function fetchUpdateUser(data: Api.SystemManage.UserOperateParams) {
  return request<null>({
    url: '/systemManage/updateUser',
    method: 'put',
    data
  });
}

/** update user status */
export function fetchUpdateUserStatus(id: number, status: Api.Common.EnableStatus) {
  return request<null>({
    url: '/systemManage/updateUserStatus',
    method: 'put',
    data: { id, status }
  });
}

/** reset user password */
export function fetchResetUserPassword(id: number, password: string) {
  return request<null>({
    url: '/systemManage/resetUserPassword',
    method: 'put',
    data: { id, password }
  });
}

/** delete user */
export function fetchDeleteUser(ids: number[]) {
  return request<null>({
    url: '/systemManage/deleteUser',
    method: 'delete',
    data: { ids }
  });
}

/** get menu list */
export function fetchGetMenuList() {
  return request<Api.SystemManage.MenuList>({
    url: '/systemManage/getMenuList/v2',
    method: 'get'
  });
}

/** get all pages */
export function fetchGetAllPages() {
  return request<string[]>({
    url: '/systemManage/getAllPages',
    method: 'get'
  });
}

/** get menu tree */
export function fetchGetMenuTree() {
  return request<Api.SystemManage.MenuTree[]>({
    url: '/systemManage/getMenuTree',
    method: 'get'
  });
}

/** get menu ids authorized to role */
export function fetchGetRoleMenuIds(roleId: number) {
  return request<number[]>({
    url: '/systemManage/getRoleMenuIds',
    method: 'get',
    params: { roleId }
  });
}

/** save menu authorization for role */
export function fetchSaveRoleMenu(data: Api.SystemManage.RoleMenuOperateParams) {
  return request<null>({
    url: '/systemManage/saveRoleMenu',
    method: 'post',
    data
  });
}

/** get all menu buttons */
export function fetchGetAllButtons() {
  return request<Api.SystemManage.MenuButton[]>({
    url: '/systemManage/getAllButtons',
    method: 'get'
  });
}

/** get buttons authorized to role */
export function fetchGetRoleButtons(roleId: number) {
  return request<Api.SystemManage.RoleButton[]>({
    url: '/systemManage/getRoleButtons',
    method: 'get',
    params: { roleId }
  });
}

/** save button authorization for role */
export function fetchSaveRoleButton(data: Api.SystemManage.RoleButtonOperateParams) {
  return request<null>({
    url: '/systemManage/saveRoleButton',
    method: 'post',
    data
  });
}

/** add menu */
export function fetchAddMenu(data: Api.SystemManage.MenuOperateParams) {
  return request<null>({
    url: '/systemManage/addMenu',
    method: 'post',
    data
  });
}

/** update menu */
export function fetchUpdateMenu(data: Api.SystemManage.MenuOperateParams) {
  return request<null>({
    url: '/systemManage/updateMenu',
    method: 'put',
    data
  });
}

/** delete menu */
export function fetchDeleteMenu(ids: number[]) {
  return request<null>({
    url: '/systemManage/deleteMenu',
    method: 'delete',
    data: { ids }
  });
}

/** get app tool list */
export function fetchGetToolList(params?: Api.SystemManage.ToolSearchParams) {
  return request<Api.SystemManage.ToolList>({
    url: '/systemManage/getToolList',
    method: 'get',
    params
  });
}

/** get app tool category list */
export function fetchGetToolCategoryList(params?: Api.SystemManage.ToolCategorySearchParams) {
  return request<Api.SystemManage.ToolCategory[]>({
    url: '/systemManage/getToolCategoryList',
    method: 'get',
    params
  });
}

/** add app tool category */
export function fetchAddToolCategory(data: Api.SystemManage.ToolCategoryOperateParams) {
  return request<null>({
    url: '/systemManage/addToolCategory',
    method: 'post',
    data
  });
}

/** update app tool category */
export function fetchUpdateToolCategory(data: Api.SystemManage.ToolCategoryOperateParams) {
  return request<null>({
    url: '/systemManage/updateToolCategory',
    method: 'put',
    data
  });
}

/** add app tool */
export function fetchAddTool(data: Api.SystemManage.ToolOperateParams) {
  return request<null>({
    url: '/systemManage/addTool',
    method: 'post',
    data
  });
}

/** update app tool */
export function fetchUpdateTool(data: Api.SystemManage.ToolOperateParams) {
  return request<null>({
    url: '/systemManage/updateTool',
    method: 'put',
    data
  });
}

/** delete app tool */
export function fetchDeleteTool(ids: number[]) {
  return request<null>({
    url: '/systemManage/deleteTool',
    method: 'delete',
    data: { ids }
  });
}

/** get admin content media upload token */
export function fetchContentMediaUploadToken(data: Api.SystemManage.ContentMediaUploadTokenParams) {
  return request<Api.SystemManage.ContentMediaUploadToken>({
    url: '/admin/content/media/upload-token',
    method: 'post',
    data
  });
}

/** get app template list */
export function fetchGetTemplateList(params?: Api.SystemManage.TemplateSearchParams) {
  return request<Api.SystemManage.TemplateList>({
    url: '/systemManage/getTemplateList',
    method: 'get',
    params
  });
}

/** get app template category list */
export function fetchGetTemplateCategoryList(params?: Api.SystemManage.TemplateCategorySearchParams) {
  return request<Api.SystemManage.TemplateCategory[]>({
    url: '/systemManage/getTemplateCategoryList',
    method: 'get',
    params
  });
}

/** add app template category */
export function fetchAddTemplateCategory(data: Api.SystemManage.TemplateCategoryOperateParams) {
  return request<null>({
    url: '/systemManage/addTemplateCategory',
    method: 'post',
    data
  });
}

/** update app template category */
export function fetchUpdateTemplateCategory(data: Api.SystemManage.TemplateCategoryOperateParams) {
  return request<null>({
    url: '/systemManage/updateTemplateCategory',
    method: 'put',
    data
  });
}

/** add app template */
export function fetchAddTemplate(data: Api.SystemManage.TemplateOperateParams) {
  return request<null>({
    url: '/systemManage/addTemplate',
    method: 'post',
    data
  });
}

/** update app template */
export function fetchUpdateTemplate(data: Api.SystemManage.TemplateOperateParams) {
  return request<null>({
    url: '/systemManage/updateTemplate',
    method: 'put',
    data
  });
}

/** delete app template */
export function fetchDeleteTemplate(ids: number[]) {
  return request<null>({
    url: '/systemManage/deleteTemplate',
    method: 'delete',
    data: { ids }
  });
}

/** get VIP plan list */
export function fetchGetVIPPlanList(params?: Api.SystemManage.VIPPlanSearchParams) {
  return request<Api.SystemManage.VIPPlanList>({
    url: '/systemManage/getVIPPlanList',
    method: 'get',
    params
  });
}

/** add VIP plan */
export function fetchAddVIPPlan(data: Api.SystemManage.VIPPlanOperateParams) {
  return request<null>({
    url: '/systemManage/addVIPPlan',
    method: 'post',
    data
  });
}

/** update VIP plan */
export function fetchUpdateVIPPlan(data: Api.SystemManage.VIPPlanOperateParams) {
  return request<null>({
    url: '/systemManage/updateVIPPlan',
    method: 'put',
    data
  });
}

/** delete VIP plan */
export function fetchDeleteVIPPlan(ids: number[]) {
  return request<null>({
    url: '/systemManage/deleteVIPPlan',
    method: 'delete',
    data: { ids }
  });
}

/** get VIP order list */
export function fetchGetVIPOrderList(params?: Api.SystemManage.VIPOrderSearchParams) {
  return request<Api.SystemManage.VIPOrderList>({
    url: '/admin/vip/orders',
    method: 'get',
    params
  });
}

/** export VIP orders */
export function fetchExportVIPOrders(data?: Api.SystemManage.VIPOrderExportParams) {
  return request<Blob, 'blob'>({
    url: '/admin/vip/orders/export',
    method: 'post',
    data,
    responseType: 'blob'
  });
}

/** close expired VIP orders */
export function fetchCloseExpiredVIPOrders(data: Api.SystemManage.VIPOrderCloseExpiredParams) {
  return request<Api.SystemManage.VIPOrderCloseExpiredResult>({
    url: '/admin/vip/orders/close-expired',
    method: 'post',
    data
  });
}

/** sync VIP order payment status */
export function fetchSyncVIPOrderPayment(orderNo: string) {
  return request<Api.SystemManage.VIPOrderPaymentSyncResult>({
    url: `/admin/vip/orders/${orderNo}/sync-payment`,
    method: 'post'
  });
}

/** refund VIP order payment */
export function fetchRefundVIPOrderPayment(orderNo: string, data: Api.SystemManage.VIPOrderRefundParams) {
  return request<Api.SystemManage.VIPOrderRefundResult>({
    url: `/admin/vip/orders/${orderNo}/refund`,
    method: 'post',
    data
  });
}

/** sync VIP order refund status */
export function fetchSyncVIPOrderRefund(orderNo: string) {
  return request<Api.SystemManage.VIPOrderRefundSyncResult>({
    url: `/admin/vip/orders/${orderNo}/sync-refund`,
    method: 'post'
  });
}

/** reconcile pending VIP order payments */
export function fetchReconcileVIPOrderPayments(data: Api.SystemManage.VIPOrderPaymentReconcileParams) {
  return request<Api.SystemManage.VIPOrderPaymentReconcileResult>({
    url: '/admin/vip/orders/reconcile-payments',
    method: 'post',
    data
  });
}

/** get user membership list */
export function fetchGetMembershipList(params?: Api.SystemManage.MembershipSearchParams) {
  return request<Api.SystemManage.MembershipList>({
    url: '/admin/memberships',
    method: 'get',
    params
  });
}

/** sync expired user memberships */
export function fetchSyncExpiredMemberships() {
  return request<Api.SystemManage.MembershipExpireSyncResult>({
    url: '/admin/memberships/sync-expired',
    method: 'post'
  });
}

/** get user asset list */
export function fetchGetAssetList(params?: Api.SystemManage.AssetSearchParams) {
  return request<Api.SystemManage.AssetList>({
    url: '/admin/assets',
    method: 'get',
    params
  });
}

/** export user assets */
export function fetchExportAssets(data?: Api.SystemManage.AssetExportParams) {
  return request<Blob, 'blob'>({
    url: '/admin/assets/export',
    method: 'post',
    data,
    responseType: 'blob'
  });
}

/** cleanup deleted user assets */
export function fetchCleanupDeletedAssets(data: Api.SystemManage.AssetCleanupParams) {
  return request<Api.SystemManage.AssetCleanupResult>({
    url: '/admin/assets/cleanup',
    method: 'post',
    data
  });
}

/** delete user assets */
export function fetchDeleteAssets(ids: number[]) {
  return request<null>({
    url: '/admin/assets',
    method: 'delete',
    data: { ids }
  });
}

/** restore user assets */
export function fetchRestoreAssets(ids: number[]) {
  return request<null>({
    url: '/admin/assets/restore',
    method: 'put',
    data: { ids }
  });
}

/** audit user assets */
export function fetchAuditAssets(data: Api.SystemManage.AssetAuditParams) {
  return request<null>({
    url: '/admin/assets/audit',
    method: 'put',
    data
  });
}

/** get feedback list */
export function fetchGetFeedbackList(params?: Api.SystemManage.FeedbackSearchParams) {
  return request<Api.SystemManage.FeedbackList>({
    url: '/admin/feedback',
    method: 'get',
    params
  });
}

/** handle feedback */
export function fetchHandleFeedback(id: number, data: Api.SystemManage.FeedbackHandleParams) {
  return request<null>({
    url: `/admin/feedback/${id}/handle`,
    method: 'put',
    data
  });
}

/** retry feedback subscribe messages */
export function fetchRetryFeedbackSubscribeMessages(limit = 20) {
  return request<Api.SystemManage.FeedbackSubscribeRetryResult>({
    url: '/admin/feedback/subscribe-messages/retry',
    method: 'post',
    data: { limit }
  });
}

/** get invite relation list */
export function fetchGetInviteList(params?: Api.SystemManage.InviteSearchParams) {
  return request<Api.SystemManage.InviteList>({
    url: '/admin/invites',
    method: 'get',
    params
  });
}

/** export invite relation list */
export function fetchExportInvites() {
  return request<Blob, 'blob'>({
    url: '/admin/invites/export',
    method: 'post',
    responseType: 'blob'
  });
}

/** get invite reward rules */
export function fetchGetInviteRewardRules() {
  return request<Api.SystemManage.InviteRewardRule[]>({
    url: '/admin/invite-reward-rules',
    method: 'get'
  });
}

/** update invite reward rule */
export function fetchUpdateInviteRewardRule(id: number, data: Api.SystemManage.InviteRewardRuleOperateParams) {
  return request<null>({
    url: `/admin/invite-reward-rules/${id}`,
    method: 'put',
    data
  });
}

/** get dashboard summary */
export function fetchGetDashboardSummary() {
  return request<Api.SystemManage.DashboardSummary>({
    url: '/admin/dashboard/summary',
    method: 'get'
  });
}

/** get dashboard trends */
export function fetchGetDashboardTrends(params?: { days?: number }) {
  return request<Api.SystemManage.DashboardTrend[]>({
    url: '/admin/dashboard/trends',
    method: 'get',
    params
  });
}

/** get production readiness check */
export function fetchGetProductionCheck() {
  return request<Api.SystemManage.ProductionCheckReport>({
    url: '/admin/dashboard/production-check',
    method: 'get'
  });
}

/** get miniapp config */
export function fetchGetMiniappConfig() {
  return request<Api.SystemManage.MiniappConfig>({
    url: '/systemManage/miniappConfig',
    method: 'get'
  });
}

/** update miniapp config */
export function fetchUpdateMiniappConfig(data: Api.SystemManage.MiniappConfigOperateParams) {
  return request<null>({
    url: '/systemManage/miniappConfig',
    method: 'put',
    data
  });
}

/** test miniapp config */
export function fetchTestMiniappConfig() {
  return request<Api.SystemManage.SettingProbeResult>({
    url: '/systemManage/miniappConfig/test',
    method: 'post'
  });
}

/** get payment config */
export function fetchGetPaymentConfig() {
  return request<Api.SystemManage.PaymentConfig>({
    url: '/systemManage/paymentConfig',
    method: 'get'
  });
}

/** update payment config */
export function fetchUpdatePaymentConfig(data: Api.SystemManage.PaymentConfigOperateParams) {
  return request<null>({
    url: '/systemManage/paymentConfig',
    method: 'put',
    data
  });
}

/** test payment config */
export function fetchTestPaymentConfig() {
  return request<Api.SystemManage.SettingProbeResult>({
    url: '/systemManage/paymentConfig/test',
    method: 'post'
  });
}

/** get storage config */
export function fetchGetStorageConfig() {
  return request<Api.SystemManage.StorageConfig>({
    url: '/systemManage/storageConfig',
    method: 'get'
  });
}

/** update storage config */
export function fetchUpdateStorageConfig(data: Api.SystemManage.StorageConfigOperateParams) {
  return request<null>({
    url: '/systemManage/storageConfig',
    method: 'put',
    data
  });
}

/** run storage config check */
export function fetchCheckStorageConfig() {
  return request<Api.SystemManage.SettingProbeResult>({
    url: '/systemManage/storageConfig/check',
    method: 'post'
  });
}

/** get system setting */
export function fetchGetSystemSetting() {
  return request<Api.SystemManage.SystemSetting>({
    url: '/systemManage/systemSetting',
    method: 'get'
  });
}

/** update system setting */
export function fetchUpdateSystemSetting(data: Api.SystemManage.SystemSettingOperateParams) {
  return request<null>({
    url: '/systemManage/systemSetting',
    method: 'put',
    data
  });
}

/** run system setting check */
export function fetchCheckSystemSetting() {
  return request<Api.SystemManage.SettingProbeResult>({
    url: '/systemManage/systemSetting/check',
    method: 'post'
  });
}

/** test content safety gateway */
export function fetchTestContentSafetyGateway(data: Api.SystemManage.SystemSettingOperateParams) {
  return request<Api.SystemManage.SettingProbeResult>({
    url: '/systemManage/systemSetting/content-safety/test',
    method: 'post',
    data
  });
}

/** get audit logs */
export function fetchGetAuditLogList(params?: Api.SystemManage.AuditLogSearchParams) {
  return request<Api.SystemManage.AuditLogList>({
    url: '/admin/audit-logs',
    method: 'get',
    params
  });
}

/** export audit logs */
export function fetchExportAuditLogs(data?: Api.SystemManage.AuditLogExportParams) {
  return request<Blob, 'blob'>({
    url: '/admin/audit-logs/export',
    method: 'post',
    data,
    responseType: 'blob'
  });
}

/** cleanup audit logs */
export function fetchCleanupAuditLogs(data: Api.SystemManage.AuditLogCleanupParams) {
  return request<Api.SystemManage.AuditLogCleanupResult>({
    url: '/admin/audit-logs/cleanup',
    method: 'post',
    data
  });
}

/** get audit logs via systemManage compatibility route */
export function fetchGetSystemAuditLogList(params?: Api.SystemManage.AuditLogSearchParams) {
  return request<Api.SystemManage.AuditLogList>({
    url: '/systemManage/auditLogs',
    method: 'get',
    params
  });
}

/** get AI provider list */
export function fetchGetAIProviderList(params?: Api.SystemManage.AIProviderSearchParams) {
  return request<Api.SystemManage.AIProviderList>({
    url: '/systemManage/getAIProviderList',
    method: 'get',
    params
  });
}

/** get commerce suite AI provider readiness */
export function fetchGetCommerceSuiteReadiness() {
  return request<Api.SystemManage.CommerceSuiteReadinessReport>({
    url: '/systemManage/commerceSuiteReadiness',
    method: 'get'
  });
}

/** add AI provider */
export function fetchAddAIProvider(data: Api.SystemManage.AIProviderOperateParams) {
  return request<null>({
    url: '/systemManage/addAIProvider',
    method: 'post',
    data
  });
}

/** update AI provider */
export function fetchUpdateAIProvider(data: Api.SystemManage.AIProviderOperateParams) {
  return request<null>({
    url: '/systemManage/updateAIProvider',
    method: 'put',
    data
  });
}

/** delete AI provider */
export function fetchDeleteAIProvider(ids: number[]) {
  return request<null>({
    url: '/systemManage/deleteAIProvider',
    method: 'delete',
    data: { ids }
  });
}

/** test AI provider route */
export function fetchTestAIProvider(id: number, data?: Api.SystemManage.AIProviderProbeParams) {
  return request<Api.SystemManage.AIProviderProbeResult>({
    url: `/systemManage/testAIProvider/${id}`,
    method: 'post',
    data
  });
}

/** health check AI provider */
export function fetchHealthCheckAIProvider(id: number) {
  return request<Api.SystemManage.AIProviderProbeResult>({
    url: `/systemManage/healthCheckAIProvider/${id}`,
    method: 'post'
  });
}

/** list AI provider models */
export function fetchListAIProviderModels(data: Api.SystemManage.AIProviderOperateParams) {
  return request<Api.SystemManage.AIProviderModelInfo[]>({
    url: '/systemManage/listAIProviderModels',
    method: 'post',
    data
  });
}

/** get AI task list */
export function fetchGetAITaskList(params?: Api.SystemManage.AITaskSearchParams) {
  return request<Api.SystemManage.AITaskList>({
    url: '/systemManage/getAITaskList',
    method: 'get',
    params
  });
}

/** get AI task detail */
export function fetchGetAITaskDetail(id: number) {
  return request<Api.SystemManage.AITaskDetail>({
    url: `/systemManage/getAITaskDetail/${id}`,
    method: 'get'
  });
}

/** refund AI task points */
export function fetchRefundAITask(id: number, data: Api.SystemManage.AITaskRefundParams) {
  return request<Api.SystemManage.AITask>({
    url: `/systemManage/refundAITask/${id}`,
    method: 'post',
    data
  });
}

/** retry AI task */
export function fetchRetryAITask(id: number, data: Api.SystemManage.AITaskRetryParams) {
  return request<Api.SystemManage.AITask>({
    url: `/systemManage/retryAITask/${id}`,
    method: 'post',
    data
  });
}

/** retry one AI suite item */
export function fetchRetryAITaskSuiteItem(id: number, data: Api.SystemManage.AITaskSuiteItemRetryParams) {
  return request<Api.SystemManage.AITask>({
    url: `/systemManage/retryAITaskSuiteItem/${id}`,
    method: 'post',
    data
  });
}

/** get provider call log list */
export function fetchGetProviderCallLogList(params?: Api.SystemManage.ProviderCallLogSearchParams) {
  return request<Api.SystemManage.ProviderCallLogList>({
    url: '/systemManage/getProviderCallLogList',
    method: 'get',
    params
  });
}

/** get commerce suite cost summary */
export function fetchGetCommerceSuiteCostSummary(params?: Api.SystemManage.CommerceSuiteCostSummaryParams) {
  return request<Api.SystemManage.CommerceSuiteCostSummary>({
    url: '/systemManage/getCommerceSuiteCostSummary',
    method: 'get',
    params
  });
}
