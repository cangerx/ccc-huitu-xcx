<script setup lang="tsx">
import { computed, onMounted, ref, watch } from 'vue';
import { jsonClone } from '@sa/utils';
import { NButton, NPopconfirm, NTag } from 'naive-ui';
import { enableStatusOptions, enableStatusRecord } from '@/constants/business';
import {
  fetchAddToolCategory,
  fetchAddTool,
  fetchDeleteTool,
  fetchGetToolCategoryList,
  fetchGetToolList,
  fetchUpdateToolCategory,
  fetchUpdateTool
} from '@/service/api';
import { useAppStore } from '@/store/modules/app';
import { useAuth } from '@/hooks/business/auth';
import { defaultTransform, useNaivePaginatedTable, useTableOperate } from '@/hooks/common/table';
import { useFormRules, useNaiveForm } from '@/hooks/common/form';
import { translateOptions } from '@/utils/common';
import { uploadAdminContentMedia } from '@/utils/admin-content-upload';
import { $t } from '@/locales';

defineOptions({ name: 'ManageTool' });

const appStore = useAppStore();
const { buttonAuth } = useAuth();

const categoryLoading = ref(false);
const toolCategories = ref<Api.SystemManage.ToolCategory[]>([]);

const categoryOptions = computed(() =>
  toolCategories.value.map(item => ({
    label: `${item.name} (${item.code})`,
    value: item.id,
    disabled: !item.enabled
  }))
);

const categoryCodeOptions = computed(() =>
  toolCategories.value.map(item => ({
    label: `${item.name} (${item.code})`,
    value: item.code
  }))
);

const searchParams = ref<Api.SystemManage.ToolSearchParams>({
  current: 1,
  size: 10,
  categoryCode: null,
  key: null,
  label: null,
  type: null,
  status: null,
  isHot: null,
  new: null,
  vipOnly: null
});

