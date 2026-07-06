<script setup lang="ts">
import { computed, ref } from 'vue';
import { onLoad, onShareAppMessage, onShow } from '@dcloudio/uni-app';
import { apiBindInvite, apiGetInviteSummary, type InviteSummary } from '@/api/engagement';

const summary = ref<InviteSummary | null>(null);
const inviteCode = ref('');
const loading = ref(false);
const binding = ref(false);
const showRuleSheet = ref(false);
const sharePosterVisible = ref(false);

const rewardText = computed(() => summary.value?.rewardPoints ? `${summary.value.rewardPoints}苍豆` : '算力奖励');
const shareText = computed(() => `我在用AI团队做商业设计，输入邀请码 ${summary.value?.inviteCode || '------'}，一起领取${rewardText.value}。`);
const inviteProgress = computed(() => Math.min(100, Math.round(((summary.value?.inviteCount || 0) / 5) * 100)));
const sharePath = computed(() => `/pages/invite/invite?inviteCode=${encodeURIComponent(summary.value?.inviteCode || '')}`);
const sheetOpen = computed(() => showRuleSheet.value || sharePosterVisible.value);

onLoad((query) => {
	const code = String(query?.inviteCode || '').trim();
	if (code) inviteCode.value = decodeURIComponent(code);
});

onShow(() => {
	loadSummary();
});

onShareAppMessage(() => ({
	title: shareText.value,
	path: sharePath.value,
}));

async function loadSummary() {
	loading.value = true;
	try {
		summary.value = await apiGetInviteSummary();
	} finally {
		loading.value = false;
	}
}

function copyCode() {
	if (!summary.value?.inviteCode) return;
	uni.setClipboardData({
		data: summary.value.inviteCode,
		success: () => uni.showToast({ title: '邀请码已复制', icon: 'none' }),
	});
}

function copyShareText() {
	uni.setClipboardData({
		data: shareText.value,
		success: () => uni.showToast({ title: '邀请文案已复制', icon: 'none' }),
	});
}

function openRuleSheet() {
	showRuleSheet.value = true;
}

function closeRuleSheet() {
	showRuleSheet.value = false;
}

function openPoster() {
	sharePosterVisible.value = true;
}

function closePoster() {
	sharePosterVisible.value = false;
}

function savePoster() {
	uni.showToast({ title: '长按海报可保存分享', icon: 'none' });
}

async function bindInvite() {
	if (!inviteCode.value.trim()) {
		uni.showToast({ title: '请输入邀请码', icon: 'none' });
		return;
	}
	if (binding.value) return;
	binding.value = true;
	try {
		await apiBindInvite(inviteCode.value.trim());
		inviteCode.value = '';
		await loadSummary();
		uni.showToast({ title: '绑定成功', icon: 'none' });
	} finally {
		binding.value = false;
	}
}
</script>

