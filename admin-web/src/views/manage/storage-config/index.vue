<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { fetchCheckStorageConfig, fetchGetStorageConfig, fetchUpdateStorageConfig } from '@/service/api';
import { useAuth } from '@/hooks/business/auth';

defineOptions({ name: 'ManageStorageConfig' });

const { buttonAuth } = useAuth();
const loading = ref(false);
const saving = ref(false);
const checking = ref(false);
const probe = ref<Api.SystemManage.SettingProbeResult | null>(null);
const savedSnapshot = ref('');

const storageDriverOptions = [
  { label: '本地存储', value: 'local' },
  { label: 'S3 兼容存储', value: 's3' },
  { label: 'MinIO', value: 'minio' },
  { label: '腾讯云 COS', value: 'cos' },
  { label: '阿里云 OSS', value: 'oss' },
  { label: 'Cloudflare R2', value: 'r2' }
];

const model = ref<Api.SystemManage.StorageConfigOperateParams>(createDefaultModel());

const isLocalStorage = computed(() => model.value.storageDriver === 'local');
const isObjectStorage = computed(() => model.value.storageDriver !== 'local');
const publicURLPlaceholder = computed(() =>
  isObjectStorage.value ? '对象存储或 CDN 公网 HTTPS 地址' : '本地开发可留空；需要外部访问时填后端公网地址'
);
const publicURLValue = computed(() => model.value.storagePublicUrl.trim());
const publicURLAIReady = computed(() => isPublicHTTPSURL(publicURLValue.value));

const statusType = computed(() => {
  if (model.value.productionCheckStatus === 'ok') return 'success';
  if (model.value.productionCheckStatus === 'fail') return 'error';
  return 'warning';
});

const accessKeyLabel = computed(() => {
  if (!model.value.hasStorageAccessKey) return '未保存 Access Key';
  return `已保存 Access Key：${model.value.storageAccessKeyMasked || '****'}`;
});

const secretKeyLabel = computed(() => {
  if (!model.value.hasStorageSecretKey) return '未保存 Secret Key';
  return `已保存 Secret Key：${model.value.storageSecretKeyMasked || '****'}`;
});

const configWarnings = computed(() => {
  const items: string[] = [];
  if (model.value.storageDriver === 'local') {
    items.push('当前使用本地存储，开发联调可用；生产环境再切换 OSS/COS/S3/R2 等对象存储');
    if (!publicURLValue.value) {
      items.push('本地存储未配置 Public URL，真实图片 AI 上游无法直接访问用户上传参考图');
    } else if (!publicURLAIReady.value) {
      items.push('本地存储 Public URL 不是公网 HTTPS，xAI 等 URL 参考图链路不可用');
    }
  }
  if (isObjectStorage.value && !model.value.storagePublicUrl.trim()) {
    items.push('对象存储缺少 Public URL，小程序和后台预览无法稳定访问文件');
  }
  if (isObjectStorage.value && model.value.storagePublicUrl.trim() && !publicURLAIReady.value) {
    items.push('对象存储 Public URL 需要使用公网 HTTPS，才能稳定用于小程序下载和真实 AI 参考图');
  }
  if (isObjectStorage.value && !model.value.storageLifecycleEnabled) {
    items.push('对象存储未确认生命周期策略，生产检查会提示风险');
  }
  if (isObjectStorage.value && model.value.storageLifecycleRetentionDays < 30) {
    items.push('对象存储生命周期保留天数少于 30 天');
  }
  if (model.value.maxImageSizeMb > 50) {
    items.push('图片上传上限超过 50MB，生产环境可能影响小程序体验');
  }
  if (model.value.maxVideoSizeMb > 500) {
    items.push('视频上传上限超过 500MB，生产环境建议评估带宽和任务耗时');
  }
  return items;
});

const aiAssetReadinessDetail = computed(() => {
  if (isObjectStorage.value) {
    return publicURLAIReady.value ? '公网 HTTPS，可用于真实上游' : '需配置公网 HTTPS Public URL';
  }
  if (!publicURLValue.value) return '开发 mock/base64 可用；真实上游需公网地址';
  return publicURLAIReady.value ? '公网地址已填；确认后端可访问上传文件' : '仅本地可用，真实上游不可直接访问';
});

