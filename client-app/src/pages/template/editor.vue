<script setup lang="ts">
import { computed, ref } from 'vue';
import { onLoad } from '@dcloudio/uni-app';
import { getStatusBarStyle } from '@/utils/system';
import type { AppTemplate } from '@/api/content';

const pageStyle = getStatusBarStyle();

type EditorToolKey = 'template' | 'size' | 'collage' | 'image' | 'text' | 'sticker' | 'background';
type EditorTool = { key: EditorToolKey; label: string };
type TemplateCard = Partial<AppTemplate> & {
	title: string;
	tone: string;
	variant: string;
	free?: boolean;
	resolution?: string;
};
type ToastState = { show: boolean; text: string };
type LayerKey = 'product' | 'title' | 'badge';
type LayerItem = { key: LayerKey; label: string; desc: string };
type ToolSheetKey = Exclude<EditorToolKey, 'image' | 'text' | 'sticker'>;
type ExportAction = { key: string; label: string; desc: string };

const fallbackTemplate: TemplateCard = {
	key: 'green_perfume',
	categoryCode: 'ecommerce',
	title: '清甜山茶香 纯净一夏',
	tone: 'green',
	variant: 'perfume',
	taskType: 'image_gen',
	resolution: '1200 x 1920px',
};

const editorTools: EditorTool[] = [
	{ key: 'template', label: '模板' },
	{ key: 'size', label: '尺寸' },
	{ key: 'collage', label: '拼图' },
	{ key: 'image', label: '加图' },
	{ key: 'text', label: '加字' },
	{ key: 'sticker', label: '贴纸' },
	{ key: 'background', label: '背景' },
];

const layerItems: LayerItem[] = [
	{ key: 'title', label: '标题文案', desc: 'New Products / 主标题 / 活动利益点' },
	{ key: 'product', label: '商品主体', desc: '香水瓶主体、台面、花朵与竹叶' },
	{ key: 'badge', label: '卖点徽章', desc: 'CT新品、纯白、香水礼盒圆章' },
];

const exportActions: ExportAction[] = [
	{ key: 'album', label: '保存到相册', desc: '导出当前画布为高清图片' },
	{ key: 'space', label: '保存到我的空间', desc: '同步保存到作品空间' },
	{ key: 'copy', label: '复制分享链接', desc: '复制作品链接用于分享' },
];

const toolSheetOptions: Record<ToolSheetKey, Array<{ label: string; desc: string }>> = {
	template: [
		{ label: '当前电商海报模板', desc: '保留当前商品图、标题和水印结构' },
		{ label: '同款清新商品模板', desc: '切换为浅绿高转化商品版式' },
		{ label: '社媒种草封面模板', desc: '适合小红书和内容封面' },
	],
	size: [
		{ label: '1200 x 1920px', desc: '当前竖版电商海报尺寸' },
		{ label: '1242 x 1656px', desc: '小红书 3:4 封面适配' },
		{ label: '1080 x 1440px', desc: '朋友圈海报比例' },
	],
	collage: [
		{ label: '商品主图 + 细节图', desc: '自动排布主图和局部细节' },
		{ label: '三图卖点拼图', desc: '适合展示多角度卖点' },
		{ label: '上下分屏对比', desc: '适合前后对比和系列图' },
	],
	background: [
		{ label: '清甜山茶绿', desc: '当前清新商品氛围背景' },
		{ label: '柔光米白', desc: '高级留白商品主图背景' },
		{ label: '浅蓝科技感', desc: '适合电子产品和清爽场景' },
	],
};

const card = ref<TemplateCard>(fallbackTemplate);
const activeTool = ref<EditorToolKey>('template');
const watermarkRemoved = ref(false);
const selectedLayer = ref<LayerKey | ''>('product');
const historyIndex = ref(0);
const historyLength = ref(1);
const saving = ref(false);
const showLayerPanel = ref(false);
const activeToolSheet = ref<ToolSheetKey | ''>('');
const showExportSheet = ref(false);
const selectedToolOptions = ref<Record<ToolSheetKey, string>>({
	template: '当前电商海报模板',
	size: fallbackTemplate.resolution || '1200 x 1920px',
	collage: '商品主图 + 细节图',
	background: '清甜山茶绿',
});
const toast = ref<ToastState>({ show: false, text: '' });
let toastTimer: ReturnType<typeof setTimeout> | undefined;

const displayTitle = computed(() => templateTitle(card.value));
const resolutionText = computed(() => card.value.resolution || '1200 x 1920px');
const undoDisabled = computed(() => historyIndex.value <= 0);
const redoDisabled = computed(() => historyIndex.value >= historyLength.value - 1);
const watermarkVisible = computed(() => !watermarkRemoved.value);
const saveText = computed(() => saving.value ? '保存中' : '保存');
const activeToolSheetTitle = computed(() => {
	if (!activeToolSheet.value) return '';
	return editorTools.find(item => item.key === activeToolSheet.value)?.label || '';
});
const activeToolSheetOptions = computed(() => activeToolSheet.value ? toolSheetOptions[activeToolSheet.value] : []);

onLoad((query) => {
	const key = decodeURIComponent(String(query?.key || ''));
	const cached = readCachedTemplate();
	if (cached) {
		card.value = cached;
	} else if (key === 'pink_hairdryer') {
		card.value = { ...fallbackTemplate, key, title: '超轻机身设计', tone: 'mist', variant: 'dryer' };
	}
});

