<script setup lang="tsx">
import { computed, onMounted, ref, watch } from 'vue';
import { jsonClone } from '@sa/utils';
import { NButton, NPopconfirm, NTag } from 'naive-ui';
import { enableStatusOptions, enableStatusRecord } from '@/constants/business';
import {
  fetchAddTemplateCategory,
  fetchAddTemplate,
  fetchDeleteTemplate,
  fetchGetTemplateCategoryList,
  fetchGetTemplateList,
  fetchUpdateTemplateCategory,
  fetchUpdateTemplate
} from '@/service/api';
import { useAppStore } from '@/store/modules/app';
import { useAuth } from '@/hooks/business/auth';
import { defaultTransform, useNaivePaginatedTable, useTableOperate } from '@/hooks/common/table';
import { useFormRules, useNaiveForm } from '@/hooks/common/form';
import { translateOptions } from '@/utils/common';
import { uploadAdminContentMedia } from '@/utils/admin-content-upload';
import { $t } from '@/locales';

defineOptions({ name: 'ManageTemplate' });

const appStore = useAppStore();
const { buttonAuth } = useAuth();

const categoryLoading = ref(false);
const templateCategories = ref<Api.SystemManage.TemplateCategory[]>([]);

const categoryOptions = computed(() =>
  templateCategories.value.map(item => ({
    label: `${item.name} (${item.code})`,
    value: item.id,
    disabled: !item.enabled
  }))
);

const categoryCodeOptions = computed(() =>
  templateCategories.value.map(item => ({
    label: `${item.name} (${item.code})`,
    value: item.code
  }))
);

const searchParams = ref<Api.SystemManage.TemplateSearchParams>({
  current: 1,
  size: 10,
  key: null,
  title: null,
  category: null,
  categoryCode: null,
  status: null,
  free: null,
  vipOnly: null
});

const { columns, columnChecks, data, getData, getDataByPage, loading, mobilePagination } = useNaivePaginatedTable({
  api: () => fetchGetTemplateList(searchParams.value),
  transform: response => defaultTransform(response),
  onPaginationParamsChange: params => {
    searchParams.value.current = params.page;
    searchParams.value.size = params.pageSize;
  },
  columns: () => [
    { type: 'selection', align: 'center', width: 48 },
    { key: 'index', title: $t('common.index'), align: 'center', width: 64, render: (_, index) => index + 1 },
    { key: 'title', title: $t('page.manage.template.titleField'), minWidth: 180 },
    { key: 'key', title: $t('page.manage.template.key'), minWidth: 140 },
    {
      key: 'category',
      title: $t('page.manage.template.category'),
      align: 'center',
      width: 120,
      render: row => {
        const category = templateCategories.value.find(item => item.code === row.categoryCode);
        return category ? category.name : row.category || row.categoryCode || '-';
      }
    },
    { key: 'taskType', title: '任务类型', align: 'center', width: 110 },
    { key: 'variant', title: $t('page.manage.template.variant'), align: 'center', width: 110 },
    {
      key: 'access',
      title: $t('page.manage.template.access'),
      align: 'center',
      width: 140,
      render: row => (
        <div class="flex-center gap-6px">
          {row.free ? <NTag type="success">Free</NTag> : null}
          {row.vipOnly ? <NTag type="warning">VIP</NTag> : null}
          {row.requiredMemberType ? <NTag type="warning">{row.requiredMemberType}</NTag> : null}
        </div>
      )
    },
    { key: 'useCount', title: $t('page.manage.template.useCount'), align: 'center', width: 100 },
    { key: 'sort', title: $t('page.manage.template.sort'), align: 'center', width: 80 },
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

const categoryColumns: NaiveUI.TableColumn<Api.SystemManage.TemplateCategory>[] = [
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
    key: null,
    title: null,
    category: null,
    categoryCode: null,
    status: null,
    free: null,
    vipOnly: null
  });
  getDataByPage();
}

async function handleBatchDelete() {
  await fetchDeleteTemplate(checkedRowKeys.value.map(Number));
  onBatchDeleted();
}

async function handleDelete(id: number) {
  await fetchDeleteTemplate([id]);
  onDeleted();
}

type TemplateModel = Api.SystemManage.TemplateOperateParams;
const visible = drawerVisible;
const { formRef, validate, restoreValidation } = useNaiveForm();
const {
  formRef: categoryFormRef,
  validate: validateCategory,
  restoreValidation: restoreCategoryValidation
} = useNaiveForm();
const { defaultRequiredRule } = useFormRules();
const formTitle = computed(() =>
  operateType.value === 'add' ? $t('page.manage.template.addTemplate') : $t('page.manage.template.editTemplate')
);
const model = ref<TemplateModel>(createDefaultModel());
const categoryVisible = ref(false);
const categoryOperateType = ref<'add' | 'edit'>('add');
const categoryTitle = computed(() => (categoryOperateType.value === 'add' ? '新增模板分类' : '编辑模板分类'));
const categoryModel = ref<Api.SystemManage.TemplateCategoryOperateParams>(createDefaultCategoryModel());
const coverUploadInputRef = ref<HTMLInputElement | null>(null);
const previewUploadInputRef = ref<HTMLInputElement | null>(null);
const coverUploading = ref(false);
const previewUploading = ref(false);

function createDefaultModel(): TemplateModel {
  return {
    categoryId: 0,
    categoryCode: 'social',
    key: '',
    title: '',
    category: '',
    tone: '',
    variant: 'image',
    coverUrl: '',
    previewUrls: '',
    taskType: 'text_gen',
    promptTemplate: '',
    materialSchema: '',
    tags: [],
    free: false,
    vipOnly: false,
    requiredMemberType: '',
    useCount: 0,
    sort: 0,
    status: '1'
  };
}

function createDefaultCategoryModel(): Api.SystemManage.TemplateCategoryOperateParams {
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
    const row = jsonClone(editingData.value);
    Object.assign(model.value, row, {
      tags: typeof row.tags === 'string' ? row.tags.split(',').filter(Boolean) : []
    });
  }
}

