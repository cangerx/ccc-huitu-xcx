<script setup lang="ts">
import { computed, ref } from 'vue';
import { getStatusBarStyle } from '@/utils/system';
import { onLoad } from '@dcloudio/uni-app';
const pageStyle = getStatusBarStyle();

const tabs = ['空白画布', '图片编辑', '拼图', '作图记录'];
const sizes = [
	{ name: '小红书适配封面图 (3:4)', width: 1242, height: 1656 },
	{ name: '抖音图文带货', width: 1242, height: 1656 },
	{ name: '朋友圈海报', width: 1080, height: 1440 },
];
const activeTab = ref(tabs[0]);
const selectedSizeName = ref(sizes[0].name);
const customSelected = ref(false);
const customWidth = ref('');
const customHeight = ref('');
const showVipPromo = ref(false);
const showCreateSheet = ref(false);
const selectedSize = computed(() => sizes.find(item => item.name === selectedSizeName.value) || sizes[0]);
const canvasSheetOpen = computed(() => showVipPromo.value || showCreateSheet.value);
const currentWidth = computed(() => {
	const custom = Number(customWidth.value);
	return customSelected.value && custom >= 100 ? Math.min(custom, 5000) : selectedSize.value.width;
});
const currentHeight = computed(() => {
	const custom = Number(customHeight.value);
	return customSelected.value && custom >= 100 ? Math.min(custom, 5000) : selectedSize.value.height;
});
const canvasSizeText = computed(() => `${currentWidth.value}x${currentHeight.value} px`);
const canvasUseCase = computed(() => customSelected.value ? '自定义商业设计画布' : selectedSize.value.name);
const createPrompt = computed(() => `创建${canvasSizeText.value}空白商业设计画布，用于${canvasUseCase.value}，需要干净留白、辅助参考线、适合继续排版商品图和营销文案`);
const previewStyle = computed(() => {
	const width = currentWidth.value;
	const height = currentHeight.value;
	const ratio = Math.max(width, height) / 258;
	return {
		width: `${Math.max(126, Math.round(width / ratio))}rpx`,
		height: `${Math.max(126, Math.round(height / ratio))}rpx`,
	};
});

onLoad((query) => {
	showVipPromo.value = query?.promo !== '0';
});

function goBack() {
	const pages = getCurrentPages();
	if (pages.length > 1) {
		uni.navigateBack();
		return;
	}
	uni.reLaunch({ url: '/pages/home/home' });
}

type ChosenImage = { path: string; name: string; size: number };