function readCachedTemplate(): TemplateCard | null {
	try {
		const cached = uni.getStorageSync('templateEditor:selected') || uni.getStorageSync('templateDetail:selected');
		if (cached?.title) return normalizeTemplate(cached);
	} catch (e) {}
	return null;
}

function normalizeTemplate(item: Partial<TemplateCard>): TemplateCard {
	return {
		...item,
		title: item.title || fallbackTemplate.title,
		tone: item.tone || fallbackTemplate.tone,
		variant: item.variant || fallbackTemplate.variant,
		resolution: item.resolution || fallbackTemplate.resolution,
	};
}

function templateTitle(item: TemplateCard) {
	return item.title.replace(/\n/g, ' ').replace(/\s+/g, ' ').trim();
}

function goBack() {
	const pages = getCurrentPages();
	if (pages.length > 1) {
		uni.navigateBack();
		return;
	}
	uni.reLaunch({ url: '/pages/templates/templates' });
}

function toggleMore() {
	closeToolSheet();
	showLayerPanel.value = false;
	showExportSheet.value = true;
}

function closeExportSheet() {
	showExportSheet.value = false;
}

function chooseExportAction(action: ExportAction) {
	showExportSheet.value = false;
	if (action.key === 'copy') {
		uni.setClipboardData?.({ data: `template-editor://${card.value.key || 'poster'}` });
		showToast('分享链接已复制');
		return;
	}
	if (action.key === 'space') {
		saveDesign();
		return;
	}
	showToast('已导出高清图片');
}

function saveDesign() {
	if (saving.value) return;
	saving.value = true;
	setTimeout(() => {
		saving.value = false;
		showToast('已保存到我的空间');
	}, 520);
}

function removeWatermark() {
	watermarkRemoved.value = true;
	pushHistory();
	showToast('已去除官方水印');
}

function selectTool(tool: EditorTool) {
	activeTool.value = tool.key;
	if (tool.key === 'image') {
		closeToolSheet();
		chooseImageLayer();
		return;
	}
	if (tool.key === 'text') {
		closeToolSheet();
		selectedLayer.value = 'title';
		pushHistory();
		showToast('已选中文案图层');
		return;
	}
	if (tool.key === 'sticker') {
		closeToolSheet();
		selectedLayer.value = 'badge';
		pushHistory();
		showToast('已添加贴纸素材');
		return;
	}
	openToolSheet(tool.key);
}

function openToolSheet(key: ToolSheetKey) {
	showLayerPanel.value = false;
	showExportSheet.value = false;
	activeToolSheet.value = key;
}

function closeToolSheet() {
	activeToolSheet.value = '';
}

function chooseToolOption(option: { label: string; desc: string }) {
	const key = activeToolSheet.value;
	if (!key) return;
	selectedToolOptions.value = { ...selectedToolOptions.value, [key]: option.label };
	if (key === 'size') {
		card.value = { ...card.value, resolution: option.label };
	}
	activeToolSheet.value = '';
	pushHistory();
	showToast(`已应用${option.label}`);
}

function chooseImageLayer() {
	uni.chooseImage({
		count: 1,
		sizeType: ['compressed'],
		sourceType: ['album', 'camera'],
		success: () => {
			selectedLayer.value = 'product';
			pushHistory();
			showToast('图片已添加到画布');
		},
	});
}

function selectLayer(layer: LayerKey) {
	selectedLayer.value = layer;
}

function pushHistory() {
	if (historyIndex.value < historyLength.value - 1) {
		historyLength.value = historyIndex.value + 1;
	}
	historyLength.value += 1;
	historyIndex.value = historyLength.value - 1;
}

function undo() {
	if (undoDisabled.value) return;
	historyIndex.value -= 1;
	showToast('已撤销');
}

function redo() {
	if (redoDisabled.value) return;
	historyIndex.value += 1;
	showToast('已重做');
}

function openLayerPanel() {
	closeToolSheet();
	showExportSheet.value = false;
	showLayerPanel.value = true;
}

function closeLayerPanel() {
	showLayerPanel.value = false;
}

function chooseLayer(layer: LayerItem) {
	selectedLayer.value = layer.key;
	showLayerPanel.value = false;
	showToast(`已选中${layer.label}`);
}

function showToast(text: string) {
	toast.value = { show: true, text };
	if (toastTimer) clearTimeout(toastTimer);
	toastTimer = setTimeout(() => {
		toast.value = { show: false, text: '' };
	}, 1300);
}
</script>

