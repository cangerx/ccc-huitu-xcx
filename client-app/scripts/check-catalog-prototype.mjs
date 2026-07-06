import fs from 'node:fs';
import path from 'node:path';

const root = process.cwd();
const read = relative => fs.readFileSync(path.join(root, relative), 'utf8');
const tools = read('src/pages/tools/tools.vue');
const templates = read('src/pages/templates/templates.vue');
const cameraTrigger = read('src/components/xcx-camera-trigger/xcx-camera-trigger.vue');
const searchBar = read('src/components/xcx-search-bar/xcx-search-bar.vue');
const bottomSheet = read('src/components/xcx-bottom-sheet/xcx-bottom-sheet.vue');
const emptyState = read('src/components/xcx-empty-state/xcx-empty-state.vue');
const errors = [];

const toolRequired = [
	['page title', '全部工具'],
	['prototype left title header', 'justify-content: flex-start'],
	['search icon', 'class="tool-search"'],
	['css search icon', 'class="search-icon"'],
	['css search icon lens', '.search-icon::after'],
	['search panel', 'class="search-panel"'],
	['css panel search icon', 'class="panel-search-icon"'],
	['css panel search icon lens', '.panel-search-icon::after'],
	['search empty state', 'class="tool-empty"'],
	['search empty reset', '查看全部工具'],
	['search empty css lens', 'class="empty-lens"'],
	['default category vip', "code: 'vip', name: 'VIP'"],
	['default category video', "code: 'video', name: '爆款视频'"],
	['default category ecommerce', "code: 'ecommerce', name: '电商'"],
	['default category social', "code: 'social', name: '社交媒体'"],
	['prototype category order', 'return [...defaultCategories, ...extras]'],
	['fallback no empty category', 'return categoryMatched.length ? categoryMatched : keywordMatched'],
	['two column grid', 'grid-template-columns: 329rpx 329rpx'],
	['tool card', 'class="tool-card"'],
	['fallback tool seed key erase', "key: 'ai_erase'"],
	['fallback tool seed key cutout', "key: 'cutout'"],
	['fallback tool seed key commerce', "key: 'commerce_set'"],
	['fallback commerce form url', "url: '/pages/tool-intro/commerce-set'"],
	['fallback tool seed key detail', "key: 'detail_a_plus'"],
	['fallback detail form url', "url: '/pages/tool-intro/aplus'"],
	['fallback tool seed key outfit', "key: 'outfit'"],
	['generic generate passes tool code', 'toolCode=${encodeURIComponent(code)}'],
	['generic generate passes default prompt', 'prompt=${encodeURIComponent(prompt)}'],
	['stable tool key fallback', 'function stableToolKey(label: string)'],
	['css tool icon classes', 'tool-icon-${tool.art}'],
	['css product tool icon', '.tool-icon-product::before'],
	['css video tool icon', '.tool-icon-video::before'],
	['css collage tool icon', '.tool-icon-collage::before'],
	['css text edit tool icon', '.tool-icon-textedit::before'],
	['tool preview', 'class="tool-preview"'],
	['tool photo-like pseudo elements', '.tool-preview::before'],
	['product preview bottle cap detail', '.preview-product .shape-a::before'],
	['product preview flower/detail blob', '.preview-product .shape-c'],
	['cutout preview checkerboard detail', '.preview-cutout .shape-c'],
	['cutout preview portrait detail', '.preview-cutout .shape-b::before'],
	['quality preview divider detail', '.preview-quality::after'],
	['quality preview bottle detail', '.preview-quality .shape-a::before'],
	['canvas preview note detail', '.preview-canvas .shape-d::before'],
	['portrait preview avatar detail', '.preview-portrait .shape-a::before'],
	['commerce preview layout detail', '.preview-commerce .shape-b::after'],
	['video preview people detail', '.preview-video .shape-a::before'],
	['detail preview long page detail', '.preview-detail .shape-a::after'],
	['replicate preview image details', '.preview-replicate .shape-a::before'],
	['replicate preview arrow detail', '.preview-replicate::before'],
	['text edit preview mark detail', '.preview-textedit .shape-a::before'],
	['collage preview photo detail', '.preview-collage .shape-a::before'],
	['ppt preview slide detail', '.preview-ppt .shape-a::before'],
	['article preview document detail', '.preview-article .shape-a::before'],
	['expand preview corner detail', '.preview-expand .shape-a::before'],
	['resize preview transform detail', '.preview-resize .shape-a::after'],
	['dedupe preview remove detail', '.preview-dedupe .shape-b::after'],
	['generic preview product detail', '.preview-generic .shape-a::before'],
	['replicate preview art', "art: 'replicate'"],
	['text edit preview art', "art: 'textedit'"],
	['collage preview art', "art: 'collage'"],
	['ppt preview art', "art: 'ppt'"],
	['watermark preview art', "art: 'watermark'"],
	['qrcode preview art', "art: 'qrcode'"],
	['model preview art', "art: 'model'"],
	['recolor preview art', "art: 'recolor'"],
	['replicate preview css', '.preview-replicate'],
	['qrcode preview css', '.preview-qrcode'],
	['watermark preview css', '.preview-watermark'],
	['watermark diagonal brand lines', '.preview-watermark::after'],
	['watermark play overlay', '.preview-watermark .shape-c::after'],
	['repaint before after arrow', '.preview-repaint::before'],
	['repaint dashed source cutout', '.preview-repaint .shape-a::after'],
	['logo blue pet mark css', '.preview-logo .shape-a::before'],
	['logo red green brand marks', '.preview-logo .shape-b::before'],
	['model card backdrop detail', '.preview-model .shape-c'],
	['model outfit detail', '.preview-model .shape-b::after'],
	['recolor swap arrow detail', '.preview-recolor .shape-d'],
	['mosaic pixel side panels', '.preview-mosaic .shape-c'],
	['mosaic play overlay detail', '.preview-mosaic .shape-b::after'],
	['marker poster curve detail', '.preview-marker::before'],
	['marker speaker line detail', '.preview-marker .shape-b::before'],
	['magnifier bag handle detail', '.preview-magnifier .shape-a::before'],
	['magnifier glass handle detail', '.preview-magnifier .shape-b::after'],
	['qrcode left input and arrow', '.preview-qrcode .shape-c::after'],
	['quality navigation', "url: '/pages/quality/quality'"],
	['canvas navigation', "uni.navigateTo({ url: '/pages/canvas/canvas' })"],
	['replicate navigation', "url: '/pages/tool-intro/replicate'"],
	['outfit navigation', "url: '/pages/tool-intro/outfit'"],
	['ai generate navigation', "url: '/pages/tool-intro/aigenerate'"],
	['generic generate navigation', '/pages/generate/generate?type='],
	['active tabbar', '<xcx-tabbar active="tools" />']
];

