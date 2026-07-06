<script setup lang="ts">
import { computed } from 'vue';

defineOptions({
	name: 'XcxBottomSheet',
});

type CloseSource = 'mask' | 'button' | 'api';

const props = withDefaults(defineProps<{
	show: boolean;
	title?: string;
	panelClass?: string;
	maskClass?: string;
	showHandle?: boolean;
	showClose?: boolean;
	maskClose?: boolean;
	minHeight?: string;
	height?: string;
	padding?: string;
	zIndex?: number;
}>(), {
	title: '',
	panelClass: '',
	maskClass: '',
	showHandle: true,
	showClose: true,
	maskClose: true,
	minHeight: '',
	height: '',
	padding: '',
	zIndex: 100,
});

const emit = defineEmits<{
	(e: 'update:show', value: boolean): void;
	(e: 'close', source: CloseSource): void;
}>();

const maskStyle = computed(() => ({ zIndex: props.zIndex }));
const panelStyle = computed(() => ({
	minHeight: props.minHeight || undefined,
	height: props.height || undefined,
	padding: props.padding || undefined,
}));

let closeLocked = false;

function requestClose(source: CloseSource = 'api') {
	if (source === 'mask' && !props.maskClose) return;
	if (closeLocked) return;
	closeLocked = true;
	emit('update:show', false);
	emit('close', source);
	setTimeout(() => {
		closeLocked = false;
	}, 120);
}

function close() {
	requestClose('api');
}

defineExpose({ close, requestClose });
</script>

<template>
	<view v-if="show" class="xcx-sheet-mask sheet-mask" :class="maskClass" :style="maskStyle" @touchmove.stop.prevent @tap="requestClose('mask')" @touchend.stop.prevent="requestClose('mask')">
		<view class="xcx-bottom-sheet bottom-sheet" :class="panelClass" :style="panelStyle" @touchmove.stop @tap.stop @touchend.stop>
			<slot name="handle">
				<view v-if="showHandle" class="sheet-handle"></view>
			</slot>
			<slot name="head">
				<view v-if="title" class="sheet-head">
					<text class="sheet-title">{{ title }}</text>
					<view v-if="showClose" class="sheet-close" @tap.stop="requestClose('button')" @touchend.stop.prevent="requestClose('button')"><xcx-close-icon /></view>
				</view>
			</slot>
			<slot></slot>
		</view>
	</view>
</template>

<style lang="scss" scoped>
.xcx-sheet-mask {
	position: fixed;
	left: 0;
	right: 0;
	top: 0;
	bottom: 0;
	background: rgba(22, 24, 30, 0.42);
	display: flex;
	align-items: flex-end;
	touch-action: none;
	animation: xcx-mask-fade 140ms ease-out;
}

.xcx-bottom-sheet {
	position: relative;
	width: 100%;
	border-radius: 32rpx 32rpx 0 0;
	background: #fff;
	padding: 18rpx 30rpx calc(40rpx + env(safe-area-inset-bottom));
	box-sizing: border-box;
	box-shadow: 0 -16rpx 48rpx rgba(31, 35, 44, 0.1);
	transform: translateZ(0);
	will-change: transform;
	animation: xcx-sheet-up 160ms ease-out;
}

.sheet-handle {
	margin: 0 auto 22rpx;
	width: 76rpx;
	height: 8rpx;
	border-radius: 4rpx;
	background: #d9dde4;
}

.sheet-head {
	height: 58rpx;
	display: flex;
	align-items: center;
	justify-content: space-between;
}

.sheet-title {
	font-size: 32rpx;
	font-weight: 900;
	color: #20242b;
}

.sheet-close {
	width: 58rpx;
	height: 58rpx;
	display: flex;
	align-items: center;
	justify-content: center;
	color: #8a8f99;
}

@keyframes xcx-mask-fade {
	from {
		opacity: 0;
	}
	to {
		opacity: 1;
	}
}

@keyframes xcx-sheet-up {
	from {
		transform: translate3d(0, 24rpx, 0);
	}
	to {
		transform: translate3d(0, 0, 0);
	}
}
</style>
