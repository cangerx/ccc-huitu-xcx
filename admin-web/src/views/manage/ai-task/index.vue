<script setup lang="tsx">
import { computed, ref } from 'vue';
import { useRoute } from 'vue-router';
import { NButton, NTag } from 'naive-ui';
import {
  fetchGetAITaskDetail,
  fetchGetAITaskList,
  fetchRefundAITask,
  fetchRetryAITask,
  fetchRetryAITaskSuiteItem
} from '@/service/api';
import { useAuth } from '@/hooks/business/auth';
import { useAppStore } from '@/store/modules/app';
import { defaultTransform, useNaivePaginatedTable } from '@/hooks/common/table';

defineOptions({ name: 'ManageAiTask' });

const appStore = useAppStore();
const { hasButtonAuth } = useAuth();
const route = useRoute();

const taskTypeOptions: CommonType.Option<Api.SystemManage.AITaskType>[] = [
  { label: '文案生成', value: 'text_gen' },
  { label: '图片生成', value: 'image_gen' },
  { label: '视频生成', value: 'video_gen' },
  { label: '智能配音', value: 'tts' },
  { label: '画质修复', value: 'quality_repair' }
];

const statusOptions: CommonType.Option<Api.SystemManage.AITaskStatus>[] = [
  { label: '排队中', value: 'pending' },
  { label: '处理中', value: 'processing' },
  { label: '成功', value: 'succeeded' },
  { label: '失败', value: 'failed' },
  { label: '已取消', value: 'canceled' }
];

const searchParams = ref<Api.SystemManage.AITaskSearchParams>({
  current: 1,
  size: 10,
  id: queryNumber('id'),
  taskType: null,
  toolCode: queryString('toolCode'),
  status: null,
  providerId: null,
  userId: null
});

const detailVisible = ref(false);
const detailLoading = ref(false);
const refundVisible = ref(false);
const refundLoading = ref(false);
const refundRemark = ref('');
const retryVisible = ref(false);
const retryLoading = ref(false);
const retryRemark = ref('');
const suiteRetryVisible = ref(false);
const suiteRetryLoading = ref(false);
const suiteRetryRemark = ref('');
const suiteRetryTarget = ref<Api.SystemManage.ProviderCallLog | null>(null);
const detail = ref<Api.SystemManage.AITaskDetail | null>(null);

const drawerWidth = computed(() => (appStore.isMobile ? '100%' : 980));
const canRefundTask = computed(() => {
  const task = detail.value?.task;
  return Boolean(task && hasButtonAuth('refund') && task.costPoints > 0 && task.refundStatus !== 'refunded');
});
const canRetryTask = computed(() => {
  const task = detail.value?.task;
  return Boolean(task && hasButtonAuth('retry') && ['failed', 'canceled'].includes(task.status));
});

const { columns, columnChecks, data, getData, getDataByPage, loading, mobilePagination } = useNaivePaginatedTable({
  api: () => fetchGetAITaskList(searchParams.value),
  transform: response => defaultTransform(response),
  onPaginationParamsChange: params => {
    searchParams.value.current = params.page;
    searchParams.value.size = params.pageSize;
  },
  columns: () => [
    { key: 'id', title: '任务ID', align: 'center', width: 90 },
    { key: 'userId', title: '用户ID', align: 'center', width: 90 },
    { key: 'taskType', title: '任务类型', align: 'center', width: 110, render: row => taskTypeLabel(row.taskType) },
    { key: 'toolCode', title: '工具', align: 'center', width: 120, render: row => row.toolCode || '-' },
    { key: 'providerId', title: '渠道ID', align: 'center', width: 90 },
    {
      key: 'status',
      title: '状态',
      align: 'center',
      width: 100,
      render: row => {
        return <NTag type={taskStatusType(row.status)}>{taskStatusLabel(row.status)}</NTag>;
      }
    },
    { key: 'progress', title: '进度', align: 'center', width: 80, render: row => `${row.progress || 0}%` },
    { key: 'costPoints', title: '扣算力', align: 'center', width: 90 },
    {
      key: 'refundStatus',
      title: '退款',
      align: 'center',
      width: 90,
      render: row => <NTag type={refundStatusType(row.refundStatus)}>{refundStatusLabel(row.refundStatus)}</NTag>
    },
    {
      key: 'inputParams',
      title: '输入',
      minWidth: 260,
      ellipsis: { tooltip: true }
    },
    {
      key: 'resultUrl',
      title: '结果',
      minWidth: 260,
      ellipsis: { tooltip: true }
    },
    {
      key: 'errorMsg',
      title: '错误',
      minWidth: 180,
      ellipsis: { tooltip: true }
    },
    { key: 'createdAt', title: '创建时间', width: 180 },
    { key: 'updatedAt', title: '更新时间', width: 180 },
    {
      key: 'operate',
      title: '操作',
      align: 'center',
      width: 90,
      fixed: 'right',
      render: row => (
        <NButton size="small" type="primary" quaternary onClick={() => openDetail(row.id)}>
          详情
        </NButton>
      )
    }
  ]
});

