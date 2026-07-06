import fs from 'node:fs';
import path from 'node:path';

const root = process.cwd();
const read = relative => fs.readFileSync(path.join(root, relative), 'utf8');
const files = {
	outfit: read('src/pages/tool-intro/outfit.vue'),
	replicate: read('src/pages/tool-intro/replicate.vue'),
	aplus: read('src/pages/tool-intro/aplus.vue'),
	aplusIntro: read('src/pages/tool-intro/aplus-intro.vue'),
	commerceSet: read('src/pages/tool-intro/commerce-set.vue'),
	commerceForm: read('src/components/commerce-suite-form/commerce-suite-form.vue'),
	aigenerate: read('src/pages/tool-intro/aigenerate.vue'),
	viral: read('src/pages/tool-intro/viral.vue'),
	canvas: read('src/pages/canvas/canvas.vue'),
	vipPromo: read('src/components/xcx-vip-promo/xcx-vip-promo.vue')
};
const errors = [];

const checks = {
	outfit: [
		['nav title', '<xcx-nav title="服饰穿戴" show-back />'],
		['hero card', 'class="photo-card"'],
		['model figure', 'class="model"'],
		['clothing items', 'class="items"'],
		['title', 'AI服饰穿戴'],
		['description', '上传服装，选定模特'],
		['cta', '立即体验'],
		['upload sheet state', 'showUploadSheet'],
		['upload sheet markup', 'class="intro-upload-sheet"'],
		['upload sheet touch lock', '@touchmove.stop.prevent @tap="closeUploadSheet"'],
		['generate navigation', 'type=image_gen'],
		['generate tool code', 'toolCode=outfit'],
		['generate default prompt', '上传服装和模特素材']
	],
	replicate: [
		['nav title', '<xcx-nav title="爆款图复刻" show-back />'],
		['source stack', 'class="source-stack"'],
		['reference label', '参考图'],
		['product label', '产品图'],
		['arrow', 'class="arrow"'],
		['result stack', 'class="result-stack"'],
		['title', '爆款图复刻'],
		['description', '想参考的爆款 + 你的产品图 = 你的爆款图'],
		['cta', '立即体验'],
		['upload sheet state', 'showUploadSheet'],
		['upload sheet markup', 'class="intro-upload-sheet"'],
		['upload sheet touch lock', '@touchmove.stop.prevent @tap="closeUploadSheet"'],
		['generate navigation', 'type=image_gen'],
		['generate tool code', 'toolCode=replicate'],
		['generate default prompt', '上传参考爆款图和产品图']
	],
	aplus: [
		['A+ form wrapper', 'mode="aplus"'],
		['shared commerce form import', 'commerce-suite-form']
	],
	aplusIntro: [
		['nav title', '<xcx-nav title="A+详情" show-back />'],
		['hero card', 'class="hero-card"'],
		['left source cards', 'class="column left"'],
		['product label', '上传产品图'],
		['arrow flow', 'class="arrow-flow"'],
		['detail poster', 'class="detail-poster"'],
		['prototype poster headline', 'SILENCE THE WORLD'],
		['prototype blue top background', 'background: linear-gradient(180deg, #d8f7ff 0%, #f6fdff 28%, #fff 58%)'],
		['title', 'A+详情'],
		['description', 'AI 即刻生成 符合多电商平台规范 的专业详情页'],
		['cta', '立即体验'],
		['text generation navigation', 'type=text_gen'],
		['generate tool code', 'toolCode=detail_a_plus'],
		['generate default prompt', '生成电商 A+ 详情页结构']
	],
	commerceSet: [
		['commerce form wrapper', 'mode="commerce"'],
		['shared commerce form import', 'commerce-suite-form']
	],
	commerceForm: [
		['mode prop', "type FormMode = 'commerce' | 'aplus'"],
		['commerce title', "'商品套图'"],
		['aplus title', "'A+详情套图'"],
		['nav title binding', ':title="pageTitle"'],
		['history clock', 'class="history-clock"'],
		['upload section', '上传商品图'],
		['upload help tap notice', "showCenterNotice('最多上传3张商品图，支持相册或拍照')"],
		['upload hint computed', 'const uploadHintText = computed'],
		['upload hint text', 'class="upload-hint"'],
		['asset picker component', 'xcx-asset-picker'],
		['asset picker count', ':max-count="3"'],
		['asset picker fallback', ':fallback-name="`${props.mode}-material.jpg`"'],
		['settings card', '生成设置'],
		['target platform', '目标平台'],
		['target market', '目标市场'],
		['output language', '输出语言'],
		['output ratio', '输出比例'],
		['setting active row state', ':class="{ active: activeSettingKey === row.key }"'],
		['setting visual dot', 'class="setting-dot"'],
		['stable setting row right layout', 'min-width: 0'],
		['setting value ellipsis guard', 'max-width: 310rpx'],
		['setting value nowrap guard', 'white-space: nowrap'],
		['setting sheet state', 'activeSettingKey'],
		['setting sheet opener', 'openSettingSheet'],
		['setting sheet chooser', 'selectSettingOption'],
		['demand section', '商品卖点&要求'],
		['AI write button', 'AI 帮写'],
		['AI write loading text', 'AI 帮写中'],
		['AI write handler', 'async function aiHelpWrite()'],
		['AI write prompt builder', 'function buildAIHelpPrompt()'],
		['AI write extra builder', 'function buildAIHelpExtra()'],
		['AI write task submit', "apiSubmitTask(\n\t\t\t'text_gen'"],
		['AI write task poll', 'pollTask(taskId'],
		['textarea replacement while sheet', 'v-if="!selectorOpen"'],
		['static demand while sheet', 'class="demand-input demand-static"'],
		['demand character counter', 'class="demand-foot"'],
		['commerce structure title', '套图结构配置'],
		['smart match', '智能匹配'],
		['smart structure computed', 'const smartStructureItems = computed'],
		['active commerce structure computed', 'const activeCommerceStructure = computed'],
		['smart plan builder', 'function buildSmartStructureItems()'],
		['smart plan UI', 'class="smart-plan"'],
		['smart option active style', '.structure-option.active'],
		['custom config', '自定义配置'],
		['white image', '白底图'],
		['scene image', '场景图'],
		['selling point image', '卖点图'],
		['AI smart badge', 'AI智能匹配'],
		['counter decrease', 'decreaseStructureCount'],
		['counter increase', 'increaseStructureCount'],
		['dynamic commerce CTA', '`一键生成套图与商品上架文案（${commerceTotal.value}张）`'],
		['aplus module title', '包含模块'],
		['aplus module limit', '最多可选10个模块'],
		['aplus module selected style', '.module-item.active'],
		['module selection handler', 'function toggleModule'],
		['center notice close handler', 'function closeCenterNotice()'],
		['center notice timer clear', 'function clearNoticeTimer()'],
		['center notice close tap', '@tap.stop="closeCenterNotice"'],
		['disabled aplus CTA', "'请先上传产品图'"],
		['submit handler', 'function submitSuite()'],
		['commerce tool code', "toolCode = isCommerce.value ? 'commerce_set' : 'detail_a_plus'"],
		['commerce type', "type = isCommerce.value ? 'image_gen' : 'text_gen'"],
		['commerce prompt builder', 'function buildCommercePrompt()'],
		['aplus prompt builder', 'function buildAplusPrompt()'],
		['asset id reuse', 'if (image.assetId && image.assetId > 0)'],
		['asset id writeback', 'image.assetId = asset.id'],
		['asset query helper', 'function buildAssetQuery(images: ChosenImage[])'],
		['asset paths', 'assetPaths=${assetPaths}'],
		['asset names', 'assetNames=${assetNames}'],
		['asset mimes', 'assetMimes=${assetMimes}'],
		['asset sizes', 'assetSizes=${assetSizes}'],
		['selector mask stable tap close', 'class="selector-mask" @touchmove.stop.prevent @tap="closeSettingSheet"'],
		['selector panel isolation', 'class="selector-sheet" @touchmove.stop @tap.stop'],
		['selector close tap stop', 'class="sheet-close" @tap.stop="closeSettingSheet"']
	],
	aigenerate: [
		['page title', 'AI帮你生图'],
		['main tab state', 'activeMainTab'],
		['main tabs data', 'const mainTabs'],
		['main tab handler', 'selectMainTab'],
		['prototype default image mode', "const activeMode = ref<'text' | 'image'>('image')"],
		['tap-safe top close', 'class="top-close" @tap.stop="goBack"'],
		['mode text to image', '文生图'],
		['mode image to image', '图生图'],
		['mode handler', 'selectMode'],
		['mode CTA handler', 'startByMode'],
		['hero demo click', 'class="generate-demo" @tap="startByMode"'],
		['reference card', '参考图'],
		['result tag', 'AI生图'],
		['inspiration tab', '灵感案例'],
		['scene tabs', 'const sceneTabs'],
		['case grid', 'class="case-grid"'],
		['hero soft radial highlights', 'radial-gradient(circle at 24% 43%'],
		['reference card scan corner', '.ref-card::after'],
		['reference photo detail', '.ref-photo::before'],
		['result photo corner', 'class="photo-corner"'],
		['result berry bowl', 'class="berry-bowl"'],
		['cup leaf', 'class="cup-leaf"'],
		['case ceiling detail', 'class="ceiling"'],
		['case decor detail', 'class="decor"'],
		['living bookshelf detail', '.living .room-art::before'],
		['bedroom bed detail', '.bedroom .room-art::before'],
		['generate navigation', 'type=image_gen'],
		['generate tool code', 'toolCode=ai_generate']
	],
	viral: [
		['nav title', '<xcx-nav title="生成爆款" show-back />'],
		['prototype top green band', 'class="hero-band"'],
		['prototype 2x2 video grid', 'class="video-grid-card"'],
		['product tile', '01 产品展示'],
		['ugc tile', '02 UGC种草'],
		['scene tile', '03 营销短剧'],
		['talk tile', '04 产品口播'],
		['bottle detail', 'class="bottle"'],
		['creator detail', 'class="creator male"'],
		['play button', 'class="play"'],
		['title', '生成爆款'],
		['description', '快速生成适合投放的爆款视频'],
		['cta', '立即体验'],
		['prototype page dots', 'class="page-dots"'],
		['video generation navigation', 'type=video_gen'],
		['generate tool code', 'toolCode=viral_video'],
		['generate default prompt', '生成真人感带货视频脚本']
	],
	canvas: [
		['top close', 'class="close-hit"'],
		['title', '创建空白画布'],
		['add image button', 'class="album-hit"'],
		['tabs', "const tabs = ['空白画布', '图片编辑', '拼图', '作图记录']"],
		['active tab state', 'activeTab'],
		['tab click handler', 'selectTab'],
		['canvas preview', 'class="canvas-preview"'],
		['dynamic canvas preview size', 'previewStyle'],
		['computed canvas size text', 'canvasSizeText'],
		['chosen image resolver', 'function resolveChosenImages'],
		['reference generate helper', 'function goReferenceGenerate'],
		['reference generate asset paths', 'assetPaths=${assetPaths}'],
		['reference generate asset names', 'assetNames=${assetNames}'],
		['reference generate default image edit tool', "toolCode = 'image_edit'"],
		['reference generate dynamic tool code', 'toolCode=${toolCode}'],
		['reference generate asset mimes', 'assetMimes=${assetMimes}'],
		['reference generate asset sizes', 'assetSizes=${assetSizes}'],
		['reference generate prompt', 'prompt=${encodeURIComponent(prompt)}'],
		['default size width', 'width: 1242'],
		['default size height', 'height: 1656'],
		['custom size title', '自定义尺寸'],
		['custom size range', '宽高范围：100-5000 px'],
		['custom size state', 'customSelected'],
		['custom width input', 'v-model="customWidth"'],
		['custom height input', 'v-model="customHeight"'],
		['custom select handler', 'selectCustom'],
		['unit css arrow', 'class="unit-arrow"'],
		['recommended sizes', '推荐尺寸类型'],
		['recommended size handler', 'selectSize'],
		['record navigation', "uni.navigateTo({ url: '/pages/space/space' })"],
		['VIP promo', '<xcx-vip-promo'],
		['VIP navigation', "uni.navigateTo({ url: '/pages/vip/vip' })"],
		['back fallback', "uni.reLaunch({ url: '/pages/home/home' })"],
		['create sheet state', 'showCreateSheet'],
		['canvas sheet lock computed', 'canvasSheetOpen'],
		['canvas page sheet class', "'sheet-open': canvasSheetOpen"],
		['create prompt computed', 'createPrompt'],
		['custom size validation', 'validateCustomSize'],
		['open create sheet', 'openCreateSheet'],
		['confirm create blank', 'confirmCreateBlank'],
		['confirm create canvas tool', 'toolCode=canvas'],
		['template start action', 'goTemplateStart'],
		['template start navigation', "uni.reLaunch({ url: '/pages/templates/templates' })"],
		['bottom create action', 'class="canvas-bottom-action"'],
		['create button', '创建画布'],
		['template button', '用模板开始'],
		['create sheet mask', 'class="canvas-sheet-mask"'],
		['create sheet touch lock', '@touchmove.stop.prevent @tap="closeCreateSheet"'],
		['create sheet panel', 'class="canvas-create-sheet"'],
		['create sheet title', '确认创建画布'],
		['create sheet primary', '开始创建'],
		['static width input while sheet', 'class="size-input input-static"']
	],
	vipPromo: [
		['mask', 'class="vip-mask"'],
		['touch lock', '@touchmove.stop.prevent @touchend.stop.prevent="closePromo" @tap="closePromo"'],
		['tap-safe panel isolation', '@touchmove.stop @touchend.stop @tap.stop'],
		['touchend close fallback', '@touchend.stop.prevent="closePromo"'],
		['close debounce lock', 'let closeLocked = false'],
		['close debounce guard', 'if (closeLocked) return'],
		['close reset timer', 'closeLocked = false'],
		['touch action none', 'touch-action: none'],
		['sheet', 'class="vip-sheet"'],
		['close button', 'class="vip-close"'],
		['close visual bg', 'class="vip-close-bg"'],
		['limited benefit copy', '恭喜获得限时福利'],
		['trial price copy', '1.1元开通会员'],
		['treasure box', 'class="vip-box"'],
		['treasure gem', 'class="vip-box-gem"'],
		['treasure shadow', 'class="vip-shadow"'],
		['orbit ring', 'class="vip-ring"'],
		['spark dots', 'class="vip-spark one"'],
		['benefit title', '开通可畅享VIP专属权益'],
		['rights list', 'const vipRights'],
		['right unlimited cutout', '无限抠图'],
		['right AI eraser', 'AI消除'],
		['right asset', '专属素材'],
		['right template', '专属模板'],
		['right more', '更多权益'],
		['open button', '立即开通'],
		['close handler function', 'function closePromo()'],
		['open handler function', 'function openVip()'],
		['button glow', 'box-shadow: 0 10rpx 26rpx rgba(255, 170, 112, 0.26)']
	]
};

