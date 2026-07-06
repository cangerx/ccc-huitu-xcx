<script setup lang="ts">
import { ref } from 'vue';
import { getStatusBarStyle } from '@/utils/system';
const pageStyle = getStatusBarStyle();

type ChosenImage = { path: string; name: string; size: number };

const activeMode = ref<'text' | 'image'>('image');
const activeTab = ref('家居环境');
const activeMainTab = ref('灵感案例');
const sceneTabs = ['家居环境', '女性人物', '美食', '风景', '动物', '物品'];
const mainTabs = ['灵感案例', '文生图', '图生图'];
const cases = [
	{ name: '做同款', tone: 'living' },
	{ name: '做同款', tone: 'kitchen' },
	{ name: '做同款', tone: 'bedroom' },
	{ name: '做同款', tone: 'sofa' },
	{ name: '做同款', tone: 'hall' },
	{ name: '做同款', tone: 'wall' },
];

function goBack() {
	const pages = getCurrentPages();
	if (pages.length > 1) {
		uni.navigateBack();
		return;
	}
	uni.reLaunch({ url: '/pages/home/home' });
}

function startCreate(prompt = '家居环境灵感图，柔和自然光，现代简约风格') {
	uni.navigateTo({
		url: `/pages/generate/generate?type=image_gen&toolCode=ai_generate&prompt=${encodeURIComponent(prompt)}`,
	});
}

function startImageCreate(prompt: string) {
	uni.chooseImage({
		count: 1,
		sizeType: ['compressed'],
		sourceType: ['album', 'camera'],
		success: (res) => {
			const images = resolveChosenImages(res, 'ai-generate-reference.jpg');
			if (!images.length) {
				uni.showToast({ title: '图片读取失败，请重试', icon: 'none' });
				return;
			}
			const [image] = images;
			uni.navigateTo({
				url: `/pages/generate/generate?type=image_gen&toolCode=ai_generate&assetPath=${encodeURIComponent(image.path)}&assetName=${encodeURIComponent(image.name)}&assetMime=image/jpeg&assetSize=${image.size}&prompt=${encodeURIComponent(prompt)}`,
			});
		},
	});
}

function selectMode(mode: 'text' | 'image') {
	activeMode.value = mode;
	activeMainTab.value = mode === 'text' ? '文生图' : '图生图';
}

function selectMainTab(tab: string) {
	activeMainTab.value = tab;
	if (tab === '文生图') activeMode.value = 'text';
	if (tab === '图生图') activeMode.value = 'image';
}

