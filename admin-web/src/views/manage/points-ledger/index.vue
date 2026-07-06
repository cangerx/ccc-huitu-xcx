<script setup lang="tsx">
import { onMounted, ref } from 'vue';
import { NButton, NPopconfirm, NTag } from 'naive-ui';
import {
  fetchExportPointsLedgers,
  fetchGetPointsLedgerAnomalies,
  fetchGetPointsLedgerList,
  fetchReconcilePointsBalance
} from '@/service/api';
import { useAppStore } from '@/store/modules/app';
import { useAuth } from '@/hooks/business/auth';
import { defaultTransform, useNaivePaginatedTable } from '@/hooks/common/table';
import { $t } from '@/locales';

defineOptions({ name: 'ManagePointsLedger' });

const appStore = useAppStore();
const { hasButtonAuth } = useAuth();
const exportLoading = ref(false);
const anomalyLoading = ref(false);
const anomalyThreshold = ref(1000);
const anomalySummary = ref<Api.SystemManage.PointsLedgerAnomalySummary | null>(null);
const reconcileLoadingUserId = ref<number | null>(null);

const bizTypeOptions = [
  { label: 'AI消耗', value: 'ai_consume' },
  { label: 'AI退款', value: 'ai_refund' },
  { label: '会员赠送', value: 'vip_gift' },
  { label: '邀请奖励', value: 'invite_reward' },
  { label: '手工调整', value: 'manual_adjust' }
];

const directionOptions = [
  { label: '增加', value: 'credit' },
  { label: '扣减', value: 'debit' }
];

const searchParams = ref<Api.SystemManage.PointsLedgerSearchParams>({
  current: 1,
  size: 10,
  userId: null,
  bizType: null,
  bizId: null,
  direction: null,
  keyword: null,
  startAt: null,
  endAt: null
});

const { columns, columnChecks, data, getData, getDataByPage, loading, mobilePagination } = useNaivePaginatedTable({
  api: () => fetchGetPointsLedgerList(searchParams.value),
  transform: response => defaultTransform(response),
  onPaginationParamsChange: params => {
    searchParams.value.current = params.page || 1;
    searchParams.value.size = params.pageSize || 10;
  },
  columns: () => [
    { key: 'id', title: '流水ID', align: 'center', width: 90 },
    { key: 'userId', title: '用户ID', align: 'center', width: 110 },
    {
      key: 'bizType',
      title: '业务类型',
      align: 'center',
      width: 120,
      render: row => <NTag type={bizTypeTag(row.bizType)}>{bizTypeLabel(row.bizType)}</NTag>
    },
    { key: 'bizId', title: '业务ID', minWidth: 150, ellipsis: { tooltip: true } },
    {
      key: 'changeAmount',
      title: '变动',
      align: 'right',
      width: 110,
      render: row => (
        <span class={row.changeAmount >= 0 ? 'text-green-600 font-600' : 'text-red-600 font-600'}>
          {row.changeAmount > 0 ? `+${row.changeAmount}` : row.changeAmount}
        </span>
      )
    },
    { key: 'balanceAfter', title: '变动后余额', align: 'right', width: 120 },
    { key: 'remark', title: '备注', minWidth: 220, ellipsis: { tooltip: true } },
    { key: 'createdAt', title: '创建时间', width: 180 }
  ]
});

const driftColumns: NaiveUI.TableColumn<Api.SystemManage.PointsBalanceDriftItem>[] = [
  { key: 'userId', title: '用户ID', align: 'center', width: 100 },
  { key: 'accountBalance', title: '账户余额', align: 'right', width: 110 },
  { key: 'latestLedgerBalanceAfter', title: '最新流水余额', align: 'right', width: 120 },
  {
    key: 'delta',
    title: '建议调整',
    align: 'right',
    width: 110,
    render: row => (
      <span class={row.delta >= 0 ? 'text-green-600 font-600' : 'text-red-600 font-600'}>
        {row.delta > 0 ? `+${row.delta}` : row.delta}
      </span>
    )
  },
  { key: 'latestLedgerId', title: '最新流水ID', align: 'center', width: 110 },
  { key: 'suggestion', title: '建议', minWidth: 260, ellipsis: { tooltip: true } },
  {
    key: 'operate',
    title: '操作',
    align: 'center',
    width: 120,
    render: row =>
      hasButtonAuth('reconcile') ? (
        <NPopconfirm onPositiveClick={() => reconcileBalance(row.userId)}>
          {{
            default: () => `确认将用户 ${row.userId} 的余额校准为最新流水余额？`,
            trigger: () => (
              <NButton size="small" type="primary" ghost loading={reconcileLoadingUserId.value === row.userId}>
                校准
              </NButton>
            )
          }}
        </NPopconfirm>
      ) : (
        <NTag size="small">只读</NTag>
      )
  }
];

function bizTypeLabel(value: string) {
  return bizTypeOptions.find(item => item.value === value)?.label || value || '-';
}

function bizTypeTag(value: string): NaiveUI.ThemeColor {
  const map: Record<string, NaiveUI.ThemeColor> = {
    ai_consume: 'warning',
    ai_refund: 'success',
    vip_gift: 'info',
    invite_reward: 'success',
    manual_adjust: 'default'
  };
  return map[value] || 'default';
}

function resetSearch() {
  Object.assign(searchParams.value, {
    current: 1,
    size: searchParams.value.size || 10,
    userId: null,
    bizType: null,
    bizId: null,
    direction: null,
    keyword: null,
    startAt: null,
    endAt: null
  });
  getDataByPage();
}

