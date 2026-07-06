import fs from 'node:fs';
import path from 'node:path';

const root = process.cwd();
const read = relative => fs.readFileSync(path.join(root, relative), 'utf8');
const space = read('src/pages/space/space.vue');
const favorites = read('src/pages/favorites/favorites.vue');
const detail = read('src/pages/asset/detail.vue');
const errors = [];

const spaceRequired = [
	['space nav title', 'title="我的空间"'],
	['space image preview branch', "asset.assetType === 'image'"],
	['space image preview wrapper', 'class="asset-preview image-preview"'],
	['space image node', 'class="preview-img"'],
	['space video preview branch', "asset.assetType === 'video'"],
	['space video preview wrapper', 'class="asset-preview video-preview"'],
	['space video poster fallback', 'class="video-poster"'],
	['space css play icon', 'class="play-mark"'],
	['space text preview branch', "asset.assetType === 'text'"],
	['space text preview wrapper', 'class="text-preview"'],
	['space text excerpt helper', 'function textExcerpt'],
	['space thumb helper', 'function assetPreviewUrl'],
	['space detail navigation', "uni.navigateTo({ url: `/pages/asset/detail?id=${asset.id}` })"],
	['space empty create action', 'function goCreate()'],
	['space empty templates action', 'function goTemplates()'],
	['space empty refresh action', 'function refreshAssets()'],
	['space empty create navigation', "uni.reLaunch({ url: '/pages/home/home' })"],
	['space empty templates navigation', "uni.reLaunch({ url: '/pages/templates/templates' })"],
	['space empty illustration', 'class="state-illu empty-works-illu"'],
	['space empty primary button', '去创作'],
	['space empty secondary button', '看模板']
];

const favoriteRequired = [
	['favorites nav title', 'title="我的收藏"'],
	['favorites image preview branch', "item.asset?.assetType === 'image'"],
	['favorites image preview wrapper', 'class="fav-preview image-preview"'],
	['favorites image node', 'class="preview-img"'],
	['favorites video preview branch', "item.asset?.assetType === 'video'"],
	['favorites video preview wrapper', 'class="fav-preview video-preview"'],
	['favorites video poster fallback', 'class="video-poster"'],
	['favorites css play icon', 'class="play-mark"'],
	['favorites text preview branch', "item.asset?.assetType === 'text'"],
	['favorites text preview wrapper', 'class="text-preview"'],
	['favorites text excerpt helper', 'function textExcerpt'],
	['favorites thumb helper', 'function assetPreviewUrl'],
	['favorites detail navigation', "uni.navigateTo({ url: `/pages/asset/detail?id=${item.asset.id}` })"],
	['favorites empty space action', 'function goSpace()'],
	['favorites empty create action', 'function goCreate()'],
	['favorites empty refresh action', 'function refreshFavorites()'],
	['favorites space navigation', "uni.navigateTo({ url: '/pages/space/space' })"],
	['favorites create navigation', "uni.reLaunch({ url: '/pages/home/home' })"],
	['favorites empty illustration', 'class="state-illu empty-fav-illu"'],
	['favorites empty primary button', '去我的空间'],
	['favorites empty secondary button', '去创作']
];

const detailRequired = [
	['detail nav title', 'title="作品详情"'],
	['detail image preview', "asset.assetType === 'image'"],
	['detail video preview', "asset.assetType === 'video'"],
	['detail mime computed', 'const assetMimeType = computed'],
	['detail recreate function', 'function recreateWithReference()'],
	['detail recreate button', '参考再创作'],
	['detail recreate tool code', 'toolCode=image_edit'],
	['detail recreate asset path', 'assetPath=${encodeURIComponent(current.url)}'],
	['detail recreate asset name', 'assetName=${encodeURIComponent(name)}'],
	['detail recreate asset mime', 'assetMime=${encodeURIComponent(assetMimeType.value)}'],
	['detail recreate prompt', 'prompt=${encodeURIComponent(prompt)}'],
	['detail save image function', 'function saveImage()'],
	['detail save image button', '保存图片'],
	['detail download image', 'uni.downloadFile'],
	['detail save image album', 'uni.saveImageToPhotosAlbum']
];

