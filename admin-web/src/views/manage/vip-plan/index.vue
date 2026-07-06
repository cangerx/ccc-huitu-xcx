<script setup lang="tsx">
import { computed, ref, watch } from 'vue';
import { jsonClone } from '@sa/utils';
import { NButton, NPopconfirm, NTag } from 'naive-ui';
import { enableStatusOptions, enableStatusRecord } from '@/constants/business';
import {
  fetchAddVIPPlan,
  fetchDeleteVIPPlan,
  fetchGetVIPPlanList,
  fetchUpdateVIPPlan
} from '@/service/api';
import { useAppStore } from '@/store/modules/app';
import { useAuth } from '@/hooks/business/auth';
import { defaultTransform, useNaivePaginatedTable, useTableOperate } from '@/hooks/common/table';
import { useFormRules, useNaiveForm } from '@/hooks/common/form';
import { translateOptions } from '@/utils/common';
import { $t } from '@/locales';

defineOptions({ name: 'ManageVipPlan' });

const appStore = useAppStore();
const { buttonAuth } = useAuth();

const searchParams = ref<Api.SystemManage.VIPPlanSearchParams>({
  current: 1,
  size: 10,
  key: null,
  name: null,
  memberType: null,
  status: null
});

const { columns, columnChecks, data, getData, getDataByPage, loading, mobilePagination } = useNaivePaginatedTable({
  api: () => fetchGetVIPPlanList(searchParams.value),
  transform: response => defaultTransform(response),
  onPaginationParamsChange: params => {
    searchParams.value.current = params.page;
    searchParams.value.size = params.pageSize;
  },
  columns: () => [
    { type: 'selection', align: 'center', width: 48 },
    { key: 'index', title: $t('common.index'), align: 'center', width: 64, render: (_, index) => index + 1 },
    { key: 'name', title: $t('page.manage.vipPlan.name'), minWidth: 140 },
    { key: 'key', title: $t('page.manage.vipPlan.key'), minWidth: 140 },
    { key: 'memberType', title: $t('page.manage.vipPlan.memberType'), align: 'center', width: 120 },
    {
      key: 'priceCents',
      title: $t('page.manage.vipPlan.price'),
      align: 'center',
      width: 120,
      render: row => `¥${(row.priceCents / 100).toFixed(2)}`
    },
    { key: 'durationDays', title: $t('page.manage.vipPlan.durationDays'), align: 'center', width: 110 },
    { key: 'points', title: $t('page.manage.vipPlan.points'), align: 'center', width: 100 },
    { key: 'sort', title: $t('page.manage.vipPlan.sort'), align: 'center', width: 80 },
    {
      key: 'status',
      title: $t('page.manage.common.status.title'),
      align: 'center',
      width: 100,
      render: row => {
        if (row.status === null) return null;
        const tagMap: Record<Api.Common.EnableStatus, NaiveUI.ThemeColor> = { 1: 'success', 2: 'warning' };
        return <NTag type={tagMap[row.status]}>{$t(enableStatusRecord[row.status])}</NTag>;
      }
    },
    {
      key: 'operate',
      title: $t('common.operate'),
      align: 'center',
      width: 130,
      render: row => (
        <div class="flex-center gap-8px">
          {buttonAuth.value.edit && (
            <NButton type="primary" ghost size="small" onClick={() => handleEditRow(row.id)}>
              {$t('common.edit')}
            </NButton>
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

const { drawerVisible, operateType, editingData, handleAdd, handleEdit, checkedRowKeys, onBatchDeleted, onDeleted } =
  useTableOperate(data, 'id', getData);

function handleEditRow(id: number) {
  handleEdit(id);
}

function resetSearch() {
  Object.assign(searchParams.value, {
    current: 1,
    size: searchParams.value.size || 10,
    key: null,
    name: null,
    memberType: null,
    status: null
  });
  getDataByPage();
}

async function handleBatchDelete() {
  await fetchDeleteVIPPlan(checkedRowKeys.value.map(Number));
  onBatchDeleted();
}

async function handleDelete(id: number) {
  await fetchDeleteVIPPlan([id]);
  onDeleted();
}

type VIPPlanModel = Api.SystemManage.VIPPlanOperateParams;
const visible = drawerVisible;
const { formRef, validate, restoreValidation } = useNaiveForm();
const { defaultRequiredRule } = useFormRules();
const formTitle = computed(() =>
  operateType.value === 'add' ? $t('page.manage.vipPlan.addPlan') : $t('page.manage.vipPlan.editPlan')
);
const model = ref<VIPPlanModel>(createDefaultModel());

function createDefaultModel(): VIPPlanModel {
  return {
    key: '',
    name: '',
    memberType: 'basic',
    priceCents: 0,
    originalPriceCents: 0,
    durationDays: 30,
    points: 0,
    unit: '',
    tag: '',
    trialDays: 0,
    trialPriceCents: 0,
    autoRenewPriceCents: 0,
    benefits: [],
    sort: 0,
    status: '1'
  };
}

function initModel() {
  model.value = createDefaultModel();
  if (operateType.value === 'edit' && editingData.value) {
    Object.assign(model.value, jsonClone(editingData.value), {
      benefits: editingData.value.benefits || []
    });
  }
}

function closeDrawer() {
  visible.value = false;
}

async function handleSubmit() {
  await validate();
  if (operateType.value === 'add') {
    await fetchAddVIPPlan(model.value);
  } else {
    await fetchUpdateVIPPlan(model.value);
  }
  window.$message?.success($t('common.updateSuccess'));
  closeDrawer();
  getDataByPage();
}

watch(visible, () => {
  if (visible.value) {
    initModel();
    restoreValidation();
  }
});
</script>

<template>
  <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
    <NCard :bordered="false" size="small" class="card-wrapper">
      <NCollapse>
        <NCollapseItem :title="$t('common.search')" name="vip-plan-search">
          <NForm :model="searchParams" label-placement="left" :label-width="88">
            <NGrid responsive="screen" item-responsive>
              <NFormItemGi span="24 s:12 m:6" :label="$t('page.manage.vipPlan.key')" class="pr-24px">
                <NInput v-model:value="searchParams.key" :placeholder="$t('page.manage.vipPlan.form.key')" />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" :label="$t('page.manage.vipPlan.name')" class="pr-24px">
                <NInput v-model:value="searchParams.name" :placeholder="$t('page.manage.vipPlan.form.name')" />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" :label="$t('page.manage.vipPlan.memberType')" class="pr-24px">
                <NInput
                  v-model:value="searchParams.memberType"
                  :placeholder="$t('page.manage.vipPlan.form.memberType')"
                />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" :label="$t('page.manage.common.status.title')" class="pr-24px">
                <NSelect
                  v-model:value="searchParams.status"
                  :options="translateOptions(enableStatusOptions)"
                  clearable
                />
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

    <NCard
      :title="$t('page.manage.vipPlan.title')"
      :bordered="false"
      size="small"
      class="card-wrapper sm:flex-1-hidden"
    >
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
        :scroll-x="1112"
        :loading="loading"
        remote
        :row-key="row => row.id"
        :pagination="mobilePagination"
        class="sm:h-full"
      />
    </NCard>

    <NDrawer v-model:show="visible" display-directive="show" :width="520">
      <NDrawerContent :title="formTitle" :native-scrollbar="false" closable>
        <NForm
          ref="formRef"
          :model="model"
          :rules="{ key: defaultRequiredRule, name: defaultRequiredRule, status: defaultRequiredRule }"
        >
          <NGrid :cols="2" :x-gap="12">
            <NGi>
              <NFormItem :label="$t('page.manage.vipPlan.key')" path="key">
                <NInput v-model:value="model.key" :placeholder="$t('page.manage.vipPlan.form.key')" />
              </NFormItem>
            </NGi>
            <NGi>
              <NFormItem :label="$t('page.manage.vipPlan.name')" path="name">
                <NInput v-model:value="model.name" :placeholder="$t('page.manage.vipPlan.form.name')" />
              </NFormItem>
            </NGi>
          </NGrid>
          <NGrid :cols="2" :x-gap="12">
            <NGi>
              <NFormItem :label="$t('page.manage.vipPlan.memberType')" path="memberType">
                <NInput v-model:value="model.memberType" :placeholder="$t('page.manage.vipPlan.form.memberType')" />
              </NFormItem>
            </NGi>
            <NGi>
              <NFormItem :label="$t('page.manage.vipPlan.durationDays')" path="durationDays">
                <NInputNumber v-model:value="model.durationDays" class="w-full" :min="0" />
              </NFormItem>
            </NGi>
          </NGrid>
          <NGrid :cols="2" :x-gap="12">
            <NGi>
              <NFormItem :label="$t('page.manage.vipPlan.priceCents')" path="priceCents">
                <NInputNumber v-model:value="model.priceCents" class="w-full" :min="0" />
              </NFormItem>
            </NGi>
            <NGi>
              <NFormItem :label="$t('page.manage.vipPlan.originalPriceCents')" path="originalPriceCents">
                <NInputNumber v-model:value="model.originalPriceCents" class="w-full" :min="0" />
              </NFormItem>
            </NGi>
          </NGrid>
          <NGrid :cols="2" :x-gap="12">
            <NGi>
              <NFormItem :label="$t('page.manage.vipPlan.trialPriceCents')" path="trialPriceCents">
                <NInputNumber v-model:value="model.trialPriceCents" class="w-full" :min="0" />
              </NFormItem>
            </NGi>
            <NGi>
              <NFormItem :label="$t('page.manage.vipPlan.autoRenewPriceCents')" path="autoRenewPriceCents">
                <NInputNumber v-model:value="model.autoRenewPriceCents" class="w-full" :min="0" />
              </NFormItem>
            </NGi>
          </NGrid>
          <NGrid :cols="2" :x-gap="12">
            <NGi>
              <NFormItem :label="$t('page.manage.vipPlan.points')" path="points">
                <NInputNumber v-model:value="model.points" class="w-full" :min="0" />
              </NFormItem>
            </NGi>
            <NGi>
              <NFormItem :label="$t('page.manage.vipPlan.trialDays')" path="trialDays">
                <NInputNumber v-model:value="model.trialDays" class="w-full" :min="0" />
              </NFormItem>
            </NGi>
          </NGrid>
          <NGrid :cols="2" :x-gap="12">
            <NGi>
              <NFormItem :label="$t('page.manage.vipPlan.unit')" path="unit">
                <NInput v-model:value="model.unit" :placeholder="$t('page.manage.vipPlan.form.unit')" />
              </NFormItem>
            </NGi>
            <NGi>
              <NFormItem :label="$t('page.manage.vipPlan.tag')" path="tag">
                <NInput v-model:value="model.tag" :placeholder="$t('page.manage.vipPlan.form.tag')" />
              </NFormItem>
            </NGi>
          </NGrid>
          <NFormItem :label="$t('page.manage.vipPlan.benefits')" path="benefits">
            <NDynamicTags v-model:value="model.benefits" />
          </NFormItem>
          <NGrid :cols="2" :x-gap="12">
            <NGi>
              <NFormItem :label="$t('page.manage.vipPlan.sort')" path="sort">
                <NInputNumber v-model:value="model.sort" class="w-full" />
              </NFormItem>
            </NGi>
            <NGi>
              <NFormItem :label="$t('page.manage.common.status.title')" path="status">
                <NRadioGroup v-model:value="model.status">
                  <NRadio
                    v-for="item in enableStatusOptions"
                    :key="item.value"
                    :value="item.value"
                    :label="$t(item.label)"
                  />
                </NRadioGroup>
              </NFormItem>
            </NGi>
          </NGrid>
        </NForm>
        <template #footer>
          <NSpace :size="16">
            <NButton @click="closeDrawer">{{ $t('common.cancel') }}</NButton>
            <NButton type="primary" @click="handleSubmit">{{ $t('common.confirm') }}</NButton>
          </NSpace>
        </template>
      </NDrawerContent>
    </NDrawer>
  </div>
</template>
