<script setup lang="tsx">
import type { DataTableColumns } from 'naive-ui';
import { computed, onMounted, ref } from 'vue';
import { useRoute } from 'vue-router';
import { NTag } from 'naive-ui';
import { fetchGetCommerceSuiteCostSummary, fetchGetProviderCallLogList } from '@/service/api';
import { useAppStore } from '@/store/modules/app';
import { defaultTransform, useNaivePaginatedTable } from '@/hooks/common/table';

defineOptions({ name: 'ManageProviderCallLog' });

const appStore = useAppStore();
const route = useRoute();

const suiteCostSummary = ref<Api.SystemManage.CommerceSuiteCostSummary | null>(null);
const suiteCostLoading = ref(false);
const suiteCostDays = ref(30);

const searchParams = ref<Api.SystemManage.ProviderCallLogSearchParams>({
  current: 1,
  size: 10,
  id: queryNumber('id'),
  taskId: queryNumber('taskId'),
  providerId: queryNumber('providerId'),
  channelType: queryString('channelType'),
  callType: queryString('callType'),
  suiteIndex: queryNumber('suiteIndex'),
  errorCategory: null,
  success: null
});

const callTypeOptions: CommonType.Option<string>[] = [
  { label: '任务调用', value: 'task' },
  { label: '整单汇总', value: 'task_summary' },
  { label: '套图单张', value: 'suite_item' },
  { label: '渠道探测', value: 'probe' }
];

const errorCategoryOptions: CommonType.Option<string>[] = [
  { label: '密钥/鉴权', value: 'auth' },
  { label: '额度/余额', value: 'quota' },
  { label: '限流', value: 'rate_limit' },
  { label: '超时', value: 'timeout' },
  { label: '素材地址', value: 'storage_url' },
  { label: '参考图', value: 'reference_asset' },
  { label: '无可用渠道', value: 'provider_unavailable' },
  { label: '参数/模型', value: 'invalid_request' },
  { label: '上游服务', value: 'provider_error' },
  { label: '未分类', value: 'unknown' }
];

const suiteOverviewItems = computed(() => {
  const overview = suiteCostSummary.value?.overview;
  return [
    { key: 'taskCount', label: '套图任务', value: String(overview?.taskCount || 0) },
    { key: 'suiteCallCount', label: '单张调用', value: String(overview?.suiteCallCount || 0) },
    {
      key: 'successRate',
      label: '单张成功率',
      value: formatPercent(overview?.suiteSuccessCount || 0, overview?.suiteCallCount || 0)
    },
    { key: 'providerCost', label: '真实成本', value: formatCost(overview?.providerCost || 0) },
    { key: 'pointsCharged', label: '用户扣算力', value: String(overview?.pointsCharged || 0) },
    { key: 'avgProviderCost', label: '单张均成本', value: formatCost(overview?.avgProviderCost || 0) },
    { key: 'avgPointsPerTask', label: '单任务均扣算力', value: formatNumber(overview?.avgPointsPerTask || 0) },
    { key: 'avgLatencyMs', label: '单张均耗时', value: `${Math.round(overview?.avgLatencyMs || 0)}ms` },
    { key: 'riskTaskCount', label: '异常任务', value: String(overview?.riskTaskCount || 0) },
    { key: 'failedTaskCount', label: '失败异常', value: String(overview?.failedTaskCount || 0) }
  ];
});

const suiteLabelColumns: DataTableColumns<Api.SystemManage.CommerceSuiteCostLabelRow> = [
  { key: 'suiteLabel', title: '套图类型', minWidth: 120, render: (row: Api.SystemManage.CommerceSuiteCostLabelRow) => row.suiteLabel || '-' },
  { key: 'callCount', title: '调用', align: 'center', width: 80 },
  { key: 'successCount', title: '成功', align: 'center', width: 80 },
  { key: 'failedCount', title: '失败', align: 'center', width: 80 },
  {
    key: 'successRate',
    title: '成功率',
    align: 'center',
    width: 90,
    render: (row: Api.SystemManage.CommerceSuiteCostLabelRow) => formatPercent(row.successCount, row.callCount)
  },
  {
    key: 'providerCost',
    title: '真实成本',
    align: 'center',
    width: 110,
    render: (row: Api.SystemManage.CommerceSuiteCostLabelRow) => formatCost(row.providerCost)
  },
  {
    key: 'avgLatencyMs',
    title: '均耗时',
    align: 'center',
    width: 100,
    render: (row: Api.SystemManage.CommerceSuiteCostLabelRow) => `${Math.round(row.avgLatencyMs || 0)}ms`
  },
  {
    key: 'riskLevel',
    title: '风险',
    align: 'center',
    width: 100,
    render: (row: Api.SystemManage.CommerceSuiteCostLabelRow) => riskTag(row.riskLevel)
  },
  {
    key: 'riskReasons',
    title: '原因',
    minWidth: 170,
    ellipsis: { tooltip: true },
    render: (row: Api.SystemManage.CommerceSuiteCostLabelRow) => row.riskReasons || '-'
  }
];

