<script setup lang="ts">
import type { XcxChosenImage } from '@/utils/media';

defineOptions({
	name: 'XcxSearchBar',
});

const props = withDefaults(defineProps<{
	modelValue: string;
	placeholder?: string;
	staticMode?: boolean;
	showCamera?: boolean;
	clearable?: boolean;
	focus?: boolean;
	disabled?: boolean;
	cameraFallbackName?: string;
	cameraSize?: 'small' | 'normal';
}>(), {
	placeholder: '搜索',
	staticMode: false,
	showCamera: false,
	clearable: false,
	focus: false,
	disabled: false,
	cameraFallbackName: 'camera.jpg',
	cameraSize: 'small',
});

const emit = defineEmits<{
	(e: 'update:modelValue', value: string): void;
	(e: 'search'): void;
	(e: 'take', images: XcxChosenImage[]): void;
	(e: 'clear'): void;
	(e: 'focus', event: any): void;
	(e: 'blur', event: any): void;
}>();

function onInput(event: any) {
	emit('update:modelValue', event?.detail?.value || '');
}

function onCamera(images: XcxChosenImage[]) {
	emit('take', images);
}

function clear() {
	emit('update:modelValue', '');
	emit('clear');
}

function search() {
	emit('search');
}

defineExpose({ clear, search });
</script>

<template>
	<view class="search-row xcx-search-bar" :class="{ disabled }">
		<view class="search-box">
			<view class="search-icon"></view>
			<input
				v-if="!staticMode"
				:value="modelValue"
				class="search-input"
				:placeholder="placeholder"
				placeholder-class="ph"
				confirm-type="search"
				:focus="focus"
				:disabled="disabled"
				@input="onInput"
				@confirm="search"
				@focus="emit('focus', $event)"
				@blur="emit('blur', $event)"
			/>
			<view v-else class="search-input search-input-static">
				<text :class="{ muted: !modelValue.trim() }">{{ modelValue.trim() || placeholder }}</text>
			</view>
			<view v-if="clearable && modelValue" class="search-clear" @tap.stop="clear" @touchend.stop.prevent="clear">
				<xcx-close-icon size="small" />
			</view>
		</view>
		<xcx-camera-trigger v-if="showCamera" class="camera" :size="cameraSize" :fallback-name="cameraFallbackName" :disabled="disabled" @take="onCamera" />
	</view>
</template>

<style lang="scss" scoped>
.search-row {
	display: flex;
	align-items: center;
	gap: 12rpx;
	padding-right: 0;
	box-sizing: border-box;
}

.search-row.disabled {
	opacity: 0.58;
}

.search-box {
	flex: 1;
	height: 62rpx;
	border-radius: 16rpx;
	background: #f8f9fc;
	border: 2rpx solid #f0f1f5;
	display: flex;
	align-items: center;
	padding: 0 22rpx;
	box-shadow: none;
	box-sizing: border-box;
}

.search-icon {
	position: relative;
	width: 24rpx;
	height: 24rpx;
	border: 3rpx solid #20242b;
	border-radius: 50%;
	box-sizing: border-box;
	margin-right: 12rpx;
	flex-shrink: 0;
}

.search-icon::after {
	content: '';
	position: absolute;
	right: -8rpx;
	bottom: -6rpx;
	width: 12rpx;
	height: 3rpx;
	border-radius: 3rpx;
	background: #20242b;
	transform: rotate(45deg);
	transform-origin: left center;
}

.search-input {
	flex: 1;
	height: 62rpx;
	font-size: 26rpx;
	color: #20242b;
	min-width: 0;
}

.search-input-static {
	display: flex;
	align-items: center;
	overflow: hidden;
}

.search-input-static text {
	font-size: 26rpx;
	color: #20242b;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.search-input-static .muted,
.ph {
	color: #9a9ca3;
}

.search-clear {
	margin-left: 10rpx;
	width: 40rpx;
	height: 40rpx;
	border-radius: 50%;
	background: #e5e7ed;
	color: #8a8f99;
	display: flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;
}

.camera {
	width: 56rpx;
	height: 56rpx;
	display: flex;
	align-items: center;
	justify-content: center;
}
</style>
