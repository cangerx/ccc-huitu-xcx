import fs from 'node:fs';
import path from 'node:path';

const root = process.cwd();
const file = path.join(root, 'src/pages/home/home.vue');
const source = fs.readFileSync(file, 'utf8');
const cameraTrigger = fs.readFileSync(path.join(root, 'src/components/xcx-camera-trigger/xcx-camera-trigger.vue'), 'utf8');
const errors = [];

const requiredSnippets = [
	['category 热门', "label: '热门'"],
	['category 热门 CSS flame', 'class="hot-flame"'],
	['category 电商套图', "label: '电商套图'"],
	['category 社交媒体', "label: '社交媒体'"],
	['category 带货视频', "label: '带货视频'"],
	['category 服饰穿戴', "label: '服饰穿戴'"],
	['category 人物互动', "label: '人物互动'"],
	['AI card', 'class="ai-card"'],
	['AI tag', 'AI团队'],
	['prompt textarea', 'class="prompt-input"'],
	['function item tool key type', 'key: string;'],
	['function item commerce tool code', "key: 'commerce_set'"],
	['function item commerce form url', "url: '/pages/tool-intro/commerce-set'"],
	['function item cutout tool code', "key: 'cutout'"],
	['function item erase tool code', "key: 'ai_erase'"],
	['function item image edit tool code', "key: 'image_edit'"],
	['function item viral video tool code', "key: 'viral_video'"],
	['function item detail tool code', "key: 'detail_a_plus'"],
	['function item detail form url', "url: '/pages/tool-intro/aplus'"],
	['tool generate handler', 'function goToolGenerate(item: FuncItem)'],
	['tool generate passes toolCode', 'toolCode=${encodeURIComponent(item.key)}'],
	['tool generate passes default prompt', 'prompt=${encodeURIComponent(prompt)}'],
	['function grid fallback uses tool generate', 'goToolGenerate(item)'],
	['asset add button', 'quick add'],
	['asset material button', 'quick material'],
	['mode button', 'quick magic'],
	['voice button', 'mic-icon'],
	['send button', 'send-icon'],
	['asset sheet', 'showAssetSheet'],
	['asset sheet title', '资产库'],
	['asset tabs 最近保存', "'最近保存'"],
	['asset tabs 套图配方', "'套图配方'"],
	['asset tabs 模特库', "'模特库'"],
	['asset empty text', '这里还什么都没有呢~'],
	['mode sheet', 'showModeSheet'],
	['mode sheet title', '选择模式'],
	['normal mode', '普通模式'],
	['pro mode', '高级模式'],
	['mode cost table', 'cost-table'],
	['mode cost table no coin emoji', "normal: '2豆/次'"],
	['mode confirm button', 'confirmMode'],
	['category sheet state', 'showCategorySheet'],
	['category sheet title', '全部创作入口'],
	['category sheet actions data', 'const categorySheetActions'],
	['category sheet common action tools', "label: '全部工具'"],
	['category sheet common action templates', "label: '模板中心'"],
	['category sheet common action academy', "label: '教程中心'"],
	['category sheet common action canvas', "label: '空白画布'"],
	['category sheet open handler', 'function openCategorySheet()'],
	['category sheet close handler', 'function closeCategorySheet()'],
	['category sheet card handler', 'selectCategoryFromSheet'],
	['category sheet action handler', 'openCategoryAction'],
	['home tab state', 'activeHomeTab'],
	['home tab click handler', 'selectHomeTab'],
	['home feed filter state', 'activeFeedFilter'],
	['home feed filter click handler', 'selectFeedFilter'],
	['home feed filter sheet state', 'showFeedFilterSheet'],
	['home feed filter sheet open handler', 'openFeedFilterSheet'],
	['home feed filter sheet close handler', 'closeFeedFilterSheet'],
	['home feed filter sheet option handler', 'chooseFeedSheetOption'],
	['home feed filter sheet reset handler', 'resetFeedFilters'],
	['home feed filter sheet tabs', 'feedSheetTabs'],
	['home feed filter sheet options', 'feedFilterOptions'],
	['home feed filter sheet markup', 'class="bottom-sheet filter-sheet"'],
	['home feed sort toggle', 'toggleSort'],
	['home feed poster data', 'const feedPosters'],
	['home feed poster actions', 'const posterActions'],
	['home feed poster click handler', 'function openPoster(key: PosterKey)'],
	['home feed filtered display', 'displayPosterKeys'],
	['home feed poster display cache', 'posterDisplayState'],
	['home feed filter touched state', 'feedFilterTouched'],
	['home feed poster visibility', 'isPosterVisible'],
	['home feed dynamic poster slots', 'posterSlotClass'],
	['reference-video prompt active state', 'promptActive'],
	['reference-video long prompt state', 'longPrompt'],
	['reference-video prompt active class', "'prompt-active': promptActive"],
	['reference-video long prompt class', "'long-prompt': longPrompt"],
	['feed search placeholder', 'placeholder="直播封面"'],
	['static feed search while sheet open', 'class="search-input search-input-static"'],
	['feed search css icon', 'class="search-mark"'],
	['feed search css icon lens', 'class="search-lens feed"'],
	['camera search', 'openCameraSearch'],
	['camera trigger component', 'xcx-camera-trigger'],
	['camera trigger take event', '@take="openCameraSearch"'],
	['camera trigger fallback', 'fallback-name="home-camera.jpg"'],
	['shared camera choose api', 'chooseImages({ count: props.count, fallbackName: props.fallbackName }'],
	['camera search passes asset path', 'assetPath=${encodeURIComponent(file.path)}'],
	['camera search passes asset name', 'assetName=${encodeURIComponent(file.name'],
	['camera search opens ai generate tool', 'toolCode=ai_generate'],
	['camera search passes prompt', 'prompt=${encodeURIComponent(prompt)}'],
	['feed tabs', 'feed-tabs'],
	['feed filters', 'filter-row'],
	['feed active filter style', '.filter-item.active text'],
	['feed css filter arrow', 'class="filter-arrow"'],
	['feed css filter arrow border', 'border-right: 3rpx solid #8e949a'],
	['waterfall poster board', 'poster-board'],
	['waterfall poster v-show', 'v-show="isPosterVisible'],
	['waterfall poster click social', '@click="openPoster(\'social\')"'],
	['waterfall poster click summer', '@click="openPoster(\'summer\')"'],
	['waterfall dynamic slot css', '.poster.slot-0'],
	['waterfall css play indicator', '.poster::before'],
	['feed brand css grid', 'class="brand-grid"'],
	['feed cat css illustration', 'class="cat"'],
	['tabbar hidden while sheet open', '<xcx-tabbar v-if="!sheetOpen" active="home" />'],
	['asset sheet stable tap close', 'class="sheet-mask" @touchmove.stop.prevent @tap="closeAssetSheet"'],
	['asset sheet close button tap stop', 'class="sheet-close left" @tap.stop="closeAssetSheet"'],
	['mode sheet stable tap close', 'class="sheet-mask" @touchmove.stop.prevent @tap="closeModeSheet"'],
	['mode sheet close button tap stop', 'class="sheet-close right" @tap.stop="closeModeSheet"'],
	['category sheet stable tap close', 'class="sheet-mask" @touchmove.stop.prevent @tap="closeCategorySheet"'],
	['feed sheet stable tap close', 'class="sheet-mask" @touchmove.stop.prevent @tap="closeFeedFilterSheet"'],
	['scroll disabled while sheet open', ':scroll-y="!sheetOpen"'],
	['left search circle', 'class="top-icon search-btn"'],
	['AI tag css atom icon', 'class="atom-icon"'],
	['compact toggle', 'toggleCompactHero'],
	['reference-video inspiration handler', 'selectInspirationCard'],
	['reference-video office inspiration', '夏季办公室养生小红书图文'],
	['reference-video air fryer inspiration', '空气炸锅亚马逊套图'],
	['reference-video food inspiration', '手绘风格plog夜宵美食'],
	['reference-video shaver inspiration', '电动剃须刀礼盒套图'],
	['reference-video appliance tone', "'appliance'"],
	['reference-video shaver tone', "'shaver'"],
	['compact toggle css chevron', 'class="toggle-chevron"'],
	['compact inspiration scroll', 'class="inspiration-scroll"'],
	['compact inspiration cards', 'class="inspiration-card"'],
	['compact category row', '.compact .category-row'],
	['compact AI card', '.compact .ai-card'],
	['compact hides lower hero content', '.compact .func-grid'],
	['asset thumbnails capped', '.asset-chip:nth-child(n + 4)'],
	['home tabs css down arrow', 'class="tabs-down"'],
	['static prompt while sheet open', 'class="prompt-input prompt-static"']
];

