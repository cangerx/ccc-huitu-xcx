<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { fetchGetPaymentConfig, fetchTestPaymentConfig, fetchUpdatePaymentConfig } from '@/service/api';
import { useAuth } from '@/hooks/business/auth';

defineOptions({ name: 'ManagePaymentConfig' });

const { buttonAuth } = useAuth();
const loading = ref(false);
const saving = ref(false);
const testing = ref(false);
const probe = ref<Api.SystemManage.SettingProbeResult | null>(null);
const savedSnapshot = ref('');

type PayChannel = 'wechat' | 'alipay';

const channelOptions = [
  { label: '微信支付', value: 'wechat' },
  { label: '支付宝', value: 'alipay' }
];

const wechatProtocolOptions = [
  { label: '微信支付 v3 JSAPI', value: 'wechat_v3' },
  { label: 'Signed JSON 联调', value: 'signed_json' }
];

const alipayProtocolOptions = [
  { label: '支付宝 App RSA2', value: 'alipay_app' },
  { label: 'Signed JSON 联调', value: 'signed_json' }
];

const model = ref<Api.SystemManage.PaymentConfigOperateParams>(createDefaultModel());

const enabledChannels = computed(() => {
  const items: string[] = [];
  if (model.value.wechat.enabled) {
    items.push('微信支付');
  }
  if (model.value.alipay.enabled) {
    items.push('支付宝');
  }
  return items;
});

const configWarnings = computed(() => {
  const items: string[] = [];
  if (!model.value.wechat.enabled && !model.value.alipay.enabled) {
    items.push('未启用任何正式支付渠道，会员购买只能用于本地联调');
  }
  if (model.value.wechat.enabled && model.value.wechat.allowUnsignedDevNotify) {
    items.push('微信支付开发回调免签已开启，生产环境必须关闭');
  }
  if (model.value.wechat.enabled && model.value.wechat.protocol !== 'wechat_v3') {
    items.push('微信支付未使用 v3 JSAPI 协议，仅适合开发联调');
  }
  if (model.value.alipay.enabled && model.value.alipay.protocol !== 'alipay_app') {
    items.push('支付宝未使用 App RSA2 协议，仅适合开发联调');
  }
  return items;
});

const wechatMissingItems = computed(() => {
  const provider = model.value.wechat;
  if (!provider.enabled) return ['未启用'];
  const items: string[] = [];
  if (provider.protocol !== 'wechat_v3') items.push('协议不是微信 v3');
  if (!provider.appId.trim()) items.push('AppID');
  if (!provider.mchId.trim() && !provider.merchant.trim()) items.push('MchID/商户名称');
  if (!provider.notifyUrl.trim()) items.push('回调地址');
  if (!provider.certificateSerialNo.trim()) items.push('证书序列号');
  if (!provider.hasApiV3Key && !provider.apiV3Key?.trim()) items.push('API v3 Key');
  if (!provider.hasPrivateKeyPem && !provider.privateKeyPem?.trim() && !provider.privateKeyPath.trim()) {
    items.push('商户私钥');
  }
  if (
    !provider.hasPlatformCertPem &&
    !provider.platformCertPem?.trim() &&
    !provider.platformCertPath.trim() &&
    !provider.hasPlatformPublicKeyPem &&
    !provider.platformPublicKeyPem?.trim() &&
    !provider.platformPublicKeyPath.trim()
  ) {
    items.push('平台证书/公钥');
  }
  if (provider.allowUnsignedDevNotify) items.push('关闭免签回调');
  return items;
});

const alipayMissingItems = computed(() => {
  const provider = model.value.alipay;
  if (!provider.enabled) return ['未启用'];
  const items: string[] = [];
  if (provider.protocol !== 'alipay_app') items.push('协议不是 App RSA2');
  if (!provider.appId.trim()) items.push('AppID');
  if (!provider.merchant.trim()) items.push('商户号');
  if (!provider.notifyUrl.trim()) items.push('回调地址');
  if (!provider.hasPrivateKeyPem && !provider.privateKeyPem?.trim() && !provider.privateKeyPath.trim()) {
    items.push('应用私钥');
  }
  if (
    !provider.hasPlatformPublicKeyPem &&
    !provider.platformPublicKeyPem?.trim() &&
    !provider.platformPublicKeyPath.trim() &&
    !provider.hasPlatformCertPem &&
    !provider.platformCertPem?.trim() &&
    !provider.platformCertPath.trim()
  ) {
    items.push('支付宝公钥/证书');
  }
  return items;
});