<template>
	<view class="editor-page" :style="pageStyle">
		<view class="editor-top">
			<view class="back-hit" @tap="goBack"><view class="back-icon"></view></view>
			<view class="watermark-pill" @tap="removeWatermark"><view class="gem-icon"></view><text>去除官方水印</text></view>
			<view class="save-btn" :class="{ saving }" @tap="saveDesign"><text>{{ saveText }}</text></view>
			<view class="more-hit" @tap="toggleMore"><view class="more-dot"></view><view class="more-dot"></view><view class="more-dot"></view></view>
		</view>

		<view v-if="!showExportSheet && !activeToolSheet && !showLayerPanel" class="tip-bubble"><view class="tip-spark"></view><text>可以直接在画布中超清导出图片啦～</text></view>

		<view class="canvas-stage">
			<view class="design-poster" :class="[card.tone, card.variant]">
				<view class="poster-bg"></view>
				<view v-if="watermarkVisible" class="watermark-grid">
					<text v-for="i in 12" :key="i">cangtu</text>
				</view>
				<view class="title-layer" :class="{ selected: selectedLayer === 'title' }" @tap="selectLayer('title')">
					<text class="eyebrow">New Products</text>
					<text class="main-title">{{ displayTitle }}</text>
					<text class="discount">前100名下单立减30元</text>
				</view>
				<view class="badge-layer" :class="{ selected: selectedLayer === 'badge' }" @tap="selectLayer('badge')"><text>CT新品\n纯白\n香水礼盒</text></view>
				<view class="product-layer" :class="{ selected: selectedLayer === 'product' }" @tap="selectLayer('product')">
					<view class="perfume-bottle"><view></view></view>
				</view>
				<view class="flower"></view>
				<view class="stone"></view>
				<view class="plant-line a"></view>
				<view class="plant-line b"></view>
			</view>
		</view>

		<view class="editor-actions">
			<view class="undo-hit" :class="{ disabled: undoDisabled }" @tap="undo"><view class="undo-icon"></view></view>
			<view class="redo-hit" :class="{ disabled: redoDisabled }" @tap="redo"><view class="redo-icon"></view></view>
			<view class="layer-hit" @tap="openLayerPanel"><view class="layer-icon"></view></view>
		</view>

		<scroll-view class="tool-strip" scroll-x :show-scrollbar="false" :scroll-with-animation="true">
			<view class="tool-track">
				<view v-for="tool in editorTools" :key="tool.key" class="tool-item" :class="[{ active: activeTool === tool.key }, `tool-${tool.key}`]" @tap="selectTool(tool)">
					<view class="tool-icon"><view></view></view>
					<text>{{ tool.label }}</text>
				</view>
			</view>
		</scroll-view>

		<view v-if="showExportSheet" class="export-mask" @touchmove.stop.prevent @tap="closeExportSheet" @touchend.stop.prevent="closeExportSheet">
			<view class="export-sheet" @tap.stop @touchend.stop>
				<view class="export-head">
					<text>导出与分享</text>
					<view class="export-close" @tap.stop="closeExportSheet" @touchend.stop.prevent="closeExportSheet"><xcx-close-icon class="close-icon" /></view>
				</view>
				<view class="export-list">
					<view v-for="action in exportActions" :key="action.key" class="export-row" :class="`export-${action.key}`" @tap="chooseExportAction(action)">
						<view class="export-icon"><view></view></view>
						<view class="export-copy">
							<text class="export-title">{{ action.label }}</text>
							<text class="export-desc">{{ action.desc }}</text>
						</view>
						<view class="export-arrow"></view>
					</view>
				</view>
			</view>
		</view>

		<view v-if="activeToolSheet" class="tool-sheet-mask" @touchmove.stop.prevent @tap="closeToolSheet" @touchend.stop.prevent="closeToolSheet">
			<view class="tool-sheet" @tap.stop @touchend.stop>
				<view class="tool-sheet-head">
					<text>{{ activeToolSheetTitle }}</text>
					<view class="tool-sheet-close" @tap.stop="closeToolSheet" @touchend.stop.prevent="closeToolSheet"><xcx-close-icon class="close-icon" /></view>
				</view>
				<view class="tool-option-list">
					<view v-for="option in activeToolSheetOptions" :key="option.label" class="tool-option-row" :class="{ active: activeToolSheet && selectedToolOptions[activeToolSheet] === option.label }" @tap="chooseToolOption(option)">
						<view class="tool-option-icon"></view>
						<view class="tool-option-copy">
							<text class="tool-option-title">{{ option.label }}</text>
							<text class="tool-option-desc">{{ option.desc }}</text>
						</view>
						<view class="tool-option-check"></view>
					</view>
				</view>
			</view>
		</view>

		<view v-if="showLayerPanel" class="layer-mask" @touchmove.stop.prevent @tap="closeLayerPanel" @touchend.stop.prevent="closeLayerPanel">
			<view class="layer-panel" @tap.stop @touchend.stop>
				<view class="layer-panel-head">
					<text>图层</text>
					<view class="layer-close" @tap.stop="closeLayerPanel" @touchend.stop.prevent="closeLayerPanel"><xcx-close-icon class="close-icon" /></view>
				</view>
				<view class="layer-list">
					<view v-for="layer in layerItems" :key="layer.key" class="layer-row" :class="{ active: selectedLayer === layer.key }" @tap="chooseLayer(layer)">
						<view class="layer-thumb" :class="`layer-${layer.key}`"></view>
						<view class="layer-copy">
							<text class="layer-name">{{ layer.label }}</text>
							<text class="layer-desc">{{ layer.desc }}</text>
						</view>
						<view class="layer-check"></view>
					</view>
				</view>
			</view>
		</view>

		<view v-if="toast.show" class="editor-toast"><text>{{ toast.text }}</text></view>
	</view>
</template>

<style lang="scss" scoped>
.editor-page {
	height: 100vh;
	background: #fff;
	padding-top: var(--status-bar-height);
	box-sizing: border-box;
	overflow: hidden;
	color: #20242b;
}

.editor-top {
	height: 92rpx;
	display: flex;
	align-items: center;
	padding: 0 10rpx 0 20rpx;
	gap: 10rpx;
	box-sizing: border-box;
}

.back-hit {
	width: 62rpx;
	height: 62rpx;
	border-radius: 50%;
	background: rgba(255, 255, 255, 0.94);
	border: 2rpx solid #eef0f4;
	display: flex;
	align-items: center;
	justify-content: center;
	box-shadow: 0 8rpx 22rpx rgba(32, 36, 43, 0.06);
}

.back-icon {
	width: 22rpx;
	height: 22rpx;
	border-left: 5rpx solid #20242b;
	border-bottom: 5rpx solid #20242b;
	transform: rotate(45deg);
	box-sizing: border-box;
}

