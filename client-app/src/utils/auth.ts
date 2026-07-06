import { TOKEN_KEY, REFRESH_TOKEN_KEY } from './config';

export function getToken(): string {
	return uni.getStorageSync(TOKEN_KEY) || '';
}

export function setToken(token: string, refreshToken?: string) {
	uni.setStorageSync(TOKEN_KEY, token);
	if (refreshToken !== undefined) {
		uni.setStorageSync(REFRESH_TOKEN_KEY, refreshToken);
	}
}

export function getRefreshToken(): string {
	return uni.getStorageSync(REFRESH_TOKEN_KEY) || '';
}

export function clearToken() {
	uni.removeStorageSync(TOKEN_KEY);
	uni.removeStorageSync(REFRESH_TOKEN_KEY);
}

export function isLogin(): boolean {
	return !!getToken();
}

/** 跳转登录页 */
export function redirectToLogin() {
	uni.reLaunch({ url: '/pages/login/login' });
}
