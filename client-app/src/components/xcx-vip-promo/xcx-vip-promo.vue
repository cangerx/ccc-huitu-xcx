<script setup lang="ts">
defineProps<{
	visible: boolean;
}>();

const emit = defineEmits<{
	(e: 'close'): void;
	(e: 'open'): void;
}>();

let closeLocked = false;

function closePromo() {
	if (closeLocked) return;
	closeLocked = true;
	emit('close');
	setTimeout(() => {
		closeLocked = false;
	}, 120);
}

function openVip() {
	emit('open');
}

const vipRights = [
	{ label: '无限抠图', icon: 'cutout' },
	{ label: 'AI消除', icon: 'eraser' },
	{ label: '专属素材', icon: 'asset' },
	{ label: '专属模板', icon: 'template' },
	{ label: '更多权益', icon: 'more' },
];
</script>

<template>
	<view v-if="visible" class="vip-mask" @touchmove.stop.prevent @touchend.stop.prevent="closePromo" @tap="closePromo">
		<view class="vip-close" @touchend.stop.prevent="closePromo" @tap.stop="closePromo">
			<view class="vip-close-bg"></view>
			<xcx-close-icon class="close-icon" />
		</view>
		<view class="vip-sheet" @touchmove.stop @touchend.stop @tap.stop>
			<view class="vip-hero">
				<view class="vip-glow"></view>
				<view class="vip-copy">
					<text class="vip-small">恭喜获得限时福利</text>
					<text class="vip-main">1.1元开通会员</text>
				</view>
				<view class="vip-object">
					<view class="vip-shadow"></view>
					<view class="vip-box"><view class="vip-box-gem"></view></view>
					<view class="vip-ring"></view>
					<view class="vip-spark one"></view>
					<view class="vip-spark two"></view>
				</view>
			</view>
			<view class="vip-panel">
				<view class="vip-benefit-title">
					<view></view>
					<text>开通可畅享VIP专属权益</text>
					<view></view>
				</view>
				<view class="vip-rights">
					<view v-for="item in vipRights" :key="item.label" class="vip-right">
						<view class="vip-right-icon" :class="`vip-icon-${item.icon}`"></view>
						<text>{{ item.label }}</text>
					</view>
				</view>
				<button class="vip-open" @tap="openVip">立即开通</button>
			</view>
		</view>
	</view>
</template>

<style lang="scss" scoped>
.vip-mask {
	position: fixed;
	left: 0;
	right: 0;
	top: 0;
	bottom: 0;
	z-index: 999;
	background: rgba(0, 0, 0, 0.55);
	display: flex;
	align-items: flex-end;
	justify-content: center;
	touch-action: none;
}

.vip-sheet {
	position: relative;
	width: 750rpx;
	height: 616rpx;
	border-radius: 34rpx 34rpx 0 0;
	overflow: visible;
	background: #000;
	padding-bottom: env(safe-area-inset-bottom);
	box-sizing: border-box;
}

.vip-close {
	position: absolute;
	right: 34rpx;
	bottom: 584rpx;
	width: 72rpx;
	height: 72rpx;
	border-radius: 50%;
	background: transparent;
	display: flex;
	align-items: center;
	justify-content: center;
	z-index: 20;
	color: #fff;
}

.vip-close-bg {
	position: absolute;
	left: 8rpx;
	right: 8rpx;
	top: 8rpx;
	bottom: 8rpx;
	border-radius: 50%;
	background: rgba(255, 255, 255, 0.18);
	border: 2rpx solid rgba(255, 255, 255, 0.28);
	box-sizing: border-box;
}

