<script setup lang="tsx">
import { ref } from 'vue';
import { NTag } from 'naive-ui';
import { fetchGetMembershipList, fetchSyncExpiredMemberships } from '@/service/api';
import { useAuth } from '@/hooks/business/auth';
import { useAppStore } from '@/store/modules/app';
import { defaultTransform, useNaivePaginatedTable } from '@/hooks/common/table';
import { $t } from '@/locales';

defineOptions({ name: 'ManageMembership' });

const appStore = useAppStore();
const { hasButtonAuth } = useAuth();

const statusOptions: CommonType.Option<Api.SystemManage.MembershipStatus>[] = [
  { label: '有效', value: 'active' },
  { label: '已过期', value: 'expired' }
];

const searchParams = ref<Api.SystemManage.MembershipSearchParams>({
  current: 1,
  size: 10,
  userId: null,
  level: null,
  planId: null,
  status: null
});
const syncExpiredLoading = ref(false);

const { columns, columnChecks, data, getData, getDataByPage, loading, mobilePagination } = useNaivePaginatedTable({
  api: () => fetchGetMembershipList(searchParams.value),
  transform: response => defaultTransform(response),
  onPaginationParamsChange: params => {
    searchParams.value.current = params.page;
    searchParams.value.size = params.pageSize;
  },
  columns: () => [
    { key: 'id', title: '会员ID', align: 'center', width: 90 },
    { key: 'userId', title: '用户ID', align: 'center', width: 90 },
    { key: 'level', title: '会员等级', align: 'center', width: 110 },
    {
      key: 'plan',
      title: '来源套餐',
      minWidth: 140,
      render: row => row.plan?.name || row.planId
    },
    {
      key: 'status',
      title: '状态',
      align: 'center',
      width: 100,
      render: row => (
        <NTag type={row.status === 'active' ? 'success' : 'default'}>{row.status === 'active' ? '有效' : '已过期'}</NTag>
      )
    },
    { key: 'startedAt', title: '开始时间', width: 180 },
    { key: 'expireAt', title: '到期时间', width: 180 },
    { key: 'createdAt', title: '创建时间', width: 180 },
    { key: 'updatedAt', title: '更新时间', width: 180 }
  ]
});

function resetSearch() {
  Object.assign(searchParams.value, {
    current: 1,
    size: searchParams.value.size || 10,
    userId: null,
    level: null,
    planId: null,
    status: null
  });
  getDataByPage();
}

async function syncExpiredMemberships() {
  syncExpiredLoading.value = true;
  try {
    const { error, data: result } = await fetchSyncExpiredMemberships();
    if (error || !result) return;
    window.$message?.success(`已同步 ${result.expired} 个过期会员`);
    getDataByPage();
  } finally {
    syncExpiredLoading.value = false;
  }
}
</script>

<template>
  <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
    <NCard :bordered="false" size="small" class="card-wrapper">
      <NCollapse>
        <NCollapseItem title="搜索" name="membership-search">
          <NForm :model="searchParams" label-placement="left" :label-width="82">
            <NGrid responsive="screen" item-responsive>
              <NFormItemGi span="24 s:12 m:6" label="用户ID" class="pr-24px">
                <NInputNumber v-model:value="searchParams.userId" class="w-full" :min="0" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="会员等级" class="pr-24px">
                <NInput v-model:value="searchParams.level" placeholder="请输入会员等级" />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="套餐ID" class="pr-24px">
                <NInputNumber v-model:value="searchParams.planId" class="w-full" :min="0" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="状态" class="pr-24px">
                <NSelect v-model:value="searchParams.status" :options="statusOptions" clearable />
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

    <NCard title="用户会员列表" :bordered="false" size="small" class="card-wrapper sm:flex-1-hidden">
      <template #header-extra>
        <TableHeaderOperation v-model:columns="columnChecks" :loading="loading" @refresh="getData">
          <template #prefix>
            <NPopconfirm @positive-click="syncExpiredMemberships">
              <template #trigger>
                <NButton
                  v-if="hasButtonAuth('syncExpired')"
                  size="small"
                  type="warning"
                  ghost
                  :loading="syncExpiredLoading"
                >
                  <template #icon>
                    <icon-carbon-time class="text-icon" />
                  </template>
                  同步过期会员
                </NButton>
              </template>
              确认同步已到期但仍标记有效的会员？
            </NPopconfirm>
          </template>
          <template #default></template>
        </TableHeaderOperation>
      </template>
      <NDataTable
        :columns="columns"
        :data="data"
        size="small"
        :flex-height="!appStore.isMobile"
        :scroll-x="1190"
        :loading="loading"
        remote
        :row-key="row => row.id"
        :pagination="mobilePagination"
        class="sm:h-full"
      />
    </NCard>
  </div>
</template>
