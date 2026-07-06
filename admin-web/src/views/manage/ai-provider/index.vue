<script setup lang="tsx">
import { computed, onMounted, ref, watch } from 'vue';
import { jsonClone } from '@sa/utils';
import { NButton, NPopconfirm, NTag } from 'naive-ui';
import {
  fetchAddAIProvider,
  fetchDeleteAIProvider,
  fetchGetCommerceSuiteReadiness,
  fetchGetAIProviderList,
  fetchHealthCheckAIProvider,
  fetchListAIProviderModels,
  fetchTestAIProvider,
  fetchUpdateAIProvider
} from '@/service/api';
import { useAppStore } from '@/store/modules/app';
import { useAuth } from '@/hooks/business/auth';
import { useRouterPush } from '@/hooks/common/router';
import { defaultTransform, useNaivePaginatedTable, useTableOperate } from '@/hooks/common/table';
import { useFormRules, useNaiveForm } from '@/hooks/common/form';
import { $t } from '@/locales';

defineOptions({ name: 'ManageAiProvider' });

const appStore = useAppStore();
const { hasButtonAuth } = useAuth();
const { routerPushByKey } = useRouterPush();
const aiProviderButtonAuth = computed(() => ({
  query: hasButtonAuth('query', 'manage_ai-provider'),
  add: hasButtonAuth('add', 'manage_ai-provider'),
  edit: hasButtonAuth('edit', 'manage_ai-provider'),
  delete: hasButtonAuth('delete', 'manage_ai-provider'),
  test: hasButtonAuth('test', 'manage_ai-provider'),
  healthCheck: hasButtonAuth('healthCheck', 'manage_ai-provider')
}));
const missingOperateAuthText = computed(() => {
  const missing = [
    !aiProviderButtonAuth.value.add && '新增',
    !aiProviderButtonAuth.value.edit && '编辑'
  ].filter(Boolean);

  return missing.length ? `当前角色缺少 AI渠道 ${missing.join('、')}权限，请在角色管理补齐按钮授权。` : '';
});

const readinessLoading = ref(false);
const commerceReadiness = ref<Api.SystemManage.CommerceSuiteReadinessReport | null>(null);
const readinessStatusTypeMap: Record<Api.SystemManage.ProductionCheckStatus, NaiveUI.ThemeColor> = {
  ok: 'success',
  warn: 'warning',
  fail: 'error'
};
const readinessStatusTextMap: Record<Api.SystemManage.ProductionCheckStatus, string> = {
  ok: '可联调',
  warn: '需确认',
  fail: '未就绪'
};
const readinessSummary = computed(() => {
  const report = commerceReadiness.value;
  if (!report) {
    return '读取中';
  }
  if (report.ready) {
    return '电商套图真实联调条件已满足';
  }
  return report.status === 'fail' ? '还有阻断项未完成' : '可以开发联调，但上线前仍需处理警告项';
});

const taskTypeOptions: CommonType.Option<Api.SystemManage.AITaskType>[] = [
  { label: '文案生成', value: 'text_gen' },
  { label: '图片生成', value: 'image_gen' },
  { label: '视频生成', value: 'video_gen' },
  { label: '智能配音', value: 'tts' },
  { label: '画质修复', value: 'quality_repair' }
];

const healthOptions: CommonType.Option<Api.SystemManage.AIProviderHealthStatus>[] = [
  { label: '健康', value: 'healthy' },
  { label: '降级', value: 'degraded' },
  { label: '不可用', value: 'down' }
];

const channelOptions = [
  { label: '开发Mock', value: 'mock' },
  { label: '官方直连', value: 'official' },
  { label: '国产大厂', value: 'domestic' },
  { label: '海外直连', value: 'overseas' },
  { label: '中转聚合', value: 'relay' }
];

const imageProfileOptions = [
  { label: 'OpenAI gpt-image-2', value: 'openai_gpt_image_2' },
  { label: 'xAI Grok Imagine', value: 'xai_grok_imagine_image_quality' },
  { label: 'StepFun step-image-edit-2', value: 'stepfun_step_image_edit_2' },
  { label: '通用 OpenAI 兼容图片', value: 'generic_openai_image' }
];

type ImageProviderGuide = {
  title: string;
  secretRef: string;
  endpoints: string[];
  tests: string[];
  checklist: string[];
};