const { columns, columnChecks, data, getData, getDataByPage, loading, mobilePagination } = useNaivePaginatedTable({
  api: () => fetchGetToolList(searchParams.value),
  transform: response => defaultTransform(response),
  onPaginationParamsChange: params => {
    searchParams.value.current = params.page;
    searchParams.value.size = params.pageSize;
  },
  columns: () => [
    { type: 'selection', align: 'center', width: 48 },
    { key: 'index', title: $t('common.index'), align: 'center', width: 64, render: (_, index) => index + 1 },
    { key: 'label', title: $t('page.manage.tool.label'), align: 'center', minWidth: 120 },
    { key: 'key', title: $t('page.manage.tool.key'), minWidth: 140 },
    {
      key: 'categoryCode',
      title: '分类',
      align: 'center',
      width: 120,
      render: row => {
        const category = toolCategories.value.find(item => item.code === row.categoryCode);
        return category ? category.name : row.categoryCode || '-';
      }
    },
    { key: 'type', title: $t('page.manage.tool.type'), align: 'center', width: 110 },
    {
      key: 'costPoints',
      title: $t('page.manage.tool.costPoints'),
      align: 'center',
      width: 110
    },
    {
      key: 'flags',
      title: $t('page.manage.tool.flags'),
      align: 'center',
      minWidth: 180,
      render: row => (
        <div class="flex-center gap-6px">
          {row.isHot ? <NTag type="error">Hot</NTag> : null}
          {row.new ? <NTag type="success">New</NTag> : null}
          {row.hd ? <NTag type="info">HD</NTag> : null}
          {row.vipOnly ? <NTag type="warning">VIP</NTag> : null}
          {row.requiredMemberType ? <NTag type="warning">{row.requiredMemberType}</NTag> : null}
        </div>
      )
    },
    { key: 'sort', title: $t('page.manage.tool.sort'), align: 'center', width: 80 },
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

const categoryColumns: NaiveUI.TableColumn<Api.SystemManage.ToolCategory>[] = [
  { key: 'name', title: '分类名称', minWidth: 120 },
  { key: 'code', title: '分类编码', minWidth: 120 },
  { key: 'sort', title: '排序', align: 'center', width: 80 },
  {
    key: 'enabled',
    title: '状态',
    align: 'center',
    width: 90,
    render: row => <NTag type={row.enabled ? 'success' : 'warning'}>{row.enabled ? '启用' : '停用'}</NTag>
  },
  {
    key: 'operate',
    title: $t('common.operate'),
    align: 'center',
    width: 90,
    render: row => buttonAuth.value.edit ? (
      <NButton type="primary" ghost size="small" onClick={() => handleEditCategory(row)}>
        {$t('common.edit')}
      </NButton>
    ) : null
  }
];

function resetSearch() {
  Object.assign(searchParams.value, {
    current: 1,
    size: searchParams.value.size || 10,
    categoryCode: null,
    key: null,
    label: null,
    type: null,
    status: null,
    isHot: null,
    new: null,
    vipOnly: null
  });
  getDataByPage();
}

async function handleBatchDelete() {
  await fetchDeleteTool(checkedRowKeys.value.map(Number));
  onBatchDeleted();
}

async function handleDelete(id: number) {
  await fetchDeleteTool([id]);
  onDeleted();
}

type ToolModel = Api.SystemManage.ToolOperateParams;
const visible = drawerVisible;
const { formRef, validate, restoreValidation } = useNaiveForm();
const {
  formRef: categoryFormRef,
  validate: validateCategory,
  restoreValidation: restoreCategoryValidation
} = useNaiveForm();
const { defaultRequiredRule } = useFormRules();

const formTitle = computed(() =>
  operateType.value === 'add' ? $t('page.manage.tool.addTool') : $t('page.manage.tool.editTool')
);

const categoryVisible = ref(false);
const categoryOperateType = ref<'add' | 'edit'>('add');
const categoryTitle = computed(() => (categoryOperateType.value === 'add' ? '新增工具分类' : '编辑工具分类'));
const model = ref<ToolModel>(createDefaultModel());
const categoryModel = ref<Api.SystemManage.ToolCategoryOperateParams>(createDefaultCategoryModel());
const coverUploadInputRef = ref<HTMLInputElement | null>(null);
const coverUploading = ref(false);

function createDefaultModel(): ToolModel {
  return {
    key: '',
    categoryId: 0,
    categoryCode: 'image',
    label: '',
    icon: '',
    coverUrl: '',
    bg: '',
    preview: '',
    art: '',
    url: '',
    type: 'image_gen',
    description: '',
    introTitle: '',
    introContent: '',
    paramsSchema: '',
    costPoints: 0,
    sort: 0,
    isHot: false,
    new: false,
    hd: false,
    vipOnly: false,
    requiredMemberType: '',
    status: '1'
  };
}

function createDefaultCategoryModel(): Api.SystemManage.ToolCategoryOperateParams {
  return {
    name: '',
    code: '',
    sort: 0,
    enabled: true
  };
}

function initModel() {
  model.value = createDefaultModel();
  if (operateType.value === 'edit' && editingData.value) {
    Object.assign(model.value, jsonClone(editingData.value));
  }
}

async function loadToolCategories() {
  categoryLoading.value = true;
  try {
    const { error, data: records } = await fetchGetToolCategoryList();
    if (!error && records) {
      toolCategories.value = records;
    }
  } finally {
    categoryLoading.value = false;
  }
}

function handleAddCategory() {
  categoryOperateType.value = 'add';
  categoryModel.value = createDefaultCategoryModel();
  categoryVisible.value = true;
}

function handleEditCategory(row: Api.SystemManage.ToolCategory) {
  categoryOperateType.value = 'edit';
  categoryModel.value = jsonClone({
    id: row.id,
    name: row.name,
    code: row.code,
    sort: row.sort,
    enabled: row.enabled
  });
  categoryVisible.value = true;
}

function closeCategoryDrawer() {
  categoryVisible.value = false;
}

function closeDrawer() {
  visible.value = false;
}

function handleToolCategoryChange(value: number | null) {
  const category = toolCategories.value.find(item => item.id === value);
  model.value.categoryId = value || 0;
  model.value.categoryCode = category?.code || '';
}

async function handleSubmit() {
  await validate();
  if (operateType.value === 'add') {
    await fetchAddTool(model.value);
  } else {
    await fetchUpdateTool(model.value);
  }
  window.$message?.success($t('common.updateSuccess'));
  closeDrawer();
  getDataByPage();
}

async function handleSubmitCategory() {
  await validateCategory();
  if (categoryOperateType.value === 'add') {
    await fetchAddToolCategory(categoryModel.value);
  } else {
    await fetchUpdateToolCategory(categoryModel.value);
  }
  window.$message?.success($t('common.updateSuccess'));
  closeCategoryDrawer();
  await loadToolCategories();
  await getDataByPage();
}

function chooseCoverFile() {
  coverUploadInputRef.value?.click();
}

async function handleCoverFileChange(event: Event) {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  input.value = '';
  if (!file) return;
  coverUploading.value = true;
  try {
    model.value.coverUrl = await uploadAdminContentMedia({ file, usage: 'tool-cover' });
    window.$message?.success('封面图已上传');
  } catch (error) {
    window.$message?.error(error instanceof Error ? error.message : '上传失败');
  } finally {
    coverUploading.value = false;
  }
}

watch(visible, () => {
  if (visible.value) {
    initModel();
    restoreValidation();
  }
});

watch(categoryVisible, () => {
  if (categoryVisible.value) {
    restoreCategoryValidation();
  }
});

onMounted(() => {
  loadToolCategories();
});
</script>

<template>
  <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
    <NCard title="工具分类" :bordered="false" size="small" class="card-wrapper">
      <template #header-extra>
        <NButton v-if="buttonAuth.add" type="primary" ghost @click="handleAddCategory">新增分类</NButton>
      </template>
      <NDataTable
        :columns="categoryColumns"
        :data="toolCategories"
        size="small"
        :loading="categoryLoading"
        :row-key="row => row.id"
        :pagination="false"
        :scroll-x="500"
      />
    </NCard>

    <NCard :bordered="false" size="small" class="card-wrapper">
      <NCollapse>
        <NCollapseItem :title="$t('common.search')" name="tool-search">
          <NForm :model="searchParams" label-placement="left" :label-width="82">
            <NGrid responsive="screen" item-responsive>
              <NFormItemGi span="24 s:12 m:6" label="分类" class="pr-24px">
                <NSelect
                  v-model:value="searchParams.categoryCode"
                  :options="categoryCodeOptions"
                  clearable
                  placeholder="请选择分类"
                />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" :label="$t('page.manage.tool.key')" class="pr-24px">
                <NInput v-model:value="searchParams.key" :placeholder="$t('page.manage.tool.form.key')" />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" :label="$t('page.manage.tool.label')" class="pr-24px">
                <NInput v-model:value="searchParams.label" :placeholder="$t('page.manage.tool.form.label')" />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" :label="$t('page.manage.tool.type')" class="pr-24px">
                <NInput v-model:value="searchParams.type" :placeholder="$t('page.manage.tool.form.type')" />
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

    <NCard :title="$t('page.manage.tool.title')" :bordered="false" size="small" class="card-wrapper sm:flex-1-hidden">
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
        :scroll-x="1180"
        :loading="loading"
        remote
        :row-key="row => row.id"
        :pagination="mobilePagination"
        class="sm:h-full"
      />
    </NCard>

    <NDrawer v-model:show="visible" display-directive="show" :width="460">
      <NDrawerContent :title="formTitle" :native-scrollbar="false" closable>
        <NForm
          ref="formRef"
          :model="model"
          :rules="{ key: defaultRequiredRule, label: defaultRequiredRule, status: defaultRequiredRule }"
        >
          <NFormItem :label="$t('page.manage.tool.key')" path="key">
            <NInput v-model:value="model.key" :placeholder="$t('page.manage.tool.form.key')" />
          </NFormItem>
          <NFormItem :label="$t('page.manage.tool.label')" path="label">
            <NInput v-model:value="model.label" :placeholder="$t('page.manage.tool.form.label')" />
          </NFormItem>
          <NFormItem label="工具分类" path="categoryId">
            <NSelect
              v-model:value="model.categoryId"
              :options="categoryOptions"
              clearable
              placeholder="请选择工具分类"
              @update:value="handleToolCategoryChange"
            />
          </NFormItem>
          <NFormItem :label="$t('page.manage.tool.type')" path="type">
            <NInput v-model:value="model.type" :placeholder="$t('page.manage.tool.form.type')" />
          </NFormItem>
          <NFormItem :label="$t('page.manage.tool.url')" path="url">
            <NInput v-model:value="model.url" :placeholder="$t('page.manage.tool.form.url')" />
          </NFormItem>
          <NFormItem label="封面图" path="coverUrl">
            <NInputGroup>
              <NInput v-model:value="model.coverUrl" placeholder="请输入封面图地址" />
              <NButton :loading="coverUploading" @click="chooseCoverFile">上传</NButton>
            </NInputGroup>
          </NFormItem>
          <NFormItem :label="$t('page.manage.tool.visual')" path="icon">
            <NGrid :cols="2" :x-gap="12">
              <NGi><NInput v-model:value="model.icon" :placeholder="$t('page.manage.tool.icon')" /></NGi>
              <NGi><NInput v-model:value="model.bg" :placeholder="$t('page.manage.tool.bg')" /></NGi>
              <NGi class="mt-12px">
                <NInput v-model:value="model.preview" :placeholder="$t('page.manage.tool.preview')" />
              </NGi>
              <NGi class="mt-12px"><NInput v-model:value="model.art" :placeholder="$t('page.manage.tool.art')" /></NGi>
            </NGrid>
          </NFormItem>
          <NFormItem :label="$t('page.manage.tool.costPoints')" path="costPoints">
            <NInputNumber v-model:value="model.costPoints" class="w-full" :min="0" />
          </NFormItem>
          <NFormItem :label="$t('page.manage.tool.sort')" path="sort">
            <NInputNumber v-model:value="model.sort" class="w-full" />
          </NFormItem>
          <NFormItem :label="$t('page.manage.tool.flags')" path="flags">
            <NSpace>
              <NCheckbox v-model:checked="model.isHot">Hot</NCheckbox>
              <NCheckbox v-model:checked="model.new">New</NCheckbox>
              <NCheckbox v-model:checked="model.hd">HD</NCheckbox>
              <NCheckbox v-model:checked="model.vipOnly">VIP</NCheckbox>
            </NSpace>
          </NFormItem>
          <NFormItem :label="$t('page.manage.tool.requiredMemberType')" path="requiredMemberType">
            <NInput
              v-model:value="model.requiredMemberType"
              :placeholder="$t('page.manage.tool.form.requiredMemberType')"
            />
          </NFormItem>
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
          <NFormItem :label="$t('page.manage.tool.description')" path="description">
            <NInput v-model:value="model.description" type="textarea" :autosize="{ minRows: 3, maxRows: 5 }" />
          </NFormItem>
          <NFormItem label="介绍标题" path="introTitle">
            <NInput v-model:value="model.introTitle" placeholder="请输入介绍标题" />
          </NFormItem>
          <NFormItem label="介绍内容" path="introContent">
            <NInput v-model:value="model.introContent" type="textarea" :autosize="{ minRows: 3, maxRows: 5 }" />
          </NFormItem>
          <NFormItem label="参数 Schema" path="paramsSchema">
            <NInput v-model:value="model.paramsSchema" type="textarea" :autosize="{ minRows: 3, maxRows: 6 }" />
          </NFormItem>
        </NForm>
        <input
          ref="coverUploadInputRef"
          class="hidden"
          type="file"
          accept="image/jpeg,image/png,image/webp,image/gif"
          @change="handleCoverFileChange"
        />
        <template #footer>
          <NSpace :size="16">
            <NButton @click="closeDrawer">{{ $t('common.cancel') }}</NButton>
            <NButton type="primary" @click="handleSubmit">{{ $t('common.confirm') }}</NButton>
          </NSpace>
        </template>
      </NDrawerContent>
    </NDrawer>

    <NDrawer v-model:show="categoryVisible" display-directive="show" :width="420">
      <NDrawerContent :title="categoryTitle" :native-scrollbar="false" closable>
        <NForm
          ref="categoryFormRef"
          :model="categoryModel"
          :rules="{ name: defaultRequiredRule, code: defaultRequiredRule }"
        >
          <NFormItem label="分类名称" path="name">
            <NInput v-model:value="categoryModel.name" placeholder="请输入分类名称" />
          </NFormItem>
          <NFormItem label="分类编码" path="code">
            <NInput v-model:value="categoryModel.code" placeholder="请输入唯一分类编码" />
          </NFormItem>
          <NFormItem label="排序" path="sort">
            <NInputNumber v-model:value="categoryModel.sort" class="w-full" />
          </NFormItem>
          <NFormItem label="状态" path="enabled">
            <NSwitch v-model:value="categoryModel.enabled">
              <template #checked>启用</template>
              <template #unchecked>停用</template>
            </NSwitch>
          </NFormItem>
        </NForm>
        <template #footer>
          <NSpace :size="16">
            <NButton @click="closeCategoryDrawer">{{ $t('common.cancel') }}</NButton>
            <NButton type="primary" @click="handleSubmitCategory">{{ $t('common.confirm') }}</NButton>
          </NSpace>
        </template>
      </NDrawerContent>
    </NDrawer>
  </div>
</template>
