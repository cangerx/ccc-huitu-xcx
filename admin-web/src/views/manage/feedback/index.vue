<script setup lang="tsx">
import { computed, ref, watch } from 'vue';
import { useRoute } from 'vue-router';
import { NButton, NTag, NTooltip } from 'naive-ui';
import { fetchGetFeedbackList, fetchHandleFeedback, fetchRetryFeedbackSubscribeMessages } from '@/service/api';
import { useAppStore } from '@/store/modules/app';
import { useAuth } from '@/hooks/business/auth';
import { defaultTransform, useNaivePaginatedTable } from '@/hooks/common/table';
import { useNaiveForm } from '@/hooks/common/form';
import { $t } from '@/locales';

defineOptions({ name: 'ManageFeedback' });

const appStore = useAppStore();
const { buttonAuth, hasButtonAuth } = useAuth();
const route = useRoute();

const statusOptions: CommonType.Option<Api.SystemManage.FeedbackStatus>[] = [
  { label: '待处理', value: 'pending' },
  { label: '已处理', value: 'handled' }
];

const searchParams = ref<Api.SystemManage.FeedbackSearchParams>({
  current: 1,
  size: 10,
  id: queryNumber('id') || queryNumber('feedbackId'),
  userId: queryNumber('userId'),
  status: null
});

const handleVisible = ref(false);
const currentRow = ref<Api.SystemManage.Feedback | null>(null);
const model = ref<Api.SystemManage.FeedbackHandleParams>({ reply: '' });
const retrySubscribeLoading = ref(false);
const { formRef, validate, restoreValidation } = useNaiveForm();

const { columns, columnChecks, data, getData, getDataByPage, loading, mobilePagination } = useNaivePaginatedTable({
  api: () => fetchGetFeedbackList(searchParams.value),
  transform: response => defaultTransform(response),
  onPaginationParamsChange: params => {
    searchParams.value.current = params.page;
    searchParams.value.size = params.pageSize;
  },
  columns: () => [
    { key: 'id', title: '反馈ID', align: 'center', width: 90 },
    { key: 'userId', title: '用户ID', align: 'center', width: 90 },
    { key: 'content', title: '反馈内容', minWidth: 260, ellipsis: { tooltip: true } },
    { key: 'contact', title: '联系方式', minWidth: 160, ellipsis: { tooltip: true } },
    {
      key: 'status',
      title: '状态',
      align: 'center',
      width: 100,
      render: row => (
        <NTag type={row.status === 'handled' ? 'success' : 'warning'}>{row.status === 'handled' ? '已处理' : '待处理'}</NTag>
      )
    },
    {
      key: 'externalStatus',
      title: '微信订阅',
      align: 'center',
      width: 130,
      render: row => renderSubscribeStatus(row)
    },
    { key: 'reply', title: '回复', minWidth: 220, ellipsis: { tooltip: true } },
    { key: 'handledBy', title: '处理人', align: 'center', width: 90 },
    { key: 'handledAt', title: '处理时间', width: 180 },
    { key: 'createdAt', title: '创建时间', width: 180 },
    {
      key: 'operate',
      title: $t('common.operate'),
      align: 'center',
      width: 110,
      render: row => buttonAuth.value.handle ? (
        <NButton type="primary" ghost size="small" onClick={() => openHandle(row)}>
          处理
        </NButton>
      ) : null
    }
  ]
});

const drawerTitle = computed(() => (currentRow.value ? `处理反馈 #${currentRow.value.id}` : '处理反馈'));