const suiteTaskColumns: DataTableColumns<Api.SystemManage.CommerceSuiteCostTaskRow> = [
  { key: 'taskId', title: '任务ID', align: 'center', width: 90 },
  { key: 'userId', title: '用户ID', align: 'center', width: 90 },
  {
    key: 'status',
    title: '状态',
    align: 'center',
    width: 90,
    render: (row: Api.SystemManage.CommerceSuiteCostTaskRow) => taskStatusTag(row.status)
  },
  {
    key: 'suiteCalls',
    title: '成功/调用/目标',
    align: 'center',
    width: 135,
    render: (row: Api.SystemManage.CommerceSuiteCostTaskRow) => `${row.suiteSuccessCount}/${row.suiteCallCount}/${row.suiteTotal || '-'}`
  },
  {
    key: 'failed',
    title: '失败',
    align: 'center',
    width: 70,
    render: (row: Api.SystemManage.CommerceSuiteCostTaskRow) => row.suiteFailedCount || 0
  },
  {
    key: 'providerCost',
    title: '真实成本',
    align: 'center',
    width: 110,
    render: (row: Api.SystemManage.CommerceSuiteCostTaskRow) => formatCost(row.providerCost)
  },
  { key: 'pointsCharged', title: '扣算力', align: 'center', width: 90 },
  { key: 'providerCount', title: '渠道数', align: 'center', width: 80 },
  {
    key: 'avgLatencyMs',
    title: '均耗时',
    align: 'center',
    width: 100,
    render: (row: Api.SystemManage.CommerceSuiteCostTaskRow) => `${Math.round(row.avgLatencyMs || 0)}ms`
  },
  {
    key: 'riskLevel',
    title: '风险',
    align: 'center',
    width: 100,
    render: (row: Api.SystemManage.CommerceSuiteCostTaskRow) => riskTag(row.riskLevel)
  },
  { key: 'riskReasons', title: '原因', minWidth: 180, ellipsis: { tooltip: true }, render: row => row.riskReasons || '-' },
  { key: 'lastCallAt', title: '最近调用', width: 180 }
];

const { columns, columnChecks, data: callLogData, getData, getDataByPage, loading, mobilePagination } = useNaivePaginatedTable({
  api: () => fetchGetProviderCallLogList(searchParams.value),
  transform: response => defaultTransform(response),
  onPaginationParamsChange: params => {
    searchParams.value.current = params.page;
    searchParams.value.size = params.pageSize;
  },
  columns: () => [
    { key: 'id', title: '日志ID', align: 'center', width: 90 },
    {
      key: 'callType',
      title: '调用类型',
      align: 'center',
      width: 110,
      render: row => callTypeLabel(row.callType)
    },
    {
      key: 'suiteIndex',
      title: '套图项',
      align: 'center',
      width: 100,
      render: row => (row.suiteIndex ? `${row.suiteIndex}/${row.suiteTotal || '-'}` : '-')
    },
    { key: 'suiteLabel', title: '套图名称', width: 120, ellipsis: { tooltip: true }, render: row => row.suiteLabel || '-' },
    { key: 'requestId', title: '请求ID', width: 170, ellipsis: { tooltip: true } },
    { key: 'providerTaskId', title: '服务商任务ID', width: 160, ellipsis: { tooltip: true } },
    { key: 'taskId', title: '任务ID', align: 'center', width: 90 },
    { key: 'providerId', title: '渠道ID', align: 'center', width: 90 },
    { key: 'channelType', title: '渠道类型', align: 'center', width: 110 },
    { key: 'actualCost', title: '真实成本', align: 'center', width: 110 },
    { key: 'pointsCharged', title: '扣算力', align: 'center', width: 90 },
    { key: 'latencyMs', title: '耗时(ms)', align: 'center', width: 100 },
    { key: 'resultUrl', title: '结果地址', width: 200, ellipsis: { tooltip: true }, render: row => row.resultUrl || '-' },
    {
      key: 'success',
      title: '结果',
      align: 'center',
      width: 90,
      render: row => <NTag type={row.success ? 'success' : 'error'}>{row.success ? '成功' : '失败'}</NTag>
    },
    { key: 'errorCode', title: '错误码', width: 130, ellipsis: { tooltip: true } },
    {
      key: 'errorCategory',
      title: '错误分类',
      align: 'center',
      width: 110,
      render: row => errorCategoryTag(row)
    },
    { key: 'errorMessage', title: '错误信息', width: 220, ellipsis: { tooltip: true } },
    { key: 'errorSuggestion', title: '处置建议', width: 260, ellipsis: { tooltip: true }, render: row => row.errorSuggestion || '-' },
    { key: 'inputTokens', title: '输入Token', align: 'center', width: 100 },
    { key: 'outputTokens', title: '输出Token', align: 'center', width: 100 },
    { key: 'createdAt', title: '创建时间', width: 180 }
  ]
});

