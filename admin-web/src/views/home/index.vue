<script setup lang="tsx">
import { computed, onMounted, ref } from 'vue';
import type { Component } from 'vue';
import type { DataTableColumns } from 'naive-ui';
import type { RouteKey } from '@elegant-router/types';
import { NAlert, NButton, NCard, NDataTable, NGi, NGrid, NList, NListItem, NSpin, NSpace, NTag, NThing } from 'naive-ui';
import { useAuthStore } from '@/store/modules/auth';
import { useRouterPush } from '@/hooks/common/router';
import {
  fetchGetDashboardSummary,
  fetchGetDashboardTrends,
  fetchGetProductionCheck,
  fetchGetRoleList,
  fetchGetUserList
} from '@/service/api';
import { enableStatusRecord, userGenderRecord } from '@/constants/business';
import { $t } from '@/locales';
import IconIcRoundManageAccounts from '~icons/ic/round-manage-accounts';
import IconCarbonUserRole from '~icons/carbon/user-role';
import IconMaterialSymbolsRoute from '~icons/material-symbols/route';
import IconMaterialSymbolsReceiptLongOutline from '~icons/material-symbols/receipt-long-outline';
import IconMaterialSymbolsTaskAlt from '~icons/material-symbols/task-alt';
import IconMaterialSymbolsFeedbackOutline from '~icons/material-symbols/feedback-outline';
import IconIcRoundPerson from '~icons/ic/round-person';
import IconMdiCrownOutline from '~icons/mdi/crown-outline';

defineOptions({
  name: 'Home'
});

interface StatItem {
  key: string;
  label: string;
  value: number;
  icon: Component;
  tone: string;
}

interface QuickAction {
  key: RouteKey;
  label: string;
  icon: Component;
  type: 'primary' | 'info' | 'warning';
}

const authStore = useAuthStore();
const { routerPushByKey } = useRouterPush();

const loading = ref(true);
const userTotal = ref(0);
const membershipTotal = ref(0);
const paidOrderTotal = ref(0);
const revenueCents = ref(0);
const grossRevenueCents = ref(0);
const refundCents = ref(0);
const aiTaskTotal = ref(0);
const aiSuccessTasks = ref(0);
const aiFailedTasks = ref(0);
const aiSuccessRate = ref(0);
const providerCost = ref(0);
const avgLatencyMs = ref(0);
const feedbackPending = ref(0);
const recentUsers = ref<Api.SystemManage.User[]>([]);
const recentRoles = ref<Api.SystemManage.Role[]>([]);
const sevenDayTrends = ref<Api.SystemManage.DashboardTrend[]>([]);
const thirtyDayTrends = ref<Api.SystemManage.DashboardTrend[]>([]);
const productionCheck = ref<Api.SystemManage.ProductionCheckReport | null>(null);

const backendUrl = import.meta.env.VITE_SERVICE_BASE_URL || '-';

const statusTypeMap: Record<Api.Common.EnableStatus, NaiveUI.ThemeColor> = {
  '1': 'success',
  '2': 'warning'
};

const genderTypeMap: Record<Api.SystemManage.UserGender, NaiveUI.ThemeColor> = {
  '1': 'primary',
  '2': 'error'
};

const checkStatusTypeMap: Record<Api.SystemManage.ProductionCheckStatus, NaiveUI.ThemeColor> = {
  ok: 'success',
  warn: 'warning',
  fail: 'error'
};

const checkStatusTextMap: Record<Api.SystemManage.ProductionCheckStatus, string> = {
  ok: '通过',
  warn: '需关注',
  fail: '阻塞'
};

const checkStatusPriorityMap: Record<Api.SystemManage.ProductionCheckStatus, number> = {
  fail: 0,
  warn: 1,
  ok: 2
};