for (const [label, snippet] of spaceRequired) {
	if (!space.includes(snippet)) errors.push(`space missing ${label}: ${snippet}`);
}
for (const [label, snippet] of favoriteRequired) {
	if (!favorites.includes(snippet)) errors.push(`favorites missing ${label}: ${snippet}`);
}
for (const [label, snippet] of detailRequired) {
	if (!detail.includes(snippet)) errors.push(`detail missing ${label}: ${snippet}`);
}

if (!/v-if="asset\.assetType === 'image'"[\s\S]*<image class="preview-img"[\s\S]*v-else-if="asset\.assetType === 'video'"[\s\S]*class="play-mark"[\s\S]*v-else-if="asset\.assetType === 'text'"[\s\S]*textExcerpt\(asset\.url\)/.test(space)) {
	errors.push('space must render concrete image/video/text previews instead of only URL text');
}

if (!/v-if="item\.asset\?\.assetType === 'image'"[\s\S]*<image class="preview-img"[\s\S]*v-else-if="item\.asset\?\.assetType === 'video'"[\s\S]*class="play-mark"[\s\S]*v-else-if="item\.asset\?\.assetType === 'text'"[\s\S]*textExcerpt\(item\.asset\?\.url\)/.test(favorites)) {
	errors.push('favorites must render concrete image/video/text previews instead of only URL text');
}

if (!/function recreateWithReference\(\)[\s\S]*current\.assetType !== 'image'[\s\S]*const prompt =[\s\S]*uni\.navigateTo\(\{[\s\S]*type=image_gen&toolCode=image_edit[\s\S]*assetPath=\$\{encodeURIComponent\(current\.url\)\}[\s\S]*assetName=\$\{encodeURIComponent\(name\)\}[\s\S]*assetMime=\$\{encodeURIComponent\(assetMimeType\.value\)\}[\s\S]*prompt=\$\{encodeURIComponent\(prompt\)\}/.test(detail)) {
	errors.push('detail image recreate must navigate to generate with image_edit and reference asset params');
}

if (!/v-else-if="empty"[\s\S]*class="state-illu empty-works-illu"[\s\S]*暂无作品[\s\S]*@click="goCreate"[\s\S]*@click="goTemplates"[\s\S]*@click="refreshAssets"/.test(space)) {
	errors.push('space empty state must provide an illustration plus create/templates/refresh actions instead of a passive blank card');
}

if (!/v-else-if="empty"[\s\S]*class="state-illu empty-fav-illu"[\s\S]*暂无收藏[\s\S]*@click="goSpace"[\s\S]*@click="goCreate"[\s\S]*@click="refreshFavorites"/.test(favorites)) {
	errors.push('favorites empty state must provide an illustration plus space/create/refresh actions instead of a passive blank card');
}

if (!/function saveImage\(\)[\s\S]*current\.assetType !== 'image'[\s\S]*uni\.downloadFile\(\{[\s\S]*uni\.saveImageToPhotosAlbum\(\{[\s\S]*filePath: download\.tempFilePath[\s\S]*fail: \(\) => copyAsset\(\)/.test(detail)) {
	errors.push('detail save image must download and save image results with clipboard fallback');
}

for (const [name, source] of [['space', space], ['favorites', favorites], ['detail', detail]]) {
	for (const forbidden of ['class="status-bar"', 'class="fake-status"', 'class="battery"', 'class="signal"', '9:41', 'filter:', 'blur(', 'backdrop-filter', 'clip-path']) {
		if (source.includes(forbidden)) {
			errors.push(`${name} must not use fake/high-risk UI: ${forbidden}`);
		}
	}
}

if (errors.length) {
	console.error('Space/asset prototype check failed:');
	for (const err of errors) console.error(`- ${err}`);
	process.exit(1);
}

console.log('Space/asset prototype check passed.');
