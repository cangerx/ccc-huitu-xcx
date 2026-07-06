<script setup lang="ts">
import { computed, ref } from 'vue';
import { onShow } from '@dcloudio/uni-app';
import { apiDeleteFavorite, apiGetFavorites, type UserFavorite } from '@/api/assets';

const loading = ref(false);
const records = ref<UserFavorite[]>([]);
const total = ref(0);

const empty = computed(() => !loading.value && records.value.length === 0);

onShow(() => {
	loadFavorites();
});

async function loadFavorites() {
	loading.value = true;
	try {
		const res = await apiGetFavorites(1, 50);
		records.value = res.records.filter(item => item.asset);
		total.value = res.total;
	} finally {
		loading.value = false;
	}
}

function refreshFavorites() {
	loadFavorites();
}

function goSpace() {
	uni.navigateTo({ url: '/pages/space/space' });
}

function goCreate() {
	uni.reLaunch({ url: '/pages/home/home' });
}

function copyResult(item: UserFavorite) {
	if (!item.asset?.url) return;
	uni.setClipboardData({ data: item.asset.url });
}

function openAsset(item: UserFavorite) {
	if (!item.asset?.id) return;
	uni.navigateTo({ url: `/pages/asset/detail?id=${item.asset.id}` });
}

function assetPreviewUrl(item: UserFavorite) {
	return item.asset?.thumbUrl || item.asset?.url || '';
}

function textExcerpt(value?: string) {
	const text = String(value || '').trim();
	if (!text) return '暂无文案内容';
	return text.length > 96 ? `${text.slice(0, 96)}...` : text;
}

async function removeFavorite(item: UserFavorite) {
	await apiDeleteFavorite(item.id);
	records.value = records.value.filter(record => record.id !== item.id);
	total.value = Math.max(0, total.value - 1);
	uni.showToast({ title: '已取消收藏', icon: 'none' });
}

function typeLabel(type?: string) {
	const map: Record<string, string> = {
		text: '文案',
		image: '图片',
		video: '视频',
		audio: '音频',
		file: '文件',
	};
	return map[type || ''] || '作品';
}
</script>

<template>
	<view class="page">
		<xcx-nav show-back title="我的收藏" />
		<view class="summary">
			<text class="summary-num">{{ total }}</text>
			<text class="summary-label">个收藏</text>
		</view>

		<view v-if="loading" class="state"><view class="state-illu loading-illu"><view class="scan-line"></view></view><text class="state-title">加载中...</text></view>
		<view v-else-if="empty" class="state">
			<view class="state-illu empty-fav-illu">
				<view class="fav-heart"></view>
				<view class="fav-card-mini one"></view>
				<view class="fav-card-mini two"></view>
			</view>
			<text class="state-title">暂无收藏</text>
			<text class="state-desc">在我的空间里收藏作品后会展示在这里，方便二次创作和快速复用。</text>
			<view class="state-actions">
				<button class="state-btn primary" @click="goSpace">去我的空间</button>
				<button class="state-btn secondary" @click="goCreate">去创作</button>
				<button class="state-btn ghost" @click="refreshFavorites">刷新</button>
			</view>
		</view>

		<view v-else class="list">
			<view v-for="item in records" :key="item.id" class="fav-card" @click="openAsset(item)">
				<view class="fav-head">
					<text class="fav-title">{{ item.asset?.title || `作品 #${item.targetId}` }}</text>
					<text class="fav-type">{{ typeLabel(item.asset?.assetType) }}</text>
				</view>
				<view class="fav-body">
					<view v-if="item.asset?.assetType === 'image'" class="fav-preview image-preview">
						<image class="preview-img" :src="assetPreviewUrl(item)" mode="aspectFill" />
						<view class="preview-shine"></view>
						<text class="preview-badge">图片收藏</text>
					</view>
					<view v-else-if="item.asset?.assetType === 'video'" class="fav-preview video-preview">
						<image v-if="item.asset?.thumbUrl" class="preview-img" :src="item.asset.thumbUrl" mode="aspectFill" />
						<view v-else class="video-poster">
							<view class="video-frame one"></view>
							<view class="video-frame two"></view>
						</view>
						<view class="play-mark"></view>
						<text class="preview-badge">视频收藏</text>
					</view>
					<view v-else-if="item.asset?.assetType === 'text'" class="text-preview">
						<text class="text-label">文案预览</text>
						<text class="fav-text">{{ textExcerpt(item.asset?.url) }}</text>
					</view>
					<view v-else class="file-preview">
						<text class="file-label">结果地址</text>
						<text class="fav-text">{{ item.asset?.url }}</text>
					</view>
				</view>
				<view class="fav-actions">
					<text class="action" @click.stop="copyResult(item)">复制</text>
					<text class="action danger" @click.stop="removeFavorite(item)">取消收藏</text>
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

