import { spawnSync } from 'node:child_process';

const cases = [
  {
    name: 'accepts public https api domain',
    env: {
      VITE_SERVICE_BASE_URL: 'https://api.ai-xcx.localprod.com',
      VITE_OTHER_SERVICE_BASE_URL: '{}',
      VITE_AUTH_ROUTE_MODE: 'dynamic'
    },
    ok: true
  },
  {
    name: 'rejects placeholder domain',
    env: { VITE_SERVICE_BASE_URL: 'https://api.example.com' },
    ok: false,
    includes: 'placeholder domains'
  },
  {
    name: 'rejects private api host',
    env: { VITE_SERVICE_BASE_URL: 'https://10.0.0.8' },
    ok: false,
    includes: 'private, link-local, or unspecified'
  },
  {
    name: 'rejects invalid auth route mode',
    env: {
      VITE_SERVICE_BASE_URL: 'https://api.ai-xcx.localprod.com',
      VITE_AUTH_ROUTE_MODE: 'local'
    },
    ok: false,
    includes: 'static or dynamic'
  },
  {
    name: 'rejects nested private service host',
    env: {
      VITE_SERVICE_BASE_URL: 'https://api.ai-xcx.localprod.com',
      VITE_OTHER_SERVICE_BASE_URL: '{"ops":"https://192.168.1.10"}'
    },
    ok: false,
    includes: 'VITE_OTHER_SERVICE_BASE_URL.ops'
  }
];

let failed = false;

for (const item of cases) {
  const result = spawnSync(process.execPath, ['scripts/check-production-env.mjs'], {
    cwd: process.cwd(),
    env: {
      PATH: process.env.PATH,
      AI_XCX_SKIP_ENV_FILE: '1',
      ...item.env
    },
    encoding: 'utf8'
  });
  const passed = result.status === 0;
  const output = `${result.stdout}\n${result.stderr}`;
  if (passed !== item.ok || (item.includes && !output.includes(item.includes))) {
    failed = true;
    console.error(`✗ ${item.name}`);
    console.error(output.trim());
  } else {
    console.log(`✓ ${item.name}`);
  }
}

if (failed) {
  process.exit(1);
}