function resetSearch() {
  Object.assign(searchParams.value, {
    current: 1,
    size: searchParams.value.size || 10,
    id: null,
    taskId: null,
    providerId: null,
    channelType: null,
    callType: null,
    suiteIndex: null,
    errorCategory: null,
    success: null
  });
  getDataByPage();
  loadSuiteCostSummary();
}

function queryString(key: string) {
  const value = route.query[key];
  if (Array.isArray(value)) return value[0] || null;
  return value || null;
}

function queryNumber(key: string) {
  const value = queryString(key);
  if (!value) return null;
  const parsed = Number(value);
  return Number.isFinite(parsed) && parsed > 0 ? parsed : null;
}

function callTypeLabel(type: string) {
  const map: Record<string, string> = {
    task: '任务调用',
    task_summary: '整单汇总',
    suite_item: '套图单张',
    probe: '渠道探测'
  };
  return map[type] || type || '任务调用';
}

function formatCost(cost: number) {
  return `$${Number(cost || 0).toFixed(4)}`;
}

function formatNumber(value: number) {
  return Number(value || 0).toFixed(1).replace(/\.0$/, '');
}

function formatPercent(part: number, total: number) {
  if (!total) return '0%';
  return `${((part / total) * 100).toFixed(1).replace(/\.0$/, '')}%`;
}

function taskStatusTag(status: string) {
  const map: Record<string, { label: string; type: 'default' | 'success' | 'error' | 'warning' | 'info' }> = {
    pending: { label: '排队', type: 'warning' },
    processing: { label: '处理中', type: 'info' },
    succeeded: { label: '成功', type: 'success' },
    failed: { label: '失败', type: 'error' },
    canceled: { label: '取消', type: 'default' }
  };
  const item = map[status] || { label: status || '-', type: 'default' };
  return <NTag type={item.type}>{item.label}</NTag>;
}

function riskTag(level: string) {
  if (level === 'high') return <NTag type="error">高风险</NTag>;
  if (level === 'medium') return <NTag type="warning">关注</NTag>;
  return <NTag type="success">正常</NTag>;
}

function errorCategoryTag(row: Api.SystemManage.ProviderCallLog) {
  if (row.success) return <NTag type="success">-</NTag>;
  const typeMap: Record<string, 'default' | 'success' | 'error' | 'warning' | 'info'> = {
    auth: 'error',
    quota: 'error',
    rate_limit: 'warning',
    timeout: 'warning',
    storage_url: 'error',
    reference_asset: 'warning',
    provider_unavailable: 'error',
    invalid_request: 'warning',
    provider_error: 'error',
    unknown: 'default'
  };
  return <NTag type={typeMap[row.errorCategory] || 'default'}>{row.errorCategoryLabel || '未分类'}</NTag>;
}

async function loadSuiteCostSummary() {
  suiteCostLoading.value = true;
  try {
    const { error, data } = await fetchGetCommerceSuiteCostSummary({
      days: suiteCostDays.value,
      limit: 20,
      taskId: searchParams.value.taskId,
      providerId: searchParams.value.providerId
    });
    if (!error && data) {
      suiteCostSummary.value = data;
    }
  } finally {
    suiteCostLoading.value = false;
  }
}

function refreshAll() {
  getData();
  loadSuiteCostSummary();
}

onMounted(() => {
  loadSuiteCostSummary();
});
</script>

