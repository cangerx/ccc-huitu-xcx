<script setup lang="ts">
import { computed, ref } from 'vue';
import { onShow } from '@dcloudio/uni-app';
import { apiGetVIPPlans, type VIPPlan } from '@/api/vip';
import { isLogin } from '@/utils/auth';
import { currentPayMethodText, getAvailablePayMethods, payVIPPlan, type PayChannel } from '@/utils/pay';

type VipInfoType = 'contact' | 'member' | 'privacy' | 'redeem';

const selectedKey = ref('yearly');
const selectedMemberType = ref<'basic' | 'pro'>('basic');
const agreed = ref(false);
const loggedIn = ref(false);
const payLoading = ref(false);
const plans = ref<VIPPlan[]>([]);
const payMethods = getAvailablePayMethods();
const selectedPayChannel = ref<PayChannel>(payMethods.find(item => item.enabled)?.channel || payMethods[0]?.channel || 'wechat');
const showPaySheet = ref(false);
const showVipInfoSheet = ref(false);
const activeVipInfo = ref<VipInfoType>('contact');
const redeemCode = ref('');
const supportWechat = 'CangtuDesignAI';
const supportEmail = 'support@cangtu-design.cn';
let pageCloseLocked = false;

const fallbackPlans: VIPPlan[] = [
	{ id: 1, key: 'monthly', memberType: 'basic', name: '连续包月', price: '30', original: '原价¥48', unit: '¥1/天', durationDays: 30, points: 120, tag: '限时优惠', benefits: ['每日300苍豆', '会员模板素材', '商用权益'] } as VIPPlan,
	{ id: 2, key: 'yearly', memberType: 'basic', name: '连续包年', price: '1.1', original: '原价¥358', unit: '¥0.6/天', durationDays: 365, points: 330, tag: '¥1.1试用7天', trialDays: 7, autoRenewPrice: '218', benefits: ['每月330苍豆', '会员多端通用', '商用模板与素材'] } as VIPPlan,
	{ id: 3, key: 'quarterly', memberType: 'basic', name: '连续包季', price: '68', original: '原价¥128', unit: '¥0.73/天', durationDays: 90, points: 330, tag: '超值', benefits: ['每日300苍豆', '会员模板素材', '商用权益'] } as VIPPlan,
	{ id: 4, key: 'pro_monthly', memberType: 'pro', name: '高级月卡', price: '58', original: '原价¥88', unit: '¥1.93/天', durationDays: 30, points: 260, tag: '高质感', benefits: ['高级模型优先用', '商拍质感增强', '批量生成加速'] } as VIPPlan,
	{ id: 5, key: 'pro_yearly', memberType: 'pro', name: '高级年卡', price: '198', original: '原价¥588', unit: '¥0.54/天', durationDays: 365, points: 1200, tag: '推荐', benefits: ['高级模型优先用', '超清商品图', '团队商用权益'] } as VIPPlan,
	{ id: 6, key: 'pro_quarterly', memberType: 'pro', name: '高级季卡', price: '98', original: '原价¥188', unit: '¥1.09/天', durationDays: 90, points: 520, tag: '省心', benefits: ['高级模型优先用', '视频生成提速', '专属素材库'] } as VIPPlan,
];

const memberSegments = [
	{ key: 'basic', label: '基础会员' },
	{ key: 'pro', label: '高级会员' },
] as const;

const selected = computed(() => Math.max(0, plans.value.findIndex(plan => plan.key === selectedKey.value)));
const displayPlans = computed(() => {
	const matched = plans.value.filter(plan => plan.memberType === selectedMemberType.value);
	return matched.length ? matched : plans.value;
});
const activePlan = computed(() => plans.value.find(plan => plan.key === selectedKey.value) || displayPlans.value[0]);
const benefits = computed(() => activePlan.value?.benefits?.length ? activePlan.value.benefits : selectedMemberType.value === 'pro' ? ['高级模型优先用', '超清商品图', '团队商用权益'] : ['会员多端通用', '商用模板与素材']);
const featureTitle = computed(() => selectedMemberType.value === 'pro' ? '高级功能，质感升级' : '设计功能，无限畅用');
const giftText = computed(() => {
	const plan = activePlan.value;
	if (!plan) return '开通会员后赠送苍豆，可用于 AI 生成任务。';
	if (plan.trialDays && plan.autoRenewPrice) {
		return `试用期间赠送120苍豆，${plan.trialDays}天有效；开通会员后每月赠送${plan.points || 330}苍豆，月内有效`;
	}
	return `开通${plan.name}赠送${plan.points || 0}苍豆，有效期随会员套餐周期。`;
});
const agreementText = computed(() => {
	const plan = activePlan.value;
	if (!plan) return '同意《会员协议（含自动续费协议）》。';
	if (plan.trialDays && plan.autoRenewPrice) {
		return `同意《会员协议（含自动续费协议）》，¥${plan.price}试用${plan.trialDays}天，到期自动续费¥${plan.autoRenewPrice}/年，购买后可在此页面管理续费。`;
	}
	return `同意《会员协议》，确认购买${plan.name}。`;
});
const buyTitle = computed(() => {
	const plan = activePlan.value;
	if (!plan) return '请选择套餐';
	if (plan.trialDays) return `¥${plan.price}试用`;
	return `¥${plan.price}开通`;
});
const buySub = computed(() => {
	const plan = activePlan.value;
	if (!plan) return '';
	if (plan.trialDays && plan.autoRenewPrice) return `第${plan.trialDays}天自动续费，¥${plan.autoRenewPrice}/年`;
	return `${plan.durationDays || 0}天会员，赠送${plan.points || 0}苍豆`;
});
const selectedPayMethod = computed(() => payMethods.find(item => item.channel === selectedPayChannel.value) || payMethods[0]);
const payMethodText = computed(() => currentPayMethodText(selectedPayChannel.value));
const anySheetOpen = computed(() => showPaySheet.value || showVipInfoSheet.value);
const vipInfoTitle = computed(() => ({
	contact: '联系我们',
	member: '会员协议',
	privacy: '隐私条款',
	redeem: '权益兑换',
}[activeVipInfo.value]));

