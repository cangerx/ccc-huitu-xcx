<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import {
  fetchCheckSystemSetting,
  fetchGetSystemSetting,
  fetchTestContentSafetyGateway,
  fetchUpdateSystemSetting
} from '@/service/api';
import { useAuth } from '@/hooks/business/auth';
import { useRouterPush } from '@/hooks/common/router';

defineOptions({ name: 'ManageSystemSetting' });

const { buttonAuth } = useAuth();
const { routerPushByKey } = useRouterPush();
const loading = ref(false);
const saving = ref(false);
const checking = ref(false);
const testingContentSafety = ref(false);
const probe = ref<Api.SystemManage.SettingProbeResult | null>(null);
const savedSnapshot = ref('');

const languageOptions = [
  { label: '简体中文', value: 'zh-cn' },
  { label: 'English', value: 'en-us' }
];

const contentSafetyProviderOptions = [
  { label: '本地敏感词', value: 'local' },
  { label: 'HTTP 审核网关', value: 'http' }
];

const model = ref<Api.SystemManage.SystemSettingOperateParams>(createDefaultModel());

const statusType = computed(() => {
  if (model.value.productionCheckStatus === 'ok') return 'success';
  if (model.value.productionCheckStatus === 'fail') return 'error';
  return 'warning';
});

const settingWarnings = computed(() => {
  const items: string[] = [];
  if (model.value.storageDriver === 'local') {
    items.push('当前使用本地存储，生产环境建议切换对象存储');
  }
  if (model.value.storageDriver !== 'local' && !model.value.storageLifecycleEnabled) {
    items.push('对象存储未开启生命周期策略确认，生产检查会阻断发布');
  }
  if (
    model.value.storageDriver !== 'local' &&
    model.value.storageLifecycleEnabled &&
    model.value.storageLifecycleRetentionDays < 30
  ) {
    items.push('对象存储生命周期保留天数少于 30 天');
  }
  if (model.value.allowedOrigins.includes('*')) {
    items.push('CORS Origins 包含 *，生产环境建议改为明确域名');
  }
  if (
    model.value.contentSafetyEnabled &&
    model.value.contentSafetyProvider === 'http' &&
    !model.value.contentSafetyEndpoint.trim()
  ) {
    items.push('已选择 HTTP 内容审核，但未配置审核网关地址');
  }
  if (model.value.jwtExpireHour > 72) {
    items.push('JWT 有效期超过 72 小时，请确认安全策略');
  }
  return items;
});

const readinessItems = computed(() => [
  {
    label: '生产检查',
    ok: model.value.productionCheckStatus === 'ok',
    detail: `当前状态：${model.value.productionCheckStatus}`
  },
  {
    label: '对象存储',
    ok:
      model.value.storageDriver !== 'local' &&
      Boolean(model.value.storagePublicUrl.trim()) &&
      model.value.storageLifecycleEnabled &&
      model.value.storageLifecycleRetentionDays >= 30,
    detail: storageReadinessDetail()
  },
  {
    label: 'CORS',
    ok: Boolean(model.value.allowedOrigins.length) && !model.value.allowedOrigins.includes('*'),
    detail: model.value.allowedOrigins.length ? `${model.value.allowedOrigins.length} 个来源` : '未配置来源'
  },
  {
    label: '安全策略',
    ok: model.value.passwordMinLength >= 8 && model.value.loginFailureLimit > 0 && model.value.jwtExpireHour <= 72,
    detail: `密码 ${model.value.passwordMinLength} 位，JWT ${model.value.jwtExpireHour} 小时`
  }
]);

const probeIssueGroups = computed(() => {
  const items = probe.value?.items || [];
  return {
    fail: items.filter(item => item.includes('失败') || item.includes('不可用') || item.includes('不能为空')),
    warn: items.filter(item => !item.includes('失败') && !item.includes('不可用') && !item.includes('不能为空'))
  };
});

const launchSteps = [
  '先在部署配置里设置 JWT 密钥、AI_PROVIDER_SECRET 等部署级密钥',
  '到存储配置、小程序配置、支付配置页补齐业务配置',
  '在本页保存 CORS、审计、内容安全和安全策略',
  '最后点击生产检查，确认结果为 ok 后再发布前端生产包'
];

const businessConfigLinks = [
  {
    label: '小程序配置',
    route: 'manage_miniapp-config',
    detail: 'AppID、AppSecret、合法域名、订阅消息和功能开关'
  },
  {
    label: '支付配置',
    route: 'manage_payment-config',
    detail: '微信支付、支付宝、回调地址、证书和联调验签'
  },
  {
    label: '存储配置',
    route: 'manage_storage-config',
    detail: '本地开发、OSS/COS/S3/R2、Public URL、直传签名和生命周期'
  }
] as const;

