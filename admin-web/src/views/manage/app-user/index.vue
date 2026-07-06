<script setup lang="tsx">
import { ref } from 'vue';
import { NButton, NPopconfirm, NTag } from 'naive-ui';
import { enableStatusRecord } from '@/constants/business';
import { fetchGetAppUserList, fetchUpdateAppUserStatus } from '@/service/api';
import { useAppStore } from '@/store/modules/app';
import { useAuth } from '@/hooks/business/auth';
import { useRouterPush } from '@/hooks/common/router';
import { defaultTransform, useNaivePaginatedTable } from '@/hooks/common/table';
import { $t } from '@/locales';

defineOptions({ name: 'ManageAppUser' });

const appStore = useAppStore();
const { buttonAuth } = useAuth();
const { routerPushByKey } = useRouterPush();

const searchParams = ref<Api.SystemManage.AppUserSearchParams>({
  current: 1,
  size: 10,
  id: null,
  openid: null,
  phone: null,
  nickname: null,
  status: null
});

const { columns, columnChecks, data, getData, getDataByPage, loading, mobilePagination } = useNaivePaginatedTable({
  api: () => fetchGetAppUserList(searchParams.value),
  transform: response => defaultTransform(response),
  onPaginationParamsChange: params => {
    searchParams.value.current = params.page;
    searchParams.value.size = params.pageSize;
  },
  columns: () => [
    { key: 'id', title: '用户ID', align: 'center', width: 110 },
    { key: 'nickname', title: '昵称', minWidth: 140 },
    { key: 'phone', title: '手机号', align: 'center', width: 140 },
    { key: 'openid', title: 'OpenID', minWidth: 220, ellipsis: { tooltip: true } },
    { key: 'unionid', title: 'UnionID', minWidth: 180, ellipsis: { tooltip: true } },
    {
      key: 'status',
      title: '状态',
      align: 'center',
      width: 100,
      render: row => {
        const tagMap: Record<Api.Common.EnableStatus, NaiveUI.ThemeColor> = { 1: 'success', 2: 'warning' };
        return <NTag type={tagMap[row.status]}>{$t(enableStatusRecord[row.status])}</NTag>;
      }
    },
    { key: 'lastLoginAt', title: '最近登录', width: 180 },
    { key: 'createdAt', title: '创建时间', width: 180 },
    {
      key: 'operate',
      title: $t('common.operate'),
      align: 'center',
      width: 180,
      render: row => {
        const nextStatus: Api.Common.EnableStatus = row.status === '1' ? '2' : '1';
        const label = row.status === '1' ? '禁用' : '启用';
        return (
          <div class="flex-center gap-8px">
            <NButton type="primary" ghost size="small" onClick={() => openDetail(row.id)}>
              详情
            </NButton>
            {buttonAuth.value.status ? (
              <NPopconfirm onPositiveClick={() => updateStatus(row.id, nextStatus)}>
                {{
                  default: () => `确认${label}该C端用户吗？`,
                  trigger: () => (
                    <NButton type={row.status === '1' ? 'warning' : 'success'} ghost size="small">
                      {label}
                    </NButton>
                  )
                }}
              </NPopconfirm>
            ) : null}
          </div>
        );
      }
    }
  ]
});

function openDetail(id: number) {
  routerPushByKey('manage_user-detail', { params: { id: String(id) } });
}

async function updateStatus(id: number, status: Api.Common.EnableStatus) {
  await fetchUpdateAppUserStatus(id, status);
  getDataByPage();
}

function resetSearch() {
  Object.assign(searchParams.value, {
    current: 1,
    size: searchParams.value.size || 10,
    id: null,
    openid: null,
    phone: null,
    nickname: null,
    status: null
  });
  getDataByPage();
}
</script>

<template>
  <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
    <NCard :bordered="false" size="small" class="card-wrapper">
      <NCollapse>
        <NCollapseItem title="搜索" name="app-user-search">
          <NForm :model="searchParams" label-placement="left" :label-width="82">
            <NGrid responsive="screen" item-responsive>
              <NFormItemGi span="24 s:12 m:6" label="用户ID" class="pr-24px">
                <NInputNumber v-model:value="searchParams.id" class="w-full" :min="0" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="昵称" class="pr-24px">
                <NInput v-model:value="searchParams.nickname" placeholder="请输入昵称" />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="手机号" class="pr-24px">
                <NInput v-model:value="searchParams.phone" placeholder="请输入手机号" />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="OpenID" class="pr-24px">
                <NInput v-model:value="searchParams.openid" placeholder="请输入OpenID" />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="状态" class="pr-24px">
                <NSelect
                  v-model:value="searchParams.status"
                  :options="[
                    { label: '启用', value: '1' },
                    { label: '禁用', value: '2' }
                  ]"
                  clearable
                />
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

    <NCard title="C端用户列表" :bordered="false" size="small" class="card-wrapper sm:flex-1-hidden">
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
        :scroll-x="1400"
        :loading="loading"
        remote
        :row-key="row => row.id"
        :pagination="mobilePagination"
        class="sm:h-full"
      />
    </NCard>
  </div>
</template>
