import fs from 'node:fs';
import path from 'node:path';

const root = process.cwd();
const file = path.join(root, 'src/pages/quality/quality.vue');
const source = fs.readFileSync(file, 'utf8');
const api = fs.readFileSync(path.join(root, 'src/api/quality.ts'), 'utf8');
const tasks = fs.readFileSync(path.join(root, 'src/pages/quality/tasks.vue'), 'utf8');
const errors = [];

const requiredSnippets = [
	['top nav title', '<xcx-nav title="画质修复" show-back>'],
	['history entry', '最近任务'],
	['history navigation', "uni.navigateTo({ url: '/pages/quality/tasks' })"],
	['before label', '修复前'],
	['after label', '修复后'],
	['comparison preview', 'class="preview"'],
	['split divider', 'class="divider"'],
	['scene detail layers', 'class="quality-scene scene-left"'],
	['moss detail', 'class="moss moss-a"'],
	['stone detail', 'class="stone stone-a"'],
	['flower detail', 'class="flower flower-a"'],
	['leaf detail', 'class="leaf leaf-a"'],
	['source media side', 'class="media media-left"'],
	['result media side', 'class="media media-right"'],
	['static video while help sheet open', 'class="media-node media-video-static"'],
	['bottle spray detail', 'class="spray"'],
	['bottle glass highlight', 'class="glass-highlight"'],
	['bottle inner liquid', 'class="inner-liquid"'],
	['summary text', '视频图片都能修，拯救渣画质'],
	['result save action', 'saveResult'],
	['download image result', 'uni.downloadFile'],
	['save image to album', 'uni.saveImageToPhotosAlbum'],
	['common section', '通用'],
	['common mode hd', "label: '高清'"],
	['common mode uhd', "label: '超清'"],
	['common mode ai uhd', "label: 'AI超清'"],
	['scene section', '场景'],
	['scene portrait', "label: '人像增强'"],
	['scene product', "label: '商品超清'"],
	['scene text', "label: '文字增强'"],
	['css portrait icon kind', "iconKind: 'portrait'"],
	['css product icon kind', "iconKind: 'product'"],
	['css portrait icon', '.mode-kind-portrait::before'],
	['css product icon', '.mode-kind-product::before'],
	['help sheet state', 'showHelpSheet'],
	['help dot click', '@click="openHelpSheet"'],
	['help sheet mask', 'class="help-mask"'],
	['help sheet title', '画质修复说明'],
	['help sheet touch lock', '@touchmove.stop.prevent @tap="closeHelpSheet"'],
	['help sheet close handler', 'closeHelpSheet'],
	['help sheet confirm', '知道了'],
	['fixed bottom action', 'class="bottom-action"'],
	['import media button', '导入图片/视频'],
	['image and video chooser', "mediaType: ['image', 'video']"],
	['upload task submission', 'apiSubmitQualityTask'],
	['poll quality task', 'pollQualityTask'],
	['long polling timeout guard', 'isQualityPollTimeout'],
	['long running status hint', 'statusHint'],
	['background processing state', 'taskStillProcessing'],
	['background processing card', 'class="pending-card"'],
	['background task copy', '任务已在后台继续处理'],
	['background history action', '查看最近任务']
];

const tasksRequired = [
	['tasks nav title', 'title="最近任务"'],
	['tasks empty action state', 'errorText'],
	['tasks retry action', 'function retryLoad()'],
	['tasks go repair action', 'function goRepair()'],
	['tasks go repair navigation', "uni.redirectTo({ url: '/pages/quality/quality' })"],
	['tasks empty illustration', 'class="state-illu empty-illu"'],
	['tasks empty primary action', '去修复'],
	['tasks empty refresh action', '刷新'],
	['tasks no result feedback', '暂无结果'],
	['tasks video copy feedback', '视频地址已复制']
];

for (const [label, snippet] of requiredSnippets) {
	if (!source.includes(snippet)) {
		errors.push(`missing ${label}: ${snippet}`);
	}
}

for (const [label, snippet] of tasksRequired) {
	if (!tasks.includes(snippet)) {
		errors.push(`quality tasks missing ${label}: ${snippet}`);
	}
}

const forbiddenSnippets = [
	'filter:',
	'blur(',
	'backdrop-filter',
	'class="status-bar"',
	'class="fake-status"',
	'9:41'
];

for (const snippet of forbiddenSnippets) {
	if (source.includes(snippet)) {
		errors.push(`quality page must not use high-risk or fake status UI: ${snippet}`);
	}
	if (tasks.includes(snippet)) {
		errors.push(`quality tasks page must not use high-risk or fake status UI: ${snippet}`);
	}
}

