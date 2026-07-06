<script setup lang="tsx">
import { computed, ref } from 'vue';
import { NButton, NImage, NPopconfirm, NTag } from 'naive-ui';
import {
  fetchAuditAssets,
  fetchCleanupDeletedAssets,
  fetchDeleteAssets,
  fetchExportAssets,
  fetchGetAssetList,
  fetchRestoreAssets
} from '@/service/api';
import { useAppStore } from '@/store/modules/app';
import { useAuth } from '@/hooks/business/auth';
import { defaultTransform, useNaivePaginatedTable } from '@/hooks/common/table';
import { $t } from '@/locales';

defineOptions({ name: 'ManageAsset' });

const appStore = useAppStore();
const { buttonAuth, hasButtonAuth } = useAuth();

const assetTypeOptions: CommonType.Option<Api.SystemManage.AssetType>[] = [
  { label: '图片', value: 'image' },
  { label: '视频', value: 'video' },
  { label: '文本', value: 'text' },
  { label: '音频', value: 'audio' },
  { label: '文件', value: 'file' }
];

const sourceTypeOptions = [
  { label: 'AI任务', value: 'ai_task' },
  { label: 'AI套图', value: 'ai_task_suite' },
  { label: '用户上传', value: 'upload' }
];

const deletedOptions = [
  { label: '正常作品', value: 'active' },
  { label: '已删除', value: 'deleted' },
  { label: '全部', value: 'all' }
];

const auditStatusOptions: CommonType.Option<Api.SystemManage.AssetAuditStatus>[] = [
  { label: '待审核', value: 'pending' },
  { label: '已通过', value: 'approved' },
  { label: '已拒绝', value: 'rejected' }
];

const searchParams = ref<Api.SystemManage.AssetSearchParams>({
  current: 1,
  size: 10,
  userId: null,
  assetType: null,
  sourceType: null,
  title: null,
  auditStatus: null,
  includeDeleted: null,
  deletedOnly: null
});
const deletedFilter = ref<'active' | 'deleted' | 'all'>('active');
const detailVisible = ref(false);
const currentRow = ref<Api.SystemManage.Asset | null>(null);
const auditVisible = ref(false);
const auditLoading = ref(false);
const auditRow = ref<Api.SystemManage.Asset | null>(null);
const exportLoading = ref(false);
const cleanupVisible = ref(false);
const cleanupLoading = ref(false);
const cleanupModel = ref<Api.SystemManage.AssetCleanupParams>({
  retentionDays: 30,
  limit: 100,
  physicalDelete: false
});
const cleanupResult = ref<Api.SystemManage.AssetCleanupResult | null>(null);
const auditModel = ref<Api.SystemManage.AssetAuditParams>({
  ids: [],
  status: 'approved',
  remark: ''
});