onShow(async () => {
	loggedIn.value = isLogin();
	try {
		const data = await apiGetVIPPlans();
		plans.value = mergePlans(data);
	} catch (e) {
		plans.value = fallbackPlans;
	}
	ensureSelectedPlan();
});

function mergePlans(records?: VIPPlan[]) {
	if (!records?.length) return fallbackPlans;
	const map = new Map<string, VIPPlan>();
	fallbackPlans.forEach(plan => map.set(plan.key, plan));
	records.forEach(plan => {
		if (!plan?.key) return;
		map.set(plan.key, {
			...(map.get(plan.key) || {}),
			...plan,
			memberType: plan.memberType || map.get(plan.key)?.memberType || 'basic',
			benefits: plan.benefits?.length ? plan.benefits : map.get(plan.key)?.benefits,
		} as VIPPlan);
	});
	return Array.from(map.values());
}

function ensureSelectedPlan() {
	if (displayPlans.value.some(plan => plan.key === selectedKey.value)) return;
	const preferred = displayPlans.value.find(plan => plan.key.includes('year')) || displayPlans.value[0];
	selectedKey.value = preferred?.key || '';
}

function selectMemberType(type: 'basic' | 'pro') {
	if (selectedMemberType.value === type) return;
	selectedMemberType.value = type;
	ensureSelectedPlan();
}

function closeVipPage() {
	if (pageCloseLocked) return;
	pageCloseLocked = true;
	const pages = getCurrentPages();
	if (pages.length > 1) {
		uni.navigateBack();
		setTimeout(() => {
			pageCloseLocked = false;
		}, 120);
		return;
	}
	uni.reLaunch({ url: '/pages/profile/profile' });
	setTimeout(() => {
		pageCloseLocked = false;
	}, 120);
}

function goLogin() {
	if (!loggedIn.value) {
		uni.navigateTo({ url: '/pages/login/login' });
	}
}

function openPayMethodSheet() {
	if (payLoading.value) return;
	showVipInfoSheet.value = false;
	showPaySheet.value = true;
}

function closePayMethodSheet() {
	showPaySheet.value = false;
}

function selectPayMethod(channel: PayChannel) {
	const method = payMethods.find(item => item.channel === channel);
	if (!method?.enabled) {
		uni.showToast({ title: '当前环境暂不支持该支付方式', icon: 'none' });
		return;
	}
	selectedPayChannel.value = channel;
	showPaySheet.value = false;
}

function openVipInfoSheet(type: VipInfoType) {
	if (payLoading.value) return;
	uni.hideKeyboard?.();
	showPaySheet.value = false;
	activeVipInfo.value = type;
	showVipInfoSheet.value = true;
}

function closeVipInfoSheet() {
	showVipInfoSheet.value = false;
}

function copyVipContact(kind: 'wechat' | 'email' = 'wechat') {
	const data = kind === 'wechat' ? supportWechat : supportEmail;
	uni.setClipboardData({
		data,
		success: () => uni.showToast({ title: kind === 'wechat' ? '客服微信已复制' : '邮箱已复制', icon: 'none' }),
	});
}

function openVipLoginFromSheet() {
	showVipInfoSheet.value = false;
	uni.navigateTo({ url: '/pages/login/login' });
}

function submitRedeem() {
	const code = redeemCode.value.trim();
	if (!code) {
		uni.showToast({ title: '请输入兑换码', icon: 'none' });
		return;
	}
	if (!loggedIn.value) {
		uni.showToast({ title: '请先登录后兑换', icon: 'none' });
		openVipLoginFromSheet();
		return;
	}
	redeemCode.value = '';
	showVipInfoSheet.value = false;
	uni.showToast({ title: '兑换申请已提交', icon: 'none' });
}

async function buy() {
	if (!loggedIn.value) {
		uni.navigateTo({ url: '/pages/login/login' });
		return;
	}
	if (!activePlan.value) {
		uni.showToast({ title: '请选择会员套餐', icon: 'none' });
		return;
	}
	if (!agreed.value) {
		uni.showToast({ title: '请先同意会员协议', icon: 'none' });
		return;
	}
	if (payLoading.value) return;
	if (!selectedPayMethod.value?.enabled) {
		openPayMethodSheet();
		uni.showToast({ title: '请选择可用支付方式', icon: 'none' });
		return;
	}

	payLoading.value = true;
	try {
		const paid = await payVIPPlan(activePlan.value.id, selectedPayChannel.value);
		const title = paid.points.balance > 0 ? `开通成功，余额${paid.points.balance}` : '开通成功';
		uni.showToast({ title, icon: 'none' });
	} catch (e: any) {
		uni.showToast({ title: e?.message || '支付失败，请稍后重试', icon: 'none' });
	} finally {
		payLoading.value = false;
	}
}

function benefitIconClass(item: string) {
	if (item.includes('豆')) return 'benefit-icon-bean';
	if (item.includes('通用')) return 'benefit-icon-phone';
	if (item.includes('素材') || item.includes('权益') || item.includes('模板') || item.includes('库')) return 'benefit-icon-shield';
	return 'benefit-icon-spark';
}
</script>