const callLogColumns: NaiveUI.TableColumn<Api.SystemManage.ProviderCallLog>[] = [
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
  { key: 'requestId', title: '请求ID', minWidth: 160, ellipsis: { tooltip: true } },
  { key: 'providerTaskId', title: '服务商任务ID', minWidth: 150, ellipsis: { tooltip: true } },
  { key: 'channelType', title: '渠道类型', align: 'center', width: 100 },
  {
    key: 'success',
    title: '结果',
    align: 'center',
    width: 80,
    render: row => <NTag type={row.success ? 'success' : 'error'}>{row.success ? '成功' : '失败'}</NTag>
  },
  { key: 'actualCost', title: '成本', align: 'center', width: 90 },
  { key: 'pointsCharged', title: '扣算力', align: 'center', width: 90 },
  { key: 'latencyMs', title: '耗时(ms)', align: 'center', width: 100 },
  { key: 'resultUrl', title: '结果地址', minWidth: 180, ellipsis: { tooltip: true }, render: row => row.resultUrl || '-' },
  { key: 'errorCode', title: '错误码', minWidth: 120, ellipsis: { tooltip: true } },
  { key: 'errorMessage', title: '错误信息', minWidth: 180, ellipsis: { tooltip: true } },
  { key: 'createdAt', title: '创建时间', width: 180 },
  {
    key: 'operate',
    title: '操作',
    align: 'center',
    width: 110,
    fixed: 'right',
    render: row =>
      canRetrySuiteItem(row) ? (
        <NButton size="small" type="primary" quaternary onClick={() => openSuiteRetry(row)}>
          重试本张
        </NButton>
      ) : (
        '-'
      )
  }
];

const ledgerColumns: NaiveUI.TableColumn<Api.SystemManage.UserPointsLedger>[] = [
  { key: 'id', title: '流水ID', align: 'center', width: 90 },
  { key: 'bizType', title: '业务类型', width: 120 },
  {
    key: 'changeAmount',
    title: '变动',
    align: 'center',
    width: 90,
    render: row => (
      <NTag type={row.changeAmount >= 0 ? 'success' : 'error'}>{row.changeAmount >= 0 ? `+${row.changeAmount}` : row.changeAmount}</NTag>
    )
  },
  { key: 'balanceAfter', title: '变动后', align: 'center', width: 90 },
  { key: 'remark', title: '备注', minWidth: 180, ellipsis: { tooltip: true } },
  { key: 'createdAt', title: '创建时间', width: 180 }
];

const assetColumns: NaiveUI.TableColumn<Api.SystemManage.Asset>[] = [
  { key: 'id', title: '作品ID', align: 'center', width: 90 },
  { key: 'assetType', title: '类型', align: 'center', width: 90 },
  { key: 'title', title: '标题', minWidth: 160, ellipsis: { tooltip: true } },
  { key: 'sourceType', title: '来源', align: 'center', width: 100, render: row => sourceLabel(row.sourceType) },
  { key: 'url', title: '地址', minWidth: 260, ellipsis: { tooltip: true } },
  { key: 'createdAt', title: '创建时间', width: 180 }
];

