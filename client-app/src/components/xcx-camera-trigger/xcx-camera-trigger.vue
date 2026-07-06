<script setup lang="ts">
import { computed } from 'vue';
import { chooseImages, type XcxChosenImage } from '@/utils/media';

const props = withDefaults(defineProps<{
	count?: number;
	fallbackName?: string;
	size?: 'small' | 'normal';
	disabled?: boolean;
}>(), {
	count: 1,
	fallbackName: 'camera.jpg',
	size: 'normal',
	disabled: false,
});

const emit = defineEmits<{
	(e: 'take', images: XcxChosenImage[]): void;
	(e: 'fail', message: string): void;
}>();

const classes = computed(() => ({
	'size-small': props.size === 'small',
	disabled: props.disabled,
}));

function take() {
	if (props.disabled) return;
	chooseImages({ count: props.count, fallbackName: props.fallbackName }, (images) => {
		if (!images.length) {
			const message = '图片读取失败，请重试';
			uni.showToast({ title: message, icon: 'none' });
			emit('fail', message);
			return;
		}
		emit('take', images);
	});
}

defineExpose({ take });
</script>

<template>
	<view class="xcx-camera-trigger" :class="classes" @tap.stop="take">
		<slot>
			<view class="camera-icon"></view>
		</slot>
	</view>
</template>

<style lang="scss" scoped>
.xcx-camera-trigger {
	display: flex;
	align-items: center;
	justify-content: center;
	color: #20242b;
}

.xcx-camera-trigger.disabled {
	opacity: 0.45;
	pointer-events: none;
}

.camera-icon {
	position: relative;
	width: 40rpx;
	height: 34rpx;
	border: 4rpx solid currentColor;
	border-radius: 10rpx;
	box-sizing: border-box;
}

.camera-icon::before {
	content: '';
	position: absolute;
	left: 9rpx;
	top: -11rpx;
	width: 15rpx;
	height: 10rpx;
	border-radius: 4rpx 4rpx 0 0;
	background: currentColor;
}

.camera-icon::after {
	content: '';
	position: absolute;
	left: 10rpx;
	top: 7rpx;
	width: 12rpx;
	height: 12rpx;
	border: 4rpx solid currentColor;
	border-radius: 50%;
	background: #fff;
	box-sizing: border-box;
}

.size-small .camera-icon {
	width: 36rpx;
	height: 30rpx;
	border-radius: 9rpx;
}

.size-small .camera-icon::before {
	left: 8rpx;
	top: -10rpx;
	width: 15rpx;
	height: 9rpx;
}

.size-small .camera-icon::after {
	left: 9rpx;
	top: 6rpx;
	width: 10rpx;
	height: 10rpx;
}
</style>
