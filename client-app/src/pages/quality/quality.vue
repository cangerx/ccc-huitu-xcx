<script setup lang="ts">
import { computed, ref } from 'vue';
import { apiCompleteUpload, type UserAsset } from '@/api/assets';
import {
	apiSubmitQualityTask,
	isQualityPollTimeout,
	parseQualityInput,
	pollQualityTask,
	type QualityMode,
	type QualityPollMeta,
	type QualityScene,
	type QualityTask,
} from '@/api/quality';
import { uploadAssetFile } from '@/utils/upload';

type ModeItem = {
	icon?: string;
	iconKind: 'hd' | 'uhd' | 'ai' | 'portrait' | 'product' | 'text';
	label: string;
	mode: QualityMode;
	scene: QualityScene;
};

const activeMode = ref<QualityMode>('hd');
const sourceAsset = ref<UserAsset | null>(null);
const currentTask = ref<QualityTask | null>(null);
const uploading = ref(false);
const running = ref(false);
const statusText = ref('');
const statusHint = ref('');
const taskElapsedText = ref('');
const taskStillProcessing = ref(false);
const showHelpSheet = ref(false);
let helpCloseLocked = false;

const commonModes: ModeItem[] = [
	{ icon: 'HD', iconKind: 'hd', label: '高清', mode: 'hd', scene: 'general' },
	{ icon: 'HD+', iconKind: 'uhd', label: '超清', mode: 'uhd', scene: 'general' },
	{ icon: 'AI', iconKind: 'ai', label: 'AI超清', mode: 'ai_uhd', scene: 'general' },
];

const sceneModes: ModeItem[] = [
	{ iconKind: 'portrait', label: '人像增强', mode: 'portrait', scene: 'portrait' },
	{ iconKind: 'product', label: '商品超清', mode: 'product', scene: 'product' },
	{ icon: 'T', iconKind: 'text', label: '文字增强', mode: 'text', scene: 'text' },
];

const allModes = computed(() => [...commonModes, ...sceneModes]);
const selectedMode = computed(() => allModes.value.find(item => item.mode === activeMode.value) || commonModes[0]);
const hasResult = computed(() => currentTask.value?.status === 'succeeded' && !!currentTask.value.resultUrl);
const sourceUrl = computed(() => {
	const params = currentTask.value ? parseQualityInput(currentTask.value) : {};
	return sourceAsset.value?.url || params.sourceUrl || '';
});
const resultUrl = computed(() => currentTask.value?.resultUrl || '');
const isBusy = computed(() => running.value || uploading.value);
const mediaType = computed<'image' | 'video'>(() => {
	const params = currentTask.value ? parseQualityInput(currentTask.value) : {};
	return sourceAsset.value?.assetType === 'video' || params.sourceType === 'video' ? 'video' : 'image';
});

function openHistory() {
	uni.navigateTo({ url: '/pages/quality/tasks' });
}

function selectMode(item: ModeItem) {
	if (running.value || uploading.value) return;
	activeMode.value = item.mode;
}

function openHelpSheet() {
	showHelpSheet.value = true;
}

function closeHelpSheet() {
	if (helpCloseLocked) return;
	helpCloseLocked = true;
	showHelpSheet.value = false;
	setTimeout(() => {
		helpCloseLocked = false;
	}, 120);
}

async function importMedia() {
	if (uploading.value || running.value) return;
	try {
		uploading.value = true;
		taskStillProcessing.value = false;
		taskElapsedText.value = '';
		statusHint.value = '';
		statusText.value = '选择文件中...';
		const media = await chooseMediaFile();
		statusText.value = '上传文件中...';
		const upload = await uploadMedia(media);
		statusText.value = '登记源文件...';
		const asset = await apiCompleteUpload({
			assetType: media.assetType,
			url: upload.url,
			title: media.name,
			mimeType: upload.mimeType || media.mimeType,
			sizeBytes: upload.sizeBytes || media.sizeBytes,
			width: media.width,
			height: media.height,
			durationMs: media.durationMs,
		});
		sourceAsset.value = asset;
		await submitRepair(asset.id);
	} catch (e: any) {
		if (e?.message !== 'cancel') {
			uni.showToast({ title: e?.message || '导入失败', icon: 'none' });
			statusText.value = '';
		}
	} finally {
		uploading.value = false;
	}
}

