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
			const images = resolveChosenImages(res, 'viral-material.jpg');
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
		uni.showToast({ title: '请至少选择一张商品图', icon: 'none' });
		return;
	}
	showUploadSheet.value = false;
	startWithAssets(selectedImages.value);
}

function startWithAssets(images: ChosenImage[]) {
	const prompt = '上传商品图和核心卖点，生成真人感带货视频脚本、镜头和素材建议';
	uni.navigateTo({
		url: `/pages/generate/generate?type=video_gen&toolCode=viral_video${buildAssetQuery(images)}&prompt=${encodeURIComponent(prompt)}`,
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
	<view class="intro viral">
		<xcx-nav title="生成爆款" show-back />
		<view class="hero-band"></view>

		<view class="hero-card">
			<view class="video-grid-card">
				<view class="video-tile product">
					<text class="tile-no">01 产品展示</text>
					<view class="bottle"></view>
					<view class="play"></view>
				</view>
				<view class="video-tile ugc">
					<text class="tile-no">02 UGC种草</text>
					<view class="creator male"></view>
					<view class="play"></view>
				</view>
				<view class="video-tile scene">
					<text class="tile-no">03 营销短剧</text>
					<view class="creator left"></view>
					<view class="creator right"></view>
					<view class="play"></view>
				</view>
				<view class="video-tile talk">
					<text class="tile-no">04 产品口播</text>
					<view class="creator female"></view>
					<view class="bottle mini"></view>
					<view class="play"></view>
				</view>
			</view>
		</view>

		<view class="intro-copy">
			<text class="main-title">生成爆款</text>
			<text class="desc">上传商品图和卖点，快速生成适合投放的爆款视频。</text>
		</view>

		<button class="cta" @click="start">立即体验</button>
		<view class="page-dots">
			<view class="page-dot active"></view>
			<view class="page-dot"></view>
		</view>

		<view v-if="showUploadSheet" class="intro-sheet-mask" @touchmove.stop.prevent @tap="closeUploadSheet" @touchend.stop.prevent="closeUploadSheet">
			<view class="intro-upload-sheet" @touchmove.stop @tap.stop @touchend.stop>
				<view class="sheet-head">
					<text class="sheet-title">上传爆款视频素材</text>
					<view class="sheet-close" @tap.stop="closeUploadSheet" @touchend.stop.prevent="closeUploadSheet"><xcx-close-icon class="close-icon" /></view>
				</view>
				<text class="sheet-desc">上传商品图、包装图或卖点素材，最多3张，生成真人感爆款视频。</text>
				<view class="upload-grid">
					<view class="upload-card" @tap="chooseIntroAssets"><view class="plus-icon"></view><text>添加素材</text></view>
					<view v-for="(image, index) in selectedImages" :key="image.path" class="selected-card">
						<image :src="image.path" mode="aspectFill" />
						<view class="remove-hit" @tap.stop="removeSelectedImage(index)"><xcx-close-icon class="close-icon" /></view>
					</view>
				</view>
				<button class="sheet-primary" @tap="confirmStart">开始生成爆款视频</button>
			</view>
		</view>
	</view>
</template>

<style lang="scss" scoped>
.intro {
	position: relative;
	min-height: 100vh;
	background: #fff;
	padding: 0 48rpx calc(52rpx + env(safe-area-inset-bottom));
	box-sizing: border-box;
	overflow: hidden;
}

.hero-band {
	position: absolute;
	left: 0;
	right: 0;
	top: 0;
	height: 430rpx;
	background: linear-gradient(180deg, #eaffdf 0%, #f6fff1 72%, rgba(255,255,255,0) 100%);
	pointer-events: none;
}

.hero-card {
	position: relative;
	width: 586rpx;
	height: 672rpx;
	margin: 96rpx auto 0;
	border-radius: 56rpx;
	background: radial-gradient(circle at 50% 48%, rgba(255, 255, 255, 0.82), transparent 44%), linear-gradient(180deg, #baf4a7, #e8ffe4 100%);
	overflow: hidden;
}

.video-grid-card {
	position: absolute;
	left: 50%;
	top: 86rpx;
	width: 492rpx;
	height: 492rpx;
	transform: translateX(-50%);
	display: grid;
	grid-template-columns: repeat(2, 1fr);
	gap: 16rpx;
}

.video-tile {
	position: relative;
	border-radius: 18rpx;
	background: #fff;
	overflow: hidden;
	box-shadow: 0 16rpx 32rpx rgba(65, 137, 71, 0.16);
}

.video-tile.product {
	background: linear-gradient(180deg, #f4eee5 0%, #7d8c58 100%);
}

.video-tile.ugc {
	background: linear-gradient(180deg, #f5d2ad 0%, #1a1a22 68%, #101016 100%);
}

.video-tile.scene {
	background: linear-gradient(180deg, #d8d9d5 0%, #2a2929 64%, #111 100%);
}

.video-tile.talk {
	background: linear-gradient(180deg, #f5eee8 0%, #d8bca5 100%);
}

.tile-no {
	position: absolute;
	left: 14rpx;
	top: 14rpx;
	height: 30rpx;
	line-height: 30rpx;
	padding: 0 12rpx;
	border-radius: 16rpx;
	background: rgba(255, 255, 255, 0.84);
	font-size: 17rpx;
	font-weight: 900;
	color: #4c4b44;
	z-index: 5;
}

.bottle {
	position: absolute;
	left: 74rpx;
	top: 62rpx;
	width: 72rpx;
	height: 122rpx;
	border-radius: 28rpx 28rpx 16rpx 16rpx;
	background: linear-gradient(90deg, #f7f4e6 0%, #34472d 40%, #c9c79b 68%, #142314 100%);
	box-shadow: 0 8rpx 20rpx rgba(0, 0, 0, 0.16);
}

.bottle::before {
	content: '';
	position: absolute;
	left: 18rpx;
	top: -26rpx;
	width: 36rpx;
	height: 32rpx;
	border-radius: 9rpx 9rpx 4rpx 4rpx;
	background: linear-gradient(90deg, #263524, #e9e6d1, #152315);
}

.bottle.mini {
	left: 28rpx;
	top: 112rpx;
	width: 46rpx;
	height: 74rpx;
	border-radius: 18rpx 18rpx 10rpx 10rpx;
}

.bottle.mini::before {
	left: 12rpx;
	top: -17rpx;
	width: 24rpx;
	height: 20rpx;
}

.creator {
	position: absolute;
	left: 72rpx;
	top: 54rpx;
	width: 84rpx;
	height: 144rpx;
	border-radius: 42rpx 42rpx 18rpx 18rpx;
	background: radial-gradient(circle at 50% 30rpx, #e7b286 0 30rpx, transparent 32rpx),
		linear-gradient(180deg, transparent 0 70rpx, #efe6dc 71rpx 136rpx);
}

.creator::before {
	content: '';
	position: absolute;
	left: 4rpx;
	top: 12rpx;
	width: 76rpx;
	height: 38rpx;
	border-radius: 24rpx 24rpx 12rpx 12rpx;
	background: #30211b;
}

.creator.male {
	background: radial-gradient(circle at 50% 30rpx, #cf8f64 0 30rpx, transparent 32rpx),
		linear-gradient(180deg, transparent 0 72rpx, #232530 73rpx 136rpx);
}

.creator.left {
	left: 38rpx;
	top: 56rpx;
	transform: scale(0.92);
}

.creator.right {
	left: 120rpx;
	top: 62rpx;
	transform: scale(0.9);
	background: radial-gradient(circle at 50% 30rpx, #e0a173 0 30rpx, transparent 32rpx),
		linear-gradient(180deg, transparent 0 72rpx, #34302d 73rpx 136rpx);
}

.creator.female {
	left: 85rpx;
	top: 45rpx;
	background: radial-gradient(circle at 50% 30rpx, #d49467 0 30rpx, transparent 32rpx),
		linear-gradient(180deg, transparent 0 72rpx, #f7eee6 73rpx 136rpx);
}

.play {
	position: absolute;
	left: 50%;
	top: 50%;
	width: 52rpx;
	height: 52rpx;
	border-radius: 50%;
	background: rgba(0, 0, 0, 0.52);
	transform: translate(-50%, -50%);
}

.play::after {
	content: '';
	position: absolute;
	left: 21rpx;
	top: 15rpx;
	width: 0;
	height: 0;
	border-left: 18rpx solid #fff;
	border-top: 11rpx solid transparent;
	border-bottom: 11rpx solid transparent;
}

.intro-copy {
	margin-top: 112rpx;
	display: flex;
	flex-direction: column;
	align-items: center;
}

.main-title {
	font-size: 44rpx;
	font-weight: 900;
	color: #20242b;
}

.desc {
	width: 580rpx;
	margin-top: 28rpx;
	font-size: 25rpx;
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
	font-size: 30rpx;
	font-weight: 700;
	border: 0;
}

.cta::after {
	border: 0;
}

.page-dots {
	margin-top: 58rpx;
	display: flex;
	align-items: center;
	justify-content: center;
	gap: 10rpx;
}

.page-dot {
	width: 12rpx;
	height: 12rpx;
	border-radius: 50%;
	background: #d8d9dd;
}

.page-dot.active {
	background: #111;
}

.intro-sheet-mask {
	position: fixed;
	left: 0;
	right: 0;
	top: 0;
	bottom: 0;
	z-index: 999;
	background: rgba(0, 0, 0, 0.54);
	display: flex;
	align-items: flex-end;
	touch-action: none;
}

.intro-upload-sheet {
	width: 750rpx;
	border-radius: 34rpx 34rpx 0 0;
	background: #fff;
	padding: 0 32rpx calc(34rpx + env(safe-area-inset-bottom));
	box-sizing: border-box;
}

.sheet-head {
	position: relative;
	height: 112rpx;
	display: flex;
	align-items: center;
	justify-content: center;
}

.sheet-title {
	font-size: 34rpx;
	font-weight: 900;
	color: #20242b;
}

.sheet-close {
	position: absolute;
	right: 0;
	top: 27rpx;
	width: 58rpx;
	height: 58rpx;
	border-radius: 50%;
	background: #f4f5f8;
	display: flex;
	align-items: center;
	justify-content: center;
	color: #20242b;
}

.sheet-desc {
	display: block;
	margin-top: -8rpx;
	font-size: 27rpx;
	line-height: 1.46;
	color: #70737c;
}

.upload-grid {
	margin-top: 28rpx;
	display: grid;
	grid-template-columns: repeat(3, 1fr);
	gap: 18rpx;
}

.upload-card,
.selected-card {
	position: relative;
	height: 190rpx;
	border-radius: 22rpx;
	background: #f7f9fc;
	border: 2rpx dashed #d8dde8;
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	box-sizing: border-box;
	overflow: hidden;
}

.upload-card text {
	margin-top: 16rpx;
	font-size: 25rpx;
	font-weight: 700;
	color: #555a64;
}

.plus-icon {
	position: relative;
	width: 44rpx;
	height: 44rpx;
	color: #9aa2b1;
}

.plus-icon::before,
.plus-icon::after {
	content: '';
	position: absolute;
	left: 50%;
	top: 50%;
	width: 42rpx;
	height: 5rpx;
	border-radius: 999rpx;
	background: currentColor;
	transform: translate(-50%, -50%);
}

.plus-icon::after {
	transform: translate(-50%, -50%) rotate(90deg);
}

.selected-card {
	border: 0;
	background: #eef2f8;
}

.selected-card image {
	width: 100%;
	height: 100%;
}

.remove-hit {
	position: absolute;
	right: 10rpx;
	top: 10rpx;
	width: 42rpx;
	height: 42rpx;
	border-radius: 50%;
	background: rgba(0,0,0,.52);
	color: #fff;
	display: flex;
	align-items: center;
	justify-content: center;
}

.remove-hit .close-icon { width: 20rpx; height: 20rpx; }
.remove-hit .close-icon::before,
.remove-hit .close-icon::after { width: 22rpx; height: 4rpx; }

.sheet-primary {
	margin-top: 30rpx;
	height: 92rpx;
	line-height: 92rpx;
	border-radius: 20rpx;
	background: #000;
	color: #fff;
	font-size: 30rpx;
	font-weight: 900;
	border: 0;
}

.sheet-primary::after {
	border: 0;
}
</style>