<template>
	<view class="page" :class="{ 'sheet-open': sheetOpen }">
		<xcx-nav show-back title="邀请有礼">
			<template #right>
				<view class="rule-entry" @click="openRuleSheet">规则</view>
			</template>
		</xcx-nav>

		<view class="hero">
			<view class="hero-copy">
				<text class="hero-kicker">INVITE REWARD</text>
				<text class="hero-title">邀请好友一起创作</text>
				<text class="hero-sub">好友绑定你的邀请码后，你将获得{{ rewardText }}。</text>
			</view>
			<view class="gift-illu">
				<view class="gift-lid"></view>
				<view class="gift-box"></view>
				<view class="gift-ribbon"></view>
				<view class="gift-spark one"></view>
				<view class="gift-spark two"></view>
			</view>
		</view>

		<view class="code-card">
			<view class="card-head">
				<text class="label">我的邀请码</text>
				<text class="reward-chip">每人奖励 {{ rewardText }}</text>
			</view>
			<view class="code-row">
				<text class="code">{{ summary?.inviteCode || '...' }}</text>
				<text class="copy" @click="copyCode">复制</text>
			</view>
			<view class="stats">
				<view class="stat">
					<text class="stat-value">{{ summary?.inviteCount || 0 }}</text>
					<text class="stat-label">已邀请</text>
				</view>
				<view class="stat">
					<text class="stat-value">{{ summary?.rewardPoints || 0 }}</text>
					<text class="stat-label">每人奖励</text>
				</view>
			</view>
			<view class="progress-block">
				<view class="progress-head">
					<text>邀请进度</text>
					<text>{{ summary?.inviteCount || 0 }}/5</text>
				</view>
				<view class="progress-track">
					<view class="progress-fill" :style="{ width: `${inviteProgress}%` }"></view>
				</view>
				<text class="progress-tip">每成功邀请 1 位好友绑定，即可获得奖励；邀请越多，创作越自由。</text>
			</view>
			<view class="share-actions">
				<button class="share-btn primary" @click="copyShareText">复制邀请文案</button>
				<button class="share-btn secondary" @click="openPoster">生成海报</button>
				<button class="share-btn ghost" open-type="share">微信分享</button>
			</view>
		</view>

		<view class="bind-card">
			<text class="label">绑定邀请人</text>
			<text class="hint">{{ summary?.bound ? '你已绑定邀请关系' : '如果你有好友邀请码，可以在这里绑定一次。' }}</text>
			<input v-if="!sheetOpen" v-model="inviteCode" class="input" :disabled="summary?.bound" placeholder="请输入邀请码" placeholder-class="placeholder" />
			<view v-else class="input input-static"><text>{{ inviteCode || '请输入邀请码' }}</text></view>
			<button class="bind-btn" :disabled="summary?.bound || loading" :loading="binding" @click="bindInvite">
				{{ summary?.bound ? '已绑定' : '确认绑定' }}
			</button>
		</view>

		<view v-if="showRuleSheet" class="invite-mask" @touchmove.stop.prevent @tap="closeRuleSheet" @touchend.stop.prevent="closeRuleSheet">
			<view class="invite-sheet" @touchmove.stop @tap.stop @touchend.stop>
				<view class="sheet-head">
					<text class="sheet-title">邀请规则</text>
					<view class="sheet-close" @tap.stop="closeRuleSheet" @touchend.stop.prevent="closeRuleSheet"><xcx-close-icon class="close-icon" /></view>
				</view>
				<view class="rule-list">
					<view class="rule-item">
						<text class="rule-step">01</text>
						<text class="rule-text">复制邀请码或邀请文案，发送给好友。</text>
					</view>
					<view class="rule-item">
						<text class="rule-step">02</text>
						<text class="rule-text">好友注册/登录后在本页绑定你的邀请码。</text>
					</view>
					<view class="rule-item">
						<text class="rule-step">03</text>
						<text class="rule-text">绑定成功后奖励自动发放到账，可用于 AI 生成任务。</text>
					</view>
				</view>
				<button class="sheet-confirm" @tap.stop="closeRuleSheet" @touchend.stop.prevent="closeRuleSheet">知道了</button>
			</view>
		</view>

		<view v-if="sharePosterVisible" class="invite-mask" @touchmove.stop.prevent @tap="closePoster" @touchend.stop.prevent="closePoster">
			<view class="poster-sheet" @touchmove.stop @tap.stop @touchend.stop>
				<view class="poster-card">
					<text class="poster-brand">AI团队</text>
					<text class="poster-title">一起用 AI 做商业设计</text>
					<text class="poster-sub">输入邀请码领取{{ rewardText }}</text>
					<view class="poster-code">
						<text>{{ summary?.inviteCode || '------' }}</text>
					</view>
					<view class="poster-qr">
						<view></view><view></view><view></view><view></view>
					</view>
				</view>
				<view class="poster-actions">
					<button class="poster-btn secondary" @click="copyShareText">复制文案</button>
					<button class="poster-btn primary" @click="savePoster">保存提示</button>
				</view>
			</view>
		</view>
	</view>
</template>

