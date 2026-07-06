import fs from 'node:fs';
import path from 'node:path';

const root = process.cwd();
const read = relative => fs.readFileSync(path.join(root, relative), 'utf8');
const detail = read('src/pages/template/detail.vue');
const editor = read('src/pages/template/editor.vue');
const pages = read('src/pages.json');
const errors = [];

const required = [
	['page route', 'pages/template/detail'],
	['editor route', 'pages/template/editor'],
	['status style', 'getStatusBarStyle'],
	['top title', '相似推荐'],
	['home icon', 'class="home-icon"'],
	['vip entry', 'class="vip-hit"'],
	['vip label', 'VIP'],
	['prototype poster', 'class="hero-poster"'],
	['resolution', '1200 x 1920px'],
	['similar title', '相似推荐'],
	['similar grid', 'class="similar-grid"'],
	['favorite button', 'class="fav-hit"'],
	['start button', '开始设计'],
	['start button shine layer', 'class="start-shine"'],
	['download modal', 'class="download-mask"'],
	['download progress copy', '模板下载中...'],
	['download preparation copy', '正在准备高清设计画布'],
	['download fill layer', 'class="download-fill"'],
	['download cancel', '取消'],
	['download state', 'downloadProgress'],
	['download start', 'function startDesign()'],
	['download cancel handler', 'function cancelDownload()'],
	['continue after download', 'function continueDesignAfterDownload()'],
	['open editor function', 'function openTemplateEditor(item: TemplateCard)'],
	['open editor cache', "uni.setStorageSync('templateEditor:selected', item)"],
	['open editor navigation', '/pages/template/editor?key=${key}'],
	['use template api', 'apiUseTemplate'],
	['template generate', 'function goTemplateGenerate'],
	['asset query', 'function buildAssetQuery(images: ChosenImage[])'],
	['choose material', 'function chooseTemplateAssets'],
	['material upload', 'uploadTemplateAssets'],
	['cached context', "uni.getStorageSync('templateDetail:selected')"],
	['remote detail', 'apiGetTemplateDetail'],
	['similar click', 'openSimilar(item)'],
	['no fake status', 'class="detail-shell"']
];

for (const [label, snippet] of required) {
	const source = label === 'page route' || label === 'editor route' ? pages : detail;
	if (!source.includes(snippet)) errors.push(`template detail missing ${label}: ${snippet}`);
}