async function loadTemplateCategories() {
  categoryLoading.value = true;
  try {
    const { error, data: records } = await fetchGetTemplateCategoryList();
    if (!error && records) {
      templateCategories.value = records;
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

function handleEditCategory(row: Api.SystemManage.TemplateCategory) {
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

function handleTemplateCategoryChange(value: number | null) {
  const category = templateCategories.value.find(item => item.id === value);
  model.value.categoryId = value || 0;
  model.value.categoryCode = category?.code || '';
  model.value.category = category?.name || '';
}

async function handleSubmit() {
  await validate();
  if (operateType.value === 'add') {
    await fetchAddTemplate(model.value);
  } else {
    await fetchUpdateTemplate(model.value);
  }
  window.$message?.success($t('common.updateSuccess'));
  closeDrawer();
  getDataByPage();
}

async function handleSubmitCategory() {
  await validateCategory();
  if (categoryOperateType.value === 'add') {
    await fetchAddTemplateCategory(categoryModel.value);
  } else {
    await fetchUpdateTemplateCategory(categoryModel.value);
  }
  window.$message?.success($t('common.updateSuccess'));
  closeCategoryDrawer();
  await loadTemplateCategories();
  await getDataByPage();
}

function chooseCoverFile() {
  coverUploadInputRef.value?.click();
}

function choosePreviewFile() {
  previewUploadInputRef.value?.click();
}

async function handleCoverFileChange(event: Event) {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  input.value = '';
  if (!file) return;
  coverUploading.value = true;
  try {
    model.value.coverUrl = await uploadAdminContentMedia({ file, usage: 'template-cover' });
    window.$message?.success('封面图已上传');
  } catch (error) {
    window.$message?.error(error instanceof Error ? error.message : '上传失败');
  } finally {
    coverUploading.value = false;
  }
}

async function handlePreviewFileChange(event: Event) {
  const input = event.target as HTMLInputElement;
  const files = Array.from(input.files || []);
  input.value = '';
  if (!files.length) return;
  previewUploading.value = true;
  try {
    const urls: string[] = [];
    for (const file of files) {
      urls.push(await uploadAdminContentMedia({ file, usage: 'template-preview' }));
    }
    model.value.previewUrls = appendURLList(model.value.previewUrls, urls);
    window.$message?.success('预览图已上传');
  } catch (error) {
    window.$message?.error(error instanceof Error ? error.message : '上传失败');
  } finally {
    previewUploading.value = false;
  }
}

function appendURLList(current: string, urls: string[]) {
  const existing = current
    .split(/[,，;\n\r]+/)
    .map(item => item.trim())
    .filter(Boolean);
  return [...existing, ...urls].join(',');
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
  loadTemplateCategories();
});
</script>

<template>
  <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
    <NCard title="模板分类" :bordered="false" size="small" class="card-wrapper">
      <template #header-extra>
        <NButton v-if="buttonAuth.add" type="primary" ghost @click="handleAddCategory">新增分类</NButton>
      </template>
      <NDataTable
        :columns="categoryColumns"
        :data="templateCategories"
        size="small"
        :loading="categoryLoading"
        :row-key="row => row.id"
        :pagination="false"
        :scroll-x="500"
      />
    </NCard>

    <NCard :bordered="false" size="small" class="card-wrapper">
      <NCollapse>
        <NCollapseItem :title="$t('common.search')" name="template-search">
          <NForm :model="searchParams" label-placement="left" :label-width="82">
            <NGrid responsive="screen" item-responsive>
              <NFormItemGi span="24 s:12 m:6" :label="$t('page.manage.template.category')" class="pr-24px">
                <NSelect
                  v-model:value="searchParams.categoryCode"
                  :options="categoryCodeOptions"
                  clearable
                  placeholder="请选择分类"
                />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" :label="$t('page.manage.template.key')" class="pr-24px">
                <NInput v-model:value="searchParams.key" :placeholder="$t('page.manage.template.form.key')" />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" :label="$t('page.manage.template.titleField')" class="pr-24px">
                <NInput v-model:value="searchParams.title" :placeholder="$t('page.manage.template.form.title')" />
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
      :title="$t('page.manage.template.title')"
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
        :scroll-x="1192"
        :loading="loading"
        remote
        :row-key="row => row.id"
        :pagination="mobilePagination"
        class="sm:h-full"
      />
    </NCard>

    <NDrawer v-model:show="visible" display-directive="show" :width="480">
      <NDrawerContent :title="formTitle" :native-scrollbar="false" closable>
        <NForm
          ref="formRef"
          :model="model"
          :rules="{ key: defaultRequiredRule, title: defaultRequiredRule, status: defaultRequiredRule }"
        >
          <NFormItem :label="$t('page.manage.template.key')" path="key">
            <NInput v-model:value="model.key" :placeholder="$t('page.manage.template.form.key')" />
          </NFormItem>
          <NFormItem :label="$t('page.manage.template.titleField')" path="title">
            <NInput v-model:value="model.title" :placeholder="$t('page.manage.template.form.title')" />
          </NFormItem>
          <NFormItem :label="$t('page.manage.template.category')" path="categoryId">
            <NSelect
              v-model:value="model.categoryId"
              :options="categoryOptions"
              clearable
              placeholder="请选择模板分类"
              @update:value="handleTemplateCategoryChange"
            />
          </NFormItem>
          <NGrid :cols="2" :x-gap="12">
            <NGi>
              <NFormItem label="任务类型" path="taskType">
                <NInput v-model:value="model.taskType" placeholder="text_gen / image_gen / video_gen" />
              </NFormItem>
            </NGi>
            <NGi>
              <NFormItem :label="$t('page.manage.template.variant')" path="variant">
                <NInput v-model:value="model.variant" :placeholder="$t('page.manage.template.form.variant')" />
              </NFormItem>
            </NGi>
          </NGrid>
          <NFormItem :label="$t('page.manage.template.tone')" path="tone">
            <NInput v-model:value="model.tone" :placeholder="$t('page.manage.template.form.tone')" />
          </NFormItem>
          <NFormItem :label="$t('page.manage.template.coverUrl')" path="coverUrl">
            <NInputGroup>
              <NInput v-model:value="model.coverUrl" :placeholder="$t('page.manage.template.form.coverUrl')" />
              <NButton :loading="coverUploading" @click="chooseCoverFile">上传</NButton>
            </NInputGroup>
          </NFormItem>
          <NFormItem label="预览图" path="previewUrls">
            <NInputGroup>
              <NInput v-model:value="model.previewUrls" placeholder="多个地址用英文逗号分隔" />
              <NButton :loading="previewUploading" @click="choosePreviewFile">上传</NButton>
            </NInputGroup>
          </NFormItem>
          <NFormItem label="提示词模板" path="promptTemplate">
            <NInput
              v-model:value="model.promptTemplate"
              type="textarea"
              :autosize="{ minRows: 3, maxRows: 6 }"
              placeholder="使用 {{prompt}} 作为用户输入占位符"
            />
          </NFormItem>
          <NFormItem label="素材配置" path="materialSchema">
            <NInput
              v-model:value="model.materialSchema"
              type="textarea"
              :autosize="{ minRows: 3, maxRows: 6 }"
              placeholder='可选 JSON，例如 {"label":"参考照片","required":true,"min":1,"max":3}'
            />
          </NFormItem>
          <NFormItem :label="$t('page.manage.template.tags')" path="tags">
            <NDynamicTags v-model:value="model.tags" />
          </NFormItem>
          <NFormItem :label="$t('page.manage.template.access')" path="access">
            <NSpace>
              <NCheckbox v-model:checked="model.free">Free</NCheckbox>
              <NCheckbox v-model:checked="model.vipOnly">VIP</NCheckbox>
            </NSpace>
          </NFormItem>
          <NFormItem :label="$t('page.manage.template.requiredMemberType')" path="requiredMemberType">
            <NInput
              v-model:value="model.requiredMemberType"
              :placeholder="$t('page.manage.template.form.requiredMemberType')"
            />
          </NFormItem>
          <NGrid :cols="2" :x-gap="12">
            <NGi>
              <NFormItem :label="$t('page.manage.template.useCount')" path="useCount">
                <NInputNumber v-model:value="model.useCount" class="w-full" :min="0" />
              </NFormItem>
            </NGi>
            <NGi>
              <NFormItem :label="$t('page.manage.template.sort')" path="sort">
                <NInputNumber v-model:value="model.sort" class="w-full" />
              </NFormItem>
            </NGi>
          </NGrid>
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
        </NForm>
        <input
          ref="coverUploadInputRef"
          class="hidden"
          type="file"
          accept="image/jpeg,image/png,image/webp,image/gif"
          @change="handleCoverFileChange"
        />
        <input
          ref="previewUploadInputRef"
          class="hidden"
          type="file"
          accept="image/jpeg,image/png,image/webp,image/gif"
          multiple
          @change="handlePreviewFileChange"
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
