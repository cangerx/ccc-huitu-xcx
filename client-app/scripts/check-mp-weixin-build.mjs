import fs from 'node:fs';
import path from 'node:path';

const root = process.cwd();
const sourcePath = path.join(root, 'src/pages.json');
const buildRoot = path.join(root, 'dist/build/mp-weixin');
const buildPath = path.join(buildRoot, 'app.json');
const configBuildPath = path.join(buildRoot, 'utils/config.js');
const requiredPages = [
	'pages/home/home',
	'pages/tools/tools',
	'pages/templates/templates',
	'pages/template/detail',
	'pages/template/editor',
	'pages/profile/profile',
	'pages/canvas/canvas',
	'pages/tool-intro/aigenerate',
	'pages/tool-intro/aplus-intro',
	'pages/tool-intro/commerce-set'
];
const scannedExtensions = new Set(['.js', '.json', '.wxml', '.wxss']);
const forbiddenArtifactPatterns = [
	{
		pattern: /(?:https?:)?\/\/(?:localhost|127\.0\.0\.1|0\.0\.0\.0|\[?::1\]?)(?::\d+)?/i,
		message: 'contains localhost or loopback URL'
	},
	{
		pattern: /https?:\/\/(?:10\.\d{1,3}\.\d{1,3}\.\d{1,3}|172\.(?:1[6-9]|2\d|3[01])\.\d{1,3}\.\d{1,3}|192\.168\.\d{1,3}\.\d{1,3})(?::\d+)?/i,
		message: 'contains private network URL'
	},
	{
		pattern: /https?:\/\/[^"'`\s]*example\.(?:com|net|org)\b/i,
		message: 'contains placeholder example domain'
	},
	{
		pattern: /\blocal_preview\b/,
		message: 'contains local preview login placeholder'
	},
	{
		pattern: /\/mock-pay\b/,
		message: 'contains mock payment endpoint'
	}
];

const errors = [];

const source = readJSON(sourcePath, 'src/pages.json');
const built = readJSON(buildPath, 'dist/build/mp-weixin/app.json');

if (source && built) {
	const sourcePages = extractSourcePages(source);
	const builtPages = Array.isArray(built.pages) ? built.pages : [];
	comparePageSets(sourcePages, builtPages);
	for (const page of requiredPages) {
		if (!builtPages.includes(page)) {
			errors.push(`built app.json is missing required page: ${page}`);
		}
	}
	if ('tabBar' in built) {
		errors.push('built app.json must not contain native tabBar; custom xcx-tabbar is used');
	}
	if (built.lazyCodeLoading !== 'requiredComponents') {
		errors.push('built app.json lazyCodeLoading must be requiredComponents');
	}
}

checkRuntimeConfig();
scanBuildArtifacts();
scanDuplicateWxmlAttributes();

if (errors.length) {
	console.error('Weixin miniapp build check failed:');
	for (const err of errors) {
		console.error(`- ${err}`);
	}
	process.exit(1);
}

console.log('Weixin miniapp build check passed.');

function readJSON(file, label) {
	if (!fs.existsSync(file)) {
		errors.push(`${label} not found. Run npx uni build -p mp-weixin first.`);
		return null;
	}
	try {
		return JSON.parse(fs.readFileSync(file, 'utf8'));
	} catch (err) {
		errors.push(`${label} is not valid JSON: ${err.message}`);
		return null;
	}
}

function checkRuntimeConfig() {
	if (!fs.existsSync(configBuildPath)) {
		errors.push('dist/build/mp-weixin/utils/config.js not found. Run npx uni build -p mp-weixin first.');
		return;
	}
	const content = fs.readFileSync(configBuildPath, 'utf8');
	const truthyMockFlag = content.match(/ALLOW_MOCK_(?:LOGIN|PAY)\s*=\s*(?:!0|true)\b/);
	if (truthyMockFlag) {
		errors.push(`built utils/config.js must not enable ${truthyMockFlag[0]}`);
	}
}

function scanBuildArtifacts() {
	if (!fs.existsSync(buildRoot)) {
		errors.push('dist/build/mp-weixin not found. Run npx uni build -p mp-weixin first.');
		return;
	}
	for (const file of listArtifactFiles(buildRoot)) {
		const relative = path.relative(root, file);
		const content = fs.readFileSync(file, 'utf8');
		for (const item of forbiddenArtifactPatterns) {
			if (item.pattern.test(content)) {
				errors.push(`${relative} ${item.message}`);
			}
		}
	}
}


function scanDuplicateWxmlAttributes() {
	if (!fs.existsSync(buildRoot)) return;
	for (const file of listArtifactFiles(buildRoot).filter(item => path.extname(item) === '.wxml')) {
		const relative = path.relative(root, file);
		const content = fs.readFileSync(file, 'utf8');
		const tags = content.match(/<[^>]+>/g) || [];
		for (const tag of tags) {
			const counts = new Map();
			const attrMatches = tag.matchAll(/\s([:@\w-]+)=/g);
			for (const match of attrMatches) {
				const attr = match[1];
				counts.set(attr, (counts.get(attr) || 0) + 1);
			}
			for (const [attr, count] of counts) {
				if (count > 1) {
					errors.push(`${relative} contains duplicate WXML attribute ${attr}; avoid mixing tap/click handlers on the same node`);
				}
			}
		}
	}
}

function listArtifactFiles(dir) {
	const files = [];
	for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
		const file = path.join(dir, entry.name);
		if (entry.isDirectory()) {
			files.push(...listArtifactFiles(file));
			continue;
		}
		if (entry.isFile() && scannedExtensions.has(path.extname(entry.name))) {
			files.push(file);
		}
	}
	return files.sort();
}

function extractSourcePages(source) {
	if (!Array.isArray(source.pages)) {
		errors.push('src/pages.json pages must be an array');
		return [];
	}
	return source.pages.map((item) => item?.path).filter(Boolean);
}

function comparePageSets(sourcePages, builtPages) {
	const sourceSet = new Set(sourcePages);
	const builtSet = new Set(builtPages);
	for (const page of sourcePages) {
		if (!builtSet.has(page)) {
			errors.push(`built app.json is missing source page: ${page}`);
		}
	}
	for (const page of builtPages) {
		if (!sourceSet.has(page)) {
			errors.push(`built app.json contains unknown page: ${page}`);
		}
	}
}
