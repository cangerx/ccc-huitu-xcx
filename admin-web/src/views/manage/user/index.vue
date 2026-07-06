<script setup lang="tsx">
import { ref } from 'vue';
import { NButton, NInput, NPopconfirm, NTag } from 'naive-ui';
import { enableStatusRecord, userGenderRecord } from '@/constants/business';
import { REG_PWD } from '@/constants/reg';
import { fetchDeleteUser, fetchGetUserList, fetchResetUserPassword, fetchUpdateUserStatus } from '@/service/api';
import { useAppStore } from '@/store/modules/app';
import { useAuth } from '@/hooks/business/auth';
import { defaultTransform, useNaivePaginatedTable, useTableOperate } from '@/hooks/common/table';
import { $t } from '@/locales';
import UserOperateDrawer from './modules/user-operate-drawer.vue';
import UserSearch from './modules/user-search.vue';

const appStore = useAppStore();
const { buttonAuth } = useAuth();
const resetPassword = ref('');

const searchParams = ref<Api.SystemManage.UserSearchParams>({
  current: 1,
  size: 10,
  status: null,
  userName: null,
  userGender: null,
  nickName: null,
  userPhone: null,
  userEmail: null
});

const { columns, columnChecks, data, getData, getDataByPage, loading, mobilePagination } = useNaivePaginatedTable({
  api: () => fetchGetUserList(searchParams.value),
  transform: response => defaultTransform(response),
  onPaginationParamsChange: params => {
    searchParams.value.current = params.page;
    searchParams.value.size = params.pageSize;
  },
  columns: () => [
    {
      type: 'selection',
      align: 'center',
      width: 48
    },
    {
      key: 'index',
      title: $t('common.index'),
      align: 'center',
      width: 64,
      render: (_, index) => index + 1
    },
    {
      key: 'userName',
      title: $t('page.manage.user.userName'),
      align: 'center',
      minWidth: 100
    },
    {
      key: 'userGender',
      title: $t('page.manage.user.userGender'),
      align: 'center',
      width: 100,
      render: row => {
        if (row.userGender === null) {
          return null;
        }

        const tagMap: Record<Api.SystemManage.UserGender, NaiveUI.ThemeColor> = {
          1: 'primary',
          2: 'error'
        };

        const label = $t(userGenderRecord[row.userGender]);

        return <NTag type={tagMap[row.userGender]}>{label}</NTag>;
      }
    },
    {
      key: 'nickName',
      title: $t('page.manage.user.nickName'),
      align: 'center',
      minWidth: 100
    },
    {
      key: 'userPhone',
      title: $t('page.manage.user.userPhone'),
      align: 'center',
      width: 120
    },
    {
      key: 'userEmail',
      title: $t('page.manage.user.userEmail'),
      align: 'center',
      minWidth: 200
    },
    {
      key: 'status',
      title: $t('page.manage.user.userStatus'),
      align: 'center',
      width: 100,
      render: row => {
        if (row.status === null) {
          return null;
        }

        const tagMap: Record<Api.Common.EnableStatus, NaiveUI.ThemeColor> = {
          1: 'success',
          2: 'warning'
        };

        const label = $t(enableStatusRecord[row.status]);

        return <NTag type={tagMap[row.status]}>{label}</NTag>;
      }
    },
    {
      key: 'operate',
      title: $t('common.operate'),
      align: 'center',
      width: 270,
      render: row => (
        <div class="flex-center gap-8px">
          {buttonAuth.value.edit && (
            <NButton type="primary" ghost size="small" onClick={() => edit(row.id)}>
              {$t('common.edit')}
            </NButton>
          )}
          {buttonAuth.value.status && (
            <NPopconfirm onPositiveClick={() => handleUpdateStatus(row)}>
              {{
                default: () => (row.status === '1' ? '确认禁用该用户吗？' : '确认启用该用户吗？'),
                trigger: () => (
                  <NButton type={row.status === '1' ? 'warning' : 'success'} ghost size="small">
                    {row.status === '1' ? '禁用' : '启用'}
                  </NButton>
                )
              }}
            </NPopconfirm>
          )}
          {buttonAuth.value.edit && (
            <NPopconfirm onPositiveClick={() => handleResetPassword(row.id)}>
              {{
                default: () => (
                  <div class="w-220px">
                    <div class="mb-8px">请输入新密码</div>
                    <NInput
                      value={resetPassword.value}
                      type="password"
                      showPasswordOn="click"
                      onUpdateValue={value => {
                        resetPassword.value = value;
                      }}
                    />
                  </div>
                ),
                trigger: () => (
                  <NButton type="info" ghost size="small" onClick={() => setResetPassword()}>
                    重置密码
                  </NButton>
                )
              }}
            </NPopconfirm>
          )}
          {buttonAuth.value.delete && (
            <NPopconfirm onPositiveClick={() => handleDelete(row.id)}>
              {{
                default: () => $t('common.confirmDelete'),
                trigger: () => (
                  <NButton type="error" ghost size="small">
                    {$t('common.delete')}
                  </NButton>
                )
              }}
            </NPopconfirm>
          )}
        </div>
      )
    }
  ]
});

const {
  drawerVisible,
  operateType,
  editingData,
  handleAdd,
  handleEdit,
  checkedRowKeys,
  onBatchDeleted,
  onDeleted
  // closeDrawer
} = useTableOperate(data, 'id', getData);

async function handleBatchDelete() {
  await fetchDeleteUser(checkedRowKeys.value.map(Number));
  onBatchDeleted();
}

async function handleDelete(id: number) {
  await fetchDeleteUser([id]);
  onDeleted();
}

async function handleUpdateStatus(row: Api.SystemManage.User) {
  const status: Api.Common.EnableStatus = row.status === '1' ? '2' : '1';
  await fetchUpdateUserStatus(row.id, status);
  window.$message?.success($t('common.updateSuccess'));
  await getData();
}

function setResetPassword() {
  resetPassword.value = '';
}

async function handleResetPassword(id: number) {
  if (!resetPassword.value) {
    window.$message?.error('密码不能为空');
    return false;
  }
  if (!REG_PWD.test(resetPassword.value)) {
    window.$message?.error($t('form.pwd.invalid'));
    return false;
  }
  await fetchResetUserPassword(id, resetPassword.value);
  window.$message?.success('密码已重置');
  return true;
}

function edit(id: number) {
  handleEdit(id);
}
</script>

<template>
  <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
    <UserSearch v-model:model="searchParams" @search="getDataByPage" />
    <NCard :title="$t('page.manage.user.title')" :bordered="false" size="small" class="card-wrapper sm:flex-1-hidden">
      <template #header-extra>
        <TableHeaderOperation
          v-model:columns="columnChecks"
          :disabled-delete="checkedRowKeys.length === 0"
          :loading="loading"
          :show-add="buttonAuth.add"
          :show-delete="buttonAuth.delete"
          @add="handleAdd"
          @delete="handleBatchDelete"
          @refresh="getData"
        />
      </template>
      <NDataTable
        v-model:checked-row-keys="checkedRowKeys"
        :columns="columns"
        :data="data"
        size="small"
        :flex-height="!appStore.isMobile"
        :scroll-x="962"
        :loading="loading"
        remote
        :row-key="row => row.id"
        :pagination="mobilePagination"
        class="sm:h-full"
      />
      <UserOperateDrawer
        v-model:visible="drawerVisible"
        :operate-type="operateType"
        :row-data="editingData"
        @submitted="getDataByPage"
      />
    </NCard>
  </div>
</template>

<style scoped></style>