if (!/function startDesign\(\)[\s\S]*downloadOpen\.value = true[\s\S]*downloadProgress\.value = 8[\s\S]*setInterval[\s\S]*downloadProgress\.value = Math\.min\(100[\s\S]*continueDesignAfterDownload\(\)/.test(detail)) {
	errors.push('template detail startDesign must show a real progress overlay before entering the design flow');
}

if (!/function continueDesignAfterDownload\(\)[\s\S]*const current = card\.value[\s\S]*openTemplateEditor\(current\)/.test(detail)) {
	errors.push('template detail download completion must enter the prototype editor page');
}

if (!/function openTemplateEditor\(item: TemplateCard\)[\s\S]*uni\.setStorageSync\('templateEditor:selected', item\)[\s\S]*const key = encodeURIComponent\(item\.key \|\| templateTitle\(item\)\)[\s\S]*\/pages\/template\/editor\?key=\$\{key\}/.test(detail)) {
	errors.push('template detail must cache selected template and navigate to editor');
}

if (!/function goTemplateGenerate\(item: TemplateCard, taskId = 0, images: ChosenImage\[\] = \[\]\)[\s\S]*const type = templateTaskType\(item\)[\s\S]*const prompt = templatePrompt\(item, images\)[\s\S]*taskId > 0 \? `&taskId=\$\{taskId\}` : ''[\s\S]*buildAssetQuery\(images\)[\s\S]*prompt=\$\{encodeURIComponent\(prompt\)\}/.test(detail)) {
	errors.push('template detail generation must preserve taskId, prompt and selected assets');
}

if (!/function chooseTemplateAssets\(item: TemplateCard\)[\s\S]*parseTemplateMaterialSchema\(item\)[\s\S]*uni\.chooseImage\(\{[\s\S]*await submitTemplateWithAssets\(item, images\)/.test(detail)) {
	errors.push('template detail image-like templates must choose schema-sized materials');
}

if (!/async function submitTemplateWithAssets\(item: TemplateCard, images: ChosenImage\[\]\)[\s\S]*uploadTemplateAssets\(item, images\)[\s\S]*apiUseTemplate\(item\.key, \{ prompt: defaultPrompt, assetIds \}\)[\s\S]*goTemplateGenerate\(item, taskId, images\)[\s\S]*catch \(e\)[\s\S]*goTemplateGenerate\(item, 0, images\)/.test(detail)) {
	errors.push('template detail material flow must upload materials, use API with assetIds and fall back to generate page');
}

if (!/v-if="downloadOpen"[\s\S]*class="download-mask"[\s\S]*@touchmove\.stop\.prevent[\s\S]*@touchend\.stop\.prevent[\s\S]*class="download-card"[\s\S]*@touchend\.stop[\s\S]*class="download-ring"[\s\S]*\{\{ downloadProgress \}\}%[\s\S]*@tap\.stop="cancelDownload"[\s\S]*@touchend\.stop\.prevent="cancelDownload"/.test(detail)) {
	errors.push('template detail download overlay must block background scroll and expose cancel');
}

if (!/class="download-ring"[\s\S]*class="download-fill"[\s\S]*\{\{ downloadProgress \}\}%[\s\S]*class="download-sub"[\s\S]*正在准备高清设计画布/.test(detail)) {
	errors.push('template detail download overlay must match video with ring fill, progress and preparation copy');
}

if (!/class="bottom-bar"[\s\S]*class="fav-hit"[\s\S]*toggleFavorite[\s\S]*class="start-btn"[\s\S]*startDesign/.test(detail)) {
	errors.push('template detail bottom bar must expose favorite and start design actions');
}

if (!/class="start-btn"[\s\S]*class="start-shine"[\s\S]*\{\{ actionText \}\}[\s\S]*\.start-btn\s*\{[\s\S]*linear-gradient\(90deg, #6f67ff/.test(detail)) {
	errors.push('template detail start button must keep the video-like purple gradient CTA with shine layer');
}


const editorRequired = [
	['editor status style', 'getStatusBarStyle'],
	['editor top', 'class="editor-top"'],
	['watermark pill', '去除官方水印'],
	['save button', '保存'],
	['tip bubble', '可以直接在画布中超清导出图片啦～'],
	['tip spark', 'class="tip-spark"'],
	['tip hidden while sheets', 'v-if="!showExportSheet && !activeToolSheet && !showLayerPanel"'],
	['canvas stage', 'class="canvas-stage"'],
	['design poster', 'class="design-poster"'],
	['watermark overlay', 'class="watermark-grid"'],
	['title layer', 'class="title-layer"'],
	['product layer', 'class="product-layer"'],
	['undo action', 'function undo()'],
	['redo action', 'function redo()'],
	['tool strip', 'class="tool-strip"'],
	['tool strip animated scroll', ':scroll-with-animation="true"'],
	['template tool', "{ key: 'template', label: '模板' }"],
	['size tool', "{ key: 'size', label: '尺寸' }"],
	['collage tool', "{ key: 'collage', label: '拼图' }"],
	['image tool', "{ key: 'image', label: '加图' }"],
	['text tool', "{ key: 'text', label: '加字' }"],
	['sticker tool', "{ key: 'sticker', label: '贴纸' }"],
	['background tool', "{ key: 'background', label: '背景' }"],
	['remove watermark handler', 'function removeWatermark()'],
	['save handler', 'function saveDesign()'],
	['template editor cache', "uni.getStorageSync('templateEditor:selected')"],
	['layer panel', 'function openLayerPanel()'],
	['layer panel state', 'showLayerPanel'],
	['layer items', 'const layerItems'],
	['layer close handler', 'function closeLayerPanel()'],
	['layer choose handler', 'function chooseLayer(layer: LayerItem)'],
	['layer mask', 'class="layer-mask"'],
	['layer list', 'class="layer-list"'],
	['layer touch lock', '@touchmove.stop.prevent @tap="closeLayerPanel" @touchend.stop.prevent="closeLayerPanel"'],
	['tool sheet state', 'activeToolSheet'],
	['tool sheet options', 'toolSheetOptions'],
	['tool sheet selected options', 'selectedToolOptions'],
	['tool sheet open handler', 'function openToolSheet(key: ToolSheetKey)'],
	['tool sheet close handler', 'function closeToolSheet()'],
	['tool option chooser', 'function chooseToolOption(option: { label: string; desc: string })'],
	['tool sheet mask', 'class="tool-sheet-mask"'],
	['tool option list', 'class="tool-option-list"'],
	['export actions', 'const exportActions'],
	['export sheet state', 'showExportSheet'],
	['export close handler', 'function closeExportSheet()'],
	['export action handler', 'function chooseExportAction(action: ExportAction)'],
	['export sheet mask', 'class="export-mask"'],
	['export action list', 'class="export-list"']
];

for (const [label, snippet] of editorRequired) {
	if (!editor.includes(snippet)) errors.push(`template editor missing ${label}: ${snippet}`);
}

if (!/function removeWatermark\(\)[\s\S]*watermarkRemoved\.value = true[\s\S]*pushHistory\(\)[\s\S]*已去除官方水印/.test(editor)) {
	errors.push('template editor watermark action must mutate state and push history');
}

if (!/function saveDesign\(\)[\s\S]*saving\.value = true[\s\S]*setTimeout[\s\S]*已保存到我的空间/.test(editor)) {
	errors.push('template editor save action must show saving state and completion feedback');
}

if (!/function toggleMore\(\)[\s\S]*closeToolSheet\(\)[\s\S]*showLayerPanel\.value = false[\s\S]*showExportSheet\.value = true[\s\S]*function closeExportSheet\(\)[\s\S]*showExportSheet\.value = false[\s\S]*function chooseExportAction\(action: ExportAction\)[\s\S]*uni\.setClipboardData\?\.\([\s\S]*saveDesign\(\)[\s\S]*已导出高清图片/.test(editor)) {
	errors.push('template editor more button must open export actions, support copy/save/export and close reliably');
}

if (!/v-if="showExportSheet"[\s\S]*class="export-mask"[\s\S]*@touchmove\.stop\.prevent[\s\S]*@touchend\.stop\.prevent="closeExportSheet"[\s\S]*v-for="action in exportActions"[\s\S]*chooseExportAction\(action\)/.test(editor)) {
	errors.push('template editor export sheet must isolate touches and render export actions');
}

if (!/function selectTool\(tool: EditorTool\)[\s\S]*activeTool\.value = tool\.key[\s\S]*tool\.key === 'image'[\s\S]*chooseImageLayer\(\)[\s\S]*tool\.key === 'text'[\s\S]*tool\.key === 'sticker'[\s\S]*openToolSheet\(tool\.key\)/.test(editor)) {
	errors.push('template editor bottom tools must have real state/actions, not static icons');
}

if (!/function openToolSheet\(key: ToolSheetKey\)[\s\S]*activeToolSheet\.value = key[\s\S]*function closeToolSheet\(\)[\s\S]*activeToolSheet\.value = ''[\s\S]*function chooseToolOption\(option: \{ label: string; desc: string \}\)[\s\S]*selectedToolOptions\.value = \{ \.\.\.selectedToolOptions\.value, \[key\]: option\.label \}[\s\S]*card\.value = \{ \.\.\.card\.value, resolution: option\.label \}[\s\S]*pushHistory\(\)[\s\S]*showToast\(`已应用\$\{option\.label\}`\)/.test(editor)) {
	errors.push('template editor template/size/collage/background tools must open option sheets and apply selections');
}

if (!/v-if="activeToolSheet"[\s\S]*class="tool-sheet-mask"[\s\S]*@touchmove\.stop\.prevent[\s\S]*@touchend\.stop\.prevent="closeToolSheet"[\s\S]*v-for="option in activeToolSheetOptions"[\s\S]*chooseToolOption\(option\)/.test(editor)) {
	errors.push('template editor tool option sheet must isolate touches and render selectable options');
}

if (!/class="editor-actions"[\s\S]*@tap="undo"[\s\S]*@tap="redo"[\s\S]*@tap="openLayerPanel"/.test(editor)) {
	errors.push('template editor must expose undo, redo and layer panel controls');
}

if (!/function openLayerPanel\(\)[\s\S]*showLayerPanel\.value = true[\s\S]*function closeLayerPanel\(\)[\s\S]*showLayerPanel\.value = false[\s\S]*function chooseLayer\(layer: LayerItem\)[\s\S]*selectedLayer\.value = layer\.key[\s\S]*showToast\(`已选中\$\{layer\.label\}`\)/.test(editor)) {
	errors.push('template editor layer panel must open, close, select layers and give feedback');
}

if (!/v-if="showLayerPanel"[\s\S]*class="layer-mask"[\s\S]*@touchmove\.stop\.prevent[\s\S]*@touchend\.stop\.prevent="closeLayerPanel"[\s\S]*class="layer-panel"[\s\S]*@touchend\.stop[\s\S]*v-for="layer in layerItems"[\s\S]*chooseLayer\(layer\)/.test(editor)) {
	errors.push('template editor layer panel must isolate touches and render selectable layer rows');
}

if (!/class="tool-strip"[\s\S]*v-for="tool in editorTools"[\s\S]*selectTool\(tool\)/.test(editor)) {
	errors.push('template editor toolbar must render selectable tools from state');
}

if (!/v-if="!showExportSheet && !activeToolSheet && !showLayerPanel"[\s\S]*class="tip-bubble"[\s\S]*class="tip-spark"[\s\S]*可以直接在画布中超清导出图片啦～/.test(editor)) {
	errors.push('template editor video tip bubble must hide while sheets are open and include the sparkle glyph as CSS');
}

if (!/class="tool-strip"[\s\S]*:scroll-with-animation="true"[\s\S]*\.tool-item\.active \.tool-icon[\s\S]*background: #f2f0ff/.test(editor)) {
	errors.push('template editor bottom toolbar must scroll smoothly and show active tool feedback');
}

for (const source of [detail, editor]) {
for (const forbidden of ['class="status-bar"', 'class="fake-status"', 'class="battery"', 'class="signal"', '9:41', 'filter:', 'blur(', 'backdrop-filter', 'clip-path', '⌕', '◌', '⌫', '▧', '▣', '▤', '◎', '♙', '⌁', '⌬', '☆', '♢', '●', '◆', '▦', '▾', '⌄', '⌃', '☺', '□', '◉', '✎', '⊞', '⚛', '✨', '🪙', '😯', '🔥', '‹', '›', '↶', '↷', '×']) {
	if (source.includes(forbidden)) errors.push(`template detail/editor must not use fake/high-risk UI or fragile glyph: ${forbidden}`);
}
}

if (errors.length) {
	console.error('Template detail prototype check failed:');
	for (const err of errors) console.error(`- ${err}`);
	process.exit(1);
}

console.log('Template detail prototype check passed.');