for (const [label, snippet] of requiredSnippets) {
	const haystack = label === 'shared camera choose api' ? cameraTrigger : source;
	if (!haystack.includes(snippet)) {
		errors.push(`missing ${label}: ${snippet}`);
	}
}

const forbiddenFakeStatusSnippets = [
	'class="status-bar"',
	'class="fake-status"',
	'class="battery"',
	'class="signal"',
	'9:41'
];

for (const snippet of forbiddenFakeStatusSnippets) {
	if (source.includes(snippet)) {
		errors.push(`home page must not draw fake system status UI: ${snippet}`);
	}
}

if (source.includes('<text class="search-mark"')) {
	errors.push('home feed search icon must be CSS-drawn, not a text glyph');
}

for (const forbidden of ['<text class="tiny-brand">▦ 苍图设计室</text>', '<text class="tiny-brand dark">▦ 苍图设计室</text>', '<text class="cat">⌁</text>', '<text class="filter-arrow">⌄</text>', '<text class="down">⌄</text>', "'⌃'", "'⌄'", '<text class="atom">⚛</text>']) {
	if (source.includes(forbidden)) {
		errors.push(`home feed poster decoration must be CSS-drawn instead of font glyphs: ${forbidden}`);
	}
}

if (source.includes('🪙') || source.includes('😯') || source.includes('🔥')) {
	errors.push('home must not rely on emoji glyphs for hot labels, surprise faces or cost units');
}

