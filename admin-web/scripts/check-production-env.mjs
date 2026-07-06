import fs from 'node:fs';
import path from 'node:path';

const root = process.cwd();
const env = {
  ...readEnvFileIfEnabled(path.join(root, '.env')),
  ...readEnvFileIfEnabled(path.join(root, '.env.prod')),
  ...process.env
};

const serviceBaseURL = normalize(env.VITE_SERVICE_BASE_URL);
const otherServiceBaseURL = normalize(env.VITE_OTHER_SERVICE_BASE_URL);
const authRouteMode = normalize(env.VITE_AUTH_ROUTE_MODE);
const errors = [];

validateURL('VITE_SERVICE_BASE_URL', serviceBaseURL, true);
validateOtherServiceBaseURL(otherServiceBaseURL);

if (authRouteMode && !['static', 'dynamic'].includes(authRouteMode)) {
  errors.push('VITE_AUTH_ROUTE_MODE must be either static or dynamic.');
}

if (errors.length > 0) {
  console.error('Admin web production environment check failed:');
  for (const err of errors) {
    console.error(`- ${err}`);
  }
  console.error('\nSet these in admin-web/.env.prod or the shell before running pnpm build.');
  process.exit(1);
}

function validateURL(name, value, required) {
  if (!value) {
    if (required) {
      errors.push(`${name} is required for production builds.`);
    }
    return;
  }
  let parsed;
  try {
    parsed = new URL(value);
  } catch {
    errors.push(`${name} must be a valid absolute URL.`);
    return;
  }
  if (parsed.protocol !== 'https:') {
    errors.push(`${name} must use https:// for production builds.`);
  }
  if (['localhost', '127.0.0.1', '0.0.0.0', '::1'].includes(parsed.hostname)) {
    errors.push(`${name} must not point to localhost or loopback.`);
  }
  if (isNonPublicHostname(parsed.hostname)) {
    errors.push(`${name} must not point to private, link-local, or unspecified IP addresses.`);
  }
  if (isPlaceholderHostname(parsed.hostname)) {
    errors.push(`${name} must not use example, test, invalid, or placeholder domains.`);
  }
}

function validateOtherServiceBaseURL(value) {
  if (!value) {
    return;
  }
  let parsed;
  try {
    parsed = JSON.parse(stripEnvBackticks(value));
  } catch {
    errors.push('VITE_OTHER_SERVICE_BASE_URL must be valid JSON for production builds.');
    return;
  }
  if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
    errors.push('VITE_OTHER_SERVICE_BASE_URL must be a JSON object.');
    return;
  }
  for (const [key, url] of Object.entries(parsed)) {
    validateURL(`VITE_OTHER_SERVICE_BASE_URL.${key}`, normalize(url), false);
  }
}

function readEnvFile(file) {
  if (!fs.existsSync(file)) {
    return {};
  }
  const out = {};
  const lines = fs.readFileSync(file, 'utf8').split(/\r?\n/);
  for (const rawLine of lines) {
    const line = rawLine.trim();
    if (!line || line.startsWith('#')) {
      continue;
    }
    const idx = line.indexOf('=');
    if (idx <= 0) {
      continue;
    }
    const key = line.slice(0, idx).trim();
    let value = line.slice(idx + 1).trim();
    if ((value.startsWith('"') && value.endsWith('"')) || (value.startsWith("'") && value.endsWith("'"))) {
      value = value.slice(1, -1);
    }
    out[key] = value;
  }
  return out;
}

function readEnvFileIfEnabled(file) {
  if (process.env.AI_XCX_SKIP_ENV_FILE === '1') {
    return {};
  }
  return readEnvFile(file);
}

function normalize(value) {
  return String(value ?? '').trim();
}

function stripEnvBackticks(value) {
  const trimmed = value.trim();
  if (trimmed.startsWith('`') && trimmed.endsWith('`')) {
    return trimmed.slice(1, -1).trim();
  }
  return trimmed;
}

function isPlaceholderHostname(hostname) {
  const host = hostname.toLowerCase().replace(/\.$/, '');
  return (
    host === 'example.com' ||
    host.endsWith('.example.com') ||
    host === 'example.net' ||
    host.endsWith('.example.net') ||
    host === 'example.org' ||
    host.endsWith('.example.org') ||
    host.endsWith('.test') ||
    host.endsWith('.invalid') ||
    host.includes('placeholder') ||
    host.includes('change-me')
  );
}

function isNonPublicHostname(hostname) {
  const host = hostname
    .toLowerCase()
    .replace(/^\[|\]$/g, '')
    .replace(/\.$/, '');
  return isNonPublicIPv4(host) || isNonPublicIPv6(host);
}

function isNonPublicIPv4(host) {
  const parts = host.split('.');
  if (parts.length !== 4 || parts.some(part => !/^\d+$/.test(part))) {
    return false;
  }
  const nums = parts.map(Number);
  if (nums.some(num => num < 0 || num > 255)) {
    return false;
  }
  const [a, b] = nums;
  return (
    a === 0 ||
    a === 10 ||
    a === 127 ||
    (a === 169 && b === 254) ||
    (a === 172 && b >= 16 && b <= 31) ||
    (a === 192 && b === 168)
  );
}

function isNonPublicIPv6(host) {
  if (!host.includes(':')) {
    return false;
  }
  return host === '::' || host === '::1' || host.startsWith('fe80:') || host.startsWith('fc') || host.startsWith('fd');
}
