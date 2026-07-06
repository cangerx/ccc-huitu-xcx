<script setup lang="ts">
import { computed, ref } from 'vue';
import { onShow } from '@dcloudio/uni-app';
import { apiBindPhone } from '@/api/auth';
import { apiGetProfileSummary, type ProfileSummary } from '@/api/profile';
import { apiGetPointsLedger, type PointsLedger } from '@/api/profile';
import { clearToken, isLogin } from '@/utils/auth';

const loggedIn = ref(false);
const loading = ref(false);
const summary = ref<ProfileSummary | null>(null);
const phoneVisible = ref(false);
const phoneValue = ref('');
const bindingPhone = ref(false);
const ledgerVisible = ref(false);
const ledgerLoading = ref(false);
const ledgers = ref<PointsLedger[]>([]);
const agreementVisible = ref(false);
const settingsSheetOpen = computed(() => phoneVisible.value || ledgerVisible.value || agreementVisible.value);
const activeAgreement = ref<'service' | 'privacy'>('service');

const settingRows = [
	{ label: '绑定手机号', desc: '用于账号找回和重要通知', action: 'phone' },
	{ label: '算力明细', desc: '查看积分收入和消耗记录', action: 'points' },
	{ label: '隐私与协议', desc: '查看服务协议和隐私说明', action: 'privacy' },
];

onShow(loadAccount);

async function loadAccount() {
	loggedIn.value = isLogin();
	if (!loggedIn.value) {
		summary.value = null;
		return;
	}
	loading.value = true;
	try {
		summary.value = await apiGetProfileSummary();
	} catch (e) {
		summary.value = null;
	}
	loading.value = false;
}

function goLogin() {
	uni.navigateTo({ url: '/pages/login/login' });
}

function handleRow(action: string) {
	if (action === 'privacy') {
		agreementVisible.value = true;
		activeAgreement.value = 'service';
		return;
	}
	if (!loggedIn.value) {
		goLogin();
		return;
	}
	if (action === 'points') {
		openLedger();
		return;
	}
	if (action === 'phone') {
		phoneValue.value = summary.value?.user.phone || '';
		phoneVisible.value = true;
		return;
	}
}

function closeAgreement() {
	agreementVisible.value = false;
}

async function bindPhone() {
	const phone = phoneValue.value.trim();
	if (!/^1[3-9]\d{9}$/.test(phone)) {
		uni.showToast({ title: '请输入正确手机号', icon: 'none' });
		return;
	}
	bindingPhone.value = true;
	try {
		await apiBindPhone(phone);
		phoneVisible.value = false;
		uni.showToast({ title: '手机号已更新', icon: 'success' });
		await loadAccount();
	} catch (e) {}
	bindingPhone.value = false;
}

async function openLedger() {
	ledgerVisible.value = true;
	ledgerLoading.value = true;
	try {
		const page = await apiGetPointsLedger(1, 20);
		ledgers.value = page.records || [];
	} catch (e) {
		ledgers.value = [];
	}
	ledgerLoading.value = false;
}

function logout() {
	uni.showModal({
		title: '退出登录',
		content: '确定退出当前账号吗？',
		success: res => {
			if (!res.confirm) return;
			clearToken();
			loggedIn.value = false;
			summary.value = null;
			uni.showToast({ title: '已退出登录', icon: 'none' });
		}
	});
}
</script>