.vip-hero {
	position: relative;
	height: 210rpx;
	border-radius: 34rpx 34rpx 0 0;
	background:
		radial-gradient(circle at 20% 76%, rgba(255, 255, 255, 0.18), transparent 18%),
		radial-gradient(circle at 82% 28%, rgba(255, 163, 80, 0.58), transparent 26%),
		radial-gradient(circle at 52% 6%, rgba(255, 78, 153, 0.62), transparent 34%),
		linear-gradient(135deg, #171422 0%, #b44f7b 42%, #231d3a 72%, #09090f 100%);
	overflow: hidden;
}

.vip-glow {
	position: absolute;
	left: -38rpx;
	top: 18rpx;
	width: 380rpx;
	height: 222rpx;
	border-radius: 50%;
	background: radial-gradient(ellipse, rgba(255, 194, 117, 0.52), rgba(255, 194, 117, 0));
}

.vip-copy {
	position: absolute;
	left: 48rpx;
	top: 70rpx;
	display: flex;
	flex-direction: column;
	z-index: 2;
}

.vip-small {
	font-size: 35rpx;
	line-height: 1;
	font-weight: 800;
	color: #fff;
}

.vip-main {
	margin-top: 24rpx;
	font-size: 48rpx;
	line-height: 1;
	font-weight: 900;
	color: #fff7ee;
	text-shadow: 0 4rpx 18rpx rgba(0, 0, 0, 0.2);
}

.vip-object {
	position: absolute;
	right: 86rpx;
	top: -18rpx;
	width: 206rpx;
	height: 202rpx;
}

.vip-shadow {
	position: absolute;
	left: 18rpx;
	right: 2rpx;
	bottom: 18rpx;
	height: 46rpx;
	border-radius: 50%;
	background: rgba(0, 0, 0, 0.32);
	transform: rotate(-12deg);
}

.vip-box {
	position: absolute;
	right: 18rpx;
	top: 28rpx;
	width: 126rpx;
	height: 126rpx;
	border-radius: 30rpx;
	background: linear-gradient(135deg, #1d1b25, #ff984d);
	box-shadow: 0 12rpx 28rpx rgba(0, 0, 0, 0.32);
	transform: rotate(-10deg);
	display: flex;
	align-items: center;
	justify-content: center;
	z-index: 2;
}

.vip-box::before,
.vip-box::after {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.vip-box::before {
	left: 0;
	right: 0;
	top: 46rpx;
	height: 12rpx;
	background: rgba(255, 205, 158, 0.54);
}

.vip-box::after {
	left: 49rpx;
	top: 0;
	width: 18rpx;
	height: 126rpx;
	background: rgba(255, 210, 166, 0.5);
}

.vip-box-gem {
	position: relative;
	width: 62rpx;
	height: 62rpx;
	border-radius: 12rpx;
	background: linear-gradient(135deg, #ffe0b7, #d48645);
	transform: rotate(45deg);
	z-index: 1;
}

.vip-box-gem::before {
	content: '';
	position: absolute;
	left: 14rpx;
	top: 14rpx;
	width: 30rpx;
	height: 30rpx;
	border-radius: 7rpx;
	background: rgba(60, 39, 31, 0.28);
}

.vip-box-gem::after {
	content: '';
	position: absolute;
	left: 9rpx;
	top: 9rpx;
	width: 16rpx;
	height: 16rpx;
	border-radius: 5rpx;
	background: rgba(255, 245, 220, 0.55);
}

.vip-ring {
	position: absolute;
	left: 0;
	top: 70rpx;
	width: 210rpx;
	height: 70rpx;
	border-radius: 50%;
	border: 11rpx solid rgba(255, 210, 142, 0.88);
	border-left-color: #a5ffe7;
	border-bottom-color: #ff65cf;
	transform: rotate(-16deg);
	box-sizing: border-box;
}

.vip-spark {
	position: absolute;
	width: 18rpx;
	height: 18rpx;
	border-radius: 50%;
	background: #fff5cf;
	box-shadow: 0 0 20rpx rgba(255, 245, 207, 0.8);
	z-index: 3;
}

.vip-spark.one {
	right: 8rpx;
	top: 28rpx;
}

.vip-spark.two {
	left: 28rpx;
	top: 42rpx;
	width: 12rpx;
	height: 12rpx;
	background: #9fffe8;
}

.vip-panel {
	position: relative;
	height: 406rpx;
	background: linear-gradient(180deg, #020202 0%, #000 100%);
	padding: 42rpx 32rpx 24rpx;
	box-sizing: border-box;
}

.vip-benefit-title {
	display: flex;
	align-items: center;
	justify-content: center;
	gap: 22rpx;
}

.vip-benefit-title view {
	width: 138rpx;
	height: 3rpx;
	background: linear-gradient(90deg, transparent, rgba(255, 212, 185, 0.72));
}

.vip-benefit-title view:last-child {
	background: linear-gradient(90deg, rgba(255, 212, 185, 0.72), transparent);
}

.vip-benefit-title text {
	font-size: 26rpx;
	font-weight: 800;
	color: #ffe0cf;
}

.vip-rights {
	margin-top: 30rpx;
	display: flex;
	justify-content: space-between;
}

.vip-right {
	width: 132rpx;
	display: flex;
	flex-direction: column;
	align-items: center;
}

.vip-right-icon {
	position: relative;
	width: 92rpx;
	height: 92rpx;
	border-radius: 50%;
	background: radial-gradient(circle at 35% 25%, rgba(255, 230, 205, 0.24), rgba(255, 255, 255, 0.06) 45%, rgba(0, 0, 0, 0.7) 100%);
	border: 2rpx solid rgba(255, 220, 192, 0.18);
	box-sizing: border-box;
}

.vip-right text {
	margin-top: 18rpx;
	font-size: 25rpx;
	line-height: 1;
	font-weight: 600;
	color: #fff;
	white-space: nowrap;
}

.vip-right-icon::before,
.vip-right-icon::after {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.vip-icon-cutout::before {
	left: 26rpx;
	top: 26rpx;
	width: 40rpx;
	height: 40rpx;
	border-radius: 50%;
	border: 6rpx dashed #ffd2b8;
}

.vip-icon-eraser::before {
	left: 28rpx;
	top: 32rpx;
	width: 38rpx;
	height: 24rpx;
	border-radius: 7rpx;
	border: 6rpx solid #ffd2b8;
	transform: rotate(-42deg);
}

.vip-icon-eraser::after {
	left: 28rpx;
	top: 61rpx;
	width: 40rpx;
	height: 4rpx;
	border-radius: 3rpx;
	background: #ffd2b8;
}

.vip-icon-asset::before {
	left: 27rpx;
	top: 28rpx;
	width: 39rpx;
	height: 34rpx;
	border: 6rpx solid #ffd2b8;
	border-radius: 10rpx;
}

.vip-icon-asset::after {
	left: 28rpx;
	top: 26rpx;
	width: 38rpx;
	height: 16rpx;
	border-radius: 10rpx 10rpx 0 0;
	border: 6rpx solid #ffd2b8;
	border-bottom: 0;
}

.vip-icon-template::before {
	left: 25rpx;
	top: 25rpx;
	width: 44rpx;
	height: 44rpx;
	border: 6rpx solid #ffd2b8;
	border-radius: 6rpx;
}

.vip-icon-template::after {
	left: 46rpx;
	top: 25rpx;
	width: 6rpx;
	height: 44rpx;
	background: #ffd2b8;
	box-shadow: -21rpx 21rpx 0 -2rpx #ffd2b8, 21rpx 21rpx 0 -2rpx #ffd2b8;
}

.vip-icon-more::before {
	left: 25rpx;
	top: 25rpx;
	width: 17rpx;
	height: 17rpx;
	border-radius: 7rpx;
	border: 6rpx solid #ffd2b8;
	box-shadow: 25rpx 0 0 -5rpx #ffd2b8, 0 25rpx 0 -5rpx #ffd2b8, 25rpx 25rpx 0 -5rpx #ffd2b8;
}

.vip-open {
	margin: 40rpx 0 0;
	height: 88rpx;
	line-height: 88rpx;
	border-radius: 50rpx;
	background: linear-gradient(90deg, #ffd5bd, #ffae77);
	color: #211713;
	font-size: 34rpx;
	font-weight: 900;
	border: 0;
	box-shadow: 0 10rpx 26rpx rgba(255, 170, 112, 0.26);
}

.vip-open::after {
	border: 0;
}


.vip-close .close-icon {
	position: relative;
	z-index: 2;
	width: 30rpx;
	height: 30rpx;
}

.vip-close .close-icon::before,
.vip-close .close-icon::after {
	width: 34rpx;
	height: 4rpx;
}

</style>
