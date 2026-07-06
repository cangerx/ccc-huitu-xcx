import { existsSync, readFileSync } from 'node:fs';

const files = {
  miniapp: 'src/views/manage/miniapp-config/index.vue',
  payment: 'src/views/manage/payment-config/index.vue',
  storage: 'src/views/manage/storage-config/index.vue',
  system: 'src/views/manage/system-setting/index.vue',
  api: 'src/service/api/system-manage.ts',
  types: 'src/typings/api/system-manage.d.ts',
  routes: 'src/router/elegant/routes.ts',
  imports: 'src/router/elegant/imports.ts',
  runtimeImports: 'src/router/routes/app-imports.ts',
  routeTyping: 'src/typings/elegant-router.d.ts',
  zh: 'src/locales/langs/zh-cn.ts',
  en: 'src/locales/langs/en-us.ts'
};

const sources = Object.fromEntries(
  Object.entries(files).map(([key, file]) => {
    if (!existsSync(file)) {
      fail(`${file} not found`);
    }
    return [key, readFileSync(file, 'utf8')];
  })
);

const pageChecks = [
  {
    key: 'miniapp',
    title: '小程序配置',
    name: 'ManageMiniappConfig',
    route: 'manage_miniapp-config',
    path: '/manage/miniapp-config',
    importPath: '@/views/manage/miniapp-config/index.vue',
    api: ['fetchGetMiniappConfig', 'fetchUpdateMiniappConfig', 'fetchTestMiniappConfig'],
    types: ['MiniappConfig', 'MiniappConfigOperateParams'],
    fields: [
      'appId',
      'appSecret',
      'appSecretMasked',
      'code2SessionUrl',
      'allowMockLogin',
      'requestDomains',
      'uploadDomains',
      'downloadDomains',
      'socketDomains',
      'enableSubscribeMessage',
      'feedbackReplyTemplateId',
      'enableInvite',
      'enableMembership',
      'enableAiTools'
    ],
    snippets: [
      '当前表单有未保存修改，请先保存后再测试',
      '微信小程序基础配置已完整',
      '上线前顺序',
      '反馈回复模板ID',
      'code2session 必须是 HTTPS 地址'
    ]
  },
  {
    key: 'payment',
    title: '支付配置',
    name: 'ManagePaymentConfig',
    route: 'manage_payment-config',
    path: '/manage/payment-config',
    importPath: '@/views/manage/payment-config/index.vue',
    api: ['fetchGetPaymentConfig', 'fetchUpdatePaymentConfig', 'fetchTestPaymentConfig'],
    types: ['PaymentProviderConfig', 'PaymentConfig', 'PaymentConfigOperateParams'],
    fields: [
      'defaultChannel',
      'wechat',
      'alipay',
      'wechat_v3',
      'alipay_app',
      'notifyUrl',
      'allowUnsignedDevNotify',
      'apiV3Key',
      'privateKeyPem',
      'platformCertPem',
      'platformPublicKeyPem'
    ],
    snippets: [
      '当前表单有未保存修改，请先保存后再测试',
      '微信支付 v3 JSAPI',
      '支付宝 App RSA2',
      'Signed JSON 联调',
      '上线前顺序'
    ]
  },
  {
    key: 'storage',
    title: '存储配置',
    name: 'ManageStorageConfig',
    route: 'manage_storage-config',
    path: '/manage/storage-config',
    importPath: '@/views/manage/storage-config/index.vue',
    api: ['fetchGetStorageConfig', 'fetchUpdateStorageConfig', 'fetchCheckStorageConfig'],
    types: ['StorageConfig', 'StorageConfigOperateParams'],
    fields: [
      'storageDriver',
      'storagePublicUrl',
      'storageEndpoint',
      'storageBucket',
      'storageRegion',
      'storageAccessKey',
      'storageSecretKey',
      'storagePresignExpiresSeconds',
      'storageLifecycleEnabled',
      'storageLifecycleRetentionDays',
      'maxImageSizeMb',
      'maxVideoSizeMb',
      'productionCheckStatus'
    ],
    snippets: [
      '当前表单有未保存修改，请先保存后再检查',
      '当前生产检查状态',
      '上线前顺序',
      '本地 uploads（开发可用）',
      '对象存储 Public URL 不能为空',
      'Access Key'
    ]
  },
  {
    key: 'system',
    title: '系统设置',
    name: 'ManageSystemSetting',
    route: 'manage_system-setting',
    path: '/manage/system-setting',
    importPath: '@/views/manage/system-setting/index.vue',
    api: ['fetchGetSystemSetting', 'fetchUpdateSystemSetting', 'fetchCheckSystemSetting'],
    types: ['SystemSetting', 'SystemSettingOperateParams'],
    fields: [
      'appTitle',
      'passwordMinLength',
      'loginFailureLimit',
      'auditRetentionDays',
      'auditMaskSensitiveFields',
      'allowedOrigins',
      'trustedProxies',
      'productionCheckStatus'
    ],
    snippets: ['当前表单有未保存修改，请先保存后再生产检查', '当前生产检查状态', '上线前顺序', '阻断项', '待完善项']
  }
];