const readinessItems = computed(() => [
  {
    label: '存储模式',
    ok: true,
    detail: isObjectStorage.value ? `${model.value.storageDriver} 对象存储` : '本地 uploads（开发可用）'
  },
  {
    label: '访问地址',
    ok: isLocalStorage.value || (Boolean(publicURLValue.value) && isHTTPURL(publicURLValue.value)),
    detail: publicURLValue.value
      ? publicURLValue.value
      : isLocalStorage.value
        ? '后端 /uploads 静态路径'
        : '未配置 Public URL'
  },
  {
    label: '上传方式',
    ok:
      isLocalStorage.value ||
      (isObjectStorage.value &&
      Boolean(model.value.storageEndpoint.trim()) &&
      Boolean(model.value.storageBucket.trim()) &&
      Boolean(model.value.storageRegion.trim()) &&
      (model.value.hasStorageAccessKey || Boolean(model.value.storageAccessKey?.trim())) &&
        (model.value.hasStorageSecretKey || Boolean(model.value.storageSecretKey?.trim()))),
    detail: isObjectStorage.value ? `${model.value.storagePresignExpiresSeconds || 900} 秒` : '本地上传'
  },
  {
    label: '生命周期',
    ok: isLocalStorage.value || (model.value.storageLifecycleEnabled && model.value.storageLifecycleRetentionDays >= 30),
    detail: isObjectStorage.value
      ? model.value.storageLifecycleEnabled
        ? `${model.value.storageLifecycleRetentionDays} 天`
        : '未确认'
      : '本地开发不要求'
  },
  {
    label: '上传上限',
    ok: model.value.maxImageSizeMb > 0 && model.value.maxVideoSizeMb > 0,
    detail: `图片 ${model.value.maxImageSizeMb}MB，视频 ${model.value.maxVideoSizeMb}MB`
  },
  {
    label: 'AI参考图',
    ok: isObjectStorage.value ? publicURLAIReady.value : !publicURLValue.value || publicURLAIReady.value,
    detail: aiAssetReadinessDetail.value
  }
]);

const aiStorageSteps = computed(() =>
  isObjectStorage.value
    ? [
        '对象存储 Public URL 必须是公网 HTTPS，图片上传后 URL 要能被小程序和后端访问',
        'OpenAI gpt-image-2 和 StepFun step-image-edit-2 参考图可由后端下载后 multipart 转发',
        'xAI Grok Imagine 参考图如走 JSON image URL，必须确保该 URL 可被 xAI 公网访问',
        '保存后在 AI渠道页依次执行“单图”“参考图”“探活”，再提交 commerce_set 套图'
      ]
    : [
        '本地存储适合开发：mock 结果、base64 结果落本地、后台预览都可以先跑',
        '真实图片 AI 带商品参考图时，至少要保证后端能下载用户上传文件',
        'xAI 这类 URL 参考图链路不能使用 localhost/127.0.0.1，需公网 HTTPS 或改用对象存储',
        '如果暂不接对象存储，可用公网 tunnel 填 Public URL 做短期真实联调'
      ]
);

const launchSteps = computed(() =>
  isObjectStorage.value
    ? [
        '先在云厂商创建存储桶，配置 HTTPS 访问域名或 CDN 域名',
        '填写 Endpoint、Bucket、Region、Access Key、Secret Key 和 Public URL',
        '在存储桶侧配置 CORS，允许小程序域名发起 PUT 上传',
        '确认生命周期策略已在云厂商控制台生效，再打开生命周期开关',
        '保存后点击检查，并同步到小程序配置页的 upload/download 合法域名'
      ]
    : [
        '开发环境选择本地存储，文件写入后端 uploads 目录',
        'Public URL 可以留空，后台和接口会使用 /uploads 静态路径',
        'AI 图片生成返回 base64 时会自动转成本地文件 URL',
        '真机或真实 AI 联调需要外部访问时，Public URL 填后端公网 HTTPS 地址',
        '上线前再切换 OSS/COS/S3/R2，并补齐对象存储配置'
      ]
);