const channelReadiness = computed(() => [
  {
    label: '微信支付',
    enabled: model.value.wechat.enabled,
    protocol: model.value.wechat.protocol || '未选择',
    ok: isWechatReady(),
    detail: model.value.wechat.enabled ? wechatMissingItems.value.join('、') || '正式 JSAPI 材料完整' : '未启用'
  },
  {
    label: '支付宝',
    enabled: model.value.alipay.enabled,
    protocol: model.value.alipay.protocol || '未选择',
    ok: isAlipayReady(),
    detail: model.value.alipay.enabled ? alipayMissingItems.value.join('、') || '正式 App 支付材料完整' : '未启用'
  }
]);

const launchSteps = [
  '未拿到正式商户资料前保持渠道关闭，避免生产包误走测试协议',
  '微信使用 v3 JSAPI，支付宝使用 App RSA2；Signed JSON 只用于联调',
  '回调地址必须是公网 HTTPS，并能被支付平台直接访问',
  '保存后点击测试，再到系统设置执行生产检查'
];

function createProvider(): Api.SystemManage.PaymentProviderConfig {
  return {
    enabled: false,
    protocol: '',
    appId: '',
    merchant: '',
    mchId: '',
    secret: '',
    hasSecret: false,
    secretMasked: '',
    notifyUrl: '',
    allowUnsignedDevNotify: false,
    notifyToleranceSeconds: 300,
    certificateSerialNo: '',
    privateKeyPath: '',
    privateKeyPem: '',
    hasPrivateKeyPem: false,
    privateKeyPemMasked: '',
    apiV3Key: '',
    hasApiV3Key: false,
    apiV3KeyMasked: '',
    baseUrl: '',
    platformSerialNo: '',
    platformCertPath: '',
    platformCertPem: '',
    hasPlatformCertPem: false,
    platformCertPemMasked: '',
    platformPublicKeyPath: '',
    platformPublicKeyPem: '',
    hasPlatformPublicKeyPem: false,
    platformPublicKeyPemMasked: ''
  };
}

function createDefaultModel(): Api.SystemManage.PaymentConfigOperateParams {
  return {
    defaultChannel: 'wechat',
    wechat: { ...createProvider(), protocol: 'wechat_v3' },
    alipay: { ...createProvider(), protocol: 'alipay_app' }
  };
}