function resetSearch() {
  Object.assign(searchParams.value, {
    current: 1,
    size: searchParams.value.size || 10,
    id: null,
    taskType: null,
    toolCode: null,
    status: null,
    providerId: null,
    userId: null
  });
  getDataByPage();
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

async function openDetail(id: number) {
  detailVisible.value = true;
  detail.value = null;
  detailLoading.value = true;
  try {
    const { error, data: taskDetail } = await fetchGetAITaskDetail(id);
    if (!error) {
      detail.value = taskDetail;
    }
  } finally {
    detailLoading.value = false;
  }
}

async function refreshCurrentTask(taskID: number) {
  await openDetail(taskID);
  await getData();
}

function openRefund() {
  refundRemark.value = '';
  refundVisible.value = true;
}

function openRetry() {
  retryRemark.value = '';
  retryVisible.value = true;
}

function canRetrySuiteItem(row: Api.SystemManage.ProviderCallLog) {
  return Boolean(
    detail.value?.task &&
      hasButtonAuth('retry') &&
      row.callType === 'suite_item' &&
      !row.success &&
      row.suiteIndex > 0 &&
      detail.value.task.toolCode === 'commerce_set'
  );
}

function openSuiteRetry(row: Api.SystemManage.ProviderCallLog) {
  suiteRetryTarget.value = row;
  suiteRetryRemark.value = `${row.suiteLabel || `套图第${row.suiteIndex}张`}重试`;
  suiteRetryVisible.value = true;
}

async function submitRefund() {
  const taskID = detail.value?.task.id;
  const remark = refundRemark.value.trim();
  if (!taskID) return;
  if (!remark) {
    window.$message?.warning('退款原因不能为空');
    return;
  }
  refundLoading.value = true;
  try {
    const { error } = await fetchRefundAITask(taskID, { remark });
    if (!error) {
      window.$message?.success('人工退款已完成');
      refundVisible.value = false;
      await refreshCurrentTask(taskID);
    }
  } finally {
    refundLoading.value = false;
  }
}

async function submitRetry() {
  const taskID = detail.value?.task.id;
  const remark = retryRemark.value.trim();
  if (!taskID) return;
  if (!remark) {
    window.$message?.warning('重试原因不能为空');
    return;
  }
  retryLoading.value = true;
  try {
    const { error } = await fetchRetryAITask(taskID, { remark });
    if (!error) {
      window.$message?.success('人工重试已入队');
      retryVisible.value = false;
      await refreshCurrentTask(taskID);
    }
  } finally {
    retryLoading.value = false;
  }
}

async function submitSuiteRetry() {
  const taskID = detail.value?.task.id;
  const target = suiteRetryTarget.value;
  const remark = suiteRetryRemark.value.trim();
  if (!taskID || !target) return;
  if (!remark) {
    window.$message?.warning('重试原因不能为空');
    return;
  }
  suiteRetryLoading.value = true;
  try {
    const { error } = await fetchRetryAITaskSuiteItem(taskID, { suiteIndex: target.suiteIndex, remark });
    if (!error) {
      window.$message?.success('套图单张重试已入队');
      suiteRetryVisible.value = false;
      suiteRetryTarget.value = null;
      await refreshCurrentTask(taskID);
    }
  } finally {
    suiteRetryLoading.value = false;
  }
}

function taskTypeLabel(type: Api.SystemManage.AITaskType) {
  return taskTypeOptions.find(item => item.value === type)?.label || type;
}

function taskStatusLabel(status: Api.SystemManage.AITaskStatus) {
  const map: Record<Api.SystemManage.AITaskStatus, string> = {
    pending: '排队中',
    processing: '处理中',
    succeeded: '成功',
    failed: '失败',
    canceled: '已取消'
  };
  return map[status] || status;
}

function taskStatusType(status: Api.SystemManage.AITaskStatus): NaiveUI.ThemeColor {
  const map: Record<Api.SystemManage.AITaskStatus, NaiveUI.ThemeColor> = {
    pending: 'default',
    processing: 'info',
    succeeded: 'success',
    failed: 'error',
    canceled: 'warning'
  };
  return map[status] || 'default';
}

function refundStatusLabel(status: Api.SystemManage.AITaskRefundStatus) {
  const map: Record<string, string> = {
    none: '无',
    pending: '待退款',
    refunded: '已退款'
  };
  return map[status] || status || '无';
}

function refundStatusType(status: Api.SystemManage.AITaskRefundStatus): NaiveUI.ThemeColor {
  const map: Record<string, NaiveUI.ThemeColor> = {
    none: 'default',
    pending: 'warning',
    refunded: 'success'
  };
  return map[status] || 'default';
}

function eventType(status: string): 'info' | 'success' | 'warning' | 'error' | 'default' {
  const map: Record<string, 'info' | 'success' | 'warning' | 'error' | 'default'> = {
    submitted: 'info',
    charged: 'warning',
    processing: 'info',
    succeeded: 'success',
    failed: 'error',
    refunded: 'success',
    manual_refunded: 'success',
    manual_retry: 'warning',
    manual_retry_enqueued: 'info',
    canceled: 'warning'
  };
  return map[status] || 'default';
}

function sourceLabel(sourceType: string) {
  const map: Record<string, string> = {
    ai_task: 'AI任务',
    ai_task_suite: 'AI套图',
    upload: '用户上传'
  };
  return map[sourceType] || sourceType;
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

function formatJSON(raw: string) {
  if (!raw?.trim()) return '-';
  try {
    return JSON.stringify(JSON.parse(raw), null, 2);
  } catch {
    return raw;
  }
}
</script>

<template>
  <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
    <NCard :bordered="false" size="small" class="card-wrapper">
      <NCollapse>
        <NCollapseItem title="搜索" name="task-search">
          <NForm :model="searchParams" label-placement="left" :label-width="82">
            <NGrid responsive="screen" item-responsive>
              <NFormItemGi span="24 s:12 m:6" label="任务ID" class="pr-24px">
                <NInputNumber v-model:value="searchParams.id" class="w-full" :min="0" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="任务类型" class="pr-24px">
                <NSelect v-model:value="searchParams.taskType" :options="taskTypeOptions" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="工具码" class="pr-24px">
                <NInput v-model:value="searchParams.toolCode" placeholder="commerce_set" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="状态" class="pr-24px">
                <NSelect v-model:value="searchParams.status" :options="statusOptions" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="渠道ID" class="pr-24px">
                <NInputNumber v-model:value="searchParams.providerId" class="w-full" :min="0" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="用户ID" class="pr-24px">
                <NInputNumber v-model:value="searchParams.userId" class="w-full" :min="0" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 m:18" class="pr-24px">
                <NSpace class="w-full" justify="end">
                  <NButton @click="resetSearch">重置</NButton>
                  <NButton type="primary" ghost @click="getDataByPage()">搜索</NButton>
                </NSpace>
              </NFormItemGi>
            </NGrid>
          </NForm>
        </NCollapseItem>
      </NCollapse>
    </NCard>

    <NCard title="AI任务列表" :bordered="false" size="small" class="card-wrapper sm:flex-1-hidden">
      <template #header-extra>
        <TableHeaderOperation v-model:columns="columnChecks" :loading="loading" @refresh="getData">
          <template #default></template>
        </TableHeaderOperation>
      </template>
      <NDataTable
        :columns="columns"
        :data="data"
        size="small"
        :flex-height="!appStore.isMobile"
        :scroll-x="2140"
        :loading="loading"
        remote
        :row-key="row => row.id"
        :pagination="mobilePagination"
        class="sm:h-full"
      />
    </NCard>

    <NDrawer v-model:show="detailVisible" :width="drawerWidth">
      <NDrawerContent :native-scrollbar="false" closable>
        <template #header>
          <NSpace align="center" justify="space-between" class="w-full">
            <span>AI任务详情</span>
            <NSpace size="small">
              <NButton v-if="canRetryTask" size="small" type="primary" ghost @click="openRetry">人工重试</NButton>
              <NButton v-if="canRefundTask" size="small" type="warning" ghost @click="openRefund">人工退款</NButton>
            </NSpace>
          </NSpace>
        </template>
        <NSpin :show="detailLoading">
          <template v-if="detail">
            <NSpace vertical :size="16">
              <NGrid :x-gap="16" :y-gap="16" cols="24" responsive="screen" item-responsive>
                <NGi span="24 m:12">
                  <NDescriptions :column="1" label-placement="left" bordered size="small">
                    <NDescriptionsItem label="任务ID">{{ detail.task.id }}</NDescriptionsItem>
                    <NDescriptionsItem label="用户ID">{{ detail.task.userId }}</NDescriptionsItem>
                    <NDescriptionsItem label="任务类型">{{ taskTypeLabel(detail.task.taskType) }}</NDescriptionsItem>
                    <NDescriptionsItem label="工具编码">{{ detail.task.toolCode || '-' }}</NDescriptionsItem>
                    <NDescriptionsItem label="状态">
                      <NTag :type="taskStatusType(detail.task.status)">
                        {{ taskStatusLabel(detail.task.status) }}
                      </NTag>
                    </NDescriptionsItem>
                    <NDescriptionsItem label="进度">{{ detail.task.progress || 0 }}%</NDescriptionsItem>
                    <NDescriptionsItem label="扣算力">{{ detail.task.costPoints }}</NDescriptionsItem>
                    <NDescriptionsItem label="退款">
                      <NTag :type="refundStatusType(detail.task.refundStatus)">
                        {{ refundStatusLabel(detail.task.refundStatus) }}
                      </NTag>
                    </NDescriptionsItem>
                  </NDescriptions>
                </NGi>

                <NGi span="24 m:12">
                  <NDescriptions :column="1" label-placement="left" bordered size="small">
                    <NDescriptionsItem label="渠道ID">{{ detail.task.providerId || '-' }}</NDescriptionsItem>
                    <NDescriptionsItem label="渠道名称">{{ detail.provider?.name || '-' }}</NDescriptionsItem>
                    <NDescriptionsItem label="渠道类型">{{ detail.provider?.channelType || '-' }}</NDescriptionsItem>
                    <NDescriptionsItem label="模型">{{ detail.provider?.modelName || '-' }}</NDescriptionsItem>
                    <NDescriptionsItem label="服务商任务ID">
                      {{ detail.task.providerTaskId || '-' }}
                    </NDescriptionsItem>
                    <NDescriptionsItem label="开始时间">{{ detail.task.startedAt || '-' }}</NDescriptionsItem>
                    <NDescriptionsItem label="完成时间">{{ detail.task.finishedAt || '-' }}</NDescriptionsItem>
                    <NDescriptionsItem label="快照时间">{{ detail.generatedAt }}</NDescriptionsItem>
                  </NDescriptions>
                </NGi>
              </NGrid>

              <NGrid :x-gap="16" :y-gap="16" cols="24" responsive="screen" item-responsive>
                <NGi span="24 m:12">
                  <div class="detail-section">
                    <div class="detail-title">输入参数</div>
                    <pre class="json-block">{{ formatJSON(detail.task.inputParams) }}</pre>
                  </div>
                </NGi>
                <NGi span="24 m:12">
                  <div class="detail-section">
                    <div class="detail-title">结果与错误</div>
                    <NDescriptions :column="1" label-placement="left" bordered size="small">
                      <NDescriptionsItem label="结果地址">{{ detail.task.resultUrl || '-' }}</NDescriptionsItem>
                      <NDescriptionsItem label="错误信息">{{ detail.task.errorMsg || '-' }}</NDescriptionsItem>
                      <NDescriptionsItem label="输入资产ID">
                        <pre class="inline-json">{{ formatJSON(detail.task.inputAssets) }}</pre>
                      </NDescriptionsItem>
                      <NDescriptionsItem label="输出资产ID">
                        <pre class="inline-json">{{ formatJSON(detail.task.outputAssets) }}</pre>
                      </NDescriptionsItem>
                    </NDescriptions>
                  </div>
                </NGi>
              </NGrid>

              <div class="detail-section">
                <div class="detail-title">任务事件时间线</div>
                <NTimeline v-if="detail.events.length">
                  <NTimelineItem
                    v-for="event in detail.events"
                    :key="event.id"
                    :type="eventType(event.eventType)"
                    :title="event.message || event.eventType"
                    :content="formatJSON(event.payload)"
                    :time="event.createdAt"
                  />
                </NTimeline>
                <NEmpty v-else description="暂无任务事件" />
              </div>

              <div class="detail-section">
                <div class="detail-title">服务商调用日志</div>
                <NDataTable
                  :columns="callLogColumns"
                  :data="detail.callLogs"
                  size="small"
                  :pagination="false"
                  :scroll-x="2240"
                />
              </div>

              <div class="detail-section">
                <div class="detail-title">扣费与退款流水</div>
                <NDataTable
                  :columns="ledgerColumns"
                  :data="detail.pointsLedgers"
                  size="small"
                  :pagination="false"
                  :scroll-x="850"
                />
              </div>

              <div class="detail-section">
                <div class="detail-title">输入资产</div>
                <NDataTable
                  :columns="assetColumns"
                  :data="detail.inputAssets"
                  size="small"
                  :pagination="false"
                  :scroll-x="880"
                />
              </div>

              <div class="detail-section">
                <div class="detail-title">输出资产</div>
                <NDataTable
                  :columns="assetColumns"
                  :data="detail.outputAssets"
                  size="small"
                  :pagination="false"
                  :scroll-x="880"
                />
              </div>
            </NSpace>
          </template>
          <NEmpty v-else description="暂无任务详情" />
        </NSpin>
      </NDrawerContent>
    </NDrawer>

    <NDrawer v-model:show="retryVisible" :width="420">
      <NDrawerContent title="AI任务人工重试" closable>
        <NForm label-placement="left" :label-width="82">
          <NFormItem label="任务ID">
            <NInput :value="detail?.task.id ? String(detail.task.id) : '-'" readonly />
          </NFormItem>
          <NFormItem label="当前状态">
            <NInput :value="detail?.task.status ? taskStatusLabel(detail.task.status) : '-'" readonly />
          </NFormItem>
          <NFormItem label="原因">
            <NInput
              v-model:value="retryRemark"
              type="textarea"
              placeholder="填写服务商异常、参数已修正、客服重试等原因"
              :maxlength="120"
              show-count
            />
          </NFormItem>
        </NForm>
        <template #footer>
          <NSpace justify="end">
            <NButton @click="retryVisible = false">取消</NButton>
            <NButton type="primary" :loading="retryLoading" @click="submitRetry">确认重试</NButton>
          </NSpace>
        </template>
      </NDrawerContent>
    </NDrawer>

    <NDrawer v-model:show="suiteRetryVisible" :width="420">
      <NDrawerContent title="套图单张重试" closable>
        <NForm label-placement="left" :label-width="92">
          <NFormItem label="父任务ID">
            <NInput :value="detail?.task.id ? String(detail.task.id) : '-'" readonly />
          </NFormItem>
          <NFormItem label="套图项">
            <NInput
              :value="
                suiteRetryTarget
                  ? `${suiteRetryTarget.suiteIndex}/${suiteRetryTarget.suiteTotal || '-'} ${suiteRetryTarget.suiteLabel || ''}`
                  : '-'
              "
              readonly
            />
          </NFormItem>
          <NFormItem label="错误信息">
            <NInput :value="suiteRetryTarget?.errorMessage || suiteRetryTarget?.errorCode || '-'" readonly />
          </NFormItem>
          <NFormItem label="原因">
            <NInput
              v-model:value="suiteRetryRemark"
              type="textarea"
              placeholder="填写服务商异常、单张失败、参数已修正等原因"
              :maxlength="120"
              show-count
            />
          </NFormItem>
        </NForm>
        <template #footer>
          <NSpace justify="end">
            <NButton @click="suiteRetryVisible = false">取消</NButton>
            <NButton type="primary" :loading="suiteRetryLoading" @click="submitSuiteRetry">确认重试本张</NButton>
          </NSpace>
        </template>
      </NDrawerContent>
    </NDrawer>

    <NDrawer v-model:show="refundVisible" :width="420">
      <NDrawerContent title="AI任务人工退款" closable>
        <NForm label-placement="left" :label-width="82">
          <NFormItem label="任务ID">
            <NInput :value="detail?.task.id ? String(detail.task.id) : '-'" readonly />
          </NFormItem>
          <NFormItem label="退款算力">
            <NInput :value="detail?.task.costPoints ? String(detail.task.costPoints) : '0'" readonly />
          </NFormItem>
          <NFormItem label="原因">
            <NInput
              v-model:value="refundRemark"
              type="textarea"
              placeholder="填写服务商异常、客服补退、重复扣费等原因"
              :maxlength="120"
              show-count
            />
          </NFormItem>
        </NForm>
        <template #footer>
          <NSpace justify="end">
            <NButton @click="refundVisible = false">取消</NButton>
            <NButton type="warning" :loading="refundLoading" @click="submitRefund">确认退款</NButton>
          </NSpace>
        </template>
      </NDrawerContent>
    </NDrawer>
  </div>
</template>

<style scoped>
.detail-section {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.detail-title {
  color: var(--text-color-1);
  font-size: 15px;
  font-weight: 600;
}

.json-block,
.inline-json {
  margin: 0;
  white-space: pre-wrap;
  word-break: break-word;
  color: var(--text-color-2);
  background: var(--n-color-embedded);
  border: 1px solid var(--n-border-color);
  border-radius: 6px;
  font-size: 12px;
  line-height: 1.6;
}

.json-block {
  min-height: 152px;
  max-height: 280px;
  overflow: auto;
  padding: 10px 12px;
}

.inline-json {
  padding: 6px 8px;
}
</style>