async function submitRepair(sourceAssetId: number) {
	running.value = true;
	currentTask.value = null;
	taskStillProcessing.value = false;
	taskElapsedText.value = '';
	statusHint.value = '';
	statusText.value = '任务提交中...';
	try {
		const mode = selectedMode.value;
		const { taskId } = await apiSubmitQualityTask({
			sourceAssetId,
			mode: mode.mode,
			scene: mode.scene,
		});
		statusText.value = 'AI 正在修复画质...';
		statusHint.value = mediaType.value === 'video' ? '视频修复时间更长，离开页面后可在最近任务继续查看。' : '';
		const task = await pollQualityTask(taskId, (next, meta) => {
			currentTask.value = next;
			updateRunningStatus(next, meta);
		});
		currentTask.value = task;
		taskStillProcessing.value = false;
		if (task.status === 'succeeded') {
			statusText.value = '修复完成';
			statusHint.value = '';
			uni.showToast({ title: '修复完成', icon: 'success' });
		} else {
			statusText.value = task.errorMsg || '修复失败';
			statusHint.value = '可以重新导入文件再试一次。';
		}
	} catch (e: any) {
		if (isQualityPollTimeout(e)) {
			currentTask.value = e.task || currentTask.value;
			taskStillProcessing.value = true;
			taskElapsedText.value = formatElapsed(e.elapsedMs);
			statusText.value = '任务仍在处理中';
			statusHint.value = '长视频或高负载时会更久，可到最近任务继续查看结果。';
			uni.showToast({ title: '已转入后台处理', icon: 'none' });
		} else {
			statusText.value = e?.message || '修复失败';
			statusHint.value = '网络异常时可到最近任务确认是否已创建任务。';
		}
	} finally {
		running.value = false;
	}
}

function updateRunningStatus(task: QualityTask, meta: QualityPollMeta) {
	taskElapsedText.value = formatElapsed(meta.elapsedMs);
	if (task.status === 'pending') {
		statusText.value = `任务排队中 ${taskElapsedText.value}`;
		statusHint.value = meta.longRunning ? '排队时间较长，系统会继续处理，可稍后在最近任务查看。' : '正在等待可用算力资源。';
		return;
	}
	if (task.status === 'processing') {
		statusText.value = `AI 正在修复画质 ${taskElapsedText.value}`;
		statusHint.value = meta.longRunning ? '长视频修复会持续数分钟，离开页面不会中断任务。' : '请保持网络可用，结果会自动保存到我的空间。';
		return;
	}
	if (task.status === 'canceled') {
		statusText.value = '任务已取消';
		statusHint.value = '';
	}
}

function formatElapsed(ms: number) {
	const seconds = Math.max(Math.floor(ms / 1000), 0);
	if (seconds < 60) return `${seconds}s`;
	const minutes = Math.floor(seconds / 60);
	const rest = seconds % 60;
	return rest ? `${minutes}m${rest}s` : `${minutes}m`;
}

function previewResult() {
	const url = resultUrl.value;
	if (!url) return;
	if (mediaType.value === 'video') {
		uni.setClipboardData({ data: url });
		return;
	}
	uni.previewImage({ urls: [url], current: url });
}

function saveResult() {
	const url = resultUrl.value;
	if (!url) return;
	if (mediaType.value === 'image') {
		uni.downloadFile({
			url,
			success: (download) => {
				if (download.statusCode < 200 || download.statusCode >= 300 || !download.tempFilePath) {
					uni.setClipboardData({
						data: url,
						success: () => uni.showToast({ title: '下载失败，已复制地址', icon: 'none' }),
					});
					return;
				}
				uni.saveImageToPhotosAlbum({
					filePath: download.tempFilePath,
					success: () => uni.showToast({ title: '已保存到相册', icon: 'success' }),
					fail: () => {
						uni.setClipboardData({
							data: url,
							success: () => uni.showToast({ title: '保存失败，已复制地址', icon: 'none' }),
						});
					},
				});
			},
			fail: () => {
				uni.setClipboardData({
					data: url,
					success: () => uni.showToast({ title: '下载失败，已复制地址', icon: 'none' }),
				});
			},
		});
		return;
	}
	uni.setClipboardData({
		data: url,
		success: () => uni.showToast({ title: '视频地址已复制', icon: 'none' }),
	});
}

function chooseMediaFile(): Promise<{
	path: string;
	name: string;
	assetType: 'image' | 'video';
	mimeType: string;
	sizeBytes: number;
	width?: number;
	height?: number;
	durationMs?: number;
}> {
	return new Promise((resolve, reject) => {
		uni.chooseMedia({
			count: 1,
			mediaType: ['image', 'video'],
			sourceType: ['album', 'camera'],
			success: res => {
				const item = res.tempFiles[0] as any;
				if (!item) {
					reject(new Error('未选择文件'));
					return;
				}
				const fileType = item.fileType || res.type;
				const assetType = fileType === 'video' ? 'video' : 'image';
				resolve({
					path: item.tempFilePath,
					name: item.name || `${assetType}_${Date.now()}`,
					assetType,
					mimeType: assetType === 'video' ? 'video/mp4' : 'image/jpeg',
					sizeBytes: item.size || 0,
					width: item.width,
					height: item.height,
					durationMs: item.duration ? Math.round(Number(item.duration) * 1000) : undefined,
				});
			},
			fail: () => reject(new Error('cancel')),
		});
	});
}

