import {
	apiCreateVIPOrder,
	apiGetVIPOrder,
	apiMockPayVIPOrder,
	type AlipayPayParams,
	type VIPPayParams,
	type VIPPayResult,
	type WechatPayParams,
} from '@/api/vip';
import { ALLOW_MOCK_PAY } from '@/utils/config';

export type PayChannel = 'wechat' | 'alipay' | 'mock';

export type PayMethodOption = {
	channel: PayChannel;
	text: string;
	desc: string;
	icon: 'wechat' | 'alipay' | 'mock';
	enabled: boolean;
};

export function getAvailablePayMethods(): PayMethodOption[] {
	// #ifdef MP-WEIXIN
	return [
		{ channel: 'wechat', text: '使用微信支付', desc: '小程序内推荐使用微信支付', icon: 'wechat', enabled: true },
	];
	// #endif

	// #ifdef APP-PLUS
	return [
		{ channel: 'alipay', text: '使用支付宝支付', desc: '推荐使用支付宝完成会员开通', icon: 'alipay', enabled: true },
		{ channel: 'wechat', text: '使用微信支付', desc: '可使用微信支付完成购买', icon: 'wechat', enabled: true },
	];
	// #endif

	return [
		{
			channel: ALLOW_MOCK_PAY ? 'mock' : 'alipay',
			text: ALLOW_MOCK_PAY ? '开发环境 Mock 支付' : '使用支付宝支付',
			desc: ALLOW_MOCK_PAY ? '开发环境自动模拟支付成功' : '当前环境暂未启用正式支付',
			icon: ALLOW_MOCK_PAY ? 'mock' : 'alipay',
			enabled: ALLOW_MOCK_PAY,
		},
		{ channel: 'wechat', text: '使用微信支付', desc: '当前环境暂未启用正式支付', icon: 'wechat', enabled: false },
	];
}

export async function payVIPPlan(planId: number, payChannel?: PayChannel): Promise<VIPPayResult> {
	// #ifdef MP-WEIXIN
	const wechatCreated = await apiCreateVIPOrder(planId, 'wechat');
	await requestWechatPayment(wechatCreated.payParams);
	return waitVIPOrderPaid(wechatCreated.order.orderNo);
	// #endif

	// #ifdef APP-PLUS
	const appChannel = payChannel === 'wechat' ? 'wechat' : 'alipay';
	const appCreated = await apiCreateVIPOrder(planId, appChannel);
	if (appChannel === 'wechat') {
		await requestWechatPayment(appCreated.payParams);
	} else {
		await requestAlipayPayment(appCreated.payParams);
	}
	return waitVIPOrderPaid(appCreated.order.orderNo);
	// #endif

	if (!ALLOW_MOCK_PAY) {
		throw new Error('当前端暂未启用正式支付');
	}
	const mockCreated = await apiCreateVIPOrder(planId, 'mock');
	return apiMockPayVIPOrder(mockCreated.order.orderNo);
}

export function currentPayMethodText(payChannel?: PayChannel) {
	if (payChannel) {
		return getAvailablePayMethods().find(item => item.channel === payChannel)?.text || '选择支付方式';
	}

	// #ifdef MP-WEIXIN
	return '使用微信支付';
	// #endif

	// #ifdef APP-PLUS
	return '使用支付宝支付';
	// #endif

	return ALLOW_MOCK_PAY ? '开发环境 Mock 支付' : '暂未启用支付';
}

function requestWechatPayment(params: VIPPayParams) {
	const payParams = params as WechatPayParams;
	if (
		payParams.provider !== 'wechat' ||
		!payParams.timeStamp ||
		!payParams.nonceStr ||
		!payParams.package ||
		!payParams.paySign
	) {
		return Promise.reject(new Error('微信支付参数不完整'));
	}
	return new Promise<void>((resolve, reject) => {
		const options = {
			provider: 'wxpay',
			timeStamp: payParams.timeStamp,
			nonceStr: payParams.nonceStr,
			package: payParams.package,
			signType: payParams.signType || 'RSA',
			paySign: payParams.paySign,
			success: () => resolve(),
			fail: (err: UniApp.GeneralCallbackResult) => {
				const message = (err as any)?.errMsg || '';
				if (message.includes('cancel')) {
					reject(new Error('支付已取消'));
					return;
				}
				reject(new Error('微信支付失败'));
			},
		} as unknown as UniApp.RequestPaymentOptions;
		uni.requestPayment(options);
	});
}

function requestAlipayPayment(params: VIPPayParams) {
	const payParams = params as AlipayPayParams;
	if (payParams.provider !== 'alipay' || !payParams.orderString) {
		return Promise.reject(new Error('支付宝支付参数不完整'));
	}
	return new Promise<void>((resolve, reject) => {
		const options = {
			provider: 'alipay',
			orderInfo: payParams.orderString,
			success: () => resolve(),
			fail: (err: UniApp.GeneralCallbackResult) => {
				const message = (err as any)?.errMsg || '';
				if (message.includes('cancel')) {
					reject(new Error('支付已取消'));
					return;
				}
				reject(new Error('支付宝支付失败'));
			},
		} as unknown as UniApp.RequestPaymentOptions;
		uni.requestPayment(options);
	});
}

async function waitVIPOrderPaid(orderNo: string): Promise<VIPPayResult> {
	// 支付成功后服务端仍以支付回调为准，这里给回调一点时间。
	for (let i = 0; i < 8; i += 1) {
		await sleep(i === 0 ? 600 : 1200);
		const detail = await apiGetVIPOrder(orderNo);
		const { order } = detail;
		if (order.status === 'paid') {
			return {
				order,
				membership: detail.membership || {
					id: 0,
					userId: order.userId,
					level: order.plan?.memberType || '',
					planId: order.planId,
					startedAt: '',
					expireAt: '',
					status: 'active',
				},
				points: detail.points || {
					balance: 0,
					frozen: 0,
				},
			};
		}
	}
	throw new Error('支付结果确认中，请稍后在个人中心查看');
}

function sleep(ms: number) {
	return new Promise(resolve => setTimeout(resolve, ms));
}
