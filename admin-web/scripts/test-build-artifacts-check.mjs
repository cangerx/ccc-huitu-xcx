import { mkdtempSync, rmSync, mkdirSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { spawnSync } from 'node:child_process';

const cases = [
  {
    name: 'accepts public production API URL',
    content: 'const api = "https://api.ai-xcx.localprod.com";',
    ok: true
  },
  {
    name: 'allows known axios localhost fallback',
    content: 'window.location.href||`http://localhost`,Pk={}',
    ok: true
  },
  {
    name: 'rejects localhost URL',
    content: 'const api = "http://localhost:8080";',
    ok: false,
    includes: 'localhost or loopback'
  },
  {
    name: 'rejects placeholder URL',
    content: 'const api = "https://api.example.com";',
    ok: false,
    includes: 'placeholder example domain'
  },
  {
    name: 'rejects mock API URL',
    content: 'const api = "https://mock.apifox.cn/m1/3109515-0-default";',
    ok: false,
    includes: 'mock API URL'
  }
];

let failed = false;

for (const item of cases) {
  const dir = mkdtempSync(join(tmpdir(), 'admin-web-artifacts-'));
  try {
    mkdirSync(join(dir, 'dist/assets'), { recursive: true });
    writeFileSync(join(dir, 'dist/assets/app.js'), item.content);
    const result = spawnSync(process.execPath, [join(process.cwd(), 'scripts/check-build-artifacts.mjs')], {
      cwd: dir,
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
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
}

if (failed) {
  process.exit(1);
}