const stats = computed<StatItem[]>(() => [
  {
    key: 'userTotal',
    label: $t('page.home.userCount'),
    value: userTotal.value,
    icon: IconIcRoundPerson,
    tone: 'bg-primary/10 text-primary'
  },
  {
    key: 'membershipTotal',
    label: '有效会员',
    value: membershipTotal.value,
    icon: IconMdiCrownOutline,
    tone: 'bg-success/10 text-success'
  },
  {
    key: 'paidOrderTotal',
    label: '支付订单',
    value: paidOrderTotal.value,
    icon: IconMaterialSymbolsReceiptLongOutline,
    tone: 'bg-warning/10 text-warning'
  },
  {
    key: 'aiTaskTotal',
    label: 'AI任务',
    value: aiTaskTotal.value,
    icon: IconMaterialSymbolsTaskAlt,
    tone: 'bg-info/10 text-info'
  },
  {
    key: 'grossRevenueCents',
    label: '毛收入(元)',
    value: Math.round(grossRevenueCents.value / 100),
    icon: IconIcRoundManageAccounts,
    tone: 'bg-primary/10 text-primary'
  },
  {
    key: 'refundCents',
    label: '退款额(元)',
    value: Math.round(refundCents.value / 100),
    icon: IconMaterialSymbolsReceiptLongOutline,
    tone: 'bg-error/10 text-error'
  },
  {
    key: 'revenueCents',
    label: '净收入(元)',
    value: Math.round(revenueCents.value / 100),
    icon: IconIcRoundManageAccounts,
    tone: 'bg-success/10 text-success'
  },
  {
    key: 'feedbackPending',
    label: '待处理反馈',
    value: feedbackPending.value,
    icon: IconMaterialSymbolsFeedbackOutline,
    tone: 'bg-error/10 text-error'
  }
]);

const quickActions = computed<QuickAction[]>(() => [
  {
    key: 'manage_user',
    label: $t('page.manage.user.title'),
    icon: IconIcRoundManageAccounts,
    type: 'primary'
  },
  {
    key: 'manage_role',
    label: $t('page.manage.role.title'),
    icon: IconCarbonUserRole,
    type: 'info'
  },
  {
    key: 'manage_menu',
    label: $t('page.manage.menu.title'),
    icon: IconMaterialSymbolsRoute,
    type: 'warning'
  },
  {
    key: 'user-center',
    label: $t('common.userCenter'),
    icon: IconIcRoundPerson,
    type: 'primary'
  }
]);

const userColumns = computed<DataTableColumns<Api.SystemManage.User>>(() => [
  {
    key: 'index',
    title: $t('common.index'),
    width: 64,
    align: 'center',
    render: (_row, index) => index + 1
  },
  {
    key: 'userName',
    title: $t('page.home.userName'),
    minWidth: 120
  },
  {
    key: 'nickName',
    title: $t('page.home.nickName'),
    minWidth: 120
  },
  {
    key: 'userGender',
    title: $t('page.home.gender'),
    width: 100,
    align: 'center',
    render: row => {
      if (row.userGender === null) {
        return '-';
      }

      return <NTag type={genderTypeMap[row.userGender]}>{$t(userGenderRecord[row.userGender])}</NTag>;
    }
  },
  {
    key: 'status',
    title: $t('page.home.status'),
    width: 100,
    align: 'center',
    render: row => {
      if (row.status === null) {
        return '-';
      }

      return <NTag type={statusTypeMap[row.status]}>{$t(enableStatusRecord[row.status])}</NTag>;
    }
  }
]);

const trendColumns = computed<DataTableColumns<Api.SystemManage.DashboardTrend>>(() => [
  { key: 'date', title: '日期', width: 120 },
  { key: 'newUsers', title: '新增用户', align: 'center', width: 100 },
  { key: 'paidOrders', title: '支付订单', align: 'center', width: 100 },
  {
    key: 'revenueCents',
    title: '净收入',
    align: 'right',
    width: 100,
    render: row => formatCurrency(row.revenueCents)
  },
  {
    key: 'refundCents',
    title: '退款',
    align: 'right',
    width: 100,
    render: row => formatCurrency(row.refundCents)
  },
  { key: 'aiTasks', title: 'AI任务', align: 'center', width: 90 },
  { key: 'aiSuccessTasks', title: '成功任务', align: 'center', width: 100 },
  {
    key: 'providerCost',
    title: '渠道成本',
    align: 'right',
    width: 100,
    render: row => formatCost(row.providerCost)
  }
]);

