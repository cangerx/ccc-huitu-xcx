<script setup lang="ts">
type Lesson = {
	title: string;
	desc: string;
	tag: string;
	minutes: number;
	type: 'image_gen' | 'video_gen' | 'text_gen' | 'quality_repair';
	toolCode: string;
	prompt: string;
};

const quickLessons: Lesson[] = [
	{
		title: '一句话生成电商主图',
		desc: '从商品卖点到首张主图的提示词结构',
		tag: '入门',
		minutes: 3,
		type: 'image_gen',
		toolCode: 'commerce_set',
		prompt: '练习生成电商主图：请围绕一个夏季防晒衣商品，输出清爽高级、主体突出、适合投放的首张主图设计方案',
	},
	{
		title: '爆款图复刻工作流',
		desc: '参考图、产品图、风格描述如何组合',
		tag: '电商',
		minutes: 5,
		type: 'image_gen',
		toolCode: 'replicate',
		prompt: '练习爆款图复刻：根据参考爆款构图和你的产品图，复刻排版节奏、色彩氛围和营销卖点表达',
	},
	{
		title: '真人感带货视频',
		desc: '商品图生成短视频前的素材准备',
		tag: '视频',
		minutes: 4,
		type: 'video_gen',
		toolCode: 'viral_video',
		prompt: '练习真人感带货视频：围绕一款香氛商品生成短视频脚本、镜头节奏、口播卖点和画面素材建议',
	},
	{
		title: '详情页 A+ 文案',
		desc: '快速梳理卖点、场景、痛点和参数',
		tag: '文案',
		minutes: 4,
		type: 'text_gen',
		toolCode: 'detail_a_plus',
		prompt: '练习 A+ 详情页文案：请为一款护肤品梳理核心卖点、使用场景、用户痛点、参数说明和详情页模块结构',
	},
];

const workflows = [
	{ step: '01', title: '选场景', desc: '先选电商、社媒、视频或详情页场景' },
	{ step: '02', title: '补素材', desc: '上传商品图、参考图或人物图，素材越明确效果越稳定' },
	{ step: '03', title: '写需求', desc: '描述受众、风格、卖点和尺寸，避免只写一个关键词' },
	{ step: '04', title: '进空间', desc: '生成结果会沉淀到我的空间，后续可收藏和复用' },
];

function startLesson(item: Lesson) {
	uni.navigateTo({
		url: `/pages/generate/generate?type=${item.type}&toolCode=${encodeURIComponent(item.toolCode)}&prompt=${encodeURIComponent(item.prompt)}`,
	});
}

function openQuality() {
	uni.navigateTo({ url: '/pages/quality/quality' });
}
</script>

<template>
	<view class="academy">
		<xcx-nav title="教程中心" show-back />

		<view class="hero">
			<text class="eyebrow">AI DESIGN ACADEMY</text>
			<text class="title">从第一张图开始，把生成流程跑顺</text>
			<text class="subtitle">教程按真实创作任务组织，直接进入对应工具练习。</text>
		</view>

		<view class="section-head">
			<text>快速上手</text>
			<text class="section-more">4 个任务</text>
		</view>

		<view class="lesson-list">
			<view v-for="item in quickLessons" :key="item.title" class="lesson-card" @click="startLesson(item)">
				<view class="lesson-main">
					<view class="lesson-tag"><text>{{ item.tag }}</text></view>
					<text class="lesson-title">{{ item.title }}</text>
					<text class="lesson-desc">{{ item.desc }}</text>
				</view>
				<view class="lesson-meta">
					<text>{{ item.minutes }}min</text>
					<view class="arrow"></view>
				</view>
			</view>
		</view>

		<view class="section-head workflow-title">
			<text>推荐流程</text>
			<text class="section-more">稳定出图</text>
		</view>

		<view class="workflow">
			<view v-for="item in workflows" :key="item.step" class="workflow-row">
				<text class="step">{{ item.step }}</text>
				<view class="workflow-copy">
					<text class="workflow-name">{{ item.title }}</text>
					<text class="workflow-desc">{{ item.desc }}</text>
				</view>
			</view>
		</view>

		<view class="quality-banner" @click="openQuality">
			<view>
				<text class="quality-title">已有图片不清晰？</text>
				<text class="quality-desc">进入画质修复，提升旧图和商品图清晰度</text>
			</view>
			<view class="quality-arrow"></view>
		</view>
	</view>
</template>

