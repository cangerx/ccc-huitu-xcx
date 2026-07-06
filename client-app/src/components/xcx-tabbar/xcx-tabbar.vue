<script setup lang="ts">
import { ref } from 'vue';

type TabKey = 'home' | 'templates' | 'tools' | 'profile';

type TabItem = {
	key: TabKey;
	label: string;
	icon: string;
	url: string;
};

const props = defineProps<{
	active: TabKey;
}>();

const switching = ref(false);

const tabs: TabItem[] = [
	{ key: 'home', label: '首页', icon: 'home', url: '/pages/home/home' },
	{ key: 'templates', label: '模板', icon: 'template', url: '/pages/templates/templates' },
	{ key: 'tools', label: '工具', icon: 'tools', url: '/pages/tools/tools' },
	{ key: 'profile', label: '我的', icon: 'profile', url: '/pages/profile/profile' },
];

function switchPage(item: TabItem) {
	if (item.key === props.active || switching.value) return;
	switching.value = true;
	uni.reLaunch({
		url: item.url,
		fail: () => {
			uni.showToast({ title: '页面切换失败，请重试', icon: 'none' });
		},
		complete: () => {
			switching.value = false;
		},
	});
}
</script>

<template>
	<view class="custom-tabbar" @tap.stop @touchmove.stop>
		<view v-for="item in tabs" :key="item.key" class="tab-item" @tap.stop="switchPage(item)">
			<view class="tab-icon" :class="[`icon-${item.icon}`, { active: item.key === active }]"></view>
			<text class="tab-label" :class="{ active: item.key === active }">{{ item.label }}</text>
		</view>
	</view>
</template>

<style lang="scss" scoped>
.custom-tabbar {
	position: fixed;
	left: 0;
	right: 0;
	bottom: 0;
	height: calc(126rpx + env(safe-area-inset-bottom));
	background: rgba(255, 255, 255, 0.96);
	border-top: 2rpx solid #eff0f3;
	box-shadow: 0 -8rpx 30rpx rgba(34, 38, 48, 0.05);
	display: flex;
	justify-content: space-around;
	padding-top: 16rpx;
	box-sizing: border-box;
	z-index: 120;
}

.tab-item {
	width: 25%;
	display: flex;
	flex-direction: column;
	align-items: center;
}

.tab-icon {
	position: relative;
	width: 50rpx;
	height: 50rpx;
	border-radius: 18rpx;
	color: #8a8d94;
	box-sizing: border-box;
}

.tab-icon::before,
.tab-icon::after {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.tab-icon.active {
	background: #20242b;
	color: #fff;
}

.icon-home::before {
	left: 14rpx;
	top: 12rpx;
	width: 24rpx;
	height: 24rpx;
	background: currentColor;
	border-radius: 7rpx;
	transform: rotate(45deg);
}

.icon-home::after {
	left: 17rpx;
	top: 25rpx;
	width: 18rpx;
	height: 17rpx;
	background: #fff;
	border-radius: 4rpx 4rpx 7rpx 7rpx;
}

.icon-home.active::after {
	background: #20242b;
}

.icon-template::before {
	left: 10rpx;
	top: 9rpx;
	width: 32rpx;
	height: 34rpx;
	border: 5rpx solid currentColor;
	border-radius: 8rpx;
}

.icon-template::after {
	left: 25rpx;
	top: 10rpx;
	width: 5rpx;
	height: 32rpx;
	background: currentColor;
	box-shadow: -15rpx 15rpx 0 -1rpx currentColor, 15rpx 15rpx 0 -1rpx currentColor;
}

.icon-tools::before {
	left: 12rpx;
	top: 12rpx;
	width: 28rpx;
	height: 28rpx;
	border: 5rpx solid currentColor;
	border-radius: 10rpx;
}

.icon-tools::after {
	left: 24rpx;
	top: 6rpx;
	width: 6rpx;
	height: 40rpx;
	background: currentColor;
	box-shadow: -11rpx 11rpx 0 -2rpx currentColor, 11rpx 11rpx 0 -2rpx currentColor;
	transform: rotate(45deg);
}

.icon-profile::before {
	left: 17rpx;
	top: 7rpx;
	width: 18rpx;
	height: 18rpx;
	border: 5rpx solid currentColor;
	border-radius: 50%;
}

.icon-profile::after {
	left: 10rpx;
	top: 30rpx;
	width: 32rpx;
	height: 17rpx;
	border: 5rpx solid currentColor;
	border-radius: 18rpx 18rpx 6rpx 6rpx;
}

.tab-label {
	margin-top: 10rpx;
	font-size: 24rpx;
	color: #8a8d94;
	line-height: 1;
}

.tab-label.active {
	color: #20242b;
	font-weight: 600;
}
</style>
