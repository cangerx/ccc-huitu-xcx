import { spawnSync } from 'node:child_process';

const cases = [
	{
		name: 'accepts public https api domain with mocks disabled',
		env: {
			VITE_API_BASE_URL: 'https://api.ai-xcx.localprod.com',
			VITE_ALLOW_MOCK_LOGIN: 'false',
			VITE_ALLOW_MOCK_PAY: 'false'
		},
		ok: true
	},
	{
		name: 'rejects missing api domain',
		env: {},
		ok: false,
		includes: 'VITE_API_BASE_URL is required'
	},
	{
		name: 'rejects private api host',
		env: {
			VITE_API_BASE_URL: 'https://172.16.0.2',
			VITE_ALLOW_MOCK_LOGIN: 'false',
			VITE_ALLOW_MOCK_PAY: 'false'
		},
		ok: false,
		includes: 'private, link-local, or unspecified'
	},
	{
		name: 'rejects placeholder domain',
		env: {
			VITE_API_BASE_URL: 'https://api.example.com',
			VITE_ALLOW_MOCK_LOGIN: 'false',
			VITE_ALLOW_MOCK_PAY: 'false'
		},
		ok: false,
		includes: 'placeholder domains'
	},
	{
		name: 'rejects enabled mock login',
		env: {
			VITE_API_BASE_URL: 'https://api.ai-xcx.localprod.com',
			VITE_ALLOW_MOCK_LOGIN: 'true',
			VITE_ALLOW_MOCK_PAY: 'false'
		},
		ok: false,
		includes: 'VITE_ALLOW_MOCK_LOGIN'
	},
	{
		name: 'rejects enabled mock pay',
		env: {
			VITE_API_BASE_URL: 'https://api.ai-xcx.localprod.com',
			VITE_ALLOW_MOCK_LOGIN: 'false',
			VITE_ALLOW_MOCK_PAY: 'true'
		},
		ok: false,
		includes: 'VITE_ALLOW_MOCK_PAY'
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