<template>
	<view class="settings" :class="{ 'sheet-open': settingsSheetOpen }">
		<xcx-nav title="账号设置" show-back />

		<view class="account-card" :class="{ guest: !loggedIn }">
			<view class="avatar">
				<image v-if="summary?.user.avatar" class="avatar-img" :src="summary.user.avatar" mode="aspectFill" />
				<view v-else class="avatar-fallback" :class="{ logged: loggedIn }">
					<view class="avatar-head"></view>
					<view class="avatar-body"></view>
				</view>
			</view>
			<view class="account-copy">
				<text class="account-name">{{ loggedIn ? summary?.user.nickName || summary?.user.userName || '创作者' : '未登录' }}</text>
				<text class="account-desc">
					{{ loggedIn ? `账号 ${summary?.user.userName || '-'} · ${summary?.points.balance || 0} 算力` : '登录后同步作品、收藏和会员权益' }}
				</text>
			</view>
			<button v-if="!loggedIn" class="login-btn" @click="goLogin">登录</button>
		</view>

		<view v-if="loading" class="loading">读取账号信息...</view>

		<view class="setting-list">
			<view v-for="row in settingRows" :key="row.action" class="setting-row" @click="handleRow(row.action)">
				<view>
					<text class="row-label">{{ row.label }}</text>
					<text class="row-desc">{{ row.desc }}</text>
				</view>
				<view class="arrow"></view>
			</view>
		</view>

		<view class="status-panel">
			<view class="status-item">
				<text class="status-label">会员身份</text>
				<text class="status-value">{{ summary?.membership.level || 'free' }}</text>
			</view>
			<view class="status-item">
				<text class="status-label">作品数量</text>
				<text class="status-value">{{ summary?.stats.works || 0 }}</text>
			</view>
			<view class="status-item">
				<text class="status-label">收藏数量</text>
				<text class="status-value">{{ summary?.stats.favorites || 0 }}</text>
			</view>
		</view>

		<button v-if="loggedIn" class="logout-btn" @click="logout">退出登录</button>

		<xcx-bottom-sheet v-model:show="phoneVisible" title="绑定手机号" :z-index="100" @close="phoneVisible = false">
			<input v-model="phoneValue" class="phone-input" type="number" maxlength="11" placeholder="请输入手机号" />
			<button class="sheet-primary" :loading="bindingPhone" @click="bindPhone">保存手机号</button>
		</xcx-bottom-sheet>

		<xcx-bottom-sheet v-model:show="ledgerVisible" title="算力明细" panel-class="ledger-sheet" min-height="620rpx" :z-index="100" @close="ledgerVisible = false">
			<view v-if="ledgerLoading" class="sheet-loading">读取明细...</view>
			<view v-else-if="!ledgers.length" class="sheet-empty">暂无算力明细</view>
			<scroll-view v-else scroll-y class="ledger-list">
				<view v-for="item in ledgers" :key="item.id" class="ledger-row">
					<view>
						<text class="ledger-title">{{ item.remark || item.bizType }}</text>
						<text class="ledger-time">{{ item.createdAt }}</text>
					</view>
					<text class="ledger-amount" :class="{ plus: item.changeAmount > 0 }">
						{{ item.changeAmount > 0 ? '+' : '' }}{{ item.changeAmount }}
					</text>
				</view>
			</scroll-view>
		</xcx-bottom-sheet>

		<xcx-bottom-sheet v-model:show="agreementVisible" title="隐私与协议" panel-class="agreement-sheet" min-height="760rpx" :z-index="100" @close="closeAgreement">
			<view class="agreement-tabs">
				<view class="agreement-tab" :class="{ active: activeAgreement === 'service' }" @click="activeAgreement = 'service'">
					<text>服务协议</text>
				</view>
				<view class="agreement-tab" :class="{ active: activeAgreement === 'privacy' }" @click="activeAgreement = 'privacy'">
					<text>隐私政策</text>
				</view>
			</view>
			<scroll-view scroll-y class="agreement-content">
				<view v-if="activeAgreement === 'service'" class="agreement-copy">
					<text class="agreement-title">AI创作服务协议</text>
					<text class="agreement-p">1. 使用本服务时，你可以进行图片生成、画质修复、模板编辑、会员权益购买等创作操作。</text>
					<text class="agreement-p">2. 你应保证上传素材拥有合法使用权，不得上传侵犯他人权益或违反平台规范的内容。</text>
					<text class="agreement-p">3. AI 生成结果会因提示词、素材清晰度和所选模式不同而存在差异，生成前请确认任务类型和消耗规则。</text>
					<text class="agreement-p">4. 会员权益、算力苍豆和套餐有效期以购买页、订单页和个人中心展示为准。</text>
				</view>
				<view v-else class="agreement-copy">
					<text class="agreement-title">隐私政策摘要</text>
					<text class="agreement-p">1. 为完成登录、素材上传、作品生成、订单支付和客服反馈，我们会处理必要的账号、设备和内容数据。</text>
					<text class="agreement-p">2. 你上传的图片、视频和生成结果仅用于完成对应创作、存储到我的空间或按你的操作进行预览、复制、删除。</text>
					<text class="agreement-p">3. 手机号用于账号找回和重要通知；支付信息由对应支付渠道处理，本小程序只保存订单状态。</text>
					<text class="agreement-p">4. 你可以在个人中心、账号设置、作品详情中查看、复制、收藏或删除相关数据。</text>
				</view>
			</scroll-view>
			<button class="agreement-confirm" @tap.stop="closeAgreement" @touchend.stop.prevent="closeAgreement">我知道了</button>
		</xcx-bottom-sheet>
	</view>