function createDefaultModel(): Api.SystemManage.StorageConfigOperateParams {
  return {
    storageDriver: 'local',
    storagePublicUrl: '',
    storageEndpoint: '',
    storageBucket: '',
    storageRegion: '',
    storageAccessKey: '',
    hasStorageAccessKey: false,
    storageAccessKeyMasked: '',
    storageSecretKey: '',
    hasStorageSecretKey: false,
    storageSecretKeyMasked: '',
    storageForcePathStyle: false,
    storagePresignExpiresSeconds: 900,
    storageLifecycleEnabled: false,
    storageLifecycleRetentionDays: 30,
    maxImageSizeMb: 10,
    maxVideoSizeMb: 100,
    productionCheckStatus: 'warn'
  };
}

async function loadConfig() {
  loading.value = true;
  const { error, data } = await fetchGetStorageConfig();
  loading.value = false;
  if (!error) {
    model.value = { ...createDefaultModel(), ...data, storageAccessKey: '', storageSecretKey: '' };
    savedSnapshot.value = serializeConfig(normalizePayload());
    probe.value = null;
  }
}

async function saveConfig() {
  const message = validateConfig();
  if (message) {
    window.$message?.warning(message);
    return;
  }

  saving.value = true;
  const { error } = await fetchUpdateStorageConfig(normalizePayload());
  saving.value = false;
  if (!error) {
    window.$message?.success('存储配置已保存');
    await loadConfig();
  }
}

async function checkConfig() {
  if (hasUnsavedChanges()) {
    window.$message?.warning('当前表单有未保存修改，请先保存后再检查');
    return;
  }
  checking.value = true;
  const { error, data } = await fetchCheckStorageConfig();
  checking.value = false;
  if (!error) {
    probe.value = data;
    window.$message?.[data.ok ? 'success' : 'warning'](data.message);
  }
}

function validateConfig() {
  if (!model.value.storageDriver.trim()) return '请选择存储驱动';
  if (model.value.storagePublicUrl.trim() && !isHTTPURL(model.value.storagePublicUrl)) {
    return 'Public URL 必须是 HTTP/HTTPS 地址';
  }
  if (isObjectStorage.value) {
    if (!model.value.storagePublicUrl.trim()) return '对象存储 Public URL 不能为空';
    if (!model.value.storageEndpoint.trim()) return '对象存储 Endpoint 不能为空';
    if (!isHTTPURL(model.value.storageEndpoint)) return '对象存储 Endpoint 必须是 HTTP/HTTPS 地址';
    if (!model.value.storageBucket.trim()) return '对象存储 Bucket 不能为空';
    if (!model.value.storageRegion.trim()) return '对象存储 Region 不能为空';
    if (!model.value.hasStorageAccessKey && !model.value.storageAccessKey?.trim()) {
      return '对象存储 Access Key 不能为空';
    }
    if (!model.value.hasStorageSecretKey && !model.value.storageSecretKey?.trim()) {
      return '对象存储 Secret Key 不能为空';
    }
    if (model.value.storagePresignExpiresSeconds < 1 || model.value.storagePresignExpiresSeconds > 3600) {
      return '对象存储签名有效期必须在 1 到 3600 秒之间';
    }
    if (!model.value.storageLifecycleEnabled) return '对象存储生产配置必须开启生命周期确认';
    if (model.value.storageLifecycleRetentionDays < 30) return '对象存储生命周期保留天数不能小于 30';
  }
  if (model.value.maxImageSizeMb < 1) return '图片上传上限不能小于 1MB';
  if (model.value.maxVideoSizeMb < 1) return '视频上传上限不能小于 1MB';
  return '';
}

function normalizePayload() {
  return {
    ...model.value,
    storageDriver: model.value.storageDriver || 'local',
    storagePublicUrl: model.value.storagePublicUrl.trim(),
    storageEndpoint: model.value.storageEndpoint.trim(),
    storageBucket: model.value.storageBucket.trim(),
    storageRegion: model.value.storageRegion.trim(),
    storageAccessKey: model.value.storageAccessKey?.trim() || '',
    storageSecretKey: model.value.storageSecretKey?.trim() || '',
    storagePresignExpiresSeconds: model.value.storagePresignExpiresSeconds || 900,
    storageLifecycleRetentionDays: model.value.storageLifecycleRetentionDays || 30,
    maxImageSizeMb: model.value.maxImageSizeMb || 10,
    maxVideoSizeMb: model.value.maxVideoSizeMb || 100
  };
}

