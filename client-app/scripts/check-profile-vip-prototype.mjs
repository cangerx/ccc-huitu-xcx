import fs from 'node:fs';
import path from 'node:path';

const root = process.cwd();
const profile = fs.readFileSync(path.join(root, 'src/pages/profile/profile.vue'), 'utf8');
const vip = fs.readFileSync(path.join(root, 'src/pages/vip/vip.vue'), 'utf8');
const settings = fs.readFileSync(path.join(root, 'src/pages/settings/settings.vue'), 'utf8');
const pagesJson = fs.readFileSync(path.join(root, 'src/pages.json'), 'utf8');
const vipCard = fs.readFileSync(path.join(root, 'src/components/xcx-vip-card/xcx-vip-card.vue'), 'utf8');
const bottomSheet = fs.readFileSync(path.join(root, 'src/components/xcx-bottom-sheet/xcx-bottom-sheet.vue'), 'utf8');
const errors = [];

const profileRequired = [
	['profile page active tabbar', '<xcx-tabbar active="profile" />'],
	['profile scan icon', 'class="scan-icon"'],
	['profile scan click handler', '@click="scanCode"'],
	['profile scan api', 'uni.scanCode'],
	['profile scan page navigation', "value.startsWith('/pages/')"],
	['profile scan clipboard fallback', '扫码内容已复制'],
	['profile settings icon', 'class="settings-icon"'],
	['profile login title', '立即登录'],
	['profile css avatar fallback', 'class="avatar-icon"'],
	['profile VIP banner', 'class="vip-banner"'],
	['profile VIP mark', 'class="vip-mark"'],
	['profile VIP css diamond', 'class="vip-diamond"'],
	['profile space card', 'class="space-card"'],
	['profile menu 我的空间', "label: '我的空间'"],
	['profile menu 我的收藏', "label: '我的收藏'"],
	['profile menu 意见与反馈', "label: '意见与反馈'"],
	['profile menu 个性化选项', "label: '个性化选项'"],
	['profile menu 邀请有礼', "label: '邀请有礼'"],
	['profile css space icon', 'class="menu-icon icon-space"'],
	['profile css favorite icon', '.icon-favorite::before'],
	['profile css feedback icon', '.icon-feedback::before'],
	['profile css ai icon', '.icon-ai::before'],
	['profile css gift icon', '.icon-gift::before']
];

const vipRequired = [
	['vip close button', 'closeVipPage'],
	['vip back fallback', "uni.reLaunch({ url: '/pages/profile/profile' })"],
	['vip no extra nav back', '<xcx-nav light>'],
	['vip title', '苍图设计室'],
	['vip mark', 'VIP'],
	['vip css diamond', 'class="diamond"'],
	['vip basic tab', '基础会员'],
	['vip pro tab', '高级会员'],
	['vip member segment state', 'selectedMemberType'],
	['vip member segment data', 'memberSegments'],
	['vip member segment handler', 'selectMemberType'],
	['vip member filtered plans', 'displayPlans'],
	['vip merge backend plans with fallback', 'mergePlans'],
	['vip pro fallback plan', "memberType: 'pro'"],
	['vip feature card', 'class="feature-card"'],
	['vip feature chip diamond', 'class="chip-diamond"'],
	['vip feature orbit', 'class="vip-orbit"'],
	['vip feature card shadow', 'class="vip-card-shadow"'],
	['vip feature gem', 'class="vip-card-gem"'],
	['vip feature card ribbons', '.vip-object::before'],
	['vip login row', 'class="login-row"'],
	['vip css login avatar', 'class="login-avatar-icon"'],
	['vip plan monthly', "key: 'monthly'"],
	['vip plan yearly', "key: 'yearly'"],
	['vip plan quarterly', "key: 'quarterly'"],
	['vip yearly trial price', "price: '1.1'"],
	['vip yearly trial tag', '¥1.1试用7天'],
	['vip agreement', '会员协议'],
	['vip payment method change', 'class="change"><text>更换</text><view class="change-arrow"></view></view>'],
	['vip pay methods data', 'getAvailablePayMethods'],
	['vip selected pay channel', 'selectedPayChannel'],
	['vip pay method sheet state', 'showPaySheet'],
	['vip open pay method sheet', 'openPayMethodSheet'],
	['vip select pay method handler', 'selectPayMethod'],
	['vip pay sheet mask', 'class="pay-sheet-mask"'],
	['vip pay sheet title', '选择支付方式'],
	['vip pay method option', 'class="pay-method-option"'],
	['vip pay method css icon', 'class="pay-icon"'],
	['vip css gift icon', 'class="gift-icon"'],
	['vip footer info sheet state', 'showVipInfoSheet'],
	['vip footer active info state', 'activeVipInfo'],
	['vip footer info type', "type VipInfoType = 'contact' | 'member' | 'privacy' | 'redeem'"],
	['vip footer info title', 'vipInfoTitle'],
	['vip footer contact click', '@click="openVipInfoSheet(\'contact\')"'],
	['vip footer member click', '@click="openVipInfoSheet(\'member\')"'],
	['vip footer privacy click', '@click="openVipInfoSheet(\'privacy\')"'],
	['vip footer redeem click', '@click="openVipInfoSheet(\'redeem\')"'],
	['vip footer info sheet mask', 'class="vip-info-mask"'],
	['vip footer info sheet panel', 'class="vip-info-sheet"'],
	['vip footer contact content', '客服微信'],
	['vip footer member content', '会员权益'],
	['vip footer privacy content', '数据使用'],
	['vip footer redeem content', '输入兑换码领取权益'],
	['vip footer contact copy', 'copyVipContact'],
	['vip footer redeem submit', 'submitRedeem'],
	['vip buy login guard', "uni.navigateTo({ url: '/pages/login/login' })"],
	['vip agreement guard', '请先同意会员协议']
];

