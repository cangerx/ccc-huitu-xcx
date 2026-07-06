<script setup lang="ts">
import { computed, ref } from 'vue';
import { onLoad } from '@dcloudio/uni-app';
import {
	apiAddFavorite,
	apiDeleteAsset,
	apiDeleteFavorite,
	apiGetAssets,
	apiGetAsset,
	type AssetType,
	type UserAsset,
} from '@/api/assets';

const assetId = ref(0);
const loading = ref(false);
const asset = ref<UserAsset | null>(null);
const suiteAssets = ref<UserAsset[]>([]);

const typeLabelMap: Record<AssetType, string> = {
	text: '文案',
	image: '图片',
	video: '视频',
	audio: '音频',
	file: '文件',
};

const typeLabel = computed(() => (asset.value ? typeLabelMap[asset.value.assetType] || '作品' : '作品'));
const metadata = computed(() => {
	if (!asset.value?.metadata) return {};
	try {
		return JSON.parse(asset.value.metadata) as Record<string, any>;
	} catch {
		return {};
	}
});
const sourceLabel = computed(() => {
	if (asset.value?.sourceType === 'ai_task') return 'AI 任务';
	if (asset.value?.sourceType === 'ai_task_suite') return 'AI 套图';
	if (asset.value?.sourceType === 'upload') return '上传文件';
	return asset.value?.sourceType || '来源';
});
const assetMimeType = computed(() => {
	const mime = metadata.value.mimeType || metadata.value.mime || '';
	if (mime) return mime;
	if (asset.value?.assetType === 'video') return 'video/mp4';
	if (asset.value?.assetType === 'image') return 'image/jpeg';
	return 'text/plain';
});
const sourceTaskId = computed(() => {
	if (typeof metadata.value.taskId === 'number') return metadata.value.taskId;
	const parsed = Number(metadata.value.taskId || 0);
	if (parsed > 0) return parsed;
	if (asset.value?.sourceType === 'ai_task') return asset.value.sourceId;
	if (asset.value?.sourceType === 'ai_task_suite') return Math.floor((asset.value.sourceId || 0) / 1000);
	return 0;
});
const isSuiteAsset = computed(() => asset.value?.sourceType === 'ai_task_suite' || suiteAssets.value.length > 1);
const orderedSuiteAssets = computed(() => {
	return [...suiteAssets.value].sort((a, b) => suiteIndex(a) - suiteIndex(b));
});
const currentSuiteIndex = computed(() => {
	const currentId = asset.value?.id || 0;
	const found = orderedSuiteAssets.value.findIndex(item => item.id === currentId);
	return found >= 0 ? found + 1 : 0;
});

onLoad((query) => {
	assetId.value = Number(query?.id || 0);
	loadAsset();
});

async function loadAsset() {
	if (!assetId.value) return;
	loading.value = true;
	try {
		asset.value = await apiGetAsset(assetId.value);
		await loadSuiteAssets();
	} finally {
		loading.value = false;
	}
}

async function loadSuiteAssets() {
	suiteAssets.value = [];
	const taskId = sourceTaskId.value;
	if (!taskId) return;
	const res = await apiGetAssets(1, 50, 'image', taskId);
	suiteAssets.value = res.records;
}

function previewAsset() {
	const current = asset.value;
	if (!current?.url) return;
	if (current.assetType === 'image') {
		const urls = orderedSuiteAssets.value.length > 1
			? orderedSuiteAssets.value.map(item => item.url).filter(Boolean)
			: [current.url];
		uni.previewImage({ urls, current: current.url });
		return;
	}
	uni.setClipboardData({ data: current.url });
}

function openSuiteAsset(item: UserAsset) {
	if (!item.id || item.id === asset.value?.id) return;
	assetId.value = item.id;
	loadAsset();
}

function copyAsset() {
	if (!asset.value?.url) return;
	uni.setClipboardData({
		data: asset.value.url,
		success: () => uni.showToast({ title: '已复制', icon: 'none' }),
	});
}

function saveImage() {
	const current = asset.value;
	if (!current?.url || current.assetType !== 'image') return;
	saveImageURL(current.url, '已保存到相册');
}