const templateRequired = [
	['search row', 'class="search-row xcx-search-bar"'],
	['search placeholder', 'placeholder="直播封面"'],
	['css search icon', 'class="search-icon"'],
	['css search icon lens', '.search-icon::after'],
	['camera trigger component', 'xcx-camera-trigger'],
	['camera chooser', 'openCameraSearch'],
	['camera trigger take event', '@take="openCameraSearch"'],
	['camera trigger fallback', 'fallback-name="template-camera.jpg"'],
	['shared camera choose api', 'chooseImages({ count: props.count, fallbackName: props.fallbackName }'],
	['camera passes asset path', 'assetPath=${encodeURIComponent(file.path)}'],
	['camera passes asset name', 'assetName=${encodeURIComponent(file.name'],
	['camera opens ai generate tool', 'toolCode=ai_generate'],
	['camera passes prompt', 'prompt=${encodeURIComponent(prompt)}'],
	['default category vip', "code: 'vip', name: 'VIP'"],
	['default category hot', "code: 'hot', name: '爆款视频'"],
	['default category ecommerce', "code: 'ecommerce', name: '电商'"],
	['default category social', "code: 'social', name: '社交媒体'"],
	['prototype category order', 'return [...defaultCategories, ...extras]'],
	['fallback no empty category', 'return categoryMatched.length ? categoryMatched : sorted'],
	['tabs', 'class="tabs"'],
	['filters', 'const filters = [\'行业\', \'用途\', \'版式\', \'更多\']'],
	['filter state', 'activeFilter'],
	['filter touched state', 'filterTouched'],
	['filter click handler', 'selectFilter'],
	['filter sheet state', 'showFilterSheet'],
	['filter sheet key type', "type TemplateFilterKey = '行业' | '用途' | '版式' | '更多' | '综合排序'"],
	['filter sheet tabs', 'filterSheetTabs'],
	['filter sheet options', 'templateFilterOptions'],
	['filter sheet open handler', 'openFilterSheet'],
	['filter sheet close handler', 'closeFilterSheet'],
	['filter sheet option handler', 'chooseFilterOption'],
	['filter sheet reset handler', 'resetTemplateFilters'],
	['filter sheet markup', 'panel-class="filter-sheet"'],
	['sort click handler', 'toggleSort'],
	['filter apply helper', 'function applyFilter'],
	['filter uses activeFilter', 'tags?.includes(activeFilter.value)'],
	['filter uses option tags', 'optionTags?.includes(optionLabel)'],
	['display applies filter', 'const filterMatched = applyFilter(keywordMatched)'],
	['display applies sort', 'sortSelected.value ? [...filterMatched].reverse() : filterMatched'],
	['scroll locks while sheet open', ':scroll-y="!sheetOpen"'],
	['static search while sheet open', 'class="search-input search-input-static"'],
	['waterfall columns computed', 'const templateColumns = computed'],
	['active filter style', '.filter.active .filter-text'],
	['css filter arrow', 'class="filter-arrow"'],
	['css filter arrow border', 'border-right: 3rpx solid #9a9ca3'],
	['sort label', '综合排序'],
	['waterfall grid', 'class="waterfall"'],
	['waterfall column', 'class="waterfall-column"'],
	['template empty state', 'class="template-empty"'],
	['template empty reset', '查看全部模板'],
	['template empty css search', 'class="empty-search"'],
	['template card', 'class="tpl-card"'],
	['template fourth art layer', 'class="art d"'],
	['template note poster css', '.note .card-title'],
	['template note sticker detail', '.note::before'],
	['template note paper detail', '.note .art.c'],
	['template poem waterline detail', '.poem::before'],
	['template portrait poster css', '.portrait .art.a'],
	['template portrait flower detail', '.portrait::after'],
	['template course poster css', '.course .card-title'],
	['template course bus detail', '.course .art.a::before'],
	['template summer poster css', '.summer .art.b'],
	['template summer sun detail', '.summer::after'],
	['template graduation poster css', '.photo .art.a'],
	['template exam poster css', '.exam .art.a'],
	['template sport poster css', '.sport .art.a'],
	['fallback templates', 'fallbackTemplates'],
	['template fallback navigation', '/pages/generate/generate?type='],
	['template fallback prompt builder', 'function templatePrompt(card: TemplateCard, images: ChosenImage[] = [])'],
	['template title cleanup', 'function templateTitle(card: TemplateCard)'],
	['template task type helper', 'function templateTaskType(card: TemplateCard)'],
	['template generate helper', 'function goTemplateGenerate(card: TemplateCard, taskId = 0, images: ChosenImage[] = [])'],
	['template generate passes prompt', 'prompt=${encodeURIComponent(prompt)}'],
	['template fallback uses prompt navigation', 'goTemplateGenerate(card)'],
	['template detail opener', 'function openTemplateDetail(card: TemplateCard)'],
	['template detail cache', "uni.setStorageSync('templateDetail:selected', card)"],
	['template detail navigation', '/pages/template/detail?key=${key}'],
	['template api failure fallback', 'catch (e)'],
	['template api navigation', '&taskId=${taskId}'],
	['active tabbar hidden while sheet open', '<xcx-tabbar v-if="!sheetOpen" active="templates" />']
];

