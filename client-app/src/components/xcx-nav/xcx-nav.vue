<script setup lang="ts">
import { computed, ref } from 'vue';

const props = withDefaults(
	defineProps<{
		title?: string;
		showBack?: boolean;
		light?: boolean;
		rightText?: string;
		transparent?: boolean;
	}>(),
	{
		title: '',
		showBack: false,
		light: false,
		rightText: '',
		transparent: true,
	},
);

const statusBarHeight = ref(20);
const menuButtonRight = ref(0);
const menuButtonWidth = ref(0);

try {
	const info = uni.getSystemInfoSync();
	statusBarHeight.value = info.statusBarHeight || 20;

	// #ifdef MP-WEIXIN
	const capsule = uni.getMenuButtonBoundingClientRect?.();
	if (capsule) {
		menuButtonRight.value = Math.max(0, info.windowWidth - capsule.left);
		menuButtonWidth.value = capsule.width;
	}
	// #endif
} catch (e) {}

const navClass = computed(() => ({ light: props.light, transparent: props.transparent }));
const barStyle = computed(() => ({
	paddingTop: `${statusBarHeight.value}px`,
	'--capsule-right': `${menuButtonRight.value}px`,
	'--capsule-width': `${menuButtonWidth.value}px`,
}));

function goBack() {
	const pages = getCurrentPages();
	if (pages.length > 1) {
		uni.navigateBack();
	} else {
		uni.reLaunch({ url: '/pages/home/home' });
	}
}
</script>

<template>
	<view class="xcx-nav" :class="navClass" :style="barStyle">
		<view class="nav-inner">
			<view class="nav-side">
				<view v-if="showBack" class="back-hit" @click="goBack">
					<view class="back-icon"></view>
				</view>
			</view>
			<text class="nav-title">{{ title }}</text>
			<view class="nav-side nav-right">
				<slot name="right">
					<text v-if="rightText" class="right-text">{{ rightText }}</text>
				</slot>
			</view>
		</view>
	</view>
</template>

<style lang="scss" scoped>
.xcx-nav {
	position: relative;
	z-index: 20;
	background: #fff;
	color: #20242b;
}

.xcx-nav.transparent {
	background: transparent;
}

.xcx-nav.light {
	color: #fff;
}

.nav-inner {
	position: relative;
	height: 88rpx;
	display: flex;
	align-items: center;
	justify-content: center;
	padding: 0 calc(28rpx + var(--capsule-right, 0px)) 0 28rpx;
	box-sizing: border-box;
}

.nav-side {
	position: absolute;
	left: 28rpx;
	top: 0;
	height: 88rpx;
	display: flex;
	align-items: center;
}

.nav-right {
	left: auto;
	right: calc(28rpx + var(--capsule-right, 0px));
}

.back-hit {
	width: 72rpx;
	height: 72rpx;
	display: flex;
	align-items: center;
	justify-content: flex-start;
}

.back-icon {
	width: 24rpx;
	height: 24rpx;
	border-left: 5rpx solid currentColor;
	border-bottom: 5rpx solid currentColor;
	transform: rotate(45deg);
	box-sizing: border-box;
}

.nav-title {
	max-width: calc(100vw - 260rpx - var(--capsule-right, 0px));
	font-size: 34rpx;
	font-weight: 700;
	color: currentColor;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.right-text {
	height: 60rpx;
	line-height: 60rpx;
	padding: 0 26rpx;
	border-radius: 32rpx;
	background: #f7f7fb;
	font-size: 26rpx;
	color: #20242b;
}
</style>
