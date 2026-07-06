<script setup lang="ts">
import { computed, ref } from 'vue';
import { onLoad, onUnload } from '@dcloudio/uni-app';
import { apiCompleteUpload } from '@/api/assets';
import { apiGetTemplateDetail, apiUseTemplate, type AppTemplate } from '@/api/content';
import type { TaskType } from '@/api/ai';
import { uploadAssetFile } from '@/utils/upload';
import { getStatusBarStyle } from '@/utils/system';

const pageStyle = getStatusBarStyle();

type ChosenImage = { path: string; name: string; size: number };
type MaterialRequirement = { required: boolean; min: number; max: number; label: string };
type TemplateCard = Partial<AppTemplate> & {
	title: string;
	tone: string;
	variant: string;
	free?: boolean;
	requiresImage?: boolean;
	optionTags?: string[];
	resolution?: string;
};

const fallbackTemplates: TemplateCard[] = [
	{ key: 'pink_hairdryer', categoryCode: 'ecommerce', title: '超轻机身设计', tone: 'mist', variant: 'dryer', taskType: 'image_gen', promptTemplate: '生成粉色吹风机电商主图，主题：{{prompt}}，突出轻巧、双层防烫、高速数码电机和限时活动信息。', tags: ['行业', '用途', '版式'], optionTags: ['电商零售', '直播封面', '三列卡片'], free: true, resolution: '1200 x 1920px' },
	{ key: 'earbuds_blue', categoryCode: 'ecommerce', title: '聆听不凡之音', tone: 'violet', variant: 'earbuds', taskType: 'image_gen', promptTemplate: '生成蓝紫色耳机电商海报，主题：{{prompt}}，突出舒适佩戴、降噪和科技质感。', tags: ['行业', '更多'], optionTags: ['电商零售', '免费模板'], free: true, resolution: '1200 x 1920px' },
	{ key: 'green_perfume', categoryCode: 'ecommerce', title: '清甜山茶香 纯净一夏', tone: 'green', variant: 'perfume', taskType: 'image_gen', promptTemplate: '生成清甜山茶香水商品海报，主题：{{prompt}}，浅绿色背景、花朵、岩石台面和高级留白。', tags: ['行业', '版式'], optionTags: ['电商零售', '竖版长图'], resolution: '1200 x 1920px' },
	{ key: 'vip_recharge', categoryCode: 'vip', title: '会员充值钜惠', tone: 'red', variant: 'recharge', taskType: 'text_gen', promptTemplate: '生成会员充值钜惠活动海报文案，主题：{{prompt}}，包含充值档位、赠品、地址和行动号召。', tags: ['更多', '行业'], optionTags: ['VIP权益', '电商零售'], vipOnly: true, resolution: '1200 x 1920px' },
	{ key: 'clean_wash', categoryCode: 'ecommerce', title: '清爽 控油 蓬松', tone: 'mint', variant: 'wash', taskType: 'image_gen', promptTemplate: '生成洗发水清爽控油海报，主题：{{prompt}}，突出蓬松、山茶香和自然成分。', tags: ['行业', '用途'], optionTags: ['电商零售', '直播封面'], resolution: '1200 x 1920px' },
	{ key: 'big_screen', categoryCode: 'hot', title: '明亮大屏 视觉体验', tone: 'dark', variant: 'tech', taskType: 'image_gen', promptTemplate: '生成黑色科技风屏幕产品海报，主题：{{prompt}}，突出视觉体验和高对比光效。', tags: ['行业', '更多'], optionTags: ['电商零售', '夏日热点'], resolution: '1200 x 1920px' },
	{ key: 'warm_goodnight', categoryCode: 'social', title: '24H温暖 随时待命', tone: 'lavender', variant: 'warm', taskType: 'text_gen', promptTemplate: '生成温暖陪伴主题社媒海报文案，主题：{{prompt}}，温柔、治愈、有行动召唤。', tags: ['用途', '版式'], optionTags: ['生活方式', '极简文字'], free: true, resolution: '1200 x 1920px' },
	{ key: 'self_media_question', categoryCode: 'social', title: '不懂就问\n25年做自媒体\n来得及吗?', tone: 'paper', variant: 'note', taskType: 'text_gen', promptTemplate: '生成一篇小红书问答式自媒体文案，主题：{{prompt}}', tags: ['行业', '用途', '版式'], optionTags: ['生活方式', '知识科普', '极简文字', '三列卡片'], resolution: '1200 x 1920px' },
	{ key: 'birthday', categoryCode: 'vip', title: 'Happy\nBirthday', tone: 'white', variant: 'portrait', taskType: 'image_gen', promptTemplate: '生日祝福海报，主题：{{prompt}}，温暖、明亮、适合社交平台。', tags: ['更多'], optionTags: ['节日祝福', '生日祝福', '人像封面', '需要素材', 'VIP权益'], requiresImage: true, resolution: '1200 x 1920px' },
];