for (const page of pageChecks) {
  const source = sources[page.key];
  assertContains(
    source,
    `defineOptions({ name: '${page.name}' })`,
    `${page.title} page must expose a stable component name`
  );
  assertContains(source, `NCard title="${page.title}"`, `${page.title} page must render its card title`);
  assertContains(source, 'const { buttonAuth } = useAuth();', `${page.title} page must use button-level permissions`);
  assertContains(source, 'v-if="buttonAuth.edit"', `${page.title} page save button must be permission gated`);
  assertContains(source, 'savedSnapshot', `${page.title} page must track saved snapshot`);
  assertContains(source, 'hasUnsavedChanges', `${page.title} page must guard probe/check against unsaved edits`);
  assertContains(source, 'normalizePayload', `${page.title} page must normalize payload before save`);
  for (const snippet of [...page.api, ...page.fields, ...page.snippets]) {
    assertContains(source, snippet, `${page.title} page missing ${snippet}`);
  }

  for (const fn of page.api) {
    assertContains(sources.api, `function ${fn}`, `API client missing ${fn}`);
  }
  for (const typeName of page.types) {
    assertContains(sources.types, `type ${typeName}`, `API typings missing ${typeName}`);
  }
  assertContains(sources.routes, `name: '${page.route}'`, `generated routes missing ${page.route}`);
  assertContains(sources.routes, `path: '${page.path}'`, `generated routes missing ${page.path}`);
  assertContains(
    sources.imports,
    `"${page.route}": () => import("${page.importPath}")`,
    `generated imports missing ${page.route}`
  );
  assertContains(
    sources.runtimeImports,
    `'${page.route}': () => import('${page.importPath}')`,
    `runtime imports missing ${page.route}`
  );
  assertContains(sources.routeTyping, `"${page.route}": "${page.path}"`, `route typings missing ${page.route}`);
  assertContains(sources.zh, `'${page.route}':`, `Chinese locale missing ${page.route}`);
  assertContains(sources.en, `'${page.route}':`, `English locale missing ${page.route}`);
}

const endpointChecks = [
  ['miniapp get', "url: '/systemManage/miniappConfig'"],
  ['miniapp test', "url: '/systemManage/miniappConfig/test'"],
  ['payment get', "url: '/systemManage/paymentConfig'"],
  ['payment test', "url: '/systemManage/paymentConfig/test'"],
  ['storage get', "url: '/systemManage/storageConfig'"],
  ['storage check', "url: '/systemManage/storageConfig/check'"],
  ['system get', "url: '/systemManage/systemSetting'"],
  ['system check', "url: '/systemManage/systemSetting/check'"]
];

for (const [label, snippet] of endpointChecks) {
  assertContains(sources.api, snippet, `API client missing ${label} endpoint`);
}

for (const [label, source] of [
  ['payment config page', sources.payment],
  ['storage config page', sources.storage],
  ['system setting page', sources.system]
]) {
  assertNotContains(source, 'example.com', `${label} must not embed placeholder domains in build artifacts`);
}

console.log('Admin config pages check passed.');

function assertContains(source, snippet, message) {
  if (!source.includes(snippet)) {
    fail(message);
  }
}

function assertNotContains(source, snippet, message) {
  if (source.includes(snippet)) {
    fail(message);
  }
}

function fail(message) {
  console.error(`Admin config pages check failed: ${message}`);
  process.exit(1);
}