<template>
  <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
    <NCard :bordered="false" size="small" class="card-wrapper">
      <NCollapse>
        <NCollapseItem title="搜索" name="call-log-search">
          <NForm :model="searchParams" label-placement="left" :label-width="82">
            <NGrid responsive="screen" item-responsive>
              <NFormItemGi span="24 s:12 m:6" label="日志ID" class="pr-24px">
                <NInputNumber v-model:value="searchParams.id" class="w-full" :min="0" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="任务ID" class="pr-24px">
                <NInputNumber v-model:value="searchParams.taskId" class="w-full" :min="0" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="渠道ID" class="pr-24px">
                <NInputNumber v-model:value="searchParams.providerId" class="w-full" :min="0" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="渠道类型" class="pr-24px">
                <NInput v-model:value="searchParams.channelType" placeholder="请输入渠道类型" />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="调用类型" class="pr-24px">
                <NSelect v-model:value="searchParams.callType" :options="callTypeOptions" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="套图序号" class="pr-24px">
                <NInputNumber v-model:value="searchParams.suiteIndex" class="w-full" :min="0" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="错误分类" class="pr-24px">
                <NSelect v-model:value="searchParams.errorCategory" :options="errorCategoryOptions" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 m:18" class="pr-24px">
                <NSpace class="w-full" justify="end">
                  <NButton @click="resetSearch">重置</NButton>
                  <NButton
                    type="primary"
                    ghost
                    @click="
                      getDataByPage();
                      loadSuiteCostSummary();
                    "
                  >
                    搜索
                  </NButton>
                </NSpace>
              </NFormItemGi>
            </NGrid>
          </NForm>
        </NCollapseItem>
      </NCollapse>
    </NCard>

    <NCard title="电商套图成本" :bordered="false" size="small" class="card-wrapper">
      <template #header-extra>
        <NSpace align="center" :size="8">
          <NSelect
            v-model:value="suiteCostDays"
            size="small"
            class="w-110px"
            :options="[
              { label: '7 天', value: 7 },
              { label: '30 天', value: 30 },
              { label: '90 天', value: 90 },
              { label: '180 天', value: 180 }
            ]"
            @update:value="loadSuiteCostSummary"
          />
          <NButton size="small" :loading="suiteCostLoading" @click="loadSuiteCostSummary">刷新</NButton>
        </NSpace>
      </template>
      <NSpin :show="suiteCostLoading">
        <NSpace vertical :size="12">
          <NGrid :x-gap="12" :y-gap="12" cols="24" responsive="screen" item-responsive>
            <NGi v-for="item in suiteOverviewItems" :key="item.key" span="12 s:8 m:6 l:3">
              <div
                class="rounded-8px bg-#f6f7f9 p-12px dark:bg-#18181c"
                :class="{ 'ring-1 ring-#f0a020': item.key === 'riskTaskCount' && Number(item.value) > 0 }"
              >
                <p class="text-12px text-#888">{{ item.label }}</p>
                <p class="mt-6px truncate text-20px font-semibold">{{ item.value }}</p>
              </div>
            </NGi>
          </NGrid>
          <NGrid :x-gap="12" :y-gap="12" cols="24" responsive="screen" item-responsive>
            <NGi span="24 m:10">
              <NDataTable
                :columns="suiteLabelColumns"
                :data="suiteCostSummary?.bySuiteLabel || []"
                size="small"
                :pagination="false"
                :bordered="false"
                :scroll-x="650"
                remote
                :row-key="row => row.suiteKey || row.suiteLabel"
              />
            </NGi>
            <NGi span="24 m:14">
              <NDataTable
                :columns="suiteTaskColumns"
                :data="suiteCostSummary?.recentTasks || []"
                size="small"
                :pagination="false"
                :bordered="false"
                :scroll-x="1010"
                remote
                :row-key="row => row.taskId"
              />
            </NGi>
          </NGrid>
          <NAlert v-if="suiteCostSummary?.riskTasks?.length" type="warning" :show-icon="false">
            已识别
            {{ suiteCostSummary.riskTasks.length }}
            个套图异常任务，优先处理失败单张、调用数超过目标张数、成本或耗时偏高的任务。
          </NAlert>
          <NDataTable
            v-if="suiteCostSummary?.riskTasks?.length"
            :columns="suiteTaskColumns"
            :data="suiteCostSummary.riskTasks"
            size="small"
            :pagination="false"
            :bordered="false"
            :scroll-x="1190"
            remote
            :row-key="row => row.taskId"
          />
        </NSpace>
      </NSpin>
    </NCard>

    <NCard title="Provider调用日志" :bordered="false" size="small" class="card-wrapper sm:flex-1-hidden">
      <template #header-extra>
        <TableHeaderOperation v-model:columns="columnChecks" :loading="loading" @refresh="refreshAll">
          <template #default></template>
        </TableHeaderOperation>
      </template>
      <NDataTable
        :columns="columns"
        :data="callLogData"
        size="small"
        :flex-height="!appStore.isMobile"
        :scroll-x="2270"
        :loading="loading"
        remote
        :row-key="row => row.id"
        :pagination="mobilePagination"
        class="sm:h-full"
      />
    </NCard>
  </div>
</template>