const thirtyDaySummary = computed(() => {
  return thirtyDayTrends.value.reduce(
    (acc, item) => {
      acc.newUsers += item.newUsers;
      acc.paidOrders += item.paidOrders;
      acc.revenueCents += item.revenueCents;
      acc.grossRevenueCents += item.grossRevenueCents;
      acc.refundCents += item.refundCents;
      acc.aiTasks += item.aiTasks;
      acc.aiSuccessTasks += item.aiSuccessTasks;
      acc.providerCost += item.providerCost;
      return acc;
    },
    {
      newUsers: 0,
      paidOrders: 0,
      revenueCents: 0,
      grossRevenueCents: 0,
      refundCents: 0,
      aiTasks: 0,
      aiSuccessTasks: 0,
      providerCost: 0
    }
  );
});

const aiSuccessRatePercent = computed(() => `${Math.round(aiSuccessRate.value * 1000) / 10}%`);
const aiFailureRatePercent = computed(() => {
  const failedRate = aiTaskTotal.value > 0 ? aiFailedTasks.value / aiTaskTotal.value : 0;
  return `${Math.round(failedRate * 1000) / 10}%`;
});
const productionCheckIssueItems = computed(() => {
  const items = productionCheck.value?.items.filter(item => item.status !== 'ok') || [];

  return [...items]
    .sort((prev, next) => checkStatusPriorityMap[prev.status] - checkStatusPriorityMap[next.status])
    .slice(0, 6);
});
const productionCheckOkCount = computed(() => productionCheck.value?.items.filter(item => item.status === 'ok').length || 0);
const productionCheckWarnCount = computed(
  () => productionCheck.value?.items.filter(item => item.status === 'warn').length || 0
);
const productionCheckFailCount = computed(
  () => productionCheck.value?.items.filter(item => item.status === 'fail').length || 0
);
const productionCheckAlertType = computed(() => {
  if (!productionCheck.value) {
    return 'default';
  }
  if (productionCheckFailCount.value > 0) {
    return 'error';
  }
  if (productionCheckWarnCount.value > 0) {
    return 'warning';
  }
  return 'success';
});
const productionCheckAlertTitle = computed(() => {
  if (productionCheckFailCount.value > 0) {
    return `存在 ${productionCheckFailCount.value} 个上线阻塞项`;
  }
  if (productionCheckWarnCount.value > 0) {
    return `存在 ${productionCheckWarnCount.value} 个需关注项`;
  }
  return '生产自检已通过';
});
const productionCheckAlertDescription = computed(() => {
  if (!productionCheck.value) {
    return '';
  }
  if (productionCheckFailCount.value > 0) {
    return '请先处理阻塞项，再继续发布或切换生产流量。';
  }
  if (productionCheckWarnCount.value > 0) {
    return '当前配置可用于本地预览，正式上线前仍需逐项确认。';
  }
  return '当前自检项没有发现阻塞或关注项。';
});

function handleQuickAction(routeKey: RouteKey) {
  routerPushByKey(routeKey);
}

async function loadDashboard() {
  loading.value = true;

  try {
    const [summaryRes, trends7Res, trends30Res, checkRes, userRes, roleRes] = await Promise.all([
      fetchGetDashboardSummary(),
      fetchGetDashboardTrends({ days: 7 }),
      fetchGetDashboardTrends({ days: 30 }),
      fetchGetProductionCheck(),
      fetchGetUserList({ current: 1, size: 5 }),
      fetchGetRoleList({ current: 1, size: 5 })
    ]);

    if (!summaryRes.error && summaryRes.data) {
      userTotal.value = summaryRes.data.users;
      membershipTotal.value = summaryRes.data.memberships;
      paidOrderTotal.value = summaryRes.data.paidOrders;
      revenueCents.value = summaryRes.data.revenueCents;
      grossRevenueCents.value = summaryRes.data.grossRevenueCents;
      refundCents.value = summaryRes.data.refundCents;
      aiTaskTotal.value = summaryRes.data.aiTasks;
      aiSuccessTasks.value = summaryRes.data.aiSuccessTasks;
      aiFailedTasks.value = summaryRes.data.aiFailedTasks;
      aiSuccessRate.value = summaryRes.data.aiSuccessRate;
      providerCost.value = summaryRes.data.providerCost;
      avgLatencyMs.value = summaryRes.data.avgLatencyMs;
      feedbackPending.value = summaryRes.data.feedbackPending;
    }

    if (!trends7Res.error && trends7Res.data) {
      sevenDayTrends.value = trends7Res.data;
    }

    if (!trends30Res.error && trends30Res.data) {
      thirtyDayTrends.value = trends30Res.data;
    }

    if (!checkRes.error && checkRes.data) {
      productionCheck.value = checkRes.data;
    }

    if (!userRes.error && userRes.data) {
      recentUsers.value = userRes.data.records;
    }

    if (!roleRes.error && roleRes.data) {
      recentRoles.value = roleRes.data.records;
    }
  } finally {
    loading.value = false;
  }
}

