<script setup lang="ts">
import { computed, ref } from 'vue';
import { onShow } from '@dcloudio/uni-app';
import { apiAddFavorite, apiDeleteAsset, apiDeleteFavorite, apiGetAssets, type UserAsset } from '@/api/assets';

const loading = ref(false);
const records = ref<UserAsset[]>([]);
const total = ref(0);

const empty = computed(() => !loading.value && records.value.length === 0);

onShow(() => {
	loadAssets();
});

async function loadAssets() {
	loading.value = true;
	try {
		const res = await apiGetAssets(1, 50);
		records.value = res.records;
		total.value = res.total;
	} finally {
		loading.value = false;
	}
}

function refreshAssets() {
	loadAssets();
}

function goCreate() {
	uni.reLaunch({ url: '/pages/home/home' });
}

function goTemplates() {
	uni.reLaunch({ url: '/pages/templates/templates' });
}

function copyAsset(asset: UserAsset) {
	if (!asset.url) return;
	uni.setClipboardData({ data: asset.url });
}

function openAsset(asset: UserAsset) {
	uni.navigateTo({ url: `/pages/asset/detail?id=${asset.id}` });
}

function assetPreviewUrl(asset: UserAsset) {
	return asset.thumbUrl || asset.url;
}

function textExcerpt(value?: string) {
	const text = String(value || '').trim();
	if (!text) return '暂无文案内容';
	return text.length > 96 ? `${text.slice(0, 96)}...` : text;
}

async function toggleFavorite(asset: UserAsset) {
	if (asset.favoriteId) {
		await apiDeleteFavorite(asset.favoriteId);
		asset.favoriteId = 0;
		uni.showToast({ title: '已取消收藏', icon: 'none' });
		return;
	}
	const fav = await apiAddFavorite(asset.id);
	asset.favoriteId = fav.id;
	uni.showToast({ title: '已收藏', icon: 'none' });
}

function removeAsset(asset: UserAsset) {
	uni.showModal({
		title: '删除作品',
		content: '删除后不会影响任务记录，确定删除吗？',
		success: async (res) => {
			if (!res.confirm) return;
			await apiDeleteAsset(asset.id);
			records.value = records.value.filter(item => item.id !== asset.id);
			total.value = Math.max(0, total.value - 1);
			uni.showToast({ title: '已删除', icon: 'none' });
		},
	});
}

function typeLabel(type: string) {
	const map: Record<string, string> = {
		text: '文案',
		image: '图片',
		video: '视频',
		audio: '音频',
		file: '文件',
	};
	return map[type] || type;
}
</script>

<template>
	<view class="page">
		<xcx-nav show-back title="我的空间" />
		<view class="summary">
			<text class="summary-num">{{ total }}</text>
			<text class="summary-label">个作品</text>
		</view>

		<view v-if="loading" class="state"><view class="state-illu loading-illu"><view class="scan-line"></view></view><text class="state-title">加载中...</text></view>
		<view v-else-if="empty" class="state">
			<view class="state-illu empty-works-illu">
				<view class="work-card one"></view>
				<view class="work-card two"></view>
				<view class="work-pen"></view>
			</view>
			<text class="state-title">暂无作品</text>
			<text class="state-desc">完成一次 AI 生成后会自动保存到这里，也可以从模板开始快速创作。</text>
			<view class="state-actions">
				<button class="state-btn primary" @click="goCreate">去创作</button>
				<button class="state-btn secondary" @click="goTemplates">看模板</button>
				<button class="state-btn ghost" @click="refreshAssets">刷新</button>
			</view>
		</view>

		<view v-else class="list">
			<view v-for="asset in records" :key="asset.id" class="asset-card" @click="openAsset(asset)">
				<view class="asset-head">
					<text class="asset-title">{{ asset.title || `作品 #${asset.id}` }}</text>
					<text class="asset-type">{{ typeLabel(asset.assetType) }}</text>
				</view>
				<view class="asset-body">
					<view v-if="asset.assetType === 'image'" class="asset-preview image-preview">
						<image class="preview-img" :src="assetPreviewUrl(asset)" mode="aspectFill" />
						<view class="preview-shine"></view>
						<text class="preview-badge">图片作品</text>
					</view>
					<view v-else-if="asset.assetType === 'video'" class="asset-preview video-preview">
						<image v-if="asset.thumbUrl" class="preview-img" :src="asset.thumbUrl" mode="aspectFill" />
						<view v-else class="video-poster">
							<view class="video-frame one"></view>
							<view class="video-frame two"></view>
						</view>
						<view class="play-mark"></view>
						<text class="preview-badge">视频作品</text>
					</view>
					<view v-else-if="asset.assetType === 'text'" class="text-preview">
						<text class="text-label">文案预览</text>
						<text class="asset-text">{{ textExcerpt(asset.url) }}</text>
					</view>
					<view v-else class="asset-file">
						<text class="file-label">结果地址</text>
						<text class="file-url">{{ asset.url }}</text>
					</view>
				</view>
				<view class="asset-actions">
					<text class="action" @click.stop="copyAsset(asset)">复制</text>
					<text class="action" @click.stop="toggleFavorite(asset)">{{ asset.favoriteId ? '取消收藏' : '收藏' }}</text>
					<text class="action danger" @click.stop="removeAsset(asset)">删除</text>
				</view>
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

