import { apiGetUploadToken, type UploadResult } from '@/api/assets';
import { BASE_URL } from './config';
import { getToken } from './auth';

export interface AssetFile {
	path: string;
	name: string;
	assetType: 'image' | 'video';
	mimeType: string;
	sizeBytes?: number;
}

export async function uploadAssetFile(file: AssetFile): Promise<UploadResult> {
	const token = await apiGetUploadToken({
		assetType: file.assetType,
		fileName: file.name,
		mimeType: file.mimeType,
		sizeBytes: file.sizeBytes,
	});
	if (file.sizeBytes && token.maxSizeBytes && file.sizeBytes > token.maxSizeBytes) {
		throw new Error('文件大小超出限制');
	}
	if (token.allowedMimeTypes?.length && !token.allowedMimeTypes.includes(file.mimeType)) {
		throw new Error('文件类型不支持');
	}
	if (token.method === 'PUT') {
		return uploadByPut(file, token.uploadUrl, token.url || '', token.headers || {});
	}
	return uploadByPost(file, token.uploadUrl || `${BASE_URL}/api/v1/assets/upload`, token.fieldName || 'file', token.headers || {});
}

function uploadByPost(file: AssetFile, uploadUrl: string, fieldName: string, headers: Record<string, string>) {
	return new Promise<UploadResult>((resolve, reject) => {
		uni.uploadFile({
			url: uploadUrl,
			filePath: file.path,
			name: fieldName,
			formData: { assetType: file.assetType },
			header: {
				Authorization: `Bearer ${getToken()}`,
				...headers,
			},
			success: res => {
				try {
					const body = JSON.parse(res.data);
					if (body.code === '0000') {
						resolve(body.data);
						return;
					}
					reject(new Error(body.msg || '上传失败'));
				} catch {
					reject(new Error('上传响应解析失败'));
				}
			},
			fail: () => reject(new Error('上传失败')),
		});
	});
}

async function uploadByPut(file: AssetFile, uploadUrl: string, publicUrl: string, headers: Record<string, string>) {
	if (!publicUrl) {
		throw new Error('上传凭证缺少公开地址');
	}
	const payload = await readFileAsArrayBuffer(file.path);
	await requestPut(uploadUrl, payload, {
		'Content-Type': file.mimeType,
		...headers,
	});
	return {
		url: publicUrl,
		path: publicUrl,
		assetType: file.assetType,
		mimeType: file.mimeType,
		sizeBytes: file.sizeBytes || payload.byteLength,
	};
}

function requestPut(uploadUrl: string, data: ArrayBuffer, headers: Record<string, string>) {
	return new Promise<void>((resolve, reject) => {
		uni.request({
			url: uploadUrl,
			method: 'PUT',
			data,
			header: headers,
			success: res => {
				if (res.statusCode >= 200 && res.statusCode < 300) {
					resolve();
					return;
				}
				reject(new Error(`上传失败(${res.statusCode})`));
			},
			fail: () => reject(new Error('上传失败')),
		});
	});
}

function readFileAsArrayBuffer(path: string) {
	return new Promise<ArrayBuffer>((resolve, reject) => {
		// #ifdef H5
		fetch(path)
			.then(response => {
				if (!response.ok) throw new Error('读取上传文件失败');
				return response.arrayBuffer();
			})
			.then(resolve)
			.catch(() => reject(new Error('读取上传文件失败')));
		// #endif

		// #ifdef MP-WEIXIN
		uni.getFileSystemManager().readFile({
			filePath: path,
			success: res => resolve(res.data as ArrayBuffer),
			fail: () => reject(new Error('读取上传文件失败')),
		});
		// #endif

		// #ifndef H5
		// #ifndef MP-WEIXIN
		uni.request({
			url: path,
			responseType: 'arraybuffer',
			success: res => resolve(res.data as ArrayBuffer),
			fail: () => reject(new Error('读取上传文件失败')),
		});
		// #endif
		// #endif
	});
}