async function saveSuiteImages() {
	const urls = orderedSuiteAssets.value.map(item => item.url).filter(Boolean);
	if (!urls.length) return;
	uni.showLoading({ title: '保存整套中...' });
	const failed: string[] = [];
	for (const url of urls) {
		try {
			await saveImageURL(url, '', true);
		} catch {
			failed.push(url);
		}
	}
	uni.hideLoading();
	if (failed.length) {
		uni.setClipboardData({
			data: failed.join('\n'),
			success: () => uni.showToast({ title: `已保存${urls.length - failed.length}张，失败地址已复制`, icon: 'none' }),
		});
		return;
	}
	uni.showToast({ title: `已保存${urls.length}张`, icon: 'success' });
}

function saveImageURL(url: string, successText = '已保存到相册', silent = false) {
	return new Promise<void>((resolve, reject) => {
		const fail = (err?: any) => {
			if (silent) {
				reject(err || new Error('保存失败'));
				return;
			}
			uni.setClipboardData({
				data: url,
				success: () => uni.showToast({ title: '保存失败，已复制地址', icon: 'none' }),
			});
			reject(err || new Error('保存失败'));
		};
		uni.downloadFile({
			url,
			success: (download) => {
				if (download.statusCode < 200 || download.statusCode >= 300 || !download.tempFilePath) {
					fail();
					return;
				}
				uni.saveImageToPhotosAlbum({
					filePath: download.tempFilePath,
					success: () => {
						if (!silent && successText) {
							uni.showToast({ title: successText, icon: 'success' });
						}
						resolve();
					},
					fail,
				});
			},
			fail,
		});
	});
}

function previewSuite() {
	const urls = orderedSuiteAssets.value.map(item => item.url).filter(Boolean);
	if (!urls.length) return;
	uni.previewImage({
		urls,
		current: asset.value?.url || urls[0],
	});
}

function copySuiteURLs() {
	const urls = orderedSuiteAssets.value.map(item => item.url).filter(Boolean);
	if (!urls.length) return;
	uni.setClipboardData({
		data: urls.join('\n'),
		success: () => uni.showToast({ title: '已复制整套地址', icon: 'none' }),
	});
}

function suiteItemLabel(item: UserAsset, index: number) {
	if (item.metadata) {
		try {
			const meta = JSON.parse(item.metadata) as Record<string, any>;
			if (meta.suiteLabel) return String(meta.suiteLabel);
		} catch {}
	}
	return `第${index + 1}张`;
}

function suiteThumbClass(item: UserAsset) {
	return item.id === asset.value?.id ? 'active' : '';
}

function suiteCountText() {
	if (!isSuiteAsset.value) return '';
	if (currentSuiteIndex.value > 0) {
		return `${currentSuiteIndex.value}/${orderedSuiteAssets.value.length}`;
	}
	return `${orderedSuiteAssets.value.length}张`;
}

function recreateWithReference() {
	const current = asset.value;
	if (!current?.url || current.assetType !== 'image') return;
	const name = current.title || `asset-${current.id}.jpg`;
	const prompt = `参考作品「${current.title || `#${current.id}`}」继续创作，保留主体风格、构图和商业设计质感，生成一版可直接用于投放的新图`;
	uni.navigateTo({
		url: `/pages/generate/generate?type=image_gen&toolCode=image_edit&assetPath=${encodeURIComponent(current.url)}&assetName=${encodeURIComponent(name)}&assetMime=${encodeURIComponent(assetMimeType.value)}&assetSize=0&prompt=${encodeURIComponent(prompt)}`,
	});
}

async function toggleFavorite() {
	const current = asset.value;
	if (!current) return;
	if (current.favoriteId) {
		await apiDeleteFavorite(current.favoriteId);
		current.favoriteId = 0;
		uni.showToast({ title: '已取消收藏', icon: 'none' });
		return;
	}
	const fav = await apiAddFavorite(current.id);
	current.favoriteId = fav.id;
	uni.showToast({ title: '已收藏', icon: 'none' });
}

function removeAsset() {
	const current = asset.value;
	if (!current) return;
	uni.showModal({
		title: '删除作品',
		content: '删除后不会影响历史任务，确定删除吗？',
		success: async (res) => {
			if (!res.confirm) return;
			await apiDeleteAsset(current.id);
			uni.showToast({ title: '已删除', icon: 'none' });
			setTimeout(() => uni.navigateBack(), 300);
		},
	});
}

