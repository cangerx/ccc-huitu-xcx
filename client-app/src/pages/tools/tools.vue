<script setup lang="ts">
import { computed, ref } from 'vue';
import { getStatusBarStyle } from '@/utils/system';
import { onShow } from '@dcloudio/uni-app';
import { apiGetTools, type AppTool, type ToolCategory } from '@/api/content';
const pageStyle = getStatusBarStyle();

type PreviewKind =
	| 'product'
	| 'cutout'
	| 'quality'
	| 'canvas'
	| 'portrait'
	| 'commerce'
	| 'video'
	| 'detail'
	| 'replicate'
	| 'textedit'
	| 'collage'
	| 'ppt'
	| 'article'
	| 'expand'
	| 'resize'
	| 'dedupe'
	| 'copywriting'
	| 'watermark'
	| 'repaint'
	| 'logo'
	| 'model'
	| 'recolor'
	| 'mosaic'
	| 'marker'
	| 'magnifier'
	| 'qrcode'
	| 'generic';

type ToolItem = Partial<AppTool> & {
	label: string;
	icon: string;
	bg: string;
	preview: string;
	art: PreviewKind;
	url?: string;
};

const fallbackTools: ToolItem[] = [
	{ key: 'ai_erase', label: 'AI消除', categoryCode: 'ecommerce', icon: 'product', bg: '#FCE2EA', preview: '#D34571', art: 'product', type: 'image_gen' },
	{ key: 'cutout', label: '智能抠图', categoryCode: 'video', icon: 'cutout', bg: '#FCE9E0', preview: '#D9D1C9', art: 'cutout', type: 'image_gen' },
	{ key: 'quality', label: '画质修复', categoryCode: 'ecommerce', icon: 'hd', bg: '#F1F7DB', preview: '#5E8F66', art: 'quality', url: '/pages/quality/quality' },
	{ key: 'canvas', label: '空白画布', categoryCode: 'ecommerce', icon: 'canvas', bg: '#E2F4DE', preview: '#77B05A', art: 'canvas', type: 'image_gen' },
	{ key: 'image_edit', label: '图片编辑', categoryCode: 'social', icon: 'image', bg: '#DFF1FF', preview: '#8BBFE8', art: 'portrait', type: 'image_gen' },
	{ key: 'commerce_set', label: '电商套图', categoryCode: 'ecommerce', icon: 'commerce', bg: '#FCE8DF', preview: '#F39B68', art: 'commerce', type: 'image_gen', url: '/pages/tool-intro/commerce-set' },
	{ key: 'viral_video', label: '爆款视频', categoryCode: 'video', icon: 'video', bg: '#E8F8D8', preview: '#A5D9C6', art: 'video', type: 'video_gen' },
	{ key: 'detail_a_plus', label: '详情页A+', categoryCode: 'ecommerce', icon: 'detail', bg: '#F3F8DA', preview: '#31593A', art: 'detail', type: 'text_gen', url: '/pages/tool-intro/aplus' },
	{ key: 'replicate', label: '爆款图复制', categoryCode: 'ecommerce', icon: 'image', bg: '#F8DDF3', preview: '#C2A4D9', art: 'replicate', url: '/pages/tool-intro/replicate' },
	{ key: 'text_edit', label: '无痕改字', categoryCode: 'social', icon: 'text', bg: '#F9F3D8', preview: '#E1D08B', art: 'textedit', type: 'image_gen' },
	{ key: 'collage', label: '拼图', categoryCode: 'social', icon: 'collage', bg: '#F8EEDC', preview: '#E8A055', art: 'collage', type: 'image_gen' },
	{ key: 'live_ppt', label: 'LivePPT', categoryCode: 'vip', icon: 'commerce', bg: '#FCE6DD', preview: '#E68D63', art: 'ppt', type: 'text_gen' },
	{ key: 'ai_article', label: 'AI图文', categoryCode: 'social', icon: 'article', bg: '#FBF9D8', preview: '#DDE9B5', art: 'article', type: 'text_gen' },
	{ key: 'ai_expand', label: 'AI扩图', categoryCode: 'ecommerce', icon: 'expand', bg: '#DFF7FF', preview: '#97DDEB', art: 'expand', type: 'image_gen' },
	{ key: 'product_image', label: 'AI商品图', categoryCode: 'ecommerce', icon: 'image', bg: '#E8F8DA', preview: '#9CC482', art: 'generic', type: 'image_gen' },
	{ key: 'resize', label: '无损改尺寸', categoryCode: 'social', icon: 'resize', bg: '#FCE1E1', preview: '#ECA0A8', art: 'resize', type: 'image_gen' },
	{ key: 'dedupe', label: '图文去重', categoryCode: 'social', icon: 'image', bg: '#F8DCE7', preview: '#D08BA2', art: 'dedupe', type: 'image_gen' },
	{ key: 'ai_collage', label: 'AI拼图', categoryCode: 'social', icon: 'collage', bg: '#DFF9FC', preview: '#8BD1E2', art: 'collage', type: 'image_gen' },
	{ key: 'copywriting', label: 'AI文案', categoryCode: 'social', icon: 'detail', bg: '#FCE0EA', preview: '#E6A2B9', art: 'copywriting', type: 'text_gen' },
	{ key: 'watermark', label: '加水印', categoryCode: 'social', icon: 'model', bg: '#FCE1E2', preview: '#D49BA1', art: 'watermark', type: 'image_gen' },
	{ key: 'portrait_bg', label: '人像背景', categoryCode: 'social', icon: 'magnifier', bg: '#E9E0FF', preview: '#8AB7D8', art: 'cutout', type: 'image_gen' },
	{ key: 'repaint', label: '局部重绘', categoryCode: 'ecommerce', icon: 'cutout', bg: '#EBF8D8', preview: '#87B070', art: 'repaint', type: 'image_gen' },
	{ key: 'ai_generate', label: 'AI生图', categoryCode: 'ecommerce', icon: 'image', bg: '#EEF6D8', preview: '#98B87D', art: 'generic', url: '/pages/tool-intro/aigenerate' },
	{ key: 'ai_logo', label: 'AI Logo', categoryCode: 'vip', icon: 'logo', bg: '#DFF2FF', preview: '#A9D7F2', art: 'logo', type: 'image_gen' },
	{ key: 'outfit', label: 'AI模特', categoryCode: 'ecommerce', icon: 'model', bg: '#E5F3FF', preview: '#9FC1E7', art: 'model', url: '/pages/tool-intro/outfit' },
	{ key: 'recolor', label: '一键换色', categoryCode: 'ecommerce', icon: 'resize', bg: '#FCE5D8', preview: '#F0A077', art: 'recolor', type: 'image_gen' },
	{ key: 'mosaic', label: '马赛克', categoryCode: 'social', icon: 'mosaic', bg: '#DFF9FF', preview: '#7BC7E0', art: 'mosaic', type: 'image_gen' },
	{ key: 'marker', label: '标记笔', categoryCode: 'social', icon: 'marker', bg: '#FCE1E6', preview: '#E6A1B0', art: 'marker', type: 'image_gen' },
	{ key: 'magnifier', label: '放大镜', categoryCode: 'social', icon: 'magnifier', bg: '#F8F0DD', preview: '#DEC28A', art: 'magnifier', type: 'image_gen' },
	{ key: 'qrcode', label: '二维码', categoryCode: 'social', icon: 'mosaic', bg: '#F8D9FF', preview: '#E59CF0', art: 'qrcode', type: 'image_gen' },
];
const tools = ref<ToolItem[]>(fallbackTools);
const defaultCategories = [
	{ code: 'vip', name: 'VIP' } as ToolCategory,
	{ code: 'video', name: '爆款视频' } as ToolCategory,
	{ code: 'ecommerce', name: '电商' } as ToolCategory,
	{ code: 'social', name: '社交媒体' } as ToolCategory,
];
const categories = ref<ToolCategory[]>(defaultCategories);
const activeCategory = ref('');
const keyword = ref('');
const searchOpen = ref(false);

const displayTools = computed(() => {
	const kw = keyword.value.trim().toLowerCase();
	const matchKeyword = (tool: ToolItem) => {
		if (!kw) return true;
		return [tool.label, tool.description, tool.key].some(value => String(value || '').toLowerCase().includes(kw));
	};
	const keywordMatched = tools.value.filter(matchKeyword);
	if (!activeCategory.value) return keywordMatched;
	const categoryMatched = keywordMatched.filter(tool => tool.categoryCode === activeCategory.value);
	return categoryMatched.length ? categoryMatched : keywordMatched;
});

onShow(() => {
	loadTools();
});

function openSearch() {
	searchOpen.value = true;
}

function closeSearch() {
	keyword.value = '';
	searchOpen.value = false;
}

const assetFirstToolCodes = new Set([
	'ai_erase',
	'cutout',
	'image_edit',
	'text_edit',
	'collage',
	'ai_collage',
	'ai_expand',
	'resize',
	'dedupe',
	'watermark',
	'portrait_bg',
	'repaint',
	'product_image',
	'recolor',
	'mosaic',
	'marker',
	'magnifier',
]);

type ChosenImage = { path: string; name: string; size: number };