for (const forbidden of ["icon: '☺'", "icon: '▣'"]) {
	if (source.includes(forbidden)) {
		errors.push(`quality mode icons must be CSS-drawn instead of fragile font glyphs: ${forbidden}`);
	}
}

if (!/const commonModes:[\s\S]*高清[\s\S]*超清[\s\S]*AI超清/.test(source)) {
	errors.push('quality common mode order must match prototype');
}

if (!/const sceneModes:[\s\S]*人像增强[\s\S]*商品超清[\s\S]*文字增强/.test(source)) {
	errors.push('quality scene mode order must match prototype');
}

if (!/\.preview\s*\{[\s\S]*height:\s*586rpx[\s\S]*border-radius:\s*18rpx/.test(source)) {
	errors.push('quality preview must keep stable large comparison dimensions');
}

if (!/\.task-pill\s*\{[\s\S]*height:\s*60rpx[\s\S]*padding:\s*0[\s\S]*background:\s*transparent/.test(source)) {
	errors.push('quality recent task entry must stay as prototype text link without a gray pill background');
}

if (!/\.task-arrow\s*\{[\s\S]*width:\s*13rpx[\s\S]*height:\s*13rpx[\s\S]*border-right:\s*4rpx solid #20242b[\s\S]*border-top:\s*4rpx solid #20242b/.test(source)) {
	errors.push('quality recent task arrow must remain a CSS chevron at prototype scale');
}

if (!/\.bottle\s*\{[\s\S]*top:\s*104rpx[\s\S]*width:\s*150rpx[\s\S]*height:\s*316rpx/.test(source)) {
	errors.push('quality comparison bottle must stay vertically centered like the prototype preview');
}

if (!/\.before,[\s\S]*\.after\s*\{[\s\S]*bottom:\s*32rpx[\s\S]*font-size:\s*42rpx/.test(source)) {
	errors.push('quality before/after labels must stay near the bottom of the preview at prototype size');
}

if (!/\.before\s*\{[\s\S]*left:\s*244rpx[\s\S]*transform:\s*translateX\(-50%\)[\s\S]*\}\s*\.after\s*\{[\s\S]*right:\s*240rpx[\s\S]*transform:\s*translateX\(50%\)/.test(source)) {
	errors.push('quality before/after labels must stay centered in each half of the preview');
}

if (!/\.section-title\s*\{[\s\S]*font-size:\s*30rpx[\s\S]*font-weight:\s*500/.test(source)) {
	errors.push('quality section title typography must match the compact prototype labels');
}

if (!/\.help-dot\s*\{[\s\S]*width:\s*38rpx[\s\S]*height:\s*38rpx[\s\S]*border:\s*3rpx solid #b6b8bf/.test(source)) {
	errors.push('quality help dot must remain compact like the prototype');
}

if (!/\.mode-grid\s*\{[\s\S]*margin-left:\s*-6rpx[\s\S]*margin-right:\s*-6rpx[\s\S]*column-gap:\s*22rpx/.test(source)) {
	errors.push('quality mode grid must preserve prototype card width and side gutters');
}

if (!/\.mode-card\s*\{[\s\S]*height:\s*146rpx[\s\S]*border-radius:\s*18rpx/.test(source)) {
	errors.push('quality mode cards must keep prototype 3-column card height');
}

if (!/\.scene-title\s*\{[\s\S]*margin-top:\s*34rpx[\s\S]*margin-left:\s*-6rpx/.test(source)) {
	errors.push('quality scene section must keep the compact vertical rhythm from the prototype');
}

if (!/\.primary-btn\s*\{[\s\S]*height:\s*90rpx[\s\S]*line-height:\s*90rpx[\s\S]*border-radius:\s*18rpx/.test(source)) {
	errors.push('quality primary import button must match prototype height and radius');
}

if (!/\.quality-scene\s*\{[\s\S]*pointer-events:\s*none[\s\S]*z-index:\s*1/.test(source)) {
	errors.push('quality prototype scene detail layers must stay light and non-interactive');
}

if (!/\.body\s*\{[\s\S]*\.glass-highlight[\s\S]*\.inner-liquid/s.test(source)) {
	errors.push('quality bottle must include glass highlight and inner liquid details from prototype');
}

if (!/\.bottom-action\s*\{[\s\S]*position:\s*fixed[\s\S]*bottom:\s*0/.test(source)) {
	errors.push('quality bottom action must stay fixed at the bottom');
}

if (!/function openHelpSheet\(\)[\s\S]*showHelpSheet\.value = true/.test(source)) {
	errors.push('quality help icon must open a real help sheet');
}

if (!/function closeHelpSheet\(\)[\s\S]*showHelpSheet\.value = false/.test(source)) {
	errors.push('quality help sheet must have a close handler');
}

if (!/let helpCloseLocked = false[\s\S]*function closeHelpSheet\(\)[\s\S]*if \(helpCloseLocked\) return[\s\S]*setTimeout\(\(\) => \{[\s\S]*helpCloseLocked = false[\s\S]*\}, 120\)/.test(source)) {
	errors.push('quality help sheet close handler must debounce touchend/tap double fires');
}

if (!/function saveResult\(\)[\s\S]*if \(mediaType\.value === 'image'\)[\s\S]*uni\.downloadFile\(\{[\s\S]*uni\.saveImageToPhotosAlbum\(\{[\s\S]*filePath: download\.tempFilePath[\s\S]*uni\.setClipboardData[\s\S]*视频地址已复制/.test(source)) {
	errors.push('quality save result must save image results to album and fall back to copying the URL for failures/videos');
}

if (!/function updateRunningStatus\(task: QualityTask, meta: QualityPollMeta\)[\s\S]*任务排队中 \$\{taskElapsedText\.value\}[\s\S]*AI 正在修复画质 \$\{taskElapsedText\.value\}[\s\S]*meta\.longRunning/.test(source)) {
	errors.push('quality long-running polling must show elapsed time and long-running hints');
}

if (!/isQualityPollTimeout\(e\)[\s\S]*taskStillProcessing\.value = true[\s\S]*statusText\.value = '任务仍在处理中'[\s\S]*openHistory/.test(source)) {
	errors.push('quality timeout handling must keep the task and guide users to recent tasks');
}

if (!/\.pending-card\s*\{[\s\S]*border-radius:\s*18rpx[\s\S]*display:\s*flex[\s\S]*\.pending-btn/.test(source)) {
	errors.push('quality background processing card must be styled and include an action button');
}

if (!/export interface QualityPollMeta[\s\S]*elapsedMs[\s\S]*longRunning[\s\S]*export type QualityPollTimeoutError[\s\S]*QUALITY_POLL_TIMEOUT[\s\S]*maxMs = 180000[\s\S]*nextQualityPollInterval[\s\S]*createQualityPollTimeoutError/.test(api)) {
	errors.push('quality API polling must expose long-running metadata and typed timeout errors');
}

if (!/v-if="showHelpSheet"[\s\S]*class="help-mask"[\s\S]*@touchmove\.stop\.prevent[\s\S]*@tap="closeHelpSheet"[\s\S]*class="help-sheet"[\s\S]*@touchmove\.stop[\s\S]*@tap\.stop/.test(source)) {
	errors.push('quality help sheet must isolate touches and block background scroll');
}

if (!/<video v-else-if="!showHelpSheet"[\s\S]*<view v-else class="media-node media-video-static"/.test(source)) {
	errors.push('quality help sheet must remove native video nodes while open to avoid video click-through over the bottom sheet');
}

if (!/<view v-if="!showHelpSheet" class="bottom-action">/.test(source)) {
	errors.push('quality bottom import action must hide while help sheet is open to avoid click-through');
}

if (!/function goRepair\(\)[\s\S]*uni\.redirectTo\(\{ url: '\/pages\/quality\/quality' \}\)/.test(tasks)) {
	errors.push('quality tasks empty state must navigate back to repair page without leaving a dead empty page');
}

if (!/v-else-if="empty"[\s\S]*class="state-illu empty-illu"[\s\S]*state-title[\s\S]*state-desc[\s\S]*@click="goRepair"[\s\S]*@click="retryLoad"/.test(tasks)) {
	errors.push('quality tasks empty state must render an illustration, helpful copy and repair/refresh actions');
}

if (!/function preview\(task: QualityTask\)[\s\S]*!task\.resultUrl[\s\S]*uni\.showToast[\s\S]*视频地址已复制[\s\S]*uni\.previewImage/.test(tasks)) {
	errors.push('quality task preview must handle pending/failed/video/image states with real feedback');
}

if (errors.length) {
	console.error('Quality prototype check failed:');
	for (const err of errors) {
		console.error(`- ${err}`);
	}
	process.exit(1);
}

console.log('Quality prototype check passed.');
