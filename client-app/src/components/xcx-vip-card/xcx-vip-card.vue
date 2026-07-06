<script setup lang="ts">
defineOptions({
	name: 'XcxVipCard',
});

withDefaults(defineProps<{
	title?: string;
	subtitle?: string;
	buttonText?: string;
	disabled?: boolean;
}>(), {
	title: '苍图设计室',
	subtitle: '成为VIP即可解锁更多会员权益。',
	buttonText: '立即开通',
	disabled: false,
});
</script>

<template>
	<view class="xcx-vip-card vip-banner" :class="{ disabled }">
		<view>
			<view class="vip-title-row">
				<text class="vip-title">{{ title }}</text>
				<view class="vip-mark"><view class="vip-diamond"></view><text>VIP</text></view>
			</view>
			<text class="vip-sub">{{ subtitle }}</text>
		</view>
		<view class="vip-btn">
			<text class="vip-btn-text">{{ buttonText }}</text>
		</view>
	</view>
</template>

<style lang="scss" scoped>
.xcx-vip-card {
	margin-top: 50rpx;
	height: 150rpx;
	border-radius: 20rpx;
	background: radial-gradient(circle at 75% 50%, rgba(255, 201, 165, 0.35), transparent 28%), linear-gradient(135deg, #171719, #090909);
	padding: 28rpx 32rpx;
	display: flex;
	align-items: center;
	justify-content: space-between;
	box-sizing: border-box;
	overflow: hidden;
}

.xcx-vip-card.disabled {
	opacity: 0.58;
	pointer-events: none;
}

.vip-title-row {
	display: flex;
	align-items: center;
}

.vip-title,
.vip-mark text {
	font-size: 33rpx;
	font-weight: 900;
	color: #ffd1b4;
}

.vip-mark {
	margin-left: 16rpx;
	display: flex;
	align-items: center;
	gap: 7rpx;
}

.vip-diamond {
	width: 18rpx;
	height: 18rpx;
	border-radius: 3rpx;
	background: linear-gradient(135deg, #ffe5cf, #f6a770);
	transform: rotate(45deg);
	box-shadow: 0 0 12rpx rgba(255, 207, 167, 0.35);
}

.vip-sub {
	display: block;
	margin-top: 14rpx;
	font-size: 24rpx;
	color: #ffd9c6;
}

.vip-btn {
	width: 134rpx;
	height: 54rpx;
	border-radius: 36rpx;
	background: #ffd0b1;
	display: flex;
	align-items: center;
	justify-content: center;
}

.vip-btn-text {
	font-size: 25rpx;
	font-weight: 800;
	color: #3a2218;
}
</style>
