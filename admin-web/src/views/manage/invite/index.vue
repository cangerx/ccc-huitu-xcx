<script setup lang="tsx">
import { ref } from 'vue';
import { NTag } from 'naive-ui';
import { fetchExportInvites, fetchGetInviteList } from '@/service/api';
import { useAuth } from '@/hooks/business/auth';
import { useAppStore } from '@/store/modules/app';
import { defaultTransform, useNaivePaginatedTable } from '@/hooks/common/table';

defineOptions({ name: 'ManageInvite' });

const appStore = useAppStore();
const { hasButtonAuth } = useAuth();

const searchParams = ref<Api.SystemManage.InviteSearchParams>({
  current: 1,
  size: 10
});
const exportLoading = ref(false);

const { columns, columnChecks, data, getData, loading, mobilePagination } = useNaivePaginatedTable({
  api: () => fetchGetInviteList(searchParams.value),
  transform: response => defaultTransform(response),
  onPaginationParamsChange: params => {
    searchParams.value.current = params.page || 1;
    searchParams.value.size = params.pageSize || 10;
  },
  columns: () => [
    { key: 'id', title: '关系ID', align: 'center', width: 90 },
    { key: 'inviterId', title: '邀请人ID', align: 'center', width: 110 },
    { key: 'inviteeId', title: '被邀请人ID', align: 'center', width: 120 },
    { key: 'inviteCode', title: '邀请码', align: 'center', width: 130 },
    { key: 'bindIp', title: '绑定IP', align: 'center', width: 140 },
    { key: 'deviceFingerprint', title: '设备指纹', minWidth: 180, ellipsis: { tooltip: true } },
    {
      key: 'rewardStatus',
      title: '奖励状态',
      align: 'center',
      width: 110,
      render: row => <NTag type={rewardStatusTag(row.rewardStatus)}>{rewardStatusLabel(row.rewardStatus)}</NTag>
    },
    { key: 'rewardBlockReason', title: '拦截原因', minWidth: 220, ellipsis: { tooltip: true } },
    { key: 'createdAt', title: '创建时间', width: 180 }
  ]
});

function rewardStatusLabel(status: Api.SystemManage.InviteRewardStatus) {
  const map: Record<Api.SystemManage.InviteRewardStatus, string> = {
    granted: '已发放',
    pending: '待发放',
    blocked: '已拦截'
  };
  return map[status] || status;
}

function rewardStatusTag(status: Api.SystemManage.InviteRewardStatus): NaiveUI.ThemeColor {
  const map: Record<Api.SystemManage.InviteRewardStatus, NaiveUI.ThemeColor> = {
    granted: 'success',
    pending: 'warning',
    blocked: 'error'
  };
  return map[status] || 'default';
}

async function exportInvites() {
  exportLoading.value = true;
  try {
    const { error, data: blob } = await fetchExportInvites();
    if (error || !blob) return;
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = `invites-${new Date().toISOString().replace(/[-:T]/g, '').slice(0, 14)}.csv`;
    document.body.append(link);
    link.click();
    link.remove();
    URL.revokeObjectURL(url);
    window.$message?.success('邀请关系导出已开始');
  } finally {
    exportLoading.value = false;
  }
}
</script>

<template>
  <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
    <NCard title="邀请关系列表" :bordered="false" size="small" class="card-wrapper sm:flex-1-hidden">
      <template #header-extra>
        <TableHeaderOperation v-model:columns="columnChecks" :loading="loading" @refresh="getData">
          <template #prefix>
            <NButton
              v-if="hasButtonAuth('export')"
              size="small"
              type="primary"
              ghost
              :loading="exportLoading"
              @click="exportInvites"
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
        :scroll-x="1300"
        :loading="loading"
        remote
        :row-key="row => row.id"
        :pagination="mobilePagination"
        class="sm:h-full"
      />
    </NCard>
  </div>
</template>
