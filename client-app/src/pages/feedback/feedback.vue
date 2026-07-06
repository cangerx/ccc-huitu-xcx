<script setup lang="ts">
import { computed, ref } from 'vue';
import { onShow } from '@dcloudio/uni-app';
import { apiGetFeedbackList, apiGetFeedbackSubscribeConfig, apiSubmitFeedback, type FeedbackRecord, type FeedbackSubscribeConfig } from '@/api/engagement';
import { uploadAssetFile } from '@/utils/upload';

type FeedbackType = 'bug' | 'experience' | 'billing' | 'idea';

const content = ref('');
const contact = ref('');
const images = ref<string[]>([]);
const submitting = ref(false);
const uploading = ref(false);
const activeType = ref<FeedbackType>('bug');
const showSuccessSheet = ref(false);
const submittedRecord = ref<FeedbackRecord | null>(null);
const historyLoading = ref(false);
const feedbackHistory = ref<FeedbackRecord[]>([]);
const historyTotal = ref(0);
const subscribeConfig = ref<FeedbackSubscribeConfig | null>(null);

const feedbackTypes: Array<{ key: FeedbackType; label: string; desc: string; tone: string }> = [
	{ key: 'bug', label: '问题反馈', desc: '无法点击 / 页面异常 / 卡顿', tone: 'red' },
	{ key: 'experience', label: '体验优化', desc: 'UI细节 / 操作不顺 / 文案建议', tone: 'blue' },
	{ key: 'billing', label: '会员支付', desc: '套餐 / 支付 / 权益兑换', tone: 'gold' },
	{ key: 'idea', label: '功能建议', desc: '想要的新工具或新模板', tone: 'green' },
];

const quickIssues = [
	'首页无法下滑或点击空白无反馈',
	'底部导航跳转异常或遮挡内容',
	'生成结果不符合提示词预期',
	'会员权益、支付或兑换遇到问题',
];

const activeTypeLabel = computed(() => feedbackTypes.find(item => item.key === activeType.value)?.label || '问题反馈');
const canSubmit = computed(() => !!content.value.trim() && !submitting.value && !uploading.value);
const sheetOpen = computed(() => showSuccessSheet.value);
const historyEmpty = computed(() => !historyLoading.value && feedbackHistory.value.length === 0);

onShow(() => {
	loadFeedbackHistory();
	loadFeedbackSubscribeConfig();
});

function selectType(type: FeedbackType) {
	activeType.value = type;
}

function applyQuickIssue(text: string) {
	const current = content.value.trim();
	content.value = current ? `${current}\n${text}` : text;
}

async function submit() {
	if (!content.value.trim()) {
		uni.showToast({ title: '请输入反馈内容', icon: 'none' });
		return;
	}
	if (submitting.value) return;
	submitting.value = true;
	try {
		await requestFeedbackReplySubscribe();
		const record = await apiSubmitFeedback(`【${activeTypeLabel.value}】${content.value.trim()}`, contact.value.trim(), images.value);
		submittedRecord.value = record;
		content.value = '';
		contact.value = '';
		images.value = [];
		showSuccessSheet.value = true;
		loadFeedbackHistory();
	} finally {
		submitting.value = false;
	}
}

async function loadFeedbackSubscribeConfig() {
	try {
		subscribeConfig.value = await apiGetFeedbackSubscribeConfig();
	} catch {
		subscribeConfig.value = null;
	}
}

async function requestFeedbackReplySubscribe() {
	let cfg = subscribeConfig.value;
	if (!cfg) {
		try {
			cfg = await apiGetFeedbackSubscribeConfig();
			subscribeConfig.value = cfg;
		} catch {
			return;
		}
	}
	const templateId = cfg?.enabled ? cfg.feedbackReplyTemplateId?.trim() : '';
	if (!templateId || typeof (uni as any).requestSubscribeMessage !== 'function') return;
	await new Promise<void>(resolve => {
		(uni as any).requestSubscribeMessage({
			tmplIds: [templateId],
			complete: () => resolve(),
		});
	});
}

async function loadFeedbackHistory() {
	if (historyLoading.value) return;
	historyLoading.value = true;
	try {
		const page = await apiGetFeedbackList(1, 6);
		feedbackHistory.value = page.records || [];
		historyTotal.value = page.total || 0;
	} catch {
		feedbackHistory.value = [];
		historyTotal.value = 0;
	} finally {
		historyLoading.value = false;
	}
}

