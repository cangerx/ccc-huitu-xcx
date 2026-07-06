<script setup lang="ts">
import { computed, ref } from 'vue';
import { getStatusBarStyle } from '@/utils/system';
import { onShow } from '@dcloudio/uni-app';
import { apiGetProfileSummary, type ProfileSummary } from '@/api/profile';
import { clearToken, isLogin } from '@/utils/auth';
const pageStyle = getStatusBarStyle();

const loggedIn = ref(false);
const summary = ref<ProfileSummary | null>(null);

const displayName = computed(() => {
	if (!summary.value) return '';
	return summary.value.user.nickName || summary.value.user.userName;
});

const membershipLabel = computed(() => {
	const level = summary.value?.membership.level || 'free';
	return level === 'free' ? '普通用户' : level;
});

const vipSubtitle = computed(() => {
	if (!loggedIn.value || !summary.value) return '成为VIP即可解锁更多会员权益。';
	return `当前身份：${membershipLabel.value}`;
});

onShow(async () => {
	loggedIn.value = isLogin();
	if (!loggedIn.value) {
		summary.value = null;
		return;
	}

	try {
		summary.value = await apiGetProfileSummary();
	} catch (e) {
		loggedIn.value = false;
		summary.value = null;
	}
});

const menus = [
	{ icon: 'space', label: '我的空间', url: '/pages/space/space' },
	{ icon: 'favorite', label: '我的收藏', url: '/pages/favorites/favorites' },
	{ icon: 'feedback', label: '意见与反馈', url: '/pages/feedback/feedback' },
	{ icon: 'ai', label: '个性化选项', url: '/pages/settings/settings' },
	{ icon: 'gift', label: '邀请有礼', url: '/pages/invite/invite' },
];

function goLogin() {
	if (!loggedIn.value) {
		uni.navigateTo({ url: '/pages/login/login' });
	}
}

function openVip() {
	uni.navigateTo({ url: '/pages/vip/vip' });
}

function openMenu(url: string) {
	uni.navigateTo({ url });
}

function scanCode() {
	uni.scanCode({
		onlyFromCamera: false,
		success: res => {
			const value = res.result || '';
			if (!value) return;
			if (value.startsWith('/pages/')) {
				uni.navigateTo({ url: value });
				return;
			}
			if (value.includes('/pages/')) {
				const path = value.slice(value.indexOf('/pages/'));
				uni.navigateTo({ url: path });
				return;
			}
			uni.setClipboardData({
				data: value,
				success: () => uni.showToast({ title: '扫码内容已复制', icon: 'none' }),
			});
		},
		fail: err => {
			const message = (err as any)?.errMsg || '';
			if (!message.includes('cancel')) {
				uni.showToast({ title: '扫码失败，请重试', icon: 'none' });
			}
		},
	});
}

function logout() {
	uni.showModal({
		title: '退出登录',
		content: '确定退出当前账号吗？',
		success: (res) => {
			if (!res.confirm) return;
			clearToken();
			loggedIn.value = false;
			summary.value = null;
		},
	});
}
</script>

<template>
	<view class="profile" :style="pageStyle">
		<view class="profile-actions">
			<view class="scan-icon" @click="scanCode">
				<view class="scan-corner tl"></view>
				<view class="scan-corner tr"></view>
				<view class="scan-corner bl"></view>
				<view class="scan-corner br"></view>
			</view>
			<view class="settings-icon" @click="openMenu('/pages/settings/settings')"></view>
		</view>

		<view class="user-row" @click="goLogin">
			<view class="avatar">
				<image v-if="summary?.user.avatar" class="avatar-img" :src="summary.user.avatar" mode="aspectFill" />
				<view v-else class="avatar-icon"></view>
			</view>
			<view class="user-copy">
				<text class="login-title">{{ loggedIn ? displayName : '立即登录' }}</text>
				<text v-if="loggedIn" class="role">账号 {{ summary?.user.userName || '-' }} · {{ membershipLabel }}</text>
			</view>
		</view>

		<view v-if="loggedIn && summary" class="account-panel">
			<view class="account-item">
				<text class="account-value">{{ summary.points.balance }}</text>
				<text class="account-label">可用算力</text>
			</view>
			<view class="account-divider"></view>
			<view class="account-item">
				<text class="account-value">{{ summary.stats.tasks }}</text>
				<text class="account-label">生成任务</text>
			</view>
			<view class="account-divider"></view>
			<view class="account-item">
				<text class="account-value">{{ summary.stats.works }}</text>
				<text class="account-label">我的作品</text>
			</view>
		</view>

		<xcx-vip-card class="vip-banner" :subtitle="vipSubtitle" @tap="openVip" />

		<view class="space-card" @click="openMenu('/pages/space/space')">
			<view class="menu-icon icon-space"></view>
			<text class="space-text">我的空间</text>
			<view class="arrow"></view>
		</view>

		<view class="menu-card">
			<view v-for="(menu, index) in menus.slice(1)" :key="menu.label" class="menu-item" :class="{ last: index === menus.length - 2 }" @click="openMenu(menu.url)">
				<view class="menu-icon" :class="`icon-${menu.icon}`"></view>
				<text class="menu-label">{{ menu.label }}</text>
				<view class="arrow"></view>
			</view>
		</view>

		<button v-if="loggedIn" class="logout" @click="logout">退出登录</button>
		<view class="tab-space"></view>
		<xcx-tabbar active="profile" />
	</view>