async function loadConfig() {
  loading.value = true;
  const { error, data } = await fetchGetPaymentConfig();
  loading.value = false;
  if (!error) {
    model.value = {
      ...createDefaultModel(),
      ...data,
      wechat: {
        ...createProvider(),
        ...data.wechat,
        protocol: data.wechat.protocol || 'wechat_v3',
        secret: '',
        privateKeyPem: '',
        apiV3Key: '',
        platformCertPem: '',
        platformPublicKeyPem: ''
      },
      alipay: {
        ...createProvider(),
        ...data.alipay,
        protocol: data.alipay.protocol || 'alipay_app',
        secret: '',
        privateKeyPem: '',
        apiV3Key: '',
        platformCertPem: '',
        platformPublicKeyPem: ''
      }
    };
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
  const { error } = await fetchUpdatePaymentConfig(normalizePayload());
  saving.value = false;
  if (!error) {
    window.$message?.success('支付配置已保存');
    await loadConfig();
  }
}

async function testConfig() {
  if (hasUnsavedChanges()) {
    window.$message?.warning('当前表单有未保存修改，请先保存后再测试');
    return;
  }
  testing.value = true;
  const { error, data } = await fetchTestPaymentConfig();
  testing.value = false;
  if (!error) {
    probe.value = data;
    window.$message?.[data.ok ? 'success' : 'warning'](data.message);
  }
}

function validateConfig() {
  if (!['wechat', 'alipay'].includes(model.value.defaultChannel)) {
    return '请选择默认支付渠道';
  }
  if (model.value.wechat.enabled) {
    const message = validateWechat();
    if (message) return message;
  }
  if (model.value.alipay.enabled) {
    const message = validateAlipay();
    if (message) return message;
  }
  return '';
}

function validateWechat() {
  const provider = model.value.wechat;
  if (!provider.appId.trim()) return '微信支付 AppID 不能为空';
  if (!provider.notifyUrl.trim()) return '微信支付回调地址不能为空';
  if (!isHTTPURL(provider.notifyUrl)) return '微信支付回调地址必须是 HTTP/HTTPS 地址';
  if (provider.protocol === 'wechat_v3') {
    if (!provider.mchId.trim() && !provider.merchant.trim()) return '微信支付 MchID 或商户名称不能为空';
    if (!provider.certificateSerialNo.trim()) return '微信支付证书序列号不能为空';
    if (!provider.hasApiV3Key && !provider.apiV3Key?.trim()) return '微信支付 API v3 Key 不能为空';
    if (provider.apiV3Key?.trim() && provider.apiV3Key.trim().length !== 32) return '微信支付 API v3 Key 必须为 32 位';
    if (!provider.privateKeyPath.trim() && !provider.privateKeyPem?.trim() && !provider.hasPrivateKeyPem) {
      return '微信支付商户私钥路径或私钥内容不能为空';
    }
    if (
      !provider.platformCertPath.trim() &&
      !provider.platformCertPem?.trim() &&
      !provider.platformPublicKeyPath.trim() &&
      !provider.platformPublicKeyPem?.trim() &&
      !provider.hasPlatformCertPem &&
      !provider.hasPlatformPublicKeyPem
    ) {
      return '微信支付平台证书或平台公钥不能为空';
    }
  }
  if (provider.protocol === 'signed_json' && !provider.hasSecret && !provider.secret?.trim()) {
    return '微信支付 Signed JSON 签名密钥不能为空';
  }
  return '';
}

function validateAlipay() {
  const provider = model.value.alipay;
  if (!provider.appId.trim()) return '支付宝 AppID 不能为空';
  if (!provider.merchant.trim()) return '支付宝商户号不能为空';
  if (!provider.notifyUrl.trim()) return '支付宝回调地址不能为空';
  if (!isHTTPURL(provider.notifyUrl)) return '支付宝回调地址必须是 HTTP/HTTPS 地址';
  if (provider.baseUrl.trim() && !isHTTPURL(provider.baseUrl)) return '支付宝网关地址必须是 HTTP/HTTPS 地址';
  if (provider.protocol === 'alipay_app') {
    if (!provider.privateKeyPath.trim() && !provider.privateKeyPem?.trim() && !provider.hasPrivateKeyPem) {
      return '支付宝应用私钥路径或私钥内容不能为空';
    }
    if (
      !provider.platformPublicKeyPath.trim() &&
      !provider.platformPublicKeyPem?.trim() &&
      !provider.platformCertPath.trim() &&
      !provider.platformCertPem?.trim() &&
      !provider.hasPlatformPublicKeyPem &&
      !provider.hasPlatformCertPem
    ) {
      return '支付宝公钥或证书不能为空';
    }
  }
  if (provider.protocol === 'signed_json' && !provider.hasSecret && !provider.secret?.trim()) {
    return '支付宝 Signed JSON 签名密钥不能为空';
  }
  return '';
}

function normalizePayload() {
  return {
    defaultChannel: model.value.defaultChannel,
    wechat: normalizeProvider(model.value.wechat),
    alipay: normalizeProvider(model.value.alipay)
  };
}

function normalizeProvider(provider: Api.SystemManage.PaymentProviderConfig) {
  const next = { ...provider };
  for (const key of [
    'protocol',
    'appId',
    'merchant',
    'mchId',
    'secret',
    'notifyUrl',
    'certificateSerialNo',
    'privateKeyPath',
    'privateKeyPem',
    'apiV3Key',
    'baseUrl',
    'platformSerialNo',
    'platformCertPath',
    'platformCertPem',
    'platformPublicKeyPath',
    'platformPublicKeyPem'
  ] as const) {
    next[key] = next[key]?.trim() || '';
  }
  return next;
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

function secretStatus(
  provider: Api.SystemManage.PaymentProviderConfig,
  key: keyof Api.SystemManage.PaymentProviderConfig
) {
  const hasKey =
    `has${String(key).slice(0, 1).toUpperCase()}${String(key).slice(1)}` as keyof Api.SystemManage.PaymentProviderConfig;
  const maskedKey = `${String(key)}Masked` as keyof Api.SystemManage.PaymentProviderConfig;
  if (provider[hasKey]) {
    return `已保存：${provider[maskedKey] || '****'}`;
  }
  return '未保存';
}

function channelEnabled(channel: PayChannel) {
  return model.value[channel].enabled;
}

function isWechatReady() {
  return model.value.wechat.enabled && wechatMissingItems.value.length === 0;
}

function isAlipayReady() {
  return model.value.alipay.enabled && alipayMissingItems.value.length === 0;
}

onMounted(loadConfig);
</script>

<template>
  <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
    <NCard title="支付配置" :bordered="false" size="small" class="card-wrapper">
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
            <template v-else>已启用支付渠道：{{ enabledChannels.join('、') }}</template>
          </NAlert>
          <NAlert v-if="probe" :type="probe.ok ? 'success' : 'warning'" :title="probe.message">
            <div v-if="probe.items?.length" class="mt-6px">
              <div v-for="item in probe.items" :key="item">{{ item }}</div>
            </div>
          </NAlert>

          <div class="readiness-grid">
            <div v-for="item in channelReadiness" :key="item.label" class="readiness-item">
              <div class="readiness-head">
                <span>{{ item.label }}</span>
                <NTag size="small" :type="item.ok ? 'success' : item.enabled ? 'warning' : 'default'">
                  {{ item.ok ? '可上线' : item.enabled ? '待补齐' : '未启用' }}
                </NTag>
              </div>
              <div class="readiness-detail">协议：{{ item.protocol }}</div>
              <div class="readiness-detail">状态：{{ item.detail }}</div>
            </div>
          </div>

          <div class="launch-box">
            <div class="launch-title">上线前顺序</div>
            <div v-for="(item, index) in launchSteps" :key="item" class="launch-row">
              <span class="launch-index">{{ index + 1 }}</span>
              <span>{{ item }}</span>
            </div>
          </div>

          <NForm :model="model" label-placement="left" :label-width="136">
            <NFormItem label="默认支付渠道">
              <NSelect v-model:value="model.defaultChannel" :options="channelOptions" class="max-w-320px" />
            </NFormItem>
            <NTabs type="line" animated>
              <NTabPane name="wechat" tab="微信支付">
                <NSpace vertical :size="16">
                  <NAlert v-if="channelEnabled('wechat')" type="info" :show-icon="false">
                    API v3 Key {{ secretStatus(model.wechat, 'apiV3Key') }}；商户私钥
                    {{ secretStatus(model.wechat, 'privateKeyPem') }}。敏感字段留空保持不变。
                  </NAlert>
                  <NGrid responsive="screen" item-responsive :x-gap="16">
                    <NFormItemGi span="24 m:8" label="启用">
                      <NSwitch v-model:value="model.wechat.enabled" />
                    </NFormItemGi>
                    <NFormItemGi span="24 m:8" label="协议">
                      <NSelect v-model:value="model.wechat.protocol" :options="wechatProtocolOptions" />
                    </NFormItemGi>
                    <NFormItemGi span="24 m:8" label="开发回调免签">
                      <NSwitch v-model:value="model.wechat.allowUnsignedDevNotify" />
                    </NFormItemGi>
                    <NFormItemGi span="24 m:12" label="AppID">
                      <NInput v-model:value="model.wechat.appId" />
                    </NFormItemGi>
                    <NFormItemGi span="24 m:12" label="MchID">
                      <NInput v-model:value="model.wechat.mchId" />
                    </NFormItemGi>
                    <NFormItemGi span="24 m:12" label="商户名称">
                      <NInput v-model:value="model.wechat.merchant" />
                    </NFormItemGi>
                    <NFormItemGi span="24 m:12" label="证书序列号">
                      <NInput v-model:value="model.wechat.certificateSerialNo" />
                    </NFormItemGi>
                    <NFormItemGi span="24" label="回调地址">
                      <NInput v-model:value="model.wechat.notifyUrl" placeholder="填写公网 HTTPS 微信支付回调地址" />
                    </NFormItemGi>
                    <NFormItemGi span="24 m:12" label="API v3 Key">
                      <NInput
                        v-model:value="model.wechat.apiV3Key"
                        type="password"
                        show-password-on="click"
                        placeholder="留空保持不变"
                      />
                    </NFormItemGi>
                    <NFormItemGi span="24 m:12" label="签名密钥">
                      <NInput
                        v-model:value="model.wechat.secret"
                        type="password"
                        show-password-on="click"
                        placeholder="Signed JSON 联调使用，留空保持不变"
                      />
                    </NFormItemGi>
                    <NFormItemGi span="24 m:12" label="商户私钥路径">
                      <NInput v-model:value="model.wechat.privateKeyPath" />
                    </NFormItemGi>
                    <NFormItemGi span="24 m:12" label="商户私钥">
                      <NInput
                        v-model:value="model.wechat.privateKeyPem"
                        type="textarea"
                        placeholder="留空保持不变"
                        :autosize="{ minRows: 3 }"
                      />
                    </NFormItemGi>
                    <NFormItemGi span="24 m:12" label="平台证书路径">
                      <NInput v-model:value="model.wechat.platformCertPath" />
                    </NFormItemGi>
                    <NFormItemGi span="24 m:12" label="平台证书">
                      <NInput
                        v-model:value="model.wechat.platformCertPem"
                        type="textarea"
                        placeholder="留空保持不变"
                        :autosize="{ minRows: 3 }"
                      />
                    </NFormItemGi>
                    <NFormItemGi span="24 m:12" label="平台公钥路径">
                      <NInput v-model:value="model.wechat.platformPublicKeyPath" />
                    </NFormItemGi>
                    <NFormItemGi span="24 m:12" label="平台序列号">
                      <NInput v-model:value="model.wechat.platformSerialNo" />
                    </NFormItemGi>
                    <NFormItemGi span="24 m:12" label="网关地址">
                      <NInput v-model:value="model.wechat.baseUrl" placeholder="留空使用微信默认网关" />
                    </NFormItemGi>
                    <NFormItemGi span="24 m:12" label="回调容忍秒数">
                      <NInputNumber v-model:value="model.wechat.notifyToleranceSeconds" class="w-full" :min="0" />
                    </NFormItemGi>
                  </NGrid>
                </NSpace>
              </NTabPane>

              <NTabPane name="alipay" tab="支付宝">
                <NSpace vertical :size="16">
                  <NAlert v-if="channelEnabled('alipay')" type="info" :show-icon="false">
                    应用私钥 {{ secretStatus(model.alipay, 'privateKeyPem') }}；支付宝公钥
                    {{ secretStatus(model.alipay, 'platformPublicKeyPem') }}。敏感字段留空保持不变。
                  </NAlert>
                  <NGrid responsive="screen" item-responsive :x-gap="16">
                    <NFormItemGi span="24 m:12" label="启用">
                      <NSwitch v-model:value="model.alipay.enabled" />
                    </NFormItemGi>
                    <NFormItemGi span="24 m:12" label="协议">
                      <NSelect v-model:value="model.alipay.protocol" :options="alipayProtocolOptions" />
                    </NFormItemGi>
                    <NFormItemGi span="24 m:12" label="AppID">
                      <NInput v-model:value="model.alipay.appId" />
                    </NFormItemGi>
                    <NFormItemGi span="24 m:12" label="商户号">
                      <NInput v-model:value="model.alipay.merchant" />
                    </NFormItemGi>
                    <NFormItemGi span="24" label="网关地址">
                      <NInput v-model:value="model.alipay.baseUrl" placeholder="留空使用支付宝默认网关" />
                    </NFormItemGi>
                    <NFormItemGi span="24" label="回调地址">
                      <NInput v-model:value="model.alipay.notifyUrl" placeholder="填写公网 HTTPS 支付宝回调地址" />
                    </NFormItemGi>
                    <NFormItemGi span="24 m:12" label="应用私钥路径">
                      <NInput v-model:value="model.alipay.privateKeyPath" />
                    </NFormItemGi>
                    <NFormItemGi span="24 m:12" label="应用私钥">
                      <NInput
                        v-model:value="model.alipay.privateKeyPem"
                        type="textarea"
                        placeholder="留空保持不变"
                        :autosize="{ minRows: 3 }"
                      />
                    </NFormItemGi>
                    <NFormItemGi span="24 m:12" label="支付宝公钥路径">
                      <NInput v-model:value="model.alipay.platformPublicKeyPath" />
                    </NFormItemGi>
                    <NFormItemGi span="24 m:12" label="支付宝公钥">
                      <NInput
                        v-model:value="model.alipay.platformPublicKeyPem"
                        type="textarea"
                        placeholder="留空保持不变"
                        :autosize="{ minRows: 3 }"
                      />
                    </NFormItemGi>
                    <NFormItemGi span="24 m:12" label="签名密钥">
                      <NInput
                        v-model:value="model.alipay.secret"
                        type="password"
                        show-password-on="click"
                        placeholder="Signed JSON 联调使用，留空保持不变"
                      />
                    </NFormItemGi>
                  </NGrid>
                </NSpace>
              </NTabPane>
            </NTabs>
          </NForm>
        </NSpace>
      </NSpin>
    </NCard>
  </div>
</template>

<style scoped>
.readiness-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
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

@media (max-width: 720px) {
  .readiness-grid {
    grid-template-columns: 1fr;
  }
}
</style>