async function uploadMedia(media: { path: string; name: string; assetType: 'image' | 'video'; mimeType: string; sizeBytes: number }) {
	return uploadAssetFile(media);
}
</script>

<template>
	<view class="quality" :class="{ 'sheet-open': showHelpSheet }">
		<xcx-nav title="画质修复" show-back>
			<template #right>
				<view class="task-pill" @click="openHistory">
					<text class="task-text">最近任务</text>
					<view class="task-arrow"></view>
				</view>
			</template>
		</xcx-nav>

		<view class="content">
			<view class="preview" :class="{ hasMedia: !!sourceUrl }">
				<view v-if="sourceUrl" class="media media-left">
					<image v-if="mediaType === 'image'" class="media-node" :src="sourceUrl" mode="aspectFill" />
					<video v-else-if="!showHelpSheet" class="media-node" :src="sourceUrl" :controls="false" muted :show-center-play-btn="false" :show-fullscreen-btn="false" :enable-progress-gesture="false" />
					<view v-else class="media-node media-video-static"><view class="video-static-play"></view></view>
				</view>
				<view v-else class="preview-left"></view>
				<view v-if="hasResult" class="media media-right">
					<image v-if="mediaType === 'image'" class="media-node" :src="resultUrl" mode="aspectFill" />
					<video v-else-if="!showHelpSheet" class="media-node" :src="resultUrl" :controls="false" muted :show-center-play-btn="false" :show-fullscreen-btn="false" :enable-progress-gesture="false" />
					<view v-else class="media-node media-video-static"><view class="video-static-play"></view></view>
				</view>
				<view v-else class="preview-right"></view>
				<view class="divider"></view>
				<view v-if="!sourceUrl" class="quality-scene scene-left">
					<view class="mist"></view>
					<view class="leaf leaf-a"></view>
					<view class="leaf leaf-b"></view>
					<view class="moss moss-a"></view>
					<view class="moss moss-b"></view>
					<view class="moss moss-c"></view>
					<view class="stone stone-a"></view>
					<view class="stone stone-b"></view>
					<view class="flower flower-a"></view>
					<view class="flower flower-b"></view>
				</view>
				<view v-if="!sourceUrl" class="quality-scene scene-right">
					<view class="mist"></view>
					<view class="leaf leaf-c"></view>
					<view class="leaf leaf-d"></view>
					<view class="moss moss-d"></view>
					<view class="moss moss-e"></view>
					<view class="stone stone-c"></view>
					<view class="stone stone-d"></view>
					<view class="flower flower-c"></view>
					<view class="flower flower-d"></view>
					<view class="sparkle sparkle-a"></view>
				</view>
				<view v-if="!sourceUrl" class="bottle">
					<view class="cap"></view>
					<view class="neck"></view>
					<view class="spray"></view>
					<view class="body">
						<view class="glass-highlight"></view>
						<view class="inner-liquid"></view>
						<text class="brand">LUSTER</text>
					</view>
				</view>
				<text class="before">修复前</text>
				<text class="after">修复后</text>
				<view v-if="running || uploading" class="status-mask">
					<text class="status-text">{{ statusText }}</text>
					<text v-if="statusHint" class="status-hint">{{ statusHint }}</text>
				</view>
			</view>

			<text class="summary">{{ hasResult ? '结果已保存到我的空间，可继续预览或复制地址' : '视频图片都能修，拯救渣画质' }}</text>

			<view v-if="taskStillProcessing" class="pending-card">
				<view class="pending-main">
					<text class="pending-title">任务已在后台继续处理</text>
					<text class="pending-desc">已等待 {{ taskElapsedText || '一段时间' }}，完成后会出现在最近任务和我的空间。</text>
				</view>
				<button class="pending-btn" @click="openHistory">查看最近任务</button>
			</view>

			<view v-if="hasResult" class="result-actions">
				<button class="secondary-btn" @click="previewResult">预览结果</button>
				<button class="secondary-btn" @click="saveResult">保存结果</button>
			</view>

			<view class="section-head">
				<text class="section-title">通用</text>
				<view class="help-dot" @click="openHelpSheet"><text>?</text></view>
			</view>
			<view class="mode-grid">
				<view
					v-for="item in commonModes"
					:key="item.mode"
					class="mode-card"
					:class="{ active: activeMode === item.mode }"
					@click="selectMode(item)"
				>
					<view class="mode-icon" :class="[`mode-${item.mode}`, `mode-kind-${item.iconKind}`]"><text v-if="item.icon">{{ item.icon }}</text></view>
					<text class="mode-label">{{ item.label }}</text>
				</view>
			</view>

			<text class="section-title scene-title">场景</text>
			<view class="mode-grid">
				<view
					v-for="item in sceneModes"
					:key="item.mode"
					class="mode-card"
					:class="{ active: activeMode === item.mode }"
					@click="selectMode(item)"
				>
					<view class="mode-icon" :class="[`mode-${item.mode}`, `mode-kind-${item.iconKind}`]"><text v-if="item.icon">{{ item.icon }}</text></view>
					<text class="mode-label">{{ item.label }}</text>
				</view>
			</view>
		</view>

		<view v-if="!showHelpSheet" class="bottom-action">
			<button class="primary-btn" :loading="isBusy" :disabled="isBusy" @click="importMedia">
				{{ running ? statusText || '修复中...' : sourceAsset ? '重新导入图片/视频' : '导入图片/视频' }}
			</button>
		</view>

		<view v-if="showHelpSheet" class="help-mask" @touchmove.stop.prevent @tap="closeHelpSheet" @touchend.stop.prevent="closeHelpSheet">
			<view class="help-sheet" @touchmove.stop @tap.stop @touchend.stop>
				<view class="help-head">
					<text class="help-title">画质修复说明</text>
					<view class="help-close" @tap.stop="closeHelpSheet" @touchend.stop.prevent="closeHelpSheet"><xcx-close-icon class="close-icon" /></view>
				</view>
				<view class="help-list">
					<view class="help-item">
						<view class="help-icon help-hd"><text>HD</text></view>
						<view class="help-copy">
							<text class="help-name">高清 / 超清 / AI超清</text>
							<text class="help-desc">适合普通图片、视频提高清晰度，AI超清会增强纹理、边缘与光影。</text>
						</view>
					</view>
					<view class="help-item">
						<view class="help-icon help-portrait"></view>
						<view class="help-copy">
							<text class="help-name">人像增强</text>
							<text class="help-desc">优先修复人脸、皮肤、发丝等细节，适合头像、人物照和口播视频。</text>
						</view>
					</view>
					<view class="help-item">
						<view class="help-icon help-product"></view>
						<view class="help-copy">
							<text class="help-name">商品超清 / 文字增强</text>
							<text class="help-desc">商品图会强化材质质感；文字增强适合海报、截图、详情页文字边缘。</text>
						</view>
					</view>
				</view>
				<button class="help-confirm" @tap.stop="closeHelpSheet" @touchend.stop.prevent="closeHelpSheet">知道了</button>
			</view>
		</view>
	</view>
