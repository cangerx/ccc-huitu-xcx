<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { apiGetQualityTasks, parseQualityInput, type QualityTask } from '@/api/quality';

const loading = ref(false);
const tasks = ref<QualityTask[]>([]);
const empty = ref(false);
const errorText = ref('');

const statusText: Record<QualityTask['status'], string> = {
	pending: '排队中',
	processing: '处理中',
	succeeded: '已完成',
	failed: '失败',
	canceled: '已取消',
};

onMounted(loadTasks);

async function loadTasks() {
	loading.value = true;
	errorText.value = '';
	try {
		const res = await apiGetQualityTasks(1, 30);
		tasks.value = res.records || [];
		empty.value = tasks.value.length === 0;
	} catch (e: any) {
		tasks.value = [];
		empty.value = true;
		errorText.value = e?.message || '任务加载失败';
	} finally {
		loading.value = false;
	}
}

function retryLoad() {
	loadTasks();
}

function goRepair() {
	uni.redirectTo({ url: '/pages/quality/quality' });
}

function modeLabel(task: QualityTask) {
	return parseQualityInput(task).modeLabel || '画质修复';
}

function sourceTitle(task: QualityTask) {
	return parseQualityInput(task).sourceTitle || '源文件';
}

function sourceType(task: QualityTask) {
	return parseQualityInput(task).sourceType === 'video' ? '视频' : '图片';
}

function preview(task: QualityTask) {
	if (!task.resultUrl) {
		uni.showToast({ title: statusText[task.status] || '暂无结果', icon: 'none' });
		return;
	}
	if (parseQualityInput(task).sourceType === 'video') {
		uni.setClipboardData({
			data: task.resultUrl,
			success: () => uni.showToast({ title: '视频地址已复制', icon: 'none' }),
		});
		return;
	}
	uni.previewImage({ urls: [task.resultUrl], current: task.resultUrl });
}
</script>

<template>
	<view class="page">
		<xcx-nav title="最近任务" show-back />

		<view class="content">
			<view v-if="loading" class="state">
				<view class="state-illu">
					<view class="loading-illu">
						<view class="scan-line"></view>
					</view>
				</view>
				<text>加载中...</text>
			</view>
			<view v-else-if="empty" class="state">
				<view class="state-illu empty-illu">
					<view class="empty-photo"></view>
					<view class="empty-spark one"></view>
					<view class="empty-spark two"></view>
				</view>
				<text class="state-title">{{ errorText || '暂无画质修复任务' }}</text>
				<text class="state-desc">{{ errorText ? '可以重试加载，或先导入图片/视频创建一条修复任务。' : '导入图片/视频后，修复进度和结果会展示在这里。' }}</text>
				<view class="state-actions">
					<button class="state-btn primary" @click="goRepair">去修复</button>
					<button class="state-btn secondary" @click="retryLoad">刷新</button>
				</view>
			</view>
			<view v-else class="list">
				<view v-for="task in tasks" :key="task.id" class="task-card" @click="preview(task)">
					<view class="thumb">
						<image
							v-if="task.resultUrl && parseQualityInput(task).sourceType !== 'video'"
							class="thumb-img"
							:src="task.resultUrl"
							mode="aspectFill"
						/>
						<text v-else class="thumb-text">{{ sourceType(task) }}</text>
					</view>
					<view class="task-main">
						<view class="task-head">
							<text class="task-title">{{ modeLabel(task) }}</text>
							<text class="task-status" :class="task.status">{{ statusText[task.status] }}</text>
						</view>
						<text class="task-source">{{ sourceTitle(task) }}</text>
						<text class="task-time">{{ task.createdAt }}</text>
						<text v-if="task.errorMsg" class="task-error">{{ task.errorMsg }}</text>
					</view>
				</view>
			</view>
		</view>
	</view>
</template>

<style lang="scss" scoped>
.page {
	min-height: 100vh;
	background: #f5f6f8;
}

.content {
	padding: 132rpx 28rpx 40rpx;
}

.state {
	margin-top: 160rpx;
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	font-size: 28rpx;
	color: #8a8d94;
	text-align: center;
	background: #fff;
	border-radius: 24rpx;
	padding: 58rpx 36rpx;
	box-shadow: 0 8rpx 24rpx rgba(30, 35, 48, 0.04);
}