<style lang="scss" scoped>
.page {
	min-height: 100vh;
	background: #f6f7fb;
	padding: 0 28rpx 48rpx;
	box-sizing: border-box;
}

.page.sheet-open {
	height: 100vh;
	overflow: hidden;
}

.rule-entry {
	height: 58rpx;
	line-height: 58rpx;
	padding: 0 22rpx;
	border-radius: 30rpx;
	background: #f4f5f8;
	font-size: 25rpx;
	font-weight: 700;
	color: #20242b;
}

.hero {
	margin-top: 24rpx;
	border-radius: 22rpx;
	background:
		radial-gradient(circle at 84% 18%, rgba(255, 213, 130, 0.38), transparent 24%),
		linear-gradient(135deg, #20242b, #516070);
	padding: 40rpx 34rpx;
	display: flex;
	align-items: center;
	justify-content: space-between;
	overflow: hidden;
}

.hero-copy {
	width: 430rpx;
	display: flex;
	flex-direction: column;
}

.hero-kicker {
	font-size: 20rpx;
	font-weight: 900;
	letter-spacing: 2rpx;
	color: #93f6b6;
}

.hero-title {
	display: block;
	margin-top: 12rpx;
	font-size: 42rpx;
	font-weight: 900;
	color: #fff;
}

.hero-sub {
	display: block;
	margin-top: 18rpx;
	font-size: 26rpx;
	color: #d7dde7;
	line-height: 1.45;
}

.gift-illu {
	position: relative;
	width: 160rpx;
	height: 150rpx;
}

.gift-lid,
.gift-box,
.gift-ribbon,
.gift-spark {
	position: absolute;
	box-sizing: border-box;
}

.gift-lid {
	left: 24rpx;
	top: 22rpx;
	width: 112rpx;
	height: 34rpx;
	border-radius: 12rpx;
	background: #ffd39b;
	transform: rotate(-5deg);
}

.gift-box {
	left: 34rpx;
	top: 55rpx;
	width: 94rpx;
	height: 82rpx;
	border-radius: 16rpx;
	background: linear-gradient(135deg, #ffad75, #ffd6be);
}

.gift-ribbon {
	left: 76rpx;
	top: 18rpx;
	width: 14rpx;
	height: 120rpx;
	border-radius: 8rpx;
	background: #20242b;
}

.gift-ribbon::before {
	content: '';
	position: absolute;
	left: -31rpx;
	top: 42rpx;
	width: 78rpx;
	height: 12rpx;
	border-radius: 8rpx;
	background: #20242b;
}

.gift-spark {
	width: 14rpx;
	height: 14rpx;
	border-radius: 50%;
	background: #93f6b6;
}

.gift-spark.one {
	left: 12rpx;
	top: 20rpx;
	box-shadow: 124rpx 90rpx 0 -2rpx #fff;
}

.gift-spark.two {
	right: 8rpx;
	top: 54rpx;
	background: #ffd39b;
}

.code-card,
.bind-card {
	margin-top: 24rpx;
	background: #fff;
	border-radius: 18rpx;
	padding: 30rpx;
	box-shadow: 0 8rpx 24rpx rgba(30, 35, 48, 0.04);
}

.card-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 18rpx;
}

.label {
	display: block;
	font-size: 30rpx;
	font-weight: 800;
	color: #20242b;
}

.reward-chip {
	height: 44rpx;
	line-height: 44rpx;
	padding: 0 16rpx;
	border-radius: 24rpx;
	background: #fff4e7;
	font-size: 22rpx;
	font-weight: 800;
	color: #bd6b1c;
	white-space: nowrap;
}

.code-row {
	margin-top: 24rpx;
	height: 96rpx;
	border-radius: 16rpx;
	background: #f3f5f8;
	display: flex;
	align-items: center;
	padding: 0 24rpx;
}

.code {
	flex: 1;
	font-size: 42rpx;
	font-weight: 900;
	letter-spacing: 0;
	color: #20242b;
}

.copy {
	font-size: 28rpx;
	color: #316fd7;
}

.stats {
	margin-top: 26rpx;
	display: flex;
	gap: 18rpx;
}

.stat {
	flex: 1;
	height: 116rpx;
	border-radius: 16rpx;
	background: #f8f9fb;
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
}

.stat-value {
	font-size: 36rpx;
	font-weight: 900;
	color: #20242b;
}

.stat-label,
.hint {
	font-size: 24rpx;
	color: #8d8f96;
}

.progress-block {
	margin-top: 28rpx;
	border-radius: 18rpx;
	background: #f8f9fb;
	padding: 22rpx;
	box-sizing: border-box;
}

.progress-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
}

