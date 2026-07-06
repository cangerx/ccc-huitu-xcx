import fs from 'node:fs';
import path from 'node:path';

const root = process.cwd();
const scanRoots = ['src/pages', 'src/components'];
const scannedExtensions = new Set(['.vue', '.ts', '.js', '.scss']);
const forbiddenGlyphs = [
	'‹', '›', '↶', '↷', '×',
	'⌕', '◌', '⌫', '▧', '▣', '▤', '◎', '♙', '⌁', '⌬', '☆', '♢', '●', '◆', '▦', '▾', '⌄', '⌃', '☺', '□', '◉', '✎', '⊞', '⚛', '✨', '🪙', '😯', '🔥'
];
const highRiskCss = ['filter:', 'blur(', 'backdrop-filter', 'clip-path'];
const fakeStatus = ['class="status-bar"', 'class="fake-status"', 'class="battery"', 'class="signal"', '9:41'];
const errors = [];

for (const relativeRoot of scanRoots) {
	const absoluteRoot = path.join(root, relativeRoot);
	for (const file of listFiles(absoluteRoot)) {
		const relative = path.relative(root, file);
		const source = fs.readFileSync(file, 'utf8');
		for (const glyph of forbiddenGlyphs) {
			if (source.includes(glyph)) {
				errors.push(`${relative} contains fragile font glyph icon: ${glyph}`);
			}
		}
		for (const snippet of highRiskCss) {
			if (source.includes(snippet)) {
				errors.push(`${relative} contains high-risk miniapp CSS: ${snippet}`);
			}
		}
		for (const snippet of fakeStatus) {
			if (source.includes(snippet)) {
				errors.push(`${relative} contains fake system status UI: ${snippet}`);
			}
		}
	}
}

