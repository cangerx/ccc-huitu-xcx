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
			const images = resolveChosenImages(res, 'aplus-material.jpg');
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
	const prompt = '生成电商 A+ 详情页结构和卖点文案，包含产品图、卖点图、场景图的模块规划';
	uni.navigateTo({
		url: `/pages/generate/generate?type=text_gen&toolCode=detail_a_plus${buildAssetQuery(images)}&prompt=${encodeURIComponent(prompt)}`,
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
	<view class="intro aplus-intro">
		<xcx-nav title="A+详情" show-back />

		<view class="hero-card">
			<view class="column left">
				<view class="tile t1"><view class="earbuds open"></view></view>
				<view class="tile t2"><view class="earbuds case"></view></view>
				<view class="tile t3"><view class="earbud single"></view><text>上传产品图</text></view>
			</view>
			<view class="arrow-flow">
				<view></view>
				<view></view>
			</view>
			<view class="detail-poster">
				<view class="poster-head">
					<text class="poster-title">SILENCE THE WORLD</text>
					<view class="poster-product"></view>
				</view>
				<view class="poster-copy-block left"></view>
				<view class="poster-copy-block right"></view>
				<view class="poster-scene">
					<view class="person one"></view>
					<view class="person two"></view>
				</view>
				<view class="poster-grid">
					<view class="cell blue"><text>清爽质地</text></view>
					<view class="cell dark"><text>核心卖点</text></view>
					<view class="cell deep"><text>使用场景</text></view>
					<view class="cell navy"><text>成分说明</text></view>
				</view>
			</view>
		</view>

		<view class="intro-copy">
			<text class="main-title">A+详情</text>
			<text class="desc">上传商品图，AI 即刻生成 符合多电商平台规范 的专业详情页。</text>
		</view>

		<button class="cta" @click="start">立即体验</button>

		<view v-if="showUploadSheet" class="intro-sheet-mask" @touchmove.stop.prevent @tap="closeUploadSheet" @touchend.stop.prevent="closeUploadSheet">
			<view class="intro-upload-sheet" @touchmove.stop @tap.stop @touchend.stop>
				<view class="sheet-head">
					<text class="sheet-title">上传 A+ 详情素材</text>
					<view class="sheet-close" @tap.stop="closeUploadSheet" @touchend.stop.prevent="closeUploadSheet"><xcx-close-icon class="close-icon" /></view>
				</view>
				<text class="sheet-desc">上传产品图、包装图或核心卖点素材，最多3张，生成 A+详情模块规划。</text>
				<view class="upload-grid">
					<view class="upload-card" @tap="chooseIntroAssets"><view class="plus-icon"></view><text>添加产品图</text></view>
					<view v-for="(image, index) in selectedImages" :key="image.path" class="selected-card">
						<image :src="image.path" mode="aspectFill" />
						<view class="remove-hit" @tap.stop="removeSelectedImage(index)"><xcx-close-icon class="close-icon" /></view>
					</view>
				</view>
				<button class="sheet-primary" @tap="confirmStart">开始生成 A+ 详情</button>
			</view>
		</view>
	</view>
</template>

<style lang="scss" scoped>
.intro {
	min-height: 100vh;
	background: linear-gradient(180deg, #d8f7ff 0%, #f6fdff 28%, #fff 58%);
	padding: 0 48rpx calc(52rpx + env(safe-area-inset-bottom));
	box-sizing: border-box;
}

.hero-card {
	position: relative;
	width: 618rpx;
	height: 640rpx;
	margin: 96rpx auto 0;
	border-radius: 44rpx;
	background: linear-gradient(180deg, #a9ecff 0%, #e8fbff 100%);
	overflow: hidden;
}

.column {
	position: absolute;
	left: 36rpx;
	top: 46rpx;
	width: 188rpx;
	display: flex;
	flex-direction: column;
	gap: 20rpx;
}

.tile {
	position: relative;
	height: 176rpx;
	border-radius: 20rpx;
	background: rgba(255, 255, 255, 0.92);
	box-shadow: 0 10rpx 24rpx rgba(38, 123, 160, 0.12);
	overflow: hidden;
}

.tile text {
	position: absolute;
	left: 28rpx;
	bottom: 18rpx;
	height: 30rpx;
	line-height: 30rpx;
	padding: 0 12rpx;
	border-radius: 16rpx;
	background: rgba(0,0,0,.42);
	font-size: 18rpx;
	font-weight: 800;
	color: #fff;
}

.earbuds,
.earbud {
	position: absolute;
	left: 32rpx;
	top: 30rpx;
	width: 88rpx;
	height: 72rpx;
}

.earbuds::before,
.earbuds::after,
.earbud::before,
.earbud::after {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.earbuds.open::before,
.earbuds.open::after {
	width: 42rpx;
	height: 58rpx;
	border-radius: 24rpx 24rpx 16rpx 16rpx;
	background: linear-gradient(180deg, #0b2842, #1b9bd2);
	box-shadow: inset 9rpx 0 0 rgba(255,255,255,.18);
}

.earbuds.open::before { left: 5rpx; top: 4rpx; transform: rotate(-24deg); }
.earbuds.open::after { right: 5rpx; top: 0; transform: rotate(24deg); }

.earbuds.case::before {
	left: 5rpx;
	top: 8rpx;
	width: 78rpx;
	height: 66rpx;
	border-radius: 22rpx;
	background: linear-gradient(180deg, #52bce7, #06466e);
	box-shadow: inset 0 12rpx 0 rgba(255,255,255,.18);
}

.earbuds.case::after {
	left: 22rpx;
	top: 28rpx;
	width: 44rpx;
	height: 8rpx;
	border-radius: 8rpx;
	background: rgba(255,255,255,.38);
}

.earbud.single::before {
	left: 32rpx;
	top: 0;
	width: 36rpx;
	height: 92rpx;
	border-radius: 20rpx 20rpx 12rpx 12rpx;
	background: linear-gradient(180deg, #1caee6, #0b4367);
}

.earbud.single::after {
	left: 15rpx;
	top: 4rpx;
	width: 42rpx;
	height: 38rpx;
	border-radius: 50%;
	background: #102c45;
}

.arrow-flow {
	position: absolute;
	left: 224rpx;
	top: 258rpx;
	width: 74rpx;
	height: 60rpx;
}

.arrow-flow view {
	position: absolute;
	width: 62rpx;
	height: 18rpx;
	border-top: 6rpx solid #fff;
	border-right: 6rpx solid #fff;
	border-radius: 0 20rpx 0 0;
}
.arrow-flow view:first-child { left: 0; top: 0; transform: rotate(20deg); }
.arrow-flow view:last-child { left: 12rpx; top: 32rpx; transform: rotate(-18deg); }

.detail-poster {
	position: absolute;
	right: 36rpx;
	top: 46rpx;
	width: 256rpx;
	height: 548rpx;
	border-radius: 18rpx;
	background: #132d45;
	box-shadow: 0 18rpx 42rpx rgba(18, 82, 116, 0.24);
	overflow: hidden;
}

.poster-head {
	position: relative;
	height: 210rpx;
	background: linear-gradient(180deg, #172d45, #091623);
}

.poster-title {
	position: absolute;
	left: 22rpx;
	top: 20rpx;
	width: 158rpx;
	font-size: 20rpx;
	line-height: 1.15;
	font-weight: 900;
	color: #fff;
}

.poster-product {
	position: absolute;
	right: 48rpx;
	bottom: 24rpx;
	width: 96rpx;
	height: 96rpx;
	border-radius: 26rpx;
	background: linear-gradient(180deg, #45b9e6, #073d60);
	box-shadow: inset 0 18rpx 0 rgba(255,255,255,.16);
}
.poster-product::before,
.poster-product::after {
	content: '';
	position: absolute;
	width: 35rpx;
	height: 52rpx;
	border-radius: 20rpx;
	background: #0b263f;
	top: -42rpx;
}
.poster-product::before { left: 8rpx; transform: rotate(-20deg); }
.poster-product::after { right: 8rpx; transform: rotate(20deg); }

.poster-copy-block {
	position: absolute;
	top: 225rpx;
	width: 96rpx;
	height: 76rpx;
	border-radius: 8rpx;
	background: rgba(255,255,255,.1);
}
.poster-copy-block.left { left: 18rpx; }
.poster-copy-block.right { right: 18rpx; }
.poster-copy-block::before,
.poster-copy-block::after {
	content: '';
	position: absolute;
	left: 12rpx;
	right: 12rpx;
	height: 5rpx;
	border-radius: 4rpx;
	background: rgba(255,255,255,.35);
}
.poster-copy-block::before { top: 18rpx; }
.poster-copy-block::after { top: 38rpx; }

.poster-scene {
	position: absolute;
	left: 0;
	right: 0;
	top: 314rpx;
	height: 80rpx;
	background: linear-gradient(90deg, #1b5a75, #0c2134);
}
.person {
	position: absolute;
	bottom: 0;
	width: 46rpx;
	height: 58rpx;
	border-radius: 22rpx 22rpx 8rpx 8rpx;
	background: #bd8d62;
}
.person::before {
	content: '';
	position: absolute;
	left: 11rpx;
	top: -22rpx;
	width: 24rpx;
	height: 24rpx;
	border-radius: 50%;
	background: #e0b285;
}
.person.one { left: 62rpx; }
.person.two { right: 78rpx; background: #516b82; }

.poster-grid {
	position: absolute;
	left: 10rpx;
	right: 10rpx;
	bottom: 10rpx;
	display: grid;
	grid-template-columns: repeat(2, 1fr);
	gap: 8rpx;
}

.cell {
	position: relative;
	height: 58rpx;
	border-radius: 8rpx;
	background: #2e87c2;
	overflow: hidden;
}
.cell::after {
	content: '';
	position: absolute;
	right: 14rpx;
	bottom: 8rpx;
	width: 34rpx;
	height: 36rpx;
	border-radius: 14rpx;
	background: rgba(255,255,255,.54);
}
.cell text {
	position: absolute;
	left: 10rpx;
	top: 9rpx;
	font-size: 17rpx;
	font-weight: 900;
	color: #fff;
	z-index: 1;
}
.cell.dark { background: #0b2340; }
.cell.deep { background: #144061; }
.cell.navy { background: #0e1c2c; }

.intro-copy {
	margin-top: 96rpx;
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
	line-height: 1.55;
	text-align: center;
	color: #707177;
}

.cta {
	margin-top: 70rpx;
	height: 88rpx;
	line-height: 88rpx;
	border-radius: 12rpx;
	background: #000;
	color: #fff;
	font-size: 30rpx;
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