type CommerceAcceptanceCase = {
  key: string;
  title: string;
  model: string;
  secretRef: string;
  sample: string;
  steps: string[];
  checks: string[];
};

const imageProfilePresets: Record<
  string,
  Partial<Api.SystemManage.AIProviderOperateParams> & { config: object; guide: ImageProviderGuide }
> = {
  openai_gpt_image_2: {
    channelType: 'official',
    baseURL: 'https://api.openai.com/v1',
    modelName: 'gpt-image-2',
    config: {
      modelProfile: 'openai_gpt_image_2',
      imageSize: '1024x1024',
      imageQuality: 'medium',
      imageFormat: 'webp',
      outputCompression: 85,
      background: 'auto',
      moderation: 'auto'
    },
    guide: {
      title: 'OpenAI gpt-image-2',
      secretRef: 'env:OPENAI_API_KEY',
      endpoints: ['/images/generations', '/images/edits'],
      tests: ['先点“单图”验证文生图', '再点“参考图”验证 image[] multipart 编辑', '最后点“探活”更新健康状态'],
      checklist: ['resultUrl 应为 data:image 或可访问 URL', '日志里 errorCode 要能反映 OpenAI 错误', '7 张套图应产生 7 条 suite_item']
    }
  },
  xai_grok_imagine_image_quality: {
    channelType: 'official',
    baseURL: 'https://api.x.ai/v1',
    modelName: 'grok-imagine-image-quality',
    config: {
      modelProfile: 'xai_grok_imagine_image_quality',
      aspectRatio: '1:1',
      resolution: '1k',
      imageFormat: 'url',
      imageCount: 1
    },
    guide: {
      title: 'xAI Grok Imagine',
      secretRef: 'env:XAI_API_KEY',
      endpoints: ['/images/generations'],
      tests: ['先点“单图”验证 JSON 文生图', '如账号支持参考图，再点“参考图”验证 image 字段', '最后点“探活”更新健康状态'],
      checklist: ['确认 aspect_ratio 映射正确', '确认 resolution 为 1k 或 2k', '确认返回 URL 可被后端保存为资产']
    }
  },
  stepfun_step_image_edit_2: {
    channelType: 'domestic',
    baseURL: 'https://api.stepfun.com/v1',
    modelName: 'step-image-edit-2',
    config: {
      modelProfile: 'stepfun_step_image_edit_2',
      imageSize: '1024x1024',
      imageFormat: 'b64_json'
    },
    guide: {
      title: 'StepFun step-image-edit-2',
      secretRef: 'env:STEPFUN_API_KEY',
      endpoints: ['/images/generations', '/images/edits'],
      tests: ['先点“单图”验证 generations JSON', '再点“参考图”验证 edits multipart image 字段', '最后点“探活”更新健康状态'],
      checklist: ['response_format 固定 b64_json', 'ratio 会映射到 StepFun 支持尺寸', '商品图必须能被后端下载后转发']
    }
  },
  generic_openai_image: {
    channelType: 'relay',
    config: {
      requestMode: 'openai_image',
      submitPath: '/images/generations',
      imageSize: '1024x1024',
      imageQuality: 'medium',
      imageFormat: 'url',
      imageCount: 1
    },
    guide: {
      title: '通用 OpenAI 兼容图片',
      secretRef: 'env:AI_PROVIDER_API_KEY',
      endpoints: ['/images/generations'],
      tests: ['先点“单图”验证兼容接口', '按厂商能力决定是否点“参考图”', '最后点“探活”更新健康状态'],
      checklist: ['按厂商文档调整 submitPath/resultPath', '确认 response_format 与返回解析一致', '失败时补 errorCodePath/errorPath']
    }
  }
};