<template>
	<view class="vip-page" :class="{ 'sheet-open': anySheetOpen }">
		<view class="dark-bg"></view>
		<xcx-nav light>
			<template #right>
				<view class="close" @tap.stop="closeVipPage" @touchend.stop.prevent="closeVipPage"><xcx-close-icon class="close-icon" /></view>
			</template>
		</xcx-nav>

		<view class="content">
			<view class="brand-row">
				<text class="brand">苍图设计室</text>
				<view class="diamond"></view>
				<text class="vip-word">VIP</text>
			</view>

			<view class="segment">
				<view
					v-for="item in memberSegments"
					:key="item.key"
					class="seg"
					:class="{ 'seg-active': selectedMemberType === item.key }"
					@click="selectMemberType(item.key)"
				>
					<text>{{ item.label }}</text>
				</view>
			</view>

			<view class="feature-card">
				<view class="feature-copy">
					<text class="feature-title">{{ featureTitle }}</text>
					<view class="feature-chip"><view class="chip-diamond"></view><text>会员专属功能不限用</text></view>
					<view v-for="item in benefits" :key="item" class="benefit">
						<view class="benefit-dot" :class="benefitIconClass(item)"></view>
						<text>{{ item }}</text>
					</view>
				</view>
				<view class="vip-object">
					<view class="vip-orbit"></view>
					<view class="vip-card-shadow"></view>
					<view class="vip-card-gem"></view>
				</view>
			</view>

			<view class="login-row" @click="goLogin">
				<view class="login-avatar"><view class="login-avatar-icon"></view></view>
				<view>
					<text class="login-title">{{ loggedIn ? '已登录' : '点我登录' }}</text>
					<text class="login-sub">{{ loggedIn ? '购买后立即发放会员权益' : '登录畅享会员权益' }}</text>
				</view>
			</view>

			<scroll-view v-if="plans.length" class="plan-scroll" scroll-x :show-scrollbar="false">
				<view class="plan-track">
					<view v-for="plan in displayPlans" :key="plan.id" class="plan-card" :class="{ active: selectedKey === plan.key }" @click="selectedKey = plan.key">
						<view v-if="plan.tag" class="plan-tag"><text>{{ plan.tag }}</text></view>
						<text class="plan-name">{{ plan.name }}</text>
						<view class="price-row">
							<text class="yen">¥</text>
							<text class="price">{{ plan.price }}</text>
						</view>
						<text class="original">{{ plan.original }}</text>
						<text class="unit">{{ plan.unit }}</text>
					</view>
				</view>
			</scroll-view>
			<view v-else class="empty-plan"><text>暂无可购买套餐</text></view>

			<view class="gift-row">
				<view class="gift-icon"></view>
				<text class="gift-text">{{ giftText }}</text>
			</view>
		</view>

		<view class="pay-panel">
			<view class="agree-row" @click="agreed = !agreed">
				<view class="radio" :class="{ checked: agreed }"></view>
				<text class="agree-text">{{ agreementText }}</text>
			</view>
			<view class="pay-method" @click="openPayMethodSheet">
				<view class="pay-icon" :class="`pay-icon-${selectedPayMethod?.icon || 'alipay'}`"></view>
				<text class="method-text">{{ payMethodText }}</text>
				<view class="change"><text>更换</text><view class="change-arrow"></view></view>
			</view>
			<button class="buy-btn" :loading="payLoading" @click="buy">
				<text>{{ payLoading ? '支付中' : buyTitle }}</text>
				<text class="buy-sub">{{ buySub }}</text>
			</button>
			<view class="links">
				<text @click="openVipInfoSheet('contact')">联系我们</text>
				<text @click="openVipInfoSheet('member')">会员协议</text>
				<text @click="openVipInfoSheet('privacy')">隐私条款</text>
				<text @click="openVipInfoSheet('redeem')">权益兑换</text>
			</view>
		</view>

		<view v-if="showPaySheet" class="pay-sheet-mask" @touchmove.stop.prevent @tap="closePayMethodSheet" @touchend.stop.prevent="closePayMethodSheet">
			<view class="pay-sheet" @touchmove.stop @tap.stop @touchend.stop>
				<view class="sheet-head">
					<text class="sheet-title">选择支付方式</text>
					<view class="sheet-close" @tap.stop="closePayMethodSheet" @touchend.stop.prevent="closePayMethodSheet"><xcx-close-icon class="close-icon" /></view>
				</view>
				<view class="pay-method-list">
					<view
						v-for="item in payMethods"
						:key="item.channel"
						class="pay-method-option"
						:class="{ active: selectedPayChannel === item.channel, disabled: !item.enabled }"
						@click="selectPayMethod(item.channel)"
					>
						<view class="pay-icon large" :class="`pay-icon-${item.icon}`"></view>
						<view class="pay-copy">
							<text class="pay-name">{{ item.text }}</text>
							<text class="pay-desc">{{ item.desc }}</text>
						</view>
						<view class="pay-check"></view>
					</view>
				</view>
			</view>
		</view>

		<view v-if="showVipInfoSheet" class="vip-info-mask" @touchmove.stop.prevent @tap="closeVipInfoSheet" @touchend.stop.prevent="closeVipInfoSheet">
			<view class="vip-info-sheet" @touchmove.stop @tap.stop @touchend.stop>
				<view class="vip-info-head">
					<text class="vip-info-title">{{ vipInfoTitle }}</text>
					<view class="vip-info-close" @tap.stop="closeVipInfoSheet" @touchend.stop.prevent="closeVipInfoSheet"><xcx-close-icon class="close-icon" /></view>
				</view>

				<view v-if="activeVipInfo === 'contact'" class="vip-info-body contact-body">
					<view class="contact-card">
						<view class="contact-qr">
							<view class="qr-dot a"></view>
							<view class="qr-dot b"></view>
							<view class="qr-dot c"></view>
							<view class="qr-line one"></view>
							<view class="qr-line two"></view>
						</view>
						<view class="contact-copy">
							<text class="contact-title">专属客服在线</text>
							<text class="contact-desc">工作日 10:00-19:00，会员套餐、支付、权益兑换都可咨询。</text>
						</view>
					</view>
					<view class="info-row">
						<text class="info-label">客服微信</text>
						<text class="info-value">{{ supportWechat }}</text>
						<button class="mini-action" @click="copyVipContact('wechat')">复制</button>
					</view>
					<view class="info-row">
						<text class="info-label">客服邮箱</text>
						<text class="info-value">{{ supportEmail }}</text>
						<button class="mini-action" @click="copyVipContact('email')">复制</button>
					</view>
				</view>

				<view v-else-if="activeVipInfo === 'member'" class="vip-info-body article-body">
					<view class="article-block">
						<text class="article-title">会员权益</text>
						<text class="article-text">开通后按所选套餐发放会员身份、苍豆额度、会员模板素材、商用权益与对应高级能力。权益以当前页面展示和订单记录为准。</text>
					</view>
					<view class="article-block">
						<text class="article-title">自动续费</text>
						<text class="article-text">连续包月、包季、包年类套餐会在到期前按页面展示价格续费，可在微信支付或平台订阅管理中取消。</text>
					</view>
					<view class="article-block">
						<text class="article-title">使用规则</text>
						<text class="article-text">生成、修复、视频等 AI 能力会按任务类型扣减苍豆或次数；已消耗额度不支持恢复，异常任务以任务记录为准处理。</text>
					</view>
				</view>

				<view v-else-if="activeVipInfo === 'privacy'" class="vip-info-body article-body">
					<view class="article-block">
						<text class="article-title">数据使用</text>
						<text class="article-text">为完成 AI 生成、画质修复、素材管理与订单服务，会处理你主动上传的图片、视频、文本提示词及必要账号信息。</text>
					</view>
					<view class="article-block">
						<text class="article-title">素材安全</text>
						<text class="article-text">上传素材仅用于生成任务、结果预览、我的空间和必要问题排查；可在作品详情或我的空间中删除个人作品。</text>
					</view>
					<view class="article-block">
						<text class="article-title">权限说明</text>
						<text class="article-text">相册、相机、保存到相册等权限只在你点击导入、拍摄或保存结果时请求，可在系统设置中管理。</text>
					</view>
				</view>

				<view v-else class="vip-info-body redeem-body">
					<view class="redeem-card">
						<view class="redeem-gift">
							<view class="gift-ribbon"></view>
						</view>
						<view class="redeem-copy">
							<text class="redeem-title">输入兑换码领取权益</text>
							<text class="redeem-desc">支持会员天数、苍豆、模板包等权益兑换，兑换后会同步到当前账号。</text>
						</view>
					</view>
					<input v-model="redeemCode" class="redeem-input" maxlength="32" placeholder="请输入兑换码" placeholder-class="redeem-placeholder" />
					<button class="redeem-submit" @click="submitRedeem">立即兑换</button>
					<view class="redeem-helper">
						<text>没有兑换码？</text>
						<text class="helper-link" @click="activeVipInfo = 'contact'">联系客服获取帮助</text>
					</view>
				</view>
			</view>
		</view>
	</view>