<style lang="scss" scoped>
.academy {
	min-height: 100vh;
	background: linear-gradient(180deg, #eef7ff 0%, #f7f8fb 38%, #f7f8fb 100%);
	padding: 0 30rpx calc(48rpx + env(safe-area-inset-bottom));
	box-sizing: border-box;
}

.hero {
	margin-top: 116rpx;
	border-radius: 30rpx;
	background: #20242b;
	padding: 38rpx 34rpx;
	display: flex;
	flex-direction: column;
	box-sizing: border-box;
}

.eyebrow {
	font-size: 20rpx;
	font-weight: 900;
	color: #93f6b6;
	letter-spacing: 2rpx;
}

.title {
	margin-top: 18rpx;
	font-size: 42rpx;
	font-weight: 900;
	line-height: 1.18;
	color: #fff;
}

.subtitle {
	margin-top: 18rpx;
	font-size: 24rpx;
	line-height: 1.5;
	color: rgba(255, 255, 255, 0.72);
}

.section-head {
	margin-top: 34rpx;
	display: flex;
	align-items: center;
	justify-content: space-between;
}

.section-head text:first-child {
	font-size: 32rpx;
	font-weight: 900;
	color: #20242b;
}

.section-more {
	font-size: 23rpx;
	color: #8a8f99;
}

.lesson-list {
	margin-top: 18rpx;
	display: flex;
	flex-direction: column;
	gap: 18rpx;
}

.lesson-card {
	min-height: 150rpx;
	border-radius: 24rpx;
	background: #fff;
	padding: 24rpx;
	display: flex;
	align-items: center;
	justify-content: space-between;
	box-shadow: 0 12rpx 30rpx rgba(38, 43, 55, 0.04);
	box-sizing: border-box;
}

.lesson-main {
	display: flex;
	flex-direction: column;
	width: 520rpx;
}

.lesson-tag {
	width: max-content;
	height: 34rpx;
	border-radius: 17rpx;
	background: #e9f9ef;
	padding: 0 16rpx;
	display: flex;
	align-items: center;
}

.lesson-tag text {
	font-size: 20rpx;
	font-weight: 800;
	color: #2e8d55;
}

.lesson-title {
	margin-top: 14rpx;
	font-size: 30rpx;
	font-weight: 900;
	color: #20242b;
}

.lesson-desc {
	margin-top: 8rpx;
	font-size: 23rpx;
	line-height: 1.35;
	color: #7c828c;
}

.lesson-meta {
	display: flex;
	align-items: center;
	gap: 14rpx;
	font-size: 23rpx;
	color: #8a8f99;
}

.arrow,
.quality-arrow {
	width: 16rpx;
	height: 16rpx;
	border-right: 4rpx solid #20242b;
	border-top: 4rpx solid #20242b;
	transform: rotate(45deg);
	box-sizing: border-box;
	flex-shrink: 0;
}

.workflow-title {
	margin-top: 40rpx;
}

.workflow {
	margin-top: 18rpx;
	border-radius: 24rpx;
	background: #fff;
	padding: 8rpx 24rpx;
	box-shadow: 0 12rpx 30rpx rgba(38, 43, 55, 0.04);
}

.workflow-row {
	display: flex;
	gap: 22rpx;
	padding: 24rpx 0;
	border-bottom: 2rpx solid #f0f1f4;
}

.workflow-row:last-child {
	border-bottom: 0;
}

.step {
	width: 58rpx;
	height: 42rpx;
	border-radius: 16rpx;
	background: #20242b;
	color: #fff;
	font-size: 21rpx;
	font-weight: 900;
	text-align: center;
	line-height: 42rpx;
}

.workflow-copy {
	flex: 1;
	display: flex;
	flex-direction: column;
}

.workflow-name {
	font-size: 28rpx;
	font-weight: 900;
	color: #20242b;
}

.workflow-desc {
	margin-top: 8rpx;
	font-size: 23rpx;
	line-height: 1.38;
	color: #7c828c;
}

.quality-banner {
	margin-top: 28rpx;
	border-radius: 26rpx;
	background: linear-gradient(135deg, #e5ffef, #e6f2ff);
	padding: 28rpx 30rpx;
	display: flex;
	align-items: center;
	justify-content: space-between;
}

.quality-title,
.quality-desc {
	display: block;
}

.quality-title {
	font-size: 30rpx;
	font-weight: 900;
	color: #20242b;
}

.quality-desc {
	margin-top: 10rpx;
	font-size: 23rpx;
	color: #69717c;
}
</style>