const commerceAcceptanceCases: CommerceAcceptanceCase[] = [
  {
    key: 'openai-gpt-image-2',
    title: 'OpenAI 验收',
    model: 'gpt-image-2',
    secretRef: 'env:OPENAI_API_KEY',
    sample: '空气炸锅 Amazon 样例',
    steps: ['选择 OpenAI Profile 并保存', '依次执行“单图”“参考图”“探活”', '小程序套用空气炸锅样例提交 7 张套图'],
    checks: ['父任务 resultUrl 为 commerce_suite', '调用日志有 7 条 suite_item 和 1 条 task_summary', '成本报表能按单张成本汇总']
  },
  {
    key: 'xai-grok-imagine',
    title: 'xAI 验收',
    model: 'grok-imagine-image-quality',
    secretRef: 'env:XAI_API_KEY',
    sample: '保温杯小红书样例',
    steps: ['选择 xAI Profile 并保存', '先跑“单图”和“探活”', '素材 URL 为公网 HTTPS 后再验证参考图和 7 张套图'],
    checks: ['aspect_ratio 与 resolution 映射正确', '返回 URL 可沉淀为资产', '失败时 errorCode/errorMessage 可读']
  },
  {
    key: 'stepfun-image-edit',
    title: 'StepFun 验收',
    model: 'step-image-edit-2',
    secretRef: 'env:STEPFUN_API_KEY',
    sample: '剃须刀京东样例',
    steps: ['选择 StepFun Profile 并保存', '执行“单图”验证 generations', '执行“参考图”验证 edits multipart，再提交 7 张套图'],
    checks: ['参考图由后端下载后 multipart 转发', 'ratio 映射到支持尺寸', 'base64 结果可落盘并写入 outputAssets']
  }
];

const searchParams = ref<Api.SystemManage.AIProviderSearchParams>({
  current: 1,
  size: 10,
  name: null,
  capability: null,
  channelType: null,
  healthStatus: null
});

