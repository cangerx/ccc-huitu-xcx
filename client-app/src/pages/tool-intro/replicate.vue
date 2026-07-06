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
		count: 2,
		sizeType: ['compressed'],
		sourceType: ['album', 'camera'],
		success: (res) => {
			const images = resolveChosenImages(res, 'replicate-material.jpg');
			if (!images.length) {
				uni.showToast({ title: '图片读取失败，请重试', icon: 'none' });
				return;
			}
			selectedImages.value = images.slice(0, 2);
		},
	});
}

function removeSelectedImage(index: number) {
	selectedImages.value = selectedImages.value.filter((_, itemIndex) => itemIndex !== index);
}

function confirmStart() {
	if (selectedImages.value.length < 2) {
		uni.showToast({ title: '请先上传参考图和产品图', icon: 'none' });
		return;
	}
	showUploadSheet.value = false;
	startWithAssets(selectedImages.value);
}

function startWithAssets(images: ChosenImage[]) {
	const prompt = '上传参考爆款图和产品图，复刻构图、风格与营销氛围，生成适合投放的商品图';
	uni.navigateTo({
		url: `/pages/generate/generate?type=image_gen&toolCode=replicate${buildAssetQuery(images)}&prompt=${encodeURIComponent(prompt)}`,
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
	<view class="intro replicate">
		<xcx-nav title="爆款图复刻" show-back />

		<view class="hero-card">
			<view class="source-stack">
				<view class="mini-card ref">
					<view class="mini-image"></view>
					<text class="mini-label">参考图</text>
				</view>
				<text class="plus">+</text>
				<view class="mini-card product">
					<view class="shirt"></view>
					<text class="mini-label">产品图</text>
				</view>
			</view>
			<view class="arrow"></view>
			<view class="result-stack">
				<view class="poster poster-top">
					<view class="poster-copy">
						<text class="poster-title">Sweet For</text>
						<text class="poster-title">Little Princesses</text>
						<text class="poster-desc">Soft skin-friendly fabric</text>
					</view>
					<view class="girl"></view>
					<text class="badge">高度复刻</text>
				</view>
				<view class="poster poster-bottom">
					<view class="poster-copy">
						<text class="poster-title blue">Designed for</text>
						<text class="poster-title blue">Little Princesses</text>
						<text class="poster-desc">Comfortable for daily wear</text>
					</view>
					<view class="girl"></view>
					<text class="badge">参考风格</text>
				</view>
			</view>
		</view>

		<view class="intro-copy">
			<text class="main-title">爆款图复刻</text>
			<text class="desc">想参考的爆款 + 你的产品图 = 你的爆款图</text>
		</view>

		<button class="cta" @click="start">立即体验</button>

		<view v-if="showUploadSheet" class="intro-sheet-mask" @touchmove.stop.prevent @tap="closeUploadSheet" @touchend.stop.prevent="closeUploadSheet">
			<view class="intro-upload-sheet" @touchmove.stop @tap.stop @touchend.stop>
				<view class="sheet-head">
					<text class="sheet-title">上传复刻素材</text>
					<view class="sheet-close" @tap.stop="closeUploadSheet" @touchend.stop.prevent="closeUploadSheet"><xcx-close-icon class="close-icon" /></view>
				</view>
				<text class="sheet-desc">请上传参考爆款图和产品图，共2张，AI将复刻构图与营销氛围。</text>
				<view class="slot-row">
					<view class="slot-card" :class="{ filled: selectedImages[0] }" @tap="chooseIntroAssets">
						<image v-if="selectedImages[0]" :src="selectedImages[0].path" mode="aspectFill" />
						<view v-else class="plus-icon"></view>
						<text>参考图</text>
						<view v-if="selectedImages[0]" class="remove-hit" @tap.stop="removeSelectedImage(0)"><xcx-close-icon class="close-icon" /></view>
					</view>
					<view class="slot-card" :class="{ filled: selectedImages[1] }" @tap="chooseIntroAssets">
						<image v-if="selectedImages[1]" :src="selectedImages[1].path" mode="aspectFill" />
						<view v-else class="plus-icon"></view>
						<text>产品图</text>
						<view v-if="selectedImages[1]" class="remove-hit" @tap.stop="removeSelectedImage(1)"><xcx-close-icon class="close-icon" /></view>
					</view>
				</view>
				<button class="sheet-primary" @tap="confirmStart">开始复刻爆款图</button>
			</view>
		</view>
	</view>
</template>

<style lang="scss" scoped>
.intro {
	min-height: 100vh;
	background: linear-gradient(180deg, #fff0dc 0%, #fff7ec 24%, #fff 42%);
	padding: 0 66rpx calc(48rpx + env(safe-area-inset-bottom));
	box-sizing: border-box;
}

.hero-card {
	position: relative;
	margin-top: 96rpx;
	height: 706rpx;
	border-radius: 48rpx;
	background: radial-gradient(circle at 18% 12%, rgba(255,255,255,.55), transparent 28%), linear-gradient(145deg, #f8d48c, #fbf5d8 92%);
	overflow: hidden;
}

.source-stack {
	position: absolute;
	left: 34rpx;
	top: 192rpx;
	width: 126rpx;
	display: flex;
	flex-direction: column;
	align-items: center;
}

.mini-card {
	position: relative;
	width: 110rpx;
	height: 126rpx;
	border-radius: 18rpx;
	overflow: hidden;
	background: #fff;
}

.mini-image {
	height: 78rpx;
	background: linear-gradient(135deg, #f5ddbd, #fff 45%, #d7eaff);
}

.mini-card.ref::after {
	content: '';
	position: absolute;
	left: 40rpx;
	top: 34rpx;
	width: 34rpx;
	height: 34rpx;
	border-radius: 50%;
	background: rgba(34, 38, 48, 0.62);
}

.mini-card.ref::before {
	content: '';
	position: absolute;
	left: 54rpx;
	top: 44rpx;
	width: 0;
	height: 0;
	border-left: 13rpx solid #fff;
	border-top: 8rpx solid transparent;
	border-bottom: 8rpx solid transparent;
	z-index: 2;
}

.shirt {
	height: 78rpx;
	background: linear-gradient(180deg, transparent 0 18rpx, #bcd8ee 18rpx 72rpx, transparent 72rpx);
}

.mini-label {
	display: block;
	height: 48rpx;
	line-height: 48rpx;
	text-align: center;
	background: #83817b;
	font-size: 24rpx;
	font-weight: 700;
	color: #fff;
}

.plus {
	margin: 22rpx 0;
	font-size: 46rpx;
	font-weight: 800;
	color: #9a7548;
}

.arrow {
	position: absolute;
	left: 146rpx;
	top: 336rpx;
	width: 104rpx;
	height: 34rpx;
	border-radius: 999rpx;
	background: linear-gradient(90deg, rgba(255, 255, 255, 0.1), #70bef6);
	transform: rotate(-28deg);
}

.arrow::after {
	content: '';
	position: absolute;
	right: -14rpx;
	top: -8rpx;
	width: 0;
	height: 0;
	border-left: 28rpx solid #70bef6;
	border-top: 25rpx solid transparent;
	border-bottom: 25rpx solid transparent;
}

.result-stack {
	position: absolute;
	right: 34rpx;
	top: 148rpx;
	width: 438rpx;
}

.poster {
	position: relative;
	height: 202rpx;
	border-radius: 16rpx;
	border: 8rpx solid #fff;
	overflow: hidden;
	background: #f7e4c7;
	box-shadow: 0 10rpx 24rpx rgba(159, 111, 47, 0.18);
}

.poster + .poster {
	margin-top: 12rpx;
}

.poster-bottom {
	background: #d9eef9;
}

.poster-copy {
	position: absolute;
	left: 20rpx;
	top: 22rpx;
	display: flex;
	flex-direction: column;
}

.poster-title {
	font-size: 26rpx;
	line-height: 1.02;
	font-weight: 900;
	color: #6e3d22;
}

.poster-title.blue {
	color: #31598a;
}

.poster-desc {
	margin-top: 8rpx;
	font-size: 13rpx;
	color: #4f433b;
}

.girl {
	position: absolute;
	right: 30rpx;
	bottom: 0;
	width: 120rpx;
	height: 170rpx;
	border-radius: 60rpx 60rpx 18rpx 18rpx;
	background: radial-gradient(circle at 50% 34rpx, #f5c9a4 0 32rpx, transparent 34rpx),
		linear-gradient(180deg, transparent 0 72rpx, #bcd8ee 72rpx 150rpx, #f8f4e7 150rpx);
}

.badge {
	position: absolute;
	top: 20rpx;
	right: 16rpx;
	padding: 8rpx 16rpx;
	border-radius: 22rpx;
	background: rgba(75, 78, 82, 0.68);
	color: #fff;
	font-size: 20rpx;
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

.slot-row {
	margin-top: 28rpx;
	display: grid;
	grid-template-columns: 1fr 1fr;
	gap: 18rpx;
}

.slot-card {
	position: relative;
	height: 220rpx;
	border-radius: 22rpx;
	border: 2rpx dashed #cfd4dd;
	background: #fafbfc;
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	gap: 14rpx;
	overflow: hidden;
	box-sizing: border-box;
}

.slot-card.filled {
	border-style: solid;
	border-color: #e8ebef;
}

.slot-card image {
	position: absolute;
	inset: 0;
	width: 100%;
	height: 100%;
}

.slot-card text {
	position: relative;
	z-index: 2;
	height: 42rpx;
	line-height: 42rpx;
	padding: 0 18rpx;
	border-radius: 22rpx;
	background: rgba(32,36,43,.62);
	font-size: 24rpx;
	font-weight: 800;
	color: #fff;
}

.plus-icon {
	position: relative;
	width: 42rpx;
	height: 42rpx;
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
.plus-icon::before { width: 42rpx; height: 4rpx; }
.plus-icon::after { width: 4rpx; height: 42rpx; }

.remove-hit {
	position: absolute;
	right: 10rpx;
	top: 10rpx;
	z-index: 3;
	width: 38rpx;
	height: 38rpx;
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
.sheet-primary::after { border: 0; }

</style>