const settingsRequired = [
	['settings privacy row', '隐私与协议'],
	['settings agreement state', 'agreementVisible'],
	['settings sheet lock state', 'settingsSheetOpen'],
	['settings active agreement state', 'activeAgreement'],
	['settings agreement sheet', 'panel-class="agreement-sheet"'],
	['settings agreement tabs', 'class="agreement-tabs"'],
	['settings service agreement content', 'AI创作服务协议'],
	['settings privacy policy content', '隐私政策摘要'],
	['settings agreement close', 'closeAgreement'],
	['settings agreement touch lock', '@close="closeAgreement"'],
	['settings agreement confirm', '我知道了']
];

for (const [label, snippet] of profileRequired) {
	const haystack = ['profile VIP mark', 'profile VIP css diamond'].includes(label) ? `${profile}
${vipCard}` : profile;
	if (!haystack.includes(snippet)) {
		errors.push(`profile missing ${label}: ${snippet}`);
	}
}

for (const [label, snippet] of vipRequired) {
	if (!vip.includes(snippet)) {
		errors.push(`vip missing ${label}: ${snippet}`);
	}
}

for (const [label, snippet] of settingsRequired) {
	if (!settings.includes(snippet)) {
		errors.push(`settings missing ${label}: ${snippet}`);
	}
}