function startByMode() {
	const prefix = activeMode.value === 'image' ? '上传参考图并生成相似风格' : '根据文字描述生成';
	const prompt = `${prefix}，${activeTab}，高级质感，真实光影`;
	if (activeMode.value === 'image') {
		startImageCreate(prompt);
		return;
	}
	startCreate(prompt);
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
</script>

<template>
	<scroll-view class="ai-gen" :style="pageStyle" scroll-y :show-scrollbar="false">
		<view class="page-canvas">
			<view class="top-close" @tap.stop="goBack"><xcx-close-icon class="close-icon" /></view>

			<view class="hero">
				<text class="eyebrow">输入描述或参考图</text>
				<text class="hero-title">AI帮你生图</text>
				<view class="mode-switch">
					<view class="mode" :class="{ active: activeMode === 'text' }" @click="selectMode('text')"><text>文生图</text></view>
					<view class="mode" :class="{ active: activeMode === 'image' }" @click="selectMode('image')"><text>图生图</text></view>
				</view>

				<view class="generate-demo" @tap="startByMode">
					<view class="ref-card">
						<view class="ref-photo"></view>
						<text>参考图</text>
					</view>
					<view class="demo-arrow"><text>参考相似图</text></view>
					<view class="result-card">
						<view class="photo-corner"></view>
						<view class="berry-bowl"></view>
						<view class="drink-cup"><view class="cup-leaf"></view></view>
						<view class="berry one"></view>
						<view class="berry two"></view>
						<view class="berry three"></view>
						<text class="result-tag">AI生图</text>
					</view>
				</view>
			</view>

			<view class="content">
				<view class="main-tabs">
					<text v-for="tab in mainTabs" :key="tab" :class="{ active: activeMainTab === tab }" @click="selectMainTab(tab)">{{ tab }}</text>
				</view>

				<scroll-view class="scene-tabs" scroll-x :show-scrollbar="false">
					<view v-for="tab in sceneTabs" :key="tab" class="scene-tab" :class="{ active: activeTab === tab }" @click="activeTab = tab">
						<text>{{ tab }}</text>
					</view>
				</scroll-view>

				<view class="case-grid">
					<view v-for="item in cases" :key="item.tone" class="case-card" :class="item.tone" @click="startCreate(`${activeTab}${item.name}，高级质感，真实光影`)" >
						<view class="room-art">
							<view class="ceiling"></view>
							<view class="floor"></view>
							<view class="window"></view>
							<view class="furniture a"></view>
							<view class="furniture b"></view>
							<view class="decor"></view>
						</view>
						<text>{{ item.name }}</text>
					</view>
				</view>
			</view>
		</view>
	</scroll-view>
</template>

<style lang="scss" scoped>
.ai-gen {
	width: 100%;
	height: 100vh;
	background: #fff;
	-webkit-overflow-scrolling: touch;
}

.page-canvas {
	position: relative;
	min-height: 1770rpx;
	background: #fff;
	padding-top: var(--status-bar-height);
	box-sizing: border-box;
}

.top-close {
	position: absolute;
	left: 18rpx;
	top: calc(var(--status-bar-height) + 42rpx);
	width: 76rpx;
	height: 76rpx;
	display: flex;
	align-items: center;
	justify-content: center;
	z-index: 4;
	color: #20242b;
}

.hero {
	position: relative;
	margin-top: 140rpx;
	height: 724rpx;
	background:
		radial-gradient(circle at 24% 43%, rgba(255, 255, 255, 0.22), transparent 18%),
		radial-gradient(circle at 79% 36%, rgba(255, 255, 255, 0.2), transparent 20%),
		linear-gradient(180deg, #d8b8d4 0%, #ecd7e8 62%, #fff 100%);
	overflow: hidden;
	padding-top: 48rpx;
	box-sizing: border-box;
}

.eyebrow,
.hero-title {
	display: block;
	text-align: center;
	color: #20242b;
}

.eyebrow {
	font-size: 31rpx;
	font-weight: 800;
	line-height: 1;
}

.hero-title {
	margin-top: 10rpx;
	font-size: 62rpx;
	font-weight: 900;
	letter-spacing: 1rpx;
	line-height: 1;
	text-shadow: 0 8rpx 18rpx rgba(90, 54, 86, 0.1);
}

.mode-switch {
	position: relative;
	z-index: 2;
	margin: 20rpx auto 0;
	width: 204rpx;
	height: 46rpx;
	border-radius: 26rpx;
	background: rgba(255, 255, 255, 0.86);
	display: flex;
	align-items: center;
	padding: 4rpx;
	box-sizing: border-box;
}

.mode {
	flex: 1;
	height: 38rpx;
	border-radius: 20rpx;
	display: flex;
	align-items: center;
	justify-content: center;
}

.mode text {
	font-size: 22rpx;
	font-weight: 700;
	color: #9e8a9a;
}

.mode.active {
	background: #fff;
	box-shadow: 0 4rpx 12rpx rgba(86, 48, 78, 0.12);
}

.mode.active text {
	color: #20242b;
}

.generate-demo {
	position: relative;
	margin: 34rpx auto 0;
	width: 560rpx;
	height: 392rpx;
}

.ref-card {
	position: absolute;
	left: 40rpx;
	top: 98rpx;
	width: 180rpx;
	height: 226rpx;
	border-radius: 8rpx;
	background: #fff;
	box-shadow: 0 14rpx 28rpx rgba(86, 48, 78, 0.18);
	transform: rotate(-10deg);
	overflow: hidden;
	z-index: 2;
}

.ref-card::after {
	content: '';
	position: absolute;
	right: 9rpx;
	top: 9rpx;
	width: 36rpx;
	height: 36rpx;
	border-radius: 50%;
	background: rgba(44, 39, 50, 0.4);
}

.ref-photo {
	position: absolute;
	left: 16rpx;
	right: 16rpx;
	top: 18rpx;
	height: 148rpx;
	border-radius: 6rpx;
	background:
		linear-gradient(152deg, #f4f2f4 0 20%, transparent 21%),
		linear-gradient(135deg, #1593b5 0 42%, #f3d9e7 43% 100%);
}

.ref-photo::before,
.ref-photo::after {
	content: '';
	position: absolute;
}

.ref-photo::before {
	left: 18rpx;
	bottom: 18rpx;
	width: 48rpx;
	height: 32rpx;
	border-radius: 4rpx;
	background: #f6eef5;
	box-shadow: 2rpx 16rpx 0 -4rpx rgba(34,38,48,.18);
}

.ref-photo::after {
	right: 24rpx;
	bottom: 12rpx;
	width: 44rpx;
	height: 80rpx;
	border-radius: 22rpx 22rpx 12rpx 12rpx;
	background: linear-gradient(90deg, #f3dbee, #b793d0);
}

.ref-card text {
	position: absolute;
	left: 18rpx;
	bottom: 16rpx;
	font-size: 19rpx;
	font-weight: 800;
	color: #333;
	background: rgba(255, 255, 255, 0.82);
	padding: 3rpx 9rpx;
	border-radius: 10rpx;
}

.demo-arrow {
	position: absolute;
	left: 214rpx;
	top: 92rpx;
	width: 134rpx;
	height: 96rpx;
	border-top: 6rpx solid #906ab0;
	border-right: 6rpx solid #906ab0;
	border-radius: 0 55rpx 0 0;
	transform: rotate(20deg);
}

.demo-arrow::after {
	content: '';
	position: absolute;
	right: -16rpx;
	top: -17rpx;
	width: 0;
	height: 0;
	border-left: 23rpx solid #906ab0;
	border-top: 16rpx solid transparent;
	border-bottom: 16rpx solid transparent;
	transform: rotate(45deg);
}

.demo-arrow text {
	position: absolute;
	left: -18rpx;
	top: -38rpx;
	font-size: 19rpx;
	font-weight: 800;
	color: #906ab0;
	white-space: nowrap;
}

.result-card {
	position: absolute;
	right: 52rpx;
	top: 22rpx;
	width: 268rpx;
	height: 262rpx;
	border-radius: 12rpx;
	background:
		radial-gradient(circle at 78% 22%, rgba(255,255,255,.55) 0 42rpx, transparent 43rpx),
		linear-gradient(180deg, #f3cee3 0%, #e6c6dc 100%);
	border: 6rpx solid rgba(255, 255, 255, 0.9);
	box-shadow: 0 16rpx 34rpx rgba(86, 48, 78, 0.18);
	overflow: hidden;
}

.photo-corner {
	position: absolute;
	left: 32rpx;
	top: 140rpx;
	width: 106rpx;
	height: 60rpx;
	border-radius: 50%;
	background: rgba(255, 255, 255, 0.42);
}

.berry-bowl {
	position: absolute;
	right: 34rpx;
	top: 148rpx;
	width: 78rpx;
	height: 34rpx;
	border-radius: 50%;
	background: rgba(255, 255, 255, 0.64);
}

.berry-bowl::before {
	content: '';
	position: absolute;
	left: 13rpx;
	top: -9rpx;
	width: 18rpx;
	height: 18rpx;
	border-radius: 50%;
	background: #29394f;
	box-shadow: 22rpx -4rpx 0 #24364d, 44rpx 1rpx 0 #2d4057;
}

.drink-cup {
	position: absolute;
	left: 96rpx;
	top: 72rpx;
	width: 82rpx;
	height: 122rpx;
	border-radius: 46rpx 46rpx 20rpx 20rpx;
	background:
		linear-gradient(90deg, rgba(255,255,255,.34), transparent 34%, rgba(255,255,255,.26) 70%),
		linear-gradient(90deg, #f4d9ed, #b790d0 52%, #f0d2e6);
	box-shadow: 0 18rpx 24rpx rgba(100, 73, 119, 0.12);
}

.drink-cup::before {
	content: '';
	position: absolute;
	left: 20rpx;
	top: -78rpx;
	width: 4rpx;
	height: 94rpx;
	background: #1e2430;
	transform: rotate(12deg);
}

.drink-cup::after {
	content: '';
	position: absolute;
	left: -20rpx;
	top: 32rpx;
	width: 126rpx;
	height: 38rpx;
	border-radius: 50%;
	background: rgba(255, 255, 255, 0.54);
}

.cup-leaf {
	position: absolute;
	right: 4rpx;
	top: -20rpx;
	width: 38rpx;
	height: 24rpx;
	border-radius: 50% 0 50% 0;
	background: #5e8c47;
	transform: rotate(-18deg);
}

.cup-leaf::after {
	content: '';
	position: absolute;
	left: -16rpx;
	top: 8rpx;
	width: 34rpx;
	height: 20rpx;
	border-radius: 0 50% 0 50%;
	background: #7aa261;
}

.berry {
	position: absolute;
	width: 25rpx;
	height: 25rpx;
	border-radius: 50%;
	background: #2b3c56;
}

.berry.one { left: 60rpx; top: 174rpx; }
.berry.two { right: 60rpx; top: 180rpx; }
.berry.three { right: 76rpx; top: 152rpx; }

.result-tag {
	position: absolute;
	right: 10rpx;
	bottom: 9rpx;
	padding: 4rpx 12rpx;
	border-radius: 8rpx;
	background: #89b83c;
	font-size: 18rpx;
	font-weight: 900;
	color: #fff;
}

.content {
	position: relative;
	z-index: 2;
	margin-top: -6rpx;
	background: #fff;
	padding-bottom: 56rpx;
}

.main-tabs {
	height: 86rpx;
	display: flex;
	align-items: center;
	justify-content: center;
	gap: 108rpx;
}

.main-tabs text {
	position: relative;
	font-size: 29rpx;
	color: #9a9ca4;
}

.main-tabs text.active {
	font-weight: 800;
	color: #20242b;
}

.main-tabs text.active::after {
	content: '';
	position: absolute;
	left: 50%;
	bottom: -17rpx;
	width: 40rpx;
	height: 5rpx;
	border-radius: 4rpx;
	background: #6258ff;
	transform: translateX(-50%);
}

.scene-tabs {
	height: 62rpx;
	white-space: nowrap;
	padding-left: 25rpx;
	box-sizing: border-box;
}

.scene-tab {
	display: inline-flex;
	align-items: center;
	height: 62rpx;
	margin-right: 37rpx;
}

.scene-tab text {
	font-size: 26rpx;
	color: #8d9098;
}

.scene-tab.active text {
	font-weight: 800;
	color: #20242b;
}

.case-grid {
	padding: 18rpx 25rpx 0;
	display: grid;
	grid-template-columns: repeat(3, 1fr);
	column-gap: 12rpx;
	row-gap: 22rpx;
	box-sizing: border-box;
}

.case-card {
	position: relative;
	height: 350rpx;
	border-radius: 12rpx;
	background: #edf0ee;
	overflow: hidden;
}

.case-card text {
	position: absolute;
	left: 0;
	right: 0;
	bottom: 0;
	height: 58rpx;
	line-height: 58rpx;
	background: rgba(255, 255, 255, 0.88);
	text-align: center;
	font-size: 25rpx;
	font-weight: 600;
	color: #444950;
}

.room-art {
	position: absolute;
	left: 0;
	right: 0;
	top: 0;
	bottom: 58rpx;
	background: linear-gradient(135deg, #e9ece6, #c8d0c5);
}

.room-art::before,
.room-art::after {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.living .room-art { background: linear-gradient(135deg, #f2f1eb, #66584e); }
.kitchen .room-art { background: linear-gradient(135deg, #ecf3ef, #a9bfb1); }
.bedroom .room-art { background: linear-gradient(135deg, #f1e8df, #c2b6a8); }
.sofa .room-art { background: linear-gradient(135deg, #e6e0d7, #b27450); }
.hall .room-art { background: linear-gradient(135deg, #f3efea, #958b82); }
.wall .room-art { background: linear-gradient(135deg, #d9e3e7, #73808a); }

.living .room-art::before {
	left: 18rpx;
	top: 26rpx;
	width: 78rpx;
	height: 130rpx;
	background: repeating-linear-gradient(90deg, #302722 0 8rpx, #7a6b5f 8rpx 18rpx);
	box-shadow: 92rpx 0 0 -8rpx rgba(60, 47, 40, 0.58);
}

.kitchen .room-art::before {
	left: 76rpx;
	top: 14rpx;
	width: 26rpx;
	height: 54rpx;
	border-radius: 0 0 14rpx 14rpx;
	background: #8a6b45;
	box-shadow: 0 50rpx 0 -8rpx rgba(255,255,255,.72);
}

.bedroom .room-art::before {
	left: 44rpx;
	bottom: 32rpx;
	width: 128rpx;
	height: 66rpx;
	border-radius: 12rpx;
	background: rgba(255,255,255,.72);
	box-shadow: 0 -28rpx 0 -12rpx rgba(150,108,74,.36);
}

.sofa .room-art::before {
	left: 22rpx;
	bottom: 36rpx;
	width: 150rpx;
	height: 54rpx;
	border-radius: 24rpx 24rpx 8rpx 8rpx;
	background: #b97b50;
	box-shadow: 0 24rpx 0 -10rpx #7e4e33;
}

.hall .room-art::before {
	left: 88rpx;
	top: 28rpx;
	width: 76rpx;
	height: 76rpx;
	border: 10rpx solid rgba(255,255,255,.72);
	border-radius: 50%;
}

.wall .room-art::before {
	left: 124rpx;
	top: 22rpx;
	width: 64rpx;
	height: 116rpx;
	border-radius: 3rpx;
	background: #4b555f;
}

.ceiling,
.floor,
.window,
.furniture,
.decor {
	position: absolute;
	box-sizing: border-box;
}

.ceiling {
	left: 38rpx;
	top: 0;
	width: 118rpx;
	height: 18rpx;
	border-radius: 0 0 14rpx 14rpx;
	background: rgba(255,255,255,.52);
}

.floor {
	left: 0;
	right: 0;
	bottom: 0;
	height: 58rpx;
	background: rgba(90, 68, 54, 0.28);
}

.window {
	right: 20rpx;
	top: 20rpx;
	width: 55rpx;
	height: 88rpx;
	border-radius: 8rpx;
	background: rgba(255, 255, 255, 0.5);
}

.window::before,
.window::after {
	content: '';
	position: absolute;
	background: rgba(110, 128, 124, 0.22);
}

.window::before {
	left: 50%;
	top: 0;
	width: 3rpx;
	height: 88rpx;
}

.window::after {
	left: 0;
	top: 42rpx;
	width: 55rpx;
	height: 3rpx;
}

.furniture {
	border-radius: 8rpx;
	background: rgba(70, 58, 48, 0.62);
}

.furniture.a {
	left: 20rpx;
	bottom: 28rpx;
	width: 92rpx;
	height: 46rpx;
}

.furniture.b {
	right: 26rpx;
	bottom: 32rpx;
	width: 50rpx;
	height: 78rpx;
}

.decor {
	left: 26rpx;
	top: 38rpx;
	width: 34rpx;
	height: 34rpx;
	border-radius: 50%;
	background: rgba(255,255,255,.42);
	box-shadow: 128rpx 22rpx 0 -12rpx rgba(255,255,255,.56);
}


.top-close .close-icon {
	width: 38rpx;
	height: 38rpx;
}

.top-close .close-icon::before,
.top-close .close-icon::after {
	width: 42rpx;
	height: 5rpx;
}

</style>