const { columns, columnChecks, data, getData, getDataByPage, loading, mobilePagination } = useNaivePaginatedTable({
  api: () => fetchGetAssetList(searchParams.value),
  transform: response => defaultTransform(response),
  onPaginationParamsChange: params => {
    searchParams.value.current = params.page;
    searchParams.value.size = params.pageSize;
  },
  columns: () => [
    { key: 'id', title: '作品ID', align: 'center', width: 90 },
    { key: 'userId', title: '用户ID', align: 'center', width: 90 },
    {
      key: 'preview',
      title: '预览',
      align: 'center',
      width: 100,
      render: row => {
        if (row.assetType === 'image' && (row.thumbUrl || row.url)) {
          return <NImage width={56} height={56} object-fit="cover" src={row.thumbUrl || row.url} />;
        }
        const labelMap: Record<string, string> = { video: '视频', text: '文本', audio: '音频', file: '文件' };
        return <NTag>{labelMap[row.assetType] || row.assetType}</NTag>;
      }
    },
    {
      key: 'assetType',
      title: '类型',
      align: 'center',
      width: 90,
      render: row => {
        const labelMap: Record<string, string> = { image: '图片', video: '视频', text: '文本', audio: '音频', file: '文件' };
        return labelMap[row.assetType] || row.assetType;
      }
    },
    { key: 'title', title: '标题', minWidth: 180, ellipsis: { tooltip: true } },
    {
      key: 'sourceType',
      title: '来源',
      align: 'center',
      width: 110,
      render: row => <NTag type={row.sourceType === 'ai_task' || row.sourceType === 'ai_task_suite' ? 'info' : 'default'}>{sourceLabel(row.sourceType)}</NTag>
    },
    { key: 'sourceId', title: '来源ID', align: 'center', width: 100 },
    {
      key: 'auditStatus',
      title: '审核',
      align: 'center',
      width: 110,
      render: row => <NTag type={auditStatusType(row.auditStatus)}>{auditStatusLabel(row.auditStatus)}</NTag>
    },
    {
      key: 'url',
      title: '文件地址',
      minWidth: 260,
      ellipsis: { tooltip: true }
    },
    {
      key: 'deletedAt',
      title: '状态',
      align: 'center',
      width: 100,
      render: row => <NTag type={row.deletedAt ? 'error' : 'success'}>{row.deletedAt ? '已删除' : '正常'}</NTag>
    },
    { key: 'createdAt', title: '创建时间', width: 180 },
    {
      key: 'operate',
      title: $t('common.operate'),
      align: 'center',
      fixed: 'right',
      width: 280,
      render: row => (
        <div class="flex-center gap-8px">
          <NButton type="primary" ghost size="small" onClick={() => openDetail(row)}>
            详情
          </NButton>
          {hasButtonAuth('audit') && !row.deletedAt && row.auditStatus !== 'approved' ? (
            <NPopconfirm onPositiveClick={() => handleAudit(row, 'approved')}>
              {{
                default: () => '确认通过该作品？',
                trigger: () => (
                  <NButton type="success" ghost size="small">
                    通过
                  </NButton>
                )
              }}
            </NPopconfirm>
          ) : null}
          {hasButtonAuth('audit') && !row.deletedAt && row.auditStatus !== 'rejected' ? (
            <NButton type="warning" ghost size="small" onClick={() => openReject(row)}>
              拒绝
            </NButton>
          ) : null}
          {buttonAuth.value.restore && row.deletedAt ? (
            <NPopconfirm onPositiveClick={() => handleRestore(row.id)}>
              {{
                default: () => '确认恢复该作品？',
                trigger: () => (
                  <NButton type="success" ghost size="small">
                    恢复
                  </NButton>
                )
              }}
            </NPopconfirm>
          ) : null}
          {buttonAuth.value.delete && !row.deletedAt ? (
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
          ) : null}
        </div>
      )
    }
  ]
});

const detailRows = computed(() => {
  if (!currentRow.value) return [];
  return [
    ['作品ID', String(currentRow.value.id)],
    ['用户ID', String(currentRow.value.userId)],
    ['类型', currentRow.value.assetType],
    ['来源', `${sourceLabel(currentRow.value.sourceType)} #${currentRow.value.sourceId}`],
    ['标题', currentRow.value.title],
    ['地址', currentRow.value.url],
    ['缩略图', currentRow.value.thumbUrl],
    ['元数据', currentRow.value.metadata],
    ['审核状态', auditStatusLabel(currentRow.value.auditStatus)],
    ['审核备注', currentRow.value.auditRemark || '-'],
    ['审核人ID', currentRow.value.auditedBy ? String(currentRow.value.auditedBy) : '-'],
    ['审核时间', currentRow.value.auditedAt || '-'],
    ['删除时间', currentRow.value.deletedAt || '-'],
    ['创建时间', currentRow.value.createdAt],
    ['更新时间', currentRow.value.updatedAt]
  ];
});

function sourceLabel(sourceType: string) {
  const map: Record<string, string> = { ai_task: 'AI任务', ai_task_suite: 'AI套图', upload: '用户上传' };
  return map[sourceType] || sourceType;
}

function auditStatusLabel(status: Api.SystemManage.AssetAuditStatus) {
  const map: Record<Api.SystemManage.AssetAuditStatus, string> = {
    pending: '待审核',
    approved: '已通过',
    rejected: '已拒绝'
  };
  return map[status] || status;
}

function auditStatusType(status: Api.SystemManage.AssetAuditStatus): NaiveUI.ThemeColor {
  const map: Record<Api.SystemManage.AssetAuditStatus, NaiveUI.ThemeColor> = {
    pending: 'warning',
    approved: 'success',
    rejected: 'error'
  };
  return map[status] || 'default';
}

function applyDeletedFilter() {
  searchParams.value.includeDeleted = deletedFilter.value === 'all' ? true : null;
  searchParams.value.deletedOnly = deletedFilter.value === 'deleted' ? true : null;
}

function resetSearch() {
  deletedFilter.value = 'active';
  Object.assign(searchParams.value, {
    current: 1,
    size: searchParams.value.size || 10,
    userId: null,
    assetType: null,
    sourceType: null,
    title: null,
    auditStatus: null,
    includeDeleted: null,
    deletedOnly: null
  });
  getDataByPage();
}

function search() {
  applyDeletedFilter();
  getDataByPage();
}

