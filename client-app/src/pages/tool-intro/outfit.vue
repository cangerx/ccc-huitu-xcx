<script setup lang="ts">
import { ref } from 'vue';

type ChosenImage = { path: string; name: string; size: number };
const showUploadSheet = ref(false);
const selectedImages = ref<ChosenImage[]>([]);

function start() {
	openUploadSheet();
}

function openUploadSheet() {
	showUploadSheet.value = true;
}

function closeUploadSheet() {
	showUploadSheet.value = false;
}

function chooseIntroAssets() {
	uni.chooseImage({
		count: 3,
		sizeType: ['compressed'],
		sourceType: ['album', 'camera'],
		success: (res) => {
			const images = resolveChosenImages(res, 'outfit-material.jpg');
			if (!images.length) {
				uni.showToast({ title: '图片读取失败，请重试', icon: 'none' });
				return;
			}
			selectedImages.value = images.slice(0, 3);
		},
	});
}

function removeSelectedImage(index: number) {
	selectedImages.value = selectedImages.value.filter((_, itemIndex) => itemIndex !== index);
}

function confirmStart() {
	if (!selectedImages.value.length) {
		uni.showToast({ title: '请先上传服装或模特素材', icon: 'none' });
		return;
	}
	showUploadSheet.value = false;
	startWithAssets(selectedImages.value);
}

function startWithAssets(images: ChosenImage[]) {
	const prompt = '上传服装和模特素材，生成同场景多姿势 AI 服饰穿戴套图';
	uni.navigateTo({
		url: `/pages/generate/generate?type=image_gen&toolCode=outfit${buildAssetQuery(images)}&prompt=${encodeURIComponent(prompt)}`,
	});
}

function resolveChosenImages(res: any, fallbackName: string): ChosenImage[] {
	const files = Array.isArray(res.tempFiles) ? res.tempFiles : (res.tempFiles ? [res.tempFiles] : []);
	const paths = res.tempFilePaths || [];
	const maxLength = Math.max(files.length, paths.length);
	return Array.from({ length: maxLength }, (_, index) => {
		const file = (files[index] || {}) as any;
		return {
			path: file.path || file.tempFilePath || paths[index] || '',
			name: file.name || `${fallbackName.replace(/\.jpg$/, '')}-${index + 1}.jpg`,
			size: Number(file.size || 0),
		};
	}).filter(item => !!item.path);
}

function buildAssetQuery(images: ChosenImage[]) {
	if (!images.length) return '';
	const assetPaths = images.map(item => encodeURIComponent(item.path)).join('|');
	const assetNames = images.map(item => encodeURIComponent(item.name)).join('|');
	const assetMimes = images.map(() => 'image/jpeg').join('|');
	const assetSizes = images.map(item => String(item.size || 0)).join('|');
	return `&assetPaths=${assetPaths}&assetNames=${assetNames}&assetMimes=${assetMimes}&assetSizes=${assetSizes}`;
}
</script>

<template>
	<view class="intro outfit">
		<xcx-nav title="服饰穿戴" show-back />

		<view class="photo-card">
			<view class="scene">
				<view class="lantern l1"></view>
				<view class="lantern l2"></view>
				<text class="fu">福</text>
				<view class="model">
					<view class="head"></view>
					<view class="scarf"></view>
					<view class="sweater"></view>
					<view class="skirt"></view>
				</view>
				<view class="items">
					<view class="item skirt-small"></view>
					<view class="item sweater-small"></view>
					<text class="plus">+</text>
					<view class="item model-small"></view>
				</view>
				<view class="fade"></view>
				<text class="blend">多件混搭自动融合</text>
			</view>
		</view>

		<view class="intro-copy">
			<text class="main-title">AI服饰穿戴</text>
			<text class="desc">上传服装，选定模特，同场景多姿势套图即刻生成。</text>
		</view>

		<button class="cta" @click="start">立即体验</button>

		<view v-if="showUploadSheet" class="intro-sheet-mask" @touchmove.stop.prevent @tap="closeUploadSheet" @touchend.stop.prevent="closeUploadSheet">
			<view class="intro-upload-sheet" @touchmove.stop @tap.stop @touchend.stop>
				<view class="sheet-head">
					<text class="sheet-title">上传服饰穿戴素材</text>
					<view class="sheet-close" @tap.stop="closeUploadSheet" @touchend.stop.prevent="closeUploadSheet"><xcx-close-icon class="close-icon" /></view>
				</view>
				<text class="sheet-desc">建议上传服装图、模特图或穿搭参考图，最多3张。</text>
				<view class="upload-grid">
					<view class="upload-card" @tap="chooseIntroAssets"><view class="plus-icon"></view><text>添加素材</text></view>
					<view v-for="(image, index) in selectedImages" :key="image.path" class="selected-card">
						<image :src="image.path" mode="aspectFill" />
						<view class="remove-hit" @tap.stop="removeSelectedImage(index)"><xcx-close-icon class="close-icon" /></view>
					</view>
				</view>
				<button class="sheet-primary" @tap="confirmStart">开始生成穿戴套图</button>
			</view>
		</view>
	</view>