.progress-head text {
	font-size: 24rpx;
	font-weight: 800;
	color: #20242b;
}

.progress-track {
	margin-top: 18rpx;
	height: 16rpx;
	border-radius: 10rpx;
	background: #e6e9ef;
	overflow: hidden;
}

.progress-fill {
	height: 100%;
	border-radius: 10rpx;
	background: linear-gradient(90deg, #6258ff, #7ee08d);
}

.progress-tip {
	display: block;
	margin-top: 16rpx;
	font-size: 23rpx;
	line-height: 1.42;
	color: #8d8f96;
}

.share-actions {
	margin-top: 24rpx;
	display: flex;
	gap: 18rpx;
	flex-wrap: wrap;
}

.share-btn {
	flex: 1 0 30%;
	min-width: 180rpx;
	height: 84rpx;
	line-height: 84rpx;
	border-radius: 16rpx;
	font-size: 27rpx;
	font-weight: 900;
	border: 0;
}

.share-btn::after {
	border: 0;
}

.share-btn.primary {
	background: #20242b;
	color: #fff;
}

.share-btn.secondary {
	background: #eef0ff;
	color: #6258ff;
}

.share-btn.ghost {
	background: #f2f3f7;
	color: #25262b;
}

.hint {
	display: block;
	margin-top: 14rpx;
	line-height: 1.45;
}

.input {
	margin-top: 24rpx;
	height: 88rpx;
	border-radius: 16rpx;
	background: #f3f5f8;
	padding: 0 24rpx;
	font-size: 30rpx;
	color: #20242b;
	box-sizing: border-box;
}

.input-static {
	display: flex;
	align-items: center;
	color: #20242b;
}

.input-static text {
	font-size: 30rpx;
	color: #20242b;
}

.input-static text:empty,
.placeholder {
	color: #b2b5bd;
}

.bind-btn {
	margin-top: 26rpx;
	height: 92rpx;
	line-height: 92rpx;
	border-radius: 16rpx;
	background: #20242b;
	color: #fff;
	font-size: 30rpx;
	font-weight: 800;
}

.bind-btn[disabled] {
	background: #c7cbd2;
	color: #fff;
}

.bind-btn::after {
	border: 0;
}

.invite-mask {
	position: fixed;
	left: 0;
	right: 0;
	top: 0;
	bottom: 0;
	z-index: 999;
	background: rgba(0, 0, 0, 0.58);
	display: flex;
	align-items: flex-end;
	touch-action: none;
}

.invite-sheet,
.poster-sheet {
	width: 750rpx;
	border-radius: 34rpx 34rpx 0 0;
	background: #fff;
	padding: 0 32rpx calc(34rpx + env(safe-area-inset-bottom));
	box-sizing: border-box;
}

.sheet-head {
	position: relative;
	height: 112rpx;
	display: flex;
	align-items: center;
	justify-content: center;
}

.sheet-title {
	font-size: 34rpx;
	font-weight: 900;
	color: #20242b;
}

.sheet-close {
	position: absolute;
	right: 0;
	top: 27rpx;
	width: 58rpx;
	height: 58rpx;
	border-radius: 50%;
	background: #f4f5f8;
	display: flex;
	align-items: center;
	justify-content: center;
	color: #20242b;
}

.rule-list {
	display: flex;
	flex-direction: column;
	gap: 18rpx;
}

.rule-item {
	min-height: 96rpx;
	border-radius: 18rpx;
	background: #f8f9fb;
	display: flex;
	align-items: center;
	gap: 20rpx;
	padding: 0 22rpx;
	box-sizing: border-box;
}

.rule-step {
	width: 58rpx;
	height: 42rpx;
	line-height: 42rpx;
	border-radius: 16rpx;
	background: #20242b;
	color: #fff;
	font-size: 20rpx;
	font-weight: 900;
	text-align: center;
	flex-shrink: 0;
}

.rule-text {
	flex: 1;
	font-size: 26rpx;
	line-height: 1.45;
	color: #343942;
}

.sheet-confirm {
	margin-top: 28rpx;
	height: 88rpx;
	line-height: 88rpx;
	border-radius: 18rpx;
	background: #20242b;
	color: #fff;
	font-size: 29rpx;
	font-weight: 900;
	border: 0;
}

.sheet-confirm::after {
	border: 0;
}

.poster-sheet {
	padding-top: 34rpx;
}

.poster-card {
	position: relative;
	min-height: 640rpx;
	border-radius: 30rpx;
	background:
		radial-gradient(circle at 22% 18%, rgba(147, 246, 182, 0.36), transparent 20%),
		radial-gradient(circle at 82% 14%, rgba(255, 211, 155, 0.46), transparent 24%),
		linear-gradient(135deg, #20242b, #4f5d6e);
	padding: 46rpx 36rpx;
	box-sizing: border-box;
	overflow: hidden;
	display: flex;
	flex-direction: column;
	align-items: flex-start;
}

.poster-brand {
	font-size: 28rpx;
	font-weight: 900;
	color: #93f6b6;
}

.poster-title {
	margin-top: 74rpx;
	font-size: 54rpx;
	line-height: 1.16;
	font-weight: 900;
	color: #fff;
	width: 460rpx;
}

.poster-sub {
	margin-top: 24rpx;
	font-size: 28rpx;
	color: rgba(255, 255, 255, 0.74);
}

.poster-code {
	margin-top: 58rpx;
	min-width: 360rpx;
	height: 94rpx;
	border-radius: 22rpx;
	background: rgba(255, 255, 255, 0.94);
	display: flex;
	align-items: center;
	justify-content: center;
}

.poster-code text {
	font-size: 44rpx;
	font-weight: 900;
	letter-spacing: 3rpx;
	color: #20242b;
}

.poster-qr {
	position: absolute;
	right: 40rpx;
	bottom: 42rpx;
	width: 126rpx;
	height: 126rpx;
	border-radius: 18rpx;
	background: #fff;
}

.poster-qr view {
	position: absolute;
	width: 18rpx;
	height: 18rpx;
	border-radius: 4rpx;
	background: #20242b;
}

.poster-qr view:nth-child(1) { left: 18rpx; top: 18rpx; box-shadow: 20rpx 0 0 #20242b, 0 20rpx 0 #20242b; }
.poster-qr view:nth-child(2) { right: 20rpx; top: 18rpx; box-shadow: -20rpx 0 0 #20242b, 0 20rpx 0 #20242b; }
.poster-qr view:nth-child(3) { left: 22rpx; bottom: 22rpx; box-shadow: 20rpx 0 0 #20242b, 0 -20rpx 0 #20242b; }
.poster-qr view:nth-child(4) { right: 28rpx; bottom: 30rpx; box-shadow: -18rpx -18rpx 0 #20242b; }

.poster-actions {
	margin-top: 24rpx;
	display: flex;
	gap: 18rpx;
}

.poster-btn {
	flex: 1;
	height: 88rpx;
	line-height: 88rpx;
	border-radius: 18rpx;
	font-size: 29rpx;
	font-weight: 900;
	border: 0;
}

.poster-btn::after {
	border: 0;
}

.poster-btn.primary {
	background: #20242b;
	color: #fff;
}

.poster-btn.secondary {
	background: #f2f3f7;
	color: #25262b;
}

</style>