.watermark-pill {
	height: 62rpx;
	padding: 0 16rpx;
	border-radius: 34rpx;
	border: 2rpx solid #e8ebef;
	background: rgba(255,255,255,.96);
	display: flex;
	align-items: center;
	gap: 8rpx;
	box-sizing: border-box;
	min-width: 0;
	max-width: 246rpx;
	flex-shrink: 1;
}

.watermark-pill text {
	font-size: 26rpx;
	font-weight: 700;
	color: #20242b;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.gem-icon {
	position: relative;
	width: 28rpx;
	height: 22rpx;
	border-radius: 7rpx 7rpx 10rpx 10rpx;
	background: #ffe0cf;
	border: 3rpx solid #e0a48d;
	box-sizing: border-box;
}

.gem-icon::before {
	content: '';
	position: absolute;
	left: 5rpx;
	top: -8rpx;
	width: 14rpx;
	height: 14rpx;
	border-left: 3rpx solid #e0a48d;
	border-top: 3rpx solid #e0a48d;
	background: #ffe0cf;
	transform: rotate(45deg);
	box-sizing: border-box;
}

.save-btn {
	margin-left: auto;
	height: 68rpx;
	min-width: 96rpx;
	padding: 0 18rpx;
	border-radius: 36rpx 0 0 36rpx;
	background: #665cff;
	display: flex;
	align-items: center;
	justify-content: center;
}

.save-btn.saving {
	opacity: .72;
}

.save-btn text {
	font-size: 28rpx;
	font-weight: 900;
	color: #fff;
}

.more-hit {
	width: 54rpx;
	height: 68rpx;
	border-radius: 0 36rpx 36rpx 0;
	background: #665cff;
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	gap: 6rpx;
}

.more-dot {
	width: 7rpx;
	height: 7rpx;
	border-radius: 50%;
	background: #fff;
}

