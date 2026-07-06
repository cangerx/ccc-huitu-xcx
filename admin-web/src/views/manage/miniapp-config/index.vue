<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { fetchGetMiniappConfig, fetchTestMiniappConfig, fetchUpdateMiniappConfig } from '@/service/api';
import { useAuth } from '@/hooks/business/auth';

defineOptions({ name: 'ManageMiniappConfig' });

const { buttonAuth } = useAuth();
const loading = ref(false);
const saving = ref(false);
const testing = ref(false);
const probe = ref<Api.SystemManage.SettingProbeResult | null>(null);
const savedSnapshot = ref('');

const environmentOptions = [
  { label: '开发版', value: 'debug' },
  { label: '体验版', value: 'trial' },
  { label: '正式版', value: 'release' }
];

const model = ref<Api.SystemManage.MiniappConfigOperateParams>(createDefaultModel());

const secretLabel = computed(() => {
  if (!model.value.hasAppSecret) {
    return '未保存 AppSecret';
  }
  return `已保存 AppSecret：${model.value.appSecretMasked || '****'}`;
});

const configWarnings = computed(() => {
  const items: string[] = [];
  if (!model.value.appId.trim()) {
    items.push('未填写 AppID，正式微信登录不可用');
  }
  if (!model.value.hasAppSecret && !model.value.appSecret?.trim()) {
    items.push('未保存 AppSecret，正式微信登录不可用');
  }
  if (model.value.allowMockLogin) {
    items.push('Mock 登录已开启，只适合本地预览');
  }
  if (model.value.enableSubscribeMessage && !model.value.feedbackReplyTemplateId.trim()) {
    items.push('订阅消息已开启，但反馈回复模板 ID 未填写');
  }
  return items;
});

const enabledFeatureLabels = computed(() => {
  const items: string[] = [];
  if (model.value.enableInvite) items.push('邀请');
  if (model.value.enableMembership) items.push('会员');
  if (model.value.enableAiTools) items.push('AI工具');
  return items;
});

const readinessItems = computed(() => [
  {
    label: '微信登录',
    ok: Boolean(model.value.appId.trim() && (model.value.hasAppSecret || model.value.appSecret?.trim())),
    detail: model.value.appId.trim() ? 'AppID 已填写' : '等待填写 AppID'
  },
  {
    label: 'Mock 登录',
    ok: !model.value.allowMockLogin,
    detail: model.value.allowMockLogin ? '当前仅适合本地预览' : '生产登录开关已关闭'
  },
  {
    label: '合法域名',
    ok: domainCount(model.value.requestDomains) > 0,
    detail: `${domainCount(model.value.requestDomains)} 个 request 域名`
  },
  {
    label: '反馈触达',
    ok: !model.value.enableSubscribeMessage || Boolean(model.value.feedbackReplyTemplateId.trim()),
    detail: model.value.enableSubscribeMessage ? '订阅消息模板已配置' : '当前仅使用站内信'
  },
  {
    label: '端内入口',
    ok: model.value.enableMembership && model.value.enableAiTools,
    detail: enabledFeatureLabels.value.join('、') || '未开启核心入口'
  }
]);

const launchSteps = [
  '填写微信公众平台的小程序 AppID 和 AppSecret',
  '关闭 Mock 登录，并确认 code2session 使用微信 HTTPS 地址',
  '将 request/upload/download/socket 域名同步到微信公众平台合法域名',
  '如需反馈外部触达，先在微信公众平台申请订阅消息模板并填入模板 ID',
  '保存后点击测试，确认没有生产阻断项'
];

function createDefaultModel(): Api.SystemManage.MiniappConfigOperateParams {
  return {
    appId: '',
    appName: '',
    principalName: '',
    environment: 'debug',
    appSecret: '',
    hasAppSecret: false,
    appSecretMasked: '',
    code2SessionUrl: 'https://api.weixin.qq.com/sns/jscode2session',
    allowMockLogin: true,
    httpTimeoutSeconds: 5,
    code2SessionMaxRetries: 1,
    requestDomains: '',
    uploadDomains: '',
    downloadDomains: '',
    socketDomains: '',
    enableSubscribeMessage: false,
    feedbackReplyTemplateId: '',
    enableInvite: true,
    enableMembership: true,
    enableAiTools: true
  };
}

