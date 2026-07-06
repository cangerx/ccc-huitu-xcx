<script setup lang="ts">
import { computed } from 'vue';
import { chooseImages, type XcxChosenImage } from '@/utils/media';

defineOptions({
	name: 'XcxAssetPicker',
});

const props = withDefaults(defineProps<{
	modelValue: XcxChosenImage[];
	maxCount?: number;
	fallbackName?: string;
	emptyError?: string;
	disabled?: boolean;
	showDel?: boolean;
	autoPreview?: boolean;
	sizeType?: Array<'original' | 'compressed'>;
	sourceType?: Array<'album' | 'camera'>;
}>(), {
	maxCount: 3,
	fallbackName: 'asset.jpg',
	emptyError: '请至少选择一张图片',
	disabled: false,
	showDel: true,
	autoPreview: true,
	sizeType: () => ['compressed'],
	sourceType: () => ['album', 'camera'],
});

const emit = defineEmits<{
	(e: 'update:modelValue', value: XcxChosenImage[]): void;
	(e: 'change', value: XcxChosenImage[]): void;
	(e: 'click'): void;
	(e: 'error', message: string): void;
}>();

const reachedMax = computed(() => props.modelValue.length >= props.maxCount);
const chooseCount = computed(() => Math.max(1, props.maxCount - props.modelValue.length));

function choose() {
	emit('click');
	if (props.disabled) return;
	if (reachedMax.value) {
		const message = `最多选择${props.maxCount}张图片`;
		uni.showToast({ title: message, icon: 'none' });
		emit('error', message);
		return;
	}
	chooseImages({
		count: chooseCount.value,
		fallbackName: props.fallbackName,
		sizeType: props.sizeType,
		sourceType: props.sourceType,
	}, (chosen) => {
		if (!chosen.length) {
			uni.showToast({ title: props.emptyError, icon: 'none' });
			emit('error', props.emptyError);
			return;
		}
		const merged = [...props.modelValue, ...chosen]
			.filter((item, index, list) => list.findIndex(candidate => candidate.path === item.path) === index)
			.slice(0, props.maxCount);
		update(merged);
	});
}

function preview(index: number) {
	if (!props.autoPreview) return;
	const urls = props.modelValue.map(item => item.path).filter(Boolean);
	if (!urls.length) return;
	uni.previewImage({ urls, current: urls[index] || urls[0] });
}

function remove(index: number) {
	update(props.modelValue.filter((_, itemIndex) => itemIndex !== index));
}

function update(value: XcxChosenImage[]) {
	emit('update:modelValue', value);
	emit('change', value);
}

function clear() {
	update([]);
}

defineExpose({ choose, preview, remove, clear });
</script>

<template>
	<view class="upload-row asset-picker-row" :class="{ disabled }">
		<view v-if="!reachedMax" class="upload-box" :class="{ filled: modelValue.length }" @tap="choose">
			<view class="upload-plus"></view>
		</view>
		<view v-for="(image, index) in modelValue" :key="image.path" class="image-thumb" @tap="preview(index)">
			<image :src="image.path" mode="aspectFill" />
			<view class="thumb-index"><text>{{ index + 1 }}</text></view>
			<view v-if="showDel && !disabled" class="remove-hit" @tap.stop="remove(index)"><xcx-close-icon size="small" /></view>
		</view>
	</view>
</template>

<style lang="scss" scoped>
.upload-row {
	margin-top: 26rpx;
	display: flex;
	align-items: center;
	gap: 18rpx;
	min-height: 116rpx;
}

.upload-row.disabled {
	opacity: 0.58;
	pointer-events: none;
}

.upload-box,
.image-thumb {
	position: relative;
	width: 116rpx;
	height: 116rpx;
	border-radius: 18rpx;
	box-sizing: border-box;
	flex-shrink: 0;
	overflow: hidden;
}

.upload-box {
	border: 2rpx dashed #cfd3dc;
	background: #fafbfc;
	display: flex;
	align-items: center;
	justify-content: center;
}

.upload-box.filled {
	border-color: #d8ecff;
	background: #f7fbff;
}

.upload-plus {
	position: relative;
	width: 36rpx;
	height: 36rpx;
	color: #9da5b5;
}

.upload-plus::before,
.upload-plus::after {
	content: '';
	position: absolute;
	left: 50%;
	top: 50%;
	border-radius: 4rpx;
	background: currentColor;
	transform: translate(-50%, -50%);
}

.upload-plus::before {
	width: 36rpx;
	height: 4rpx;
}

.upload-plus::after {
	width: 4rpx;
	height: 36rpx;
}

.image-thumb image {
	width: 100%;
	height: 100%;
	display: block;
}

.thumb-index {
	position: absolute;
	left: 7rpx;
	bottom: 7rpx;
	min-width: 28rpx;
	height: 28rpx;
	border-radius: 15rpx;
	background: rgba(32, 36, 43, 0.58);
	display: flex;
	align-items: center;
	justify-content: center;
	padding: 0 6rpx;
	box-sizing: border-box;
}

.thumb-index text {
	font-size: 18rpx;
	font-weight: 800;
	color: #fff;
}

.remove-hit {
	position: absolute;
	right: 6rpx;
	top: 6rpx;
	width: 34rpx;
	height: 34rpx;
	border-radius: 50%;
	background: rgba(32, 36, 43, 0.62);
	color: #fff;
	display: flex;
	align-items: center;
	justify-content: center;
}
</style>