function resetSearch() {
  Object.assign(searchParams.value, {
    current: 1,
    size: searchParams.value.size || 10,
    id: null,
    userId: null,
    status: null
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

function openHandle(row: Api.SystemManage.Feedback) {
  currentRow.value = row;
  model.value.reply = row.reply || '';
  handleVisible.value = true;
}

async function submitHandle() {
  if (!currentRow.value) return;
  await validate();
  await fetchHandleFeedback(currentRow.value.id, model.value);
  window.$message?.success($t('common.updateSuccess'));
  handleVisible.value = false;
  getDataByPage();
}

async function retrySubscribeMessages() {
  retrySubscribeLoading.value = true;
  try {
    const { error, data: result } = await fetchRetryFeedbackSubscribeMessages(20);
    if (error || !result) return;
    window.$message?.success(
      `补偿完成：扫描 ${result.scanned} 条，重试 ${result.retried} 条，成功 ${result.sent} 条，失败 ${result.failed} 条，跳过 ${result.skipped} 条`
    );
    getDataByPage();
  } finally {
    retrySubscribeLoading.value = false;
  }
}

function renderSubscribeStatus(row: Api.SystemManage.Feedback) {
  const status = row.externalStatus || '';
  const tag = (
    <NTag type={subscribeStatusTagType(status)}>{subscribeStatusLabel(status)}</NTag>
  );
  if (!row.externalError) return tag;
  return (
    <NTooltip>
      {{
        trigger: () => tag,
        default: () => row.externalError
      }}
    </NTooltip>
  );
}

function subscribeStatusLabel(status: Api.SystemManage.FeedbackExternalStatus) {
  const labels: Record<Api.SystemManage.FeedbackExternalStatus, string> = {
    '': '待投递',
    sent: '已发送',
    failed: '失败',
    skipped: '已跳过'
  };
  return labels[status] || '待投递';
}

function subscribeStatusTagType(status: Api.SystemManage.FeedbackExternalStatus) {
  const types: Record<Api.SystemManage.FeedbackExternalStatus, 'default' | 'success' | 'error' | 'warning'> = {
    '': 'default',
    sent: 'success',
    failed: 'error',
    skipped: 'warning'
  };
  return types[status] || 'default';
}

watch(handleVisible, () => {
  if (handleVisible.value) {
    restoreValidation();
  }
});
</script>

<template>
  <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
    <NCard :bordered="false" size="small" class="card-wrapper">
      <NCollapse>
        <NCollapseItem title="搜索" name="feedback-search">
          <NForm :model="searchParams" label-placement="left" :label-width="82">
            <NGrid responsive="screen" item-responsive>
              <NFormItemGi span="24 s:12 m:6" label="反馈ID" class="pr-24px">
                <NInputNumber v-model:value="searchParams.id" class="w-full" :min="0" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="用户ID" class="pr-24px">
                <NInputNumber v-model:value="searchParams.userId" class="w-full" :min="0" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="状态" class="pr-24px">
                <NSelect v-model:value="searchParams.status" :options="statusOptions" clearable />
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

    <NCard title="反馈列表" :bordered="false" size="small" class="card-wrapper sm:flex-1-hidden">
      <template #header-extra>
        <TableHeaderOperation v-model:columns="columnChecks" :loading="loading" @refresh="getData">
          <template #default>
            <NButton
              v-if="hasButtonAuth('retrySubscribe')"
              size="small"
              type="warning"
              ghost
              :loading="retrySubscribeLoading"
              @click="retrySubscribeMessages"
            >
              订阅补偿
            </NButton>
          </template>
        </TableHeaderOperation>
      </template>
      <NDataTable
        :columns="columns"
        :data="data"
        size="small"
        :flex-height="!appStore.isMobile"
        :scroll-x="1500"
        :loading="loading"
        remote
        :row-key="row => row.id"
        :pagination="mobilePagination"
        class="sm:h-full"
      />
    </NCard>

    <NDrawer v-model:show="handleVisible" :width="520">
      <NDrawerContent :title="drawerTitle" closable>
        <NForm
          ref="formRef"
          :model="model"
          :rules="{ reply: { required: true, message: '请输入处理回复', trigger: 'blur' } }"
        >
          <NFormItem label="反馈内容">
            <NInput :value="currentRow?.content || ''" type="textarea" readonly />
          </NFormItem>
          <NFormItem label="处理回复" path="reply">
            <NInput v-model:value="model.reply" type="textarea" placeholder="请输入处理回复" />
          </NFormItem>
        </NForm>
        <template #footer>
          <NSpace justify="end">
            <NButton @click="handleVisible = false">{{ $t('common.cancel') }}</NButton>
            <NButton type="primary" @click="submitHandle">{{ $t('common.confirm') }}</NButton>
          </NSpace>
        </template>
      </NDrawerContent>
    </NDrawer>
  </div>
</template>