</template>

<style lang="scss" scoped>
.profile {
	min-height: 100vh;
	background: linear-gradient(135deg, #eaf4ff 0%, #e9fbef 24%, #f7f8fc 48%, #f7f8fc 100%);
	padding: calc(48rpx + var(--status-bar-height)) 28rpx 0;
	box-sizing: border-box;
}

.profile-actions {
	position: absolute;
	right: 28rpx;
	top: calc(var(--status-bar-height) + 26rpx);
	display: flex;
	align-items: center;
	gap: 28rpx;
}

.scan-icon,
.settings-icon {
	position: relative;
	width: 42rpx;
	height: 42rpx;
	color: #20242b;
}

.settings-icon::before,
.settings-icon::after {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.scan-corner {
	position: absolute;
	width: 12rpx;
	height: 12rpx;
	box-sizing: border-box;
}

.scan-corner.tl {
	left: 4rpx;
	top: 4rpx;
	border-left: 4rpx solid currentColor;
	border-top: 4rpx solid currentColor;
	border-radius: 4rpx 0 0 0;
}

.scan-corner.tr {
	right: 4rpx;
	top: 4rpx;
	border-right: 4rpx solid currentColor;
	border-top: 4rpx solid currentColor;
	border-radius: 0 4rpx 0 0;
}

.scan-corner.bl {
	left: 4rpx;
	bottom: 4rpx;
	border-left: 4rpx solid currentColor;
	border-bottom: 4rpx solid currentColor;
	border-radius: 0 0 0 4rpx;
}

.scan-corner.br {
	right: 4rpx;
	bottom: 4rpx;
	border-right: 4rpx solid currentColor;
	border-bottom: 4rpx solid currentColor;
	border-radius: 0 0 4rpx 0;
}

.settings-icon::before {
	left: 5rpx;
	top: 5rpx;
	width: 32rpx;
	height: 32rpx;
	border: 5rpx solid currentColor;
	border-radius: 50%;
}

.settings-icon::after {
	left: 17rpx;
	top: 17rpx;
	width: 8rpx;
	height: 8rpx;
	border-radius: 50%;
	background: currentColor;
	box-shadow: 0 -17rpx 0 -2rpx currentColor, 0 17rpx 0 -2rpx currentColor, 17rpx 0 0 -2rpx currentColor, -17rpx 0 0 -2rpx currentColor;
}

.user-row {
	display: flex;
	align-items: center;
	margin-top: 112rpx;
}

.avatar {
	width: 108rpx;
	height: 108rpx;
	border-radius: 50%;
	border: 3rpx solid #dadee6;
	background: #eef0f4;
	display: flex;
	align-items: center;
	justify-content: center;
}

.avatar-icon {
	position: relative;
	width: 54rpx;
	height: 54rpx;
}

.avatar-icon::before,
.avatar-icon::after {
	content: '';
	position: absolute;
	left: 50%;
	transform: translateX(-50%);
	background: #b5b8c0;
}

.avatar-icon::before {
	top: 4rpx;
	width: 24rpx;
	height: 24rpx;
	border-radius: 50%;
}

.avatar-icon::after {
	bottom: 2rpx;
	width: 46rpx;
	height: 24rpx;
	border-radius: 24rpx 24rpx 8rpx 8rpx;
}

.avatar-img {
	width: 100%;
	height: 100%;
	border-radius: 50%;
}

.user-copy {
	margin-left: 28rpx;
	display: flex;
	flex-direction: column;
}

.login-title {
	font-size: 34rpx;
	font-weight: 800;
	color: #20242b;
}

.role {
	margin-top: 12rpx;
	font-size: 24rpx;
	color: #8d8f96;
}

.account-panel {
	margin-top: 34rpx;
	height: 124rpx;
	border-radius: 18rpx;
	background: #fff;
	box-shadow: 0 10rpx 28rpx rgba(28, 31, 44, 0.03);
	display: flex;
	align-items: center;
}

.account-item {
	flex: 1;
	height: 100%;
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
}

.account-value {
	font-size: 38rpx;
	font-weight: 800;
	color: #20242b;
	line-height: 1;
}

.account-label {
	margin-top: 16rpx;
	font-size: 24rpx;
	color: #8d8f96;
}

.account-divider {
	width: 2rpx;
	height: 54rpx;
	background: #eef0f4;
}

.space-card,
.menu-card {
	margin-top: 28rpx;
	background: #fff;
	border-radius: 20rpx;
	box-shadow: 0 10rpx 28rpx rgba(28, 31, 44, 0.03);
}

.space-card {
	height: 104rpx;
	padding: 0 24rpx;
	display: flex;
	align-items: center;
}

.space-text,
.menu-label {
	flex: 1;
	margin-left: 28rpx;
	font-size: 30rpx;
	font-weight: 700;
	color: #20242b;
}

.menu-card {
	padding: 0 24rpx;
}

.menu-item {
	height: 112rpx;
	display: flex;
	align-items: center;
	border-bottom: 2rpx solid #f0f1f4;
}

.menu-item.last {
	border-bottom: 0;
}

.menu-icon {
	position: relative;
	width: 52rpx;
	height: 52rpx;
	border-radius: 14rpx;
	background: #f6f7fa;
	color: #20242b;
}

.menu-icon::before,
.menu-icon::after {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.icon-space::before {
	left: 12rpx;
	top: 12rpx;
	width: 28rpx;
	height: 28rpx;
	border: 4rpx solid currentColor;
	border-radius: 7rpx;
	transform: rotate(45deg);
}

.icon-space::after {
	left: 20rpx;
	top: 21rpx;
	width: 12rpx;
	height: 12rpx;
	border: 3rpx solid currentColor;
	border-radius: 4rpx;
	background: #f6f7fa;
}

.icon-favorite::before {
	left: 10rpx;
	top: 10rpx;
	width: 32rpx;
	height: 30rpx;
	background: currentColor;
	transform: rotate(35deg);
	border-radius: 4rpx;
}

.icon-favorite::after {
	left: 10rpx;
	top: 10rpx;
	width: 32rpx;
	height: 30rpx;
	background: #f6f7fa;
	transform: rotate(35deg) scale(0.64);
	border-radius: 3rpx;
}

.icon-feedback::before {
	left: 12rpx;
	top: 9rpx;
	width: 28rpx;
	height: 34rpx;
	border: 4rpx solid currentColor;
	border-radius: 7rpx;
}

.icon-feedback::after {
	left: 18rpx;
	top: 18rpx;
	width: 16rpx;
	height: 4rpx;
	border-radius: 3rpx;
	background: currentColor;
	box-shadow: 0 9rpx 0 currentColor;
}

.icon-ai::before {
	content: 'AI';
	left: 8rpx;
	top: 13rpx;
	width: 36rpx;
	height: 24rpx;
	line-height: 24rpx;
	text-align: center;
	border: 3rpx solid currentColor;
	border-radius: 6rpx;
	font-size: 17rpx;
	font-weight: 900;
	color: currentColor;
}

.icon-gift::before {
	left: 10rpx;
	top: 20rpx;
	width: 32rpx;
	height: 24rpx;
	border: 4rpx solid currentColor;
	border-radius: 5rpx;
}

.icon-gift::after {
	left: 23rpx;
	top: 14rpx;
	width: 6rpx;
	height: 30rpx;
	background: currentColor;
	box-shadow: -11rpx 7rpx 0 -1rpx currentColor, 11rpx 7rpx 0 -1rpx currentColor;
}

.arrow {
	width: 17rpx;
	height: 17rpx;
	border-right: 4rpx solid #a0a2a9;
	border-top: 4rpx solid #a0a2a9;
	transform: rotate(45deg);
	box-sizing: border-box;
}

.logout {
	margin-top: 34rpx;
	height: 88rpx;
	line-height: 88rpx;
	border-radius: 16rpx;
	background: #fff;
	color: #e0514d;
	font-size: 28rpx;
	border: 0;
}

.logout::after {
	border: 0;
}

.tab-space {
	height: 220rpx;
}
</style>