for (const [label, snippet] of toolRequired) {
	if (!tools.includes(snippet)) {
		errors.push(`tools missing ${label}: ${snippet}`);
	}
}

for (const [label, snippet] of templateRequired) {
	const haystack = label === 'shared camera choose api'
		? cameraTrigger
		: ['search row', 'css search icon', 'css search icon lens', 'static search while sheet open'].includes(label)
			? searchBar
			: ['camera trigger component', 'camera trigger take event'].includes(label)
				? `${templates}
${searchBar}`
				: label === 'filter sheet markup'
					? `${templates}
${bottomSheet}`
					: label === 'template empty css search'
						? emptyState
						: templates;
	if (!haystack.includes(snippet)) {
		errors.push(`templates missing ${label}: ${snippet}`);
	}
}

for (const [name, source] of [['tools', tools], ['templates', templates]]) {
	for (const forbidden of ['class="status-bar"', 'class="fake-status"', 'class="battery"', 'class="signal"', '9:41', 'filter:', 'blur(']) {
		if (source.includes(forbidden)) {
			errors.push(`${name} must not use fake/high-risk UI: ${forbidden}`);
		}
	}
}

for (const forbidden of ['⌕', '⌫', '◌', '▧', '▣', '▤', '◎', '♙', '⌁', '▦', '▾', '□', '◉', '✎', '⊞']) {
	if (tools.includes(forbidden)) {
		errors.push(`tools must use semantic/CSS icons instead of fragile font glyphs: ${forbidden}`);
	}
	if (templates.includes(forbidden)) {
		errors.push(`templates must draw search/filter icons with CSS instead of font glyphs: ${forbidden}`);
	}
}