function assetExportParams(): Api.SystemManage.AssetExportParams {
  applyDeletedFilter();
  return {
    userId: searchParams.value.userId,
    assetType: searchParams.value.assetType,
    sourceType: searchParams.value.sourceType,
    title: searchParams.value.title,
    auditStatus: searchParams.value.auditStatus,
    includeDeleted: searchParams.value.includeDeleted,
    deletedOnly: searchParams.value.deletedOnly
  };
}

async function exportAssets() {
  exportLoading.value = true;
  try {
    const { error, data: blob } = await fetchExportAssets(assetExportParams());
    if (error || !blob) return;
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = `assets-${new Date().toISOString().replace(/[-:T]/g, '').slice(0, 14)}.csv`;
    document.body.append(link);
    link.click();
    link.remove();
    URL.revokeObjectURL(url);
    window.$message?.success('作品资产导出已开始');
  } finally {
    exportLoading.value = false;
  }
}

function openCleanup() {
  cleanupModel.value = {
    retentionDays: 30,
    limit: 100,
    physicalDelete: false
  };
  cleanupResult.value = null;
  cleanupVisible.value = true;
}

async function cleanupDeletedAssets() {
  if (cleanupModel.value.retentionDays < 1) {
    window.$message?.warning('已删除作品至少保留1天');
    return;
  }
  if (cleanupModel.value.limit < 1 || cleanupModel.value.limit > 1000) {
    window.$message?.warning('单次清理上限需在1到1000之间');
    return;
  }
  cleanupLoading.value = true;
  try {
    const { error, data: result } = await fetchCleanupDeletedAssets(cleanupModel.value);
    if (!error && result) {
      cleanupResult.value = result;
      window.$message?.success(`已清理 ${result.deleted} 条作品记录`);
      await getDataByPage();
    }
  } finally {
    cleanupLoading.value = false;
  }
}

function openDetail(row: Api.SystemManage.Asset) {
  currentRow.value = row;
  detailVisible.value = true;
}

async function handleDelete(id: number) {
  await fetchDeleteAssets([id]);
  window.$message?.success($t('common.deleteSuccess'));
  getDataByPage();
}

async function handleRestore(id: number) {
  await fetchRestoreAssets([id]);
  window.$message?.success($t('common.updateSuccess'));
  getDataByPage();
}

async function handleAudit(row: Api.SystemManage.Asset, status: Exclude<Api.SystemManage.AssetAuditStatus, 'pending'>) {
  await fetchAuditAssets({ ids: [row.id], status, remark: '' });
  window.$message?.success('审核状态已更新');
  getDataByPage();
}

function openReject(row: Api.SystemManage.Asset) {
  auditRow.value = row;
  auditModel.value = {
    ids: [row.id],
    status: 'rejected',
    remark: row.auditRemark || ''
  };
  auditVisible.value = true;
}

async function submitReject() {
  const remark = auditModel.value.remark.trim();
  if (!remark) {
    window.$message?.warning('请输入拒绝原因');
    return;
  }
  auditLoading.value = true;
  try {
    await fetchAuditAssets({ ...auditModel.value, remark });
    window.$message?.success('审核状态已更新');
    auditVisible.value = false;
    getDataByPage();
  } finally {
    auditLoading.value = false;
  }
}
</script>