for (const [name, items] of Object.entries(checks)) {
	for (const [label, snippet] of items) {
		if (!files[name].includes(snippet)) {
			errors.push(`${name} missing ${label}: ${snippet}`);
		}
	}
}

for (const [name, source] of Object.entries(files)) {
	for (const forbidden of ['class="status-bar"', 'class="fake-status"', 'class="battery"', 'class="signal"', '9:41', 'filter:', 'blur(']) {
		if (source.includes(forbidden)) {
			errors.push(`${name} must not use fake/high-risk UI: ${forbidden}`);
		}
	}
}

if (files.vipPromo.includes('<view class="vip-box"><text>◆</text></view>')) {
	errors.push('vip promo treasure gem must be CSS-drawn instead of a font glyph');
}

if (!/\.photo-card\s*\{[\s\S]*margin-top:\s*96rpx[\s\S]*height:\s*706rpx[\s\S]*border-radius:\s*48rpx/.test(files.outfit)) {
	errors.push('outfit intro hero image must keep the taller rounded prototype card');
}

if (!/\.cta\s*\{[\s\S]*margin-top:\s*86rpx[\s\S]*height:\s*108rpx[\s\S]*line-height:\s*108rpx[\s\S]*border-radius:\s*20rpx/.test(files.outfit)) {
	errors.push('outfit intro CTA must keep the larger black prototype button');
}

if (!/\.hero-card\s*\{[\s\S]*margin-top:\s*96rpx[\s\S]*height:\s*706rpx[\s\S]*border-radius:\s*48rpx/.test(files.replicate)) {
	errors.push('replicate intro hero must keep the taller rounded prototype card');
}

if (!/\.source-stack\s*\{[\s\S]*top:\s*192rpx/.test(files.replicate) || !/\.result-stack\s*\{[\s\S]*top:\s*148rpx/.test(files.replicate)) {
	errors.push('replicate intro source/result stacks must stay vertically centered in the taller prototype card');
}

if (!/\.cta\s*\{[\s\S]*margin-top:\s*86rpx[\s\S]*height:\s*108rpx[\s\S]*line-height:\s*108rpx[\s\S]*border-radius:\s*20rpx/.test(files.replicate)) {
	errors.push('replicate intro CTA must keep the larger black prototype button');
}


if (!/function closeCenterNotice\(\)[\s\S]*clearNoticeTimer\(\)[\s\S]*noticeText\.value = ''/.test(files.commerceForm)) {
	errors.push('commerce/A+ center notice close button must immediately clear the notice instead of being decorative');
}

if (!/<view v-if="noticeText" class="center-notice"[\s\S]*@touchmove\.stop\.prevent[\s\S]*@tap\.stop[\s\S]*<view class="notice-close" @tap\.stop="closeCenterNotice" @touchend\.stop\.prevent="closeCenterNotice"/.test(files.commerceForm)) {
	errors.push('commerce/A+ center notice must isolate touches and wire the close button for mp-weixin tap/touchend');
}

if (/v-model="sellingPoints"\s+v-model="sellingPoints"/.test(files.commerceForm)) {
	errors.push('commerce/A+ demand textarea must not duplicate v-model bindings');
}

if (!/function buildSmartStructureItems\(\)[\s\S]*ratio = settingValues\.value\.ratio[\s\S]*imageCount = images\.value\.length \|\| 1[\s\S]*currentPlatformPreset\.value\.structure\.map[\s\S]*item\.desc\.replace\([\s\S]*\$\{imageCount\}张商品图[\s\S]*\$\{ratio\}/.test(files.commerceForm)) {
	errors.push('commerce smart matching must build a platform/market/product-image aware structure plan');
}

if (!/const activeCommerceStructure = computed\(\(\) => structureMode\.value === 'smart' \? smartStructureItems\.value : structureItems\.value\.filter\(item => item\.count > 0\)\)/.test(files.commerceForm)) {
	errors.push('commerce custom/smart configuration must share one active structure source');
}

if (!/const structureMode = ref<'smart' \| 'custom'>\('smart'\)/.test(files.commerceForm)) {
	errors.push('commerce structure configuration must default to smart matching');
}

if (!/<view v-if="structureMode === 'custom'" class="structure-list"/.test(files.commerceForm)) {
	errors.push('commerce custom structure rows must stay collapsed until custom configuration is selected');
}

if (!/function buildCommercePrompt\(\)[\s\S]*activeCommerceStructure\.value[\s\S]*匹配方式：\$\{structureMode\.value === 'smart'[\s\S]*统一化要求：所有图片必须保持同一商品主体/.test(files.commerceForm)) {
	errors.push('commerce prompt must include active structure, matching mode and image unification requirements');
}

if (!/function buildSuiteExtra\(\)[\s\S]*outputCount: commerceTotal\.value[\s\S]*structure: activeCommerceStructure\.value\.map[\s\S]*role: item\.role \|\| item\.key[\s\S]*prompt: item\.prompt \|\| item\.desc/.test(files.commerceForm)) {
	errors.push('commerce submit extra must send the active smart/custom structure with role and prompt details');
}

if (files.canvas.includes('⌄')) {
	errors.push('canvas unit dropdown must be CSS-drawn instead of a fragile down glyph');
}

if (/class="phone phone-|class="media-scene"|class="tag">产品展示/.test(files.viral)) {
	errors.push('viral intro hero must match the prototype 2x2 video grid, not the old phone-card layout');
}


if (!/\.hero-band\s*\{[\s\S]*height:\s*430rpx[\s\S]*linear-gradient\(180deg, #eaffdf 0%, #f6fff1 72%, rgba\(255,255,255,0\) 100%\)/.test(files.viral)) {
	errors.push('viral intro must keep the prototype top-only green gradient band instead of tinting the whole page');
}

if (!/\.cta\s*\{[\s\S]*margin-top:\s*86rpx[\s\S]*height:\s*108rpx[\s\S]*line-height:\s*108rpx[\s\S]*border-radius:\s*20rpx/.test(files.viral)) {
	errors.push('viral intro CTA must match the larger black prototype button geometry');
}

if (!/\.hero-card\s*\{[\s\S]*width:\s*586rpx[\s\S]*height:\s*672rpx[\s\S]*margin:\s*96rpx auto 0[\s\S]*border-radius:\s*56rpx/.test(files.viral)) {
	errors.push('viral intro hero card must stay narrow/tall with large rounded corners like the prototype');
}

if (!/\.video-grid-card\s*\{[\s\S]*left:\s*50%[\s\S]*top:\s*86rpx[\s\S]*width:\s*492rpx[\s\S]*height:\s*492rpx[\s\S]*transform:\s*translateX\(-50%\)/.test(files.viral)) {
	errors.push('viral intro video grid must stay centered inside the green prototype hero card');
}

if (!/<view class="page-dots">[\s\S]*class="page-dot active"[\s\S]*class="page-dot"/.test(files.viral) || !/\.page-dot\.active\s*\{[\s\S]*background:\s*#111/.test(files.viral)) {
	errors.push('viral intro must render the bottom prototype carousel dots');
}

if (!/\.hero-card\s*\{[\s\S]*width:\s*618rpx[\s\S]*height:\s*640rpx[\s\S]*margin:\s*96rpx auto 0[\s\S]*border-radius:\s*44rpx/.test(files.aplusIntro)) {
	errors.push('A+ intro hero card must keep the centered blue prototype card proportions');
}

if (!/\.column\s*\{[\s\S]*left:\s*36rpx[\s\S]*top:\s*46rpx[\s\S]*width:\s*188rpx[\s\S]*gap:\s*20rpx/.test(files.aplusIntro)) {
	errors.push('A+ intro source image column must stay aligned to the prototype');
}

if (!/\.tile\s*\{[\s\S]*height:\s*176rpx[\s\S]*border-radius:\s*20rpx/.test(files.aplusIntro)) {
	errors.push('A+ intro source cards must keep the larger rounded prototype size');
}

if (!/\.detail-poster\s*\{[\s\S]*right:\s*36rpx[\s\S]*top:\s*46rpx[\s\S]*width:\s*256rpx[\s\S]*height:\s*548rpx[\s\S]*border-radius:\s*18rpx/.test(files.aplusIntro)) {
	errors.push('A+ intro detail poster must stay tall/narrow like the prototype long detail page');
}

if (!/\.arrow-flow\s*\{[\s\S]*left:\s*224rpx[\s\S]*top:\s*258rpx/.test(files.aplusIntro)) {
	errors.push('A+ intro arrow flow must remain between source cards and detail poster');
}

if (!/const sizes = \[[\s\S]*小红书适配封面图[\s\S]*抖音图文带货[\s\S]*朋友圈海报/.test(files.canvas)) {
	errors.push('canvas recommended size list must match prototype order');
}

if (!/function selectSize\(item: typeof sizes\[number\]\)[\s\S]*customSelected\.value = false[\s\S]*customWidth\.value = ''[\s\S]*customHeight\.value = ''/.test(files.canvas)) {
	errors.push('canvas recommended size click must clear custom dimensions and update active selection');
}

if (!/function selectCustom\(\)[\s\S]*customSelected\.value = true[\s\S]*customWidth\.value = String\(selectedSize\.value\.width\)[\s\S]*customHeight\.value = String\(selectedSize\.value\.height\)/.test(files.canvas)) {
	errors.push('canvas custom size selection must initialize width/height from the active recommended size');
}

if (!/const canvasSheetOpen = computed\(\(\) => showVipPromo\.value \|\| showCreateSheet\.value\)/.test(files.canvas)) {
	errors.push('canvas VIP/create sheets must share a lock state to prevent background interaction');
}

if (!/\.vip-close\s*\{[\s\S]*position:\s*absolute[\s\S]*bottom:\s*584rpx[\s\S]*z-index:\s*20/.test(files.vipPromo)) {
	errors.push('vip promo close control must sit above the compact sheet so mp-weixin hit testing can close it reliably');
}

if (!/\.vip-sheet\s*\{[\s\S]*height:\s*616rpx[\s\S]*overflow:\s*visible/.test(files.vipPromo)) {
	errors.push('vip promo sheet should match the video compact height and keep close control visible');
}

if (!/function validateCustomSize\(\)[\s\S]*customSelected\.value[\s\S]*100[\s\S]*5000[\s\S]*请输入100-5000px的宽高/.test(files.canvas)) {
	errors.push('canvas custom size must validate the 100-5000px range before creating');
}

if (!/function confirmCreateBlank\(\)[\s\S]*validateCustomSize\(\)[\s\S]*showCreateSheet\.value = false[\s\S]*uni\.navigateTo\(\{[\s\S]*toolCode=canvas[\s\S]*prompt=\$\{encodeURIComponent\(createPrompt\.value\)\}/.test(files.canvas)) {
	errors.push('canvas create button must navigate to generation with canvas tool code and concrete size prompt');
}

if (!/<view v-if="!canvasSheetOpen" class="canvas-bottom-action">[\s\S]*@click="openCreateSheet"[\s\S]*创建画布[\s\S]*@click="goTemplateStart"[\s\S]*用模板开始/.test(files.canvas)) {
	errors.push('canvas must expose real create/template actions and hide them while a sheet is open');
}

if (!/v-if="showCreateSheet"[\s\S]*class="canvas-sheet-mask"[\s\S]*@touchmove\.stop\.prevent[\s\S]*@tap="closeCreateSheet"[\s\S]*class="canvas-create-sheet"[\s\S]*@touchmove\.stop[\s\S]*@tap\.stop[\s\S]*确认创建画布[\s\S]*@click="confirmCreateBlank"/.test(files.canvas)) {
	errors.push('canvas create sheet must isolate touches and confirm the selected size');
}

if (!/<input v-if="!canvasSheetOpen"[\s\S]*v-model="customWidth"[\s\S]*<view v-else class="size-input input-static"[\s\S]*<input v-if="!canvasSheetOpen"[\s\S]*v-model="customHeight"[\s\S]*<view v-else class="size-input input-static"/.test(files.canvas)) {
	errors.push('canvas create/VIP sheets must replace native width/height inputs with static views to avoid click-through');
}

if (files.canvas.includes('即将')) {
	errors.push('canvas tabs must perform concrete actions instead of showing "coming soon" copy');
}

if (/已选择图片，可继续编辑|已选择\\$\\{res\\.tempFilePaths\\.length\\}张图片，可继续拼图/.test(files.canvas)) {
	errors.push('canvas image edit/collage actions must enter the reference-image generation flow instead of only showing a toast');
}

if (!/function openImageEdit\(\)[\s\S]*activeTab\.value = '图片编辑'[\s\S]*uni\.chooseImage\(\{[\s\S]*resolveChosenImages\(res, 'canvas-edit\.jpg'\)[\s\S]*if \(!images\.length\)[\s\S]*goReferenceGenerate\([\s\S]*images[\s\S]*按\$\{canvasSizeText\.value\}画布比例编辑上传图片/.test(files.canvas)) {
	errors.push('canvas image edit entry must choose an image and navigate to reference-image generation with canvas-size prompt');
}

if (!/if \(tab === '拼图'\)[\s\S]*uni\.chooseImage\(\{[\s\S]*count: 9[\s\S]*resolveChosenImages\(res, 'canvas-collage\.jpg'\)[\s\S]*if \(!images\.length\)[\s\S]*goReferenceGenerate\([\s\S]*images[\s\S]*基于已选择的\$\{images\.length\}张图片制作\$\{canvasSizeText\.value\}拼图海报[\s\S]*'ai_collage'/.test(files.canvas)) {
	errors.push('canvas collage tab must choose images and navigate to reference-image generation with collage prompt');
}



if (!/\.top-close\s*\{[\s\S]*top:\s*calc\(var\(--status-bar-height\) \+ 42rpx\)[\s\S]*width:\s*76rpx[\s\S]*height:\s*76rpx/.test(files.aigenerate)) {
	errors.push('AI generate intro close hit area must align to the prototype white header and remain tap-safe');
}

if (!/\.hero\s*\{[\s\S]*margin-top:\s*140rpx[\s\S]*height:\s*724rpx[\s\S]*linear-gradient\(180deg, #d8b8d4 0%, #ecd7e8 62%, #fff 100%\)/.test(files.aigenerate)) {
	errors.push('AI generate intro hero must match the prototype tall pink gradient first screen');
}

if (!/\.generate-demo\s*\{[\s\S]*margin:\s*34rpx auto 0[\s\S]*width:\s*560rpx[\s\S]*height:\s*392rpx/.test(files.aigenerate)) {
	errors.push('AI generate intro demo group must keep prototype spacing and width');
}

if (!/\.ref-card\s*\{[\s\S]*left:\s*40rpx[\s\S]*top:\s*98rpx[\s\S]*width:\s*180rpx[\s\S]*height:\s*226rpx/.test(files.aigenerate)) {
	errors.push('AI generate intro reference card must remain larger and tilted like the prototype');
}

if (!/\.result-card\s*\{[\s\S]*right:\s*52rpx[\s\S]*top:\s*22rpx[\s\S]*width:\s*268rpx[\s\S]*height:\s*262rpx/.test(files.aigenerate)) {
	errors.push('AI generate intro result card must keep the prototype square output size');
}

if (!/\.case-card\s*\{[\s\S]*height:\s*350rpx[\s\S]*border-radius:\s*12rpx/.test(files.aigenerate)) {
	errors.push('AI generate inspiration cards must keep the taller three-column prototype rhythm');
}

if (!/function selectMainTab\(tab: string\)[\s\S]*if \(tab === '文生图'\) activeMode\.value = 'text'[\s\S]*if \(tab === '图生图'\) activeMode\.value = 'image'/.test(files.aigenerate)) {
	errors.push('AI generate intro main tabs must switch the top text/image mode');
}

if (!/function selectMode\(mode: 'text' \| 'image'\)[\s\S]*activeMainTab\.value = mode === 'text' \? '文生图' : '图生图'/.test(files.aigenerate)) {
	errors.push('AI generate intro top mode switch must update the main tab state');
}


const toolIntroAssetChecks = [
	['outfit', 'outfit intro CTA must open upload sheet before choosing source images', /function start\(\)[\s\S]*openUploadSheet\(\)[\s\S]*function chooseIntroAssets\(\)[\s\S]*uni\.chooseImage\(\{[\s\S]*count:\s*3[\s\S]*resolveChosenImages\(res, 'outfit-material\.jpg'\)[\s\S]*selectedImages\.value = images\.slice\(0, 3\)[\s\S]*function confirmStart\(\)[\s\S]*startWithAssets\(selectedImages\.value\)/],
	['outfit', 'outfit intro must pass multi-asset query params to generation', /function startWithAssets\(images: ChosenImage\[\]\)[\s\S]*toolCode=outfit\$\{buildAssetQuery\(images\)\}[\s\S]*assetPaths=\$\{assetPaths\}[\s\S]*assetNames=\$\{assetNames\}[\s\S]*assetMimes=\$\{assetMimes\}[\s\S]*assetSizes=\$\{assetSizes\}/],
	['replicate', 'replicate intro CTA must open upload sheet and require reference/product images', /function start\(\)[\s\S]*openUploadSheet\(\)[\s\S]*function chooseIntroAssets\(\)[\s\S]*uni\.chooseImage\(\{[\s\S]*count:\s*2[\s\S]*resolveChosenImages\(res, 'replicate-material\.jpg'\)[\s\S]*selectedImages\.value = images\.slice\(0, 2\)[\s\S]*function confirmStart\(\)[\s\S]*selectedImages\.value\.length < 2[\s\S]*请先上传参考图和产品图[\s\S]*startWithAssets\(selectedImages\.value\)/],
	['replicate', 'replicate intro must pass multi-asset query params to generation', /function startWithAssets\(images: ChosenImage\[\]\)[\s\S]*toolCode=replicate\$\{buildAssetQuery\(images\)\}[\s\S]*assetPaths=\$\{assetPaths\}[\s\S]*assetNames=\$\{assetNames\}[\s\S]*assetMimes=\$\{assetMimes\}[\s\S]*assetSizes=\$\{assetSizes\}/],
	['viral', 'viral intro CTA must open upload sheet before video generation', /function start\(\)[\s\S]*openUploadSheet\(\)[\s\S]*function chooseIntroAssets\(\)[\s\S]*uni\.chooseImage\(\{[\s\S]*count:\s*3[\s\S]*resolveChosenImages\(res, 'viral-material\.jpg'\)[\s\S]*selectedImages\.value = images\.slice\(0, 3\)[\s\S]*function confirmStart\(\)[\s\S]*请至少选择一张商品图[\s\S]*startWithAssets\(selectedImages\.value\)/],
	['viral', 'viral intro must pass multi-asset query params to video generation', /function startWithAssets\(images: ChosenImage\[\]\)[\s\S]*type=video_gen&toolCode=viral_video\$\{buildAssetQuery\(images\)\}[\s\S]*assetPaths=\$\{assetPaths\}[\s\S]*assetNames=\$\{assetNames\}[\s\S]*assetMimes=\$\{assetMimes\}[\s\S]*assetSizes=\$\{assetSizes\}/],
	['aplusIntro', 'A+ intro CTA must open upload sheet before text detail generation', /function start\(\)[\s\S]*openUploadSheet\(\)[\s\S]*function chooseIntroAssets\(\)[\s\S]*uni\.chooseImage\(\{[\s\S]*count:\s*3[\s\S]*resolveChosenImages\(res, 'aplus-material\.jpg'\)[\s\S]*selectedImages\.value = images\.slice\(0, 3\)[\s\S]*function confirmStart\(\)[\s\S]*请至少选择一张商品图[\s\S]*startWithAssets\(selectedImages\.value\)/],
	['aplusIntro', 'A+ intro must pass multi-asset query params to detail generation', /function startWithAssets\(images: ChosenImage\[\]\)[\s\S]*type=text_gen&toolCode=detail_a_plus\$\{buildAssetQuery\(images\)\}[\s\S]*assetPaths=\$\{assetPaths\}[\s\S]*assetNames=\$\{assetNames\}[\s\S]*assetMimes=\$\{assetMimes\}[\s\S]*assetSizes=\$\{assetSizes\}/],
	['commerceForm', 'commerce/A+ form must choose product assets before generation', /<xcx-asset-picker[\s\S]*v-model="images"[\s\S]*:max-count="3"[\s\S]*empty-error="请至少选择一张商品图"/],
	['commerceForm', 'commerce/A+ form must pass multi-asset query params to generation', /function submitSuite\(\)[\s\S]*type = isCommerce\.value \? 'image_gen' : 'text_gen'[\s\S]*toolCode = isCommerce\.value \? 'commerce_set' : 'detail_a_plus'[\s\S]*buildAssetQuery\(images\.value\)[\s\S]*function buildAssetQuery\(images: ChosenImage\[\]\)[\s\S]*assetPaths=\$\{assetPaths\}[\s\S]*assetNames=\$\{assetNames\}[\s\S]*assetMimes=\$\{assetMimes\}[\s\S]*assetSizes=\$\{assetSizes\}/],
	['aigenerate', 'AI generate image mode must choose a reference image before generation', /function startImageCreate\(prompt: string\)[\s\S]*uni\.chooseImage\(\{[\s\S]*count:\s*1[\s\S]*resolveChosenImages\(res, 'ai-generate-reference\.jpg'\)[\s\S]*assetPath=\$\{encodeURIComponent\(image\.path\)\}[\s\S]*assetName=\$\{encodeURIComponent\(image\.name\)\}[\s\S]*assetMime=image\/jpeg[\s\S]*assetSize=\$\{image\.size\}/],
	['aigenerate', 'AI generate mode CTA must route image mode through reference-image flow', /function startByMode\(\)[\s\S]*if \(activeMode\.value === 'image'\) \{[\s\S]*startImageCreate\(prompt\);[\s\S]*return;[\s\S]*\}[\s\S]*startCreate\(prompt\)/]
];

for (const [fileKey, message, pattern] of toolIntroAssetChecks) {
	if (!pattern.test(files[fileKey])) {
		errors.push(message);
	}
}


if (!/v-if="showUploadSheet"[\s\S]*class="intro-sheet-mask"[\s\S]*@touchmove\.stop\.prevent @tap="closeUploadSheet"[\s\S]*class="intro-upload-sheet"[\s\S]*@touchmove\.stop @tap\.stop[\s\S]*class="sheet-close" @tap\.stop="closeUploadSheet"[\s\S]*@tap="confirmStart"/.test(files.outfit)) {
	errors.push('outfit intro upload sheet must isolate touches, close reliably and confirm selected assets');
}

if (!/v-if="showUploadSheet"[\s\S]*class="intro-sheet-mask"[\s\S]*@touchmove\.stop\.prevent @tap="closeUploadSheet"[\s\S]*class="intro-upload-sheet"[\s\S]*@touchmove\.stop @tap\.stop[\s\S]*class="sheet-close" @tap\.stop="closeUploadSheet"[\s\S]*参考图[\s\S]*产品图[\s\S]*@tap="confirmStart"/.test(files.replicate)) {
	errors.push('replicate intro upload sheet must isolate touches and require reference/product slots');
}

if (!/v-if="showUploadSheet"[\s\S]*class="intro-sheet-mask"[\s\S]*@touchmove\.stop\.prevent @tap="closeUploadSheet"[\s\S]*class="intro-upload-sheet"[\s\S]*@touchmove\.stop @tap\.stop[\s\S]*上传爆款视频素材[\s\S]*class="sheet-close" @tap\.stop="closeUploadSheet"[\s\S]*@tap="confirmStart"/.test(files.viral)) {
	errors.push('viral intro upload sheet must isolate touches, close reliably and confirm selected assets');
}

if (!/v-if="showUploadSheet"[\s\S]*class="intro-sheet-mask"[\s\S]*@touchmove\.stop\.prevent @tap="closeUploadSheet"[\s\S]*class="intro-upload-sheet"[\s\S]*@touchmove\.stop @tap\.stop[\s\S]*上传 A\+ 详情素材[\s\S]*class="sheet-close" @tap\.stop="closeUploadSheet"[\s\S]*@tap="confirmStart"/.test(files.aplusIntro)) {
	errors.push('A+ intro upload sheet must isolate touches, close reliably and confirm selected assets');
}

for (const fileKey of ['outfit', 'replicate', 'viral', 'aplusIntro']) {
	const source = files[fileKey];
	if (!/type ChosenImage = \{ path: string; name: string; size: number \}/.test(source)) {
		errors.push(`${fileKey} must keep a typed selected-image model`);
	}
	if (!/function resolveChosenImages\(res: any, fallbackName: string\): ChosenImage\[\][\s\S]*tempFiles[\s\S]*tempFilePaths[\s\S]*filter\(item => !!item\.path\)/.test(source)) {
		errors.push(`${fileKey} must normalize chooseImage tempFiles/tempFilePaths results`);
	}
	if (!/function buildAssetQuery\(images: ChosenImage\[\]\)[\s\S]*encodeURIComponent\(item\.path\)[\s\S]*encodeURIComponent\(item\.name\)[\s\S]*image\/jpeg[\s\S]*String\(item\.size \|\| 0\)/.test(source)) {
		errors.push(`${fileKey} must encode multi-reference asset query values`);
	}
}

if (!/type XcxChosenImage = \{[\s\S]*path: string[\s\S]*name: string[\s\S]*size: number/.test(read('src/utils/media.ts'))) {
	errors.push('commerceForm shared asset picker must use a typed selected-image model');
}
if (!/export function resolveChosenImages\(res:[\s\S]*tempFiles[\s\S]*tempFilePaths[\s\S]*filter\(item => !!item\.path\)/.test(read('src/utils/media.ts'))) {
	errors.push('commerceForm shared asset picker must normalize chooseImage tempFiles/tempFilePaths results');
}
if (!/chooseImages\(\{[\s\S]*count: chooseCount\.value[\s\S]*fallbackName: props\.fallbackName[\s\S]*sizeType: props\.sizeType[\s\S]*sourceType: props\.sourceType/.test(read('src/components/xcx-asset-picker/xcx-asset-picker.vue'))) {
	errors.push('commerceForm shared asset picker must choose product assets before generation');
}
if (!/function buildAssetQuery\(images: ChosenImage\[\]\)[\s\S]*encodeURIComponent\(item\.path\)[\s\S]*encodeURIComponent\(item\.name\)[\s\S]*image\/jpeg[\s\S]*String\(item\.size \|\| 0\)/.test(files.commerceForm)) {
	errors.push('commerceForm must encode multi-reference asset query values');
}

if (errors.length) {
	console.error('Intro/canvas prototype check failed:');
	for (const err of errors) {
		console.error(`- ${err}`);
	}
	process.exit(1);
}

console.log('Intro/canvas prototype check passed.');