</template>

<style lang="scss" scoped>
.settings {
	min-height: 100vh;
	background: #f7f8fb;
	padding: 0 30rpx calc(48rpx + env(safe-area-inset-bottom));
	box-sizing: border-box;
}

.settings.sheet-open {
	height: 100vh;
	overflow: hidden;
}

.account-card {
	margin-top: 116rpx;
	min-height: 170rpx;
	border-radius: 28rpx;
	background: #fff;
	padding: 28rpx;
	display: flex;
	align-items: center;
	box-shadow: 0 12rpx 30rpx rgba(38, 43, 55, 0.04);
	box-sizing: border-box;
}

.account-card.guest {
	background: linear-gradient(135deg, #20242b, #434a57);
}

.avatar {
	width: 104rpx;
	height: 104rpx;
	border-radius: 50%;
	background: #edf0f5;
	display: flex;
	align-items: center;
	justify-content: center;
	overflow: hidden;
	flex-shrink: 0;
}

.avatar-img {
	width: 100%;
	height: 100%;
}

.avatar-fallback {
	position: relative;
	width: 58rpx;
	height: 58rpx;
	color: #a3a8b2;
}

.avatar-head,
.avatar-body {
	position: absolute;
	left: 50%;
	transform: translateX(-50%);
	background: currentColor;
}

.avatar-head {
	top: 5rpx;
	width: 25rpx;
	height: 25rpx;
	border-radius: 50%;
}

.avatar-body {
	bottom: 3rpx;
	width: 48rpx;
	height: 25rpx;
	border-radius: 25rpx 25rpx 9rpx 9rpx;
}

.avatar-fallback.logged {
	color: #6258ff;
}

.account-copy {
	margin-left: 24rpx;
	flex: 1;
	display: flex;
	flex-direction: column;
}

.account-name {
	font-size: 34rpx;
	font-weight: 900;
	color: #20242b;
}

.guest .account-name {
	color: #fff;
}

.account-desc {
	margin-top: 12rpx;
	font-size: 23rpx;
	line-height: 1.35;
	color: #7c828c;
}

.guest .account-desc {
	color: rgba(255, 255, 255, 0.72);
}

.login-btn {
	margin-left: 18rpx;
	width: 128rpx;
	height: 58rpx;
	border-radius: 29rpx;
	background: #93f6b6;
	color: #20242b;
	font-size: 24rpx;
	font-weight: 900;
	line-height: 58rpx;
}

.loading {
	margin-top: 18rpx;
	font-size: 24rpx;
	color: #8a8f99;
	text-align: center;
}

.setting-list,
.status-panel {
	margin-top: 24rpx;
	border-radius: 24rpx;
	background: #fff;
	overflow: hidden;
	box-shadow: 0 12rpx 30rpx rgba(38, 43, 55, 0.04);
}

.setting-row {
	min-height: 116rpx;
	padding: 0 28rpx;
	display: flex;
	align-items: center;
	justify-content: space-between;
	border-bottom: 2rpx solid #f0f1f4;
	box-sizing: border-box;
}

.setting-row:last-child {
	border-bottom: 0;
}

.row-label,
.row-desc {
	display: block;
}

.row-label {
	font-size: 29rpx;
	font-weight: 900;
	color: #20242b;
}

.row-desc {
	margin-top: 8rpx;
	font-size: 22rpx;
	color: #8a8f99;
}

.arrow {
	width: 16rpx;
	height: 16rpx;
	border-right: 4rpx solid #b0b5bf;
	border-top: 4rpx solid #b0b5bf;
	transform: rotate(45deg);
	box-sizing: border-box;
}

.status-panel {
	padding: 8rpx 28rpx;
}

.status-item {
	min-height: 92rpx;
	display: flex;
	align-items: center;
	justify-content: space-between;
	border-bottom: 2rpx solid #f0f1f4;
}

.status-item:last-child {
	border-bottom: 0;
}

.status-label {
	font-size: 25rpx;
	color: #7c828c;
}

.status-value {
	font-size: 27rpx;
	font-weight: 900;
	color: #20242b;
}

.logout-btn {
	margin-top: 32rpx;
	height: 88rpx;
	border-radius: 44rpx;
	background: #20242b;
	color: #fff;
	font-size: 28rpx;
	font-weight: 900;
	line-height: 88rpx;
}

.ledger-sheet {
	min-height: 620rpx;
}

.phone-input {
	margin-top: 28rpx;
	height: 88rpx;
	border-radius: 20rpx;
	background: #f4f6f9;
	padding: 0 24rpx;
	font-size: 29rpx;
	color: #20242b;
	box-sizing: border-box;
}

.sheet-primary {
	margin-top: 28rpx;
	height: 88rpx;
	border-radius: 44rpx;
	background: #20242b;
	color: #fff;
	font-size: 28rpx;
	font-weight: 900;
	line-height: 88rpx;
}

.sheet-loading,
.sheet-empty {
	padding: 120rpx 0;
	text-align: center;
	font-size: 25rpx;
	color: #8a8f99;
}

.ledger-list {
	margin-top: 18rpx;
	max-height: 500rpx;
}

.ledger-row {
	min-height: 104rpx;
	display: flex;
	align-items: center;
	justify-content: space-between;
	border-bottom: 2rpx solid #f0f1f4;
}

.ledger-title,
.ledger-time {
	display: block;
}

.ledger-title {
	font-size: 27rpx;
	font-weight: 900;
	color: #20242b;
}

.ledger-time {
	margin-top: 8rpx;
	font-size: 21rpx;
	color: #9aa0aa;
}

.ledger-amount {
	font-size: 30rpx;
	font-weight: 900;
	color: #e05a47;
}

.ledger-amount.plus {
	color: #25a85a;
}

.agreement-sheet {
	min-height: 760rpx;
}

.agreement-tabs {
	margin-top: 28rpx;
	height: 70rpx;
	border-radius: 36rpx;
	background: #f4f6f9;
	padding: 6rpx;
	display: flex;
	box-sizing: border-box;
}

.agreement-tab {
	flex: 1;
	border-radius: 31rpx;
	display: flex;
	align-items: center;
	justify-content: center;
}

.agreement-tab text {
	font-size: 26rpx;
	color: #858b95;
	font-weight: 700;
}

.agreement-tab.active {
	background: #20242b;
}

.agreement-tab.active text {
	color: #fff;
}

.agreement-content {
	margin-top: 24rpx;
	height: 430rpx;
	border-radius: 20rpx;
	background: #f8f9fc;
	padding: 26rpx 24rpx;
	box-sizing: border-box;
}

.agreement-copy {
	display: flex;
	flex-direction: column;
	padding-bottom: 20rpx;
}

.agreement-title {
	font-size: 30rpx;
	font-weight: 900;
	color: #20242b;
}

.agreement-p {
	margin-top: 20rpx;
	font-size: 25rpx;
	line-height: 38rpx;
	color: #626975;
}

.agreement-confirm {
	margin-top: 28rpx;
	height: 88rpx;
	border-radius: 44rpx;
	background: #20242b;
	color: #fff;
	font-size: 28rpx;
	font-weight: 900;
	line-height: 88rpx;
}

.agreement-confirm::after {
	border: 0;
}

</style>