function chooseImages() {
	if (uploading.value) {
		uni.showToast({ title: '图片上传中，请稍候', icon: 'none' });
		return;
	}
	if (images.value.length >= 3) {
		uni.showToast({ title: '最多添加3张截图', icon: 'none' });
		return;
	}
	uni.chooseImage({
		count: 3 - images.value.length,
		sizeType: ['compressed'],
		sourceType: ['album', 'camera'],
		success: async res => {
			uploading.value = true;
			try {
				const tempFiles = Array.isArray(res.tempFiles) ? res.tempFiles : [];
				for (let index = 0; index < res.tempFilePaths.length; index += 1) {
					const path = res.tempFilePaths[index];
					const file = (tempFiles[index] || {}) as { size?: number; name?: string };
					const url = await uploadFeedbackImage(path, file.size, file.name);
					images.value.push(url);
				}
			} catch (e: any) {
				uni.showToast({ title: e?.message || '图片上传失败', icon: 'none' });
			} finally {
				uploading.value = false;
			}
		},
	});
}

function removeImage(index: number) {
	images.value.splice(index, 1);
}

function previewImage(url: string) {
	uni.previewImage({ urls: images.value, current: url });
}

function continueFeedback() {
	showSuccessSheet.value = false;
	submittedRecord.value = null;
}

function goHome() {
	showSuccessSheet.value = false;
	uni.reLaunch({ url: '/pages/home/home' });
}

function feedbackStatusLabel(status: string) {
	return status === 'handled' ? '已回复' : '处理中';
}

function feedbackStatusClass(status: string) {
	return status === 'handled' ? 'handled' : 'pending';
}

function feedbackTitle(record: FeedbackRecord) {
	const text = record.content.replace(/^【[^】]+】/, '').trim();
	if (!text) return `反馈 #${record.id}`;
	return text.length > 34 ? `${text.slice(0, 34)}...` : text;
}

function feedbackImages(record: FeedbackRecord) {
	return record.images
		.split(',')
		.map(item => item.trim())
		.filter(Boolean);
}

function previewHistoryImage(record: FeedbackRecord, url: string) {
	const urls = feedbackImages(record);
	if (!urls.length) return;
	uni.previewImage({ urls, current: url });
}