function suiteIndex(item: UserAsset) {
	if (item.metadata) {
		try {
			const meta = JSON.parse(item.metadata) as Record<string, any>;
			const index = Number(meta.suiteIndex || 0);
			if (index > 0) return index;
		} catch {}
	}
	if (item.sourceType === 'ai_task_suite') {
		const index = Number(item.sourceId || 0) % 1000;
		if (index > 0) return index;
	}
	return 1;
}
</script>

<template>
	<view class="page">
		<xcx-nav show-back title="作品详情" />

		<view v-if="loading" class="state"><text>加载中...</text></view>
		<view v-else-if="!asset" class="state"><text>作品不存在或已删除</text></view>

		<view v-else class="content">
			<view class="preview-card">
				<image v-if="asset.assetType === 'image'" class="preview-media" :src="asset.url" mode="aspectFit" @click="previewAsset" />
				<video
					v-else-if="asset.assetType === 'video'"
					class="preview-media"
					:src="asset.url"
					controls
					:show-center-play-btn="false"
					:enable-progress-gesture="false"
					:show-fullscreen-btn="true"
				/>
				<scroll-view v-else class="text-box" scroll-y>
					<text>{{ asset.url }}</text>
				</scroll-view>
			</view>

			<view class="info-card">
				<view class="title-row">
					<text class="title">{{ asset.title || `作品 #${asset.id}` }}</text>
					<text class="type">{{ typeLabel }}</text>
				</view>
				<view class="meta-row">
					<text class="meta-label">来源</text>
					<text class="meta-value">{{ sourceLabel }} #{{ asset.sourceId }}</text>
				</view>
				<view class="meta-row">
					<text class="meta-label">创建时间</text>
					<text class="meta-value">{{ asset.createdAt }}</text>
				</view>
				<view v-if="metadata.mimeType" class="meta-row">
					<text class="meta-label">文件类型</text>
					<text class="meta-value">{{ metadata.mimeType }}</text>
				</view>
				<view v-if="metadata.width || metadata.height" class="meta-row">
					<text class="meta-label">尺寸</text>
					<text class="meta-value">{{ metadata.width || '-' }} x {{ metadata.height || '-' }}</text>
				</view>
			</view>

			<view v-if="isSuiteAsset" class="suite-card">
				<view class="suite-head">
					<text class="suite-title">同套图</text>
					<text class="suite-count">{{ suiteCountText() }}</text>
				</view>
				<scroll-view class="suite-scroll" scroll-x :show-scrollbar="false">
					<view class="suite-strip">
						<view
							v-for="(item, index) in orderedSuiteAssets"
							:key="item.id"
							class="suite-thumb"
							:class="suiteThumbClass(item)"
							@click="openSuiteAsset(item)"
						>
							<image class="suite-image" :src="item.thumbUrl || item.url" mode="aspectFill" />
							<text class="suite-index">{{ index + 1 }}</text>
							<text class="suite-label">{{ suiteItemLabel(item, index) }}</text>
						</view>
					</view>
				</scroll-view>
				<view class="suite-actions">
					<button class="suite-btn primary" @click="previewSuite">预览整套</button>
					<button class="suite-btn secondary" @click="saveSuiteImages">保存整套</button>
					<button class="suite-btn secondary" @click="copySuiteURLs">复制整套</button>
				</view>
			</view>

			<view class="actions">
				<button v-if="asset.assetType === 'image'" class="btn primary" @click="recreateWithReference">参考再创作</button>
				<button v-if="asset.assetType === 'image'" class="btn secondary" @click="saveImage">保存图片</button>
				<button class="btn secondary" @click="copyAsset">复制地址</button>
				<button class="btn secondary" @click="toggleFavorite">{{ asset.favoriteId ? '取消收藏' : '收藏' }}</button>
				<button class="btn danger" @click="removeAsset">删除</button>
			</view>
		</view>
	</view>
</template>

<style lang="scss" scoped>
.page {
	min-height: 100vh;
	background: #f6f7fb;
	padding: 0 28rpx 48rpx;
	box-sizing: border-box;
}

.content {
	padding-top: 132rpx;
}

.state {
	margin-top: 180rpx;
	display: flex;
	justify-content: center;
	font-size: 28rpx;
	color: #8d8f96;
}