if (!/const fallbackTools:[\s\S]*AI消除[\s\S]*智能抠图[\s\S]*画质修复[\s\S]*空白画布/.test(tools)) {
	errors.push('tools fallback list must keep prototype leading tools');
}

if (!/key: 'replicate', label: '爆款图复制'/.test(tools)) {
	errors.push('tools replicate card label must match 工具 prototype copy: 爆款图复制');
}

if (!/fallbackTools\.forEach\(\(item\) => map\.set\(item\.key \|\| item\.label, item\)\)[\s\S]*const mapKey = item\.key \|\| item\.label[\s\S]*label: fallback\?\.label \|\| item\.label/.test(tools)) {
	errors.push('tools remote merge must preserve prototype fallback labels/styles by stable key');
}

if (/class="tool-tabs"|class="tool-tab"|const toolTabs|function selectToolCategory/.test(tools)) {
	errors.push('tools prototype page must not render a category tab row; 工具.jpg goes from title/search directly into the two-column card grid');
}

if (!/\.tool-grid\s*\{[\s\S]*top:\s*calc\(var\(--status-bar-height\) \+ 96rpx\)/.test(tools)) {
	errors.push('tools first card row must start directly below the prototype title/search header');
}

if (!/\.tools-canvas\s*\{[\s\S]*min-height:\s*4740rpx/.test(tools)) {
	errors.push('tools long canvas height must fit the full prototype long list plus custom tabbar safe area');
}

if (!/\.tool-grid\s*\{[\s\S]*grid-template-columns:\s*329rpx 329rpx[\s\S]*row-gap:\s*28rpx/.test(tools)) {
	errors.push('tools grid must keep prototype two-column width and 14px row gap');
}

if (!/\.tool-card\s*\{[\s\S]*width:\s*329rpx[\s\S]*height:\s*266rpx[\s\S]*border-radius:\s*18rpx/.test(tools)) {
	errors.push('tools cards must match the taller 164x133px prototype card geometry');
}

if (!/\.tool-preview\s*\{[\s\S]*left:\s*27rpx[\s\S]*top:\s*80rpx[\s\S]*width:\s*275rpx[\s\S]*height:\s*146rpx/.test(tools)) {
	errors.push('tools preview image region must match the large photo-like crop in 工具 prototype');
}

if (!/v-if="searchOpen && !displayTools\.length"[\s\S]*class="tool-empty"[\s\S]*没有找到相关工具[\s\S]*@click="closeSearch"/.test(tools)) {
	errors.push('tools search must show a non-blank empty state and provide a reset action');
}

if (!/\.tool-empty\s*\{[\s\S]*position:\s*absolute[\s\S]*top:\s*calc\(var\(--status-bar-height\) \+ 260rpx\)[\s\S]*border-radius:\s*28rpx/.test(tools)) {
	errors.push('tools empty state must be positioned below the search panel without breaking the prototype default grid');
}

if (!/const fallbackTemplates:[\s\S]*不懂就问[\s\S]*浪漫絮语[\s\S]*宝宝发烧/.test(templates)) {
	errors.push('templates fallback list must keep prototype leading cards');
}

if (!/const fallbackTemplates:[\s\S]*tags: \['行业', '用途', '版式'\][\s\S]*tags: \['版式'\][\s\S]*tags: \['行业', '用途'\]/.test(templates)) {
	errors.push('templates fallback cards must include tags so prototype filters have real effects');
}

if (!/const displayTemplates = computed\(\(\) =>[\s\S]*const keywordMatched = templates\.value\.filter\(matchKeyword\)[\s\S]*const filterMatched = applyFilter\(keywordMatched\)[\s\S]*const sorted = sortSelected\.value \? \[\.\.\.filterMatched\]\.reverse\(\) : filterMatched[\s\S]*categoryMatched\.length \? categoryMatched : sorted/.test(templates)) {
	errors.push('templates display list must apply keyword, filter, sort and category in order with non-empty fallback');
}

if (!/const templateColumns = computed\(\(\) => \{[\s\S]*const columns: TemplateCard\[\]\[\] = \[\[\], \[\], \[\]\][\s\S]*displayTemplates\.value\.forEach\(\(item, index\) => \{[\s\S]*columns\[index % columns\.length\]\.push\(item\)[\s\S]*return columns/.test(templates)) {
	errors.push('templates waterfall must split cards into three independent columns instead of row-aligned CSS grid');
}

if (!/v-for="\(\s*column,\s*columnIndex\s*\) in templateColumns"[\s\S]*class="waterfall-column"[\s\S]*v-for="card in column"/.test(templates)) {
	errors.push('templates markup must render each waterfall column separately so card heights can stagger like the prototype');
}

if (!/\.waterfall\s*\{[\s\S]*display:\s*flex[\s\S]*align-items:\s*flex-start[\s\S]*gap:\s*14rpx[\s\S]*\.waterfall-column\s*\{[\s\S]*flex-direction:\s*column[\s\S]*gap:\s*14rpx/.test(templates)) {
	errors.push('templates waterfall CSS must use flex columns with per-column vertical gaps');
}

if (!/\.templates\s*\{[\s\S]*padding:\s*calc\(20rpx \+ var\(--status-bar-height\)\) 22rpx 0/.test(templates)) {
	errors.push('templates page top and side padding must match the compact 魔板 prototype spacing');
}

if (!/\.search-box\s*\{[\s\S]*height:\s*62rpx[\s\S]*border-radius:\s*16rpx[\s\S]*background:\s*#f8f9fc/.test(`${templates}\n${searchBar}`)) {
	errors.push('templates search box must be the compact light-gray rounded rectangle from 魔板 prototype');
}

if (!/\.tabs\s*\{[\s\S]*margin-top:\s*34rpx[\s\S]*\.filters\s*\{[\s\S]*margin-top:\s*20rpx[\s\S]*height:\s*44rpx/.test(templates)) {
	errors.push('templates category/filter rows must keep the tighter vertical rhythm from 魔板 prototype');
}

if (!/\.tpl-card\s*\{[\s\S]*min-height:\s*308rpx[\s\S]*\.tpl-card:nth-child\(3n \+ 2\)\s*\{[\s\S]*min-height:\s*436rpx[\s\S]*\.tpl-card:nth-child\(3n\)\s*\{[\s\S]*min-height:\s*362rpx/.test(templates)) {
	errors.push('templates first-screen cards must keep prototype-like staggered heights for 3x3 layout');
}

if (/\.waterfall\s*\{[\s\S]*display:\s*grid[\s\S]*grid-template-columns:\s*repeat\(3,\s*1fr\)/.test(templates)) {
	errors.push('templates waterfall must not use row-aligned grid layout');
}

if (!/function resetTemplateSearch\(\)[\s\S]*keyword\.value = ''[\s\S]*activeCategory\.value = ''[\s\S]*activeFilter\.value = filters\[0\][\s\S]*filterTouched\.value = false[\s\S]*sortSelected\.value = false[\s\S]*loadTemplates\(\)/.test(templates)) {
	errors.push('templates empty state reset must clear keyword/category/filter/sort and reload templates');
}

if (!/v-if="!loading && !displayTemplates\.length"[\s\S]*class="template-empty"[\s\S]*没有找到相关模板[\s\S]*@action="resetTemplateSearch"/.test(templates)) {
	errors.push('templates search/filter must show a non-blank empty state and provide a reset action');
}

if (!/function applyFilter\(records: TemplateCard\[\]\)[\s\S]*if \(!activeFilter\.value \|\| !filterTouched\.value\) return records[\s\S]*const matched = records\.filter\(item => item\.tags\?\.includes\(activeFilter\.value\)\)[\s\S]*const optionLabel = selectedFilterOptions\.value\[activeFilter\.value\][\s\S]*if \(optionLabel\.startsWith\('全部'\)\) return records[\s\S]*optionTags\?\.includes\(optionLabel\)[\s\S]*return optionMatched\.length \? optionMatched : matched\.length \? matched : records/.test(templates)) {
	errors.push('templates applyFilter must avoid default hidden filtering, restore all records for 全部 options, use option tags and fallback to broader/original records when no match');
}

if (!/function chooseFilterOption\(option: TemplateFilterOption\)[\s\S]*filterTouched\.value = !option\.all[\s\S]*showFilterSheet\.value = false/.test(templates)) {
	errors.push('templates filter option selection must mark touched=false for 全部 options so the full template flow is restored');
}

if (!/function resetTemplateFilters\(\)[\s\S]*activeFilter\.value = filters\[0\][\s\S]*filterTouched\.value = false[\s\S]*sortSelected\.value = false/.test(templates)) {
	errors.push('templates filter sheet reset must clear touched state and sort state');
}

if (!/<xcx-bottom-sheet[\s\S]*:show="showFilterSheet"[\s\S]*@close="closeFilterSheet"[\s\S]*v-for="tab in filterSheetTabs"[\s\S]*activeFilterSheet = tab[\s\S]*v-for="option in activeFilterOptions"[\s\S]*chooseFilterOption\(option\)/.test(templates) || !/class="xcx-sheet-mask sheet-mask"[\s\S]*@touchmove\.stop\.prevent[\s\S]*@tap="requestClose\('mask'\)"[\s\S]*@touchend\.stop\.prevent="requestClose\('mask'\)"[\s\S]*class="xcx-bottom-sheet bottom-sheet"[\s\S]*@touchmove\.stop[\s\S]*@tap\.stop[\s\S]*@touchend\.stop/.test(bottomSheet)) {
	errors.push('templates filter/sort sheet must isolate touches with tap-safe close and provide real selectable filter/sort options');
}

if (!/const sheetOpen = computed\(\(\) => showFilterSheet\.value\)/.test(templates)) {
	errors.push('templates filter sheet must share a sheetOpen lock used by scroll, native input replacement and tabbar hiding');
}

if (!/function templatePrompt\(card: TemplateCard, images: ChosenImage\[\] = \[\]\)[\s\S]*keyword\.value\.trim\(\) \|\| templateTitle\(card\)[\s\S]*card\.tags\?\.length[\s\S]*card\.promptTemplate\?\.includes\('\{\{prompt\}\}'\)[\s\S]*使用「\$\{templateTitle\(card\)\}」模板生成内容[\s\S]*需求：\$\{demand\}/.test(templates)) {
	errors.push('templates fallback generation must build a concrete prompt from title, keyword, promptTemplate and tags');
}

if (!/function goTemplateGenerate\(card: TemplateCard, taskId = 0, images: ChosenImage\[\] = \[\]\)[\s\S]*const type = templateTaskType\(card\)[\s\S]*const prompt = templatePrompt\(card, images\)[\s\S]*taskId > 0 \? `&taskId=\$\{taskId\}` : ''[\s\S]*buildAssetQuery\(images\)[\s\S]*prompt=\$\{encodeURIComponent\(prompt\)\}/.test(templates)) {
	errors.push('templates generate navigation must preserve taskId when available and always pass prompt and selected assets');
}

if (!/function chooseTemplateAssets\(card: TemplateCard\)[\s\S]*const requirement = parseTemplateMaterialSchema\(card\)[\s\S]*const count = requirement\.max > 0 \? Math\.min\(requirement\.max, 9\) : 3[\s\S]*uni\.chooseImage\(\{[\s\S]*count,[\s\S]*await submitTemplateWithAssets\(card, images\)/.test(templates)) {
	errors.push('templates image-like templates must choose schema-sized reference images before generation');
}

if (!/async function submitTemplateWithAssets\(card: TemplateCard, images: ChosenImage\[\]\)[\s\S]*uploadTemplateAssets\(card, images\)[\s\S]*apiUseTemplate\(card\.key, \{ prompt: defaultPrompt, assetIds \}\)[\s\S]*goTemplateGenerate\(card, taskId, images\)[\s\S]*catch \(e\)[\s\S]*goTemplateGenerate\(card, 0, images\)/.test(templates)) {
	errors.push('templates material flow must upload selected images, use template API with assetIds and fall back to generate page');
}


if (/class="camera-icon"|function openCameraSearch\(\)[\s\S]*uni\.chooseImage/.test(templates)) {
	errors.push('templates camera search must use xcx-camera-trigger take event instead of page-local camera icon and chooser logic');
}

if (!/async function useTemplate\(card: TemplateCard\)[\s\S]*if \(!card\.key\)[\s\S]*goTemplateGenerate\(card\)[\s\S]*apiUseTemplate\(card\.key[\s\S]*goTemplateGenerate\(card, taskId\)[\s\S]*catch \(e\)[\s\S]*goTemplateGenerate\(card\)/.test(templates)) {
	errors.push('templates click flow must use API when possible and fall back to prompt-based generation on missing key or API failure');
}

if (!/function openTemplateDetail\(card: TemplateCard\)[\s\S]*uni\.setStorageSync\('templateDetail:selected', card\)[\s\S]*const key = encodeURIComponent\(card\.key \|\| templateTitle\(card\)\)[\s\S]*\/pages\/template\/detail\?key=\$\{key\}/.test(templates)) {
	errors.push('templates grid click must open the prototype-like template detail page with cached card context');
}

if (!/class="tpl-card"[\s\S]{0,220}@click="openTemplateDetail\(card\)"/.test(templates)) {
	errors.push('templates waterfall cards must navigate to detail before starting design');
}


if (!/const assetFirstToolCodes = new Set\(\[[\s\S]*'ai_erase'[\s\S]*'cutout'[\s\S]*'image_edit'[\s\S]*'ai_collage'[\s\S]*'watermark'/.test(tools)) {
	errors.push('tools asset-first editing tools must be identified before navigation');
}

if (!/function chooseToolReferences\(tool: ToolItem\)[\s\S]*uni\.chooseImage\(\{[\s\S]*count: toolPickCount\(tool\)[\s\S]*goToolGenerate\(tool, images\)/.test(tools)) {
	errors.push('tools image-editing cards must choose reference images and pass them to generation');
}

if (!/function buildAssetQuery\(images: ChosenImage\[\]\)[\s\S]*assetPaths=[\s\S]*assetNames=[\s\S]*assetMimes=[\s\S]*assetSizes=/.test(tools)) {
	errors.push('tools generation must pass selected reference image params');
}

if (!/function goToolGenerate\(tool: ToolItem, images: ChosenImage\[\] = \[\]\)[\s\S]*buildAssetQuery\(images\)[\s\S]*prompt=\$\{encodeURIComponent\(prompt\)\}/.test(tools)) {
	errors.push('tools generation helper must include asset query and prompt');
}

if (!/type TemplateCard = Partial<AppTemplate> & \{[\s\S]*requiresImage\?: boolean/.test(templates)) {
	errors.push('templates must mark image-reference template cards');
}

if (!/const fallbackTemplates:[\s\S]*promptTemplate:[\s\S]*requiresImage: true/.test(templates)) {
	errors.push('templates fallback data must include promptTemplate and requiresImage metadata');
}

if (!/function parseTemplateMaterialSchema\(card: TemplateCard\): MaterialRequirement[\s\S]*card\.requiresImage[\s\S]*templateTaskType\(card\) === 'image_gen'[\s\S]*JSON\.parse\(text\)/.test(templates)) {
	errors.push('templates must parse material schema while keeping image-like fallback metadata');
}

if (!/function templateNeedsImage\(card: TemplateCard\)[\s\S]*parseTemplateMaterialSchema\(card\)[\s\S]*requirement\.required \|\| requirement\.min > 0/.test(templates)) {
	errors.push('templates must route schema-required material templates through reference image selection');
}

if (errors.length) {
	console.error('Catalog prototype check failed:');
	for (const err of errors) {
		console.error(`- ${err}`);
	}
	process.exit(1);
}

console.log('Catalog prototype check passed.');