function formatFeedbackTime(value?: string) {
	if (!value) return '';
	const date = new Date(value);
	if (Number.isNaN(date.getTime())) return '';
	const pad = (num: number) => String(num).padStart(2, '0');
	return `${date.getMonth() + 1}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

async function uploadFeedbackImage(path: string, sizeBytes?: number, name?: string) {
	const result = await uploadAssetFile({
		path,
		name: name || `feedback_${Date.now()}.jpg`,
		assetType: 'image',
		mimeType: 'image/jpeg',
		sizeBytes,
	});
	return result.url;
}
</script>

<template>
	<view class="page" :class="{ 'sheet-open': sheetOpen }">
		<xcx-nav show-back title="意见与反馈" />

		<view class="hero-card">
			<view class="hero-copy">
				<text class="hero-title">把问题说清楚，我们尽快优化</text>
				<text class="hero-desc">可附带截图，帮助定位首页、弹窗、导航、生成链路里的细节问题。</text>
			</view>
			<view class="hero-bubble">
				<view class="bubble-line one"></view>
				<view class="bubble-line two"></view>
			</view>
		</view>

		<view class="panel">
			<text class="label">反馈类型</text>
			<view class="type-grid">
				<view
					v-for="item in feedbackTypes"
					:key="item.key"
					class="type-card"
					:class="[`tone-${item.tone}`, { active: activeType === item.key }]"
					@click="selectType(item.key)"
				>
					<view class="type-icon"><view></view></view>
					<text class="type-title">{{ item.label }}</text>
					<text class="type-desc">{{ item.desc }}</text>
				</view>
			</view>
		</view>

		<view class="panel">
			<text class="label">反馈内容</text>
			<view class="quick-row">
				<view v-for="item in quickIssues" :key="item" class="quick-chip" @click="applyQuickIssue(item)">
					<text>{{ item }}</text>
				</view>
			</view>
			<textarea
				v-if="!sheetOpen"
				v-model="content"
				class="textarea"
				placeholder="请描述遇到的问题、建议或想要的功能"
				placeholder-class="placeholder"
				:maxlength="500"
			/>
			<view v-else class="textarea textarea-static"><text>{{ content || '请描述遇到的问题、建议或想要的功能' }}</text></view>
			<text class="counter">{{ content.length }}/500</text>
		</view>

		<view class="panel">
			<text class="label">联系方式</text>
			<input v-if="!sheetOpen" v-model="contact" class="input" placeholder="微信、手机号或邮箱，选填" placeholder-class="placeholder" />
			<view v-else class="input input-static"><text>{{ contact || '微信、手机号或邮箱，选填' }}</text></view>
		</view>

		<view class="panel">
			<view class="image-head">
				<text class="label">问题截图</text>
				<text class="image-count">{{ images.length }}/3</text>
			</view>
			<view class="image-grid">
				<view v-for="(url, index) in images" :key="url" class="image-item">
					<image class="image" :src="url" mode="aspectFill" @click="previewImage(url)" />
					<view class="remove" @click.stop="removeImage(index)"><xcx-close-icon class="close-icon" /></view>
				</view>
				<view v-if="images.length < 3" class="add-image" @click="chooseImages">
					<view class="add-icon"></view>
					<text class="add-text">{{ uploading ? '上传中' : '添加图片' }}</text>
				</view>
			</view>
		</view>

		<button class="submit" :loading="submitting || uploading" :disabled="!canSubmit" @click="submit">提交反馈</button>

		<view class="panel history-panel">
			<view class="history-head">
				<view>
					<text class="label">我的反馈</text>
					<text class="history-total">{{ historyTotal }} 条记录</text>
				</view>
				<view class="history-refresh" @click="loadFeedbackHistory"><view class="refresh-icon"></view></view>
			</view>
			<view v-if="historyLoading" class="history-state">加载中...</view>
			<view v-else-if="historyEmpty" class="history-state">暂无反馈记录</view>
			<view v-else class="history-list">
				<view v-for="record in feedbackHistory" :key="record.id" class="history-item">
					<view class="history-item-head">
						<text class="history-title">{{ feedbackTitle(record) }}</text>
						<text class="status-tag" :class="feedbackStatusClass(record.status)">{{ feedbackStatusLabel(record.status) }}</text>
					</view>
					<text class="history-time">#{{ record.id }} · {{ formatFeedbackTime(record.createdAt) }}</text>
					<view v-if="feedbackImages(record).length" class="history-images">
						<image
							v-for="url in feedbackImages(record)"
							:key="url"
							class="history-image"
							:src="url"
							mode="aspectFill"
							@click="previewHistoryImage(record, url)"
						/>
					</view>
					<view v-if="record.status === 'handled' && record.reply" class="reply-box">
						<text class="reply-label">客服回复</text>
						<text class="reply-content">{{ record.reply }}</text>
						<text v-if="record.handledAt" class="reply-time">{{ formatFeedbackTime(record.handledAt) }}</text>
					</view>
				</view>
			</view>
		</view>

		<view v-if="showSuccessSheet" class="feedback-success-mask" @touchmove.stop.prevent @tap="continueFeedback" @touchend.stop.prevent="continueFeedback">
			<view class="feedback-success-sheet" @touchmove.stop @tap.stop @touchend.stop>
				<view class="success-illu">
					<view class="success-check"></view>
					<view class="success-card one"></view>
					<view class="success-card two"></view>
				</view>
				<text class="success-title">反馈已提交</text>
				<text class="success-desc">编号 #{{ submittedRecord?.id || '-' }}，我们会结合截图和联系方式尽快处理。</text>
				<view class="success-actions">
					<button class="success-btn secondary" @click="continueFeedback">继续反馈</button>
					<button class="success-btn primary" @click="goHome">回到首页</button>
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

.page.sheet-open {
	height: 100vh;
	overflow: hidden;
}

.hero-card {
	margin-top: 24rpx;
	min-height: 188rpx;
	border-radius: 28rpx;
	background:
		radial-gradient(circle at 88% 16%, rgba(147, 246, 182, 0.34), transparent 22%),
		linear-gradient(135deg, #20242b, #596777);
	padding: 34rpx 30rpx;
	box-sizing: border-box;
	display: flex;
	align-items: center;
	justify-content: space-between;
	overflow: hidden;
}

.hero-copy {
	width: 470rpx;
	display: flex;
	flex-direction: column;
}

.hero-title {
	font-size: 36rpx;
	line-height: 1.2;
	font-weight: 900;
	color: #fff;
}

.hero-desc {
	margin-top: 16rpx;
	font-size: 24rpx;
	line-height: 1.45;
	color: rgba(255, 255, 255, 0.72);
}

.hero-bubble {
	position: relative;
	width: 126rpx;
	height: 112rpx;
	border-radius: 30rpx 30rpx 30rpx 8rpx;
	background: #fff;
	box-shadow: 0 18rpx 42rpx rgba(0, 0, 0, 0.12);
}

.hero-bubble::before,
.hero-bubble::after,
.bubble-line {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.hero-bubble::before {
	left: 24rpx;
	top: 24rpx;
	width: 26rpx;
	height: 26rpx;
	border-radius: 50%;
	background: #93f6b6;
	box-shadow: 38rpx 0 0 #6258ff;
}

.hero-bubble::after {
	left: 26rpx;
	bottom: -13rpx;
	width: 28rpx;
	height: 28rpx;
	border-radius: 0 0 0 8rpx;
	background: #fff;
	transform: rotate(45deg);
}

.bubble-line {
	left: 24rpx;
	right: 24rpx;
	height: 8rpx;
	border-radius: 8rpx;
	background: #dfe3eb;
}

.bubble-line.one {
	top: 66rpx;
}

.bubble-line.two {
	top: 86rpx;
	right: 42rpx;
}

.panel {
	margin-top: 24rpx;
	background: #fff;
	border-radius: 18rpx;
	padding: 28rpx;
	box-shadow: 0 8rpx 24rpx rgba(30, 35, 48, 0.04);
}

.label {
	display: block;
	font-size: 30rpx;
	font-weight: 800;
	color: #20242b;
}

.type-grid {
	margin-top: 22rpx;
	display: grid;
	grid-template-columns: repeat(2, 1fr);
	gap: 16rpx;
}

.type-card {
	position: relative;
	min-height: 138rpx;
	border-radius: 20rpx;
	background: #f8f9fc;
	border: 3rpx solid transparent;
	padding: 22rpx 20rpx;
	box-sizing: border-box;
	display: flex;
	flex-direction: column;
}

.type-card.active {
	border-color: #20242b;
	background: #fff;
}

.type-icon {
	position: relative;
	width: 42rpx;
	height: 42rpx;
	border-radius: 14rpx;
	background: #e9edf4;
}

.type-icon::before,
.type-icon::after,
.type-icon view {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.type-icon::before {
	left: 10rpx;
	top: 10rpx;
	width: 22rpx;
	height: 22rpx;
	border-radius: 50%;
	border: 4rpx solid #20242b;
}

.type-icon::after {
	right: 7rpx;
	bottom: 7rpx;
	width: 13rpx;
	height: 4rpx;
	border-radius: 4rpx;
	background: #20242b;
	transform: rotate(45deg);
}

.type-icon view {
	right: -5rpx;
	top: -5rpx;
	width: 16rpx;
	height: 16rpx;
	border-radius: 50%;
	background: #6258ff;
}

.tone-red .type-icon view {
	background: #ff6b6b;
}

.tone-blue .type-icon view {
	background: #5ea4ff;
}

.tone-gold .type-icon view {
	background: #ffbd70;
}

.tone-green .type-icon view {
	background: #69d88f;
}

.type-title {
	margin-top: 14rpx;
	font-size: 27rpx;
	font-weight: 900;
	color: #20242b;
}

.type-desc {
	margin-top: 8rpx;
	font-size: 22rpx;
	line-height: 1.36;
	color: #8d8f96;
}

.quick-row {
	margin-top: 20rpx;
	display: flex;
	flex-wrap: wrap;
	gap: 12rpx;
}

.quick-chip {
	max-width: 100%;
	min-height: 52rpx;
	border-radius: 28rpx;
	background: #f3f5f8;
	padding: 0 18rpx;
	display: flex;
	align-items: center;
}

.quick-chip text {
	font-size: 23rpx;
	color: #626772;
}

.textarea {
	margin-top: 22rpx;
	width: 100%;
	height: 280rpx;
	font-size: 28rpx;
	color: #30343b;
	line-height: 1.55;
}

.textarea-static {
	box-sizing: border-box;
	color: #b2b5bd;
	overflow: hidden;
}

.textarea-static text {
	font-size: 28rpx;
	line-height: 1.55;
	color: #b2b5bd;
}

.counter {
	display: block;
	margin-top: 12rpx;
	text-align: right;
	font-size: 24rpx;
	color: #a0a3aa;
}

.input {
	margin-top: 22rpx;
	height: 76rpx;
	font-size: 28rpx;
	color: #30343b;
}

.input-static {
	display: flex;
	align-items: center;
	color: #b2b5bd;
}

.input-static text {
	font-size: 28rpx;
	color: #b2b5bd;
}

.image-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
}

.image-count {
	font-size: 24rpx;
	color: #a0a3aa;
}

.image-grid {
	margin-top: 22rpx;
	display: grid;
	grid-template-columns: repeat(3, 1fr);
	gap: 16rpx;
}

.image-item,
.add-image {
	position: relative;
	aspect-ratio: 1;
	border-radius: 16rpx;
	overflow: hidden;
	background: #f3f5f8;
}

.image {
	width: 100%;
	height: 100%;
}

.remove {
	position: absolute;
	right: 8rpx;
	top: 8rpx;
	width: 34rpx;
	height: 34rpx;
	border-radius: 50%;
	background: rgba(0, 0, 0, 0.55);
	color: #fff;
	display: flex;
	align-items: center;
	justify-content: center;
}

.remove .close-icon {
	width: 18rpx;
	height: 18rpx;
}

.remove .close-icon::before,
.remove .close-icon::after {
	width: 20rpx;
	height: 3rpx;
}

.add-image {
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	color: #8d8f96;
}

.add-icon {
	position: relative;
	width: 44rpx;
	height: 44rpx;
}

.add-icon::before,
.add-icon::after {
	content: '';
	position: absolute;
	left: 50%;
	top: 50%;
	width: 34rpx;
	height: 5rpx;
	border-radius: 5rpx;
	background: #8d8f96;
	transform: translate(-50%, -50%);
}

.add-icon::after {
	width: 5rpx;
	height: 34rpx;
}

.add-text {
	margin-top: 8rpx;
	font-size: 24rpx;
}

.placeholder {
	color: #b2b5bd;
}

.submit {
	margin-top: 38rpx;
	height: 96rpx;
	line-height: 96rpx;
	border-radius: 18rpx;
	background: #20242b;
	color: #fff;
	font-size: 30rpx;
	font-weight: 800;
}

.submit::after {
	border: 0;
}

.submit[disabled] {
	background: #c7cbd2;
	color: #fff;
}

.history-panel {
	padding-bottom: 12rpx;
}

.history-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 18rpx;
}

.history-total {
	display: block;
	margin-top: 8rpx;
	font-size: 24rpx;
	color: #8f949d;
}

.history-refresh {
	width: 58rpx;
	height: 58rpx;
	border-radius: 50%;
	background: #f3f5f8;
	color: #20242b;
	display: flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;
}

.refresh-icon {
	position: relative;
	width: 30rpx;
	height: 30rpx;
	border: 4rpx solid currentColor;
	border-right-color: transparent;
	border-radius: 50%;
	box-sizing: border-box;
}

.refresh-icon::after {
	content: '';
	position: absolute;
	right: -4rpx;
	top: -5rpx;
	width: 12rpx;
	height: 12rpx;
	border-top: 4rpx solid currentColor;
	border-right: 4rpx solid currentColor;
	transform: rotate(22deg);
	box-sizing: border-box;
}

.history-state {
	height: 118rpx;
	display: flex;
	align-items: center;
	justify-content: center;
	font-size: 26rpx;
	color: #9297a1;
}

.history-list {
	margin-top: 22rpx;
	display: flex;
	flex-direction: column;
	gap: 18rpx;
}

.history-item {
	border-radius: 18rpx;
	background: #f8f9fc;
	border: 2rpx solid #eef1f6;
	padding: 22rpx;
	box-sizing: border-box;
}

.history-item-head {
	display: flex;
	align-items: flex-start;
	gap: 14rpx;
}

.history-title {
	min-width: 0;
	flex: 1;
	font-size: 28rpx;
	line-height: 1.42;
	font-weight: 800;
	color: #242830;
}

.status-tag {
	height: 44rpx;
	line-height: 44rpx;
	border-radius: 24rpx;
	padding: 0 16rpx;
	font-size: 22rpx;
	font-weight: 800;
	flex-shrink: 0;
}

.status-tag.pending {
	background: #fff4df;
	color: #a76a12;
}

.status-tag.handled {
	background: #e8f8ee;
	color: #24884b;
}

.history-time {
	display: block;
	margin-top: 8rpx;
	font-size: 23rpx;
	color: #9aa0aa;
}

.history-images {
	margin-top: 16rpx;
	display: flex;
	gap: 12rpx;
	flex-wrap: wrap;
}

.history-image {
	width: 104rpx;
	height: 104rpx;
	border-radius: 14rpx;
	background: #edf0f5;
}

.reply-box {
	margin-top: 18rpx;
	border-radius: 16rpx;
	background: #fff;
	padding: 18rpx;
	box-sizing: border-box;
	border-left: 6rpx solid #69d88f;
	display: flex;
	flex-direction: column;
}

.reply-label {
	font-size: 23rpx;
	font-weight: 900;
	color: #24884b;
}

.reply-content {
	margin-top: 8rpx;
	font-size: 26rpx;
	line-height: 1.48;
	color: #3a404a;
	word-break: break-word;
}

.reply-time {
	margin-top: 10rpx;
	font-size: 22rpx;
	color: #a0a5ad;
}

.feedback-success-mask {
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

.feedback-success-sheet {
	width: 750rpx;
	border-radius: 34rpx 34rpx 0 0;
	background: #fff;
	padding: 46rpx 36rpx calc(36rpx + env(safe-area-inset-bottom));
	box-sizing: border-box;
	display: flex;
	flex-direction: column;
	align-items: center;
}

.success-illu {
	position: relative;
	width: 190rpx;
	height: 150rpx;
}

.success-card {
	position: absolute;
	width: 110rpx;
	height: 120rpx;
	border-radius: 22rpx;
	background: linear-gradient(180deg, #f8fbff, #dbe9ff);
	border: 4rpx solid #fff;
	box-shadow: 0 18rpx 36rpx rgba(64, 73, 98, 0.12);
	box-sizing: border-box;
}

.success-card.one {
	left: 20rpx;
	top: 16rpx;
	transform: rotate(-8deg);
}

.success-card.two {
	right: 18rpx;
	top: 4rpx;
	background: linear-gradient(180deg, #fff8ed, #ffe0c4);
	transform: rotate(8deg);
}

.success-check {
	position: absolute;
	left: 61rpx;
	top: 38rpx;
	width: 72rpx;
	height: 72rpx;
	border-radius: 50%;
	background: #68d884;
	z-index: 4;
}

.success-check::after {
	content: '';
	position: absolute;
	left: 23rpx;
	top: 19rpx;
	width: 24rpx;
	height: 36rpx;
	border-right: 7rpx solid #fff;
	border-bottom: 7rpx solid #fff;
	transform: rotate(45deg);
	box-sizing: border-box;
}

.success-title {
	margin-top: 10rpx;
	font-size: 34rpx;
	font-weight: 900;
	color: #20242b;
}

.success-desc {
	margin-top: 14rpx;
	max-width: 560rpx;
	font-size: 26rpx;
	line-height: 1.5;
	color: #7d828c;
	text-align: center;
}

.success-actions {
	margin-top: 34rpx;
	width: 100%;
	display: flex;
	gap: 18rpx;
}

.success-btn {
	flex: 1;
	height: 88rpx;
	line-height: 88rpx;
	border-radius: 18rpx;
	font-size: 29rpx;
	font-weight: 900;
	border: 0;
}

.success-btn::after {
	border: 0;
}

.success-btn.primary {
	background: #20242b;
	color: #fff;
}

.success-btn.secondary {
	background: #f2f3f7;
	color: #25262b;
}

</style>