.preview-card,
.info-card,
.suite-card {
	background: #fff;
	border-radius: 18rpx;
	box-shadow: 0 8rpx 24rpx rgba(30, 35, 48, 0.04);
}

.preview-card {
	min-height: 420rpx;
	overflow: hidden;
	display: flex;
	align-items: center;
	justify-content: center;
}

.preview-media {
	width: 100%;
	height: 520rpx;
	background: #eef0f5;
}

.text-box {
	width: 100%;
	max-height: 520rpx;
	padding: 30rpx;
	box-sizing: border-box;
	font-size: 30rpx;
	line-height: 1.65;
	color: #20242b;
}

.info-card {
	margin-top: 24rpx;
	padding: 28rpx;
}

.title-row {
	display: flex;
	align-items: center;
	gap: 16rpx;
}

.title {
	flex: 1;
	font-size: 34rpx;
	font-weight: 800;
	color: #20242b;
}

.type {
	padding: 8rpx 16rpx;
	border-radius: 12rpx;
	background: #eef4ff;
	font-size: 22rpx;
	color: #2e6fce;
}

.meta-row {
	margin-top: 22rpx;
	display: flex;
	gap: 24rpx;
}

.meta-label {
	width: 132rpx;
	font-size: 26rpx;
	color: #8d8f96;
	flex-shrink: 0;
}

.meta-value {
	flex: 1;
	font-size: 26rpx;
	color: #343942;
	word-break: break-all;
}

.suite-card {
	margin-top: 24rpx;
	padding: 28rpx;
}

.suite-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 16rpx;
}

.suite-title {
	font-size: 30rpx;
	font-weight: 800;
	color: #20242b;
}

.suite-count {
	height: 42rpx;
	line-height: 42rpx;
	padding: 0 16rpx;
	border-radius: 12rpx;
	background: #f2f3f7;
	font-size: 23rpx;
	color: #606572;
}

.suite-scroll {
	margin-top: 20rpx;
	width: 100%;
	white-space: nowrap;
}

.suite-strip {
	display: inline-flex;
	gap: 16rpx;
	padding-bottom: 2rpx;
}

.suite-thumb {
	position: relative;
	width: 168rpx;
	height: 220rpx;
	border-radius: 18rpx;
	background: #eef0f5;
	overflow: hidden;
	border: 4rpx solid transparent;
	box-sizing: border-box;
	flex-shrink: 0;
}

.suite-thumb.active {
	border-color: #6258ff;
}

.suite-image {
	width: 100%;
	height: 100%;
	display: block;
}

.suite-index {
	position: absolute;
	left: 10rpx;
	top: 10rpx;
	width: 38rpx;
	height: 38rpx;
	line-height: 38rpx;
	border-radius: 50%;
	background: rgba(32, 36, 43, 0.72);
	text-align: center;
	font-size: 22rpx;
	font-weight: 800;
	color: #fff;
}

.suite-label {
	position: absolute;
	left: 10rpx;
	right: 10rpx;
	bottom: 10rpx;
	height: 40rpx;
	line-height: 40rpx;
	padding: 0 10rpx;
	border-radius: 12rpx;
	background: rgba(255, 255, 255, 0.92);
	font-size: 22rpx;
	font-weight: 800;
	color: #20242b;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
	box-sizing: border-box;
}

.suite-actions {
	margin-top: 22rpx;
	display: flex;
	gap: 14rpx;
}

.suite-btn {
	flex: 1;
	height: 74rpx;
	line-height: 74rpx;
	border-radius: 14rpx;
	font-size: 25rpx;
	font-weight: 800;
	border: none;
	padding: 0;
}

.suite-btn::after {
	border: none;
}

.actions {
	margin-top: 28rpx;
	display: flex;
	flex-wrap: wrap;
	gap: 16rpx;
}

.btn {
	flex: 1 0 30%;
	min-width: 210rpx;
	height: 84rpx;
	line-height: 84rpx;
	border-radius: 14rpx;
	font-size: 26rpx;
	border: none;
}

.btn::after {
	border: none;
}

.primary {
	background: #6258ff;
	color: #fff;
}

.secondary {
	background: #fff;
	color: #316fd7;
}

.danger {
	background: #fff0f0;
	color: #d84d4a;
}
</style>