function exportParams(): Api.SystemManage.PointsLedgerSearchParams {
  return {
    ...searchParams.value,
    current: null,
    size: null
  };
}

async function exportLedgers() {
  exportLoading.value = true;
  try {
    const { error, data: blob } = await fetchExportPointsLedgers(exportParams());
    if (error || !blob) return;
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = `points-ledgers-${new Date().toISOString().replace(/[-:T]/g, '').slice(0, 14)}.csv`;
    document.body.append(link);
    link.click();
    link.remove();
    URL.revokeObjectURL(url);
    window.$message?.success('算力流水导出已开始');
  } finally {
    exportLoading.value = false;
  }
}

async function loadAnomalies() {
  anomalyLoading.value = true;
  try {
    const { error, data: result } = await fetchGetPointsLedgerAnomalies(anomalyThreshold.value);
    if (!error && result) {
      anomalySummary.value = result;
    }
  } finally {
    anomalyLoading.value = false;
  }
}

async function reconcileBalance(userId: number) {
  reconcileLoadingUserId.value = userId;
  try {
    const { error, data: result } = await fetchReconcilePointsBalance(userId, '后台按最新流水余额校准');
    if (!error && result) {
      window.$message?.success(`已校准用户 ${userId}，调整 ${result.delta}`);
      await loadAnomalies();
      getDataByPage();
    }
  } finally {
    reconcileLoadingUserId.value = null;
  }
}

onMounted(() => {
  loadAnomalies();
});
</script>

<template>
  <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
    <NCard title="异常账户摘要" :bordered="false" size="small" class="card-wrapper">
      <template #header-extra>
        <NSpace align="center">
          <NInputNumber v-model:value="anomalyThreshold" class="w-150px" :min="1" :precision="0" />
          <NButton size="small" ghost :loading="anomalyLoading" @click="loadAnomalies">刷新</NButton>
        </NSpace>
      </template>
      <NGrid responsive="screen" :x-gap="12" :y-gap="12">
        <NGi span="24 s:12 m:6">
          <NStatistic label="负余额账户" :value="anomalySummary?.negativeAccounts || 0" />
        </NGi>
        <NGi span="24 s:12 m:6">
          <NStatistic label="冻结余额账户" :value="anomalySummary?.frozenAccounts || 0" />
        </NGi>
        <NGi span="24 s:12 m:6">
          <NStatistic label="余额与最新流水不一致" :value="anomalySummary?.ledgerBalanceDrift || 0" />
        </NGi>
        <NGi span="24 s:12 m:6">
          <NStatistic label="大额变动流水" :value="anomalySummary?.largeChanges || 0" />
        </NGi>
      </NGrid>
      <NDivider />
      <NDataTable
        :columns="driftColumns"
        :data="anomalySummary?.recentBalanceDrifts || []"
        size="small"
        :pagination="false"
        :loading="anomalyLoading"
        :scroll-x="930"
        :row-key="row => row.userId"
      />
    </NCard>

    <NCard :bordered="false" size="small" class="card-wrapper">
      <NCollapse>
        <NCollapseItem title="搜索" name="points-ledger-search">
          <NForm :model="searchParams" label-placement="left" :label-width="82">
            <NGrid responsive="screen" item-responsive>
              <NFormItemGi span="24 s:12 m:6" label="用户ID" class="pr-24px">
                <NInputNumber v-model:value="searchParams.userId" class="w-full" :min="0" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="业务类型" class="pr-24px">
                <NSelect v-model:value="searchParams.bizType" :options="bizTypeOptions" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="变动方向" class="pr-24px">
                <NSelect v-model:value="searchParams.direction" :options="directionOptions" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="业务ID" class="pr-24px">
                <NInput v-model:value="searchParams.bizId" placeholder="请输入业务ID" />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="关键词" class="pr-24px">
                <NInput v-model:value="searchParams.keyword" placeholder="业务ID或备注" />
              </NFormItemGi>
              <NFormItemGi span="24 m:18" class="pr-24px">
                <NSpace class="w-full" justify="end">
                  <NButton @click="resetSearch">{{ $t('common.reset') }}</NButton>
                  <NButton type="primary" ghost @click="getDataByPage()">{{ $t('common.search') }}</NButton>
                </NSpace>
              </NFormItemGi>
            </NGrid>
          </NForm>
        </NCollapseItem>
      </NCollapse>
    </NCard>

    <NCard title="算力流水" :bordered="false" size="small" class="card-wrapper sm:flex-1-hidden">
      <template #header-extra>
        <TableHeaderOperation v-model:columns="columnChecks" :loading="loading" @refresh="getData">
          <template #prefix>
            <NButton
              v-if="hasButtonAuth('export')"
              size="small"
              type="primary"
              ghost
              :loading="exportLoading"
              @click="exportLedgers"
            >
              <template #icon>
                <icon-carbon-download class="text-icon" />
              </template>
              导出
            </NButton>
          </template>
          <template #default></template>
        </TableHeaderOperation>
      </template>
      <NDataTable
        :columns="columns"
        :data="data"
        size="small"
        :flex-height="!appStore.isMobile"
        :scroll-x="1220"
        :loading="loading"
        remote
        :row-key="row => row.id"
        :pagination="mobilePagination"
        class="sm:h-full"
      />
    </NCard>
  </div>
</template>