const nav = read('src/components/xcx-nav/xcx-nav.vue');
if (nav.includes('<text class="back-icon">') || !nav.includes('<view class="back-icon"></view>')) {
	errors.push('xcx-nav back icon must be CSS-drawn, not a text glyph');
}
if (!/\.back-icon\s*\{[\s\S]*border-left:\s*5rpx solid currentColor[\s\S]*border-bottom:\s*5rpx solid currentColor[\s\S]*rotate\(45deg\)/.test(nav)) {
	errors.push('xcx-nav back icon must use a CSS chevron shape');
}

const home = read('src/pages/home/home.vue');
if (home.includes('<text class="toolbar">') || !home.includes('class="toolbar"><view class="tool-back"></view><view class="tool-undo"></view><view class="tool-redo"></view>')) {
	errors.push('home write poster toolbar must be CSS-drawn instead of text arrows');
}
for (const cls of ['.tool-back::before', '.tool-undo::before', '.tool-redo::before']) {
	if (!home.includes(cls)) {
		errors.push(`home write poster toolbar missing CSS icon layer: ${cls}`);
	}
}

const quality = read('src/pages/quality/quality.vue');
if (quality.includes('<text class="task-arrow">') || !quality.includes('<view class="task-arrow"></view>')) {
	errors.push('quality recent-tasks arrow must be CSS-drawn instead of a text glyph');
}
if (!/\.task-arrow\s*\{[\s\S]*border-right:\s*4rpx solid #20242b[\s\S]*border-top:\s*4rpx solid #20242b[\s\S]*rotate\(45deg\)/.test(quality)) {
	errors.push('quality recent-tasks arrow must use a CSS chevron shape');
}

const vip = read('src/pages/vip/vip.vue');
if (vip.includes('<text class="change">更换') || !vip.includes('class="change-arrow"')) {
	errors.push('vip payment change arrow must be CSS-drawn instead of an inline text glyph');
}

const tabbar = read('src/components/xcx-tabbar/xcx-tabbar.vue');
if (tabbar.includes('@click.stop="switchPage') || !tabbar.includes('@tap.stop="switchPage(item)"')) {
	errors.push('custom tabbar items must use mp-weixin tap events for stable bottom navigation');
}
if (!/function switchPage\(item: TabItem\)[\s\S]*uni\.reLaunch\(\{[\s\S]*url: item\.url/.test(tabbar)) {
	errors.push('custom tabbar must use reLaunch for main-tab navigation instead of native tabBar/switchTab');
}
if (tabbar.includes('switchTab')) {
	errors.push('custom tabbar must not call switchTab because native tabBar is intentionally removed');
}

const closeIconFiles = [
	'src/pages/canvas/canvas.vue',
	'src/pages/feedback/feedback.vue',
	'src/pages/home/home.vue',
	'src/pages/invite/invite.vue',
	'src/pages/quality/quality.vue',
	'src/pages/tool-intro/aigenerate.vue',
	'src/pages/tools/tools.vue',
	'src/pages/vip/vip.vue',
	'src/components/xcx-vip-promo/xcx-vip-promo.vue'
];

for (const relative of closeIconFiles) {
	const source = read(relative);
	if (!source.includes('xcx-close-icon')) {
		errors.push(`${relative} must reuse xcx-close-icon for close/remove controls`);
	}
}

const sharedCloseIcon = read('src/components/xcx-close-icon/xcx-close-icon.vue');
for (const relative of ['src/components/xcx-bottom-sheet/xcx-bottom-sheet.vue', 'src/components/xcx-asset-picker/xcx-asset-picker.vue']) {
	const source = read(relative);
	if (!source.includes('xcx-close-icon')) {
		errors.push(`${relative} must reuse xcx-close-icon for close/remove controls`);
	}
}
if (!read('src/pages/settings/settings.vue').includes('xcx-bottom-sheet')) {
	errors.push('src/pages/settings/settings.vue must reuse xcx-bottom-sheet, which provides the shared close icon');
}
if (!/\.close-icon\s*\{[\s\S]*color:\s*currentColor[\s\S]*display:\s*block/.test(sharedCloseIcon)) {
	errors.push('xcx-close-icon must be CSS-drawn and inherit currentColor');
}
if (!/\.close-icon::before,[\s\S]*\.close-icon::after\s*\{[\s\S]*background:\s*currentColor/.test(sharedCloseIcon)) {
	errors.push('xcx-close-icon must draw both strokes with pseudo elements');
}


for (const relativeRoot of scanRoots) {
	const absoluteRoot = path.join(root, relativeRoot);
	for (const file of listFiles(absoluteRoot)) {
		const relative = path.relative(root, file);
		const source = fs.readFileSync(file, 'utf8');
		const tags = source.match(/<[^>]+>/g) || [];
		for (const tag of tags) {
			if (tag.includes('@touchmove.stop.prevent') && tag.includes('@tap=') && /mask|sheet-mask/.test(tag) && !tag.includes('@touchend.stop.prevent')) {
				errors.push(`${relative} sheet/mask close tag must add @touchend.stop.prevent fallback for mp-weixin tap stability: ${tag.slice(0, 140)}`);
			}
			if (tag.includes('@touchmove.stop') && tag.includes('@tap.stop') && /sheet|panel|mask/.test(tag) && !tag.includes('@touchend.stop')) {
				errors.push(`${relative} sheet/panel isolation tag must stop touchend to avoid close-tap leakage: ${tag.slice(0, 140)}`);
			}
			const closeTap = tag.match(/@tap\.stop="([^"]*(?:close|Visible\s*=\s*false|continueFeedback)[^"]*)"/);
			if (closeTap && !tag.includes(`@touchend.stop.prevent="${closeTap[1]}"`)) {
				errors.push(`${relative} close control must add matching @touchend.stop.prevent fallback: ${tag.slice(0, 140)}`);
			}
		}
	}
}

if (errors.length) {
	console.error('UI icon quality check failed:');
	for (const err of errors) console.error(`- ${err}`);
	process.exit(1);
}

console.log('UI icon quality check passed.');

function read(relative) {
	return fs.readFileSync(path.join(root, relative), 'utf8');
}

function listFiles(dir) {
	if (!fs.existsSync(dir)) return [];
	const out = [];
	for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
		const file = path.join(dir, entry.name);
		if (entry.isDirectory()) {
			out.push(...listFiles(file));
			continue;
		}
		if (entry.isFile() && scannedExtensions.has(path.extname(entry.name))) {
			out.push(file);
		}
	}
	return out.sort();
}
