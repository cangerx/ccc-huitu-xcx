<script setup lang="tsx">
import { ref } from 'vue';
import { NTag } from 'naive-ui';
import { fetchCleanupAuditLogs, fetchExportAuditLogs, fetchGetAuditLogList } from '@/service/api';
import { useAuth } from '@/hooks/business/auth';
import { useAppStore } from '@/store/modules/app';
import { defaultTransform, useNaivePaginatedTable } from '@/hooks/common/table';
import { $t } from '@/locales';

defineOptions({ name: 'ManageAuditLog' });

const appStore = useAppStore();
const { hasButtonAuth } = useAuth();

const actionOptions = [
  { label: 'POST', value: 'POST' },
  { label: 'PUT', value: 'PUT' },
  { label: 'DELETE', value: 'DELETE' }
];

const searchParams = ref<Api.SystemManage.AuditLogSearchParams>({
  current: 1,
  size: 10,
  adminUserName: null,
  action: null,
  resourceType: null
});
const exportLoading = ref(false);
const cleanupVisible = ref(false);
const cleanupLoading = ref(false);
const cleanupRetentionDays = ref(180);

const { columns, columnChecks, data, getData, getDataByPage, loading, mobilePagination } = useNaivePaginatedTable({
  api: () => fetchGetAuditLogList(searchParams.value),
  transform: response => defaultTransform(response),
  onPaginationParamsChange: params => {
    searchParams.value.current = params.page || 1;
    searchParams.value.size = params.pageSize || 10;
  },
  columns: () => [
    { key: 'id', title: '日志ID', align: 'center', width: 90 },
    { key: 'adminUserName', title: '操作人', align: 'center', width: 120 },
    {
      key: 'action',
      title: '动作',
      align: 'center',
      width: 90,
      render: row => {
        const typeMap: Record<string, NaiveUI.ThemeColor> = { POST: 'success', PUT: 'warning', DELETE: 'error' };
        return <NTag type={typeMap[row.action] || 'default'}>{row.action}</NTag>;
      }
    },
    { key: 'resourceType', title: '资源', align: 'center', width: 150 },
    { key: 'requestPath', title: '路径', minWidth: 260, ellipsis: { tooltip: true } },
    { key: 'requestBody', title: '请求体', minWidth: 260, ellipsis: { tooltip: true } },
    { key: 'ip', title: 'IP', width: 130 },
    { key: 'createdAt', title: '创建时间', width: 180 }
  ]
});

function resetSearch() {
  Object.assign(searchParams.value, {
    current: 1,
    size: searchParams.value.size || 10,
    adminUserName: null,
    action: null,
    resourceType: null
  });
  getDataByPage();
}

function auditLogExportParams(): Api.SystemManage.AuditLogExportParams {
  return {
    adminUserName: searchParams.value.adminUserName,
    action: searchParams.value.action,
    resourceType: searchParams.value.resourceType
  };
}

async function exportAuditLogs() {
  exportLoading.value = true;
  try {
    const { error, data: blob } = await fetchExportAuditLogs(auditLogExportParams());
    if (error || !blob) return;
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = `audit-logs-${new Date().toISOString().replace(/[-:T]/g, '').slice(0, 14)}.csv`;
    document.body.append(link);
    link.click();
    link.remove();
    URL.revokeObjectURL(url);
    window.$message?.success('审计日志导出已开始');
  } finally {
    exportLoading.value = false;
  }
}

function openCleanup() {
  cleanupRetentionDays.value = 180;
  cleanupVisible.value = true;
}

async function cleanupAuditLogs() {
  if (cleanupRetentionDays.value < 7) {
    window.$message?.warning('审计日志至少保留7天');
    return;
  }
  cleanupLoading.value = true;
  try {
    const { error, data: result } = await fetchCleanupAuditLogs({ retentionDays: cleanupRetentionDays.value });
    if (!error && result) {
      window.$message?.success(`已清理 ${result.deleted} 条审计日志`);
      cleanupVisible.value = false;
      await getDataByPage();
    }
  } finally {
    cleanupLoading.value = false;
  }
}
</script>

<template>
  <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
    <NCard :bordered="false" size="small" class="card-wrapper">
      <NCollapse>
        <NCollapseItem title="搜索" name="audit-log-search">
          <NForm :model="searchParams" label-placement="left" :label-width="82">
            <NGrid responsive="screen" item-responsive>
              <NFormItemGi span="24 s:12 m:6" label="操作人" class="pr-24px">
                <NInput v-model:value="searchParams.adminUserName" placeholder="请输入操作人" />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="动作" class="pr-24px">
                <NSelect v-model:value="searchParams.action" :options="actionOptions" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="资源" class="pr-24px">
                <NInput v-model:value="searchParams.resourceType" placeholder="请输入资源类型" />
              </NFormItemGi>
              <NFormItemGi span="24 m:12" class="pr-24px">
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

    <NCard title="审计日志" :bordered="false" size="small" class="card-wrapper sm:flex-1-hidden">
      <template #header-extra>
        <TableHeaderOperation v-model:columns="columnChecks" :loading="loading" @refresh="getData">
          <template #prefix>
            <NSpace size="small">
              <NButton
                v-if="hasButtonAuth('export')"
                size="small"
                type="primary"
                ghost
                :loading="exportLoading"
                @click="exportAuditLogs"
              >
                <template #icon>
                  <icon-carbon-download class="text-icon" />
                </template>
                导出
              </NButton>
              <NButton v-if="hasButtonAuth('cleanup')" size="small" type="warning" ghost @click="openCleanup">
                <template #icon>
                  <icon-carbon-clean class="text-icon" />
                </template>
                清理
              </NButton>
            </NSpace>
          </template>
          <template #default></template>
        </TableHeaderOperation>
      </template>
      <NDataTable
        :columns="columns"
        :data="data"
        size="small"
        :flex-height="!appStore.isMobile"
        :scroll-x="1360"
        :loading="loading"
        remote
        :row-key="row => row.id"
        :pagination="mobilePagination"
        class="sm:h-full"
      />
    </NCard>

    <NDrawer v-model:show="cleanupVisible" :width="420">
      <NDrawerContent title="清理审计日志" closable>
        <NForm label-placement="left" :label-width="96">
          <NFormItem label="保留天数">
            <NInputNumber v-model:value="cleanupRetentionDays" class="w-full" :min="7" :precision="0" />
          </NFormItem>
          <NAlert type="warning" :show-icon="false">将删除早于保留天数的审计日志，最近7天日志不可清理。</NAlert>
        </NForm>
        <template #footer>
          <NSpace justify="end">
            <NButton @click="cleanupVisible = false">取消</NButton>
            <NPopconfirm @positive-click="cleanupAuditLogs">
              <template #trigger>
                <NButton type="warning" :loading="cleanupLoading">确认清理</NButton>
              </template>
              确认清理过期审计日志？
            </NPopconfirm>
          </NSpace>
        </template>
      </NDrawerContent>
    </NDrawer>
  </div>
</template>