.summary {
	margin-top: 24rpx;
	height: 120rpx;
	border-radius: 18rpx;
	background: #fff;
	display: flex;
	align-items: baseline;
	padding: 0 30rpx;
	box-shadow: 0 8rpx 24rpx rgba(30, 35, 48, 0.04);
}

.summary-num {
	font-size: 48rpx;
	font-weight: 800;
	color: #20242b;
}

.summary-label {
	margin-left: 12rpx;
	font-size: 26rpx;
	color: #8d8f96;
}

.state {
	margin-top: 32rpx;
	min-height: 220rpx;
	border-radius: 18rpx;
	background: #fff;
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	padding: 36rpx;
	text-align: center;
}

.state-title {
	font-size: 28rpx;
	font-weight: 800;
	color: #20242b;
	line-height: 1.5;
}

.state-desc {
	margin-top: 12rpx;
	max-width: 520rpx;
	font-size: 25rpx;
	line-height: 1.52;
	color: #8d8f96;
}

.state-illu {
	position: relative;
	width: 184rpx;
	height: 148rpx;
	margin-bottom: 24rpx;
}

.work-card {
	position: absolute;
	width: 104rpx;
	height: 128rpx;
	border-radius: 18rpx;
	background: linear-gradient(180deg, #f8fbff, #dbe9ff);
	border: 4rpx solid #fff;
	box-shadow: 0 18rpx 34rpx rgba(65, 72, 96, 0.1);
	box-sizing: border-box;
}

.work-card::before,
.work-card::after,
.work-pen,
.scan-line {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.work-card::before {
	left: 16rpx;
	top: 18rpx;
	width: 54rpx;
	height: 12rpx;
	border-radius: 8rpx;
	background: #6258ff;
}

.work-card::after {
	left: 16rpx;
	bottom: 18rpx;
	width: 70rpx;
	height: 42rpx;
	border-radius: 10rpx;
	background: linear-gradient(135deg, #bde7ff, #9ddc7a);
}

.work-card.one {
	left: 20rpx;
	top: 12rpx;
	transform: rotate(-7deg);
}

.work-card.two {
	right: 18rpx;
	top: 4rpx;
	background: linear-gradient(180deg, #fff8ed, #ffe1c2);
	transform: rotate(8deg);
}

.work-pen {
	right: 24rpx;
	bottom: 12rpx;
	width: 72rpx;
	height: 18rpx;
	border-radius: 10rpx;
	background: #20242b;
	transform: rotate(-32deg);
}

.work-pen::after {
	content: '';
	position: absolute;
	right: -14rpx;
	top: 0;
	width: 0;
	height: 0;
	border-left: 18rpx solid #ffbd70;
	border-top: 9rpx solid transparent;
	border-bottom: 9rpx solid transparent;
}

.loading-illu {
	border-radius: 24rpx;
	background: linear-gradient(135deg, #f4f7ff, #eef7e6);
}

.loading-illu::before {
	content: '';
	position: absolute;
	left: 34rpx;
	top: 34rpx;
	width: 116rpx;
	height: 80rpx;
	border-radius: 18rpx;
	background: #fff;
}

.scan-line {
	left: 44rpx;
	top: 72rpx;
	width: 96rpx;
	height: 6rpx;
	border-radius: 6rpx;
	background: #6258ff;
}

.state-actions {
	margin-top: 28rpx;
	display: flex;
	gap: 14rpx;
	flex-wrap: wrap;
	justify-content: center;
}

.state-btn {
	width: 168rpx;
	height: 76rpx;
	line-height: 76rpx;
	border-radius: 16rpx;
	font-size: 27rpx;
	font-weight: 800;
	border: 0;
	padding: 0;
}

.state-btn::after {
	border: 0;
}

.state-btn.primary {
	background: #6258ff;
	color: #fff;
}

.state-btn.secondary {
	background: #20242b;
	color: #fff;
}

.state-btn.ghost {
	background: #f2f3f7;
	color: #25262b;
}

.list {
	margin-top: 24rpx;
	display: flex;
	flex-direction: column;
	gap: 22rpx;
}

.asset-card {
	border-radius: 18rpx;
	background: #fff;
	padding: 28rpx;
	box-shadow: 0 8rpx 24rpx rgba(30, 35, 48, 0.04);
}

.asset-head {
	display: flex;
	align-items: center;
	gap: 16rpx;
}

.asset-title {
	flex: 1;
	font-size: 32rpx;
	font-weight: 800;
	color: #20242b;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.asset-type {
	padding: 8rpx 14rpx;
	border-radius: 12rpx;
	background: #eef4ff;
	font-size: 22rpx;
	color: #2e6fce;
}

.asset-body {
	margin-top: 22rpx;
}

.asset-preview {
	position: relative;
	height: 306rpx;
	border-radius: 22rpx;
	background: #eef1f7;
	overflow: hidden;
}

.preview-img {
	width: 100%;
	height: 100%;
	display: block;
	background: #e9edf4;
}

.preview-shine {
	position: absolute;
	left: -42rpx;
	top: 0;
	width: 210rpx;
	height: 306rpx;
	background: linear-gradient(110deg, rgba(255, 255, 255, 0.38), rgba(255, 255, 255, 0));
	transform: skewX(-14deg);
}

.preview-badge {
	position: absolute;
	left: 18rpx;
	bottom: 18rpx;
	height: 42rpx;
	line-height: 42rpx;
	padding: 0 18rpx;
	border-radius: 22rpx;
	background: rgba(32, 36, 43, 0.72);
	font-size: 22rpx;
	font-weight: 800;
	color: #fff;
}

.video-preview {
	background: linear-gradient(135deg, #1f2635, #7ba6db);
	display: flex;
	align-items: center;
	justify-content: center;
}

.video-poster {
	position: relative;
	width: 236rpx;
	height: 202rpx;
}

.video-frame {
	position: absolute;
	width: 140rpx;
	height: 190rpx;
	border-radius: 24rpx;
	background: linear-gradient(180deg, #d8ecff, #2f3b56);
	box-shadow: 0 14rpx 28rpx rgba(0, 0, 0, 0.18);
}

.video-frame.one {
	left: 6rpx;
	top: 10rpx;
	transform: rotate(-7deg);
}

.video-frame.two {
	right: 6rpx;
	top: 0;
	background: linear-gradient(180deg, #ffe3cd, #31536e);
	transform: rotate(8deg);
}

.play-mark {
	position: absolute;
	left: 50%;
	top: 50%;
	width: 76rpx;
	height: 76rpx;
	border-radius: 50%;
	background: rgba(255, 255, 255, 0.88);
	transform: translate(-50%, -50%);
	box-shadow: 0 10rpx 24rpx rgba(0, 0, 0, 0.16);
}

.play-mark::after {
	content: '';
	position: absolute;
	left: 30rpx;
	top: 22rpx;
	width: 0;
	height: 0;
	border-left: 24rpx solid #20242b;
	border-top: 16rpx solid transparent;
	border-bottom: 16rpx solid transparent;
}

.text-preview {
	border-radius: 22rpx;
	background: linear-gradient(135deg, #f8f9ff, #ffffff);
	border: 2rpx solid #eef0f5;
	padding: 24rpx;
	display: flex;
	flex-direction: column;
	box-sizing: border-box;
}

.text-label {
	margin-bottom: 12rpx;
	font-size: 23rpx;
	font-weight: 800;
	color: #8d8f96;
}

.asset-text,
.file-url {
	font-size: 28rpx;
	color: #343942;
	line-height: 1.55;
	word-break: break-all;
}

.file-label {
	display: block;
	margin-bottom: 8rpx;
	font-size: 24rpx;
	color: #8d8f96;
}

.asset-actions {
	margin-top: 26rpx;
	display: flex;
	justify-content: flex-end;
	gap: 26rpx;
}

.action {
	font-size: 26rpx;
	color: #316fd7;
}

.danger {
	color: #d84d4a;
}
</style>