function createDefaultModel(): Api.SystemManage.SystemSettingOperateParams {
  return {
    appTitle: 'AI XCX 管理后台',
    logoUrl: '',
    footerText: 'AI XCX Admin',
    defaultLanguage: 'zh-cn',
    passwordMinLength: 8,
    passwordRequireLetter: true,
    passwordRequireNumber: true,
    loginFailureLimit: 5,
    loginLockMinutes: 15,
    auditRetentionDays: 180,
    auditMaskSensitiveFields: true,
    contentSafetyEnabled: true,
    contentSafetyProvider: 'local',
    contentSafetyEndpoint: '',
    contentSafetySecret: '',
    hasContentSafetySecret: false,
    contentSafetySecretMasked: '',
    contentSafetyTimeoutMs: 3000,
    contentSafetyWords: [],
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
    allowedOrigins: [],
    trustedProxies: [],
    jwtExpireHour: 24,
    productionCheckStatus: 'warn'
  };
}

async function loadConfig() {
  loading.value = true;
  const { error, data } = await fetchGetSystemSetting();
  loading.value = false;
  if (!error) {
    model.value = { ...createDefaultModel(), ...data };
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
  const { error } = await fetchUpdateSystemSetting(normalizePayload());
  saving.value = false;
  if (!error) {
    window.$message?.success('系统设置已保存');
    await loadConfig();
  }
}

async function checkConfig() {
  if (hasUnsavedChanges()) {
    window.$message?.warning('当前表单有未保存修改，请先保存后再生产检查');
    return;
  }
  checking.value = true;
  const { error, data } = await fetchCheckSystemSetting();
  checking.value = false;
  if (!error) {
    probe.value = data;
    window.$message?.[data.ok ? 'success' : 'warning'](data.message);
  }
}

async function testContentSafetyGateway() {
  const message = validateContentSafetyGateway();
  if (message) {
    window.$message?.warning(message);
    return;
  }
  testingContentSafety.value = true;
  const { error, data } = await fetchTestContentSafetyGateway(normalizePayload());
  testingContentSafety.value = false;
  if (!error) {
    probe.value = data;
    window.$message?.[data.ok ? 'success' : 'warning'](data.message);
  }
}

function validateConfig() {
  if (!model.value.appTitle.trim()) return '后台名称不能为空';
  if (model.value.logoUrl.trim() && !isHTTPURL(model.value.logoUrl)) return 'Logo URL 必须是 HTTP/HTTPS 地址';
  if (model.value.passwordMinLength < 8) return '密码最短长度不能小于 8';
  if (model.value.loginFailureLimit < 1) return '失败锁定次数不能小于 1';
  if (model.value.loginLockMinutes < 1) return '锁定分钟不能小于 1';
  if (model.value.jwtExpireHour < 1) return 'JWT 小时不能小于 1';
  const contentSafetyMessage = validateContentSafetyGateway();
  if (contentSafetyMessage) return contentSafetyMessage;
  const invalidOrigin = model.value.allowedOrigins.find(item => item !== '*' && !isHTTPURL(item));
  if (invalidOrigin) return `CORS Origins 包含非法地址：${invalidOrigin}`;
  return '';
}

function validateContentSafetyGateway() {
  if (model.value.contentSafetyProvider === 'http') {
    if (!model.value.contentSafetyEndpoint.trim()) return 'HTTP 内容审核网关不能为空';
    if (!isHTTPURL(model.value.contentSafetyEndpoint)) return 'HTTP 内容审核网关必须是 HTTP/HTTPS 地址';
    if (model.value.contentSafetyTimeoutMs < 500) return '内容审核超时不能小于 500ms';
  }
  return '';
}

function normalizePayload() {
  return {
    ...model.value,
    appTitle: model.value.appTitle.trim(),
    logoUrl: model.value.logoUrl.trim(),
    footerText: model.value.footerText.trim(),
    defaultLanguage: model.value.defaultLanguage || 'zh-cn',
    storageDriver: model.value.storageDriver || 'local',
    storagePublicUrl: model.value.storagePublicUrl.trim(),
    storageEndpoint: model.value.storageEndpoint.trim(),
    storageBucket: model.value.storageBucket.trim(),
    storageRegion: model.value.storageRegion.trim(),
    storageAccessKey: model.value.storageAccessKey?.trim() || '',
    storageSecretKey: model.value.storageSecretKey?.trim() || '',
    storageForcePathStyle: model.value.storageForcePathStyle,
    storagePresignExpiresSeconds: model.value.storagePresignExpiresSeconds || 900,
    storageLifecycleEnabled: model.value.storageLifecycleEnabled,
    storageLifecycleRetentionDays: model.value.storageLifecycleRetentionDays || 30,
    contentSafetyProvider: model.value.contentSafetyProvider || 'local',
    contentSafetyEndpoint: model.value.contentSafetyEndpoint.trim(),
    contentSafetySecret: model.value.contentSafetySecret?.trim() || '',
    contentSafetyTimeoutMs: model.value.contentSafetyTimeoutMs || 3000,
    contentSafetyWords: normalizeTags(model.value.contentSafetyWords),
    allowedOrigins: normalizeTags(model.value.allowedOrigins),
    trustedProxies: normalizeTags(model.value.trustedProxies)
  };
}

function normalizeTags(items: string[]) {
  return items.map(item => item.trim()).filter(Boolean);
}

function serializeConfig(value: ReturnType<typeof normalizePayload>) {
  return JSON.stringify(value);
}

function hasUnsavedChanges() {
  return Boolean(savedSnapshot.value) && serializeConfig(normalizePayload()) !== savedSnapshot.value;
}

function storageReadinessDetail() {
  if (model.value.storageDriver === 'local') return '当前使用本地存储';
  if (!model.value.storagePublicUrl.trim()) return '缺少 Public URL';
  if (!model.value.storageLifecycleEnabled) return '缺少生命周期策略';
  if (model.value.storageLifecycleRetentionDays < 30) return `生命周期 ${model.value.storageLifecycleRetentionDays} 天`;
  return `${model.value.storageDriver}，生命周期 ${model.value.storageLifecycleRetentionDays} 天`;
}

function isHTTPURL(value: string) {
  try {
    const url = new URL(value.trim());
    return url.protocol === 'http:' || url.protocol === 'https:';
  } catch {
    return false;
  }
}

function goConfig(route: (typeof businessConfigLinks)[number]['route']) {
  routerPushByKey(route);
}

onMounted(loadConfig);
</script>

<template>
  <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
    <NCard title="系统设置" :bordered="false" size="small" class="card-wrapper">
      <template #header-extra>
        <NSpace>
          <NButton v-if="buttonAuth.test" :loading="checking" @click="checkConfig">生产检查</NButton>
          <NButton v-if="buttonAuth.edit" type="primary" :loading="saving" @click="saveConfig">保存</NButton>
        </NSpace>
      </template>

      <NSpin :show="loading">
        <NSpace vertical :size="16">
          <NAlert :type="statusType" :show-icon="false">当前生产检查状态：{{ model.productionCheckStatus }}</NAlert>
          <NAlert v-if="settingWarnings.length" type="warning" :show-icon="false">
            <div v-for="item in settingWarnings" :key="item">{{ item }}</div>
          </NAlert>
          <NAlert type="info" :show-icon="false">
            这里保存的是后台可管理配置；JWT 密钥、对象存储密钥、支付证书等部署级密钥仍以服务端生产配置为准。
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

          <div class="config-link-grid">
            <button v-for="item in businessConfigLinks" :key="item.route" class="config-link" @click="goConfig(item.route)">
              <span class="config-link-title">{{ item.label }}</span>
              <span class="config-link-detail">{{ item.detail }}</span>
            </button>
          </div>

          <NGrid v-if="probe?.items?.length" responsive="screen" item-responsive :x-gap="16">
            <NGi span="24 m:12">
              <NAlert type="error" :show-icon="false">
                <template #header>阻断项</template>
                <div v-if="probeIssueGroups.fail.length">
                  <div v-for="item in probeIssueGroups.fail" :key="item">{{ item }}</div>
                </div>
                <div v-else>当前生产检查没有明确失败项。</div>
              </NAlert>
            </NGi>
            <NGi span="24 m:12">
              <NAlert type="warning" :show-icon="false">
                <template #header>待完善项</template>
                <div v-if="probeIssueGroups.warn.length">
                  <div v-for="item in probeIssueGroups.warn" :key="item">{{ item }}</div>
                </div>
                <div v-else>当前没有额外警告。</div>
              </NAlert>
            </NGi>
          </NGrid>

          <NForm :model="model" label-placement="left" :label-width="136">
            <NDivider title-placement="left">基础信息</NDivider>
            <NGrid responsive="screen" item-responsive :x-gap="16">
              <NFormItemGi span="24 m:12" label="后台名称">
                <NInput v-model:value="model.appTitle" />
              </NFormItemGi>
              <NFormItemGi span="24 m:12" label="默认语言">
                <NSelect v-model:value="model.defaultLanguage" :options="languageOptions" />
              </NFormItemGi>
              <NFormItemGi span="24 m:12" label="Logo URL">
                <NInput v-model:value="model.logoUrl" placeholder="https://..." />
              </NFormItemGi>
              <NFormItemGi span="24 m:12" label="页脚文案">
                <NInput v-model:value="model.footerText" />
              </NFormItemGi>
            </NGrid>

            <NDivider title-placement="left">安全策略</NDivider>
            <NGrid responsive="screen" item-responsive :x-gap="16">
              <NFormItemGi span="24 m:8" label="密码最短长度">
                <NInputNumber v-model:value="model.passwordMinLength" class="w-full" :min="8" />
              </NFormItemGi>
              <NFormItemGi span="24 m:8" label="要求字母">
                <NSwitch v-model:value="model.passwordRequireLetter" />
              </NFormItemGi>
              <NFormItemGi span="24 m:8" label="要求数字">
                <NSwitch v-model:value="model.passwordRequireNumber" />
              </NFormItemGi>
              <NFormItemGi span="24 m:8" label="失败锁定次数">
                <NInputNumber v-model:value="model.loginFailureLimit" class="w-full" :min="1" />
              </NFormItemGi>
              <NFormItemGi span="24 m:8" label="锁定分钟">
                <NInputNumber v-model:value="model.loginLockMinutes" class="w-full" :min="1" />
              </NFormItemGi>
              <NFormItemGi span="24 m:8" label="JWT小时">
                <NInputNumber v-model:value="model.jwtExpireHour" class="w-full" :min="1" />
              </NFormItemGi>
            </NGrid>

            <NDivider title-placement="left">审计与内容安全</NDivider>
            <NGrid responsive="screen" item-responsive :x-gap="16">
              <NFormItemGi span="24 m:8" label="审计保留天数">
                <NInputNumber v-model:value="model.auditRetentionDays" class="w-full" :min="1" />
              </NFormItemGi>
              <NFormItemGi span="24 m:8" label="审计脱敏">
                <NSwitch v-model:value="model.auditMaskSensitiveFields" />
              </NFormItemGi>
              <NFormItemGi span="24 m:8" label="内容安全">
                <NSwitch v-model:value="model.contentSafetyEnabled" />
              </NFormItemGi>
              <NFormItemGi span="24 m:8" label="审核方式">
                <NSelect v-model:value="model.contentSafetyProvider" :options="contentSafetyProviderOptions" />
              </NFormItemGi>
              <NFormItemGi span="24 m:8" label="审核超时ms">
                <NInputNumber v-model:value="model.contentSafetyTimeoutMs" class="w-full" :min="500" />
              </NFormItemGi>
              <NFormItemGi v-if="model.contentSafetyProvider === 'http'" span="24 m:8" label="网关测试">
                <NButton class="w-full" :loading="testingContentSafety" @click="testContentSafetyGateway">
                  测试审核网关
                </NButton>
              </NFormItemGi>
              <NFormItemGi v-if="model.contentSafetyProvider === 'http'" span="24 m:12" label="审核网关">
                <NInput v-model:value="model.contentSafetyEndpoint" placeholder="填写审核网关 HTTPS 地址" />
              </NFormItemGi>
              <NFormItemGi v-if="model.contentSafetyProvider === 'http'" span="24 m:12" label="审核Token">
                <NInput
                  v-model:value="model.contentSafetySecret"
                  type="password"
                  show-password-on="click"
                  :placeholder="model.hasContentSafetySecret ? model.contentSafetySecretMasked : 'Bearer token，可留空'"
                />
              </NFormItemGi>
              <NFormItemGi span="24" label="敏感词">
                <NDynamicTags v-model:value="model.contentSafetyWords" />
              </NFormItemGi>
            </NGrid>

            <NDivider title-placement="left">网络策略</NDivider>
            <NGrid responsive="screen" item-responsive :x-gap="16">
              <NFormItemGi span="24 m:12" label="CORS Origins">
                <NDynamicTags v-model:value="model.allowedOrigins" />
              </NFormItemGi>
              <NFormItemGi span="24 m:12" label="Trusted Proxies">
                <NDynamicTags v-model:value="model.trustedProxies" />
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
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}

.readiness-item,
.launch-box,
.config-link {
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
}

.launch-title {
  font-weight: 600;
}

.launch-row {
  display: flex;
  align-items: flex-start;
  gap: 8px;
}

.launch-index {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  border-radius: 50%;
  background: #6366f1;
  color: #fff;
  font-size: 12px;
  line-height: 18px;
  flex: 0 0 auto;
}

.config-link-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}

.config-link {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  width: 100%;
  cursor: pointer;
  text-align: left;
  transition:
    border-color 0.2s,
    background 0.2s;
}

.config-link:hover {
  border-color: rgba(37, 99, 235, 0.45);
  background: #fff;
}

.config-link-title {
  color: #111827;
  font-weight: 600;
}

.config-link-detail {
  margin-top: 6px;
  color: #667085;
  font-size: 13px;
  line-height: 1.5;
}

@media (max-width: 900px) {
  .readiness-grid,
  .config-link-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 520px) {
  .readiness-grid,
  .config-link-grid {
    grid-template-columns: 1fr;
  }
}
</style>
