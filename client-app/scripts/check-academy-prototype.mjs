import fs from 'node:fs';
import path from 'node:path';

const root = process.cwd();
const source = fs.readFileSync(path.join(root, 'src/pages/academy/academy.vue'), 'utf8');
const errors = [];

const required = [
	['nav title', '<xcx-nav title="教程中心" show-back />'],
	['academy hero', 'AI DESIGN ACADEMY'],
	['hero title', '从第一张图开始，把生成流程跑顺'],
	['lesson tool code type', 'toolCode: string'],
	['lesson prompt type', 'prompt: string'],
	['commerce lesson tool', "toolCode: 'commerce_set'"],
	['replicate lesson tool', "toolCode: 'replicate'"],
	['viral lesson tool', "toolCode: 'viral_video'"],
	['detail lesson tool', "toolCode: 'detail_a_plus'"],
	['lesson click handler', 'function startLesson(item: Lesson)'],
	['lesson navigation type', 'type=${item.type}'],
	['lesson navigation toolCode', 'toolCode=${encodeURIComponent(item.toolCode)}'],
	['lesson navigation prompt', 'prompt=${encodeURIComponent(item.prompt)}'],
	['workflow section', '推荐流程'],
	['quality banner', '已有图片不清晰？'],
	['quality navigation', "uni.navigateTo({ url: '/pages/quality/quality' })"],
];

for (const [label, snippet] of required) {
	if (!source.includes(snippet)) {
		errors.push(`academy missing ${label}: ${snippet}`);
	}
}

if (/prompt=\$\{encodeURIComponent\(item\.title\)\}/.test(source)) {
	errors.push('academy lessons must use explicit practice prompts instead of only passing the title');
}

if (!/const quickLessons: Lesson\[\] = \[[\s\S]*一句话生成电商主图[\s\S]*爆款图复刻工作流[\s\S]*真人感带货视频[\s\S]*详情页 A\+ 文案/.test(source)) {
	errors.push('academy quick lessons must keep the prototype four-task order');
}

for (const forbidden of ['class="status-bar"', 'class="fake-status"', 'class="battery"', 'class="signal"', '9:41', 'filter:', 'blur(', 'backdrop-filter', 'clip-path']) {
	if (source.includes(forbidden)) {
		errors.push(`academy page must not use fake/high-risk UI: ${forbidden}`);
	}
}

if (errors.length) {
	console.error('Academy prototype check failed:');
	for (const err of errors) console.error(`- ${err}`);
	process.exit(1);
}

console.log('Academy prototype check passed.');
