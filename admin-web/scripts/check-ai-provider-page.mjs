import { existsSync, readFileSync } from 'node:fs';

const files = {
  page: 'src/views/manage/ai-provider/index.vue',
  authStore: 'src/store/modules/auth/index.ts',
  authHook: 'src/hooks/business/auth.ts',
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
  "defineOptions({ name: 'ManageAiProvider' })",
  'fetchAddAIProvider',
  'fetchUpdateAIProvider',
  'fetchListAIProviderModels',
  'fetchDeleteAIProvider',
  'fetchTestAIProvider',
  'fetchHealthCheckAIProvider',
  "hasButtonAuth('add', 'manage_ai-provider')",
  "hasButtonAuth('edit', 'manage_ai-provider')",
  "hasButtonAuth('delete', 'manage_ai-provider')",
  'aiProviderButtonAuth.value.edit',
  'v-if="aiProviderButtonAuth.add"',
  '新增渠道',
  'missingOperateAuthText',
  'NDrawerContent',
  'formTitle',
  'handleSubmit',
  'fetchAddAIProvider(payload)',
  'fetchUpdateAIProvider(payload)',
  'handleFetchModels',
  '一键获取模型',
  'providerModels',
  'AIProviderModelInfo',
  '图片模型 Profile',
  '业务 ratio / quality 会按 Profile 自动映射为厂商',
  'size、aspect_ratio、resolution',
  '测试调用会附带一张内置参考图',
  'openai_gpt_image_2',
  'xai_grok_imagine_image_quality',
  'stepfun_step_image_edit_2',
  'applyImageProfile',
  '渠道名称',
  'Base URL',
  'API Key',
  'QPS限制'
];

for (const snippet of pageChecks) {
  assertContains(sources.page, snippet, `AI provider page missing ${snippet}`);
}

for (const snippet of [
  'const isSuperRole = computed(() =>',
  "userInfo.roles.includes(superRoleCode) || userInfo.roles.includes('R_SUPER')",
  'VITE_AUTH_ROUTE_MODE ===',
  'isSuperRole.value'
]) {
  assertContains(sources.authStore, snippet, `auth store missing ${snippet}`);
}

for (const snippet of ['authStore.isSuperRole', 'return true;']) {
  assertContains(sources.authHook, snippet, `auth hook missing ${snippet}`);
}

const apiChecks = [
  "url: '/systemManage/getAIProviderList'",
  "url: '/systemManage/addAIProvider'",
  "url: '/systemManage/updateAIProvider'",
  "url: '/systemManage/deleteAIProvider'",
  'url: `/systemManage/testAIProvider/${id}`',
  'url: `/systemManage/healthCheckAIProvider/${id}`',
  "url: '/systemManage/listAIProviderModels'"
];

for (const snippet of apiChecks) {
  assertContains(sources.api, snippet, `AI provider API client missing ${snippet}`);
}

for (const snippet of [
  'type AIProvider',
  'type AIProviderOperateParams',
  'type AIProviderModelInfo',
  'type AIProviderProbeResult',
  'rateLimitQps',
  'healthStatus',
  'apiKey?: string'
]) {
  assertContains(sources.types, snippet, `AI provider typings missing ${snippet}`);
}

assertContains(sources.routes, "name: 'manage_ai-provider'", 'generated routes missing manage_ai-provider');
assertContains(sources.routes, "path: '/manage/ai-provider'", 'generated routes missing AI provider path');
assertContains(
  sources.imports,
  '"manage_ai-provider": () => import("@/views/manage/ai-provider/index.vue")',
  'generated imports missing manage_ai-provider'
);
assertContains(
  sources.runtimeImports,
  "'manage_ai-provider': () => import('@/views/manage/ai-provider/index.vue')",
  'runtime imports missing manage_ai-provider'
);
assertContains(
  sources.routeTyping,
  '"manage_ai-provider": "/manage/ai-provider"',
  'route typing missing manage_ai-provider'
);
assertContains(sources.zh, "'manage_ai-provider':", 'Chinese locale missing manage_ai-provider');
assertContains(sources.en, "'manage_ai-provider':", 'English locale missing manage_ai-provider');

console.log('AI provider page check passed.');

function assertContains(source, snippet, message) {
  if (!source.includes(snippet)) {
    fail(message);
  }
}

function fail(message) {
  console.error(`AI provider page check failed: ${message}`);
  process.exit(1);
}