const { columns, columnChecks, data, getData, getDataByPage, loading, mobilePagination } = useNaivePaginatedTable({
  api: () => fetchGetAIProviderList(searchParams.value),
  transform: response => defaultTransform(response),
  onPaginationParamsChange: params => {
    searchParams.value.current = params.page;
    searchParams.value.size = params.pageSize;
  },
  columns: () => [
    { type: 'selection', align: 'center', width: 48 },
    { key: 'index', title: $t('common.index'), align: 'center', width: 64, render: (_, index) => index + 1 },
    { key: 'name', title: '渠道名称', minWidth: 150 },
    { key: 'capability', title: '能力', align: 'center', width: 110 },
    { key: 'channelType', title: '渠道类型', align: 'center', width: 110 },
    { key: 'modelName', title: '模型', minWidth: 130, ellipsis: { tooltip: true } },
    { key: 'apiKeyMasked', title: '密钥', align: 'center', width: 120 },
    { key: 'costPerCall', title: '单次成本', align: 'center', width: 110 },
    { key: 'timeoutMs', title: '超时(ms)', align: 'center', width: 100 },
    { key: 'rateLimitQps', title: 'QPS', align: 'center', width: 80 },
    { key: 'priority', title: '优先级', align: 'center', width: 90 },
    {
      key: 'enabled',
      title: '启用',
      align: 'center',
      width: 90,
      render: row => <NTag type={row.enabled ? 'success' : 'warning'}>{row.enabled ? '启用' : '禁用'}</NTag>
    },
    {
      key: 'healthStatus',
      title: '健康状态',
      align: 'center',
      width: 110,
      render: row => {
        const tagMap: Record<Api.SystemManage.AIProviderHealthStatus, NaiveUI.ThemeColor> = {
          healthy: 'success',
          degraded: 'warning',
          down: 'error'
        };
        return <NTag type={tagMap[row.healthStatus]}>{row.healthStatus}</NTag>;
      }
    },
    { key: 'recentFailRate', title: '近期失败率', align: 'center', width: 110 },
    { key: 'lastTestAt', title: '最近测试', width: 180 },
    { key: 'lastHealthCheck', title: '最近探活', width: 180 },
    {
      key: 'operate',
      title: $t('common.operate'),
      align: 'center',
      width: 390,
      render: row => (
        <div class="flex-center gap-8px">
          {aiProviderButtonAuth.value.edit && (
            <NButton type="primary" ghost size="small" onClick={() => handleEditRow(row.id)}>
              {$t('common.edit')}
            </NButton>
          )}
          {aiProviderButtonAuth.value.test && (
            <NButton ghost size="small" onClick={() => handleTest(row.id)}>
              测试
            </NButton>
          )}
          {aiProviderButtonAuth.value.test && row.capability === 'image_gen' && (
            <NButton ghost size="small" onClick={() => handleTest(row.id, 'image_single')}>
              单图
            </NButton>
          )}
          {aiProviderButtonAuth.value.test && row.capability === 'image_gen' && (
            <NButton ghost size="small" onClick={() => handleTest(row.id, 'image_reference')}>
              参考图
            </NButton>
          )}
          {aiProviderButtonAuth.value.healthCheck && (
            <NButton ghost size="small" onClick={() => handleHealthCheck(row.id)}>
              探活
            </NButton>
          )}
          {aiProviderButtonAuth.value.delete && (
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

async function loadCommerceReadiness() {
  readinessLoading.value = true;
  const { error, data: result } = await fetchGetCommerceSuiteReadiness();
  readinessLoading.value = false;
  if (!error) {
    commerceReadiness.value = result;
  }
}

async function refreshPageData() {
  await Promise.all([getData(), loadCommerceReadiness()]);
}

async function refreshPageDataByPage() {
  await Promise.all([getDataByPage(), loadCommerceReadiness()]);
}

function handleEditRow(id: number) {
  handleEdit(id);
}

function resetSearch() {
  Object.assign(searchParams.value, {
    current: 1,
    size: searchParams.value.size || 10,
    name: null,
    capability: null,
    channelType: null,
    healthStatus: null
  });
  refreshPageDataByPage();
}

async function handleBatchDelete() {
  await fetchDeleteAIProvider(checkedRowKeys.value.map(Number));
  onBatchDeleted();
  loadCommerceReadiness();
}

async function handleDelete(id: number) {
  await fetchDeleteAIProvider([id]);
  onDeleted();
  loadCommerceReadiness();
}

async function handleTest(id: number, probeMode?: Api.SystemManage.AIProviderProbeMode) {
  const { error, data: result } = await fetchTestAIProvider(id, probeMode ? { probeMode } : undefined);
  if (!error) {
    window.$message?.[result.success ? 'success' : 'warning'](probeMessage(probeLabel(result.probeMode), result));
    refreshPageDataByPage();
  }
}

async function handleHealthCheck(id: number) {
  const { error, data: result } = await fetchHealthCheckAIProvider(id);
  if (!error) {
    window.$message?.[result.success ? 'success' : 'warning'](probeMessage('探活', result));
    refreshPageDataByPage();
  }
}

function probeMessage(label: string, result: Api.SystemManage.AIProviderProbeResult) {
  if (result.success) {
    const output = result.outputPreview || result.resultUrl || '';
    return `${label}成功，耗时 ${result.latencyMs}ms${result.providerTaskId ? `，任务 ${result.providerTaskId}` : ''}${output ? `，结果 ${output}` : ''}`;
  }
  return `${label}失败${result.errorCode ? `(${result.errorCode})` : ''}：${result.errorMessage || '未知错误'}`;
}

function probeLabel(mode?: string) {
  const map: Record<string, string> = {
    auto: '测试',
    text: '文本测试',
    image_single: '图片单图测试',
    image_reference: '参考图测试'
  };
  return map[mode || 'auto'] || '测试';
}

function openCommerceTasks() {
  routerPushByKey('manage_ai-task', { query: { toolCode: 'commerce_set' } });
}

function openCommerceCostLogs() {
  routerPushByKey('manage_provider-call-log', { query: { callType: 'suite_item' } });
}

type ProviderModel = Api.SystemManage.AIProviderOperateParams & Pick<Api.SystemManage.AIProvider, 'recentFailRate'>;
const visible = drawerVisible;
const { formRef, validate, restoreValidation } = useNaiveForm();
const { defaultRequiredRule } = useFormRules();
const formTitle = computed(() => (operateType.value === 'add' ? '新增AI渠道' : '编辑AI渠道'));
const configJsonPlaceholder = '例如：{"region":"cn"}';
const model = ref<ProviderModel>(createDefaultModel());
const fetchingModels = ref(false);
const providerModels = ref<Api.SystemManage.AIProviderModelInfo[]>([]);
const selectedImageProfile = ref<string | null>(null);
const modelOptions = computed<CommonType.Option<string>[]>(() =>
  providerModels.value.map(item => ({
    label: item.name && item.name !== item.id ? `${item.name} (${item.id})` : item.id,
    value: item.id
  }))
);
const recentFailRateText = computed(() => `${Math.round((model.value.recentFailRate || 0) * 100)}%`);
const selectedImageGuide = computed(() => {
  if (!selectedImageProfile.value) {
    return null;
  }
  return imageProfilePresets[selectedImageProfile.value]?.guide || null;
});

function createDefaultModel(): ProviderModel {
  return {
    name: '',
    capability: 'image_gen',
    channelType: 'relay',
    baseURL: '',
    apiKey: '',
    modelName: '',
    timeoutMs: 15000,
    rateLimitQps: 0,
    configJson: '',
    secretRef: '',
    costPerCall: 0,
    priority: 0,
    enabled: true,
    healthStatus: 'healthy',
    recentFailRate: 0
  };
}

function initModel() {
  model.value = createDefaultModel();
  if (operateType.value === 'edit' && editingData.value) {
    Object.assign(model.value, jsonClone(editingData.value), { apiKey: '' });
  }
  selectedImageProfile.value = readModelProfile(model.value.configJson);
}

function closeDrawer() {
  visible.value = false;
}

async function handleSubmit() {
  await validate();
  const { recentFailRate: _recentFailRate, ...payload } = model.value;
  if (operateType.value === 'add') {
    await fetchAddAIProvider(payload);
  } else {
    await fetchUpdateAIProvider(payload);
  }
  window.$message?.success($t('common.updateSuccess'));
  closeDrawer();
  refreshPageDataByPage();
}

async function handleFetchModels() {
  fetchingModels.value = true;
  const { recentFailRate: _recentFailRate, ...payload } = model.value;
  const { error, data: result } = await fetchListAIProviderModels(payload);
  fetchingModels.value = false;
  if (error) {
    return;
  }
  providerModels.value = result;
  if (!model.value.modelName && result[0]?.id) {
    model.value.modelName = result[0].id;
  }
  window.$message?.success(`已获取 ${result.length} 个模型`);
}

function applyImageProfile(profile: string | null) {
  if (!profile) {
    return;
  }
  const preset = imageProfilePresets[profile];
  if (!preset) {
    return;
  }
  if (preset.channelType) {
    model.value.channelType = preset.channelType;
  }
  if (preset.baseURL) {
    model.value.baseURL = preset.baseURL;
  }
  if (preset.modelName) {
    model.value.modelName = preset.modelName;
  }
  if (!model.value.secretRef && preset.guide.secretRef) {
    model.value.secretRef = preset.guide.secretRef;
  }
  model.value.capability = 'image_gen';
  model.value.configJson = formatConfigJson({ ...parseConfigJson(model.value.configJson), ...preset.config });
}

function parseConfigJson(raw: string) {
  try {
    const parsed = JSON.parse(raw || '{}');
    return parsed && typeof parsed === 'object' && !Array.isArray(parsed) ? parsed : {};
  } catch {
    return {};
  }
}

function readModelProfile(raw: string) {
  const profile = String(parseConfigJson(raw).modelProfile || '');
  return profile && imageProfileOptions.some(item => item.value === profile) ? profile : null;
}

function formatConfigJson(value: object) {
  return JSON.stringify(value, null, 2);
}

watch(visible, () => {
  if (visible.value) {
    initModel();
    providerModels.value = [];
    restoreValidation();
  }
});

onMounted(() => {
  loadCommerceReadiness();
});
</script>

<template>
  <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
    <NCard :bordered="false" size="small" class="card-wrapper">
      <NCollapse>
        <NCollapseItem title="搜索" name="provider-search">
          <NForm :model="searchParams" label-placement="left" :label-width="82">
            <NGrid responsive="screen" item-responsive>
              <NFormItemGi span="24 s:12 m:6" label="渠道名称" class="pr-24px">
                <NInput v-model:value="searchParams.name" placeholder="请输入渠道名称" />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="能力" class="pr-24px">
                <NSelect v-model:value="searchParams.capability" :options="taskTypeOptions" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="渠道类型" class="pr-24px">
                <NSelect v-model:value="searchParams.channelType" :options="channelOptions" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="健康状态" class="pr-24px">
                <NSelect v-model:value="searchParams.healthStatus" :options="healthOptions" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 m:12" class="pr-24px">
                <NSpace class="w-full" justify="end">
                  <NButton @click="resetSearch">重置</NButton>
                  <NButton type="primary" ghost @click="getDataByPage()">搜索</NButton>
                </NSpace>
              </NFormItemGi>
            </NGrid>
          </NForm>
        </NCollapseItem>
      </NCollapse>
    </NCard>

    <NCard title="AI渠道列表" :bordered="false" size="small" class="card-wrapper sm:flex-1-hidden">
      <template #header-extra>
        <TableHeaderOperation
          v-model:columns="columnChecks"
          :show-add="false"
          :show-delete="false"
          :loading="loading"
          @refresh="refreshPageData"
        >
          <template #prefix>
            <NButton v-if="aiProviderButtonAuth.add" size="small" type="primary" @click="handleAdd">新增渠道</NButton>
            <NPopconfirm v-if="aiProviderButtonAuth.delete" @positive-click="handleBatchDelete">
              <template #trigger>
                <NButton size="small" ghost type="error" :disabled="checkedRowKeys.length === 0">批量删除</NButton>
              </template>
              {{ $t('common.confirmDelete') }}
            </NPopconfirm>
          </template>
        </TableHeaderOperation>
      </template>
      <NAlert v-if="missingOperateAuthText" class="mb-12px" type="warning" :show-icon="false">
        {{ missingOperateAuthText }}
      </NAlert>
      <NSpin :show="readinessLoading" size="small">
        <div class="mb-12px rounded-8px border border-#e5e7eb p-12px dark:border-#2c2c32">
          <div class="flex flex-wrap items-center justify-between gap-12px">
            <div class="flex flex-wrap items-center gap-8px">
              <NText strong>电商套图联调</NText>
              <NTag
                v-if="commerceReadiness"
                size="small"
                :type="readinessStatusTypeMap[commerceReadiness.status]"
              >
                {{ readinessStatusTextMap[commerceReadiness.status] }}
              </NTag>
              <NText depth="3" class="text-12px">{{ readinessSummary }}</NText>
            </div>
            <NSpace size="small">
              <NTag size="small">帮写 {{ commerceReadiness?.enabledTextCount || 0 }}</NTag>
              <NTag size="small">图片 {{ commerceReadiness?.enabledImageCount || 0 }}</NTag>
              <NTag
                size="small"
                :type="commerceReadiness?.enabledMockCount ? 'warning' : 'success'"
              >
                Mock {{ commerceReadiness?.enabledMockCount || 0 }}
              </NTag>
              <NButton size="small" quaternary :loading="readinessLoading" @click="loadCommerceReadiness">刷新</NButton>
            </NSpace>
          </div>
          <NSpace v-if="commerceReadiness?.enabledImageModels.length" class="mt-8px" size="small">
            <NTag
              v-for="item in commerceReadiness.enabledImageModels"
              :key="item"
              size="small"
              type="info"
            >
              {{ item }}
            </NTag>
          </NSpace>
          <NGrid v-if="commerceReadiness" class="mt-10px" responsive="screen" item-responsive :x-gap="10" :y-gap="10">
            <NGi v-for="item in commerceReadiness.items" :key="item.key" span="24 m:12 xl:8">
              <div class="h-full rounded-6px bg-#f7f8fa p-10px dark:bg-#18181c">
                <div class="mb-6px flex items-center justify-between gap-8px">
                  <NText strong class="text-13px">{{ item.label }}</NText>
                  <NTag size="small" :type="readinessStatusTypeMap[item.status]">
                    {{ readinessStatusTextMap[item.status] }}
                  </NTag>
                </div>
                <NText depth="2" class="text-12px leading-18px">{{ item.message }}</NText>
                <NText v-if="item.action" depth="3" class="mt-4px block text-12px leading-18px">
                  {{ item.action }}
                </NText>
              </div>
            </NGi>
          </NGrid>
        </div>
      </NSpin>
      <div class="mb-12px rounded-8px border border-#e5e7eb p-12px dark:border-#2c2c32">
        <div class="mb-10px flex flex-wrap items-center justify-between gap-12px">
          <div>
            <NText strong>电商套图真实样例验收</NText>
            <NText depth="3" class="ml-8px text-12px">按同一组样例复测模型、日志、资产和成本</NText>
          </div>
          <NSpace size="small">
            <NButton size="small" ghost @click="openCommerceTasks">查看套图任务</NButton>
            <NButton size="small" ghost @click="openCommerceCostLogs">查看调用日志</NButton>
          </NSpace>
        </div>
        <NGrid responsive="screen" item-responsive :x-gap="10" :y-gap="10">
          <NGi v-for="item in commerceAcceptanceCases" :key="item.key" span="24 m:12 xl:8">
            <div class="h-full rounded-6px bg-#f7f8fa p-10px dark:bg-#18181c">
              <div class="mb-8px flex flex-wrap items-center gap-6px">
                <NTag size="small" type="info">{{ item.title }}</NTag>
                <NTag size="small">{{ item.model }}</NTag>
                <NTag size="small" type="success">{{ item.secretRef }}</NTag>
              </div>
              <NText depth="2" class="mb-8px block text-12px">小程序样例：{{ item.sample }}</NText>
              <div class="grid gap-8px text-12px text-#666 dark:text-#aaa">
                <div>
                  <p class="mb-4px font-semibold">执行顺序</p>
                  <div v-for="(step, index) in item.steps" :key="step" class="leading-18px">
                    {{ index + 1 }}. {{ step }}
                  </div>
                </div>
                <div>
                  <p class="mb-4px font-semibold">验收点</p>
                  <div v-for="(check, index) in item.checks" :key="check" class="leading-18px">
                    {{ index + 1 }}. {{ check }}
                  </div>
                </div>
              </div>
            </div>
          </NGi>
        </NGrid>
      </div>
      <NDataTable
        v-model:checked-row-keys="checkedRowKeys"
        :columns="columns"
        :data="data"
        size="small"
        :flex-height="!appStore.isMobile"
        :scroll-x="1880"
        :loading="loading"
        remote
        :row-key="row => row.id"
        :pagination="mobilePagination"
        class="sm:h-full"
      />
    </NCard>

    <NDrawer v-model:show="visible" display-directive="show" :width="680">
      <NDrawerContent :title="formTitle" :native-scrollbar="false" closable>
        <NForm
          ref="formRef"
          :model="model"
          :rules="{ name: defaultRequiredRule, capability: defaultRequiredRule, healthStatus: defaultRequiredRule }"
        >
          <NFormItem label="渠道名称" path="name">
            <NInput v-model:value="model.name" placeholder="请输入渠道名称" />
          </NFormItem>
          <NGrid :cols="2" :x-gap="12">
            <NGi>
              <NFormItem label="能力" path="capability">
                <NSelect v-model:value="model.capability" :options="taskTypeOptions" />
              </NFormItem>
            </NGi>
            <NGi>
              <NFormItem label="渠道类型" path="channelType">
                <NSelect v-model:value="model.channelType" :options="channelOptions" />
              </NFormItem>
            </NGi>
          </NGrid>
          <NFormItem v-if="model.capability === 'image_gen'" label="图片模型 Profile">
            <div class="w-full flex-col gap-8px">
              <NSelect
                v-model:value="selectedImageProfile"
                :options="imageProfileOptions"
                clearable
                placeholder="选择后自动填充对应模型参数"
                @update:value="applyImageProfile"
              />
              <NText depth="3" class="text-12px">
                业务 ratio / quality 会按 Profile 自动映射为厂商
                size、aspect_ratio、resolution；单图和参考图测试会分别验证生成与编辑链路，测试调用会附带一张内置参考图。
              </NText>
            </div>
          </NFormItem>
          <NFormItem v-if="selectedImageGuide" label="配置指引">
            <div class="w-full rounded-8px bg-#f6f7f9 p-12px dark:bg-#18181c">
              <div class="flex flex-wrap items-center gap-8px">
                <NTag size="small" type="info">{{ selectedImageGuide.title }}</NTag>
                <NTag size="small">{{ selectedImageGuide.secretRef }}</NTag>
                <NTag v-for="endpoint in selectedImageGuide.endpoints" :key="endpoint" size="small" type="success">
                  {{ endpoint }}
                </NTag>
              </div>
              <NGrid class="mt-10px" responsive="screen" item-responsive :x-gap="12" :y-gap="8">
                <NGi span="24 m:12">
                  <p class="mb-6px text-12px font-semibold text-#666 dark:text-#aaa">测试顺序</p>
                  <div class="grid gap-4px text-12px text-#666 dark:text-#aaa">
                    <div v-for="(item, index) in selectedImageGuide.tests" :key="item">
                      {{ index + 1 }}. {{ item }}
                    </div>
                  </div>
                </NGi>
                <NGi span="24 m:12">
                  <p class="mb-6px text-12px font-semibold text-#666 dark:text-#aaa">验收点</p>
                  <div class="grid gap-4px text-12px text-#666 dark:text-#aaa">
                    <div v-for="(item, index) in selectedImageGuide.checklist" :key="item">
                      {{ index + 1 }}. {{ item }}
                    </div>
                  </div>
                </NGi>
              </NGrid>
            </div>
          </NFormItem>
          <NFormItem label="Base URL" path="baseURL">
            <NInput v-model:value="model.baseURL" placeholder="请输入渠道接口地址" />
          </NFormItem>
          <NFormItem label="API Key" path="apiKey">
            <NInput
              v-model:value="model.apiKey"
              type="password"
              show-password-on="click"
              placeholder="留空则不覆盖已有密钥"
            />
          </NFormItem>
          <NGrid :cols="2" :x-gap="12">
            <NGi>
              <NFormItem label="模型名称" path="modelName">
                <div class="w-full flex-col gap-8px">
                  <NInputGroup>
                    <NSelect
                      v-model:value="model.modelName"
                      filterable
                      tag
                      clearable
                      :options="modelOptions"
                      placeholder="模型或部署名称"
                    />
                    <NButton :loading="fetchingModels" @click="handleFetchModels">一键获取模型</NButton>
                  </NInputGroup>
                  <NSpace v-if="providerModels.length" size="small">
                    <NButton
                      v-for="item in providerModels"
                      :key="item.id"
                      size="tiny"
                      :type="model.modelName === item.id ? 'primary' : 'default'"
                      ghost
                      @click="model.modelName = item.id"
                    >
                      {{ item.name && item.name !== item.id ? `${item.name} (${item.id})` : item.id }}
                    </NButton>
                  </NSpace>
                </div>
              </NFormItem>
            </NGi>
            <NGi>
              <NFormItem label="Secret Ref" path="secretRef">
                <NInput v-model:value="model.secretRef" placeholder="外部密钥引用" />
              </NFormItem>
            </NGi>
          </NGrid>
          <NGrid :cols="2" :x-gap="12">
            <NGi>
              <NFormItem label="单次成本" path="costPerCall">
                <NInputNumber v-model:value="model.costPerCall" class="w-full" :min="0" />
              </NFormItem>
            </NGi>
            <NGi>
              <NFormItem label="优先级" path="priority">
                <NInputNumber v-model:value="model.priority" class="w-full" />
              </NFormItem>
            </NGi>
          </NGrid>
          <NGrid :cols="2" :x-gap="12">
            <NGi>
              <NFormItem label="超时(ms)" path="timeoutMs">
                <NInputNumber v-model:value="model.timeoutMs" class="w-full" :min="1000" :step="1000" />
              </NFormItem>
            </NGi>
            <NGi>
              <NFormItem label="QPS限制" path="rateLimitQps">
                <NInputNumber v-model:value="model.rateLimitQps" class="w-full" :min="0" :step="0.1" />
              </NFormItem>
            </NGi>
          </NGrid>
          <NGrid :cols="2" :x-gap="12">
            <NGi>
              <NFormItem label="健康状态" path="healthStatus">
                <NSelect v-model:value="model.healthStatus" :options="healthOptions" />
              </NFormItem>
            </NGi>
            <NGi>
              <NFormItem label="近期失败率">
                <NTag
                  :type="model.recentFailRate >= 0.8 ? 'error' : model.recentFailRate >= 0.2 ? 'warning' : 'success'"
                >
                  {{ recentFailRateText }}
                </NTag>
              </NFormItem>
            </NGi>
          </NGrid>
          <NFormItem label="启用" path="enabled">
            <NSwitch v-model:value="model.enabled" />
          </NFormItem>
          <NFormItem label="扩展配置" path="configJson">
            <NInput v-model:value="model.configJson" type="textarea" :placeholder="configJsonPlaceholder" />
          </NFormItem>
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
