import { readFileSync } from 'node:fs';

const routeSources = [
  ['runtime routes', readFileSync('src/router/routes/index.ts', 'utf8')],
  ['generated routes', readFileSync('src/router/elegant/routes.ts', 'utf8')],
  ['generated transform', readFileSync('src/router/elegant/transform.ts', 'utf8')],
  ['generated typings', readFileSync('src/typings/elegant-router.d.ts', 'utf8')]
];
const importsSources = [
  ['runtime imports', readFileSync('src/router/routes/app-imports.ts', 'utf8')],
  ['generated imports', readFileSync('src/router/elegant/imports.ts', 'utf8')]
];

const blockedRouteNames = ['about', 'alova', 'function', 'multi-menu', 'plugin', 'pro-naive'];
const blockedRoutePrefixes = ['alova_', 'function_', 'multi-menu_', 'plugin_', 'pro-naive_'];
const blockedViewPaths = [
  '@/views/about/',
  '@/views/alova/',
  '@/views/function/',
  '@/views/multi-menu/',
  '@/views/plugin/',
  '@/views/pro-naive/'
];
const expectedManageGroups = {
  manage_system: {
    order: 1,
    children: {
      manage_user: 1,
      manage_role: 2,
      manage_menu: 3
    }
  },
  manage_user_ops: {
    order: 2,
    children: {
      'manage_app-user': 1,
      'manage_points-ledger': 3,
      manage_membership: 4,
      manage_asset: 5
    }
  },
  manage_content: {
    order: 3,
    children: {
      manage_tool: 1,
      manage_template: 2
    }
  },
  manage_commerce: {
    order: 4,
    children: {
      'manage_vip-plan': 1,
      'manage_vip-order': 2,
      'manage_payment-config': 3
    }
  },
  manage_ai_ops: {
    order: 5,
    children: {
      'manage_ai-provider': 1,
      'manage_ai-task': 2,
      'manage_provider-call-log': 3
    }
  },
  manage_growth: {
    order: 6,
    children: {
      manage_feedback: 1,
      manage_invite: 2,
      'manage_invite-reward-rule': 3
    }
  },
  manage_config: {
    order: 7,
    children: {
      'manage_miniapp-config': 1,
      'manage_storage-config': 2,
      'manage_system-setting': 3
    }
  },
  manage_ops: {
    order: 8,
    children: {
      'manage_audit-log': 1
    }
  }
};

for (const name of blockedRouteNames) {
  assertContains(routeSources[0][1], `'${name}'`, `route filter must block ${name}`);
}

for (const prefix of blockedRoutePrefixes) {
  assertContains(routeSources[0][1], `'${prefix}'`, `route filter must block ${prefix}*`);
}

for (const [label, source] of routeSources.slice(1)) {
  for (const name of blockedRouteNames) {
    assertNotContains(source, `name: '${name}'`, `${label} must not include template route ${name}`);
    assertNotContains(source, `"${name}":`, `${label} must not include template route ${name}`);
  }

  for (const prefix of blockedRoutePrefixes) {
    assertNotContains(source, `name: '${prefix}`, `${label} must not include template route prefix ${prefix}`);
    assertNotContains(source, `"${prefix}`, `${label} must not include template route prefix ${prefix}`);
  }
}

for (const [label, source] of importsSources) {
  for (const path of blockedViewPaths) {
    if (source.includes(path)) {
      throw new Error(`${label} must not register template view import: ${path}`);
    }
  }
}

const generatedRouteSource = routeSources[1][1];
for (const [groupName, group] of Object.entries(expectedManageGroups)) {
  assertContains(
    generatedRouteSource,
    `name: '${groupName}',`,
    `generated routes must include manage group ${groupName}`
  );
  assertRouteOrder(
    generatedRouteSource,
    groupName,
    group.order,
    `generated routes must keep ${groupName} order ${group.order}`
  );
  const groupBlock = routeBlock(generatedRouteSource, groupName);
  assertContains(groupBlock, 'children: [', `manage group ${groupName} must contain children`);
  for (const [routeName, order] of Object.entries(group.children)) {
    assertContains(groupBlock, `name: '${routeName}',`, `${routeName} must be nested under ${groupName}`);
    assertRouteOrder(groupBlock, routeName, order, `${routeName} must keep order ${order} under ${groupName}`);
  }
}

for (const [groupName, group] of Object.entries(expectedManageGroups)) {
  const childOrders = Object.values(group.children);
  if (new Set(childOrders).size !== childOrders.length) {
    throw new Error(`expected child route orders in ${groupName} must be unique`);
  }
}

function assertContains(source, text, message) {
  if (!source.includes(text)) {
    throw new Error(message);
  }
}

function assertNotContains(source, text, message) {
  if (source.includes(text)) {
    throw new Error(message);
  }
}

function escapeRegExp(text) {
  return text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

function assertRouteOrder(source, routeName, order, message) {
  const orderPattern = new RegExp(
    `name:\\s*'${escapeRegExp(routeName)}',[\\s\\S]*?meta:\\s*\\{[\\s\\S]*?order:\\s*${order},`
  );
  if (!orderPattern.test(source)) {
    throw new Error(message);
  }
}

function routeBlock(source, routeName) {
  const marker = `name: '${routeName}',`;
  const start = source.indexOf(marker);
  if (start < 0) {
    throw new Error(`route block not found: ${routeName}`);
  }
  const nextGroup = source.indexOf("\n      {\n        name: 'manage_", start + marker.length);
  if (nextGroup < 0) {
    return source.slice(start);
  }
  return source.slice(start, nextGroup);
}