</template>

<style lang="scss" scoped>
.quality {
	min-height: 100vh;
	background: #fff;
	padding-bottom: calc(154rpx + env(safe-area-inset-bottom));
}

.quality.sheet-open {
	height: 100vh;
	overflow: hidden;
}

.content {
	padding: 124rpx 32rpx 0;
}

.task-pill {
	height: 60rpx;
	padding: 0;
	border-radius: 0;
	background: transparent;
	display: flex;
	align-items: center;
}

.task-text {
	font-size: 28rpx;
	color: #25262b;
}

.task-arrow {
	margin-left: 12rpx;
	width: 13rpx;
	height: 13rpx;
	border-right: 4rpx solid #20242b;
	border-top: 4rpx solid #20242b;
	transform: rotate(45deg);
	box-sizing: border-box;
}

.preview {
	position: relative;
	height: 586rpx;
	border-radius: 18rpx;
	overflow: hidden;
	background: #dfe8d8;
}

.preview-left,
.preview-right,
.media {
	position: absolute;
	top: 0;
	bottom: 0;
	width: 50%;
}

.preview-left {
	left: 0;
	background:
		radial-gradient(circle at 18% 16%, rgba(236, 242, 228, 0.42), transparent 18%),
		radial-gradient(circle at 60% 10%, rgba(246, 245, 225, 0.22), transparent 22%),
		linear-gradient(135deg, rgba(221, 229, 210, 0.95), rgba(78, 105, 58, 0.74)),
		linear-gradient(180deg, #9ab674, #253017);
	opacity: 0.78;
}

.preview-right {
	right: 0;
	background:
		radial-gradient(circle at 85% 20%, rgba(255, 255, 255, 0.55), transparent 26%),
		radial-gradient(circle at 18% 50%, rgba(177, 217, 87, 0.24), transparent 32%),
		linear-gradient(135deg, #83a65a, #18230e 72%);
}

.media-left {
	left: 0;
}

.media-left::after {
	content: '';
	position: absolute;
	left: 0;
	right: 0;
	top: 0;
	bottom: 0;
	background: rgba(210, 216, 210, 0.18);
	z-index: 2;
}

.media-right {
	right: 0;
}

.media-node {
	width: 100%;
	height: 100%;
}

.media-video-static {
	position: relative;
	background: linear-gradient(135deg, #dfe8d8, #26331e);
	display: flex;
	align-items: center;
	justify-content: center;
}

.video-static-play {
	width: 58rpx;
	height: 58rpx;
	border-radius: 50%;
	background: rgba(255, 255, 255, 0.86);
	position: relative;
	box-shadow: 0 8rpx 22rpx rgba(32, 36, 43, 0.16);
}

.video-static-play::after {
	content: '';
	position: absolute;
	left: 23rpx;
	top: 17rpx;
	width: 0;
	height: 0;
	border-left: 20rpx solid #20242b;
	border-top: 12rpx solid transparent;
	border-bottom: 12rpx solid transparent;
}

.divider {
	position: absolute;
	left: 50%;
	top: 0;
	width: 4rpx;
	height: 100%;
	background: rgba(255, 255, 255, 0.9);
	z-index: 3;
}

.divider::before {
	content: '';
	position: absolute;
	left: -6rpx;
	top: 0;
	width: 16rpx;
	height: 100%;
	background: linear-gradient(90deg, rgba(255, 255, 255, 0), rgba(255, 255, 255, 0.36), rgba(255, 255, 255, 0));
}

.quality-scene {
	position: absolute;
	top: 0;
	bottom: 0;
	width: 50%;
	pointer-events: none;
	z-index: 1;
}

.scene-left {
	left: 0;
	opacity: 0.64;
}

.scene-right {
	right: 0;
}

.mist,
.leaf,
.moss,
.stone,
.flower,
.sparkle {
	position: absolute;
	box-sizing: border-box;
}

.mist {
	left: 36rpx;
	top: 42rpx;
	width: 194rpx;
	height: 116rpx;
	border-radius: 50%;
	background: radial-gradient(ellipse, rgba(235, 240, 229, 0.32), rgba(235, 240, 229, 0));
}

.scene-right .mist {
	left: 68rpx;
	top: 38rpx;
	width: 232rpx;
	height: 136rpx;
	background: radial-gradient(ellipse, rgba(238, 244, 224, 0.36), rgba(238, 244, 224, 0));
}

.leaf {
	width: 96rpx;
	height: 24rpx;
	border-radius: 100% 0 100% 0;
	background: rgba(37, 73, 30, 0.62);
	transform-origin: left center;
}

.leaf-a {
	left: -8rpx;
	top: 38rpx;
	transform: rotate(35deg);
}

.leaf-b {
	right: 12rpx;
	top: 72rpx;
	background: rgba(34, 82, 30, 0.48);
	transform: rotate(-58deg);
}

.leaf-c {
	left: 30rpx;
	top: 64rpx;
	background: rgba(34, 79, 28, 0.5);
	transform: rotate(35deg);
}

.leaf-d {
	right: -2rpx;
	top: 44rpx;
	width: 128rpx;
	height: 28rpx;
	background: rgba(28, 66, 25, 0.66);
	transform: rotate(52deg);
}

.moss {
	border-radius: 50% 50% 18rpx 18rpx;
	background: #75a83d;
}

.moss::before,
.moss::after {
	content: '';
	position: absolute;
	border-radius: 50%;
	background: inherit;
}

.moss::before {
	left: 24rpx;
	top: -14rpx;
	width: 76rpx;
	height: 54rpx;
}

.moss::after {
	right: 14rpx;
	top: -22rpx;
	width: 64rpx;
	height: 64rpx;
	background: #9abf43;
}

.moss-a {
	left: -18rpx;
	bottom: 58rpx;
	width: 180rpx;
	height: 96rpx;
	background: #7aa347;
}

.moss-b {
	left: 114rpx;
	bottom: 30rpx;
	width: 124rpx;
	height: 78rpx;
	background: #95b944;
}

.moss-c {
	right: -8rpx;
	bottom: 98rpx;
	width: 92rpx;
	height: 70rpx;
	background: #6d9438;
}

.moss-d {
	left: 12rpx;
	bottom: 46rpx;
	width: 166rpx;
	height: 96rpx;
	background: #95bf43;
}

.moss-e {
	right: -4rpx;
	bottom: 76rpx;
	width: 156rpx;
	height: 102rpx;
	background: #6fa33e;
}

.stone {
	border-radius: 45% 55% 48% 52%;
	background: linear-gradient(135deg, #2f342c, #b8b9a9 48%, #384034);
}

.stone-a {
	left: 12rpx;
	bottom: 116rpx;
	width: 96rpx;
	height: 122rpx;
	transform: rotate(-14deg);
}

.stone-b {
	right: 42rpx;
	bottom: 60rpx;
	width: 58rpx;
	height: 78rpx;
	background: linear-gradient(135deg, #353b31, #8a917f 54%, #23281f);
	transform: rotate(23deg);
}

.stone-c {
	left: 88rpx;
	bottom: 68rpx;
	width: 72rpx;
	height: 102rpx;
	background: linear-gradient(135deg, #2a3029, #c6c4b4 48%, #3d4336);
	transform: rotate(15deg);
}

.stone-d {
	right: 40rpx;
	bottom: 124rpx;
	width: 74rpx;
	height: 94rpx;
	background: linear-gradient(135deg, #262c24, #a5ad97 52%, #30392b);
	transform: rotate(-20deg);
}

.flower {
	width: 14rpx;
	height: 14rpx;
	border-radius: 50%;
	background: #f49bd0;
	box-shadow:
		9rpx 1rpx 0 -2rpx #f7b4dd,
		4rpx 8rpx 0 -2rpx #f6a8d8,
		-6rpx 4rpx 0 -3rpx #f49bd0;
}

.flower-a {
	left: 118rpx;
	bottom: 166rpx;
}

.flower-b {
	left: 206rpx;
	bottom: 134rpx;
	transform: scale(0.8);
}

.flower-c {
	right: 68rpx;
	bottom: 170rpx;
}

.flower-d {
	right: 24rpx;
	bottom: 220rpx;
	transform: scale(0.9);
}

.sparkle {
	right: 88rpx;
	top: 158rpx;
	width: 8rpx;
	height: 8rpx;
	border-radius: 50%;
	background: rgba(255, 255, 255, 0.78);
	box-shadow: 30rpx 26rpx 0 -2rpx rgba(255, 255, 255, 0.66), -42rpx 50rpx 0 -2rpx rgba(255, 255, 255, 0.5);
}

.bottle {
	position: absolute;
	left: 50%;
	top: 104rpx;
	transform: translateX(-50%);
	width: 150rpx;
	height: 316rpx;
	display: flex;
	flex-direction: column;
	align-items: center;
	z-index: 2;
}

.cap {
	position: relative;
	width: 92rpx;
	height: 34rpx;
	border-radius: 10rpx 10rpx 7rpx 7rpx;
	background: linear-gradient(90deg, #d7ddd7 0%, #20231f 22%, #f3f4ef 49%, #1a1d19 75%, #d9dfd5 100%);
	box-shadow: 0 5rpx 10rpx rgba(0, 0, 0, 0.22);
}

.neck {
	position: relative;
	width: 56rpx;
	height: 46rpx;
	background: linear-gradient(90deg, rgba(190, 223, 204, 0.45), rgba(255, 255, 255, 0.78), rgba(169, 213, 193, 0.42));
	border: 3rpx solid rgba(255, 255, 255, 0.55);
	border-bottom: 0;
}

.spray {
	width: 78rpx;
	height: 16rpx;
	border-radius: 0 0 12rpx 12rpx;
	background: linear-gradient(90deg, #c3cabe, #f6f7ee 52%, #667064);
	margin-top: -2rpx;
	z-index: 1;
}

.body {
	position: relative;
	width: 136rpx;
	height: 214rpx;
	border-radius: 16rpx 16rpx 12rpx 12rpx;
	border: 4rpx solid rgba(255, 255, 255, 0.68);
	background:
		linear-gradient(90deg, rgba(148, 214, 197, 0.24), rgba(255, 255, 255, 0.62) 42%, rgba(116, 184, 164, 0.26)),
		linear-gradient(180deg, rgba(255, 255, 255, 0.16), rgba(150, 208, 184, 0.26));
	display: flex;
	align-items: center;
	justify-content: center;
	box-shadow: inset 0 0 24rpx rgba(255, 255, 255, 0.28), 0 12rpx 26rpx rgba(13, 23, 14, 0.22);
}

.glass-highlight {
	position: absolute;
	left: 18rpx;
	top: 15rpx;
	width: 18rpx;
	height: 176rpx;
	border-radius: 12rpx;
	background: linear-gradient(180deg, rgba(255, 255, 255, 0.62), rgba(255, 255, 255, 0.08));
}

.inner-liquid {
	position: absolute;
	left: 14rpx;
	right: 14rpx;
	bottom: 12rpx;
	height: 78rpx;
	border-radius: 0 0 10rpx 10rpx;
	background: linear-gradient(180deg, rgba(164, 215, 184, 0.08), rgba(143, 202, 178, 0.34));
}

.brand {
	position: relative;
	width: 78rpx;
	height: 90rpx;
	line-height: 90rpx;
	text-align: center;
	border: 3rpx solid rgba(92, 96, 68, 0.52);
	font-size: 17rpx;
	font-weight: 600;
	letter-spacing: -0.5rpx;
	color: #5d644b;
	z-index: 1;
}

.before,
.after {
	position: absolute;
	bottom: 32rpx;
	z-index: 4;
	font-size: 42rpx;
	font-weight: 800;
	color: #fff;
	text-shadow: 0 4rpx 16rpx rgba(0, 0, 0, 0.35);
}

.before {
	left: 244rpx;
	transform: translateX(-50%);
}

.after {
	right: 240rpx;
	transform: translateX(50%);
}

.status-mask {
	position: absolute;
	left: 0;
	right: 0;
	bottom: 0;
	z-index: 5;
	padding: 22rpx 28rpx;
	background: rgba(32, 36, 43, 0.72);
}

.status-text {
	display: block;
	font-size: 26rpx;
	line-height: 1.35;
	color: #fff;
}

.status-hint {
	display: block;
	margin-top: 8rpx;
	font-size: 22rpx;
	line-height: 1.45;
	color: rgba(255, 255, 255, 0.78);
}

.summary {
	display: block;
	margin: 42rpx 0 70rpx;
	text-align: center;
	font-size: 31rpx;
	color: #a1a3aa;
}

.pending-card {
	margin: -36rpx 0 48rpx;
	padding: 22rpx 22rpx 24rpx;
	border-radius: 18rpx;
	background: #f7f7fb;
	border: 2rpx solid #ececf4;
	display: flex;
	align-items: center;
	gap: 18rpx;
}

.pending-main {
	flex: 1;
	min-width: 0;
}

.pending-title,
.pending-desc {
	display: block;
}

.pending-title {
	font-size: 28rpx;
	font-weight: 700;
	color: #25262b;
}

.pending-desc {
	margin-top: 8rpx;
	font-size: 23rpx;
	line-height: 1.45;
	color: #777b86;
}

.pending-btn {
	flex: 0 0 176rpx;
	width: 176rpx;
	height: 68rpx;
	line-height: 68rpx;
	border-radius: 14rpx;
	background: #25262b;
	color: #fff;
	font-size: 24rpx;
	border: 0;
}

.pending-btn::after {
	border: 0;
}

.result-actions {
	margin: -24rpx 0 56rpx;
	display: flex;
	gap: 20rpx;
}

.secondary-btn {
	flex: 1;
	height: 78rpx;
	line-height: 78rpx;
	border-radius: 16rpx;
	background: #f7f7fb;
	color: #25262b;
	font-size: 28rpx;
	border: 0;
}

.secondary-btn::after {
	border: 0;
}

.section-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
	margin-left: -6rpx;
	margin-right: -6rpx;
}

.section-title {
	font-size: 30rpx;
	font-weight: 500;
	color: #20242b;
}

.help-dot {
	width: 38rpx;
	height: 38rpx;
	border-radius: 50%;
	border: 3rpx solid #b6b8bf;
	display: flex;
	align-items: center;
	justify-content: center;
	box-sizing: border-box;
}

.help-dot text {
	font-size: 24rpx;
	font-weight: 700;
	color: #8c8f97;
	line-height: 1;
}

.mode-grid {
	margin-top: 22rpx;
	margin-left: -6rpx;
	margin-right: -6rpx;
	display: grid;
	grid-template-columns: repeat(3, 1fr);
	column-gap: 22rpx;
}

.mode-card {
	width: 100%;
	height: 146rpx;
	border-radius: 18rpx;
	background: #f8f8fb;
	border: 4rpx solid transparent;
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	box-sizing: border-box;
}

.mode-card.active {
	border-color: #655cff;
	background: #fbfbff;
}

.mode-icon {
	position: relative;
	width: 58rpx;
	height: 44rpx;
	display: flex;
	align-items: center;
	justify-content: center;
}

.mode-icon text {
	min-width: 44rpx;
	height: 34rpx;
	line-height: 34rpx;
	text-align: center;
	border: 4rpx solid #25262b;
	border-radius: 10rpx;
	font-size: 18rpx;
	font-weight: 900;
	color: #25262b;
	box-sizing: border-box;
}

.mode-ai_uhd text {
	min-width: 52rpx;
}

.mode-ai_uhd::after,
.mode-text::after,
.mode-kind-portrait::before,
.mode-kind-portrait::after,
.mode-kind-product::before,
.mode-kind-product::after {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.mode-ai_uhd::after {
	right: -3rpx;
	top: 0;
	width: 9rpx;
	height: 9rpx;
	border-radius: 50%;
	background: #25262b;
	box-shadow: 8rpx 7rpx 0 -3rpx #25262b;
}

.mode-kind-portrait::before {
	left: 10rpx;
	top: 6rpx;
	width: 38rpx;
	height: 38rpx;
	border: 4rpx solid #25262b;
	border-radius: 50%;
}

.mode-kind-portrait::after {
	left: 22rpx;
	top: 16rpx;
	width: 5rpx;
	height: 5rpx;
	border-radius: 50%;
	background: #25262b;
	box-shadow: 12rpx 0 0 #25262b, 6rpx 11rpx 0 1rpx #25262b;
}

.mode-kind-product::before {
	left: 13rpx;
	top: 9rpx;
	width: 32rpx;
	height: 34rpx;
	border: 4rpx solid #25262b;
	border-radius: 8rpx;
}

.mode-kind-product::after {
	left: 22rpx;
	top: 6rpx;
	width: 16rpx;
	height: 10rpx;
	border: 4rpx solid #25262b;
	border-bottom: 0;
	border-radius: 10rpx 10rpx 0 0;
}

.mode-text text {
	border-radius: 50%;
	min-width: 42rpx;
	height: 42rpx;
	line-height: 34rpx;
	font-size: 24rpx;
}


.mode-label {
	margin-top: 24rpx;
	font-size: 28rpx;
	color: #25262b;
}

.scene-title {
	display: block;
	margin-top: 34rpx;
	margin-left: -6rpx;
}

.bottom-action {
	position: fixed;
	left: 0;
	right: 0;
	bottom: 0;
	padding: 20rpx 24rpx calc(24rpx + env(safe-area-inset-bottom));
	background: rgba(255, 255, 255, 0.98);
}

.primary-btn {
	height: 90rpx;
	line-height: 90rpx;
	border-radius: 18rpx;
	background: #6258ff;
	color: #fff;
	font-size: 32rpx;
	font-weight: 700;
	border: 0;
}

.primary-btn::after {
	border: 0;
}

.help-mask {
	position: fixed;
	left: 0;
	right: 0;
	top: 0;
	bottom: 0;
	z-index: 999;
	background: rgba(0, 0, 0, 0.48);
	display: flex;
	align-items: flex-end;
	touch-action: none;
}

.help-sheet {
	width: 750rpx;
	padding: 0 32rpx calc(34rpx + env(safe-area-inset-bottom));
	border-radius: 34rpx 34rpx 0 0;
	background: #fff;
	box-sizing: border-box;
}

.help-head {
	position: relative;
	height: 112rpx;
	display: flex;
	align-items: center;
	justify-content: center;
}

.help-title {
	font-size: 34rpx;
	font-weight: 800;
	color: #20242b;
}

.help-close {
	position: absolute;
	right: 0;
	top: 27rpx;
	width: 58rpx;
	height: 58rpx;
	border-radius: 50%;
	background: #f5f6fa;
	display: flex;
	align-items: center;
	justify-content: center;
	color: #20242b;
}

.help-list {
	display: flex;
	flex-direction: column;
	gap: 20rpx;
}

.help-item {
	min-height: 132rpx;
	border-radius: 22rpx;
	background: #f8f8fb;
	display: flex;
	align-items: center;
	padding: 24rpx;
	box-sizing: border-box;
}

.help-icon {
	position: relative;
	width: 72rpx;
	height: 72rpx;
	border-radius: 22rpx;
	background: #fff;
	border: 2rpx solid #eceef4;
	box-sizing: border-box;
	flex-shrink: 0;
	display: flex;
	align-items: center;
	justify-content: center;
}

.help-icon::before,
.help-icon::after {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.help-hd text {
	width: 46rpx;
	height: 34rpx;
	line-height: 28rpx;
	text-align: center;
	border: 4rpx solid #25262b;
	border-radius: 9rpx;
	font-size: 18rpx;
	font-weight: 900;
	color: #25262b;
	box-sizing: border-box;
}

.help-portrait::before {
	left: 18rpx;
	top: 15rpx;
	width: 36rpx;
	height: 36rpx;
	border: 4rpx solid #25262b;
	border-radius: 50%;
}

.help-portrait::after {
	left: 29rpx;
	top: 26rpx;
	width: 5rpx;
	height: 5rpx;
	border-radius: 50%;
	background: #25262b;
	box-shadow: 12rpx 0 0 #25262b, 6rpx 12rpx 0 1rpx #25262b;
}

.help-product::before {
	left: 20rpx;
	top: 20rpx;
	width: 32rpx;
	height: 36rpx;
	border: 4rpx solid #25262b;
	border-radius: 9rpx;
}

.help-product::after {
	left: 29rpx;
	top: 16rpx;
	width: 15rpx;
	height: 10rpx;
	border: 4rpx solid #25262b;
	border-bottom: 0;
	border-radius: 10rpx 10rpx 0 0;
}

.help-copy {
	margin-left: 22rpx;
	display: flex;
	flex-direction: column;
}

.help-name {
	font-size: 29rpx;
	font-weight: 800;
	color: #20242b;
}

.help-desc {
	margin-top: 10rpx;
	font-size: 24rpx;
	line-height: 34rpx;
	color: #777b84;
}

.help-confirm {
	margin-top: 28rpx;
	height: 92rpx;
	line-height: 92rpx;
	border-radius: 22rpx;
	background: #6258ff;
	color: #fff;
	font-size: 32rpx;
	font-weight: 800;
	border: 0;
}

.help-confirm::after {
	border: 0;
}

</style>