function resolveChosenImages(res: UniApp.ChooseImageSuccessCallbackResult, fallbackName: string) {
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

function goReferenceGenerate(images: ChosenImage[], prompt: string, toolCode = 'image_edit') {
	const assetPaths = images.map(item => encodeURIComponent(item.path)).join('|');
	const assetNames = images.map(item => encodeURIComponent(item.name)).join('|');
	const assetSizes = images.map(item => String(item.size || 0)).join('|');
	const assetMimes = images.map(() => 'image/jpeg').join('|');
	uni.navigateTo({
		url: `/pages/generate/generate?type=image_gen&toolCode=${toolCode}&assetPaths=${assetPaths}&assetNames=${assetNames}&assetMimes=${assetMimes}&assetSizes=${assetSizes}&prompt=${encodeURIComponent(prompt)}`,
	});
}

function openImageEdit() {
	activeTab.value = '图片编辑';
	uni.chooseImage({
		count: 1,
		sizeType: ['compressed'],
		sourceType: ['album', 'camera'],
		success: (res) => {
			const images = resolveChosenImages(res, 'canvas-edit.jpg');
			if (!images.length) {
				uni.showToast({ title: '图片读取失败，请重试', icon: 'none' });
				return;
			}
			goReferenceGenerate(
				images,
				`按${canvasSizeText.value}画布比例编辑上传图片，优化构图、边距、清晰度和商业设计质感`,
			);
		},
	});
}

function selectTab(tab: string) {
	activeTab.value = tab;
	if (tab === '图片编辑') {
		openImageEdit();
		return;
	}
	if (tab === '拼图') {
		uni.chooseImage({
			count: 9,
			sizeType: ['compressed'],
			sourceType: ['album', 'camera'],
			success: (res) => {
				const images = resolveChosenImages(res, 'canvas-collage.jpg');
				if (!images.length) {
					uni.showToast({ title: '图片读取失败，请重试', icon: 'none' });
					return;
				}
				goReferenceGenerate(
					images,
					`基于已选择的${images.length}张图片制作${canvasSizeText.value}拼图海报，统一色调、留白和版式`,
					'ai_collage',
				);
			},
		});
		return;
	}
	if (tab === '作图记录') {
		uni.navigateTo({ url: '/pages/space/space' });
	}
}

function selectSize(item: typeof sizes[number]) {
	selectedSizeName.value = item.name;
	customSelected.value = false;
	customWidth.value = '';
	customHeight.value = '';
}

function selectCustom() {
	if (canvasSheetOpen.value) return;
	customSelected.value = true;
	if (!customWidth.value) customWidth.value = String(selectedSize.value.width);
	if (!customHeight.value) customHeight.value = String(selectedSize.value.height);
}

function validateCustomSize() {
	if (!customSelected.value) return true;
	const width = Number(customWidth.value);
	const height = Number(customHeight.value);
	if (!Number.isFinite(width) || !Number.isFinite(height) || width < 100 || height < 100 || width > 5000 || height > 5000) {
		uni.showToast({ title: '请输入100-5000px的宽高', icon: 'none' });
		return false;
	}
	return true;
}

function openCreateSheet() {
	if (!validateCustomSize()) return;
	showCreateSheet.value = true;
}

function closeCreateSheet() {
	showCreateSheet.value = false;
}

function confirmCreateBlank() {
	if (!validateCustomSize()) return;
	showCreateSheet.value = false;
	uni.navigateTo({
		url: `/pages/generate/generate?type=image_gen&toolCode=canvas&prompt=${encodeURIComponent(createPrompt.value)}`,
	});
}

function goTemplateStart() {
	showCreateSheet.value = false;
	uni.reLaunch({ url: '/pages/templates/templates' });
}

function closeVipPromo() {
	showVipPromo.value = false;
}

function goVip() {
	showVipPromo.value = false;
	uni.navigateTo({ url: '/pages/vip/vip' });
}
</script>

<template>
	<view class="canvas-page" :style="pageStyle" :class="{ 'promo-open': showVipPromo, 'sheet-open': canvasSheetOpen }">
		<view class="nav-row">
			<view class="close-hit" @click="goBack"><xcx-close-icon class="close-icon" /></view>
			<text class="nav-title">创建空白画布</text>
			<view class="album-hit" @click="openImageEdit">
				<view class="album-icon"></view>
			</view>
		</view>

		<view class="tab-row">
			<view v-for="tab in tabs" :key="tab" class="tab" :class="{ active: activeTab === tab }" @click="selectTab(tab)">
				<text>{{ tab }}</text>
			</view>
		</view>

		<view class="canvas-preview">
			<view class="blank-paper" :style="previewStyle"></view>
			<text>{{ canvasSizeText }}</text>
		</view>

		<view class="section custom-section">
			<view class="custom-head">
				<text class="section-title">自定义尺寸</text>
				<text class="range">宽高范围：100-5000 px</text>
			</view>
			<view class="size-form">
				<view class="radio" :class="{ active: customSelected }" @click="selectCustom"></view>
				<view class="input-box" :class="{ active: customSelected }" @click="selectCustom">
					<input v-if="!canvasSheetOpen" v-model="customWidth" class="size-input" type="number" placeholder="宽" placeholder-class="input-placeholder" @focus="selectCustom" />
					<view v-else class="size-input input-static"><text>{{ customWidth || '宽' }}</text></view>
					<text>px</text>
				</view>
				<view class="input-box" :class="{ active: customSelected }" @click="selectCustom">
					<input v-if="!canvasSheetOpen" v-model="customHeight" class="size-input" type="number" placeholder="高" placeholder-class="input-placeholder" @focus="selectCustom" />
					<view v-else class="size-input input-static"><text>{{ customHeight || '高' }}</text></view>
					<text>px</text>
				</view>
				<view class="unit-select"><text>px</text><view class="unit-arrow"></view></view>
			</view>
		</view>

		<view class="section size-section">
			<text class="section-title">推荐尺寸类型</text>
			<view class="size-list">
				<view v-for="item in sizes" :key="item.name" class="size-item" @click="selectSize(item)">
					<view class="select-dot" :class="{ active: !customSelected && item.name === selectedSizeName }"></view>
					<text class="size-name">{{ item.name }}</text>
					<text class="size-value">{{ item.width }}x{{ item.height }} px</text>
				</view>
			</view>
		</view>

		<view v-if="!canvasSheetOpen" class="canvas-bottom-action">
			<button class="create-btn" @click="openCreateSheet">创建画布</button>
			<button class="template-btn" @click="goTemplateStart">用模板开始</button>
		</view>

		<view v-if="showCreateSheet" class="canvas-sheet-mask" @touchmove.stop.prevent @tap="closeCreateSheet" @touchend.stop.prevent="closeCreateSheet">
			<view class="canvas-create-sheet" @touchmove.stop @tap.stop @touchend.stop>
				<view class="sheet-head">
					<text class="sheet-title">确认创建画布</text>
					<view class="sheet-close" @tap.stop="closeCreateSheet" @touchend.stop.prevent="closeCreateSheet"><xcx-close-icon class="close-icon" /></view>
				</view>
				<view class="sheet-preview">
					<view class="sheet-paper" :style="previewStyle"></view>
					<view class="sheet-copy">
						<text class="sheet-size">{{ canvasSizeText }}</text>
						<text class="sheet-use">{{ canvasUseCase }}</text>
					</view>
				</view>
				<view class="sheet-tips">
					<view class="tip-row"><view></view><text>按当前尺寸生成空白商业设计画布</text></view>
					<view class="tip-row"><view></view><text>会带上留白、参考线和后续排版提示</text></view>
				</view>
				<button class="sheet-primary" @click="confirmCreateBlank">开始创建</button>
			</view>
		</view>

		<xcx-vip-promo :visible="showVipPromo" @close="closeVipPromo" @open="goVip" />
	</view>
</template>

<style lang="scss" scoped>
.canvas-page {
	min-height: 100vh;
	background: #fff;
	color: #20242b;
	padding-top: var(--status-bar-height);
	box-sizing: border-box;
	overflow: hidden;
}

.canvas-page.promo-open {
	height: 100vh;
}

.canvas-page.sheet-open {
	height: 100vh;
	overflow: hidden;
}

.nav-row {
	height: 118rpx;
	display: flex;
	align-items: center;
	justify-content: center;
	position: relative;
}

.close-hit,
.album-hit {
	position: absolute;
	top: 14rpx;
	width: 88rpx;
	height: 88rpx;
	display: flex;
	align-items: center;
	justify-content: center;
}

.close-hit {
	left: 16rpx;
	color: #11141a;
}

.album-hit {
	right: 28rpx;
}

.nav-title {
	font-size: 35rpx;
	font-weight: 500;
	color: #20242b;
}

.album-icon {
	position: relative;
	width: 50rpx;
	height: 43rpx;
	border-radius: 10rpx;
	border: 5rpx solid #20242b;
	box-sizing: border-box;
}

.album-icon::before,
.album-icon::after {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.album-icon::before {
	right: -15rpx;
	bottom: -10rpx;
	width: 24rpx;
	height: 24rpx;
	border: 5rpx solid #20242b;
	border-radius: 50%;
	background: #fff;
}

.album-icon::after {
	right: -8rpx;
	bottom: -3rpx;
	width: 5rpx;
	height: 18rpx;
	background: #20242b;
	box-shadow: -7rpx 7rpx 0 -1rpx #20242b, 7rpx 7rpx 0 -1rpx #20242b;
}

.tab-row {
	height: 106rpx;
	display: flex;
	align-items: flex-start;
	padding: 0 30rpx;
	box-sizing: border-box;
	border-bottom: 2rpx solid transparent;
}

.tab {
	position: relative;
	flex: 1;
	height: 86rpx;
	display: flex;
	align-items: center;
	justify-content: center;
}

.tab text {
	font-size: 32rpx;
	color: #96989f;
	white-space: nowrap;
}

.tab.active text {
	color: #20242b;
	font-weight: 600;
}

.tab.active::after {
	content: '';
	position: absolute;
	left: 50%;
	bottom: 0;
	width: 64rpx;
	height: 7rpx;
	border-radius: 5rpx;
	background: #6258ff;
	transform: translateX(-50%);
}

.canvas-preview {
	height: 520rpx;
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
}

.blank-paper {
	width: 194rpx;
	height: 258rpx;
	border-radius: 18rpx;
	background: #fff;
	border: 2rpx solid #e8e9ed;
	box-shadow: 0 6rpx 18rpx rgba(28, 31, 42, 0.06);
	transition: width 0.16s ease, height 0.16s ease;
}

.canvas-preview text {
	margin-top: 42rpx;
	font-size: 30rpx;
	color: #777a82;
}

.section {
	border-top: 2rpx solid #f0f1f4;
	padding: 40rpx 32rpx 0;
	box-sizing: border-box;
}

.custom-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
}

.section-title {
	font-size: 34rpx;
	font-weight: 600;
	color: #20242b;
}

.range {
	font-size: 27rpx;
	color: #8f9198;
}

.size-form {
	margin-top: 52rpx;
	display: flex;
	align-items: center;
}

.radio {
	position: relative;
	width: 49rpx;
	height: 49rpx;
	border-radius: 50%;
	border: 4rpx solid #cdd0d6;
	box-sizing: border-box;
	margin-right: 34rpx;
	flex-shrink: 0;
}

.radio.active {
	border: 0;
	background: #3c34b8;
}

.radio.active::after {
	content: '';
	position: absolute;
	left: 14rpx;
	top: 9rpx;
	width: 19rpx;
	height: 28rpx;
	border-right: 5rpx solid #fff;
	border-bottom: 5rpx solid #fff;
	transform: rotate(45deg);
	box-sizing: border-box;
}

.input-box {
	width: 235rpx;
	height: 72rpx;
	border-radius: 10rpx;
	background: #f8f8fb;
	display: flex;
	align-items: center;
	justify-content: space-between;
	padding: 0 24rpx;
	box-sizing: border-box;
	margin-right: 24rpx;
	border: 2rpx solid transparent;
	transition: border-color 0.14s ease, background 0.14s ease;
}

.input-box.active {
	background: #fff;
	border-color: #3c34b8;
}

.input-box text {
	font-size: 30rpx;
	color: #b1b3ba;
}

.size-input {
	flex: 1;
	height: 72rpx;
	font-size: 30rpx;
	color: #20242b;
}

.input-static {
	display: flex;
	align-items: center;
}

.input-static text {
	font-size: 30rpx;
	color: #b1b3ba;
}

.input-placeholder {
	color: #b1b3ba;
}

.unit-select {
	display: flex;
	align-items: center;
	gap: 14rpx;
	margin-left: auto;
}

.unit-select text {
	font-size: 32rpx;
	color: #20242b;
}

.unit-arrow {
	width: 16rpx;
	height: 16rpx;
	border-right: 4rpx solid #20242b;
	border-bottom: 4rpx solid #20242b;
	transform: rotate(45deg);
	box-sizing: border-box;
	margin-top: -8rpx;
	flex-shrink: 0;
}

.size-section {
	margin-top: 54rpx;
	border-top: 0;
	padding-top: 0;
}

.size-list {
	margin-top: 42rpx;
}

.size-item {
	height: 110rpx;
	display: flex;
	align-items: center;
}

.select-dot {
	width: 50rpx;
	height: 50rpx;
	border-radius: 50%;
	border: 4rpx solid #cdd0d6;
	box-sizing: border-box;
	margin-right: 32rpx;
}

.select-dot.active {
	position: relative;
	border: 0;
	background: #3c34b8;
}

.select-dot.active::after {
	content: '';
	position: absolute;
	left: 14rpx;
	top: 9rpx;
	width: 19rpx;
	height: 28rpx;
	border-right: 5rpx solid #fff;
	border-bottom: 5rpx solid #fff;
	transform: rotate(45deg);
}

.size-name {
	font-size: 32rpx;
	color: #20242b;
}

.size-value {
	margin-left: auto;
	font-size: 27rpx;
	color: #8f9198;
}

.canvas-bottom-action {
	position: fixed;
	left: 0;
	right: 0;
	bottom: 0;
	padding: 20rpx 30rpx calc(22rpx + env(safe-area-inset-bottom));
	background: rgba(255, 255, 255, 0.98);
	display: flex;
	gap: 18rpx;
	box-sizing: border-box;
	z-index: 20;
}

.create-btn,
.template-btn {
	flex: 1;
	height: 92rpx;
	line-height: 92rpx;
	border-radius: 20rpx;
	font-size: 30rpx;
	font-weight: 900;
	border: 0;
}

.create-btn::after,
.template-btn::after,
.sheet-primary::after {
	border: 0;
}

.create-btn {
	background: #6258ff;
	color: #fff;
}

.template-btn {
	background: #f2f3f7;
	color: #25262b;
}

.canvas-sheet-mask {
	position: fixed;
	left: 0;
	right: 0;
	top: 0;
	bottom: 0;
	z-index: 999;
	background: rgba(0, 0, 0, 0.56);
	display: flex;
	align-items: flex-end;
	touch-action: none;
}

.canvas-create-sheet {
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

.sheet-preview {
	min-height: 214rpx;
	border-radius: 24rpx;
	background: #f8f9fc;
	display: flex;
	align-items: center;
	justify-content: center;
	gap: 34rpx;
	padding: 28rpx;
	box-sizing: border-box;
}

.sheet-paper {
	border-radius: 14rpx;
	background: #fff;
	border: 2rpx solid #e4e7ee;
	box-shadow: 0 10rpx 24rpx rgba(28, 31, 42, 0.08);
	flex-shrink: 0;
}

.sheet-copy {
	display: flex;
	flex-direction: column;
}

.sheet-size {
	font-size: 34rpx;
	font-weight: 900;
	color: #20242b;
}

.sheet-use {
	margin-top: 14rpx;
	font-size: 26rpx;
	line-height: 1.42;
	color: #777a82;
}

.sheet-tips {
	margin-top: 24rpx;
	display: flex;
	flex-direction: column;
	gap: 16rpx;
}

.tip-row {
	display: flex;
	align-items: center;
	gap: 14rpx;
}

.tip-row view {
	width: 16rpx;
	height: 16rpx;
	border-radius: 50%;
	background: #6258ff;
	flex-shrink: 0;
}

.tip-row text {
	font-size: 26rpx;
	color: #555a64;
}

.sheet-primary {
	margin-top: 30rpx;
	height: 92rpx;
	line-height: 92rpx;
	border-radius: 20rpx;
	background: #6258ff;
	color: #fff;
	font-size: 30rpx;
	font-weight: 900;
	border: 0;
}


.close-hit .close-icon {
	width: 40rpx;
	height: 40rpx;
}

.close-hit .close-icon::before,
.close-hit .close-icon::after {
	width: 46rpx;
	height: 5rpx;
}

</style>