if (!/const funcs:[\s\S]*电商套图[\s\S]*智能抠图[\s\S]*AI消除[\s\S]*画质修复[\s\S]*空白画布[\s\S]*图片编辑[\s\S]*爆款视频[\s\S]*详情页A\+/.test(source)) {
	errors.push('home function grid must keep the prototype eight-item order');
}

if (!/const funcs:[\s\S]*电商套图[\s\S]*url: '\/pages\/tool-intro\/commerce-set'[\s\S]*详情页A\+[\s\S]*url: '\/pages\/tool-intro\/aplus'/.test(source)) {
	errors.push('home commerce/detail function entries must navigate to the video-reference form pages');
}

if (!/const tabs = \['推荐', '爆款视频', '小暑时节', '电商主图'\]/.test(source)) {
	errors.push('home feed tabs must match prototype labels');
}


if (/class="home-tabs upper"|class="preview-cards"/.test(source)) {
	errors.push('home must not render a second recommendation tab/card block above the feed header; keep only feed search/tabs/filter to avoid duplicate 推荐 sections');
}

if (/class="slider-dots"|\.slider-dots|class="dot active"/.test(source)) {
	errors.push('home must not render the unused carousel dots between the function grid and commerce banner');
}

if (!/\.top-screen\s*\{[\s\S]*height:\s*calc\(var\(--status-bar-height\) \+ 1340rpx\)/.test(source)) {
	errors.push('home top screen height must end after the commerce banner so the feed header does not duplicate below an extra preview recommendation block');
}

if (!/\.compact-toggle\s*\{[\s\S]*top:\s*calc\(var\(--status-bar-height\) \+ 674rpx\)/.test(source)) {
	errors.push('home hero collapse toggle must sit below the AI card instead of touching its bottom edge');
}

if (!/\.func-grid\s*\{[\s\S]*top:\s*calc\(var\(--status-bar-height\) \+ 748rpx\)/.test(source)) {
	errors.push('home function grid must keep a breathable gap below the collapse toggle');
}


if (!/const filters = \['行业', '用途', '版式', '更多'\]/.test(source)) {
	errors.push('home feed filters must match prototype labels');
}

if (!/const feedPosters:[\s\S]*tab: '爆款视频'[\s\S]*tags: \['行业', '用途'\][\s\S]*tab: '电商主图'[\s\S]*tab: '小暑时节'/.test(source)) {
	errors.push('home feed posters must carry tab/filter metadata so tabs and filters affect the waterfall');
}

if (!/const displayPosterKeys = computed<PosterKey\[\]>\(\(\) =>[\s\S]*activeHomeTab\.value === '推荐'[\s\S]*feedFilterTouched\.value[\s\S]*tags\.includes\(activeFeedFilter\.value\)[\s\S]*sortSelected\.value[\s\S]*sorted\.map\(item => item\.key\)/.test(source)) {
	errors.push('home feed tabs, filters and sort must compute visible poster keys instead of only changing label color');
}

if (!/const posterDisplayState = computed\(\(\) =>[\s\S]*displayPosterKeys\.value\.forEach[\s\S]*slotClass: `slot-\$\{index\}`/.test(source)) {
	errors.push('home poster visibility and slot class must be cached in a computed map to avoid repeated includes/indexOf work during render');
}

if (!/let lastHomeScrollStage = 0[\s\S]*function handleHomeScroll\(event: any\)[\s\S]*if \(stage === lastHomeScrollStage\) return[\s\S]*homeScrollStage\.value = stage/.test(source)) {
	errors.push('home scroll handler must only update reactive state when the coarse scroll stage changes');
}

if (/homeScrolling|homeScrollTimer|is-scrolling|:scroll-with-animation="true"|scroll-behavior:\s*smooth/.test(source)) {
	errors.push('home must not use per-scroll reactive toggles or forced smooth scroll animation because they hurt response speed');
}

if (!/const posterActions: Record<PosterKey, PosterAction> = \{[\s\S]*social:[\s\S]*toolCode: 'viral_video'[\s\S]*price:[\s\S]*toolCode: 'commerce_set'[\s\S]*summer:[\s\S]*toolCode: 'commerce_set'[\s\S]*luck:[\s\S]*toolCode: 'ai_generate'/.test(source)) {
	errors.push('home feed poster cards must map to concrete generation prompts and tool codes');
}

if (!/function openPoster\(key: PosterKey\)[\s\S]*posterActions\[key\][\s\S]*promptText\.value = meta\.prompt[\s\S]*goGenerate\(meta\.type, meta\.prompt, meta\.toolCode\)/.test(source)) {
	errors.push('home feed poster click must fill prompt and navigate to generation instead of being a static card');
}

if (!/function selectFeedFilter\(item: string\)[\s\S]*activeFeedFilter\.value = item[\s\S]*feedFilterTouched\.value = true/.test(source)) {
	errors.push('home feed filter click must mark filter as active and affect poster list');
}

if (!/function selectCategory\(item: CategoryItem\)[\s\S]*if \(item\.label === '带货视频'\)[\s\S]*activeHomeTab\.value = '爆款视频'[\s\S]*if \(item\.label === '电商套图'\)[\s\S]*activeHomeTab\.value = '电商主图'/.test(source)) {
	errors.push('home category selection should keep first-screen category and feed tabs in sync for video/ecommerce states');
}


if (!/v-if="showAssetSheet"[\s\S]*class="sheet-mask"[\s\S]*@touchmove\.stop\.prevent[\s\S]*@tap="closeAssetSheet"[\s\S]*class="bottom-sheet asset-sheet"[\s\S]*@touchmove\.stop[\s\S]*@tap\.stop[\s\S]*class="sheet-close left" @tap\.stop="closeAssetSheet"/.test(source)) {
	errors.push('home asset sheet must close via tap-safe mask/close button without swallowing click events');
}

if (!/v-if="showModeSheet"[\s\S]*class="sheet-mask"[\s\S]*@touchmove\.stop\.prevent[\s\S]*@tap="closeModeSheet"[\s\S]*class="bottom-sheet mode-sheet"[\s\S]*@touchmove\.stop[\s\S]*@tap\.stop[\s\S]*class="sheet-close right" @tap\.stop="closeModeSheet"/.test(source)) {
	errors.push('home mode sheet must close via tap-safe mask/close button without swallowing click events');
}

if (/class="sheet-mask"[\s\S]{0,120}catchtouchmove="true"|class="sheet-mask"[\s\S]{0,160}@touchstart\.stop/.test(source)) {
	errors.push('home sheets must not use catchtouchmove plus touchstart.stop on the mask because it can swallow close taps on mp-weixin');
}

if (!/const sheetOpen = computed\(\(\) => showAssetSheet\.value \|\| showModeSheet\.value \|\| showCategorySheet\.value \|\| showFeedFilterSheet\.value\)/.test(source)) {
	errors.push('home all bottom sheets, including category and feed-filter sheets, must hide tabbar and disable page scroll');
}

if (!/function openCategorySheet\(\)[\s\S]*uni\.hideKeyboard\?\.\(\)[\s\S]*showAssetSheet\.value = false[\s\S]*showModeSheet\.value = false[\s\S]*showCategorySheet\.value = true/.test(source)) {
	errors.push('home more grid button must open a real category/action sheet and close other sheets');
}

if (!/v-if="showCategorySheet"[\s\S]*class="sheet-mask"[\s\S]*@touchmove\.stop\.prevent[\s\S]*@tap="closeCategorySheet"[\s\S]*class="bottom-sheet category-sheet"[\s\S]*@touchmove\.stop[\s\S]*@tap\.stop[\s\S]*v-for="item in categories"[\s\S]*selectCategoryFromSheet\(item\)[\s\S]*v-for="item in categorySheetActions"[\s\S]*openCategoryAction\(item\)/.test(source)) {
	errors.push('home category sheet must isolate touches with tap-safe close and provide real category/action entries');
}

if (!/v-if="showFeedFilterSheet"[\s\S]*class="sheet-mask"[\s\S]*@touchmove\.stop\.prevent[\s\S]*@tap="closeFeedFilterSheet"[\s\S]*class="bottom-sheet filter-sheet"[\s\S]*@touchmove\.stop[\s\S]*@tap\.stop[\s\S]*v-for="tab in feedSheetTabs"[\s\S]*activeFeedSheet = tab[\s\S]*v-for="option in activeFeedOptions"[\s\S]*chooseFeedSheetOption\(option\)/.test(source)) {
	errors.push('home feed filter/sort sheet must isolate touches with tap-safe close and provide real selectable filter/sort options');
}

if (!/type AssetPreviewItem = \{[\s\S]*source: 'default' \| 'local' \| 'preset'[\s\S]*path\?: string/.test(source)) {
	errors.push('home asset previews must model default, preset and local uploaded materials');
}

if (!/const assetPresets:[\s\S]*套图配方[\s\S]*跨境电商套图[\s\S]*社媒带货视频[\s\S]*模特库[\s\S]*夏日度假女模/.test(source)) {
	errors.push('home asset sheet must provide prototype-like套图配方/模特库 presets instead of a purely empty static panel');
}

if (!/function chooseSheetAssets\(\)[\s\S]*uni\.chooseImage\(\{[\s\S]*count: 3[\s\S]*selectedAssetPreviews\.value = images\.slice\(0, 3\)/.test(source)) {
	errors.push('home asset sheet must support adding real local images and showing them in the AI card');
}

if (!/function useAssetPreset\(item: AssetPreset\)[\s\S]*selectCategory\(match\)[\s\S]*selectedAssetPreviews\.value = item\.tones\.map[\s\S]*promptText\.value = item\.prompt/.test(source)) {
	errors.push('home asset presets must update category, thumbnails and prompt text');
}

if (!/function removeAssetPreview\(item: AssetPreviewItem\)[\s\S]*hiddenDefaultAssets\.value[\s\S]*selectedAssetPreviews\.value = selectedAssetPreviews\.value\.filter/.test(source)) {
	errors.push('home asset thumbnail close buttons must change real selection state');
}

if (!/function selectedLocalAssetQuery\(\)[\s\S]*assetPaths=[\s\S]*assetNames=[\s\S]*assetMimes=[\s\S]*assetSizes=/.test(source)) {
	errors.push('home generation should pass selected local materials as multi-reference asset query params');
}

if (!/function chooseToolAsset\(item: FuncItem\)[\s\S]*uni\.chooseImage\(\{[\s\S]*toolCode=\$\{encodeURIComponent\(item\.key\)\}[\s\S]*assetPath=\$\{encodeURIComponent\(file\.path\)\}/.test(source)) {
	errors.push('home cutout/erase/image-edit entries must request an image and pass it to generate page');
}

if (!/function goGenerate\(type: TaskType = 'image_gen', prompt = '', code = ''\)[\s\S]*toolCode=\$\{encodeURIComponent\(code\)\}[\s\S]*mode=\$\{selectedMode\.value\}[\s\S]*selectedLocalAssetQuery\(\)/.test(source)) {
	errors.push('home main send must carry selected tool code, generation mode and selected local assets');
}

if (!/:class="[^"]*compact:\s*compactHero[^"]*"/.test(source)) {
	errors.push('home top screen must bind compactHero to compact class');
}

if (!source.includes("'asset-active': hasAssetCard")) {
	errors.push('home top screen must bind asset-active class for material prompt layout');
}

if (!/\.top-icon\s*\{[\s\S]*width:\s*74rpx[\s\S]*height:\s*74rpx[\s\S]*border-radius:\s*50%/.test(source)) {
	errors.push('home top search button must be a stable circular control');
}

if (/academy-btn|academy-hat|openAcademy/.test(source)) {
	errors.push('home must not render the unused academy circle because it conflicts with the native WeChat capsule area');
}

if (!/\.hero-title\s*\{[\s\S]*left:\s*50%[\s\S]*width:\s*690rpx[\s\S]*font-size:\s*(32|33)rpx[\s\S]*white-space:\s*nowrap/.test(source)) {
	errors.push('home hero title must use stable centered width and no-wrap sizing to avoid cross-runtime truncation');
}

if (!/\.compact \.inspiration-scroll\s*\{[\s\S]*opacity:\s*1[\s\S]*pointer-events:\s*auto/.test(source)) {
	errors.push('home compact state must reveal horizontal inspiration cards');
}

if (!/\.compact \.ai-card\s*\{[\s\S]*top:\s*calc\(var\(--status-bar-height\) \+ 680rpx\)/.test(source)) {
	errors.push('home compact AI card must stay above the tabbar with a stable top offset');
}

if (!/\.compact \.compact-toggle\s*\{[\s\S]*top:\s*calc\(var\(--status-bar-height\) \+ 984rpx\)/.test(source)) {
	errors.push('home compact expand/collapse toggle must remain visible below the AI card');
}

if (!/\.ai-card\.has-asset\s*\{[\s\S]*height:\s*472rpx/.test(source)) {
	errors.push('home material-state AI card must grow to fit asset thumbnails and long prompt');
}

if (!/\.prompt-active \.ai-card\s*\{[\s\S]*height:\s*392rpx/.test(source)) {
	errors.push('home reference-video prompt state must grow the AI card after text is filled so the function grid does not overlap');
}

if (!/\.asset-active\.long-prompt \.ai-card\.has-asset\s*\{[\s\S]*height:\s*548rpx/.test(source)) {
	errors.push('home reference-video material + long prompt state must reserve enough room for thumbnails and multi-line prompt');
}

if (!/\.asset-active \.func-grid\s*\{[\s\S]*top:\s*calc\(var\(--status-bar-height\) \+ 954rpx\)/.test(source)) {
	errors.push('home material-state function grid must move below the taller AI card');
}

if (!/\.prompt-active \.func-grid\s*\{[\s\S]*top:\s*calc\(var\(--status-bar-height\) \+ 876rpx\)/.test(source)) {
	errors.push('home reference-video filled prompt state must push the function grid below the taller AI card');
}

if (!/\.asset-active\.long-prompt \.func-grid\s*\{[\s\S]*top:\s*calc\(var\(--status-bar-height\) \+ 1032rpx\)/.test(source)) {
	errors.push('home reference-video material + long prompt state must push the function grid below the tallest AI card');
}

if (!/\.asset-active \.commerce-banner\s*\{[\s\S]*top:\s*calc\(var\(--status-bar-height\) \+ 1380rpx\)/.test(source)) {
	errors.push('home material-state banner must move below the taller function grid');
}

if (!/\.compact \.ai-card\.has-asset\s*\{[\s\S]*height:\s*404rpx/.test(source)) {
	errors.push('home compact material-state AI card must keep long prompt visible above the tabbar');
}

if (!/\.asset-chip:nth-child\(n \+ 4\)\s*\{[\s\S]*display:\s*none/.test(source)) {
	errors.push('home asset preview must cap visible thumbnails to three');
}

if (!/\.compact\.asset-active \.compact-toggle\s*\{[\s\S]*top:\s*calc\(var\(--status-bar-height\) \+ 1112rpx\)/.test(source)) {
	errors.push('home compact material state must keep expand/collapse toggle below the taller AI card');
}

if (!/function selectInspirationCard\(card: InspirationCard\)[\s\S]*activeCategory\.value = category\.label[\s\S]*activeHomeTab\.value = card\.homeTab[\s\S]*promptText\.value = card\.prompt[\s\S]*selectedAssetPreviews\.value = \(card\.assetTones \|\| \[\]\)\.map/.test(source)) {
	errors.push('home compact inspiration cards must update category/feed tab/prompt/material state from the reference-video flow');
}

if (!/\.tone-appliance[\s\S]*\.tone-shaver[\s\S]*\.art-appliance[\s\S]*\.art-shaver/.test(source)) {
	errors.push('home first screen should include reference-video CSS illustration details for inspiration cards and selected asset previews');
}

if (/\.preview-card|\.preview-cards|\.home-tabs\.upper/.test(source)) {
	errors.push('home duplicate upper recommendation preview CSS must be removed with the duplicate markup');
}


if (/class="camera-icon" @click="openCameraSearch"|function openCameraSearch\(\)[\s\S]*uni\.chooseImage/.test(source)) {
	errors.push('home camera search must use xcx-camera-trigger take event instead of page-local camera icon and chooser logic');
}

if (!/v-if="!sheetOpen"[\s\S]*class="prompt-input"[\s\S]*<view v-else class="prompt-input prompt-static"/.test(source)) {
	errors.push('home must replace native textarea with static prompt when sheet is open to avoid blank-click/native-component bugs');
}

if (!/v-if="!sheetOpen"[\s\S]*class="search-input"[\s\S]*placeholder="直播封面"[\s\S]*<view v-else class="search-input search-input-static"/.test(source)) {
	errors.push('home feed search must replace native input with static text when any sheet is open to avoid native input click-through');
}

if (errors.length) {
	console.error('Home prototype check failed:');
	for (const err of errors) {
		console.error(`- ${err}`);
	}
	process.exit(1);
}

console.log('Home prototype check passed.');
