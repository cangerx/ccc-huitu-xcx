import { request } from '@/utils/request';

export type AssetType = 'text' | 'image' | 'video' | 'audio' | 'file';

export interface UserAsset {
	id: number;
	userId: number;
	assetType: AssetType;
	sourceType: string;
	sourceId: number;
	title: string;
	url: string;
	thumbUrl: string;
	metadata: string;
	visibility: string;
	favoriteId?: number;
	createdAt: string;
	updatedAt: string;
}

export interface UserFavorite {
	id: number;
	userId: number;
	targetType: string;
	targetId: number;
	createdAt: string;
	asset?: UserAsset;
}

export interface PageResult<T> {
	current: number;
	size: number;
	total: number;
	records: T[];
}

export interface UploadToken {
	uploadUrl: string;
	method: 'POST' | 'PUT';
	fieldName: string;
	objectKey: string;
	url?: string;
	expiresIn?: number;
	maxSizeBytes: number;
	allowedMimeTypes: string[];
	headers?: Record<string, string>;
}

export interface UploadResult {
	url: string;
	path: string;
	assetType: AssetType;
	mimeType: string;
	sizeBytes: number;
}

export interface CompleteUploadParams {
	assetType: 'image' | 'video';
	url: string;
	title?: string;
	mimeType?: string;
	sizeBytes?: number;
	width?: number;
	height?: number;
	durationMs?: number;
}

export function apiGetUploadToken(data: {
	assetType: 'image' | 'video';
	fileName?: string;
	mimeType?: string;
	sizeBytes?: number;
}) {
	return request<UploadToken>({ url: '/api/v1/assets/upload-token', method: 'POST', data });
}

export function apiCompleteUpload(data: CompleteUploadParams) {
	return request<UserAsset>({ url: '/api/v1/assets/complete', method: 'POST', data });
}

export function apiGetAssets(current = 1, size = 10, assetType?: AssetType | '', sourceTaskId?: number) {
	const query = [`current=${current}`, `size=${size}`];
	if (assetType) query.push(`assetType=${assetType}`);
	if (sourceTaskId) query.push(`sourceTaskId=${sourceTaskId}`);
	return request<PageResult<UserAsset>>({ url: `/api/v1/assets?${query.join('&')}` });
}

export function apiGetAsset(id: number) {
	return request<UserAsset>({ url: `/api/v1/assets/${id}` });
}

export function apiDeleteAsset(id: number) {
	return request<null>({ url: `/api/v1/assets/${id}`, method: 'DELETE' });
}

export function apiAddFavorite(targetId: number) {
	return request<UserFavorite>({
		url: '/api/v1/favorites',
		method: 'POST',
		data: { targetType: 'asset', targetId },
	});
}

export function apiDeleteFavorite(id: number) {
	return request<null>({ url: `/api/v1/favorites/${id}`, method: 'DELETE' });
}

export function apiGetFavorites(current = 1, size = 10) {
	return request<PageResult<UserFavorite>>({ url: `/api/v1/favorites?current=${current}&size=${size}` });
}
