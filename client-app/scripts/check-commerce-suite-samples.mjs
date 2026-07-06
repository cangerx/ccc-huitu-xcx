import fs from 'node:fs';
import path from 'node:path';

const root = process.cwd();
const sampleSource = fs.readFileSync(path.join(root, 'src/components/commerce-suite-form/commerce-suite-samples.ts'), 'utf8');
const formSource = fs.readFileSync(path.join(root, 'src/components/commerce-suite-form/commerce-suite-form.vue'), 'utf8');
const errors = [];

const expectedPlatforms = ['淘宝/天猫', '1688', '京东', '拼多多', '抖音小店', '小红书商城', 'Amazon', 'Temu', 'Shopify'];
const requiredFields = ['productName', 'sellingPoints', 'audience', 'scenario', 'specs', 'bannedWords'];
const platformRequiredStructure = {
	'淘宝/天猫': ['white', 'scene', 'selling', 'detail'],
	'1688': ['white', 'factory', 'detail', 'spec', 'scene'],
	'京东': ['white', 'selling', 'detail', 'scene'],
	'拼多多': ['white', 'selling', 'scene', 'detail'],
	'抖音小店': ['white', 'scene', 'selling', 'detail'],
	'小红书商城': ['white', 'scene', 'selling', 'detail'],
	Amazon: ['white', 'scene', 'selling', 'detail'],
	Temu: ['white', 'scene', 'selling', 'detail'],
	Shopify: ['hero', 'scene', 'selling', 'detail']
};
const requiredLabels = ['产品名称', '核心卖点', '适用人群', '期望场景', '具体参数', '禁用词'];

function assertContains(source, needle, message) {
	if (!source.includes(needle)) errors.push(message);
}

assertContains(formSource, "commerceRegressionSamples", 'commerce form must import regression samples');
assertContains(formSource, "formatCommerceSampleContent(sample)", 'sample apply must format structured sample content');
assertContains(formSource, "sample.expected.outputCount", 'sample cards must show expected output count');
assertContains(formSource, "sample.expected.primaryChecks[0]", 'sample cards must show a primary regression check');

for (const platform of expectedPlatforms) {
	assertContains(sampleSource, `platform: '${platform}'`, `sample set must cover platform ${platform}`);
}

for (const field of requiredFields) {
	assertContains(sampleSource, `${field}:`, `sample briefs must include field ${field}`);
}

const sampleBlocks = [...sampleSource.matchAll(/\{\n\t\tkey: '([^']+)'[\s\S]*?\n\t\},/g)].map(match => match[0]);
if (sampleBlocks.length < expectedPlatforms.length) {
	errors.push(`expected at least ${expectedPlatforms.length} samples, got ${sampleBlocks.length}`);
}

const seenKeys = new Set();
const seenPlatforms = new Set();
for (const block of sampleBlocks) {
	const key = /key: '([^']+)'/.exec(block)?.[1] || '';
	const platform = /platform: '([^']+)'/.exec(block)?.[1] || '';
	if (!key) errors.push('sample key is missing');
	if (seenKeys.has(key)) errors.push(`duplicate sample key ${key}`);
	seenKeys.add(key);
	seenPlatforms.add(platform);

	for (const field of requiredFields) {
		if (!new RegExp(`${field}: '[^']{4,}'`).test(block)) {
			errors.push(`sample ${key} must provide non-empty ${field}`);
		}
	}

	const outputCount = Number(/outputCount: (\d+)/.exec(block)?.[1] || 0);
	if (outputCount < 7) {
		errors.push(`sample ${key} outputCount must be at least 7`);
	}

	const structureKeys = /structureKeys: \[([^\]]+)\]/.exec(block)?.[1] || '';
	for (const category of platformRequiredStructure[platform] || []) {
		if (!structureKeys.includes(`'${category}'`)) {
			errors.push(`sample ${key} expected structure must include ${category} for ${platform}`);
		}
	}

	const primaryChecks = [...block.matchAll(/primaryChecks: \[([^\]]+)\]/g)][0]?.[1] || '';
	const avoidChecks = [...block.matchAll(/avoidChecks: \[([^\]]+)\]/g)][0]?.[1] || '';
	if ((primaryChecks.match(/'/g) || []).length < 6) {
		errors.push(`sample ${key} must include at least 3 primary checks`);
	}
	if ((avoidChecks.match(/'/g) || []).length < 6) {
		errors.push(`sample ${key} must include at least 3 avoid checks`);
	}
}

for (const platform of expectedPlatforms) {
	if (!seenPlatforms.has(platform)) {
		errors.push(`sample blocks did not parse platform ${platform}`);
	}
}

for (const label of requiredLabels) {
	if (!sampleSource.includes(`'${label}'`)) {
		errors.push(`formatCommerceSampleContent labels must include ${label}`);
	}
}

if (!/export function formatCommerceSampleContent\(sample: CommerceSampleBrief\)[\s\S]*commerceSampleFieldLabels\[key\][\s\S]*sample\.brief\[key\]/.test(sampleSource)) {
	errors.push('formatCommerceSampleContent must preserve structured labels and values used by AI writing');
}

if (errors.length) {
	console.error(errors.map(item => `- ${item}`).join('\n'));
	process.exit(1);
}

console.log(`Commerce suite sample check passed: ${sampleBlocks.length} samples across ${seenPlatforms.size} platforms.`);