async function loadConfig() {
  loading.value = true;
  const { error, data } = await fetchGetMiniappConfig();
  loading.value = false;
  if (!error) {
    model.value = { ...createDefaultModel(), ...data, appSecret: '' };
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
  const { error } = await fetchUpdateMiniappConfig(normalizePayload());
  saving.value = false;
  if (!error) {
    window.$message?.success('小程序配置已保存');
    await loadConfig();
  }
}

async function testConfig() {
  if (hasUnsavedChanges()) {
    window.$message?.warning('当前表单有未保存修改，请先保存后再测试');
    return;
  }
  testing.value = true;
  const { error, data } = await fetchTestMiniappConfig();
  testing.value = false;
  if (!error) {
    probe.value = data;
    window.$message?.[data.ok ? 'success' : 'warning'](data.message);
  }
}

function validateConfig() {
  if (model.value.appId.trim() && !/^wx[a-zA-Z0-9_-]{6,}$/.test(model.value.appId.trim())) {
    return 'AppID 格式不正确，应以 wx 开头';
  }
  if (!isHTTPSURL(model.value.code2SessionUrl)) {
    return 'code2session 必须是 HTTPS 地址';
  }
  if (Number(model.value.httpTimeoutSeconds) <= 0) {
    return '超时秒数必须大于 0';
  }
  if (Number(model.value.code2SessionMaxRetries) < 0) {
    return '重试次数不能小于 0';
  }
  if (model.value.enableSubscribeMessage && !model.value.feedbackReplyTemplateId.trim()) {
    return '请填写反馈回复订阅消息模板 ID';
  }
  return '';
}

function normalizePayload() {
  return {
    ...model.value,
    appId: model.value.appId.trim(),
    appName: model.value.appName.trim(),
    principalName: model.value.principalName.trim(),
    environment: model.value.environment || 'debug',
    appSecret: model.value.appSecret?.trim() || '',
    code2SessionUrl: model.value.code2SessionUrl.trim(),
    requestDomains: normalizeLines(model.value.requestDomains),
    uploadDomains: normalizeLines(model.value.uploadDomains),
    downloadDomains: normalizeLines(model.value.downloadDomains),
    socketDomains: normalizeLines(model.value.socketDomains),
    feedbackReplyTemplateId: model.value.feedbackReplyTemplateId.trim()
  };
}

function normalizeLines(value: string) {
  return value
    .split(/\r?\n|,/)
    .map(item => item.trim())
    .filter(Boolean)
    .join('\n');
}

function serializeConfig(value: ReturnType<typeof normalizePayload>) {
  return JSON.stringify(value);
}

function hasUnsavedChanges() {
  return Boolean(savedSnapshot.value) && serializeConfig(normalizePayload()) !== savedSnapshot.value;
}

function domainCount(value: string) {
  return value
    .split(/\r?\n|,/)
    .map(item => item.trim())
    .filter(Boolean).length;
}

function isHTTPSURL(value: string) {
  try {
    const url = new URL(value.trim());
    return url.protocol === 'https:';
  } catch {
    return false;
  }
}

onMounted(loadConfig);
</script>

<template>
  <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
    <NCard title="小程序配置" :bordered="false" size="small" class="card-wrapper">
      <template #header-extra>
        <NSpace>
          <NButton v-if="buttonAuth.test" :loading="testing" @click="testConfig">测试</NButton>
          <NButton v-if="buttonAuth.edit" type="primary" :loading="saving" @click="saveConfig">保存</NButton>
        </NSpace>
      </template>

      <NSpin :show="loading">
        <NSpace vertical :size="16">
          <NAlert :type="configWarnings.length ? 'warning' : 'success'" :show-icon="false">
            <template v-if="configWarnings.length">
              <div v-for="item in configWarnings" :key="item">{{ item }}</div>
            </template>
            <template v-else>微信小程序基础配置已完整。</template>
          </NAlert>
          <NAlert type="info" :show-icon="false">{{ secretLabel }}，输入新值后会覆盖旧密钥，留空保持不变。</NAlert>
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

          <NForm :model="model" label-placement="left" :label-width="128">
            <NDivider title-placement="left">主体信息</NDivider>
            <NGrid responsive="screen" item-responsive :x-gap="16">
              <NFormItemGi span="24 m:12" label="小程序名称">
                <NInput v-model:value="model.appName" placeholder="例如 AI XCX" />
              </NFormItemGi>
              <NFormItemGi span="24 m:12" label="主体名称">
                <NInput v-model:value="model.principalName" placeholder="企业/个人主体名称" />
              </NFormItemGi>
              <NFormItemGi span="24 m:12" label="运行环境">
                <NSelect v-model:value="model.environment" :options="environmentOptions" />
              </NFormItemGi>
            </NGrid>

            <NDivider title-placement="left">微信登录</NDivider>
            <NGrid responsive="screen" item-responsive :x-gap="16">
              <NFormItemGi span="24 m:12" label="AppID">
                <NInput v-model:value="model.appId" placeholder="wx..." />
              </NFormItemGi>
              <NFormItemGi span="24 m:12" label="AppSecret">
                <NInput
                  v-model:value="model.appSecret"
                  type="password"
                  show-password-on="click"
                  placeholder="留空保持不变"
                />
              </NFormItemGi>
              <NFormItemGi span="24" label="code2session">
                <NInput v-model:value="model.code2SessionUrl" />
              </NFormItemGi>
              <NFormItemGi span="24 m:8" label="Mock 登录">
                <NSwitch v-model:value="model.allowMockLogin" />
              </NFormItemGi>
              <NFormItemGi span="24 m:8" label="超时秒数">
                <NInputNumber v-model:value="model.httpTimeoutSeconds" class="w-full" :min="1" />
              </NFormItemGi>
              <NFormItemGi span="24 m:8" label="重试次数">
                <NInputNumber v-model:value="model.code2SessionMaxRetries" class="w-full" :min="0" :max="5" />
              </NFormItemGi>
            </NGrid>

            <NDivider title-placement="left">合法域名</NDivider>
            <NGrid responsive="screen" item-responsive :x-gap="16">
              <NFormItemGi span="24 m:12" label="request 域名">
                <NInput
                  v-model:value="model.requestDomains"
                  type="textarea"
                  placeholder="每行一个 HTTPS 域名"
                  :autosize="{ minRows: 2 }"
                />
              </NFormItemGi>
              <NFormItemGi span="24 m:12" label="upload 域名">
                <NInput
                  v-model:value="model.uploadDomains"
                  type="textarea"
                  placeholder="每行一个 HTTPS 域名"
                  :autosize="{ minRows: 2 }"
                />
              </NFormItemGi>
              <NFormItemGi span="24 m:12" label="download 域名">
                <NInput
                  v-model:value="model.downloadDomains"
                  type="textarea"
                  placeholder="每行一个 HTTPS 域名"
                  :autosize="{ minRows: 2 }"
                />
              </NFormItemGi>
              <NFormItemGi span="24 m:12" label="socket 域名">
                <NInput
                  v-model:value="model.socketDomains"
                  type="textarea"
                  placeholder="每行一个 WSS 域名"
                  :autosize="{ minRows: 2 }"
                />
              </NFormItemGi>
            </NGrid>

            <NDivider title-placement="left">消息触达</NDivider>
            <NGrid responsive="screen" item-responsive :x-gap="16">
              <NFormItemGi span="24 m:8" label="订阅消息">
                <NSwitch v-model:value="model.enableSubscribeMessage" />
              </NFormItemGi>
              <NFormItemGi span="24 m:16" label="反馈回复模板ID">
                <NInput v-model:value="model.feedbackReplyTemplateId" placeholder="微信公众平台订阅消息模板 ID" />
              </NFormItemGi>
            </NGrid>

            <NDivider title-placement="left">端内入口</NDivider>
            <NGrid responsive="screen" item-responsive :x-gap="16">
              <NFormItemGi span="24 m:8" label="邀请功能">
                <NSwitch v-model:value="model.enableInvite" />
              </NFormItemGi>
              <NFormItemGi span="24 m:8" label="会员入口">
                <NSwitch v-model:value="model.enableMembership" />
              </NFormItemGi>
              <NFormItemGi span="24 m:8" label="AI工具入口">
                <NSwitch v-model:value="model.enableAiTools" />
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
.launch-box {
  border: 1px solid var(--n-border-color);
  border-radius: 8px;
  padding: 12px;
  background: var(--n-color);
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
  color: var(--n-text-color-3);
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
  background: var(--n-close-icon-color-hover);
  color: #fff;
  font-size: 12px;
  line-height: 18px;
  flex: 0 0 auto;
}

@media (max-width: 900px) {
  .readiness-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 520px) {
  .readiness-grid {
    grid-template-columns: 1fr;
  }
}
</style>