<template>
  <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
    <NCard :bordered="false" size="small" class="card-wrapper">
      <NCollapse>
        <NCollapseItem title="搜索" name="asset-search">
          <NForm :model="searchParams" label-placement="left" :label-width="82">
            <NGrid responsive="screen" item-responsive>
              <NFormItemGi span="24 s:12 m:6" label="用户ID" class="pr-24px">
                <NInputNumber v-model:value="searchParams.userId" class="w-full" :min="0" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="类型" class="pr-24px">
                <NSelect v-model:value="searchParams.assetType" :options="assetTypeOptions" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="来源" class="pr-24px">
                <NSelect v-model:value="searchParams.sourceType" :options="sourceTypeOptions" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="删除状态" class="pr-24px">
                <NSelect v-model:value="deletedFilter" :options="deletedOptions" />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="审核状态" class="pr-24px">
                <NSelect v-model:value="searchParams.auditStatus" :options="auditStatusOptions" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="标题" class="pr-24px">
                <NInput v-model:value="searchParams.title" placeholder="请输入标题关键词" />
              </NFormItemGi>
              <NFormItemGi span="24 m:12" class="pr-24px">
                <NSpace class="w-full" justify="end">
                  <NButton @click="resetSearch">{{ $t('common.reset') }}</NButton>
                  <NButton type="primary" ghost @click="search">{{ $t('common.search') }}</NButton>
                </NSpace>
              </NFormItemGi>
            </NGrid>
          </NForm>
        </NCollapseItem>
      </NCollapse>
    </NCard>

    <NCard title="用户作品资产" :bordered="false" size="small" class="card-wrapper sm:flex-1-hidden">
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
                @click="exportAssets"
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
        :scroll-x="1720"
        :loading="loading"
        remote
        :row-key="row => row.id"
        :pagination="mobilePagination"
        class="sm:h-full"
      />
    </NCard>

    <NDrawer v-model:show="detailVisible" :width="620">
      <NDrawerContent title="作品详情" closable>
        <NDescriptions :column="1" label-placement="left" bordered size="small">
          <NDescriptionsItem v-for="[label, value] in detailRows" :key="label" :label="label">
            <NText class="break-all">{{ value }}</NText>
          </NDescriptionsItem>
        </NDescriptions>
      </NDrawerContent>
    </NDrawer>

    <NDrawer v-model:show="cleanupVisible" :width="480">
      <NDrawerContent title="清理已删除作品" closable>
        <NForm :model="cleanupModel" label-placement="left" :label-width="112">
          <NFormItem label="保留天数">
            <NInputNumber v-model:value="cleanupModel.retentionDays" class="w-full" :min="1" :precision="0" />
          </NFormItem>
          <NFormItem label="单次上限">
            <NInputNumber v-model:value="cleanupModel.limit" class="w-full" :min="1" :max="1000" :precision="0" />
          </NFormItem>
          <NFormItem label="删除本地文件">
            <NSwitch v-model:value="cleanupModel.physicalDelete" />
          </NFormItem>
          <NAlert type="warning" :show-icon="false">
            仅清理已经删除且早于保留天数的作品记录。删除本地文件只处理本地 uploads
            路径，外部对象存储仍需使用存储桶生命周期策略。
          </NAlert>
        </NForm>

        <NDescriptions v-if="cleanupResult" class="mt-16px" :column="1" label-placement="left" bordered size="small">
          <NDescriptionsItem label="扫描记录">{{ cleanupResult.scanned }}</NDescriptionsItem>
          <NDescriptionsItem label="删除记录">{{ cleanupResult.deleted }}</NDescriptionsItem>
          <NDescriptionsItem label="删除本地文件">{{ cleanupResult.physicalDeleted }}</NDescriptionsItem>
          <NDescriptionsItem label="跳过文件">{{ cleanupResult.physicalSkipped }}</NDescriptionsItem>
          <NDescriptionsItem label="文件失败">{{ cleanupResult.physicalFailed }}</NDescriptionsItem>
          <NDescriptionsItem label="清理边界">{{ cleanupResult.cutoff }}</NDescriptionsItem>
        </NDescriptions>

        <NAlert v-if="cleanupResult?.errors?.length" class="mt-16px" type="error" :show-icon="false">
          <div v-for="item in cleanupResult.errors" :key="item" class="break-all">{{ item }}</div>
        </NAlert>

        <template #footer>
          <NSpace justify="end">
            <NButton @click="cleanupVisible = false">取消</NButton>
            <NPopconfirm @positive-click="cleanupDeletedAssets">
              <template #trigger>
                <NButton type="warning" :loading="cleanupLoading">确认清理</NButton>
              </template>
              确认清理过期已删除作品？
            </NPopconfirm>
          </NSpace>
        </template>
      </NDrawerContent>
    </NDrawer>

    <NDrawer v-model:show="auditVisible" :width="440">
      <NDrawerContent title="拒绝作品" closable>
        <NForm label-placement="left" :label-width="88">
          <NFormItem label="作品ID">
            <NInput :value="auditRow?.id ? String(auditRow.id) : '-'" readonly />
          </NFormItem>
          <NFormItem label="标题">
            <NInput :value="auditRow?.title || '-'" readonly />
          </NFormItem>
          <NFormItem label="拒绝原因">
            <NInput
              v-model:value="auditModel.remark"
              type="textarea"
              placeholder="请输入拒绝原因"
              :maxlength="120"
              show-count
              :autosize="{ minRows: 4, maxRows: 6 }"
            />
          </NFormItem>
        </NForm>
        <template #footer>
          <NSpace justify="end">
            <NButton @click="auditVisible = false">取消</NButton>
            <NButton type="warning" :loading="auditLoading" @click="submitReject">确认拒绝</NButton>
          </NSpace>
        </template>
      </NDrawerContent>
    </NDrawer>
  </div>
</template>