</template>

<style lang="scss" scoped>
.vip-page {
	position: relative;
	min-height: 100vh;
	background: #050505;
	color: #fff;
	overflow: hidden;
	padding-bottom: calc(470rpx + env(safe-area-inset-bottom));
}

.vip-page.sheet-open {
	height: 100vh;
}

.dark-bg {
	position: absolute;
	left: 0;
	right: 0;
	top: 0;
	height: 430rpx;
	background: radial-gradient(circle at 75% 24%, rgba(51, 175, 188, 0.32), transparent 22%),
		radial-gradient(circle at 35% 24%, rgba(169, 51, 110, 0.28), transparent 24%);
}

.close {
	width: 66rpx;
	height: 66rpx;
	display: flex;
	align-items: center;
	justify-content: center;
	color: #fff;
}

.content {
	position: relative;
	padding: 8rpx 32rpx 0;
}

.brand-row {
	display: flex;
	align-items: center;
}

.brand,
.vip-word {
	font-size: 45rpx;
	font-weight: 800;
	color: #fff;
}

.diamond {
	margin: 0 14rpx;
	width: 45rpx;
	height: 34rpx;
	border-radius: 8rpx;
	background: linear-gradient(135deg, #ffd7bd, #ffab76);
	transform: rotate(45deg);
	position: relative;
}

.diamond::after {
	content: '';
	position: absolute;
	left: 11rpx;
	top: 9rpx;
	width: 20rpx;
	height: 11rpx;
	border-left: 5rpx solid #25140f;
	border-bottom: 5rpx solid #25140f;
	transform: rotate(-90deg);
	border-radius: 2rpx;
}

.segment {
	margin-top: 42rpx;
	height: 82rpx;
	border-radius: 42rpx;
	background: #151516;
	padding: 8rpx;
	display: flex;
}

.seg-active,
.seg {
	flex: 1;
	border-radius: 36rpx;
	display: flex;
	align-items: center;
	justify-content: center;
	transition: background 0.14s ease;
}

.seg-active {
	background: #2b2b2d;
}

.seg text,
.seg-active text {
	font-size: 28rpx;
	color: #fff;
}

.seg text {
	color: #727278;
}

.feature-card {
	margin-top: 28rpx;
	height: 342rpx;
	border-radius: 20rpx;
	background: radial-gradient(circle at 82% 28%, rgba(236, 210, 155, 0.22), transparent 30%), linear-gradient(135deg, #28241e, #111);
	padding: 30rpx;
	box-sizing: border-box;
	display: flex;
	justify-content: space-between;
	overflow: hidden;
}

.feature-copy {
	display: flex;
	flex-direction: column;
}

.feature-title {
	font-size: 30rpx;
	font-weight: 900;
	color: #fff;
}

.feature-chip {
	margin-top: 20rpx;
	align-self: flex-start;
	padding: 8rpx 18rpx;
	border-radius: 22rpx;
	background: rgba(255, 255, 255, 0.16);
	display: flex;
	align-items: center;
	gap: 9rpx;
}

.chip-diamond {
	width: 14rpx;
	height: 14rpx;
	border-radius: 3rpx;
	background: #f1d39d;
	transform: rotate(45deg);
}

.feature-chip text {
	font-size: 22rpx;
	color: #cfc8bc;
}

.benefit {
	margin-top: 20rpx;
	display: flex;
	align-items: center;
}

.benefit text {
	margin-left: 22rpx;
	font-size: 24rpx;
	color: #d9d6d1;
}

.benefit-dot {
	position: relative;
	width: 42rpx;
	height: 42rpx;
	border-radius: 50%;
	background: #231f1a;
	border: 2rpx solid #cfae7d;
	box-sizing: border-box;
	display: flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;
}

.benefit-icon-bean::before {
	content: '';
	width: 14rpx;
	height: 20rpx;
	border-radius: 50% 50% 50% 50% / 40% 40% 60% 60%;
	background: #ffc49d;
	transform: rotate(-15deg);
	display: block;
}

.benefit-icon-phone::before {
	content: '';
	width: 12rpx;
	height: 20rpx;
	border-radius: 3rpx;
	border: 2rpx solid #ffc49d;
	box-sizing: border-box;
	display: block;
}
.benefit-icon-phone::after {
	content: '';
	position: absolute;
	bottom: 12rpx;
	width: 4rpx;
	height: 2rpx;
	background: #ffc49d;
	display: block;
}

.benefit-icon-shield::before {
	content: '';
	width: 14rpx;
	height: 16rpx;
	border: 3rpx solid #ffc49d;
	border-top: 0;
	border-radius: 0 0 7rpx 7rpx;
	box-sizing: border-box;
	display: block;
}
.benefit-icon-shield::after {
	content: '';
	position: absolute;
	top: 11rpx;
	width: 14rpx;
	height: 3rpx;
	background: #ffc49d;
	display: block;
}

.benefit-icon-spark::before {
	content: '';
	width: 12rpx;
	height: 12rpx;
	background: #ffc49d;
	transform: rotate(45deg);
	display: block;
}


.vip-object {
	position: relative;
	margin-top: 62rpx;
	margin-right: 34rpx;
	width: 164rpx;
	height: 112rpx;
	border-radius: 28rpx;
	background: linear-gradient(135deg, #1b1a19, #5e5547 48%, #c9b58d);
	display: flex;
	align-items: center;
	justify-content: center;
	transform: rotate(-14deg);
	box-shadow: 0 24rpx 38rpx rgba(0, 0, 0, 0.35);
	z-index: 1;
}

.vip-object::before,
.vip-object::after {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.vip-object::before {
	left: 0;
	right: 0;
	top: 42rpx;
	height: 8rpx;
	background: rgba(255, 225, 177, 0.42);
}

.vip-object::after {
	left: 66rpx;
	top: 0;
	width: 12rpx;
	height: 112rpx;
	background: rgba(255, 225, 177, 0.36);
}

.vip-orbit {
	position: absolute;
	left: -38rpx;
	top: 34rpx;
	width: 218rpx;
	height: 64rpx;
	border-radius: 50%;
	border: 6rpx solid rgba(255, 230, 192, 0.82);
	border-left-color: rgba(255, 255, 255, 0.18);
	border-bottom-color: rgba(255, 255, 255, 0.26);
	transform: rotate(14deg);
	z-index: -1;
}

.vip-card-shadow {
	position: absolute;
	left: 20rpx;
	right: 0;
	bottom: -24rpx;
	height: 28rpx;
	border-radius: 50%;
	background: rgba(0, 0, 0, 0.34);
	z-index: -2;
}

.vip-card-gem {
	position: relative;
	width: 52rpx;
	height: 52rpx;
	border-radius: 10rpx;
	background: linear-gradient(135deg, #ffe0b7, #c78f55);
	transform: rotate(45deg);
	z-index: 2;
}

.vip-card-gem::after {
	content: '';
	position: absolute;
	left: 12rpx;
	top: 12rpx;
	width: 24rpx;
	height: 24rpx;
	border-radius: 5rpx;
	background: rgba(39, 29, 24, 0.34);
}

.login-row {
	margin-top: 34rpx;
	display: flex;
	align-items: center;
}

.login-avatar {
	position: relative;
	width: 92rpx;
	height: 92rpx;
	border-radius: 50%;
	background: #242426;
	display: flex;
	align-items: center;
	justify-content: center;
	margin-right: 28rpx;
}

.login-avatar-icon {
	position: relative;
	width: 50rpx;
	height: 50rpx;
}

.login-avatar-icon::before,
.login-avatar-icon::after {
	content: '';
	position: absolute;
	left: 50%;
	transform: translateX(-50%);
	background: #56565b;
}

.login-avatar-icon::before {
	top: 3rpx;
	width: 23rpx;
	height: 23rpx;
	border-radius: 50%;
}

.login-avatar-icon::after {
	bottom: 3rpx;
	width: 42rpx;
	height: 22rpx;
	border-radius: 22rpx 22rpx 7rpx 7rpx;
}

.login-title {
	display: block;
	font-size: 34rpx;
	font-weight: 800;
	color: #fff;
}

.login-sub {
	display: block;
	margin-top: 10rpx;
	font-size: 26rpx;
	color: #77777d;
}

.plan-scroll {
	margin: 28rpx -32rpx 0;
	white-space: nowrap;
	overflow: visible;
}

.plan-track {
	display: inline-flex;
	gap: 18rpx;
	padding: 28rpx 32rpx 0;
}

.plan-card {
	position: relative;
	width: 222rpx;
	height: 238rpx;
	border-radius: 14rpx;
	border: 2rpx solid #28282d;
	background: #171719;
	display: inline-flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	box-sizing: border-box;
}

.plan-card.active {
	background: #3b2d27;
	border: 4rpx solid #ffc49d;
}

.plan-card.active .yen,
.plan-card.active .price,
.plan-card.active .unit {
	color: #ffc49d;
}

.plan-card.active .original {
	color: #9c7b6c;
}

.plan-tag {
	position: absolute;
	top: -30rpx;
	left: 50%;
	transform: translateX(-50%);
	height: 58rpx;
	line-height: 58rpx;
	padding: 0 28rpx;
	border-radius: 32rpx;
	background: #ffc49d;
	white-space: nowrap;
}

.plan-tag text {
	font-size: 26rpx;
	color: #522e1e;
}

.plan-name {
	font-size: 26rpx;
	color: #fff;
}

.empty-plan {
	margin-top: 70rpx;
	height: 160rpx;
	border-radius: 14rpx;
	border: 2rpx solid #28282d;
	background: #171719;
	display: flex;
	align-items: center;
	justify-content: center;
}

.empty-plan text {
	font-size: 28rpx;
	color: #77777d;
}

.price-row {
	margin-top: 22rpx;
	display: flex;
	align-items: flex-end;
}

.yen {
	font-size: 34rpx;
	color: #fff;
}

.price {
	font-size: 55rpx;
	line-height: 0.9;
	color: #fff;
}

.original {
	margin-top: 8rpx;
	font-size: 26rpx;
	color: #6a6a70;
	text-decoration: line-through;
}

.unit {
	margin-top: 4rpx;
	font-size: 26rpx;
	color: #aaa;
}


.gift-row {
	margin-top: 18rpx;
	display: flex;
	align-items: flex-start;
}

.gift-icon {
	position: relative;
	width: 34rpx;
	height: 34rpx;
	border-radius: 8rpx;
	background: #e73f82;
	margin-top: 4rpx;
	flex-shrink: 0;
}

.gift-icon::before {
	content: '';
	position: absolute;
	left: 8rpx;
	top: 8rpx;
	width: 18rpx;
	height: 18rpx;
	border-radius: 4rpx;
	border: 3rpx solid #1d1016;
	box-sizing: border-box;
}

.gift-icon::after {
	content: '';
	position: absolute;
	left: 16rpx;
	top: 7rpx;
	width: 3rpx;
	height: 21rpx;
	border-radius: 2rpx;
	background: #1d1016;
	box-shadow: -8rpx 8rpx 0 -1rpx #1d1016, 8rpx 8rpx 0 -1rpx #1d1016;
}

.gift-text {
	flex: 1;
	margin-left: 18rpx;
	font-size: 28rpx;
	line-height: 1.42;
	color: #fff;
}

.pay-panel {
	position: fixed;
	left: 0;
	right: 0;
	bottom: 0;
	z-index: 40;
	padding: 30rpx 32rpx calc(26rpx + env(safe-area-inset-bottom));
	background: #18181b;
	border-radius: 26rpx 26rpx 0 0;
}

.agree-row {
	display: flex;
	align-items: flex-start;
}

.radio {
	width: 38rpx;
	height: 38rpx;
	border-radius: 50%;
	border: 4rpx solid #505057;
	box-sizing: border-box;
	margin-top: 4rpx;
	margin-right: 18rpx;
}

.radio.checked {
	border-color: #ffc49d;
	background: radial-gradient(circle, #ffc49d 0 40%, transparent 44%);
}

.agree-text {
	flex: 1;
	font-size: 26rpx;
	line-height: 1.38;
	color: #a2a2a8;
}

.pay-method {
	margin-top: 18rpx;
	height: 74rpx;
	border-radius: 14rpx;
	border: 2rpx solid #3e3e45;
	display: flex;
	align-items: center;
	padding: 0 22rpx;
}

.pay-icon {
	position: relative;
	width: 44rpx;
	height: 44rpx;
	border-radius: 8rpx;
	flex-shrink: 0;
	box-sizing: border-box;
	display: flex;
	align-items: center;
	justify-content: center;
}

.pay-icon::before,
.pay-icon::after {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.pay-icon-alipay {
	background: #1d83ff;
}

.pay-icon-alipay::before {
	left: 12rpx;
	top: 9rpx;
	width: 20rpx;
	height: 24rpx;
	border: 5rpx solid #fff;
	border-top: 0;
	border-radius: 0 0 12rpx 12rpx;
}

.pay-icon-alipay::after {
	left: 9rpx;
	top: 23rpx;
	width: 27rpx;
	height: 5rpx;
	border-radius: 5rpx;
	background: #fff;
	transform: rotate(-15deg);
}

.pay-icon-wechat {
	border-radius: 50%;
	background: #20c160;
}

.pay-icon-wechat::before {
	left: 8rpx;
	top: 12rpx;
	width: 25rpx;
	height: 18rpx;
	border-radius: 50%;
	background: #fff;
}

.pay-icon-wechat::after {
	right: 7rpx;
	bottom: 9rpx;
	width: 18rpx;
	height: 14rpx;
	border-radius: 50%;
	background: #fff;
	box-shadow: -11rpx -2rpx 0 -6rpx #20c160, -4rpx -1rpx 0 -6rpx #20c160;
}

.pay-icon-mock {
	background: linear-gradient(135deg, #7b5cff, #21d0ff);
}

.pay-icon-mock::before {
	left: 10rpx;
	top: 10rpx;
	width: 24rpx;
	height: 24rpx;
	border: 4rpx solid #fff;
	border-radius: 8rpx;
}

.pay-icon-mock::after {
	left: 19rpx;
	top: 6rpx;
	width: 6rpx;
	height: 32rpx;
	border-radius: 4rpx;
	background: #fff;
	transform: rotate(45deg);
}

.method-text {
	margin-left: 18rpx;
	font-size: 26rpx;
	color: #fff;
}

.change {
	margin-left: auto;
	display: flex;
	align-items: center;
	gap: 8rpx;
	color: #fff;
}

.change text {
	font-size: 28rpx;
	color: #fff;
}

.change-arrow {
	width: 14rpx;
	height: 14rpx;
	border-right: 4rpx solid #fff;
	border-top: 4rpx solid #fff;
	transform: rotate(45deg);
	box-sizing: border-box;
}

.buy-btn {
	margin-top: 20rpx;
	height: 86rpx;
	border-radius: 16rpx;
	background: linear-gradient(90deg, #ffd6be, #ffad75);
	color: #231713;
	border: 0;
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	font-size: 30rpx;
	font-weight: 700;
	line-height: 1.2;
}

.buy-btn::after {
	border: 0;
}

.buy-sub {
	margin-top: 4rpx;
	font-size: 24rpx;
	font-weight: 500;
}

.links {
	margin-top: 20rpx;
	display: flex;
	justify-content: center;
	gap: 30rpx;
}

.links text {
	font-size: 24rpx;
	color: #696970;
}

.vip-info-mask {
	position: fixed;
	left: 0;
	right: 0;
	top: 0;
	bottom: 0;
	z-index: 999;
	background: rgba(0, 0, 0, 0.66);
	display: flex;
	align-items: flex-end;
	touch-action: none;
}

.vip-info-sheet {
	width: 750rpx;
	max-height: 78vh;
	padding: 0 32rpx calc(34rpx + env(safe-area-inset-bottom));
	border-radius: 34rpx 34rpx 0 0;
	background:
		radial-gradient(circle at 82% 8%, rgba(255, 196, 157, 0.18), transparent 24%),
		#1b1b1e;
	box-sizing: border-box;
}

.vip-info-head {
	position: relative;
	height: 116rpx;
	display: flex;
	align-items: center;
	justify-content: center;
}

.vip-info-title {
	font-size: 32rpx;
	font-weight: 800;
	color: #fff;
}

.vip-info-close {
	position: absolute;
	right: 0;
	top: 26rpx;
	width: 64rpx;
	height: 64rpx;
	border-radius: 50%;
	background: #2a2a2f;
	display: flex;
	align-items: center;
	justify-content: center;
	color: #b9b9bf;
}

.vip-info-body {
	padding-bottom: 8rpx;
}

.contact-card,
.redeem-card {
	min-height: 168rpx;
	border-radius: 24rpx;
	background: linear-gradient(135deg, #2d2825, #202024);
	border: 2rpx solid rgba(255, 196, 157, 0.22);
	display: flex;
	align-items: center;
	padding: 24rpx;
	box-sizing: border-box;
}

.contact-qr {
	position: relative;
	width: 116rpx;
	height: 116rpx;
	border-radius: 20rpx;
	background: #f4dfc8;
	flex-shrink: 0;
}

.contact-qr::before,
.contact-qr::after,
.qr-dot,
.qr-line {
	content: '';
	position: absolute;
	box-sizing: border-box;
	background: #2b211d;
}

.contact-qr::before {
	left: 14rpx;
	top: 14rpx;
	width: 28rpx;
	height: 28rpx;
	border: 8rpx solid #2b211d;
	background: transparent;
}

.contact-qr::after {
	right: 14rpx;
	top: 14rpx;
	width: 28rpx;
	height: 28rpx;
	border: 8rpx solid #2b211d;
	background: transparent;
}

.qr-dot.a {
	left: 18rpx;
	bottom: 18rpx;
	width: 26rpx;
	height: 26rpx;
	border: 7rpx solid #2b211d;
	background: transparent;
}

.qr-dot.b {
	left: 57rpx;
	top: 55rpx;
	width: 13rpx;
	height: 13rpx;
	border-radius: 3rpx;
}

.qr-dot.c {
	right: 20rpx;
	bottom: 20rpx;
	width: 14rpx;
	height: 14rpx;
	border-radius: 3rpx;
}

.qr-line.one {
	right: 19rpx;
	top: 58rpx;
	width: 34rpx;
	height: 8rpx;
	border-radius: 4rpx;
}

.qr-line.two {
	left: 58rpx;
	bottom: 18rpx;
	width: 8rpx;
	height: 32rpx;
	border-radius: 4rpx;
}

.contact-copy,
.redeem-copy {
	margin-left: 24rpx;
	display: flex;
	flex-direction: column;
}

.contact-title,
.redeem-title {
	font-size: 30rpx;
	font-weight: 800;
	color: #fff;
}

.contact-desc,
.redeem-desc {
	margin-top: 12rpx;
	font-size: 24rpx;
	line-height: 1.45;
	color: #a5a1a1;
}

.info-row {
	margin-top: 18rpx;
	min-height: 94rpx;
	border-radius: 18rpx;
	background: #222226;
	display: flex;
	align-items: center;
	padding: 0 20rpx;
	box-sizing: border-box;
}

.info-label {
	width: 134rpx;
	font-size: 25rpx;
	color: #898990;
}

.info-value {
	flex: 1;
	font-size: 27rpx;
	font-weight: 700;
	color: #fff;
}

.mini-action {
	margin-left: 16rpx;
	margin-right: 0;
	width: 112rpx;
	height: 58rpx;
	line-height: 58rpx;
	border-radius: 30rpx;
	background: #ffc49d;
	color: #2b1811;
	font-size: 24rpx;
	font-weight: 800;
	border: 0;
	padding: 0;
}

.mini-action::after {
	border: 0;
}

.article-body {
	display: flex;
	flex-direction: column;
	gap: 18rpx;
}

.article-block {
	border-radius: 20rpx;
	background: #222226;
	padding: 24rpx;
	box-sizing: border-box;
}

.article-title {
	display: block;
	font-size: 28rpx;
	font-weight: 800;
	color: #f4d1b8;
}

.article-text {
	display: block;
	margin-top: 12rpx;
	font-size: 25rpx;
	line-height: 1.58;
	color: #b9b7b7;
}

.redeem-gift {
	position: relative;
	width: 108rpx;
	height: 100rpx;
	border-radius: 20rpx;
	background: linear-gradient(135deg, #f7d2aa, #c88958);
	flex-shrink: 0;
}

.redeem-gift::before,
.redeem-gift::after,
.gift-ribbon {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.redeem-gift::before {
	left: 0;
	right: 0;
	top: 40rpx;
	height: 10rpx;
	background: rgba(48, 29, 20, 0.36);
}

.redeem-gift::after {
	left: 47rpx;
	top: 0;
	width: 12rpx;
	height: 100rpx;
	background: rgba(48, 29, 20, 0.32);
}

.gift-ribbon {
	left: 28rpx;
	top: -12rpx;
	width: 50rpx;
	height: 28rpx;
	border: 8rpx solid #f7d2aa;
	border-bottom: 0;
	border-radius: 28rpx 28rpx 0 0;
}

.redeem-input {
	margin-top: 22rpx;
	height: 94rpx;
	border-radius: 18rpx;
	background: #222226;
	border: 2rpx solid #35353c;
	padding: 0 24rpx;
	box-sizing: border-box;
	font-size: 29rpx;
	color: #fff;
}

.redeem-placeholder {
	color: #74747b;
}

.redeem-submit {
	margin-top: 22rpx;
	width: 100%;
	height: 96rpx;
	line-height: 96rpx;
	border-radius: 18rpx;
	background: linear-gradient(90deg, #ffd6be, #ffad75);
	color: #231713;
	font-size: 30rpx;
	font-weight: 800;
	border: 0;
}

.redeem-submit::after {
	border: 0;
}

.redeem-helper {
	margin-top: 20rpx;
	display: flex;
	align-items: center;
	justify-content: center;
	gap: 10rpx;
}

.redeem-helper text {
	font-size: 25rpx;
	color: #7f7f86;
}

.redeem-helper .helper-link {
	color: #ffc49d;
	font-weight: 700;
}

.pay-sheet-mask {
	position: fixed;
	left: 0;
	right: 0;
	top: 0;
	bottom: 0;
	z-index: 999;
	background: rgba(0, 0, 0, 0.62);
	display: flex;
	align-items: flex-end;
	touch-action: none;
}

.pay-sheet {
	width: 750rpx;
	padding: 0 32rpx calc(34rpx + env(safe-area-inset-bottom));
	border-radius: 32rpx 32rpx 0 0;
	background: #1b1b1e;
	box-sizing: border-box;
}

.sheet-head {
	position: relative;
	height: 116rpx;
	display: flex;
	align-items: center;
	justify-content: center;
}

.sheet-title {
	font-size: 32rpx;
	font-weight: 800;
	color: #fff;
}

.sheet-close {
	position: absolute;
	right: 0;
	top: 26rpx;
	width: 64rpx;
	height: 64rpx;
	border-radius: 50%;
	background: #2a2a2f;
	display: flex;
	align-items: center;
	justify-content: center;
	color: #b9b9bf;
}

.pay-method-list {
	display: flex;
	flex-direction: column;
	gap: 18rpx;
}

.pay-method-option {
	position: relative;
	min-height: 112rpx;
	border-radius: 18rpx;
	border: 2rpx solid #323239;
	background: #222226;
	display: flex;
	align-items: center;
	padding: 0 24rpx;
	box-sizing: border-box;
}

.pay-method-option.active {
	border-color: #ffc49d;
	background: #2d2825;
}

.pay-method-option.disabled {
	opacity: 0.48;
}

.pay-icon.large {
	width: 58rpx;
	height: 58rpx;
	border-radius: 13rpx;
}

.pay-icon.large.pay-icon-wechat {
	border-radius: 50%;
}

.pay-icon.large.pay-icon-alipay::before {
	left: 16rpx;
	top: 12rpx;
	width: 27rpx;
	height: 32rpx;
}

.pay-icon.large.pay-icon-alipay::after {
	left: 12rpx;
	top: 30rpx;
	width: 36rpx;
}

.pay-icon.large.pay-icon-wechat::before {
	left: 10rpx;
	top: 16rpx;
	width: 33rpx;
	height: 23rpx;
}

.pay-icon.large.pay-icon-wechat::after {
	right: 9rpx;
	bottom: 12rpx;
	width: 23rpx;
	height: 18rpx;
}

.pay-copy {
	margin-left: 20rpx;
	display: flex;
	flex-direction: column;
}

.pay-name {
	font-size: 29rpx;
	font-weight: 700;
	color: #fff;
}

.pay-desc {
	margin-top: 8rpx;
	font-size: 23rpx;
	color: #85858c;
}

.pay-check {
	margin-left: auto;
	width: 38rpx;
	height: 38rpx;
	border-radius: 50%;
	border: 3rpx solid #55555c;
	box-sizing: border-box;
}

.pay-method-option.active .pay-check {
	border-color: #ffc49d;
	background: #ffc49d;
}

.pay-method-option.active .pay-check::after {
	content: '';
	position: absolute;
	right: 37rpx;
	top: 42rpx;
	width: 12rpx;
	height: 20rpx;
	border-right: 5rpx solid #2d1810;
	border-bottom: 5rpx solid #2d1810;
	transform: rotate(45deg);
	box-sizing: border-box;
}


.close .close-icon,
.sheet-close .close-icon,
.vip-info-close .close-icon {
	width: 30rpx;
	height: 30rpx;
}

.close .close-icon::before,
.close .close-icon::after,
.sheet-close .close-icon::before,
.sheet-close .close-icon::after,
.vip-info-close .close-icon::before,
.vip-info-close .close-icon::after {
	width: 34rpx;
	height: 4rpx;
}

</style>
