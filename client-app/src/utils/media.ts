export type XcxChosenImage = {
	path: string;
	name: string;
	size: number;
	assetId?: number;
	uploadedUrl?: string;
	mimeType?: string;
};

export type XcxChooseImageOptions = {
	count?: number;
	fallbackName?: string;
	sizeType?: Array<'original' | 'compressed'>;
	sourceType?: Array<'album' | 'camera'>;
};

export type XcxChooseImageSuccess = (images: XcxChosenImage[], raw: UniApp.ChooseImageSuccessCallbackResult) => void;

const defaultChooseImageOptions: Required<XcxChooseImageOptions> = {
	count: 1,
	fallbackName: 'asset.jpg',
	sizeType: ['compressed'],
	sourceType: ['album', 'camera'],
};

export function resolveChosenImages(res: UniApp.ChooseImageSuccessCallbackResult | any, fallbackName = 'asset.jpg'): XcxChosenImage[] {
	const files = Array.isArray(res?.tempFiles) ? res.tempFiles : (res?.tempFiles ? [res.tempFiles] : []);
	const paths = res?.tempFilePaths || [];
	const maxLength = Math.max(files.length, paths.length);
	const baseName = fallbackName.replace(/\.jpg$/i, '');

	return Array.from({ length: maxLength }, (_, index) => {
		const file = (files[index] || {}) as any;
		return {
			path: file.path || file.tempFilePath || paths[index] || '',
			name: file.name || `${baseName}-${index + 1}.jpg`,
			size: Number(file.size || 0),
		};
	}).filter(item => !!item.path);
}

export function chooseImages(options: XcxChooseImageOptions, success: XcxChooseImageSuccess) {
	const merged = { ...defaultChooseImageOptions, ...options };
	uni.chooseImage({
		count: merged.count,
		sizeType: merged.sizeType,
		sourceType: merged.sourceType,
		success: (res) => {
			const images = resolveChosenImages(res, merged.fallbackName);
			success(images, res);
		},
	});
}