if (!/function scanCode\(\)[\s\S]*uni\.scanCode\([\s\S]*onlyFromCamera:\s*false[\s\S]*value\.startsWith\('\/pages\/'\)[\s\S]*uni\.navigateTo\(\{ url: value \}\)[\s\S]*uni\.setClipboardData/.test(profile)) {
	errors.push('profile scan icon must perform real scan, navigate internal page paths, and copy non-route content');
}

if (/label:\s*'消息中心'|menu-badge|unreadMessages/.test(profile)) {
	errors.push('profile menu must match the prototype rows and must not insert an extra message-center row');
}

if (/pages\/notifications\/notifications|navigationBarTitleText":\s*"消息中心"/.test(pagesJson)) {
	errors.push('pages.json must not register a message-center page that is absent from the personal-center prototype');
}

for (const forbidden of ['class="status-bar"', 'class="fake-status"', 'class="battery"', 'class="signal"', '9:41', 'clip-path']) {
	if (profile.includes(forbidden)) {
		errors.push(`profile must not use fake/high-risk status UI: ${forbidden}`);
	}
	if (settings.includes(forbidden)) {
		errors.push(`settings must not use fake/high-risk status UI: ${forbidden}`);
	}
}

if (/发布前接入|详细协议页面将在/.test(settings)) {
	errors.push('settings privacy/agreement entry must not keep launch-placeholder copy');
}

if (!/function handleRow\(action: string\)[\s\S]*if \(action === 'privacy'\)[\s\S]*agreementVisible\.value = true[\s\S]*activeAgreement\.value = 'service'[\s\S]*return;[\s\S]*if \(!loggedIn\.value\)[\s\S]*goLogin\(\)/.test(settings)) {
	errors.push('settings privacy row must open the real agreement sheet before login guard, while account-only rows still require login');
}

if (!/<xcx-bottom-sheet[\s\S]*v-model:show="agreementVisible"[\s\S]*panel-class="agreement-sheet"[\s\S]*@close="closeAgreement"/.test(settings) || !/class="xcx-sheet-mask sheet-mask"[\s\S]*@touchmove\.stop\.prevent[\s\S]*@tap="requestClose\('mask'\)"[\s\S]*@touchend\.stop\.prevent="requestClose\('mask'\)"[\s\S]*class="xcx-bottom-sheet bottom-sheet"[\s\S]*@touchmove\.stop[\s\S]*@tap\.stop[\s\S]*@touchend\.stop/.test(bottomSheet)) {
	errors.push('settings agreement sheet must isolate touches and block background scroll');
}


if (!/const settingsSheetOpen = computed\(\(\) => phoneVisible\.value \|\| ledgerVisible\.value \|\| agreementVisible\.value\)/.test(settings)) {
	errors.push('settings phone/ledger/agreement sheets must share one lock state');
}

if (!/<view class="settings" :class="\{ 'sheet-open': settingsSheetOpen \}">/.test(settings)) {
	errors.push('settings page must bind sheet-open class while any sheet is visible');
}

if (!/\.settings\.sheet-open\s*\{[\s\S]*height:\s*100vh[\s\S]*overflow:\s*hidden/.test(settings)) {
	errors.push('settings sheet-open class must lock background scrolling');
}

if (!/<xcx-bottom-sheet[\s\S]*v-model:show="phoneVisible"[\s\S]*@close="phoneVisible = false"/.test(settings) || !/class="xcx-sheet-mask sheet-mask"[\s\S]*@touchmove\.stop\.prevent[\s\S]*class="xcx-bottom-sheet bottom-sheet"[\s\S]*@touchmove\.stop[\s\S]*@tap\.stop/.test(bottomSheet)) {
	errors.push('settings phone sheet must isolate touches and block background scroll');
}

if (!/<xcx-bottom-sheet[\s\S]*v-model:show="ledgerVisible"[\s\S]*panel-class="ledger-sheet"[\s\S]*@close="ledgerVisible = false"/.test(settings) || !/class="xcx-sheet-mask sheet-mask"[\s\S]*@touchmove\.stop\.prevent[\s\S]*class="xcx-bottom-sheet bottom-sheet"[\s\S]*@touchmove\.stop[\s\S]*@tap\.stop/.test(bottomSheet)) {
	errors.push('settings ledger sheet must isolate touches and block background scroll');
}

if (!/\.xcx-sheet-mask\s*\{[\s\S]*touch-action:\s*none/.test(bottomSheet)) {
	errors.push('settings sheet mask must disable touch actions to prevent click-through');
}

for (const forbidden of ["icon: '⌬'", "icon: '☆'", "icon: '▣'", "icon: '♢'", '<text>{{ menu.icon }}</text>', '<text>⌬</text>', '<text v-else class="avatar-icon">●</text>', '◆ VIP']) {
	if (profile.includes(forbidden)) {
		errors.push(`profile menu/avatar icons must be CSS-drawn instead of font glyphs: ${forbidden}`);
	}
}

if (!/const selectedKey = ref\('yearly'\)/.test(vip)) {
	errors.push('vip default selected plan must be yearly');
}

if (!/const selected = computed\(\(\) => Math\.max\(0, plans\.value\.findIndex\(plan => plan\.key === selectedKey\.value\)\)\)/.test(vip)) {
	errors.push('vip selected index must derive from selectedKey for API compatibility');
}

if (!/const displayPlans = computed\(\(\) => \{[\s\S]*plan\.memberType === selectedMemberType\.value[\s\S]*return matched\.length \? matched : plans\.value/.test(vip)) {
	errors.push('vip member tabs must filter packages by selected member type and keep a fallback list');
}

if (!/function mergePlans\(records\?: VIPPlan\[\]\)[\s\S]*fallbackPlans\.forEach[\s\S]*records\.forEach[\s\S]*return Array\.from\(map\.values\(\)\)/.test(vip)) {
	errors.push('vip backend packages must merge with fallback plans so both basic/pro prototype tabs remain populated');
}

if (!/function selectMemberType\(type: 'basic' \| 'pro'\)[\s\S]*selectedMemberType\.value = type[\s\S]*ensureSelectedPlan\(\)/.test(vip)) {
	errors.push('vip basic/pro segment click must switch selectedMemberType and reselect a valid plan');
}

if (!/(selectedKey\.value|selectedKey)\s*=\s*plan\.key/.test(vip)) {
	errors.push('vip plan click must update selectedKey');
}

if (!/function openPayMethodSheet\(\)[\s\S]*showPaySheet\.value = true/.test(vip)) {
	errors.push('vip payment method "更换" must open a real bottom sheet');
}

if (!/function selectPayMethod\(channel: PayChannel\)[\s\S]*!method\?\.enabled[\s\S]*selectedPayChannel\.value = channel[\s\S]*showPaySheet\.value = false/.test(vip)) {
	errors.push('vip payment method sheet must select enabled channels and close after selection');
}

if (!/payVIPPlan\(activePlan\.value\.id, selectedPayChannel\.value\)/.test(vip)) {
	errors.push('vip buy flow must pass the selected payment channel into payVIPPlan');
}

if (!/v-if="showPaySheet"[\s\S]*class="pay-sheet-mask"[\s\S]*v-for="item in payMethods"[\s\S]*selectPayMethod\(item\.channel\)/.test(vip)) {
	errors.push('vip pay method sheet must render all available pay methods and handle selection');
}

if (!/const anySheetOpen = computed\(\(\) => showPaySheet\.value \|\| showVipInfoSheet\.value\)/.test(vip)) {
	errors.push('vip pay and footer info sheets must share the page sheet-open lock state');
}

if (!/<view class="links">[\s\S]*openVipInfoSheet\('contact'\)[\s\S]*openVipInfoSheet\('member'\)[\s\S]*openVipInfoSheet\('privacy'\)[\s\S]*openVipInfoSheet\('redeem'\)/.test(vip)) {
	errors.push('vip footer links must open real contact/member/privacy/redeem sheets instead of being static text');
}

if (!/function openVipInfoSheet\(type: VipInfoType\)[\s\S]*uni\.hideKeyboard\?\.\(\)[\s\S]*showPaySheet\.value = false[\s\S]*activeVipInfo\.value = type[\s\S]*showVipInfoSheet\.value = true/.test(vip)) {
	errors.push('vip footer link handler must hide keyboard, close pay sheet, set active info type and open the info sheet');
}

if (!/function closeVipInfoSheet\(\)[\s\S]*showVipInfoSheet\.value = false/.test(vip)) {
	errors.push('vip footer info sheet must have a close handler');
}

if (!/function copyVipContact\(kind: 'wechat' \| 'email' = 'wechat'\)[\s\S]*uni\.setClipboardData\(\{[\s\S]*客服微信已复制[\s\S]*邮箱已复制/.test(vip)) {
	errors.push('vip contact sheet must copy客服微信/邮箱 with real clipboard actions');
}

if (!/function submitRedeem\(\)[\s\S]*redeemCode\.value\.trim\(\)[\s\S]*请输入兑换码[\s\S]*请先登录后兑换[\s\S]*兑换申请已提交/.test(vip)) {
	errors.push('vip redeem sheet must validate code, guard login and provide submit feedback');
}

if (!/v-if="showVipInfoSheet"[\s\S]*class="vip-info-mask"[\s\S]*@touchmove\.stop\.prevent[\s\S]*@tap="closeVipInfoSheet"[\s\S]*class="vip-info-sheet"[\s\S]*@touchmove\.stop[\s\S]*@tap\.stop[\s\S]*activeVipInfo === 'contact'[\s\S]*activeVipInfo === 'member'[\s\S]*activeVipInfo === 'privacy'[\s\S]*class="vip-info-body redeem-body"/.test(vip)) {
	errors.push('vip footer info sheet must isolate touches and render all four footer content panels');
}

if (!/activeVipInfo === 'contact'[\s\S]*客服微信[\s\S]*supportWechat[\s\S]*copyVipContact\('wechat'\)[\s\S]*客服邮箱[\s\S]*supportEmail[\s\S]*copyVipContact\('email'\)/.test(vip)) {
	errors.push('vip contact panel must show and copy both customer service wechat and email');
}

if (!/activeVipInfo === 'member'[\s\S]*会员权益[\s\S]*自动续费[\s\S]*使用规则/.test(vip)) {
	errors.push('vip member agreement panel must include benefits, auto-renew and usage rules');
}

if (!/activeVipInfo === 'privacy'[\s\S]*数据使用[\s\S]*素材安全[\s\S]*权限说明/.test(vip)) {
	errors.push('vip privacy panel must include data use, asset security and permission descriptions');
}

if (!/class="vip-info-body redeem-body"[\s\S]*v-model="redeemCode"[\s\S]*placeholder="请输入兑换码"[\s\S]*@click="submitRedeem"[\s\S]*activeVipInfo = 'contact'/.test(vip)) {
	errors.push('vip redeem panel must provide a real input, submit action and customer-service fallback');
}

if (vip.includes('<xcx-nav show-back light>')) {
	errors.push('vip purchase page must not show an extra native/custom back arrow; prototype only has the top-right close button');
}

for (const forbidden of ['<text class="diamond">◆</text>', '◆ 会员专属功能不限用', '<text>◆</text>', '<view class="login-avatar"><text>●</text></view>', '<text class="gift-icon">▣</text>']) {
	if (vip.includes(forbidden)) {
		errors.push(`vip purchase page decorative icons must be CSS-drawn instead of font glyphs: ${forbidden}`);
	}
}

if (vip.includes('更换 ›')) {
	errors.push('vip payment method change arrow must be CSS-drawn instead of an inline glyph');
}

if (!/\.feature-card\s*\{[\s\S]*margin-top:\s*28rpx[\s\S]*height:\s*342rpx[\s\S]*border-radius:\s*20rpx/.test(vip)) {
	errors.push('vip feature card must keep the taller black-gold prototype hero rhythm');
}

if (!/\.plan-scroll\s*\{[\s\S]*margin:\s*28rpx -32rpx 0[\s\S]*white-space:\s*nowrap/.test(vip)) {
	errors.push('vip plan carousel must bleed to the page edges like the prototype');
}

if (!/\.plan-track\s*\{[\s\S]*gap:\s*18rpx[\s\S]*padding:\s*28rpx 32rpx 0/.test(vip)) {
	errors.push('vip plan carousel track must preserve edge padding and tag breathing room');
}

if (!/\.plan-card\s*\{[\s\S]*width:\s*222rpx[\s\S]*height:\s*238rpx[\s\S]*border-radius:\s*14rpx/.test(vip)) {
	errors.push('vip plan cards must keep prototype three-card sizing and side peeking');
}

if (!/\.gift-row\s*\{[\s\S]*margin-top:\s*18rpx/.test(vip)) {
	errors.push('vip gift note must sit tightly below the package carousel');
}

if (!/\.pay-panel\s*\{[\s\S]*z-index:\s*40[\s\S]*padding:\s*30rpx 32rpx/.test(vip)) {
	errors.push('vip fixed payment panel must stay above content with stable prototype padding');
}

if (!/\.pay-method\s*\{[\s\S]*margin-top:\s*18rpx[\s\S]*height:\s*74rpx/.test(vip)) {
	errors.push('vip payment method row must stay compact like the prototype bottom panel');
}

if (!/\.buy-btn\s*\{[\s\S]*margin-top:\s*20rpx[\s\S]*height:\s*86rpx[\s\S]*border-radius:\s*16rpx/.test(vip)) {
	errors.push('vip buy button must stay compact and match the prototype bottom CTA');
}

if (!/到期自动续费¥\$\{plan\.autoRenewPrice\}\/年，购买后可在此页面管理续费/.test(vip)) {
	errors.push('vip auto-renew agreement copy must include the prototype renewal-management reminder');
}

if (!/let pageCloseLocked = false[\s\S]*function closeVipPage\(\)[\s\S]*if \(pageCloseLocked\) return[\s\S]*pageCloseLocked = true[\s\S]*setTimeout\(\(\) => \{[\s\S]*pageCloseLocked = false[\s\S]*\}, 120\)/.test(vip)) {
	errors.push('vip close button must debounce touchend/tap double fires');
}

if (errors.length) {
	console.error('Profile/VIP prototype check failed:');
	for (const err of errors) {
		console.error(`- ${err}`);
	}
	process.exit(1);
}

console.log('Profile/VIP prototype check passed.');
