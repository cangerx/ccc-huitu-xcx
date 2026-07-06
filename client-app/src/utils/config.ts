const defaultBaseURL = import.meta.env.DEV ? 'http://127.0.0.1:8080' : '';

// 后端 API 基地址。生产包必须通过 VITE_API_BASE_URL 注入 HTTPS 公网 API 域名。
export const BASE_URL = (import.meta.env.VITE_API_BASE_URL || defaultBaseURL).replace(/\/$/, '');

export const ALLOW_MOCK_LOGIN =
	import.meta.env.DEV &&
	(import.meta.env.VITE_ALLOW_MOCK_LOGIN === undefined || import.meta.env.VITE_ALLOW_MOCK_LOGIN === 'true');
export const ALLOW_MOCK_PAY =
	import.meta.env.DEV &&
	(import.meta.env.VITE_ALLOW_MOCK_PAY === undefined || import.meta.env.VITE_ALLOW_MOCK_PAY === 'true');

export const TOKEN_KEY = 'xcx_token';
export const REFRESH_TOKEN_KEY = 'xcx_refresh_token';