const activeKey = ref('');
const card = ref<TemplateCard>(fallbackTemplates[0]);
const favorite = ref(false);
const downloadOpen = ref(false);
const downloadProgress = ref(0);
let progressTimer: ReturnType<typeof setInterval> | undefined;
let completeTimer: ReturnType<typeof setTimeout> | undefined;

const displayTitle = computed(() => templateTitle(card.value));
const resolutionText = computed(() => card.value.resolution || '1200 x 1920px');
const similarTemplates = computed(() => {
	const current = card.value;
	const sameCategory = fallbackTemplates.filter(item => item.key !== current.key && item.categoryCode === current.categoryCode);
	const rest = fallbackTemplates.filter(item => item.key !== current.key && item.categoryCode !== current.categoryCode);
	return [...sameCategory, ...rest].slice(0, 6);
});
const actionText = computed(() => downloadOpen.value ? '模板下载中...' : '开始设计');

onLoad((query) => {
	activeKey.value = decodeURIComponent(String(query?.key || 'pink_hairdryer'));
	hydrateFromCache();
	loadRemoteTemplate();
});

onUnload(() => {
	clearDownloadTimers();
});

function hydrateFromCache() {
	const cached = readCachedTemplate();
	const fallback = fallbackTemplates.find(item => item.key === activeKey.value) || fallbackTemplates[0];
	card.value = cached || fallback;
}

function readCachedTemplate(): TemplateCard | null {
	try {
		const cached = uni.getStorageSync('templateDetail:selected') as TemplateCard | undefined;
		if (cached?.key && cached.key === activeKey.value) {
			return normalizeTemplate(cached);
		}
	} catch (e) {}
	return null;
}

async function loadRemoteTemplate() {
	if (!activeKey.value || activeKey.value.startsWith('template:')) return;
	try {
		const detail = await apiGetTemplateDetail(activeKey.value);
		if (detail?.key) {
			card.value = normalizeTemplate(detail);
		}
	} catch (e) {}
}

function normalizeTemplate(item: Partial<AppTemplate> & Partial<TemplateCard>): TemplateCard {
	return {
		...item,
		title: item.title || '模板详情',
		tone: item.tone || 'mist',
		variant: item.variant || 'dryer',
		resolution: item.resolution || '1200 x 1920px',
	};
}

function templateTitle(item: TemplateCard) {
	return item.title.replace(/\n/g, ' ').replace(/\s+/g, ' ').trim();
}

function goHome() {
	uni.reLaunch({ url: '/pages/home/home' });
}

function goVip() {
	uni.navigateTo({ url: '/pages/vip/vip' });
}

function openSimilar(item: TemplateCard) {
	card.value = item;
	activeKey.value = item.key || templateTitle(item);
	try {
		uni.setStorageSync('templateDetail:selected', item);
	} catch (e) {}
}

function toggleFavorite() {
	favorite.value = !favorite.value;
	uni.showToast({ title: favorite.value ? '已收藏模板' : '已取消收藏', icon: 'none' });
}

function startDesign() {
	if (downloadOpen.value) return;
	downloadOpen.value = true;
	downloadProgress.value = 8;
	progressTimer = setInterval(() => {
		downloadProgress.value = Math.min(100, downloadProgress.value + 23);
		if (downloadProgress.value >= 100) {
			clearDownloadTimers(false);
			completeTimer = setTimeout(() => {
				downloadOpen.value = false;
				continueDesignAfterDownload();
			}, 260);
		}
	}, 180);
}

function cancelDownload() {
	clearDownloadTimers();
	downloadOpen.value = false;
	downloadProgress.value = 0;
}

function clearDownloadTimers(clearComplete = true) {
	if (progressTimer) {
		clearInterval(progressTimer);
		progressTimer = undefined;
	}
	if (clearComplete && completeTimer) {
		clearTimeout(completeTimer);
		completeTimer = undefined;
	}
}

function continueDesignAfterDownload() {
	const current = card.value;
	openTemplateEditor(current);
}

function openTemplateEditor(item: TemplateCard) {
	try {
		uni.setStorageSync('templateEditor:selected', item);
	} catch (e) {}
	const key = encodeURIComponent(item.key || templateTitle(item));
	uni.navigateTo({ url: `/pages/template/editor?key=${key}` });
}