.state-illu {
	position: relative;
	width: 176rpx;
	height: 148rpx;
	margin-bottom: 28rpx;
}

.empty-photo,
.loading-illu {
	position: absolute;
	left: 24rpx;
	top: 14rpx;
	width: 128rpx;
	height: 108rpx;
	border-radius: 18rpx;
	background: linear-gradient(135deg, #eef7e6, #d8ddff);
	border: 4rpx solid #fff;
	box-shadow: 0 16rpx 34rpx rgba(70, 76, 104, 0.1);
	box-sizing: border-box;
}

.empty-photo::before,
.empty-photo::after,
.loading-illu::before,
.loading-illu::after,
.empty-spark,
.scan-line {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.empty-photo::before,
.loading-illu::before {
	left: 18rpx;
	bottom: 18rpx;
	width: 74rpx;
	height: 38rpx;
	border-radius: 50% 50% 10rpx 10rpx;
	background: #86b86f;
}

.empty-photo::after,
.loading-illu::after {
	right: 20rpx;
	top: 20rpx;
	width: 24rpx;
	height: 24rpx;
	border-radius: 50%;
	background: #fff4a9;
}

.scan-line {
	left: 18rpx;
	right: 18rpx;
	top: 50rpx;
	height: 6rpx;
	border-radius: 6rpx;
	background: #6258ff;
}

.empty-spark {
	width: 14rpx;
	height: 14rpx;
	border-radius: 50%;
	background: #6258ff;
}

.empty-spark.one {
	left: 18rpx;
	top: 28rpx;
	box-shadow: 120rpx 84rpx 0 -2rpx #9ad66c;
}

.empty-spark.two {
	right: 12rpx;
	top: 48rpx;
	background: #ffb36d;
}

.state-title {
	font-size: 30rpx;
	font-weight: 800;
	color: #20242b;
}

.state-desc {
	margin-top: 14rpx;
	max-width: 520rpx;
	font-size: 25rpx;
	line-height: 1.5;
	color: #8a8d94;
}

.state-actions {
	margin-top: 30rpx;
	display: flex;
	gap: 18rpx;
}

.state-btn {
	width: 184rpx;
	height: 78rpx;
	line-height: 78rpx;
	border-radius: 16rpx;
	font-size: 28rpx;
	font-weight: 800;
	border: 0;
}

.state-btn::after {
	border: 0;
}

.state-btn.primary {
	background: #6258ff;
	color: #fff;
}

.state-btn.secondary {
	background: #f1f2f7;
	color: #25262b;
}

.list {
	display: flex;
	flex-direction: column;
	gap: 20rpx;
}

.task-card {
	display: flex;
	gap: 22rpx;
	padding: 22rpx;
	border-radius: 18rpx;
	background: #fff;
}

.thumb {
	width: 156rpx;
	height: 156rpx;
	border-radius: 16rpx;
	overflow: hidden;
	background: linear-gradient(135deg, #eff7e6, #cfdcff);
	display: flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;
}

.thumb-img {
	width: 100%;
	height: 100%;
}

.thumb-text {
	font-size: 28rpx;
	font-weight: 700;
	color: #25262b;
}

.task-main {
	min-width: 0;
	flex: 1;
	display: flex;
	flex-direction: column;
}

.task-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 16rpx;
}

.task-title {
	font-size: 30rpx;
	font-weight: 700;
	color: #20242b;
}

.task-status {
	padding: 6rpx 14rpx;
	border-radius: 999rpx;
	font-size: 22rpx;
	color: #8a8d94;
	background: #f1f2f5;
	flex-shrink: 0;
}

.task-status.processing,
.task-status.pending {
	color: #6157ff;
	background: #f0efff;
}

.task-status.succeeded {
	color: #178a52;
	background: #e9f8ef;
}

.task-status.failed {
	color: #d94444;
	background: #fff0f0;
}

.task-source {
	margin-top: 18rpx;
	font-size: 26rpx;
	color: #5f636d;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.task-time {
	margin-top: 14rpx;
	font-size: 22rpx;
	color: #a1a3aa;
}

.task-error {
	margin-top: 10rpx;
	font-size: 24rpx;
	color: #d94444;
}
</style>
