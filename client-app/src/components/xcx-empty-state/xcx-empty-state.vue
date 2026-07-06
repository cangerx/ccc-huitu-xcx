<script setup lang="ts">
defineOptions({
	name: 'XcxEmptyState',
});

withDefaults(defineProps<{
	title: string;
	description?: string;
	actionText?: string;
	image?: 'empty' | 'search' | 'network' | 'error' | 'asset';
	full?: boolean;
}>(), {
	description: '',
	actionText: '',
	image: 'search',
	full: true,
});

const emit = defineEmits<{
	(e: 'action'): void;
}>();
</script>

<template>
	<view class="xcx-empty-state" :class="[`image-${image}`, { compact: !full }]">
		<slot name="image">
			<view class="empty-illu">
				<view class="empty-page one"></view>
				<view class="empty-page two"></view>
				<view class="empty-search"></view>
			</view>
		</slot>
		<text class="empty-title">{{ title }}</text>
		<text v-if="description" class="empty-sub">{{ description }}</text>
		<button v-if="actionText" class="empty-reset" @tap="emit('action')">{{ actionText }}</button>
	</view>
</template>

<style lang="scss" scoped>
.xcx-empty-state {
	margin-top: 34rpx;
	min-height: 560rpx;
	border-radius: 28rpx;
	background: #f8f9fc;
	border: 2rpx solid #eef0f4;
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	box-sizing: border-box;
}

.xcx-empty-state.compact {
	min-height: 360rpx;
}

.empty-illu {
	position: relative;
	width: 210rpx;
	height: 166rpx;
}

.empty-page {
	position: absolute;
	width: 86rpx;
	height: 118rpx;
	border-radius: 16rpx;
	background: #fff;
	border: 2rpx solid #e4e7ee;
	box-shadow: 0 10rpx 26rpx rgba(32, 36, 43, 0.05);
}

.empty-page::before,
.empty-page::after {
	content: '';
	position: absolute;
	left: 16rpx;
	right: 16rpx;
	height: 7rpx;
	border-radius: 6rpx;
	background: #dfe3eb;
}

.empty-page::before {
	top: 26rpx;
}

.empty-page::after {
	top: 48rpx;
	box-shadow: 0 22rpx 0 #edf0f5;
}

.empty-page.one {
	left: 28rpx;
	top: 18rpx;
	transform: rotate(-9deg);
}

.empty-page.two {
	right: 28rpx;
	top: 8rpx;
	transform: rotate(8deg);
}

.empty-search {
	position: absolute;
	left: 78rpx;
	top: 74rpx;
	width: 68rpx;
	height: 68rpx;
	border-radius: 50%;
	border: 8rpx solid #c9ced8;
	background: rgba(248, 249, 252, 0.9);
	box-sizing: border-box;
}

.empty-search::after {
	content: '';
	position: absolute;
	right: -32rpx;
	bottom: -16rpx;
	width: 45rpx;
	height: 9rpx;
	border-radius: 8rpx;
	background: #c9ced8;
	transform: rotate(42deg);
	transform-origin: left center;
}

.empty-title {
	margin-top: 18rpx;
	font-size: 30rpx;
	font-weight: 900;
	color: #20242b;
}

.empty-sub {
	margin-top: 14rpx;
	font-size: 24rpx;
	color: #8b9099;
}

.empty-reset {
	margin-top: 32rpx;
	width: 240rpx;
	height: 76rpx;
	line-height: 76rpx;
	border-radius: 38rpx;
	background: #20242b;
	color: #fff;
	font-size: 26rpx;
	font-weight: 800;
}

.empty-reset::after {
	border: 0;
}

.image-empty .empty-search,
.image-asset .empty-search {
	border-radius: 18rpx;
	border-width: 0;
	background: #d6dbe5;
}

.image-empty .empty-search::after,
.image-asset .empty-search::after {
	display: none;
}

.image-network .empty-search {
	border-color: #d7dce5;
	border-style: dashed;
}

.image-error .empty-search {
	border-color: #f2c1b9;
	background: rgba(255, 247, 245, 0.95);
}
</style>
