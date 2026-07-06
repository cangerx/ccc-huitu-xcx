import fs from 'node:fs';
import path from 'node:path';

const root = process.cwd();
const read = relative => fs.readFileSync(path.join(root, relative), 'utf8');
const feedback = read('src/pages/feedback/feedback.vue');
const invite = read('src/pages/invite/invite.vue');
const errors = [];

const feedbackRequired = [
	['feedback type union', "type FeedbackType = 'bug' | 'experience' | 'billing' | 'idea'"],
	['feedback type cards', 'const feedbackTypes: Array'],
	['feedback quick issues', 'const quickIssues = ['],
	['feedback active type label', 'const activeTypeLabel = computed'],
	['feedback submit state', 'const canSubmit = computed'],
	['feedback sheet lock', 'const sheetOpen = computed'],
	['feedback type select action', 'function selectType(type: FeedbackType)'],
	['feedback quick issue action', 'function applyQuickIssue(text: string)'],
	['feedback typed submit', 'apiSubmitFeedback(`【${activeTypeLabel.value}】${content.value.trim()}`'],
	['feedback page sheet class', "'sheet-open': sheetOpen"],
	['feedback static textarea', 'class="textarea textarea-static"'],
	['feedback static input', 'class="input input-static"'],
	['feedback success sheet state', 'showSuccessSheet.value = true'],
	['feedback upload busy guard', '图片上传中，请稍候'],
	['feedback upload max guard', '最多添加3张截图'],
	['feedback hero card', 'class="hero-card"'],
	['feedback type grid', 'class="type-grid"'],
	['feedback quick chips', 'class="quick-row"'],
	['feedback success mask', 'class="feedback-success-mask"'],
	['feedback success id', "编号 #{{ submittedRecord?.id || '-' }}"],
	['feedback continue action', 'function continueFeedback()'],
	['feedback home action', "uni.reLaunch({ url: '/pages/home/home' })"]
];

const inviteRequired = [
	['invite share imports', 'onShareAppMessage'],
	['invite onload code', 'onLoad((query) =>'],
	['invite reward text', 'const rewardText = computed'],
	['invite share text', 'const shareText = computed'],
	['invite progress computed', 'const inviteProgress = computed'],
	['invite share path', 'const sharePath = computed'],
	['invite sheet lock', 'const sheetOpen = computed'],
	['invite static input while sheet', 'class="input input-static"'],
	['invite share handler', 'onShareAppMessage(() => ({'],
	['invite copy code toast', '邀请码已复制'],
	['invite copy share text', 'function copyShareText()'],
	['invite rule sheet actions', 'function openRuleSheet()'],
	['invite poster actions', 'function openPoster()'],
	['invite poster save feedback', '长按海报可保存分享'],
	['invite nav rule entry', 'class="rule-entry"'],
	['invite gift illustration', 'class="gift-illu"'],
	['invite progress block', 'class="progress-block"'],
	['invite share buttons', 'class="share-actions"'],
	['invite wechat share', 'open-type="share"'],
	['invite rule mask', 'v-if="showRuleSheet"'],
	['invite poster mask', 'v-if="sharePosterVisible"'],
	['invite poster code', 'class="poster-code"']
];

for (const [label, snippet] of feedbackRequired) {
	if (!feedback.includes(snippet)) {
		errors.push(`feedback missing ${label}: ${snippet}`);
	}
}

for (const [label, snippet] of inviteRequired) {
	if (!invite.includes(snippet)) {
		errors.push(`invite missing ${label}: ${snippet}`);
	}
}

if (!/function submit\(\)[\s\S]*!content\.value\.trim\(\)[\s\S]*请输入反馈内容[\s\S]*submitting\.value = true[\s\S]*submittedRecord\.value = record[\s\S]*showSuccessSheet\.value = true[\s\S]*submitting\.value = false/.test(feedback)) {
	errors.push('feedback submit must validate content, submit typed content and show a success sheet with the returned record');
}

if (!/function chooseImages\(\)[\s\S]*images\.value\.length >= 3[\s\S]*uni\.chooseImage\(\{[\s\S]*count: 3 - images\.value\.length[\s\S]*uploading\.value = true[\s\S]*uploadFeedbackImage[\s\S]*images\.value\.push\(url\)[\s\S]*uploading\.value = false/.test(feedback)) {
	errors.push('feedback image picker must guard upload state, cap to 3 screenshots and upload selected images');
}

if (!/v-if="showSuccessSheet"[\s\S]*class="feedback-success-mask"[\s\S]*@touchmove\.stop\.prevent[\s\S]*@tap="continueFeedback"[\s\S]*class="feedback-success-sheet"[\s\S]*@touchmove\.stop[\s\S]*@tap\.stop[\s\S]*继续反馈[\s\S]*回到首页/.test(feedback)) {
	errors.push('feedback success sheet must isolate touches and offer continue/home actions');
}

if (!/<textarea[\s\S]*v-if="!sheetOpen"[\s\S]*v-model="content"[\s\S]*<view v-else class="textarea textarea-static"[\s\S]*<input v-if="!sheetOpen"[\s\S]*v-model="contact"[\s\S]*<view v-else class="input input-static"/.test(feedback)) {
	errors.push('feedback success sheet must replace native textarea/input with static views to avoid click-through');
}

if (!/onLoad\(\(query\) =>[\s\S]*query\?\.inviteCode[\s\S]*decodeURIComponent\(code\)/.test(invite)) {
	errors.push('invite page must prefill inviteCode from shared query params');
}

if (!/onShareAppMessage\(\(\) => \(\{[\s\S]*title: shareText\.value[\s\S]*path: sharePath\.value/.test(invite)) {
	errors.push('invite page must register WeChat share title and path');
}

if (!/function bindInvite\(\)[\s\S]*请输入邀请码[\s\S]*apiBindInvite\(inviteCode\.value\.trim\(\)\)[\s\S]*await loadSummary\(\)[\s\S]*绑定成功/.test(invite)) {
	errors.push('invite binding must validate inviteCode, call API, reload summary and show success feedback');
}


if (!/<input v-if="!sheetOpen"[\s\S]*v-model="inviteCode"[\s\S]*<view v-else class="input input-static"[\s\S]*inviteCode \|\| '请输入邀请码'/.test(invite)) {
	errors.push('invite rule/poster sheets must replace native invite-code input with a static view to avoid click-through');
}

if (!/v-if="showRuleSheet"[\s\S]*class="invite-mask"[\s\S]*@touchmove\.stop\.prevent[\s\S]*@tap="closeRuleSheet"[\s\S]*邀请规则[\s\S]*复制邀请码或邀请文案[\s\S]*绑定成功后奖励自动发放到账/.test(invite)) {
	errors.push('invite rule sheet must render real rule content with touch isolation');
}

if (!/v-if="sharePosterVisible"[\s\S]*class="poster-card"[\s\S]*一起用 AI 做商业设计[\s\S]*summary\?\.inviteCode[\s\S]*class="poster-qr"[\s\S]*copyShareText[\s\S]*savePoster/.test(invite)) {
	errors.push('invite poster sheet must render share poster content, code, qr placeholder and actions');
}

if (errors.length) {
	console.error('Engagement prototype check failed:');
	for (const err of errors) {
		console.error(`- ${err}`);
	}
	process.exit(1);
}

console.log('Engagement prototype check passed.');
