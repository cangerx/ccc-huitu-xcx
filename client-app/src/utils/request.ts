import { BASE_URL } from './config';
import { getToken, getRefreshToken, setToken, clearToken, redirectToLogin } from './auth';

export interface ApiResponse<T = any> {
	code: string;
	msg: string;
	data: T;
}

const SUCCESS_CODE = '0000';
const LOGOUT_CODES = ['8888', '8889'];
const TOKEN_EXPIRED_CODE = '9999';
let refreshing: Promise<boolean> | null = null;

interface RequestOptions {
	url: string;
	method?: 'GET' | 'POST' | 'PUT' | 'DELETE';
	data?: any;
	// 不带 token（如登录接口）
	noAuth?: boolean;
	// 静默模式：失败不弹 toast
	silent?: boolean;
}

export function request<T = any>(opts: RequestOptions): Promise<T> {
	return new Promise((resolve, reject) => {
		if (!BASE_URL) {
			const err = new Error('未配置 API 服务地址');
			if (!opts.silent) {
				uni.showToast({ title: err.message, icon: 'none' });
			}
			reject(err);
			return;
		}
		const header: Record<string, string> = {
			'Content-Type': 'application/json',
		};
		if (!opts.noAuth) {
			const token = getToken();
			if (token) {
				header.Authorization = `Bearer ${token}`;
			}
		}

		uni.request({
			url: BASE_URL + opts.url,
			method: opts.method || 'GET',
			data: opts.data,
			header,
			success: (res) => {
				const body = res.data as ApiResponse<T>;
				if (body && body.code === SUCCESS_CODE) {
					resolve(body.data);
					return;
				}

				if (body && body.code === TOKEN_EXPIRED_CODE && !opts.noAuth) {
					refreshTokenOnce()
						.then((ok) => {
							if (!ok) {
								clearToken();
								redirectToLogin();
								reject(body);
								return;
							}
							request<T>(opts).then(resolve).catch(reject);
						})
						.catch((err) => {
							clearToken();
							redirectToLogin();
							reject(err);
						});
					return;
				}

				// 登出码：清 token 回登录页
				if (body && LOGOUT_CODES.includes(body.code)) {
					clearToken();
					redirectToLogin();
					reject(body);
					return;
				}

				if (!opts.silent) {
					uni.showToast({ title: (body && body.msg) || '请求失败', icon: 'none' });
				}
				reject(body);
			},
			fail: (err) => {
				if (!opts.silent) {
					uni.showToast({ title: '网络异常', icon: 'none' });
				}
				reject(err);
			},
		});
	});
}

function refreshTokenOnce(): Promise<boolean> {
	if (refreshing) return refreshing;
	refreshing = new Promise((resolve) => {
		const refreshToken = getRefreshToken();
		if (!refreshToken) {
			resolve(false);
			return;
		}
		uni.request({
			url: BASE_URL + '/api/v1/auth/refresh-token',
			method: 'POST',
			data: { refreshToken },
			header: { 'Content-Type': 'application/json' },
			success: (res) => {
				const body = res.data as ApiResponse<{ token: string; refreshToken: string }>;
				if (body && body.code === SUCCESS_CODE && body.data?.token) {
					setToken(body.data.token, body.data.refreshToken);
					resolve(true);
					return;
				}
				resolve(false);
			},
			fail: () => resolve(false),
			complete: () => {
				refreshing = null;
			},
		});
	});
	return refreshing;
}
