import fs from 'node:fs';
import path from 'node:path';

const root = process.cwd();
const env = {
	...readEnvFileIfEnabled(path.join(root, '.env')),
	...readEnvFileIfEnabled(path.join(root, '.env.production')),
	...process.env
};

const apiBaseURL = normalize(env.VITE_API_BASE_URL);
const allowMockLogin = normalize(env.VITE_ALLOW_MOCK_LOGIN);
const allowMockPay = normalize(env.VITE_ALLOW_MOCK_PAY);
const errors = [];

if (!apiBaseURL) {
	errors.push('VITE_API_BASE_URL is required for production builds.');
} else {
	let parsed;
	try {
		parsed = new URL(apiBaseURL);
	} catch {
		errors.push('VITE_API_BASE_URL must be a valid absolute URL.');
	}
	if (parsed) {
		if (parsed.protocol !== 'https:') {
			errors.push('VITE_API_BASE_URL must use https:// for production builds.');
		}
		if (['localhost', '127.0.0.1', '0.0.0.0', '::1'].includes(parsed.hostname)) {
			errors.push('VITE_API_BASE_URL must not point to localhost or loopback.');
		}
		if (isNonPublicHostname(parsed.hostname)) {
			errors.push('VITE_API_BASE_URL must not point to private, link-local, or unspecified IP addresses.');
		}
		if (isPlaceholderHostname(parsed.hostname)) {
			errors.push('VITE_API_BASE_URL must not use example, test, invalid, or placeholder domains.');
		}
	}
}

if (allowMockLogin === 'true') {
	errors.push('VITE_ALLOW_MOCK_LOGIN must not be true for production builds.');
}
if (allowMockPay === 'true') {
	errors.push('VITE_ALLOW_MOCK_PAY must not be true for production builds.');
}

if (errors.length > 0) {
	console.error('Production environment check failed:');
	for (const err of errors) {
		console.error(`- ${err}`);
	}
	console.error('\nSet these in client-app/.env.production or the shell before running build:*.');
	process.exit(1);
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
		if (
			(value.startsWith('"') && value.endsWith('"')) ||
			(value.startsWith("'") && value.endsWith("'"))
		) {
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
	const host = hostname.toLowerCase().replace(/^\[|\]$/g, '').replace(/\.$/, '');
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
	return (
		host === '::' ||
		host === '::1' ||
		host.startsWith('fe80:') ||
		host.startsWith('fc') ||
		host.startsWith('fd')
	);
}