</template>

<style lang="scss" scoped>
.intro {
	min-height: 100vh;
	background: linear-gradient(180deg, #fff0d9 0%, #fff7e8 18%, #fff 46%);
	padding: 0 66rpx calc(48rpx + env(safe-area-inset-bottom));
	box-sizing: border-box;
}

.photo-card {
	margin-top: 96rpx;
	height: 706rpx;
	border-radius: 48rpx;
	overflow: hidden;
	background: #7b4b33;
}

.scene {
	position: relative;
	width: 100%;
	height: 100%;
	background: radial-gradient(circle at 23% 36%, rgba(255, 214, 117, 0.56), transparent 16%),
		linear-gradient(135deg, #5f3927 0%, #c19a70 45%, #5b321f 100%);
	overflow: hidden;
}

.scene::before {
	content: '';
	position: absolute;
	left: 28rpx;
	top: 44rpx;
	width: 158rpx;
	height: 280rpx;
	background: repeating-linear-gradient(90deg, rgba(67, 37, 22, 0.35) 0 10rpx, transparent 10rpx 32rpx);
	border-radius: 20rpx;
}

.lantern {
	position: absolute;
	left: 70rpx;
	width: 44rpx;
	height: 72rpx;
	border-radius: 50%;
	background: radial-gradient(circle, #ffe08a, #e7a448);
	box-shadow: 0 0 28rpx rgba(255, 221, 118, 0.72);
}

.l1 {
	top: 154rpx;
}

.l2 {
	top: 254rpx;
}

.fu {
	position: absolute;
	right: 56rpx;
	top: 52rpx;
	font-size: 112rpx;
	font-weight: 900;
	color: #b71924;
}

.model {
	position: absolute;
	left: 238rpx;
	top: 74rpx;
	width: 178rpx;
	height: 382rpx;
}

.head {
	position: absolute;
	left: 58rpx;
	top: 0;
	width: 66rpx;
	height: 76rpx;
	border-radius: 50%;
	background: #f2c7a2;
}

.scarf {
	position: absolute;
	left: 26rpx;
	top: 58rpx;
	width: 128rpx;
	height: 70rpx;
	border-radius: 32rpx;
	background: #fff7eb;
}

.sweater {
	position: absolute;
	left: 34rpx;
	top: 112rpx;
	width: 112rpx;
	height: 156rpx;
	border-radius: 16rpx 16rpx 8rpx 8rpx;
	background: #c91f25;
}

.skirt {
	position: absolute;
	left: 22rpx;
	top: 250rpx;
	width: 140rpx;
	height: 96rpx;
	border-radius: 12rpx 12rpx 28rpx 28rpx;
	background: linear-gradient(180deg, #fff7f0, #f7e4db);
}

.items {
	position: absolute;
	left: 112rpx;
	right: 70rpx;
	bottom: 124rpx;
	display: flex;
	align-items: center;
	justify-content: space-between;
}

.item {
	width: 92rpx;
	height: 92rpx;
	border-radius: 20rpx;
	background: #fff;
	box-shadow: 0 10rpx 28rpx rgba(0, 0, 0, 0.18);
}

.skirt-small {
	background: linear-gradient(180deg, #fff, #f1f0f0);
}

.sweater-small {
	background: linear-gradient(90deg, #fff 0 28rpx, #c91f25 28rpx 76rpx, #fff 76rpx);
}

.model-small {
	background: radial-gradient(circle at 50% 28rpx, #eec2a0 0 20rpx, transparent 22rpx),
		linear-gradient(180deg, #fff 0 48rpx, #f4f4f4 48rpx);
}

.plus {
	font-size: 50rpx;
	font-weight: 800;
	color: #fff;
	text-shadow: 0 4rpx 12rpx rgba(0, 0, 0, 0.35);
}

.fade {
	position: absolute;
	left: 0;
	right: 0;
	bottom: 0;
	height: 190rpx;
	background: linear-gradient(180deg, rgba(41, 20, 10, 0), rgba(31, 17, 10, 0.76));
}

.blend {
	position: absolute;
	left: 0;
	right: 0;
	bottom: 58rpx;
	text-align: center;
	font-size: 31rpx;
	color: #fff;
}

.intro-copy {
	margin-top: 96rpx;
	display: flex;
	flex-direction: column;
	align-items: center;
}

.main-title {
	font-size: 48rpx;
	font-weight: 900;
	color: #20242b;
}

.desc {
	width: 560rpx;
	margin-top: 28rpx;
	font-size: 29rpx;
	line-height: 1.5;
	text-align: center;
	color: #707177;
}

.cta {
	margin-top: 86rpx;
	height: 108rpx;
	line-height: 108rpx;
	border-radius: 20rpx;
	background: #000;
	color: #fff;
	font-size: 34rpx;
	font-weight: 700;
	border: 0;
}

.cta::after {
	border: 0;
}

.intro-sheet-mask {
	position: fixed;
	left: 0;
	right: 0;
	top: 0;
	bottom: 0;
	z-index: 80;
	background: rgba(0, 0, 0, 0.38);
	touch-action: none;
}

.intro-upload-sheet {
	position: absolute;
	left: 0;
	right: 0;
	bottom: 0;
	padding: 30rpx 32rpx calc(36rpx + env(safe-area-inset-bottom));
	border-radius: 34rpx 34rpx 0 0;
	background: #fff;
	box-sizing: border-box;
}

.sheet-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
}

.sheet-title {
	font-size: 34rpx;
	font-weight: 900;
	color: #20242b;
}

.sheet-close {
	width: 58rpx;
	height: 58rpx;
	border-radius: 50%;
	background: #f3f4f7;
	color: #7b7f88;
	display: flex;
	align-items: center;
	justify-content: center;
}

.sheet-desc {
	display: block;
	margin-top: 14rpx;
	font-size: 26rpx;
	line-height: 1.45;
	color: #8b9099;
}

.upload-grid {
	margin-top: 28rpx;
	display: flex;
	gap: 18rpx;
	min-height: 150rpx;
}

.upload-card,
.selected-card {
	position: relative;
	width: 146rpx;
	height: 146rpx;
	border-radius: 20rpx;
	box-sizing: border-box;
	overflow: hidden;
	flex-shrink: 0;
}

.upload-card {
	border: 2rpx dashed #cfd4dd;
	background: #fafbfc;
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	gap: 12rpx;
}

.upload-card text {
	font-size: 23rpx;
	font-weight: 700;
	color: #8d94a1;
}

.plus-icon {
	position: relative;
	width: 38rpx;
	height: 38rpx;
	color: #9da5b3;
}

.plus-icon::before,
.plus-icon::after {
	content: '';
	position: absolute;
	left: 50%;
	top: 50%;
	border-radius: 4rpx;
	background: currentColor;
	transform: translate(-50%, -50%);
}

.plus-icon::before { width: 38rpx; height: 4rpx; }
.plus-icon::after { width: 4rpx; height: 38rpx; }

.selected-card image {
	width: 100%;
	height: 100%;
	display: block;
}

.remove-hit {
	position: absolute;
	right: 8rpx;
	top: 8rpx;
	width: 36rpx;
	height: 36rpx;
	border-radius: 50%;
	background: rgba(32,36,43,.62);
	color: #fff;
	display: flex;
	align-items: center;
	justify-content: center;
}

.remove-hit .close-icon { width: 20rpx; height: 20rpx; }
.remove-hit .close-icon::before,
.remove-hit .close-icon::after { width: 22rpx; height: 4rpx; }

.sheet-primary {
	margin-top: 32rpx;
	height: 88rpx;
	line-height: 88rpx;
	border-radius: 18rpx;
	background: #000;
	color: #fff;
	font-size: 30rpx;
	font-weight: 800;
}

.sheet-primary::after {
	border: 0;
}

</style>