.tip-bubble {
	position: absolute;
	right: 28rpx;
	top: calc(var(--status-bar-height) + 92rpx);
	z-index: 8;
	height: 58rpx;
	padding: 0 24rpx 0 20rpx;
	border-radius: 12rpx;
	background: linear-gradient(90deg, #736cff, #6258ff);
	display: flex;
	align-items: center;
	gap: 10rpx;
	box-sizing: border-box;
	box-shadow: 0 10rpx 22rpx rgba(98, 88, 255, 0.22);
}

.tip-bubble::after {
	content: '';
	position: absolute;
	right: 24rpx;
	top: -12rpx;
	width: 0;
	height: 0;
	border-left: 12rpx solid transparent;
	border-right: 12rpx solid transparent;
	border-bottom: 14rpx solid #665cff;
}

.tip-bubble text {
	font-size: 25rpx;
	font-weight: 700;
	color: #fff;
}

.tip-spark {
	position: relative;
	width: 24rpx;
	height: 24rpx;
	flex-shrink: 0;
}

.tip-spark::before,
.tip-spark::after {
	content: '';
	position: absolute;
	left: 10rpx;
	top: 2rpx;
	width: 5rpx;
	height: 20rpx;
	border-radius: 5rpx;
	background: #fff;
}

.tip-spark::after {
	transform: rotate(90deg);
}

.canvas-stage {
	position: absolute;
	left: 8rpx;
	right: 8rpx;
	top: calc(var(--status-bar-height) + 132rpx);
	bottom: 252rpx;
	background: #f7f8fa;
	display: flex;
	align-items: center;
	justify-content: center;
	overflow: hidden;
}

.design-poster {
	position: relative;
	width: 734rpx;
	height: 1120rpx;
	background: linear-gradient(180deg, #a9bf99, #e6efd8);
	overflow: hidden;
	transform: scale(.86);
	transform-origin: center;
	box-shadow: 0 10rpx 30rpx rgba(31, 41, 55, 0.08);
}

.poster-bg {
	position: absolute;
	inset: 0;
	background:
		radial-gradient(circle at 68% 22%, rgba(255,255,255,.36) 0 140rpx, transparent 142rpx),
		radial-gradient(circle at 24% 72%, rgba(255,255,255,.28) 0 98rpx, transparent 100rpx),
		linear-gradient(180deg, rgba(255,255,255,.16), rgba(255,255,255,.45));
}

.watermark-grid {
	position: absolute;
	inset: -70rpx;
	z-index: 10;
	display: grid;
	grid-template-columns: repeat(3, 1fr);
	gap: 40rpx 28rpx;
	transform: rotate(-38deg);
	pointer-events: none;
}

.watermark-grid text {
	font-size: 58rpx;
	font-weight: 800;
	color: rgba(255,255,255,.34);
}

.title-layer {
	position: absolute;
	left: 54rpx;
	right: 54rpx;
	top: 118rpx;
	z-index: 4;
	display: flex;
	flex-direction: column;
	align-items: center;
	padding: 10rpx;
	box-sizing: border-box;
}

.eyebrow {
	font-size: 32rpx;
	letter-spacing: 13rpx;
	color: rgba(255,255,255,.76);
}

.main-title {
	margin-top: 26rpx;
	font-size: 52rpx;
	line-height: 1.18;
	font-weight: 900;
	text-align: center;
	color: #fff;
}

.discount {
	margin-top: 28rpx;
	height: 48rpx;
	line-height: 46rpx;
	padding: 0 42rpx;
	border-radius: 26rpx;
	border: 3rpx solid rgba(55, 81, 44, .74);
	font-size: 28rpx;
	font-weight: 700;
	color: #48633c;
	background: rgba(255,255,255,.18);
}

.badge-layer {
	position: absolute;
	left: 96rpx;
	top: 386rpx;
	z-index: 5;
	width: 122rpx;
	height: 122rpx;
	border-radius: 50%;
	background: linear-gradient(180deg, #fff8e9, #e8c69b);
	border: 4rpx solid rgba(157, 106, 57, .35);
	display: flex;
	align-items: center;
	justify-content: center;
	box-sizing: border-box;
}

.badge-layer text {
	font-size: 20rpx;
	line-height: 1.18;
	font-weight: 800;
	text-align: center;
	color: #8a6041;
	white-space: pre-line;
}

.product-layer {
	position: absolute;
	left: 222rpx;
	top: 476rpx;
	z-index: 5;
	width: 260rpx;
	height: 336rpx;
}

.perfume-bottle {
	position: absolute;
	left: 34rpx;
	top: 24rpx;
	width: 188rpx;
	height: 254rpx;
	border-radius: 72rpx 72rpx 34rpx 34rpx;
	background: linear-gradient(90deg, rgba(255,255,255,.82), rgba(214,151,86,.74) 28%, rgba(255,248,230,.82) 58%, rgba(119,67,42,.68));
	box-shadow: inset 0 0 0 7rpx rgba(255,255,255,.62), 0 18rpx 30rpx rgba(75, 46, 27, .16);
}

.perfume-bottle::before {
	content: '';
	position: absolute;
	left: 55rpx;
	top: -62rpx;
	width: 78rpx;
	height: 68rpx;
	border-radius: 14rpx;
	background: linear-gradient(90deg, #794b31, #d7a062 50%, #54341f);
	box-shadow: 0 -34rpx 0 -8rpx #7f5035;
}

.perfume-bottle::after {
	content: '';
	position: absolute;
	left: 40rpx;
	top: 46rpx;
	width: 104rpx;
	height: 156rpx;
	border-radius: 52rpx 52rpx 24rpx 24rpx;
	background: rgba(255,238,205,.42);
}

.flower {
	position: absolute;
	left: 96rpx;
	bottom: 220rpx;
	z-index: 4;
	width: 130rpx;
	height: 112rpx;
	border-radius: 50%;
	background: radial-gradient(circle at 50% 50%, #f3cf50 0 14rpx, #fff 15rpx 52rpx, transparent 54rpx);
	box-shadow: 34rpx -12rpx 0 -18rpx #fff, -28rpx 16rpx 0 -20rpx #fff;
}

.stone {
	position: absolute;
	left: -28rpx;
	right: -28rpx;
	bottom: 84rpx;
	z-index: 3;
	height: 150rpx;
	background: linear-gradient(180deg, #d7d0c1, #b1aa9c);
	border-radius: 50% 50% 12rpx 12rpx;
	transform: rotate(-1deg);
}

.plant-line {
	position: absolute;
	z-index: 3;
	width: 5rpx;
	border-radius: 4rpx;
	background: #749854;
}

.plant-line.a {
	right: 116rpx;
	top: 348rpx;
	height: 360rpx;
	transform: rotate(26deg);
}

.plant-line.b {
	right: 46rpx;
	top: 474rpx;
	height: 248rpx;
	transform: rotate(56deg);
}

.plant-line::before,
.plant-line::after {
	content: '';
	position: absolute;
	left: 0;
	width: 72rpx;
	height: 5rpx;
	border-radius: 5rpx;
	background: #749854;
	transform-origin: left center;
}

.plant-line::before {
	top: 62rpx;
	transform: rotate(-28deg);
}

.plant-line::after {
	top: 142rpx;
	transform: rotate(24deg);
}

.selected {
	outline: 4rpx solid rgba(73, 149, 230, .82);
	outline-offset: 8rpx;
}

.editor-actions {
	position: absolute;
	left: 0;
	right: 0;
	bottom: 162rpx;
	height: 90rpx;
	padding: 0 42rpx;
	background: #fff;
	border-top: 2rpx solid #eef0f3;
	display: flex;
	align-items: center;
	gap: 54rpx;
	box-sizing: border-box;
}

.undo-hit,
.redo-hit,
.layer-hit {
	width: 56rpx;
	height: 56rpx;
	display: flex;
	align-items: center;
	justify-content: center;
	color: #9aa0a8;
}

.undo-hit:not(.disabled),
.redo-hit:not(.disabled),
.layer-hit {
	color: #6b7078;
}

.undo-hit.disabled,
.redo-hit.disabled {
	opacity: .42;
}

.undo-icon,
.redo-icon {
	position: relative;
	width: 38rpx;
	height: 34rpx;
	border-top: 7rpx solid currentColor;
	border-left: 7rpx solid currentColor;
	border-radius: 18rpx 0 0 0;
	box-sizing: border-box;
}

.undo-icon::before,
.redo-icon::before {
	content: '';
	position: absolute;
	left: -13rpx;
	top: -14rpx;
	width: 18rpx;
	height: 18rpx;
	border-left: 7rpx solid currentColor;
	border-bottom: 7rpx solid currentColor;
	transform: rotate(45deg);
	box-sizing: border-box;
}

.redo-icon {
	transform: scaleX(-1);
}

.layer-hit {
	margin-left: auto;
	width: 68rpx;
	height: 68rpx;
	border-radius: 50%;
	border: 2rpx solid #eef0f3;
	background: #fff;
	box-shadow: 0 8rpx 18rpx rgba(32, 36, 43, 0.08);
}

.layer-icon {
	position: relative;
	width: 34rpx;
	height: 34rpx;
}

.layer-icon::before,
.layer-icon::after,
.layer-icon {
	border: 4rpx solid currentColor;
	border-radius: 8rpx;
	box-sizing: border-box;
}

.layer-icon::before,
.layer-icon::after {
	content: '';
	position: absolute;
	left: -4rpx;
	width: 34rpx;
	height: 34rpx;
	background: #fff;
}

.layer-icon::before { top: -12rpx; }
.layer-icon::after { top: 8rpx; }

.tool-strip {
	position: absolute;
	left: 0;
	right: 0;
	bottom: 0;
	height: calc(170rpx + env(safe-area-inset-bottom));
	background: #fff;
	border-top: 2rpx solid #eef0f3;
	box-sizing: border-box;
}

.tool-track {
	display: inline-flex;
	align-items: flex-start;
	gap: 32rpx;
	padding: 24rpx 30rpx calc(22rpx + env(safe-area-inset-bottom));
	box-sizing: border-box;
}

.tool-item {
	width: 78rpx;
	display: inline-flex;
	flex-direction: column;
	align-items: center;
	color: #20242b;
	padding-top: 4rpx;
	border-radius: 20rpx;
}

.tool-item.active {
	color: #665cff;
}

.tool-item.active .tool-icon {
	background: #f2f0ff;
}

.tool-icon {
	position: relative;
	width: 54rpx;
	height: 54rpx;
	margin-bottom: 9rpx;
	border-radius: 18rpx;
	transition: background .12s ease;
}

.tool-icon::before,
.tool-icon::after,
.tool-icon view,
.tool-icon view::before,
.tool-icon view::after {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.tool-item text {
	font-size: 24rpx;
	line-height: 1.2;
	white-space: nowrap;
}

.tool-template .tool-icon::before {
	left: 7rpx;
	top: 4rpx;
	width: 28rpx;
	height: 38rpx;
	border-radius: 9rpx;
	border: 5rpx solid currentColor;
	transform: rotate(-9deg);
}
.tool-template .tool-icon::after {
	right: 4rpx;
	top: 7rpx;
	width: 22rpx;
	height: 32rpx;
	border-radius: 8rpx;
	border: 4rpx solid currentColor;
	background: #fff;
}

.tool-size .tool-icon::before {
	left: 5rpx;
	top: 5rpx;
	width: 38rpx;
	height: 38rpx;
	border: 5rpx solid currentColor;
	border-radius: 8rpx;
}
.tool-size .tool-icon::after {
	left: 0;
	top: 0;
	width: 13rpx;
	height: 13rpx;
	border-radius: 50%;
	background: currentColor;
	box-shadow: 36rpx 0 0 currentColor, 0 36rpx 0 currentColor, 36rpx 36rpx 0 currentColor;
}

.tool-collage .tool-icon::before {
	left: 6rpx;
	top: 6rpx;
	width: 36rpx;
	height: 36rpx;
	border: 5rpx solid currentColor;
	border-radius: 8rpx;
}
.tool-collage .tool-icon::after {
	left: 24rpx;
	top: 6rpx;
	width: 5rpx;
	height: 36rpx;
	background: currentColor;
	box-shadow: -18rpx 17rpx 0 -1rpx currentColor;
}

.tool-image .tool-icon::before {
	left: 4rpx;
	top: 8rpx;
	width: 36rpx;
	height: 30rpx;
	border: 5rpx solid currentColor;
	border-radius: 8rpx;
}
.tool-image .tool-icon::after {
	right: 0;
	top: 0;
	width: 20rpx;
	height: 20rpx;
	border-radius: 50%;
	border: 4rpx solid currentColor;
	background: #fff;
}
.tool-image .tool-icon view::before {
	left: 14rpx;
	top: 22rpx;
	width: 20rpx;
	height: 14rpx;
	border-radius: 14rpx 14rpx 0 0;
	background: currentColor;
}

.tool-text .tool-icon::before {
	left: 4rpx;
	top: 5rpx;
	width: 30rpx;
	height: 39rpx;
	border-top: 6rpx solid currentColor;
}
.tool-text .tool-icon::after {
	left: 15rpx;
	top: 5rpx;
	width: 6rpx;
	height: 39rpx;
	background: currentColor;
}
.tool-text .tool-icon view::before {
	right: 4rpx;
	bottom: 4rpx;
	width: 23rpx;
	height: 6rpx;
	background: currentColor;
}
.tool-text .tool-icon view::after {
	right: 13rpx;
	bottom: -5rpx;
	width: 6rpx;
	height: 22rpx;
	background: currentColor;
}

.tool-sticker .tool-icon::before {
	left: 5rpx;
	top: 4rpx;
	width: 36rpx;
	height: 36rpx;
	border-radius: 50%;
	border: 5rpx solid currentColor;
}
.tool-sticker .tool-icon::after {
	right: 4rpx;
	bottom: 5rpx;
	width: 20rpx;
	height: 20rpx;
	border-left: 5rpx solid currentColor;
	border-bottom: 5rpx solid currentColor;
	border-radius: 0 0 0 16rpx;
}

.tool-background .tool-icon::before {
	left: 7rpx;
	top: 5rpx;
	width: 34rpx;
	height: 38rpx;
	border-radius: 7rpx;
	border: 5rpx solid currentColor;
}
.tool-background .tool-icon::after {
	left: 14rpx;
	top: 12rpx;
	width: 20rpx;
	height: 24rpx;
	background: currentColor;
}




.export-mask {
	position: fixed;
	left: 0;
	right: 0;
	top: 0;
	bottom: 0;
	z-index: 25;
	background: rgba(0, 0, 0, 0.28);
	display: flex;
	align-items: flex-end;
	touch-action: none;
}

.export-sheet {
	width: 750rpx;
	padding: 0 28rpx calc(28rpx + env(safe-area-inset-bottom));
	border-radius: 30rpx 30rpx 0 0;
	background: #fff;
	box-sizing: border-box;
}

.export-head {
	height: 104rpx;
	display: flex;
	align-items: center;
	justify-content: space-between;
}

.export-head text {
	font-size: 34rpx;
	font-weight: 900;
	color: #20242b;
}

.export-close {
	width: 58rpx;
	height: 58rpx;
	border-radius: 50%;
	background: #f4f5f8;
	display: flex;
	align-items: center;
	justify-content: center;
	color: #20242b;
}

.export-list {
	display: flex;
	flex-direction: column;
	gap: 16rpx;
}

.export-row {
	height: 112rpx;
	border-radius: 20rpx;
	background: #fbfcff;
	border: 2rpx solid #edf0f4;
	display: flex;
	align-items: center;
	padding: 0 18rpx;
	box-sizing: border-box;
}

.export-icon {
	position: relative;
	width: 70rpx;
	height: 70rpx;
	border-radius: 18rpx;
	background: #f0efff;
	flex-shrink: 0;
}

.export-icon::before,
.export-icon::after,
.export-icon view::before,
.export-icon view::after {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.export-album .export-icon::before {
	left: 17rpx;
	top: 19rpx;
	width: 36rpx;
	height: 30rpx;
	border-radius: 8rpx;
	border: 5rpx solid #665cff;
}

.export-album .export-icon::after {
	left: 28rpx;
	top: 30rpx;
	width: 15rpx;
	height: 15rpx;
	border-radius: 50%;
	background: #665cff;
}

.export-space .export-icon::before {
	left: 17rpx;
	top: 18rpx;
	width: 36rpx;
	height: 36rpx;
	border-radius: 10rpx;
	border: 5rpx solid #665cff;
}

.export-space .export-icon::after {
	left: 28rpx;
	top: 12rpx;
	width: 15rpx;
	height: 15rpx;
	border-radius: 50%;
	background: #20242b;
}

.export-copy .export-icon::before {
	left: 18rpx;
	top: 23rpx;
	width: 34rpx;
	height: 6rpx;
	border-radius: 6rpx;
	background: #665cff;
	transform: rotate(-28deg);
}

.export-copy .export-icon::after {
	right: 18rpx;
	top: 18rpx;
	width: 16rpx;
	height: 16rpx;
	border-radius: 50%;
	border: 5rpx solid #665cff;
	box-shadow: -24rpx 20rpx 0 -5rpx #665cff;
}

.export-copy {
	min-width: 0;
	margin-left: 18rpx;
	flex: 1;
	display: flex;
	flex-direction: column;
}

.export-title {
	font-size: 30rpx;
	line-height: 38rpx;
	font-weight: 800;
	color: #20242b;
}

.export-desc {
	margin-top: 6rpx;
	font-size: 24rpx;
	line-height: 32rpx;
	color: #9096a3;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.export-arrow {
	width: 18rpx;
	height: 18rpx;
	border-top: 4rpx solid #b8bdc8;
	border-right: 4rpx solid #b8bdc8;
	transform: rotate(45deg);
	box-sizing: border-box;
	flex-shrink: 0;
}

.tool-sheet-mask {
	position: fixed;
	left: 0;
	right: 0;
	top: 0;
	bottom: 0;
	z-index: 23;
	background: rgba(0, 0, 0, 0.24);
	display: flex;
	align-items: flex-end;
	touch-action: none;
}

.tool-sheet {
	width: 750rpx;
	padding: 0 28rpx calc(28rpx + env(safe-area-inset-bottom));
	border-radius: 30rpx 30rpx 0 0;
	background: #fff;
	box-sizing: border-box;
}

.tool-sheet-head {
	height: 104rpx;
	display: flex;
	align-items: center;
	justify-content: space-between;
}

.tool-sheet-head text {
	font-size: 34rpx;
	font-weight: 900;
	color: #20242b;
}

.tool-sheet-close {
	width: 58rpx;
	height: 58rpx;
	border-radius: 50%;
	background: #f4f5f8;
	display: flex;
	align-items: center;
	justify-content: center;
	color: #20242b;
}

.tool-option-list {
	display: flex;
	flex-direction: column;
	gap: 16rpx;
}

.tool-option-row {
	height: 112rpx;
	border-radius: 20rpx;
	border: 2rpx solid #edf0f4;
	background: #fbfcff;
	display: flex;
	align-items: center;
	padding: 0 18rpx;
	box-sizing: border-box;
}

.tool-option-row.active {
	border-color: #665cff;
	background: #f6f5ff;
}

.tool-option-icon {
	position: relative;
	width: 70rpx;
	height: 70rpx;
	border-radius: 18rpx;
	background: linear-gradient(135deg, #f4f5ff, #e6e8ff);
	flex-shrink: 0;
}

.tool-option-icon::before,
.tool-option-icon::after {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.tool-option-icon::before {
	left: 18rpx;
	top: 18rpx;
	width: 34rpx;
	height: 34rpx;
	border-radius: 10rpx;
	border: 5rpx solid #665cff;
}

.tool-option-icon::after {
	right: 13rpx;
	bottom: 13rpx;
	width: 18rpx;
	height: 18rpx;
	border-radius: 6rpx;
	background: #20242b;
}

.tool-option-copy {
	min-width: 0;
	margin-left: 18rpx;
	flex: 1;
	display: flex;
	flex-direction: column;
}

.tool-option-title {
	font-size: 30rpx;
	line-height: 38rpx;
	font-weight: 800;
	color: #20242b;
}

.tool-option-desc {
	margin-top: 6rpx;
	font-size: 24rpx;
	line-height: 32rpx;
	color: #9096a3;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.tool-option-check {
	position: relative;
	width: 34rpx;
	height: 34rpx;
	border-radius: 50%;
	border: 3rpx solid #d4d8e1;
	box-sizing: border-box;
	flex-shrink: 0;
}

.tool-option-row.active .tool-option-check {
	border-color: #665cff;
	background: #665cff;
}

.tool-option-row.active .tool-option-check::before {
	content: '';
	position: absolute;
	left: 8rpx;
	top: 6rpx;
	width: 13rpx;
	height: 8rpx;
	border-left: 4rpx solid #fff;
	border-bottom: 4rpx solid #fff;
	transform: rotate(-45deg);
	box-sizing: border-box;
}

.layer-mask {
	position: fixed;
	left: 0;
	right: 0;
	top: 0;
	bottom: 0;
	z-index: 24;
	background: rgba(0, 0, 0, 0.28);
	display: flex;
	align-items: flex-end;
	touch-action: none;
}

.layer-panel {
	width: 750rpx;
	padding: 0 28rpx calc(28rpx + env(safe-area-inset-bottom));
	border-radius: 30rpx 30rpx 0 0;
	background: #fff;
	box-sizing: border-box;
}

.layer-panel-head {
	height: 104rpx;
	display: flex;
	align-items: center;
	justify-content: space-between;
}

.layer-panel-head text {
	font-size: 34rpx;
	font-weight: 900;
	color: #20242b;
}

.layer-close {
	width: 58rpx;
	height: 58rpx;
	border-radius: 50%;
	background: #f4f5f8;
	display: flex;
	align-items: center;
	justify-content: center;
	color: #20242b;
}

.layer-list {
	display: flex;
	flex-direction: column;
	gap: 16rpx;
}

.layer-row {
	height: 112rpx;
	border-radius: 20rpx;
	border: 2rpx solid #edf0f4;
	background: #fbfcff;
	display: flex;
	align-items: center;
	padding: 0 18rpx;
	box-sizing: border-box;
}

.layer-row.active {
	border-color: #665cff;
	background: #f6f5ff;
}

.layer-thumb {
	position: relative;
	width: 70rpx;
	height: 70rpx;
	border-radius: 16rpx;
	background: #eef0f5;
	flex-shrink: 0;
	overflow: hidden;
}

.layer-thumb::before,
.layer-thumb::after {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.layer-title::before {
	left: 14rpx;
	top: 18rpx;
	width: 42rpx;
	height: 8rpx;
	border-radius: 6rpx;
	background: #665cff;
	box-shadow: 0 17rpx 0 #20242b, 0 34rpx 0 #a7abc0;
}

.layer-product::before {
	left: 22rpx;
	top: 18rpx;
	width: 26rpx;
	height: 42rpx;
	border-radius: 14rpx 14rpx 8rpx 8rpx;
	background: linear-gradient(90deg, #f7e1c0, #b77543);
}

.layer-product::after {
	left: 27rpx;
	top: 8rpx;
	width: 16rpx;
	height: 16rpx;
	border-radius: 4rpx;
	background: #6b3f25;
}

.layer-badge::before {
	left: 16rpx;
	top: 16rpx;
	width: 38rpx;
	height: 38rpx;
	border-radius: 50%;
	border: 5rpx solid #c99b68;
	background: #fff3dd;
}

.layer-badge::after {
	left: 28rpx;
	top: 29rpx;
	width: 14rpx;
	height: 14rpx;
	border-radius: 50%;
	background: #c99b68;
}

.layer-copy {
	min-width: 0;
	margin-left: 18rpx;
	display: flex;
	flex: 1;
	flex-direction: column;
}

.layer-name {
	font-size: 30rpx;
	line-height: 38rpx;
	font-weight: 800;
	color: #20242b;
}

.layer-desc {
	margin-top: 6rpx;
	font-size: 24rpx;
	line-height: 32rpx;
	color: #9096a3;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.layer-check {
	position: relative;
	width: 34rpx;
	height: 34rpx;
	border-radius: 50%;
	border: 3rpx solid #d4d8e1;
	box-sizing: border-box;
	flex-shrink: 0;
}

.layer-row.active .layer-check {
	border-color: #665cff;
	background: #665cff;
}

.layer-row.active .layer-check::before {
	content: '';
	position: absolute;
	left: 8rpx;
	top: 6rpx;
	width: 13rpx;
	height: 8rpx;
	border-left: 4rpx solid #fff;
	border-bottom: 4rpx solid #fff;
	transform: rotate(-45deg);
	box-sizing: border-box;
}

.editor-toast {
	position: fixed;
	left: 50%;
	bottom: calc(252rpx + env(safe-area-inset-bottom));
	z-index: 30;
	min-width: 220rpx;
	max-width: 560rpx;
	padding: 18rpx 24rpx;
	border-radius: 16rpx;
	background: rgba(32,36,43,.82);
	transform: translateX(-50%);
	text-align: center;
}

.editor-toast text {
	font-size: 26rpx;
	font-weight: 700;
	color: #fff;
}
</style>