function templateTaskType(item: TemplateCard): TaskType {
	if (item.taskType) return item.taskType;
	return ['note', 'poem', 'bold', 'course', 'summer', 'warm', 'recharge'].includes(item.variant) ? 'text_gen' : 'image_gen';
}

function templatePrompt(item: TemplateCard, images: ChosenImage[] = []) {
	const demand = templateTitle(item);
	const tagText = item.tags?.length ? `，参考标签：${item.tags.join('、')}` : '';
	const imageText = images.length ? `，参考已上传的${images.length}张素材` : '';
	const base = item.promptTemplate?.includes('{{prompt}}')
		? item.promptTemplate.replace(/{{\s*prompt\s*}}/g, demand)
		: `使用「${templateTitle(item)}」模板生成内容${tagText}。需求：${demand}`;
	return `${base}${imageText}`;
}

function parseTemplateMaterialSchema(item: TemplateCard): MaterialRequirement {
	const fallbackRequired = !!item.requiresImage || templateTaskType(item) === 'image_gen' && ['portrait', 'photo', 'sport'].includes(item.variant);
	const fallback = { required: fallbackRequired, min: fallbackRequired ? 1 : 0, max: fallbackRequired ? 3 : 0, label: '参考素材' };
	const text = (item.materialSchema || '').trim();
	if (!text) return fallback;
	try {
		const raw = JSON.parse(text);
		const rule = resolveMaterialRule(raw);
		if (!rule) return fallback;
		const min = materialCount(rule.min ?? rule.minimum ?? rule.minItems ?? rule.minLen ?? rule.minCount);
		const max = materialCount(rule.max ?? rule.maximum ?? rule.maxItems ?? rule.maxLen ?? rule.maxCount);
		const fixed = materialCount(rule.count ?? rule.length);
		const required = Boolean(rule.required) || min > 0 || fixed > 0;
		const nextMin = fixed || min || (required ? 1 : 0);
		const nextMax = fixed || max || (nextMin > 0 ? Math.max(nextMin, fallback.max || nextMin) : fallback.max);
		return {
			required,
			min: nextMin,
			max: nextMax > 0 && nextMax < nextMin ? nextMin : nextMax,
			label: typeof rule.label === 'string' && rule.label.trim() ? rule.label.trim() : fallback.label,
		};
	} catch (e) {
		return fallback;
	}
}

function resolveMaterialRule(raw: any): Record<string, any> | null {
	if (!raw || typeof raw !== 'object') return null;
	if (raw.materials && typeof raw.materials === 'object') return resolveMaterialRule(raw.materials);
	if (raw.assetIds && typeof raw.assetIds === 'object') {
		return { ...raw.assetIds, required: raw.assetIds.required ?? requiredField(raw, 'assetIds') };
	}
	if (raw.properties && typeof raw.properties === 'object') {
		const key = ['assetIds', 'assetId', 'materials'].find(item => raw.properties[item]);
		if (key && typeof raw.properties[key] === 'object') {
			return { ...raw.properties[key], required: raw.properties[key].required ?? requiredField(raw, key) };
		}
	}
	if (Array.isArray(raw.slots)) return resolveMaterialSlots(raw);
	return raw;
}

function resolveMaterialSlots(raw: Record<string, any>): Record<string, any> {
	const slots = Array.isArray(raw.slots) ? raw.slots : [];
	const requiredSlots = slots.filter(item => item?.required).length;
	const slotMax = slots.reduce((sum, item) => sum + (materialCount(item?.max ?? item?.maxItems ?? item?.maxCount ?? item?.count) || 1), 0);
	return {
		...raw,
		required: Boolean(raw.required) || requiredSlots > 0,
		min: materialCount(raw.min ?? raw.minItems ?? raw.minCount) || requiredSlots,
		max: materialCount(raw.max ?? raw.maxItems ?? raw.maxCount) || slotMax,
	};
}

function requiredField(raw: any, key: string) {
	return Array.isArray(raw?.required) && raw.required.includes(key);
}

function materialCount(value: any) {
	const count = Number(value || 0);
	if (!Number.isFinite(count) || count <= 0) return 0;
	return Math.floor(count);
}

