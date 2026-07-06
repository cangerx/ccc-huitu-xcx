<script setup lang="ts">
defineOptions({
	name: 'XcxCloseIcon',
});

withDefaults(defineProps<{
	size?: 'small' | 'normal';
}>(), {
	size: 'normal',
});
</script>

<template>
	<view class="close-icon" :class="`size-${size}`"></view>
</template>

<style lang="scss" scoped>
.close-icon {
	position: relative;
	width: 28rpx;
	height: 28rpx;
	color: currentColor;
	display: block;
}

.close-icon::before,
.close-icon::after {
	content: '';
	position: absolute;
	left: 50%;
	top: 50%;
	width: 30rpx;
	height: 4rpx;
	border-radius: 999rpx;
	background: currentColor;
	transform-origin: center;
}

.close-icon::before {
	transform: translate(-50%, -50%) rotate(45deg);
}

.close-icon::after {
	transform: translate(-50%, -50%) rotate(-45deg);
}

.close-icon.size-small {
	width: 22rpx;
	height: 22rpx;
}

.close-icon.size-small::before,
.close-icon.size-small::after {
	width: 24rpx;
	height: 4rpx;
}
</style>