async function refreshProductionCheck() {
  const { error, data } = await fetchGetProductionCheck();
  if (!error && data) {
    productionCheck.value = data;
  }
}

function formatCurrency(cents: number) {
  return (cents / 100).toFixed(2);
}

function formatCost(cost: number) {
  return cost.toFixed(4);
}

function formatDateTime(value: string) {
  const date = new Date(value);

  if (Number.isNaN(date.getTime())) {
    return value || '-';
  }

  return date.toLocaleString();
}

onMounted(loadDashboard);
</script>

<template>
  <NSpin :show="loading">
    <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
      <NCard :bordered="false" class="card-wrapper">
        <div class="flex flex-col gap-16px lg:flex-row lg:items-start lg:justify-between">
          <div class="flex min-w-0 items-start gap-16px">
            <div class="flex size-60px shrink-0 items-center justify-center rounded-12px bg-primary/10 text-primary">
              <SystemLogo class="size-34px" />
            </div>
            <div class="min-w-0">
              <div class="flex flex-wrap items-center gap-8px">
                <h1 class="text-20px font-semibold text-#1f1f1f dark:text-#f5f5f5">
                  {{ $t('page.home.title') }}
                </h1>
                <NTag size="small" type="primary" round>{{ $t('page.home.backendAddress') }}: {{ backendUrl }}</NTag>
              </div>
              <p class="mt-4px text-14px text-#666 dark:text-#999">
                {{ $t('page.home.subtitle') }}
              </p>
              <div class="mt-8px flex flex-wrap gap-8px">
                <NTag size="small" type="info" round>
                  {{ $t('page.home.currentAccount') }}: {{ authStore.userInfo.userName || '-' }}
                </NTag>
                <NTag v-for="role in authStore.userInfo.roles" :key="role" size="small" round>
                  {{ role }}
                </NTag>
                <NTag v-if="!authStore.userInfo.roles.length" size="small" round>
                  {{ $t('page.home.noRole') }}
                </NTag>
              </div>
            </div>
          </div>
          <NSpace vertical :size="6" class="shrink-0 text-14px text-#666 dark:text-#999">
            <div>{{ $t('page.home.greeting', { userName: authStore.userInfo.userName || '-' }) }}</div>
            <div>{{ $t('page.home.currentRoles') }}: {{ authStore.userInfo.roles.join(' / ') || '-' }}</div>
          </NSpace>
        </div>
      </NCard>

      <NCard title="生产上线自检" :bordered="false" size="small" class="card-wrapper">
        <template #header-extra>
          <NButton size="small" quaternary @click="refreshProductionCheck">刷新自检</NButton>
        </template>
        <div v-if="productionCheck" class="grid gap-12px lg:grid-cols-[220px_1fr]">
          <div class="rounded-8px bg-#f6f7f9 p-14px dark:bg-#18181c">
            <div class="flex items-center justify-between gap-8px">
              <span class="text-13px text-#666 dark:text-#aaa">当前模式</span>
              <NTag size="small" round>{{ productionCheck.mode }}</NTag>
            </div>
            <div class="mt-12px flex items-center justify-between gap-8px">
              <span class="text-13px text-#666 dark:text-#aaa">自检状态</span>
              <NTag :type="checkStatusTypeMap[productionCheck.status]" round>
                {{ checkStatusTextMap[productionCheck.status] }}
              </NTag>
            </div>
            <div class="mt-12px grid grid-cols-3 gap-8px text-center">
              <div class="rounded-6px bg-white p-8px dark:bg-#101014">
                <p class="text-12px text-#888">通过</p>
                <p class="mt-4px text-18px font-semibold text-success">{{ productionCheckOkCount }}</p>
              </div>
              <div class="rounded-6px bg-white p-8px dark:bg-#101014">
                <p class="text-12px text-#888">关注</p>
                <p class="mt-4px text-18px font-semibold text-warning">{{ productionCheckWarnCount }}</p>
              </div>
              <div class="rounded-6px bg-white p-8px dark:bg-#101014">
                <p class="text-12px text-#888">阻塞</p>
                <p class="mt-4px text-18px font-semibold text-error">{{ productionCheckFailCount }}</p>
              </div>
            </div>
            <div class="mt-12px text-12px text-#888">检查时间：{{ formatDateTime(productionCheck.checkedAt) }}</div>
          </div>
          <NSpace vertical :size="10">
            <NAlert :type="productionCheckAlertType" :title="productionCheckAlertTitle" :bordered="false">
              {{ productionCheckAlertDescription }}
            </NAlert>
            <NList v-if="productionCheckIssueItems.length" hoverable>
              <NListItem v-for="item in productionCheckIssueItems" :key="item.key">
                <NThing :title="item.label" :description="item.message">
                  <template #header-extra>
                    <NTag size="small" :type="checkStatusTypeMap[item.status]">
                      {{ checkStatusTextMap[item.status] }}
                    </NTag>
                  </template>
                </NThing>
              </NListItem>
            </NList>
          </NSpace>
        </div>
        <div v-else class="text-14px text-#888">暂无自检结果</div>
      </NCard>

      <NGrid :x-gap="16" :y-gap="16" cols="24" responsive="screen" item-responsive>
        <NGi v-for="item in stats" :key="item.key" span="24 s:12 m:6">
          <NCard :bordered="false" class="card-wrapper">
            <div class="flex items-center justify-between gap-12px">
              <div class="min-w-0">
                <p class="text-12px text-#888">{{ item.label }}</p>
                <p class="mt-8px text-28px font-semibold text-#1f1f1f dark:text-#f5f5f5">
                  {{ item.value }}
                </p>
              </div>
              <div class="flex size-44px shrink-0 items-center justify-center rounded-12px" :class="item.tone">
                <component :is="item.icon" class="text-22px" />
              </div>
            </div>
          </NCard>
        </NGi>
      </NGrid>

      <NGrid :x-gap="16" :y-gap="16" cols="24" responsive="screen" item-responsive>
        <NGi span="24 s:24 m:16">
          <NCard title="最近 7 天运营趋势" :bordered="false" size="small" class="card-wrapper">
            <NDataTable
              :columns="trendColumns"
              :data="sevenDayTrends"
              :bordered="false"
              :loading="loading"
              :scroll-x="710"
              size="small"
              remote
              :row-key="row => row.date"
            />
          </NCard>
        </NGi>
        <NGi span="24 s:24 m:8">
          <NCard title="AI 与成本概览" :bordered="false" size="small" class="card-wrapper">
            <div class="grid grid-cols-2 gap-12px">
              <div class="rounded-8px bg-#f6f7f9 p-12px dark:bg-#18181c">
                <p class="text-12px text-#888">成功率</p>
                <p class="mt-6px text-22px font-semibold">{{ aiSuccessRatePercent }}</p>
              </div>
              <div class="rounded-8px bg-#f6f7f9 p-12px dark:bg-#18181c">
                <p class="text-12px text-#888">失败率</p>
                <p class="mt-6px text-22px font-semibold">{{ aiFailureRatePercent }}</p>
              </div>
              <div class="rounded-8px bg-#f6f7f9 p-12px dark:bg-#18181c">
                <p class="text-12px text-#888">成功/失败</p>
                <p class="mt-6px text-22px font-semibold">{{ aiSuccessTasks }} / {{ aiFailedTasks }}</p>
              </div>
              <div class="rounded-8px bg-#f6f7f9 p-12px dark:bg-#18181c">
                <p class="text-12px text-#888">平均耗时</p>
                <p class="mt-6px text-22px font-semibold">{{ avgLatencyMs }}ms</p>
              </div>
              <div class="rounded-8px bg-#f6f7f9 p-12px dark:bg-#18181c">
                <p class="text-12px text-#888">累计渠道成本</p>
                <p class="mt-6px text-22px font-semibold">{{ formatCost(providerCost) }}</p>
              </div>
              <div class="rounded-8px bg-#f6f7f9 p-12px dark:bg-#18181c">
                <p class="text-12px text-#888">30 天净收入</p>
                <p class="mt-6px text-22px font-semibold">{{ formatCurrency(thirtyDaySummary.revenueCents) }}</p>
              </div>
            </div>
          </NCard>
        </NGi>
      </NGrid>

      <NCard title="最近 30 天汇总" :bordered="false" size="small" class="card-wrapper">
        <NGrid :x-gap="12" :y-gap="12" cols="24" responsive="screen" item-responsive>
          <NGi span="12 s:8 m:4">
            <NThing title="新增用户" :description="String(thirtyDaySummary.newUsers)" />
          </NGi>
          <NGi span="12 s:8 m:4">
            <NThing title="支付订单" :description="String(thirtyDaySummary.paidOrders)" />
          </NGi>
          <NGi span="12 s:8 m:4">
            <NThing title="净收入" :description="formatCurrency(thirtyDaySummary.revenueCents)" />
          </NGi>
          <NGi span="12 s:8 m:4">
            <NThing title="毛收入" :description="formatCurrency(thirtyDaySummary.grossRevenueCents)" />
          </NGi>
          <NGi span="12 s:8 m:4">
            <NThing title="退款额" :description="formatCurrency(thirtyDaySummary.refundCents)" />
          </NGi>
          <NGi span="12 s:8 m:4">
            <NThing title="AI任务" :description="String(thirtyDaySummary.aiTasks)" />
          </NGi>
          <NGi span="12 s:8 m:4">
            <NThing title="成功任务" :description="String(thirtyDaySummary.aiSuccessTasks)" />
          </NGi>
          <NGi span="12 s:8 m:4">
            <NThing title="渠道成本" :description="formatCost(thirtyDaySummary.providerCost)" />
          </NGi>
        </NGrid>
      </NCard>

      <NGrid :x-gap="16" :y-gap="16" cols="24" responsive="screen" item-responsive>
        <NGi span="24 s:24 m:16">
          <NCard :title="$t('page.home.recentUsers')" :bordered="false" size="small" class="card-wrapper">
            <NDataTable
              :columns="userColumns"
              :data="recentUsers"
              :bordered="false"
              :loading="loading"
              :scroll-x="640"
              size="small"
              remote
              :row-key="row => row.id"
            />
          </NCard>
        </NGi>
        <NGi span="24 s:24 m:8">
          <NSpace vertical :size="16">
            <NCard :title="$t('page.home.quickActions')" :bordered="false" size="small" class="card-wrapper">
              <div class="grid gap-8px">
                <NButton
                  v-for="action in quickActions"
                  :key="action.key"
                  :type="action.type"
                  size="large"
                  ghost
                  block
                  @click="handleQuickAction(action.key)"
                >
                  <template #icon>
                    <component :is="action.icon" />
                  </template>
                  {{ action.label }}
                </NButton>
              </div>
            </NCard>
            <NCard :title="$t('page.home.recentRoles')" :bordered="false" size="small" class="card-wrapper">
              <NList v-if="recentRoles.length" hoverable clickable>
                <NListItem v-for="role in recentRoles" :key="role.id">
                  <NThing :title="role.roleName" :description="role.roleDesc || '-'">
                    <template #header-extra>
                      <NSpace :size="6">
                        <NTag size="small" type="info">{{ role.roleCode }}</NTag>
                        <NTag v-if="role.status !== null" size="small" :type="statusTypeMap[role.status]">
                          {{ $t(enableStatusRecord[role.status]) }}
                        </NTag>
                      </NSpace>
                    </template>
                  </NThing>
                </NListItem>
              </NList>
              <NTag v-else type="default" size="small">
                {{ $t('common.noData') }}
              </NTag>
            </NCard>
          </NSpace>
        </NGi>
      </NGrid>
    </div>
  </NSpin>
</template>

<style scoped></style>
