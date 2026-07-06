import type { RouteComponent } from 'vue-router';
import type { LastLevelRouteKey, RouteLayout } from '@elegant-router/types';

import BaseLayout from '@/layouts/base-layout/index.vue';
import BlankLayout from '@/layouts/blank-layout/index.vue';

export const layouts: Record<RouteLayout, RouteComponent | (() => Promise<RouteComponent>)> = {
  base: BaseLayout,
  blank: BlankLayout
};

export const views: Partial<Record<LastLevelRouteKey, RouteComponent | (() => Promise<RouteComponent>)>> = {
  403: () => import('@/views/_builtin/403/index.vue'),
  404: () => import('@/views/_builtin/404/index.vue'),
  500: () => import('@/views/_builtin/500/index.vue'),
  'iframe-page': () => import('@/views/_builtin/iframe-page/[url].vue'),
  login: () => import('@/views/_builtin/login/index.vue'),
  home: () => import('@/views/home/index.vue'),
  'manage_ai-provider': () => import('@/views/manage/ai-provider/index.vue'),
  'manage_ai-task': () => import('@/views/manage/ai-task/index.vue'),
  'manage_app-user': () => import('@/views/manage/app-user/index.vue'),
  manage_asset: () => import('@/views/manage/asset/index.vue'),
  'manage_audit-log': () => import('@/views/manage/audit-log/index.vue'),
  manage_feedback: () => import('@/views/manage/feedback/index.vue'),
  'manage_invite-reward-rule': () => import('@/views/manage/invite-reward-rule/index.vue'),
  manage_invite: () => import('@/views/manage/invite/index.vue'),
  manage_membership: () => import('@/views/manage/membership/index.vue'),
  manage_menu: () => import('@/views/manage/menu/index.vue'),
  'manage_miniapp-config': () => import('@/views/manage/miniapp-config/index.vue'),
  'manage_payment-config': () => import('@/views/manage/payment-config/index.vue'),
  'manage_points-ledger': () => import('@/views/manage/points-ledger/index.vue'),
  'manage_provider-call-log': () => import('@/views/manage/provider-call-log/index.vue'),
  manage_role: () => import('@/views/manage/role/index.vue'),
  'manage_storage-config': () => import('@/views/manage/storage-config/index.vue'),
  'manage_system-setting': () => import('@/views/manage/system-setting/index.vue'),
  manage_template: () => import('@/views/manage/template/index.vue'),
  manage_tool: () => import('@/views/manage/tool/index.vue'),
  'manage_user-detail': () => import('@/views/manage/user-detail/[id].vue'),
  manage_user: () => import('@/views/manage/user/index.vue'),
  'manage_vip-order': () => import('@/views/manage/vip-order/index.vue'),
  'manage_vip-plan': () => import('@/views/manage/vip-plan/index.vue'),
  'user-center': () => import('@/views/user-center/index.vue')
};