.summary,
.state,
.fav-card {
	background: #fff;
	border-radius: 18rpx;
	box-shadow: 0 8rpx 24rpx rgba(30, 35, 48, 0.04);
}

.summary {
	margin-top: 24rpx;
	height: 120rpx;
	display: flex;
	align-items: baseline;
	padding: 0 30rpx;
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

.fav-card-mini {
	position: absolute;
	width: 100rpx;
	height: 118rpx;
	border-radius: 18rpx;
	background: linear-gradient(180deg, #fff8ed, #ffe0c4);
	border: 4rpx solid #fff;
	box-shadow: 0 18rpx 34rpx rgba(65, 72, 96, 0.1);
	box-sizing: border-box;
}

.fav-card-mini::before,
.fav-card-mini::after,
.fav-heart,
.scan-line {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.fav-card-mini::before {
	left: 16rpx;
	top: 18rpx;
	width: 54rpx;
	height: 12rpx;
	border-radius: 8rpx;
	background: #ff9f5c;
}

.fav-card-mini::after {
	left: 16rpx;
	bottom: 18rpx;
	width: 66rpx;
	height: 38rpx;
	border-radius: 10rpx;
	background: linear-gradient(135deg, #ffd4e3, #c9d7ff);
}

.fav-card-mini.one {
	left: 20rpx;
	top: 16rpx;
	transform: rotate(-8deg);
}

.fav-card-mini.two {
	right: 18rpx;
	top: 6rpx;
	background: linear-gradient(180deg, #f8fbff, #dbe9ff);
	transform: rotate(8deg);
}

.fav-heart {
	left: 66rpx;
	top: 42rpx;
	width: 56rpx;
	height: 56rpx;
	background: #ff668f;
	transform: rotate(45deg);
	border-radius: 10rpx;
	z-index: 4;
	box-shadow: 0 12rpx 24rpx rgba(255, 102, 143, 0.24);
}

.fav-heart::before,
.fav-heart::after {
	content: '';
	position: absolute;
	width: 56rpx;
	height: 56rpx;
	border-radius: 50%;
	background: #ff668f;
}

.fav-heart::before {
	left: -28rpx;
	top: 0;
}

.fav-heart::after {
	left: 0;
	top: -28rpx;
}

.loading-illu {
	border-radius: 24rpx;
	background: linear-gradient(135deg, #fff8ed, #eef4ff);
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
	background: #ff9f5c;
}

.state-actions {
	margin-top: 28rpx;
	display: flex;
	gap: 14rpx;
	flex-wrap: wrap;
	justify-content: center;
}

.state-btn {
	width: 184rpx;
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
	background: #20242b;
	color: #fff;
}

.state-btn.secondary {
	background: #6258ff;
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

.fav-card {
	padding: 28rpx;
}

.fav-head {
	display: flex;
	align-items: center;
	gap: 16rpx;
}

.fav-title {
	flex: 1;
	font-size: 32rpx;
	font-weight: 800;
	color: #20242b;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.fav-type {
	padding: 8rpx 14rpx;
	border-radius: 12rpx;
	background: #fff5e9;
	font-size: 22rpx;
	color: #bd6b1c;
}

.fav-body {
	margin-top: 22rpx;
}

.fav-preview {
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

.text-preview,
.file-preview {
	border-radius: 22rpx;
	background: linear-gradient(135deg, #fffaf4, #ffffff);
	border: 2rpx solid #f0ece5;
	padding: 24rpx;
	display: flex;
	flex-direction: column;
	box-sizing: border-box;
}

.text-label,
.file-label {
	margin-bottom: 12rpx;
	font-size: 23rpx;
	font-weight: 800;
	color: #8d8f96;
}

.fav-text {
	font-size: 28rpx;
	color: #343942;
	line-height: 1.55;
	word-break: break-all;
}

.fav-actions {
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
