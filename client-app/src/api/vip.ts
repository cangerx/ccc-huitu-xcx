import { request } from '@/utils/request';

export interface VIPPlan {
	id: number;
	key: string;
	name: string;
	memberType: string;
	price: string;
	original: string;
	unit: string;
	tag?: string;
	trialDays?: number;
	trialPrice?: string;
	autoRenewPrice?: string;
	benefits?: string[];
	points?: number;
	durationDays?: number;
	priceCents?: number;
	originalPriceCents?: number;
	trialPriceCents?: number;
	autoRenewPriceCents?: number;
}

export interface VIPOrder {
	id: number;
	orderNo: string;
	userId: number;
	planId: number;
	payChannel: string;
	amountCents: number;
	status: 'pending' | 'paid' | 'closed';
	transactionId: string;
	paidAt: string | null;
	createdAt: string;
	updatedAt: string;
	plan?: VIPPlan;
}

export interface VIPPayResult {
	order: VIPOrder;
	membership: VIPMembership;
	points: VIPPointsAccount;
}

export interface VIPMembership {
	id: number;
	userId: number;
	level: string;
	planId: number;
	startedAt: string;
	expireAt: string;
	status: string;
}

export interface VIPPointsAccount {
	balance: number;
	frozen: number;
}

export interface VIPOrderDetail {
	order: VIPOrder;
	membership?: VIPMembership;
	points?: VIPPointsAccount;
}

export interface WechatPayParams {
	provider: 'wechat';
	orderNo: string;
	appId: string;
	timeStamp: string;
	nonceStr: string;
	package: string;
	signType: 'RSA';
	paySign: string;
}

export interface MockPayParams {
	provider: 'mock';
	orderNo: string;
	amountCent: number;
	mockPayPath: string;
}

export interface AlipayPayParams {
	provider: 'alipay';
	orderNo: string;
	amountCent: number;
	orderString: string;
	gateway?: string;
	signType: 'RSA2';
	notifyUrl: string;
}

export type VIPPayParams = WechatPayParams | AlipayPayParams | MockPayParams | Record<string, any>;

export function apiGetVIPPlans() {
	return request<VIPPlan[]>({ url: '/api/v1/vip/plans', noAuth: true });
}

export function apiCreateVIPOrder(planId: number, payChannel = 'mock') {
	return request<{ order: VIPOrder; payParams: VIPPayParams }>({
		url: '/api/v1/vip/orders',
		method: 'POST',
		data: { planId, payChannel },
	});
}

export function apiMockPayVIPOrder(orderNo: string) {
	return request<VIPPayResult>({
		url: `/api/v1/vip/orders/${orderNo}/mock-pay`,
		method: 'POST',
	});
}

export function apiGetVIPOrder(orderNo: string) {
	return request<VIPOrderDetail>({ url: `/api/v1/vip/orders/${orderNo}` });
}