function openTool(tool: ToolItem) {
	if (tool.label === '空白画布') {
		uni.navigateTo({ url: '/pages/canvas/canvas' });
		return;
	}
	if (tool.url) {
		uni.navigateTo({ url: tool.url });
		return;
	}
	if (shouldChooseReference(tool)) {
		chooseToolReferences(tool);
		return;
	}
	goToolGenerate(tool);
}

function stableToolKey(label: string) {
	return label.trim().toLowerCase().replace(/\s+/g, '-');
}

function shouldChooseReference(tool: ToolItem) {
	const code = tool.key || stableToolKey(tool.label);
	return assetFirstToolCodes.has(code);
}

function toolPickCount(tool: ToolItem) {
	const code = tool.key || '';
	return ['collage', 'ai_collage'].includes(code) ? 9 : 1;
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

function chooseToolReferences(tool: ToolItem) {
	uni.chooseImage({
		count: toolPickCount(tool),
		sizeType: ['compressed'],
		sourceType: ['album', 'camera'],
		success: (res) => {
			const images = resolveChosenImages(res, `${tool.key || stableToolKey(tool.label)}.jpg`);
			if (!images.length) {
				uni.showToast({ title: '图片读取失败，请重试', icon: 'none' });
				return;
			}
			goToolGenerate(tool, images);
		},
	});
}

function buildAssetQuery(images: ChosenImage[]) {
	if (!images.length) return '';
	const assetPaths = images.map(item => encodeURIComponent(item.path)).join('|');
	const assetNames = images.map(item => encodeURIComponent(item.name)).join('|');
	const assetMimes = images.map(() => 'image/jpeg').join('|');
	const assetSizes = images.map(item => String(item.size || 0)).join('|');
	return `&assetPaths=${assetPaths}&assetNames=${assetNames}&assetMimes=${assetMimes}&assetSizes=${assetSizes}`;
}

function toolPrompt(tool: ToolItem, images: ChosenImage[] = []) {
	if (images.length > 1) {
		return `${tool.label}：基于已选择的${images.length}张素材完成${tool.label}任务，统一构图、色调和商业设计质感`;
	}
	if (images.length === 1) {
		return `${tool.label}：基于上传图片完成${tool.label}任务，保持主体清晰，输出适合商业设计使用的高质量结果`;
	}
	return `${tool.label}：请根据创作需求完成${tool.label}任务，画面清晰、主体突出、适合商业设计使用`;
}

function goToolGenerate(tool: ToolItem, images: ChosenImage[] = []) {
	const type = tool.type || 'image_gen';
	const code = tool.key || stableToolKey(tool.label);
	const prompt = toolPrompt(tool, images);
	uni.navigateTo({
		url: `/pages/generate/generate?type=${type}&toolCode=${encodeURIComponent(code)}${buildAssetQuery(images)}&prompt=${encodeURIComponent(prompt)}`,
	});
}

async function loadTools() {
	try {
		const catalog = await apiGetTools();
		categories.value = mergeCategories(catalog.categories);
		tools.value = mergeTools(catalog.records);
	} catch (e) {
		categories.value = defaultCategories;
		tools.value = fallbackTools;
	}
	if (activeCategory.value && !categories.value.some((item) => item.code === activeCategory.value)) {
		activeCategory.value = '';
	}
}

function mergeCategories(records?: ToolCategory[]) {
	const prototypeCodes = new Set(defaultCategories.map((item) => item.code));
	const extras = (records || [])
		.filter((item) => item?.code && !prototypeCodes.has(item.code))
		.sort((a, b) => (a.sort || 0) - (b.sort || 0));
	return [...defaultCategories, ...extras];
}

function mergeTools(records?: AppTool[]) {
	const map = new Map<string, ToolItem>();
	fallbackTools.forEach((item) => map.set(item.key || item.label, item));
	records?.forEach((item) => {
		if (!item?.label) return;
		const mapKey = item.key || item.label;
		const fallback = map.get(mapKey);
		map.set(mapKey, {
			...(fallback || {}),
			...item,
			label: fallback?.label || item.label,
			bg: fallback?.bg || item.bg || '#F4F5F7',
			preview: fallback?.preview || item.preview || '#D8DEE8',
			art: (fallback?.art || item.art || 'generic') as PreviewKind,
			icon: fallback?.icon || item.icon || 'image',
			type: item.type || fallback?.type || 'image_gen',
			url: fallback?.url || item.url,
		});
	});
	return Array.from(map.values());
}
</script>

<template>
	<scroll-view class="tools" :style="pageStyle" scroll-y enhanced :show-scrollbar="false" :scroll-anchoring="true">
		<view class="tools-canvas">
			<view class="tools-header">
				<text class="page-title">全部工具</text>
				<view class="tool-search" @click="openSearch">
					<view class="search-icon"></view>
				</view>
			</view>

			<view v-if="searchOpen" class="search-panel">
				<view class="search-box">
					<view class="panel-search-icon"></view>
					<input v-model="keyword" class="panel-search-input" focus placeholder="搜索工具" placeholder-class="search-ph" confirm-type="search" @confirm="searchOpen = false" />
					<view class="search-clear" @click="closeSearch"><xcx-close-icon class="close-icon" /></view>
				</view>
			</view>

			<view class="tool-grid" :class="{ 'search-open': searchOpen }">
				<view
					v-for="tool in displayTools"
					:key="tool.key || tool.label"
					class="tool-card"
					:style="{ backgroundColor: tool.bg }"
					@click="openTool(tool)"
				>
					<view class="tool-preview" :class="`preview-${tool.art}`" :style="{ backgroundColor: tool.preview }">
						<view class="shape shape-a"></view>
						<view class="shape shape-b"></view>
						<view class="shape shape-c"></view>
						<view class="shape shape-d"></view>
					</view>
					<view class="title-mask" :style="{ backgroundColor: tool.bg }"></view>
					<view class="tool-head">
						<view class="tool-icon" :class="[`tool-icon-${tool.art}`, { 'tool-icon-hd': tool.icon === 'hd' }]">
							<text v-if="tool.icon === 'hd'">HD</text>
						</view>
						<text class="tool-title">{{ tool.label }}</text>
					</view>
				</view>
			</view>

			<view v-if="searchOpen && !displayTools.length" class="tool-empty">
				<view class="empty-illu">
					<view class="empty-lens"></view>
					<view class="empty-card one"></view>
					<view class="empty-card two"></view>
				</view>
				<text class="empty-title">没有找到相关工具</text>
				<text class="empty-sub">换个关键词试试，例如“抠图”“视频”“海报”</text>
				<button class="empty-reset" @click="closeSearch">查看全部工具</button>
			</view>

			<view class="tab-space"></view>
		</view>
	</scroll-view>

	<xcx-tabbar active="tools" />
</template>

<style lang="scss" scoped>
.tools {
	width: 100%;
	height: 100vh;
	background: #fff;
	-webkit-overflow-scrolling: touch;
}

.tools-canvas {
	position: relative;
	width: 750rpx;
	min-height: 4740rpx;
	background: #fff;
	overflow: hidden;
	padding-top: calc(var(--status-bar-height) + 18rpx);
	box-sizing: border-box;
}

.tools-header {
	position: absolute;
	left: 0;
	right: 0;
	top: calc(var(--status-bar-height) + 18rpx);
	height: 56rpx;
	display: flex;
	align-items: center;
	justify-content: flex-start;
	padding: 0 32rpx;
	box-sizing: border-box;
	z-index: 4;
}

.page-title {
	font-size: 31rpx;
	font-weight: 800;
	line-height: 1;
	color: #20242b;
	white-space: nowrap;
}

.tool-search {
	position: absolute;
	right: 32rpx;
	top: -4rpx;
	width: 64rpx;
	height: 64rpx;
	border-radius: 50%;
	background: #fff;
	display: flex;
	align-items: center;
	justify-content: center;
	box-sizing: border-box;
}

.search-icon {
	position: relative;
	width: 32rpx;
	height: 32rpx;
	border: 4rpx solid #20242b;
	border-radius: 50%;
	box-sizing: border-box;
}

.search-icon::after {
	content: '';
	position: absolute;
	right: -10rpx;
	bottom: -8rpx;
	width: 16rpx;
	height: 4rpx;
	border-radius: 4rpx;
	background: #20242b;
	transform: rotate(45deg);
	transform-origin: left center;
}

.search-ph {
	color: #a4a8b0;
}

.search-panel {
	position: absolute;
	left: 28rpx;
	right: 28rpx;
	top: calc(var(--status-bar-height) + 86rpx);
	height: 82rpx;
	z-index: 5;
}

.search-box {
	height: 76rpx;
	border-radius: 38rpx;
	background: #f8f9fc;
	border: 2rpx solid #e9ebef;
	display: flex;
	align-items: center;
	padding: 0 20rpx 0 26rpx;
	box-sizing: border-box;
}

.panel-search-icon {
	position: relative;
	width: 30rpx;
	height: 30rpx;
	border: 4rpx solid #8d8f96;
	border-radius: 50%;
	box-sizing: border-box;
	flex-shrink: 0;
}

.panel-search-icon::after {
	content: '';
	position: absolute;
	right: -10rpx;
	bottom: -8rpx;
	width: 16rpx;
	height: 4rpx;
	border-radius: 4rpx;
	background: #8d8f96;
	transform: rotate(45deg);
	transform-origin: left center;
}

.panel-search-input {
	flex: 1;
	margin-left: 14rpx;
	height: 76rpx;
	font-size: 28rpx;
	color: #20242b;
}

.search-clear {
	width: 48rpx;
	height: 48rpx;
	border-radius: 50%;
	background: #eff1f5;
	display: flex;
	align-items: center;
	justify-content: center;
	color: #8b8d94;
}

.tool-grid {
	position: absolute;
	left: 32rpx;
	top: calc(var(--status-bar-height) + 96rpx);
	width: 686rpx;
	display: grid;
	grid-template-columns: 329rpx 329rpx;
	column-gap: 28rpx;
	row-gap: 28rpx;
	transition: top 0.16s ease;
}

.tool-grid.search-open {
	top: calc(var(--status-bar-height) + 188rpx);
}

.tool-empty {
	position: absolute;
	left: 32rpx;
	right: 32rpx;
	top: calc(var(--status-bar-height) + 260rpx);
	min-height: 520rpx;
	border-radius: 28rpx;
	background: #f8f9fc;
	border: 2rpx solid #eef0f4;
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	box-sizing: border-box;
}

.empty-illu {
	position: relative;
	width: 188rpx;
	height: 150rpx;
}

.empty-lens {
	position: absolute;
	left: 58rpx;
	top: 24rpx;
	width: 70rpx;
	height: 70rpx;
	border-radius: 50%;
	border: 8rpx solid #c9ced8;
	box-sizing: border-box;
}

.empty-lens::after {
	content: '';
	position: absolute;
	right: -34rpx;
	bottom: -20rpx;
	width: 48rpx;
	height: 9rpx;
	border-radius: 8rpx;
	background: #c9ced8;
	transform: rotate(42deg);
	transform-origin: left center;
}

.empty-card {
	position: absolute;
	width: 54rpx;
	height: 64rpx;
	border-radius: 14rpx;
	background: #fff;
	border: 2rpx solid #e6e9ef;
	box-shadow: 0 10rpx 24rpx rgba(32, 36, 43, 0.05);
}

.empty-card.one {
	left: 12rpx;
	top: 72rpx;
	transform: rotate(-14deg);
}

.empty-card.two {
	right: 14rpx;
	top: 54rpx;
	transform: rotate(12deg);
}

.empty-title {
	margin-top: 18rpx;
	font-size: 30rpx;
	font-weight: 900;
	color: #20242b;
}

.empty-sub {
	margin-top: 14rpx;
	font-size: 24rpx;
	color: #8b9099;
}

.empty-reset {
	margin-top: 32rpx;
	width: 240rpx;
	height: 76rpx;
	line-height: 76rpx;
	border-radius: 38rpx;
	background: #20242b;
	color: #fff;
	font-size: 26rpx;
	font-weight: 800;
}

.empty-reset::after {
	border: 0;
}

.tool-card {
	position: relative;
	width: 329rpx;
	height: 266rpx;
	border-radius: 18rpx;
	overflow: hidden;
	box-shadow: 0 4rpx 12rpx rgba(27, 31, 40, 0.035);
}

.tool-preview {
	position: absolute;
	left: 27rpx;
	top: 80rpx;
	width: 275rpx;
	height: 146rpx;
	border-radius: 13rpx;
	overflow: hidden;
	z-index: 1;
}

.title-mask {
	position: absolute;
	left: 0;
	top: 0;
	width: 329rpx;
	height: 72rpx;
	border-radius: 18rpx 18rpx 0 0;
	z-index: 2;
}

.tool-head {
	position: absolute;
	left: 20rpx;
	top: 19rpx;
	height: 36rpx;
	display: flex;
	align-items: center;
	z-index: 3;
}

.tool-icon {
	position: relative;
	width: 36rpx;
	height: 36rpx;
	color: #20242b;
	flex-shrink: 0;
}

.tool-icon::before,
.tool-icon::after {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.tool-icon-hd {
	display: flex;
	align-items: center;
	justify-content: center;
	width: 38rpx;
	height: 29rpx;
	border: 3rpx solid #20242b;
	border-radius: 6rpx;
	box-sizing: border-box;
}

.tool-icon-hd::before,
.tool-icon-hd::after {
	display: none;
}

.tool-icon-hd text {
	font-size: 17rpx;
	font-weight: 900;
	line-height: 1;
}

.tool-icon-product::before,
.tool-icon-watermark::before,
.tool-icon-model::before {
	left: 8rpx;
	top: 7rpx;
	width: 18rpx;
	height: 22rpx;
	border: 4rpx solid currentColor;
	border-radius: 6rpx;
	transform: rotate(-12deg);
}

.tool-icon-product::after,
.tool-icon-watermark::after,
.tool-icon-model::after {
	right: 2rpx;
	top: 3rpx;
	width: 11rpx;
	height: 11rpx;
	border-radius: 50%;
	border: 3rpx solid currentColor;
}

.tool-icon-cutout::before,
.tool-icon-repaint::before,
.tool-icon-magnifier::before {
	left: 4rpx;
	top: 4rpx;
	width: 28rpx;
	height: 28rpx;
	border-radius: 50%;
	border: 4rpx dashed currentColor;
}

.tool-icon-cutout::after,
.tool-icon-repaint::after,
.tool-icon-magnifier::after {
	right: 0;
	bottom: 1rpx;
	width: 11rpx;
	height: 4rpx;
	border-radius: 4rpx;
	background: currentColor;
	transform: rotate(45deg);
}

.tool-icon-canvas::before,
.tool-icon-portrait::before,
.tool-icon-generic::before,
.tool-icon-logo::before {
	left: 5rpx;
	top: 6rpx;
	width: 26rpx;
	height: 24rpx;
	border: 4rpx solid currentColor;
	border-radius: 6rpx;
}

.tool-icon-canvas::after,
.tool-icon-portrait::after,
.tool-icon-generic::after,
.tool-icon-logo::after {
	left: 12rpx;
	bottom: 7rpx;
	width: 15rpx;
	height: 10rpx;
	border-left: 4rpx solid currentColor;
	border-top: 4rpx solid currentColor;
	transform: rotate(45deg);
}

.tool-icon-commerce::before,
.tool-icon-detail::before,
.tool-icon-ppt::before,
.tool-icon-copywriting::before {
	left: 7rpx;
	top: 4rpx;
	width: 22rpx;
	height: 29rpx;
	border: 4rpx solid currentColor;
	border-radius: 5rpx;
}

.tool-icon-commerce::after,
.tool-icon-detail::after,
.tool-icon-ppt::after,
.tool-icon-copywriting::after {
	left: 13rpx;
	top: 13rpx;
	width: 12rpx;
	height: 4rpx;
	border-radius: 4rpx;
	background: currentColor;
	box-shadow: 0 8rpx 0 currentColor;
}

.tool-icon-video::before {
	left: 5rpx;
	top: 8rpx;
	width: 25rpx;
	height: 20rpx;
	border: 4rpx solid currentColor;
	border-radius: 6rpx;
}

.tool-icon-video::after {
	right: 0;
	top: 13rpx;
	width: 0;
	height: 0;
	border-left: 12rpx solid currentColor;
	border-top: 8rpx solid transparent;
	border-bottom: 8rpx solid transparent;
}

.tool-icon-replicate::before,
.tool-icon-collage::before,
.tool-icon-dedupe::before,
.tool-icon-mosaic::before,
.tool-icon-qrcode::before {
	left: 5rpx;
	top: 5rpx;
	width: 12rpx;
	height: 12rpx;
	border: 4rpx solid currentColor;
	border-radius: 4rpx;
	box-shadow: 15rpx 0 0 -2rpx currentColor, 0 15rpx 0 -2rpx currentColor, 15rpx 15rpx 0 -2rpx currentColor;
}

.tool-icon-textedit::before,
.tool-icon-article::before {
	content: 'A';
	left: 5rpx;
	top: -1rpx;
	font-size: 27rpx;
	font-weight: 900;
	line-height: 1;
	color: currentColor;
}

.tool-icon-textedit::after,
.tool-icon-article::after,
.tool-icon-marker::after {
	left: 21rpx;
	bottom: 4rpx;
	width: 12rpx;
	height: 4rpx;
	border-radius: 4rpx;
	background: currentColor;
	transform: rotate(-28deg);
}

.tool-icon-expand::before,
.tool-icon-resize::before,
.tool-icon-recolor::before {
	left: 6rpx;
	top: 6rpx;
	width: 24rpx;
	height: 24rpx;
	border: 4rpx solid currentColor;
	border-radius: 5rpx;
}

.tool-icon-expand::after,
.tool-icon-resize::after,
.tool-icon-recolor::after {
	right: 0;
	top: 0;
	width: 16rpx;
	height: 16rpx;
	border-top: 4rpx solid currentColor;
	border-right: 4rpx solid currentColor;
}

.tool-icon-marker::before {
	left: 6rpx;
	top: 16rpx;
	width: 27rpx;
	height: 7rpx;
	border-radius: 7rpx;
	background: currentColor;
	transform: rotate(-35deg);
}

.tool-title {
	margin-left: 8rpx;
	font-size: 25rpx;
	font-weight: 800;
	line-height: 36rpx;
	color: #20242b;
	white-space: nowrap;
}

.shape {
	position: absolute;
	display: none;
	box-sizing: border-box;
}

.tool-preview::before,
.tool-preview::after,
.shape::before,
.shape::after {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.preview-product {
	background: radial-gradient(circle at 41% 36%, #f9c7db 0 42rpx, transparent 44rpx),
		radial-gradient(circle at 76% 44%, #f4a0bd 0 20rpx, transparent 22rpx),
		linear-gradient(135deg, #e24677 0%, #ca3266 100%) !important;
}

.preview-product .shape-a {
	display: block;
	left: 148rpx;
	top: 15rpx;
	width: 38rpx;
	height: 80rpx;
	border-radius: 12rpx;
	background: linear-gradient(180deg, #b51742, #7c102a);
	transform: rotate(-8deg);
	box-shadow: -6rpx 2rpx 0 rgba(255, 255, 255, 0.16);
}

.preview-product .shape-a::before {
	left: 8rpx;
	top: -13rpx;
	width: 24rpx;
	height: 16rpx;
	border-radius: 7rpx 7rpx 3rpx 3rpx;
	background: #171920;
}

.preview-product .shape-a::after {
	left: 8rpx;
	bottom: 10rpx;
	width: 20rpx;
	height: 22rpx;
	border: 3rpx solid rgba(255, 255, 255, 0.76);
	border-radius: 4rpx;
}

.preview-product .shape-b {
	display: block;
	left: 176rpx;
	top: 26rpx;
	width: 48rpx;
	height: 34rpx;
	border-radius: 18rpx;
	background: rgba(255, 255, 255, 0.14);
}

.preview-product .shape-c {
	display: block;
	left: 51rpx;
	top: 41rpx;
	width: 74rpx;
	height: 48rpx;
	border-radius: 50%;
	background:
		radial-gradient(circle at 34% 38%, rgba(255,255,255,.78) 0 9rpx, transparent 10rpx),
		radial-gradient(circle at 65% 44%, rgba(255,255,255,.6) 0 12rpx, transparent 13rpx),
		radial-gradient(circle at 50% 62%, rgba(255,255,255,.72) 0 16rpx, transparent 17rpx);
}

.preview-product::after {
	left: 31rpx;
	top: 88rpx;
	width: 192rpx;
	height: 12rpx;
	border-radius: 50%;
	background: rgba(138, 26, 62, 0.28);
}

.preview-cutout {
	background:
		linear-gradient(90deg, rgba(255,255,255,.18) 0 49%, rgba(255,255,255,.6) 50%, rgba(255,255,255,.12) 51%),
		linear-gradient(90deg, #2b3036 0 45%, #f2d1bd 46% 100%) !important;
}

.preview-cutout::before {
	left: 128rpx;
	top: 0;
	width: 1rpx;
	height: 132rpx;
	border-left: 3rpx dashed rgba(255, 255, 255, 0.8);
}

.preview-cutout .shape-a {
	display: block;
	left: 96rpx;
	top: 44rpx;
	width: 58rpx;
	height: 58rpx;
	border-radius: 50%;
	background: rgba(17, 17, 17, 0.58);
}

.preview-cutout .shape-b {
	display: block;
	right: 42rpx;
	top: 14rpx;
	width: 76rpx;
	height: 106rpx;
	border-radius: 38rpx 38rpx 12rpx 12rpx;
	background:
		radial-gradient(circle at 50% 27rpx, #e6b28e 0 24rpx, transparent 25rpx),
		linear-gradient(180deg, transparent 0 58rpx, #efe4db 59rpx);
}

.preview-cutout .shape-b::before {
	left: -16rpx;
	top: 5rpx;
	width: 108rpx;
	height: 48rpx;
	border-radius: 24rpx;
	background: #1e2228;
}

.preview-cutout .shape-c {
	display: block;
	left: 170rpx;
	top: 18rpx;
	width: 96rpx;
	height: 96rpx;
	background:
		linear-gradient(45deg, rgba(255,255,255,.32) 25%, transparent 25% 50%, rgba(255,255,255,.32) 50% 75%, transparent 75%) 0 0 / 24rpx 24rpx;
}

.preview-cutout .shape-a::after,
.preview-video .shape-c::after,
.preview-video .shape-d::after {
	content: '';
	position: absolute;
	left: 23rpx;
	top: 16rpx;
	width: 0;
	height: 0;
	border-left: 18rpx solid #fff;
	border-top: 12rpx solid transparent;
	border-bottom: 12rpx solid transparent;
}

.preview-quality {
	background: radial-gradient(circle at 42% 55%, #d9b55e 0 34rpx, #35342a 36rpx 54rpx, transparent 56rpx),
		linear-gradient(135deg, #315d42, #8fb179 46%, #3e724d) !important;
}

.preview-quality::before {
	left: 0;
	top: 0;
	width: 287rpx;
	height: 132rpx;
	background: linear-gradient(120deg, rgba(255,255,255,0.2), transparent 32%, rgba(255,255,255,0.16) 58%, transparent);
}

.preview-quality::after {
	left: 47%;
	top: 0;
	width: 4rpx;
	height: 132rpx;
	background: rgba(255, 255, 255, 0.88);
	box-shadow: 8rpx 0 16rpx rgba(255, 255, 255, 0.32);
}

.preview-quality .shape-a {
	display: block;
	left: 128rpx;
	top: 15rpx;
	width: 44rpx;
	height: 86rpx;
	border-radius: 8rpx;
	border: 3rpx solid rgba(255,255,255,.78);
	background:
		linear-gradient(90deg, rgba(255,255,255,.1), rgba(255,255,255,.46), rgba(255,255,255,.1));
}

.preview-quality .shape-a::before {
	left: 8rpx;
	top: -18rpx;
	width: 28rpx;
	height: 16rpx;
	border-radius: 6rpx;
	background: linear-gradient(90deg, #1f241e, #f1f2e8, #1c211b);
}

.preview-quality .shape-b,
.preview-quality .shape-c {
	display: block;
	bottom: 7rpx;
	width: 96rpx;
	height: 34rpx;
	border-radius: 50% 50% 8rpx 8rpx;
	background: rgba(113, 158, 64, 0.82);
}

.preview-quality .shape-b { left: 0; }
.preview-quality .shape-c { right: 0; }

.preview-canvas {
	background: linear-gradient(135deg, #2e8630 0%, #1c6d28 100%) !important;
}

.preview-canvas .shape-a {
	display: block;
	left: 17rpx;
	top: 17rpx;
	width: 246rpx;
	height: 103rpx;
	border: 5rpx solid rgba(255, 255, 255, 0.22);
	background: linear-gradient(135deg, #2f822c 0 50%, #a9e04f 51%);
}

.preview-canvas .shape-b {
	display: block;
	left: 42rpx;
	top: 66rpx;
	width: 76rpx;
	height: 76rpx;
	border-radius: 50%;
	background: #d9f241;
}

.preview-canvas .shape-c {
	display: block;
	right: 22rpx;
	top: 28rpx;
	width: 78rpx;
	height: 78rpx;
	border-radius: 50%;
	border: 4rpx solid #b3e84d;
}

.preview-canvas .shape-d {
	display: block;
	left: 164rpx;
	top: 46rpx;
	width: 64rpx;
	height: 42rpx;
	border-radius: 8rpx;
	background: rgba(255, 255, 255, 0.82);
}

.preview-canvas .shape-d::before {
	left: 12rpx;
	top: 12rpx;
	width: 38rpx;
	height: 5rpx;
	border-radius: 5rpx;
	background: #2f822c;
	box-shadow: 0 13rpx 0 #2f822c;
}

.preview-portrait {
	background: linear-gradient(180deg, #74bce1 0 45%, #2b5aa3 46% 100%) !important;
}

.preview-portrait .shape-a {
	display: block;
	left: 42rpx;
	top: 16rpx;
	width: 132rpx;
	height: 106rpx;
	border-radius: 8rpx;
	background: radial-gradient(circle at 50% 28rpx, #e8c2aa 0 23rpx, transparent 25rpx),
		linear-gradient(180deg, transparent 0 58rpx, #2f4f97 59rpx);
}

.preview-portrait .shape-a::before {
	left: 34rpx;
	top: 10rpx;
	width: 66rpx;
	height: 28rpx;
	border-radius: 18rpx;
	background: #d9d9df;
}

.preview-portrait .shape-a::after {
	left: 28rpx;
	top: 58rpx;
	width: 76rpx;
	height: 24rpx;
	border-radius: 4rpx;
	background: #71d0ef;
	box-shadow: 0 32rpx 0 -6rpx rgba(255,255,255,.58);
}

.preview-portrait .shape-b,
.preview-portrait .shape-c {
	display: block;
	left: 18rpx;
	width: 20rpx;
	height: 20rpx;
	border-radius: 50%;
	background: rgba(255, 255, 255, 0.42);
	box-shadow: 0 30rpx 0 rgba(255, 255, 255, 0.42), 0 60rpx 0 rgba(255, 255, 255, 0.42);
}

.preview-commerce {
	background: #f57a39 !important;
}

.preview-commerce .shape-a {
	display: block;
	left: 13rpx;
	top: 14rpx;
	width: 128rpx;
	height: 103rpx;
	border-radius: 8rpx;
	background: linear-gradient(135deg, #f46f31, #c45027);
}

.preview-commerce .shape-a::before {
	left: 18rpx;
	top: 16rpx;
	width: 80rpx;
	height: 20rpx;
	border-radius: 4rpx;
	background: rgba(255, 255, 255, 0.86);
	box-shadow: 0 31rpx 0 rgba(255,255,255,.7), 0 62rpx 0 rgba(255,255,255,.46);
}

.preview-commerce .shape-a::after {
	right: 11rpx;
	top: 20rpx;
	width: 34rpx;
	height: 46rpx;
	border-radius: 50%;
	background: #f8b17b;
}

.preview-commerce .shape-b,
.preview-commerce .shape-c {
	display: block;
	left: 163rpx;
	width: 91rpx;
	height: 48rpx;
	border-radius: 8rpx;
	background: linear-gradient(135deg, #793b23, #e2935d);
}

.preview-commerce .shape-b { top: 14rpx; }
.preview-commerce .shape-c { top: 70rpx; }

.preview-commerce .shape-b::before,
.preview-commerce .shape-c::before {
	left: 8rpx;
	top: 8rpx;
	width: 28rpx;
	height: 28rpx;
	border-radius: 50%;
	background: rgba(255, 255, 255, 0.62);
}

.preview-commerce .shape-b::after,
.preview-commerce .shape-c::after {
	right: 8rpx;
	top: 10rpx;
	width: 35rpx;
	height: 7rpx;
	border-radius: 5rpx;
	background: rgba(255, 255, 255, 0.72);
	box-shadow: 0 17rpx 0 rgba(255,255,255,.48);
}

.preview-video {
	background: #9dd7c3 !important;
}

.preview-video .shape-a,
.preview-video .shape-b {
	display: block;
	top: 20rpx;
	width: 102rpx;
	height: 96rpx;
	border-radius: 8rpx;
}

.preview-video .shape-a {
	left: 21rpx;
	background: linear-gradient(180deg, #6da9ee 0 48%, #224f8b 49%);
}

.preview-video .shape-b {
	left: 159rpx;
	background: linear-gradient(180deg, #f2a077 0 48%, #2d2930 49%);
}

.preview-video .shape-a::before,
.preview-video .shape-b::before {
	left: 32rpx;
	top: 18rpx;
	width: 38rpx;
	height: 58rpx;
	border-radius: 20rpx 20rpx 10rpx 10rpx;
	background:
		radial-gradient(circle at 50% 13rpx, #e7bd98 0 13rpx, transparent 14rpx),
		linear-gradient(180deg, transparent 0 30rpx, rgba(255,255,255,.86) 31rpx);
}

.preview-video .shape-a::after,
.preview-video .shape-b::after {
	left: 10rpx;
	bottom: 9rpx;
	width: 82rpx;
	height: 8rpx;
	border-radius: 8rpx;
	background: rgba(255,255,255,.42);
}

.preview-video .shape-c,
.preview-video .shape-d {
	display: block;
	top: 52rpx;
	width: 36rpx;
	height: 36rpx;
	border-radius: 50%;
	background: rgba(17, 17, 17, 0.67);
}

.preview-video .shape-c { left: 54rpx; }
.preview-video .shape-d { left: 191rpx; }
.preview-video .shape-c::after,
.preview-video .shape-d::after {
	left: 14rpx;
	top: 9rpx;
	border-left-width: 12rpx;
	border-top-width: 8rpx;
	border-bottom-width: 8rpx;
}

.preview-detail {
	background: linear-gradient(90deg, #183d2a, #244c33) !important;
}

.preview-detail .shape-a {
	display: block;
	left: 16rpx;
	top: 17rpx;
	width: 240rpx;
	height: 96rpx;
	border-radius: 8rpx;
	background: linear-gradient(90deg, #1c5137 0 48%, #f0d2b7 49% 50%, #162821 51%);
}

.preview-detail .shape-a::before {
	left: 16rpx;
	top: 14rpx;
	width: 86rpx;
	height: 12rpx;
	border-radius: 8rpx;
	background: #f1d279;
	box-shadow: 0 24rpx 0 rgba(255,255,255,.45), 0 48rpx 0 rgba(255,255,255,.28);
}

.preview-detail .shape-a::after {
	right: 12rpx;
	top: 12rpx;
	width: 82rpx;
	height: 72rpx;
	border-radius: 8rpx;
	background:
		linear-gradient(90deg, rgba(255,255,255,.76) 0 45%, rgba(255,255,255,.18) 46% 100%),
		linear-gradient(180deg, #254e35, #10241d);
}

.preview-detail .shape-b,
.preview-detail .shape-c {
	display: block;
	top: 36rpx;
	width: 56rpx;
	height: 56rpx;
	border-radius: 50%;
}

.preview-detail .shape-b { left: 52rpx; background: #b16b3b; }
.preview-detail .shape-c { left: 164rpx; background: #d9a881; }

.preview-detail .shape-b::after,
.preview-detail .shape-c::after {
	left: 14rpx;
	top: 16rpx;
	width: 28rpx;
	height: 28rpx;
	border-radius: 50%;
	background: rgba(255, 255, 255, 0.32);
}

.preview-replicate {
	background: linear-gradient(135deg, #f0dcff, #b891d4) !important;
}

.preview-replicate .shape-a,
.preview-replicate .shape-b {
	display: block;
	top: 16rpx;
	width: 92rpx;
	height: 102rpx;
	border-radius: 8rpx;
	background: #fff;
}

.preview-replicate .shape-a { left: 32rpx; transform: rotate(-5deg); }
.preview-replicate .shape-b { left: 162rpx; transform: rotate(4deg); }

.preview-replicate .shape-a::before,
.preview-replicate .shape-b::before {
	left: 12rpx;
	top: 13rpx;
	width: 68rpx;
	height: 48rpx;
	border-radius: 7rpx;
	background:
		radial-gradient(circle at 72% 48%, #e7bd96 0 15rpx, transparent 16rpx),
		linear-gradient(135deg, #d7e9ff, #f6d8b5);
}

.preview-replicate .shape-a::after,
.preview-replicate .shape-b::after {
	left: 13rpx;
	bottom: 15rpx;
	width: 62rpx;
	height: 7rpx;
	border-radius: 6rpx;
	background: #7c8795;
	box-shadow: 0 16rpx 0 rgba(124, 135, 149, 0.45);
}

.preview-replicate::after {
	left: 126rpx;
	top: 62rpx;
	width: 34rpx;
	height: 8rpx;
	border-radius: 8rpx;
	background: #fff;
}

.preview-replicate::before {
	left: 134rpx;
	top: 49rpx;
	width: 18rpx;
	height: 18rpx;
	border-right: 6rpx solid #fff;
	border-bottom: 6rpx solid #fff;
	transform: rotate(-45deg);
}

.preview-textedit {
	background: linear-gradient(135deg, #f7df90, #e8c45e) !important;
}

.preview-textedit .shape-a,
.preview-textedit .shape-b {
	display: block;
	top: 34rpx;
	width: 94rpx;
	height: 62rpx;
	border-radius: 10rpx;
	background: rgba(255, 255, 255, 0.62);
	color: #f28a38;
}

.preview-textedit .shape-a { left: 33rpx; }
.preview-textedit .shape-b { left: 158rpx; }

.preview-textedit .shape-a::before,
.preview-textedit .shape-b::before {
	left: 14rpx;
	top: 46rpx;
	width: 68rpx;
	height: 8rpx;
	border-radius: 8rpx;
	background: rgba(242, 138, 56, 0.38);
	transform: rotate(-8deg);
}

.preview-textedit .shape-a::after,
.preview-textedit .shape-b::after {
	content: '字';
	position: absolute;
	left: 22rpx;
	top: 8rpx;
	font-size: 38rpx;
	font-weight: 900;
	color: currentColor;
	transform: rotate(-12deg);
}

.preview-textedit::before {
	left: 128rpx;
	top: 56rpx;
	width: 30rpx;
	height: 10rpx;
	border-radius: 8rpx;
	background: rgba(255, 255, 255, 0.82);
}

.preview-collage {
	background: linear-gradient(135deg, #f7c278, #db7438) !important;
}

.preview-collage .shape-a,
.preview-collage .shape-b,
.preview-collage .shape-c,
.preview-collage .shape-d {
	display: block;
	width: 96rpx;
	height: 47rpx;
	border-radius: 8rpx;
	background: rgba(255, 255, 255, 0.72);
}
.preview-collage .shape-a { left: 38rpx; top: 17rpx; }
.preview-collage .shape-b { left: 153rpx; top: 17rpx; }
.preview-collage .shape-c { left: 38rpx; top: 72rpx; }
.preview-collage .shape-d { left: 153rpx; top: 72rpx; }

.preview-collage .shape-a::before,
.preview-collage .shape-b::before,
.preview-collage .shape-c::before,
.preview-collage .shape-d::before {
	left: 8rpx;
	top: 8rpx;
	width: 28rpx;
	height: 28rpx;
	border-radius: 50%;
	background: rgba(227, 132, 61, 0.52);
}

.preview-collage .shape-a::after,
.preview-collage .shape-b::after,
.preview-collage .shape-c::after,
.preview-collage .shape-d::after {
	right: 8rpx;
	bottom: 8rpx;
	width: 40rpx;
	height: 9rpx;
	border-radius: 7rpx;
	background: rgba(227, 132, 61, 0.48);
}

.preview-ppt {
	background: linear-gradient(135deg, #fff7f2, #f2a070) !important;
}

.preview-ppt .shape-a,
.preview-ppt .shape-b,
.preview-ppt .shape-c,
.preview-ppt .shape-d {
	display: block;
	width: 104rpx;
	height: 46rpx;
	border-radius: 6rpx;
	background: #fff;
}
.preview-ppt .shape-a { left: 28rpx; top: 18rpx; }
.preview-ppt .shape-b { right: 28rpx; top: 18rpx; }
.preview-ppt .shape-c { left: 28rpx; top: 74rpx; }
.preview-ppt .shape-d { right: 28rpx; top: 74rpx; }

.preview-ppt .shape-a::before,
.preview-ppt .shape-b::before,
.preview-ppt .shape-c::before,
.preview-ppt .shape-d::before {
	left: 10rpx;
	top: 12rpx;
	width: 38rpx;
	height: 7rpx;
	border-radius: 6rpx;
	background: #ef7c3e;
	box-shadow: 0 15rpx 0 rgba(239, 124, 62, 0.32);
}

.preview-ppt .shape-a::after,
.preview-ppt .shape-b::after,
.preview-ppt .shape-c::after,
.preview-ppt .shape-d::after {
	right: 9rpx;
	bottom: 9rpx;
	width: 24rpx;
	height: 18rpx;
	border-radius: 4rpx;
	background: rgba(239, 124, 62, 0.26);
}

.preview-ppt::after {
	left: 44rpx;
	top: 33rpx;
	width: 68rpx;
	height: 6rpx;
	background: #ef7c3e;
	box-shadow: 134rpx 0 0 #ef7c3e, 0 56rpx 0 #ef7c3e, 134rpx 56rpx 0 #ef7c3e;
}

.preview-article,
.preview-copywriting {
	background: linear-gradient(135deg, #fffbe3, #f5f0a7) !important;
}

.preview-article .shape-a,
.preview-copywriting .shape-a {
	display: block;
	left: 36rpx;
	top: 28rpx;
	width: 210rpx;
	height: 78rpx;
	background: repeating-linear-gradient(0deg, rgba(45,52,62,.18) 0 5rpx, transparent 5rpx 17rpx);
}

.preview-article .shape-a::before,
.preview-copywriting .shape-a::before {
	left: 7rpx;
	top: 8rpx;
	width: 78rpx;
	height: 12rpx;
	border-radius: 8rpx;
	background: rgba(45, 52, 62, 0.28);
	box-shadow: 0 24rpx 0 rgba(45,52,62,.16), 92rpx 0 0 -2rpx rgba(45,52,62,.22);
}

.preview-article .shape-b,
.preview-copywriting .shape-b {
	display: block;
	left: 44rpx;
	top: 36rpx;
	width: 54rpx;
	height: 40rpx;
	border-radius: 20rpx;
	background: #f25f68;
}

.preview-article .shape-b::before,
.preview-copywriting .shape-b::before {
	left: 14rpx;
	top: 10rpx;
	width: 24rpx;
	height: 20rpx;
	border-radius: 50%;
	background: rgba(255, 255, 255, 0.48);
}

.preview-article::after,
.preview-copywriting::after {
	right: 28rpx;
	bottom: 18rpx;
	width: 44rpx;
	height: 44rpx;
	border-radius: 50%;
	background: #ff6b73;
	box-shadow: -18rpx 0 0 -10rpx #fff;
}

.preview-expand {
	background: radial-gradient(circle at 50% 50%, #f4ffff 0 44rpx, transparent 46rpx), linear-gradient(135deg, #b5f1ff, #6fcfe0) !important;
}

.preview-expand .shape-a {
	display: block;
	left: 80rpx;
	top: 24rpx;
	width: 120rpx;
	height: 82rpx;
	border: 5rpx solid rgba(255, 255, 255, 0.92);
}

.preview-expand .shape-a::before,
.preview-expand .shape-a::after {
	width: 24rpx;
	height: 24rpx;
}

.preview-expand .shape-a::before {
	left: -18rpx;
	top: -18rpx;
	border-left: 5rpx solid #fff;
	border-top: 5rpx solid #fff;
}

.preview-expand .shape-a::after {
	right: -18rpx;
	bottom: -18rpx;
	border-right: 5rpx solid #fff;
	border-bottom: 5rpx solid #fff;
}

.preview-expand::after {
	left: 116rpx;
	top: 52rpx;
	width: 54rpx;
	height: 28rpx;
	border-radius: 50%;
	background: rgba(85, 181, 205, 0.32);
}

.preview-resize,
.preview-dedupe {
	background: linear-gradient(135deg, #f6b0b7, #e98291) !important;
}

.preview-resize .shape-a,
.preview-dedupe .shape-a,
.preview-resize .shape-b,
.preview-dedupe .shape-b {
	display: block;
	top: 26rpx;
	width: 86rpx;
	height: 80rpx;
	border-radius: 12rpx;
	background: rgba(255, 255, 255, 0.62);
}
.preview-resize .shape-a,
.preview-dedupe .shape-a { left: 48rpx; }
.preview-resize .shape-b,
.preview-dedupe .shape-b { left: 154rpx; }

.preview-resize .shape-a::before,
.preview-resize .shape-b::before,
.preview-dedupe .shape-a::before,
.preview-dedupe .shape-b::before {
	left: 12rpx;
	top: 12rpx;
	width: 56rpx;
	height: 8rpx;
	border-radius: 7rpx;
	background: rgba(157, 61, 101, 0.24);
	box-shadow: 0 18rpx 0 rgba(157, 61, 101, 0.18), 0 36rpx 0 rgba(157, 61, 101, 0.14);
}

.preview-resize .shape-a::after,
.preview-resize .shape-b::after {
	right: 9rpx;
	bottom: 9rpx;
	width: 26rpx;
	height: 26rpx;
	border: 4rpx solid rgba(157, 61, 101, 0.55);
	border-left: 0;
	border-top: 0;
}

.preview-dedupe .shape-a::after {
	left: 16rpx;
	bottom: 11rpx;
	width: 38rpx;
	height: 38rpx;
	border-radius: 50%;
	background: rgba(255, 255, 255, 0.35);
}

.preview-dedupe .shape-b::after {
	left: 24rpx;
	bottom: 18rpx;
	width: 42rpx;
	height: 7rpx;
	border-radius: 7rpx;
	background: rgba(157, 61, 101, 0.46);
	transform: rotate(-22deg);
	box-shadow: 0 0 0 4rpx rgba(255,255,255,.2);
}

.preview-resize::after {
	left: 128rpx;
	top: 58rpx;
	width: 34rpx;
	height: 18rpx;
	border-top: 5rpx solid #9d3d65;
	border-right: 5rpx solid #9d3d65;
	transform: rotate(45deg);
}

.preview-watermark {
	background:
		linear-gradient(118deg, rgba(255,255,255,.22) 0 2rpx, transparent 2rpx 58rpx, rgba(255,255,255,.2) 58rpx 62rpx, transparent 62rpx 100rpx),
		linear-gradient(135deg, #eed2e9, #bd78ae) !important;
}

.preview-watermark::before {
	left: 32rpx;
	top: 24rpx;
	width: 210rpx;
	height: 82rpx;
	border-radius: 15rpx;
	background: rgba(255, 255, 255, 0.16);
	transform: rotate(-10deg);
}

.preview-watermark .shape-a {
	display: block;
	left: 104rpx;
	top: 20rpx;
	width: 68rpx;
	height: 108rpx;
	border-radius: 10rpx 10rpx 18rpx 18rpx;
	background:
		linear-gradient(90deg, rgba(255,255,255,.48), rgba(255,255,255,.12) 42%, rgba(255,255,255,.45)),
		linear-gradient(180deg, #f9deaa 0 34%, #9a692c 35% 100%);
	box-shadow: 0 10rpx 18rpx rgba(97, 45, 83, 0.24);
}

.preview-watermark .shape-a::before {
	left: 10rpx;
	top: -5rpx;
	width: 48rpx;
	height: 18rpx;
	border-radius: 50%;
	background: rgba(255, 248, 221, 0.9);
}

.preview-watermark .shape-a::after {
	left: 21rpx;
	top: 34rpx;
	width: 27rpx;
	height: 27rpx;
	border-radius: 50%;
	background: rgba(255, 246, 163, 0.84);
	box-shadow: 0 28rpx 0 -9rpx rgba(255,255,255,.45);
}

.preview-watermark .shape-b {
	display: block;
	left: 137rpx;
	top: 5rpx;
	width: 8rpx;
	height: 94rpx;
	border-radius: 6rpx;
	background: rgba(255, 255, 255, 0.78);
	transform: rotate(20deg);
}

.preview-watermark .shape-c {
	display: block;
	left: 124rpx;
	top: 56rpx;
	width: 42rpx;
	height: 42rpx;
	border-radius: 50%;
	background: rgba(16, 18, 22, 0.62);
}

.preview-watermark .shape-c::after {
	left: 16rpx;
	top: 11rpx;
	width: 0;
	height: 0;
	border-left: 15rpx solid #fff;
	border-top: 10rpx solid transparent;
	border-bottom: 10rpx solid transparent;
}

.preview-watermark::after {
	left: -14rpx;
	top: 61rpx;
	width: 326rpx;
	height: 5rpx;
	background: rgba(255, 255, 255, 0.64);
	transform: rotate(-19deg);
	box-shadow: 0 25rpx 0 rgba(255,255,255,.36), 0 -25rpx 0 rgba(255,255,255,.32);
}

.preview-repaint {
	background: linear-gradient(135deg, #466f35 0%, #91bd7c 100%) !important;
}

.preview-repaint::before {
	left: 130rpx;
	top: 53rpx;
	width: 38rpx;
	height: 8rpx;
	border-radius: 8rpx;
	background: #fff;
}

.preview-repaint::after {
	left: 154rpx;
	top: 44rpx;
	width: 18rpx;
	height: 18rpx;
	border-right: 6rpx solid #fff;
	border-bottom: 6rpx solid #fff;
	transform: rotate(-45deg);
}

.preview-repaint .shape-a {
	display: block;
	left: 52rpx;
	top: 20rpx;
	width: 76rpx;
	height: 92rpx;
	border: 4rpx dashed rgba(255,255,255,.92);
	border-radius: 10rpx;
	background:
		linear-gradient(180deg, transparent 0 43rpx, rgba(17,30,27,.18) 44rpx 100%),
		linear-gradient(135deg, #e4e9d7, #4e5d3c);
}

.preview-repaint .shape-a::before {
	left: 18rpx;
	top: 54rpx;
	width: 38rpx;
	height: 18rpx;
	border-radius: 18rpx 18rpx 5rpx 5rpx;
	background: #242b28;
}

.preview-repaint .shape-a::after {
	left: 32rpx;
	top: 24rpx;
	width: 18rpx;
	height: 54rpx;
	border-radius: 9rpx;
	background: rgba(255,255,255,.86);
}

.preview-repaint .shape-b {
	display: block;
	left: 180rpx;
	top: 20rpx;
	width: 58rpx;
	height: 98rpx;
	border-radius: 29rpx 29rpx 10rpx 10rpx;
	background: linear-gradient(180deg, #fff 0 58rpx, #e8eee2 59rpx 100%);
	box-shadow: -24rpx 35rpx 0 -18rpx rgba(255,255,255,.82);
}

.preview-repaint .shape-b::after {
	left: -8rpx;
	bottom: -1rpx;
	width: 74rpx;
	height: 16rpx;
	border-radius: 16rpx;
	background: #222b26;
}

.preview-repaint .shape-c {
	display: block;
	left: 42rpx;
	bottom: 11rpx;
	width: 205rpx;
	height: 12rpx;
	border-radius: 12rpx;
	background: rgba(36, 54, 30, 0.22);
}

.preview-logo {
	background: linear-gradient(135deg, #f8fbff 0%, #cfe8ff 52%, #79b8ec 100%) !important;
}

.preview-logo .shape-a,
.preview-logo .shape-b {
	display: block;
	top: 26rpx;
	width: 88rpx;
	height: 76rpx;
	border-radius: 12rpx;
	background: #fff;
	box-shadow: 0 6rpx 12rpx rgba(57, 104, 148, 0.12);
}
.preview-logo .shape-a { left: 42rpx; }
.preview-logo .shape-b { left: 156rpx; }
.preview-logo .shape-a::before {
	left: 26rpx;
	top: 12rpx;
	width: 34rpx;
	height: 42rpx;
	border: 6rpx solid #438bdc;
	border-radius: 24rpx 24rpx 24rpx 8rpx;
}
.preview-logo .shape-a::after {
	left: 20rpx;
	bottom: 7rpx;
	width: 50rpx;
	height: 7rpx;
	border-radius: 7rpx;
	background: #438bdc;
	box-shadow: 0 12rpx 0 -3rpx #8db6e6;
}
.preview-logo .shape-b::before {
	left: 13rpx;
	top: 17rpx;
	width: 56rpx;
	height: 18rpx;
	border-radius: 10rpx;
	background: #df5452;
	box-shadow: 0 28rpx 0 #77be5b;
}
.preview-logo .shape-b::after {
	left: 19rpx;
	top: 21rpx;
	width: 8rpx;
	height: 8rpx;
	border-radius: 50%;
	background: #fff;
	box-shadow: 14rpx 0 0 #fff, 27rpx 0 0 #fff, 0 28rpx 0 #fff, 14rpx 28rpx 0 #fff, 27rpx 28rpx 0 #fff;
}
.preview-logo .shape-c {
	display: block;
	left: 49rpx;
	top: 110rpx;
	width: 190rpx;
	height: 7rpx;
	border-radius: 7rpx;
	background: rgba(48, 113, 171, 0.15);
}

.preview-model,
.preview-recolor {
	background: linear-gradient(135deg, #b9dbfb 0%, #d9eefb 48%, #f8ad83 100%) !important;
}

.preview-model .shape-a,
.preview-model .shape-b,
.preview-recolor .shape-a,
.preview-recolor .shape-b,
.preview-recolor .shape-c {
	display: block;
	top: 19rpx;
	width: 58rpx;
	height: 98rpx;
	border-radius: 29rpx 29rpx 12rpx 12rpx;
	background:
		radial-gradient(circle at 50% 17rpx, #efc7a9 0 16rpx, transparent 17rpx),
		linear-gradient(180deg, transparent 0 42rpx, #2d66c3 43rpx 100%);
}

.preview-model .shape-a { left: 68rpx; background-color: #eef3f8; }
.preview-model .shape-b { left: 162rpx; }
.preview-model .shape-a::before {
	left: 11rpx;
	top: 41rpx;
	width: 36rpx;
	height: 60rpx;
	border-radius: 8rpx 8rpx 16rpx 16rpx;
	background: #f0f4f8;
	box-shadow: -20rpx 19rpx 0 -13rpx #2e63bf;
}
.preview-model .shape-b::before {
	left: 3rpx;
	top: 10rpx;
	width: 52rpx;
	height: 30rpx;
	border-radius: 18rpx 18rpx 8rpx 8rpx;
	background: #ead7bd;
}
.preview-model .shape-b::after {
	left: 7rpx;
	top: 47rpx;
	width: 44rpx;
	height: 49rpx;
	border-radius: 7rpx 7rpx 16rpx 16rpx;
	background: #2b62be;
}
.preview-model .shape-c {
	display: block;
	left: 40rpx;
	top: 18rpx;
	width: 84rpx;
	height: 102rpx;
	border-radius: 12rpx;
	background: rgba(255,255,255,.18);
}
.preview-model .shape-d {
	display: block;
	left: 148rpx;
	top: 18rpx;
	width: 92rpx;
	height: 102rpx;
	border-radius: 12rpx;
	background: rgba(255,255,255,.22);
}

.preview-recolor .shape-a { left: 46rpx; background-color: #f18136; }
.preview-recolor .shape-b { left: 114rpx; background-color: #2dc1dc; }
.preview-recolor .shape-c { left: 182rpx; background-color: #60be67; }
.preview-recolor .shape-a::before,
.preview-recolor .shape-b::before,
.preview-recolor .shape-c::before {
	left: 7rpx;
	top: 38rpx;
	width: 44rpx;
	height: 48rpx;
	border-radius: 9rpx 9rpx 20rpx 20rpx;
	background: currentColor;
}
.preview-recolor .shape-a { color: #e8772f; }
.preview-recolor .shape-b { color: #2eb7d2; }
.preview-recolor .shape-c { color: #5aac59; }
.preview-recolor .shape-a::after,
.preview-recolor .shape-b::after,
.preview-recolor .shape-c::after {
	left: 13rpx;
	top: 2rpx;
	width: 32rpx;
	height: 24rpx;
	border-radius: 16rpx 16rpx 8rpx 8rpx;
	background: #f2d6bd;
}
.preview-recolor .shape-d {
	display: block;
	left: 94rpx;
	top: 12rpx;
	width: 28rpx;
	height: 16rpx;
	border-top: 5rpx solid rgba(255,255,255,.9);
	border-right: 5rpx solid rgba(255,255,255,.9);
	transform: rotate(45deg);
	box-shadow: 66rpx -66rpx 0 -1rpx rgba(255,255,255,.9);
}

.preview-mosaic {
	background:
		linear-gradient(180deg, #74d4ff 0 42%, #eff9ff 43% 50%, #64b7d6 51% 100%) !important;
}
.preview-mosaic::before {
	left: 0;
	top: 0;
	width: 287rpx;
	height: 132rpx;
	background: linear-gradient(90deg, rgba(255,255,255,.16) 0 16rpx, transparent 16rpx 32rpx) 0 0 / 32rpx 32rpx;
}
.preview-mosaic .shape-a {
	display: block;
	left: 92rpx;
	top: 40rpx;
	width: 78rpx;
	height: 82rpx;
	border-radius: 9rpx;
	background:
		repeating-linear-gradient(0deg, rgba(255,255,255,.62) 0 10rpx, rgba(255,255,255,.2) 10rpx 20rpx),
		linear-gradient(135deg, #d9d6c5, #8c9f96);
}
.preview-mosaic .shape-a::before {
	left: 22rpx;
	top: -12rpx;
	width: 32rpx;
	height: 22rpx;
	border-radius: 8rpx 8rpx 4rpx 4rpx;
	background: #d8ded5;
}
.preview-mosaic .shape-b {
	display: block;
	left: 137rpx;
	top: 58rpx;
	width: 44rpx;
	height: 44rpx;
	border-radius: 50%;
	background: rgba(24, 27, 32, 0.58);
}
.preview-mosaic .shape-b::after {
	left: 17rpx;
	top: 11rpx;
	width: 0;
	height: 0;
	border-left: 16rpx solid #fff;
	border-top: 10rpx solid transparent;
	border-bottom: 10rpx solid transparent;
}
.preview-mosaic .shape-c,
.preview-mosaic .shape-d {
	display: block;
	top: 27rpx;
	width: 74rpx;
	height: 40rpx;
	background: repeating-linear-gradient(45deg, rgba(255,255,255,.55) 0 8rpx, rgba(255,255,255,.14) 8rpx 16rpx);
}
.preview-mosaic .shape-c { left: 20rpx; }
.preview-mosaic .shape-d { right: 18rpx; }

.preview-marker {
	background: linear-gradient(135deg, #f5c3d0 0%, #d7829c 100%) !important;
}
.preview-marker::before {
	left: 202rpx;
	top: 0;
	width: 56rpx;
	height: 98rpx;
	border-radius: 0 0 34rpx 34rpx;
	border-left: 5rpx solid rgba(106, 52, 50, 0.28);
	transform: rotate(17deg);
}
.preview-marker .shape-a {
	display: block;
	left: 48rpx;
	top: 26rpx;
	width: 184rpx;
	height: 32rpx;
	border-radius: 22rpx;
	background: rgba(255, 244, 96, 0.88);
	transform: rotate(-5deg);
}
.preview-marker .shape-a::after {
	left: 78rpx;
	top: -14rpx;
	width: 64rpx;
	height: 5rpx;
	border-radius: 5rpx;
	background: rgba(255,255,255,.78);
	box-shadow: 0 16rpx 0 rgba(255,255,255,.52);
}
.preview-marker .shape-b {
	display: block;
	left: 72rpx;
	top: 58rpx;
	width: 134rpx;
	height: 54rpx;
	border-radius: 13rpx;
	background: #663122;
	box-shadow: inset 0 -10rpx 0 rgba(0,0,0,.16);
}
.preview-marker .shape-b::before {
	left: 20rpx;
	top: 18rpx;
	width: 92rpx;
	height: 8rpx;
	border-radius: 8rpx;
	background: rgba(255,255,255,.45);
	box-shadow: 0 18rpx 0 -2rpx rgba(255,255,255,.26);
}
.preview-marker .shape-c {
	display: block;
	left: 50rpx;
	top: 70rpx;
	width: 6rpx;
	height: 42rpx;
	border-radius: 6rpx;
	background: rgba(255,255,255,.66);
	box-shadow: 176rpx -43rpx 0 -1rpx rgba(255,255,255,.48);
}

.preview-magnifier {
	background:
		linear-gradient(110deg, rgba(73,68,54,.24) 0 4rpx, transparent 4rpx 42rpx) 0 0 / 56rpx 132rpx,
		linear-gradient(135deg, #d5b36d, #f6edd2) !important;
}
.preview-magnifier .shape-a {
	display: block;
	left: 54rpx;
	top: 62rpx;
	width: 122rpx;
	height: 58rpx;
	border-radius: 14rpx 14rpx 20rpx 20rpx;
	background: linear-gradient(180deg, #d8a746, #7f5a2b);
	box-shadow: inset 0 -10rpx 0 rgba(69, 42, 19, 0.18);
}
.preview-magnifier .shape-a::before {
	left: 29rpx;
	top: -27rpx;
	width: 64rpx;
	height: 42rpx;
	border: 8rpx solid #755025;
	border-bottom: 0;
	border-radius: 38rpx 38rpx 0 0;
}
.preview-magnifier .shape-a::after {
	left: 18rpx;
	top: 15rpx;
	width: 86rpx;
	height: 7rpx;
	border-radius: 6rpx;
	background: rgba(255,255,255,.38);
	box-shadow: 0 18rpx 0 rgba(255,255,255,.22);
}
.preview-magnifier .shape-b {
	display: block;
	left: 176rpx;
	top: 18rpx;
	width: 78rpx;
	height: 78rpx;
	border-radius: 50%;
	border: 8rpx solid rgba(255, 255, 255, 0.86);
	background: rgba(255, 255, 255, 0.2);
}
.preview-magnifier .shape-b::before {
	left: 20rpx;
	top: 18rpx;
	width: 34rpx;
	height: 24rpx;
	border-radius: 6rpx;
	background: rgba(127, 90, 43, 0.52);
}
.preview-magnifier .shape-b::after {
	left: -4rpx;
	bottom: -22rpx;
	width: 58rpx;
	height: 9rpx;
	border-radius: 9rpx;
	background: rgba(255,255,255,.88);
	transform: rotate(42deg);
}

.preview-qrcode {
	background: linear-gradient(135deg, #fad8ff 0%, #eba4f0 100%) !important;
}
.preview-qrcode .shape-a {
	display: block;
	left: 146rpx;
	top: 22rpx;
	width: 94rpx;
	height: 94rpx;
	border-radius: 4rpx;
	background:
		radial-gradient(circle at 14rpx 14rpx, #7e3a95 0 8rpx, transparent 9rpx),
		radial-gradient(circle at 80rpx 14rpx, #7e3a95 0 8rpx, transparent 9rpx),
		radial-gradient(circle at 14rpx 80rpx, #7e3a95 0 8rpx, transparent 9rpx),
		linear-gradient(90deg, #fff 8rpx, transparent 8rpx 16rpx, #fff 16rpx 24rpx, transparent 24rpx 32rpx, #fff 32rpx 40rpx, transparent 40rpx 48rpx, #fff 48rpx 56rpx, transparent 56rpx 64rpx, #fff 64rpx 72rpx, transparent 72rpx 80rpx, #fff 80rpx),
		linear-gradient(0deg, #7e3a95 8rpx, transparent 8rpx 16rpx, #7e3a95 16rpx 24rpx, transparent 24rpx 32rpx, #7e3a95 32rpx 40rpx, transparent 40rpx 48rpx, #7e3a95 48rpx 56rpx, transparent 56rpx 64rpx, #7e3a95 64rpx 72rpx, transparent 72rpx 80rpx, #7e3a95 80rpx);
}
.preview-qrcode .shape-a::before,
.preview-qrcode .shape-a::after {
	width: 20rpx;
	height: 20rpx;
	border: 6rpx solid #fff;
	border-radius: 4rpx;
}
.preview-qrcode .shape-a::before { left: 5rpx; top: 5rpx; }
.preview-qrcode .shape-a::after { right: 5rpx; top: 5rpx; }
.preview-qrcode .shape-b {
	display: block;
	left: 28rpx;
	top: 38rpx;
	width: 84rpx;
	height: 40rpx;
	border-radius: 10rpx;
	background: rgba(255, 255, 255, 0.76);
}
.preview-qrcode .shape-b::before {
	left: 12rpx;
	top: 16rpx;
	width: 50rpx;
	height: 6rpx;
	border-radius: 6rpx;
	background: rgba(190, 138, 208, 0.5);
}
.preview-qrcode .shape-c {
	display: block;
	left: 85rpx;
	top: 78rpx;
	width: 46rpx;
	height: 24rpx;
	border-bottom: 7rpx solid #c05acb;
	border-right: 7rpx solid #c05acb;
	border-radius: 0 0 22rpx 0;
}
.preview-qrcode .shape-c::after {
	right: -10rpx;
	top: 14rpx;
	width: 14rpx;
	height: 14rpx;
	border-right: 5rpx solid #c05acb;
	border-bottom: 5rpx solid #c05acb;
	transform: rotate(-45deg);
}

.preview-generic .shape-a,
.preview-generic .shape-b {
	display: block;
	top: 24rpx;
	width: 94rpx;
	height: 84rpx;
	border-radius: 10rpx;
	background: rgba(255, 255, 255, 0.65);
}

.preview-generic .shape-a { left: 38rpx; }
.preview-generic .shape-b { left: 154rpx; }

.preview-generic .shape-a::before,
.preview-generic .shape-b::before {
	left: 32rpx;
	top: 18rpx;
	width: 30rpx;
	height: 48rpx;
	border-radius: 14rpx 14rpx 8rpx 8rpx;
	background: linear-gradient(180deg, #f3f8ee, #91b86d);
}

.preview-generic .shape-a::after,
.preview-generic .shape-b::after {
	left: 16rpx;
	bottom: 9rpx;
	width: 62rpx;
	height: 7rpx;
	border-radius: 7rpx;
	background: rgba(90, 126, 71, 0.34);
}

.preview-generic .shape-c {
	display: block;
	left: 58rpx;
	top: 94rpx;
	width: 166rpx;
	height: 8rpx;
	border-radius: 4rpx;
	background: rgba(255, 255, 255, 0.45);
}

.preview-generic::after {
	left: 118rpx;
	top: 36rpx;
	width: 52rpx;
	height: 52rpx;
	border: 4rpx solid rgba(255,255,255,.82);
	border-radius: 6rpx;
}

.tab-space {
	height: 210rpx;
}

</style>