function serializeConfig(value: ReturnType<typeof normalizePayload>) {
  return JSON.stringify(value);
}

function hasUnsavedChanges() {
  return Boolean(savedSnapshot.value) && serializeConfig(normalizePayload()) !== savedSnapshot.value;
}

function isHTTPURL(value: string) {
  try {
    const url = new URL(value.trim());
    return url.protocol === 'http:' || url.protocol === 'https:';
  } catch {
    return false;
  }
}

function isPublicHTTPSURL(value: string) {
  try {
    const url = new URL(value.trim());
    if (url.protocol !== 'https:') return false;
    const hostname = url.hostname.toLowerCase();
    if (!hostname || hostname === 'localhost') return false;
    if (hostname === 'example.com' || hostname.endsWith('.example.com')) return false;
    if (hostname === 'test' || hostname.endsWith('.test')) return false;
    if (/^(127\.|10\.|192\.168\.|0\.0\.0\.0)/.test(hostname)) return false;
    if (/^172\.(1[6-9]|2\d|3[0-1])\./.test(hostname)) return false;
    return true;
  } catch {
    return false;
  }
}

onMounted(loadConfig);
</script>

<template>
  <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
    <NCard title="存储配置" :bordered="false" size="small" class="card-wrapper">
      <template #header-extra>
        <NSpace>
          <NButton v-if="buttonAuth.test" :loading="checking" @click="checkConfig">检查</NButton>
          <NButton v-if="buttonAuth.edit" type="primary" :loading="saving" @click="saveConfig">保存</NButton>
        </NSpace>
      </template>

      <NSpin :show="loading">
        <NSpace vertical :size="16">
          <NAlert :type="statusType" :show-icon="false">当前生产检查状态：{{ model.productionCheckStatus }}</NAlert>
          <NAlert v-if="configWarnings.length" type="warning" :show-icon="false">
            <div v-for="item in configWarnings" :key="item">{{ item }}</div>
          </NAlert>
          <NAlert v-if="isLocalStorage" type="info" :show-icon="false">
            当前为本地开发模式：上传文件和 AI 生成图片会保存到后端 uploads 目录。
          </NAlert>
          <NAlert v-if="isObjectStorage" type="info" :show-icon="false">
            {{ accessKeyLabel }}，{{ secretKeyLabel }}。输入新值后会覆盖旧密钥，留空保持不变。
          </NAlert>
          <NAlert v-if="probe" :type="probe.ok ? 'success' : 'warning'" :title="probe.message">
            <div v-if="probe.items?.length" class="mt-6px">
              <div v-for="item in probe.items" :key="item">{{ item }}</div>
            </div>
          </NAlert>

          <div class="readiness-grid">
            <div v-for="item in readinessItems" :key="item.label" class="readiness-item">
              <div class="readiness-head">
                <span>{{ item.label }}</span>
                <NTag size="small" :type="item.ok ? 'success' : 'warning'">{{ item.ok ? '就绪' : '待处理' }}</NTag>
              </div>
              <div class="readiness-detail">{{ item.detail }}</div>
            </div>
          </div>

          <div class="launch-box">
            <div class="launch-title">上线前顺序</div>
            <div v-for="(item, index) in launchSteps" :key="item" class="launch-row">
              <span class="launch-index">{{ index + 1 }}</span>
              <span>{{ item }}</span>
            </div>
          </div>

          <div class="launch-box">
            <div class="launch-title">真实 AI 图片联调</div>
            <div v-for="(item, index) in aiStorageSteps" :key="item" class="launch-row">
              <span class="launch-index">{{ index + 1 }}</span>
              <span>{{ item }}</span>
            </div>
          </div>

          <NForm :model="model" label-placement="left" :label-width="132">
            <NDivider title-placement="left">基础配置</NDivider>
            <NGrid responsive="screen" item-responsive :x-gap="16">
              <NFormItemGi span="24 m:12" label="存储驱动">
                <NSelect v-model:value="model.storageDriver" :options="storageDriverOptions" />
              </NFormItemGi>
              <NFormItemGi span="24 m:12" :label="isObjectStorage ? 'Public URL' : '本地访问地址'">
                <NInput v-model:value="model.storagePublicUrl" :placeholder="publicURLPlaceholder" />
              </NFormItemGi>
              <NFormItemGi v-if="isObjectStorage" span="24 m:12" label="Endpoint">
                <NInput v-model:value="model.storageEndpoint" placeholder="https://oss-cn-hangzhou.aliyuncs.com" />
              </NFormItemGi>
              <NFormItemGi v-if="isObjectStorage" span="24 m:6" label="Bucket">
                <NInput v-model:value="model.storageBucket" placeholder="存储桶名称" />
              </NFormItemGi>
              <NFormItemGi v-if="isObjectStorage" span="24 m:6" label="Region">
                <NInput v-model:value="model.storageRegion" placeholder="区域，例如 cn-hangzhou" />
              </NFormItemGi>
            </NGrid>

            <NDivider v-if="isObjectStorage" title-placement="left">访问密钥</NDivider>
            <NGrid v-if="isObjectStorage" responsive="screen" item-responsive :x-gap="16">
              <NFormItemGi span="24 m:12" label="Access Key">
                <NInput
                  v-model:value="model.storageAccessKey"
                  type="password"
                  show-password-on="click"
                  :placeholder="model.hasStorageAccessKey ? model.storageAccessKeyMasked : 'Access Key'"
                />
              </NFormItemGi>
              <NFormItemGi span="24 m:12" label="Secret Key">
                <NInput
                  v-model:value="model.storageSecretKey"
                  type="password"
                  show-password-on="click"
                  :placeholder="model.hasStorageSecretKey ? model.storageSecretKeyMasked : 'Secret Key'"
                />
              </NFormItemGi>
            </NGrid>

            <NDivider title-placement="left">{{ isObjectStorage ? '上传与生命周期' : '上传限制' }}</NDivider>
            <NGrid responsive="screen" item-responsive :x-gap="16">
              <NFormItemGi v-if="isObjectStorage" span="24 m:8" label="Path Style">
                <NSwitch v-model:value="model.storageForcePathStyle" />
              </NFormItemGi>
              <NFormItemGi v-if="isObjectStorage" span="24 m:8" label="签名有效期秒">
                <NInputNumber v-model:value="model.storagePresignExpiresSeconds" class="w-full" :min="1" :max="3600" />
              </NFormItemGi>
              <NFormItemGi v-if="isObjectStorage" span="24 m:8" label="生命周期">
                <NSwitch v-model:value="model.storageLifecycleEnabled" />
              </NFormItemGi>
              <NFormItemGi v-if="isObjectStorage" span="24 m:8" label="生命周期天数">
                <NInputNumber v-model:value="model.storageLifecycleRetentionDays" class="w-full" :min="1" />
              </NFormItemGi>
              <NFormItemGi span="24 m:8" label="图片上限MB">
                <NInputNumber v-model:value="model.maxImageSizeMb" class="w-full" :min="1" />
              </NFormItemGi>
              <NFormItemGi span="24 m:8" label="视频上限MB">
                <NInputNumber v-model:value="model.maxVideoSizeMb" class="w-full" :min="1" />
              </NFormItemGi>
            </NGrid>
          </NForm>
        </NSpace>
      </NSpin>
    </NCard>
  </div>
</template>

<style scoped>
.readiness-grid {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 12px;
}

.readiness-item,
.launch-box {
  border: 1px solid rgba(100, 116, 139, 0.2);
  border-radius: 8px;
  padding: 12px;
  background: rgba(248, 250, 252, 0.72);
}

.readiness-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-weight: 600;
}

.readiness-detail,
.launch-row {
  margin-top: 8px;
  color: #667085;
  font-size: 13px;
  line-height: 1.5;
  word-break: break-all;
}

.launch-title {
  font-weight: 600;
}

.launch-row {
  display: flex;
  gap: 8px;
}

.launch-index {
  display: inline-flex;
  flex: 0 0 22px;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border-radius: 999px;
  background: #eef2ff;
  color: #3730a3;
  font-size: 12px;
  font-weight: 600;
}

@media (max-width: 1200px) {
  .readiness-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 640px) {
  .readiness-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
