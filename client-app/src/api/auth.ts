import { request } from '@/utils/request';

export interface LoginResult {
	token: string;
	refreshToken: string;
	expiresIn?: number;
	refreshExpiresIn?: number;
	user?: AppUser;
}

export interface AppUser {
	id: number;
	openid: string;
	unionid: string;
	phone: string;
	nickname: string;
	nickName: string;
	avatar: string;
	gender: string;
	status: string;
	lastLoginAt: string | null;
}

export function apiWechatLogin(data: {
	code: string;
	mock?: boolean;
	nickName?: string;
	nickname?: string;
	avatar?: string;
	gender?: string;
}) {
	return request<LoginResult>({
		url: '/api/v1/auth/wechat-login',
		method: 'POST',
		data,
		noAuth: true,
	});
}

export function apiRefreshToken(refreshToken: string) {
	return request<LoginResult>({
		url: '/api/v1/auth/refresh-token',
		method: 'POST',
		data: { refreshToken },
		noAuth: true,
		silent: true,
	});
}

export function apiGetMe() {
	return request<AppUser>({ url: '/api/v1/me' });
}

export function apiBindPhone(phone: string) {
	return request<AppUser>({
		url: '/api/v1/auth/bind-phone',
		method: 'POST',
		data: { phone },
	});
}
