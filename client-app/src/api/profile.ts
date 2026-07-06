import { request } from '@/utils/request';

export interface ProfileSummary {
	user: {
		id: number;
		userName: string;
		nickName: string;
		avatar: string;
		phone: string;
		email: string;
	};
	points: {
		balance: number;
		frozen: number;
	};
	membership: {
		level: string;
		expireAt: string | null;
	};
	stats: {
		works: number;
		favorites: number;
		tasks: number;
	};
}

export interface PointsLedger {
	id: number;
	userId: number;
	bizType: string;
	bizId: string;
	changeAmount: number;
	balanceAfter: number;
	remark: string;
	createdAt: string;
}

export function apiGetProfileSummary() {
	return request<ProfileSummary>({ url: '/api/v1/profile/summary' });
}

export function apiGetPointsLedger(current = 1, size = 10) {
	return request<{ current: number; size: number; total: number; records: PointsLedger[] }>({
		url: `/api/v1/profile/points-ledger?current=${current}&size=${size}`,
	});
}