function templateNeedsImage(item: TemplateCard) {
	const requirement = parseTemplateMaterialSchema(item);
	return requirement.required || requirement.min > 0;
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

function chooseTemplateAssets(item: TemplateCard) {
	const requirement = parseTemplateMaterialSchema(item);
	const count = requirement.max > 0 ? Math.min(requirement.max, 9) : 3;
	uni.chooseImage({
		count,
		sizeType: ['compressed'],
		sourceType: ['album', 'camera'],
		success: async (res) => {
			const images = resolveChosenImages(res, `${item.key || 'template'}-asset.jpg`);
			if (!images.length) {
				uni.showToast({ title: '图片读取失败，请重试', icon: 'none' });
				return;
			}
			if (images.length < requirement.min) {
				uni.showToast({ title: `至少选择${requirement.min}张${requirement.label}`, icon: 'none' });
				return;
			}
			await submitTemplateWithAssets(item, images);
		},
	});
}

async function submitTemplateWithAssets(item: TemplateCard, images: ChosenImage[]) {
	if (!item.key) {
		goTemplateGenerate(item, 0, images);
		return;
	}
	const defaultPrompt = templateTitle(item);
	try {
		uni.showLoading({ title: '素材上传中...' });
		const assetIds = await uploadTemplateAssets(item, images);
		const { taskId } = await apiUseTemplate(item.key, { prompt: defaultPrompt, assetIds });
		uni.hideLoading();
		goTemplateGenerate(item, taskId, images);
	} catch (e) {
		uni.hideLoading();
		goTemplateGenerate(item, 0, images);
	}
}

async function uploadTemplateAssets(item: TemplateCard, images: ChosenImage[]) {
	const ids: number[] = [];
	for (let index = 0; index < images.length; index += 1) {
		const image = images[index];
		const upload = await uploadAssetFile({
			path: image.path,
			name: image.name || `${item.key || 'template'}-${index + 1}.jpg`,
			assetType: 'image',
			mimeType: 'image/jpeg',
			sizeBytes: image.size || undefined,
		});
		const asset = await apiCompleteUpload({
			assetType: 'image',
			url: upload.url,
			title: image.name || `${templateTitle(item)}参考图${index + 1}`,
			mimeType: upload.mimeType || 'image/jpeg',
			sizeBytes: upload.sizeBytes || image.size || undefined,
		});
		ids.push(asset.id);
	}
	return ids;
}

async function useTemplate(item: TemplateCard) {
	if (!item.key) {
		goTemplateGenerate(item);
		return;
	}
	const defaultPrompt = templateTitle(item);
	try {
		uni.showLoading({ title: '创建中...' });
		const { taskId } = await apiUseTemplate(item.key, { prompt: defaultPrompt });
		uni.hideLoading();
		goTemplateGenerate(item, taskId);
	} catch (e) {
		uni.hideLoading();
		goTemplateGenerate(item);
	}
}

function goTemplateGenerate(item: TemplateCard, taskId = 0, images: ChosenImage[] = []) {
	const type = templateTaskType(item);
	const prompt = templatePrompt(item, images);
	const taskQuery = taskId > 0 ? `&taskId=${taskId}` : '';
	const toolQuery = item.key ? `&toolCode=${encodeURIComponent(`template:${item.key}`)}` : '';
	uni.navigateTo({
		url: `/pages/generate/generate?type=${type}${taskQuery}${toolQuery}${buildAssetQuery(images)}&prompt=${encodeURIComponent(prompt)}`,
	});
}
</script>

<template>
	<view class="template-detail" :style="pageStyle">
		<view class="detail-shell">
			<view class="grabber"></view>
			<view class="detail-top">
				<view class="home-hit" @tap="goHome"><view class="home-icon"><view></view></view></view>
				<text class="top-title">相似推荐</text>
				<view class="vip-hit" @tap="goVip"><view class="vip-crown"></view><text>VIP</text></view>
			</view>

			<scroll-view class="detail-scroll" scroll-y enhanced :show-scrollbar="false" :scroll-anchoring="true">
				<view class="hero-poster" :class="[card.tone, card.variant]">
					<view class="poster-backdrop"></view>
					<view class="poster-product"><view class="product-core"></view></view>
					<view class="poster-copy">
						<text class="poster-eyebrow">New Products</text>
						<text class="poster-title">{{ displayTitle }}</text>
						<text class="poster-pill">前100名下单立减30元</text>
					</view>
					<view class="poster-feature one"><text>超轻机身设计</text><text>持久使用不费力</text></view>
					<view class="poster-feature two"><text>双层防烫喷嘴</text><text>安心造型 无惧高温</text></view>
					<view class="poster-feature three"><text>高速数码电机</text><text>快速干发 节省时间</text></view>
					<view v-if="card.free" class="free-tag"><text>免费</text></view>
					<view v-if="card.vipOnly" class="vip-tag"><text>VIP</text></view>
					<view class="poster-bottom"><text>限时活动 下单立减50元</text></view>
				</view>
				<text class="resolution">{{ resolutionText }}</text>

				<view class="section-title"><text>相似推荐</text></view>
				<view class="similar-grid">
					<view v-for="item in similarTemplates" :key="item.key || item.title" class="similar-card" :class="[item.tone, item.variant]" @tap="openSimilar(item)">
						<view v-if="item.free" class="mini-free"><text>免费</text></view>
						<view class="mini-product"></view>
						<text class="mini-title">{{ templateTitle(item) }}</text>
					</view>
				</view>
				<view class="bottom-space"></view>
			</scroll-view>
		</view>

		<view class="bottom-bar">
			<view class="fav-hit" :class="{ active: favorite }" @tap="toggleFavorite"><view class="star-icon"></view></view>
			<view class="start-btn" :class="{ loading: downloadOpen }" @tap="startDesign"><view class="start-shine"></view><text>{{ actionText }}</text></view>
		</view>

		<view v-if="downloadOpen" class="download-mask" @touchmove.stop.prevent @tap.stop @touchend.stop.prevent>
			<view class="download-card" @tap.stop @touchend.stop>
				<view class="download-ring"><view class="download-fill"></view><text>{{ downloadProgress }}%</text></view>
				<text class="download-title">模板下载中...</text>
				<text class="download-sub">正在准备高清设计画布</text>
				<view class="download-cancel" @tap.stop="cancelDownload" @touchend.stop.prevent="cancelDownload"><text>取消</text></view>
			</view>
		</view>
	</view>
</template>

<style lang="scss" scoped>
.template-detail {
	height: 100vh;
	background: #f2f3f5;
	overflow: hidden;
	color: #20242b;
}

.detail-shell {
	height: 100vh;
	padding-top: calc(var(--status-bar-height) + 18rpx);
	border-radius: 24rpx 24rpx 0 0;
	background: #fff;
	box-sizing: border-box;
	overflow: hidden;
}

.grabber {
	width: 72rpx;
	height: 8rpx;
	border-radius: 8rpx;
	background: #e6e7eb;
	margin: 0 auto 22rpx;
}

.detail-top {
	position: relative;
	height: 72rpx;
	display: flex;
	align-items: center;
	justify-content: center;
	padding: 0 28rpx;
	box-sizing: border-box;
}

.top-title {
	font-size: 34rpx;
	font-weight: 800;
	color: #d7d9df;
}

.home-hit,
.vip-hit {
	position: absolute;
	top: 0;
	height: 72rpx;
	display: flex;
	align-items: center;
	justify-content: center;
}

.home-hit {
	left: 28rpx;
	width: 62rpx;
}

.home-icon {
	position: relative;
	width: 38rpx;
	height: 36rpx;
	color: #20242b;
}

.home-icon::before {
	content: '';
	position: absolute;
	left: 4rpx;
	top: 0;
	width: 28rpx;
	height: 28rpx;
	border-radius: 6rpx 6rpx 3rpx 3rpx;
	background: currentColor;
	transform: rotate(45deg);
}

.home-icon view {
	position: absolute;
	left: 7rpx;
	bottom: 0;
	width: 24rpx;
	height: 24rpx;
	border-radius: 5rpx;
	background: currentColor;
}

.vip-hit {
	right: 28rpx;
	width: 76rpx;
	flex-direction: column;
}

.vip-hit text {
	margin-top: -8rpx;
	height: 28rpx;
	line-height: 28rpx;
	padding: 0 10rpx;
	border-radius: 14rpx;
	background: #8d4d35;
	font-size: 18rpx;
	font-weight: 900;
	color: #fff;
}

.vip-crown {
	position: relative;
	width: 42rpx;
	height: 28rpx;
	border-radius: 8rpx 8rpx 12rpx 12rpx;
	background: #f1c9b8;
	border: 3rpx solid #b98673;
	box-sizing: border-box;
}

.vip-crown::before,
.vip-crown::after {
	content: '';
	position: absolute;
	top: -12rpx;
	width: 20rpx;
	height: 20rpx;
	border-radius: 5rpx;
	background: #f1c9b8;
	border-top: 3rpx solid #b98673;
	border-left: 3rpx solid #b98673;
	box-sizing: border-box;
	transform: rotate(45deg);
}

.vip-crown::before { left: 1rpx; }
.vip-crown::after { right: 1rpx; }

.detail-scroll {
	height: calc(100vh - var(--status-bar-height) - 120rpx);
	box-sizing: border-box;
}

.hero-poster {
	position: relative;
	width: 480rpx;
	height: 704rpx;
	margin: 52rpx auto 0;
	border-radius: 12rpx;
	background: linear-gradient(180deg, #eaf4ff, #f8fbff);
	overflow: hidden;
	box-shadow: 0 12rpx 34rpx rgba(32, 36, 43, 0.08);
}

.poster-backdrop,
.poster-product,
.poster-copy,
.poster-feature,
.poster-bottom,
.free-tag,
.vip-tag {
	position: absolute;
	z-index: 2;
}

.poster-backdrop {
	inset: 0;
	z-index: 0;
	background:
		radial-gradient(circle at 82% 18%, rgba(255,255,255,.9) 0 92rpx, transparent 93rpx),
		linear-gradient(135deg, rgba(255,255,255,.2), rgba(255,255,255,.7));
}

.poster-copy {
	left: 46rpx;
	top: 58rpx;
	right: 46rpx;
	display: flex;
	flex-direction: column;
	align-items: center;
}

.poster-eyebrow {
	font-size: 22rpx;
	letter-spacing: 8rpx;
	color: rgba(255,255,255,.72);
}

.poster-title {
	margin-top: 20rpx;
	font-size: 39rpx;
	line-height: 1.18;
	font-weight: 900;
	text-align: center;
	white-space: pre-line;
	color: #fff;
}

.poster-pill {
	margin-top: 20rpx;
	height: 38rpx;
	line-height: 36rpx;
	padding: 0 26rpx;
	border-radius: 22rpx;
	border: 2rpx solid rgba(36, 70, 43, 0.72);
	font-size: 22rpx;
	color: #2c5031;
	background: rgba(255,255,255,.18);
}

.poster-product {
	left: 170rpx;
	top: 246rpx;
	width: 162rpx;
	height: 258rpx;
}

.product-core {
	position: absolute;
	inset: 0;
}

.poster-feature {
	left: 42rpx;
	width: 172rpx;
	min-height: 58rpx;
	padding: 12rpx 16rpx;
	border-radius: 8rpx;
	background: rgba(255,255,255,.72);
	box-sizing: border-box;
}

.poster-feature.one { top: 262rpx; }
.poster-feature.two { top: 340rpx; }
.poster-feature.three { top: 418rpx; }
.poster-feature text {
	display: block;
	font-size: 18rpx;
	line-height: 1.25;
	font-weight: 800;
	color: #4d5b65;
}
.poster-feature text + text {
	margin-top: 3rpx;
	font-size: 16rpx;
	font-weight: 500;
	color: #7f8a94;
}

.poster-bottom {
	left: 102rpx;
	right: 102rpx;
	bottom: 74rpx;
	height: 42rpx;
	border-radius: 22rpx;
	background: #555b66;
	display: flex;
	align-items: center;
	justify-content: center;
}

.poster-bottom text {
	font-size: 19rpx;
	font-weight: 800;
	color: #fff;
}

.free-tag,
.vip-tag {
	left: 14rpx;
	top: 14rpx;
	height: 34rpx;
	line-height: 34rpx;
	padding: 0 12rpx;
	border-radius: 10rpx;
	background: rgba(0,0,0,.5);
	font-size: 20rpx;
	font-weight: 800;
	color: #fff;
}

.vip-tag {
	left: auto;
	right: 14rpx;
	background: #2f1c10;
}

.dryer .poster-copy {
	align-items: flex-start;
	top: 228rpx;
	left: 44rpx;
	right: auto;
}

.dryer .poster-eyebrow,
.dryer .poster-title,
.dryer .poster-pill {
	display: none;
}

.dryer .poster-product {
	left: 210rpx;
	top: 90rpx;
	width: 210rpx;
	height: 386rpx;
}

.dryer .product-core::before {
	content: '';
	position: absolute;
	left: 10rpx;
	top: 20rpx;
	width: 190rpx;
	height: 142rpx;
	border-radius: 80rpx 92rpx 76rpx 80rpx;
	background: linear-gradient(90deg, #f3b8b7, #ffd7dd 52%, #f1a9ae);
	box-shadow: 30rpx 18rpx 0 rgba(255,255,255,.42);
}

.dryer .product-core::after {
	content: '';
	position: absolute;
	left: 108rpx;
	top: 132rpx;
	width: 46rpx;
	height: 232rpx;
	border-radius: 24rpx;
	background: linear-gradient(180deg, #ffdbe1, #f3b2b4);
	box-shadow: inset -9rpx 0 0 rgba(215,117,122,.35);
}

.dryer::before {
	content: '';
	position: absolute;
	left: 104rpx;
	top: 104rpx;
	width: 152rpx;
	height: 152rpx;
	border-radius: 50%;
	background: rgba(255,255,255,.8);
}

.dryer::after {
	content: '';
	position: absolute;
	left: 238rpx;
	top: 121rpx;
	width: 82rpx;
	height: 82rpx;
	border-radius: 50%;
	background: repeating-radial-gradient(circle, #ccb1af 0 3rpx, #f6d4d6 4rpx 8rpx);
	z-index: 3;
}

.mist {
	background: linear-gradient(135deg, #eaf6ff 0%, #fff5f8 100%);
}

.green {
	background: linear-gradient(180deg, #9db88d, #d7e5cd);
}
.green .poster-product {
	left: 170rpx;
	top: 300rpx;
	width: 145rpx;
	height: 250rpx;
}
.green .product-core::before {
	content: '';
	position: absolute;
	left: 28rpx;
	top: 42rpx;
	width: 90rpx;
	height: 142rpx;
	border-radius: 45rpx 45rpx 18rpx 18rpx;
	background: linear-gradient(90deg, #f6efe2, #c99b68 30%, #fff7e9 58%, #9a5f3d);
	box-shadow: 0 -30rpx 0 -8rpx #7b4a34;
}
.green .poster-backdrop::after {
	content: '';
	position: absolute;
	right: 62rpx;
	top: 210rpx;
	width: 4rpx;
	height: 230rpx;
	border-radius: 4rpx;
	background: #6b8d54;
	transform: rotate(21deg);
	box-shadow: 24rpx 34rpx 0 -1rpx #7ea263, -32rpx 70rpx 0 -1rpx #86a96b;
}

.violet {
	background: linear-gradient(135deg, #e8e7ff, #b6afff);
}
.violet .poster-product::before,
.violet .poster-product::after,
.earbuds .mini-product::before,
.earbuds .mini-product::after {
	content: '';
	position: absolute;
	width: 54rpx;
	height: 92rpx;
	border-radius: 34rpx 34rpx 18rpx 18rpx;
	background: linear-gradient(180deg, #fff, #d5d8ff);
}
.violet .poster-product::before { left: 18rpx; top: 56rpx; transform: rotate(-22deg); }
.violet .poster-product::after { right: 22rpx; top: 20rpx; transform: rotate(24deg); }

.red {
	background: linear-gradient(180deg, #c80508, #ffe257);
}
.red .poster-title { color: #ffe96a; }
.red .poster-product { display: none; }
.red .poster-feature { display: none; }
.red .poster-bottom { background: #fbf1d3; }
.red .poster-bottom text { color: #b40000; }

.mint { background: linear-gradient(180deg, #e7f4e7, #f9fff8); }
.dark { background: linear-gradient(180deg, #111827, #0f5138); }
.dark .poster-title { color: #e7fff5; }
.lavender { background: linear-gradient(180deg, #d9d0ff, #eef1ff); }
.paper { background: repeating-linear-gradient(0deg, #fff 0 34rpx, #f0f1f3 35rpx 37rpx); }
.white { background: #fff; }

.resolution {
	display: block;
	margin-top: 18rpx;
	font-size: 26rpx;
	line-height: 40rpx;
	text-align: center;
	color: #20242b;
}

.section-title {
	margin: 82rpx 28rpx 0;
	font-size: 34rpx;
	font-weight: 700;
	color: #20242b;
}

.similar-grid {
	margin: 24rpx 28rpx 0;
	display: grid;
	grid-template-columns: repeat(3, 1fr);
	gap: 18rpx;
}

.similar-card {
	position: relative;
	height: 230rpx;
	border-radius: 12rpx;
	overflow: hidden;
	padding: 20rpx 12rpx;
	box-sizing: border-box;
	background: #f4f5f8;
}

.mini-title {
	position: relative;
	z-index: 2;
	display: block;
	font-size: 24rpx;
	line-height: 1.15;
	font-weight: 900;
	color: #34403a;
	white-space: pre-line;
}

.mini-product {
	position: absolute;
	right: 12rpx;
	bottom: 14rpx;
	width: 72rpx;
	height: 112rpx;
	border-radius: 20rpx;
	background: rgba(255,255,255,.72);
}

.mini-free {
	position: absolute;
	left: 10rpx;
	top: 10rpx;
	z-index: 3;
	height: 32rpx;
	line-height: 32rpx;
	padding: 0 10rpx;
	border-radius: 9rpx;
	background: rgba(0,0,0,.45);
	font-size: 19rpx;
	font-weight: 800;
	color: #fff;
}

.bottom-space {
	height: 176rpx;
}

.bottom-bar {
	position: fixed;
	left: 0;
	right: 0;
	bottom: 0;
	z-index: 30;
	height: calc(124rpx + env(safe-area-inset-bottom));
	padding: 14rpx 28rpx calc(18rpx + env(safe-area-inset-bottom));
	background: rgba(255,255,255,.96);
	display: flex;
	align-items: center;
	gap: 20rpx;
	box-sizing: border-box;
}

.fav-hit {
	width: 88rpx;
	height: 92rpx;
	border-radius: 28rpx;
	background: #f8f9fb;
	display: flex;
	align-items: center;
	justify-content: center;
	color: #20242b;
	flex-shrink: 0;
}

.fav-hit.active {
	color: #635cff;
}

.star-icon {
	position: relative;
	width: 50rpx;
	height: 48rpx;
}

.star-icon::before,
.star-icon::after {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.star-icon::before {
	left: 9rpx;
	top: 4rpx;
	width: 31rpx;
	height: 31rpx;
	border-left: 6rpx solid currentColor;
	border-top: 6rpx solid currentColor;
	border-radius: 7rpx 5rpx 4rpx 5rpx;
	transform: rotate(45deg) skew(-8deg, -8deg);
}

.star-icon::after {
	left: 7rpx;
	top: 18rpx;
	width: 36rpx;
	height: 24rpx;
	border-left: 6rpx solid currentColor;
	border-right: 6rpx solid currentColor;
	border-bottom: 6rpx solid currentColor;
	border-radius: 4rpx 4rpx 12rpx 12rpx;
	transform: perspective(50rpx) rotateX(22deg);
}

.start-btn {
	flex: 1;
	height: 92rpx;
	border-radius: 22rpx;
	background: linear-gradient(90deg, #6f67ff 0%, #6158ff 52%, #7169ff 100%);
	display: flex;
	align-items: center;
	justify-content: center;
	transition: opacity .12s ease;
	position: relative;
	overflow: hidden;
	box-shadow: 0 12rpx 26rpx rgba(99, 92, 255, 0.18);
}

.start-btn.loading {
	opacity: .72;
}

.start-shine {
	position: absolute;
	left: -80rpx;
	top: -20rpx;
	width: 150rpx;
	height: 140rpx;
	background: linear-gradient(90deg, rgba(255,255,255,0), rgba(255,255,255,.28), rgba(255,255,255,0));
	transform: rotate(18deg);
}

.start-btn text {
	font-size: 34rpx;
	font-weight: 800;
	color: #fff;
	position: relative;
	z-index: 2;
}

.download-mask {
	position: fixed;
	left: 0;
	right: 0;
	top: 0;
	bottom: 0;
	z-index: 80;
	background: rgba(0,0,0,.42);
	display: flex;
	align-items: center;
	justify-content: center;
	touch-action: none;
}

.download-card {
	width: 380rpx;
	min-height: 340rpx;
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	color: #fff;
}

.download-ring {
	position: relative;
	width: 138rpx;
	height: 138rpx;
	border-radius: 50%;
	border: 12rpx solid #fff;
	display: flex;
	align-items: center;
	justify-content: center;
	box-sizing: border-box;
	overflow: hidden;
	background: rgba(255, 255, 255, 0.08);
}

.download-fill {
	position: absolute;
	left: 26rpx;
	right: 26rpx;
	bottom: 24rpx;
	height: 42rpx;
	border-radius: 42rpx 42rpx 26rpx 26rpx;
	background: rgba(255, 255, 255, 0.18);
}

.download-ring text {
	position: relative;
	z-index: 2;
	font-size: 30rpx;
	font-weight: 600;
}

.download-title {
	margin-top: 30rpx;
	font-size: 34rpx;
	font-weight: 800;
}

.download-sub {
	margin-top: 12rpx;
	font-size: 24rpx;
	color: rgba(255, 255, 255, 0.82);
}

.download-cancel {
	margin-top: 28rpx;
	width: 144rpx;
	height: 66rpx;
	border-radius: 36rpx;
	border: 3rpx solid #fff;
	display: flex;
	align-items: center;
	justify-content: center;
}

.download-cancel text {
	font-size: 27rpx;
	font-weight: 600;
}
</style>
