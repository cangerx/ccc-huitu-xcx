<script setup lang="ts">
import { computed, ref } from 'vue';
import { getStatusBarStyle } from '@/utils/system';
import { onShow } from '@dcloudio/uni-app';
import { apiCompleteUpload } from '@/api/assets';
import { apiGetTemplates, apiUseTemplate, type AppTemplate, type TemplateCategory } from '@/api/content';
import { uploadAssetFile } from '@/utils/upload';
import type { XcxChosenImage as CameraChosenImage } from '@/utils/media';
const pageStyle = getStatusBarStyle();

type TemplateCard = Partial<AppTemplate> & {
	title: string;
	tone: string;
	variant: string;
	free?: boolean;
	requiresImage?: boolean;
	optionTags?: string[];
};

type ChosenImage = { path: string; name: string; size: number };
type MaterialRequirement = {
	required: boolean;
	min: number;
	max: number;
	label: string;
};
type TemplateFilterKey = '行业' | '用途' | '版式' | '更多' | '综合排序';
type TemplateFilterOption = {
	label: string;
	desc: string;
	all?: boolean;
};

const keyword = ref('');
const activeCategory = ref('');
const defaultCategories = [
	{ code: 'vip', name: 'VIP' } as TemplateCategory,
	{ code: 'hot', name: '爆款视频' } as TemplateCategory,
	{ code: 'ecommerce', name: '电商' } as TemplateCategory,
	{ code: 'social', name: '社交媒体' } as TemplateCategory,
];
const categories = ref<TemplateCategory[]>(defaultCategories);
const templates = ref<TemplateCard[]>([]);
const loading = ref(false);
const activeFilter = ref('行业');
const filterTouched = ref(false);
const sortSelected = ref(false);
const showFilterSheet = ref(false);
const activeFilterSheet = ref<TemplateFilterKey>('行业');
const selectedFilterOptions = ref<Record<string, string>>(defaultSelectedTemplateFilterOptions());
const selectedSortOption = ref('综合排序');

const filters = ['行业', '用途', '版式', '更多'];
const filterSheetTabs: TemplateFilterKey[] = ['行业', '用途', '版式', '更多', '综合排序'];
const templateFilterOptions: Record<Exclude<TemplateFilterKey, '综合排序'>, TemplateFilterOption[]> = {
	行业: [
		{ label: '全部行业', desc: '恢复全部行业模板', all: true },
		{ label: '电商零售', desc: '商品主图、促销海报、详情长图' },
		{ label: '知识教育', desc: '课程、考试、育儿科普内容' },
		{ label: '生活方式', desc: '自媒体、小红书、朋友圈封面' },
		{ label: '节日祝福', desc: '生日、毕业、好运签等节点模板' },
	],
	用途: [
		{ label: '全部用途', desc: '不限使用场景', all: true },
		{ label: '直播封面', desc: '适合直播间和短视频封面' },
		{ label: '知识科普', desc: '问答、攻略、干货图文' },
		{ label: '招生宣传', desc: '暑期班、训练营、课程转化' },
		{ label: '生日祝福', desc: '人物照片、祝福卡片' },
	],
	版式: [
		{ label: '全部版式', desc: '展示全部排版结构', all: true },
		{ label: '三列卡片', desc: '适合瀑布流快速浏览' },
		{ label: '竖版长图', desc: '适合详情页和图文长内容' },
		{ label: '极简文字', desc: '大字标题、留白、手写感' },
		{ label: '人像封面', desc: '人物主体和封面标题组合' },
	],
	更多: [
		{ label: '全部内容', desc: '清空更多筛选', all: true },
		{ label: '免费模板', desc: '优先展示可直接体验模板' },
		{ label: '需要素材', desc: '先上传参考图再生成' },
		{ label: '夏日热点', desc: '暑期、小暑、毕业季主题' },
		{ label: 'VIP权益', desc: '会员专属视觉和玩法' },
	],
};
const sortOptions: TemplateFilterOption[] = [
	{ label: '综合排序', desc: '按原型默认热度展示', all: true },
	{ label: '热度优先', desc: '优先展示点击和使用更高的模板' },
	{ label: '最新发布', desc: '优先查看最新主题模板' },
	{ label: '收藏最多', desc: '优先展示高收藏模板' },
];

const fallbackTemplates: TemplateCard[] = [
	{ key: 'self_media_question', categoryCode: 'social', title: '不懂就问\n25年做自媒体\n来得及吗?', tone: 'paper', variant: 'note', taskType: 'text_gen', promptTemplate: '生成一篇小红书问答式自媒体文案，主题：{{prompt}}', tags: ['行业', '用途', '版式'], optionTags: ['生活方式', '知识科普', '极简文字', '三列卡片'] },
	{ key: 'romantic_poem', categoryCode: 'social', title: '浪漫絮语', tone: 'sky', variant: 'poem', taskType: 'text_gen', promptTemplate: '围绕“{{prompt}}”写一段浪漫、轻盈、适合配图发布的短文。', tags: ['版式'], optionTags: ['生活方式', '极简文字'] },
	{ key: 'baby_care', categoryCode: 'ecommerce', title: '宝宝发烧\n护理\n全攻略!', tone: 'pink', variant: 'bold', taskType: 'text_gen', promptTemplate: '生成一篇微信图文护理攻略，主题：{{prompt}}，结构清晰、语言可靠。', tags: ['行业', '用途'], optionTags: ['知识教育', '知识科普', '竖版长图'] },
	{ key: 'birthday', categoryCode: 'vip', title: 'Happy\nBirthday', tone: 'white', variant: 'portrait', taskType: 'image_gen', promptTemplate: '生日祝福海报，主题：{{prompt}}，温暖、明亮、适合社交平台。', tags: ['更多'], optionTags: ['节日祝福', '生日祝福', '人像封面', '需要素材', 'VIP权益'], requiresImage: true },
	{ key: 'cet_guide', categoryCode: 'hot', title: '英语四六级\n开挂指南', tone: 'blue', variant: 'course', taskType: 'text_gen', promptTemplate: '生成一份英语四六级备考指南，重点：{{prompt}}。', free: true, tags: ['用途', '行业'], optionTags: ['知识教育', '招生宣传', '知识科普', '免费模板'], },
	{ key: 'summer_camp', categoryCode: 'hot', title: '暑假\n特训营', tone: 'cyan', variant: 'summer', taskType: 'text_gen', promptTemplate: '生成暑假特训营招生文案，主题：{{prompt}}，突出卖点和行动号召。', tags: ['行业', '更多'], optionTags: ['知识教育', '招生宣传', '夏日热点', '竖版长图'] },
	{ key: 'graduation', categoryCode: 'vip', title: 'GRADUATION', tone: 'green', variant: 'photo', taskType: 'image_gen', promptTemplate: '毕业纪念海报，主题：{{prompt}}，青春、纪念感、照片拼贴风格。', free: true, tags: ['版式', '更多'], optionTags: ['节日祝福', '人像封面', '需要素材', '免费模板', '夏日热点', 'VIP权益'], requiresImage: true },
	{ key: 'exam_success', categoryCode: 'ecommerce', title: '高考必胜', tone: 'red', variant: 'exam', taskType: 'image_gen', promptTemplate: '考试加油海报，主题：{{prompt}}，红色、鼓舞、强视觉标题。', tags: ['用途'], optionTags: ['知识教育', '招生宣传', '竖版长图'] },
	{ key: 'sport_life', categoryCode: 'social', title: '从此\n跃入人海', tone: 'track', variant: 'sport', taskType: 'image_gen', promptTemplate: '青春运动海报，主题：{{prompt}}，清爽、自由、故事感。', tags: ['更多', '版式'], optionTags: ['生活方式', '人像封面', '需要素材', '夏日热点'], requiresImage: true },
];
templates.value = fallbackTemplates;

const sheetOpen = computed(() => showFilterSheet.value);
const activeFilterSheetTitle = computed(() => activeFilterSheet.value === '综合排序' ? '综合排序' : `${activeFilterSheet.value}筛选`);
const activeFilterOptions = computed<TemplateFilterOption[]>(() => {
	const key = activeFilterSheet.value;
	if (key === '综合排序') return sortOptions;
	return templateFilterOptions[key] || [];
});
const selectedFilterOptionLabel = computed(() => (
	activeFilterSheet.value === '综合排序'
		? selectedSortOption.value
		: selectedFilterOptions.value[activeFilterSheet.value] || ''
));
const tabs = computed(() => [{ name: '全部', code: '' }, ...categories.value.map((item) => ({ name: item.name, code: item.code }))]);
const displayTemplates = computed(() => {
	const kw = keyword.value.trim();
	const matchKeyword = (item: TemplateCard) => {
		if (!kw) return true;
		return item.title.includes(kw) || item.key?.includes(kw) || item.tags?.some((tag) => tag.includes(kw));
	};
	const keywordMatched = templates.value.filter(matchKeyword);
	const filterMatched = applyFilter(keywordMatched);
	const sorted = sortSelected.value ? [...filterMatched].reverse() : filterMatched;
	if (!activeCategory.value) return sorted;
	const categoryMatched = sorted.filter(item => item.categoryCode === activeCategory.value);
	return categoryMatched.length ? categoryMatched : sorted;
});
const templateColumns = computed(() => {
	const columns: TemplateCard[][] = [[], [], []];
	displayTemplates.value.forEach((item, index) => {
		columns[index % columns.length].push(item);
	});
	return columns;
});

onShow(() => {
	loadTemplates();
});

async function loadTemplates() {
	loading.value = true;
	try {
		const catalog = await apiGetTemplates({ keyword: keyword.value.trim() || undefined });
		categories.value = mergeCategories(catalog.categories);
		templates.value = mergeTemplates(catalog.records);
	} catch (e) {
		categories.value = defaultCategories;
		templates.value = fallbackTemplates;
	} finally {
		if (activeCategory.value && !categories.value.some((item) => item.code === activeCategory.value)) {
			activeCategory.value = '';
		}
		loading.value = false;
	}
}

function mergeCategories(records?: TemplateCategory[]) {
	const prototypeCodes = new Set(defaultCategories.map((item) => item.code));
	const extras = (records || [])
		.filter((item) => item?.code && !prototypeCodes.has(item.code))
		.sort((a, b) => (a.sort || 0) - (b.sort || 0));
	return [...defaultCategories, ...extras];
}

function mergeTemplates(records?: AppTemplate[]) {
	const mapped = records?.map((item) => ({
		...item,
		tone: item.tone || 'paper',
		variant: item.variant || 'note',
	})) || [];
	const keys = new Set(mapped.map((item) => item.key || item.title));
	const fallback = fallbackTemplates.filter((item) => !keys.has(item.key || item.title));
	return [...fallback, ...mapped];
}

function searchTemplates() {
	loadTemplates();
}

function selectFilter(item: string) {
	activeFilter.value = item;
	openFilterSheet(item);
}

function toggleSort() {
	openFilterSheet('综合排序');
}

function defaultSelectedTemplateFilterOptions() {
	return {
		行业: '全部行业',
		用途: '全部用途',
		版式: '全部版式',
		更多: '全部内容',
	};
}

function openFilterSheet(item: string) {
	uni.hideKeyboard?.();
	activeFilterSheet.value = (filterSheetTabs.includes(item as TemplateFilterKey) ? item : '行业') as TemplateFilterKey;
	showFilterSheet.value = true;
}

function closeFilterSheet() {
	showFilterSheet.value = false;
}

function chooseFilterOption(option: TemplateFilterOption) {
	if (activeFilterSheet.value === '综合排序') {
		selectedSortOption.value = option.label;
		sortSelected.value = option.label !== '综合排序';
		showFilterSheet.value = false;
		return;
	}
	selectedFilterOptions.value = {
		...selectedFilterOptions.value,
		[activeFilterSheet.value]: option.label,
	};
	activeFilter.value = activeFilterSheet.value;
	filterTouched.value = !option.all;
	showFilterSheet.value = false;
}

function resetTemplateFilters() {
	selectedFilterOptions.value = defaultSelectedTemplateFilterOptions();
	selectedSortOption.value = '综合排序';
	activeFilter.value = filters[0];
	filterTouched.value = false;
	sortSelected.value = false;
}

function resetTemplateSearch() {
	keyword.value = '';
	activeCategory.value = '';
	activeFilter.value = filters[0];
	filterTouched.value = false;
	sortSelected.value = false;
	selectedFilterOptions.value = defaultSelectedTemplateFilterOptions();
	selectedSortOption.value = '综合排序';
	showFilterSheet.value = false;
	loadTemplates();
}

function applyFilter(records: TemplateCard[]) {
	if (!activeFilter.value || !filterTouched.value) return records;
	const matched = records.filter(item => item.tags?.includes(activeFilter.value));
	const optionLabel = selectedFilterOptions.value[activeFilter.value] || '';
	if (optionLabel.startsWith('全部')) return records;
	const optionMatched = optionLabel && !optionLabel.startsWith('全部')
		? matched.filter(item => item.optionTags?.includes(optionLabel))
		: matched;
	return optionMatched.length ? optionMatched : matched.length ? matched : records;
}

function resolveChosenImages(res: any, fallbackName: string): ChosenImage[] {
	const files = Array.isArray(res.tempFiles) ? res.tempFiles : (res.tempFiles ? [res.tempFiles] : []);
	const paths = res.tempFilePaths || [];
	const maxLength = Math.max(files.length, paths.length);
	return Array.from({ length: maxLength }, (_, index) => {
		const file = (files[index] || {}) as any;
		return {
			path: file.path || file.tempFilePath || paths[index] || '',
			name: file.name || `${fallbackName.replace(/\.jpg$/, '')}-${index + 1}.jpg`,
			size: Number(file.size || 0),
		};
	}).filter(item => !!item.path);
}

function buildAssetQuery(images: ChosenImage[]) {
	if (!images.length) return '';
	const assetPaths = images.map(item => encodeURIComponent(item.path)).join('|');
	const assetNames = images.map(item => encodeURIComponent(item.name)).join('|');
	const assetMimes = images.map(() => 'image/jpeg').join('|');
	const assetSizes = images.map(item => String(item.size || 0)).join('|');
	return `&assetPaths=${assetPaths}&assetNames=${assetNames}&assetMimes=${assetMimes}&assetSizes=${assetSizes}`;
}

function openCameraSearch(images: CameraChosenImage[]) {
	const [file] = images;
	if (!file?.path) {
		uni.showToast({ title: '图片读取失败，请重试', icon: 'none' });
		return;
	}
	const topic = keyword.value.trim() || activeCategory.value || '直播封面';
	const prompt = `${topic}：参考上传图片生成同款模板海报，保留主体氛围，优化标题排版、色彩和商业设计质感`;
	uni.navigateTo({
		url: `/pages/generate/generate?type=image_gen&toolCode=ai_generate&assetPath=${encodeURIComponent(file.path)}&assetName=${encodeURIComponent(file.name)}&assetMime=image/jpeg&assetSize=${file.size}&prompt=${encodeURIComponent(prompt)}`,
	});
}

function templateTitle(card: TemplateCard) {
	return card.title.replace(/\n/g, ' ').replace(/\s+/g, ' ').trim();
}

function templateTaskType(card: TemplateCard) {
	if (card.taskType) return card.taskType;
	return ['note', 'poem', 'bold', 'course', 'summer'].includes(card.variant) ? 'text_gen' : 'image_gen';
}

function templatePrompt(card: TemplateCard, images: ChosenImage[] = []) {
	const demand = keyword.value.trim() || templateTitle(card);
	const tagText = card.tags?.length ? `，参考标签：${card.tags.join('、')}` : '';
	const imageText = images.length ? `，参考已上传的${images.length}张素材` : '';
	const base = card.promptTemplate?.includes('{{prompt}}')
		? card.promptTemplate.replace(/{{\s*prompt\s*}}/g, demand)
		: `使用「${templateTitle(card)}」模板生成内容${tagText}。需求：${demand}`;
	return `${base}${imageText}`;
}

function parseTemplateMaterialSchema(card: TemplateCard): MaterialRequirement {
	const fallbackRequired = !!card.requiresImage || templateTaskType(card) === 'image_gen' && ['portrait', 'photo', 'sport'].includes(card.variant);
	const fallback = { required: fallbackRequired, min: fallbackRequired ? 1 : 0, max: fallbackRequired ? 3 : 0, label: '参考素材' };
	const text = (card.materialSchema || '').trim();
	if (!text) return fallback;
	try {
		const raw = JSON.parse(text);
		const rule = resolveMaterialRule(raw);
		if (!rule) return fallback;
		const min = materialCount(rule.min ?? rule.minimum ?? rule.minItems ?? rule.minLen ?? rule.minCount);
		const max = materialCount(rule.max ?? rule.maximum ?? rule.maxItems ?? rule.maxLen ?? rule.maxCount);
		const fixed = materialCount(rule.count ?? rule.length);
		const required = Boolean(rule.required) || min > 0 || fixed > 0;
		const nextMin = fixed || min || (required ? 1 : 0);
		const nextMax = fixed || max || (nextMin > 0 ? Math.max(nextMin, fallback.max || nextMin) : fallback.max);
		return {
			required,
			min: nextMin,
			max: nextMax > 0 && nextMax < nextMin ? nextMin : nextMax,
			label: typeof rule.label === 'string' && rule.label.trim() ? rule.label.trim() : fallback.label,
		};
	} catch (e) {
		return fallback;
	}
}

function resolveMaterialRule(raw: any): Record<string, any> | null {
	if (!raw || typeof raw !== 'object') return null;
	if (raw.materials && typeof raw.materials === 'object') return resolveMaterialRule(raw.materials);
	if (raw.assetIds && typeof raw.assetIds === 'object') {
		return { ...raw.assetIds, required: raw.assetIds.required ?? requiredField(raw, 'assetIds') };
	}
	if (raw.properties && typeof raw.properties === 'object') {
		const key = ['assetIds', 'assetId', 'materials'].find(item => raw.properties[item]);
		if (key && typeof raw.properties[key] === 'object') {
			return { ...raw.properties[key], required: raw.properties[key].required ?? requiredField(raw, key) };
		}
	}
	if (Array.isArray(raw.slots)) {
		return resolveMaterialSlots(raw);
	}
	return raw;
}

function resolveMaterialSlots(raw: Record<string, any>): Record<string, any> {
	const slots = Array.isArray(raw.slots) ? raw.slots : [];
	const requiredSlots = slots.filter(item => item?.required).length;
	const slotMax = slots.reduce((sum, item) => sum + (materialCount(item?.max ?? item?.maxItems ?? item?.maxCount ?? item?.count) || 1), 0);
	return {
		...raw,
		required: Boolean(raw.required) || requiredSlots > 0,
		min: materialCount(raw.min ?? raw.minItems ?? raw.minCount) || requiredSlots,
		max: materialCount(raw.max ?? raw.maxItems ?? raw.maxCount) || slotMax,
	};
}

function requiredField(raw: any, key: string) {
	return Array.isArray(raw?.required) && raw.required.includes(key);
}

function materialCount(value: any) {
	const count = Number(value || 0);
	if (!Number.isFinite(count) || count <= 0) return 0;
	return Math.floor(count);
}

function templateNeedsImage(card: TemplateCard) {
	const requirement = parseTemplateMaterialSchema(card);
	return requirement.required || requirement.min > 0;
}

function goTemplateGenerate(card: TemplateCard, taskId = 0, images: ChosenImage[] = []) {
	const type = templateTaskType(card);
	const prompt = templatePrompt(card, images);
	const taskQuery = taskId > 0 ? `&taskId=${taskId}` : '';
	const toolQuery = card.key ? `&toolCode=${encodeURIComponent(`template:${card.key}`)}` : '';
	uni.navigateTo({
		url: `/pages/generate/generate?type=${type}${taskQuery}${toolQuery}${buildAssetQuery(images)}&prompt=${encodeURIComponent(prompt)}`,
	});
}

function chooseTemplateAssets(card: TemplateCard) {
	const requirement = parseTemplateMaterialSchema(card);
	const count = requirement.max > 0 ? Math.min(requirement.max, 9) : 3;
	uni.chooseImage({
		count,
		sizeType: ['compressed'],
		sourceType: ['album', 'camera'],
		success: async (res) => {
			const images = resolveChosenImages(res, `${card.key || 'template'}-asset.jpg`);
			if (!images.length) {
				uni.showToast({ title: '图片读取失败，请重试', icon: 'none' });
				return;
			}
			if (images.length < requirement.min) {
				uni.showToast({ title: `至少选择${requirement.min}张${requirement.label}`, icon: 'none' });
				return;
			}
			await submitTemplateWithAssets(card, images);
		},
	});
}

async function submitTemplateWithAssets(card: TemplateCard, images: ChosenImage[]) {
	if (!card.key) {
		goTemplateGenerate(card, 0, images);
		return;
	}
	const defaultPrompt = keyword.value.trim() || templateTitle(card);
	try {
		uni.showLoading({ title: '素材上传中...' });
		const assetIds = await uploadTemplateAssets(card, images);
		const { taskId } = await apiUseTemplate(card.key, { prompt: defaultPrompt, assetIds });
		uni.hideLoading();
		goTemplateGenerate(card, taskId, images);
	} catch (e) {
		uni.hideLoading();
		goTemplateGenerate(card, 0, images);
	}
}

async function uploadTemplateAssets(card: TemplateCard, images: ChosenImage[]) {
	const ids: number[] = [];
	for (let index = 0; index < images.length; index += 1) {
		const image = images[index];
		const upload = await uploadAssetFile({
			path: image.path,
			name: image.name || `${card.key || 'template'}-${index + 1}.jpg`,
			assetType: 'image',
			mimeType: 'image/jpeg',
			sizeBytes: image.size || undefined,
		});
		const asset = await apiCompleteUpload({
			assetType: 'image',
			url: upload.url,
			title: image.name || `${templateTitle(card)}参考图${index + 1}`,
			mimeType: upload.mimeType || 'image/jpeg',
			sizeBytes: upload.sizeBytes || image.size || undefined,
		});
		ids.push(asset.id);
	}
	return ids;
}

function openTemplateDetail(card: TemplateCard) {
	try {
		uni.setStorageSync('templateDetail:selected', card);
	} catch (e) {}
	const key = encodeURIComponent(card.key || templateTitle(card));
	uni.navigateTo({ url: `/pages/template/detail?key=${key}` });
}

async function useTemplate(card: TemplateCard) {
	if (templateNeedsImage(card)) {
		chooseTemplateAssets(card);
		return;
	}
	if (!card.key) {
		goTemplateGenerate(card);
		return;
	}
	const defaultPrompt = keyword.value.trim() || templateTitle(card);
	try {
		uni.showLoading({ title: '创建中...' });
		const { taskId } = await apiUseTemplate(card.key, { prompt: defaultPrompt });
		uni.hideLoading();
		goTemplateGenerate(card, taskId);
	} catch (e) {
		uni.hideLoading();
		goTemplateGenerate(card);
	}
}
</script>

<template>
	<scroll-view class="templates" :style="pageStyle" :scroll-y="!sheetOpen" enhanced :show-scrollbar="false" :scroll-anchoring="true">
		<xcx-search-bar
			v-model="keyword"
			placeholder="直播封面"
			:static-mode="sheetOpen"
			show-camera
			camera-fallback-name="template-camera.jpg"
			@search="searchTemplates"
			@take="openCameraSearch"
		/>

		<scroll-view class="tabs" scroll-x :show-scrollbar="false">
			<view
				v-for="tab in tabs"
				:key="tab.code || 'all'"
				class="tab"
				:class="{ active: activeCategory === tab.code }"
				@click="activeCategory = tab.code"
			>
				<text class="tab-text">{{ tab.name }}</text>
			</view>
		</scroll-view>

		<view class="filters">
			<view v-for="item in filters" :key="item" class="filter" :class="{ active: item === activeFilter && filterTouched }" @click="selectFilter(item)">
				<text class="filter-text">{{ item }}</text>
				<view class="filter-arrow"></view>
			</view>
			<view class="sort" :class="{ active: sortSelected }" @click="toggleSort">
				<text class="filter-text">综合排序</text>
				<view class="filter-arrow"></view>
			</view>
		</view>

		<view class="waterfall">
			<view v-for="(column, columnIndex) in templateColumns" :key="`column-${columnIndex}`" class="waterfall-column">
				<view v-for="card in column" :key="card.key || card.title" class="tpl-card" :class="[card.tone, card.variant]" @click="openTemplateDetail(card)">
					<view v-if="card.free" class="free-tag"><text>免费</text></view>
					<view v-if="card.vipOnly" class="vip-tag"><text>VIP</text></view>
					<view class="brand-dot"></view>
					<text class="card-title">{{ card.title }}</text>
					<view class="card-art">
						<view class="art a"></view>
						<view class="art b"></view>
						<view class="art c"></view>
						<view class="art d"></view>
					</view>
				</view>
			</view>
		</view>
		<xcx-empty-state
			v-if="!loading && !displayTemplates.length"
			class="template-empty"
			title="没有找到相关模板"
			description="换个关键词或清空筛选，继续浏览推荐模板"
			action-text="查看全部模板"
			@action="resetTemplateSearch"
		/>
		<view class="tab-space"></view>
	</scroll-view>

	<xcx-bottom-sheet :show="showFilterSheet" panel-class="filter-sheet" height="890rpx" :show-handle="false" :z-index="999" @close="closeFilterSheet">
		<template #head>
			<view class="sheet-head">
				<text class="sheet-title">{{ activeFilterSheetTitle }}</text>
				<view class="sheet-close" @tap.stop="closeFilterSheet" @touchend.stop.prevent="closeFilterSheet"><xcx-close-icon /></view>
			</view>
		</template>
		<scroll-view class="filter-sheet-tabs" scroll-x :show-scrollbar="false">
			<view
				v-for="tab in filterSheetTabs"
				:key="tab"
				class="filter-sheet-tab"
				:class="{ active: activeFilterSheet === tab }"
				@click="activeFilterSheet = tab"
			>
				<text>{{ tab }}</text>
			</view>
		</scroll-view>
		<view class="filter-option-list">
			<view
				v-for="option in activeFilterOptions"
				:key="`${activeFilterSheet}-${option.label}`"
				class="filter-option"
				:class="{ active: selectedFilterOptionLabel === option.label }"
				@click="chooseFilterOption(option)"
			>
				<view class="filter-option-copy">
					<text class="filter-option-title">{{ option.label }}</text>
					<text class="filter-option-desc">{{ option.desc }}</text>
				</view>
				<view class="filter-option-radio"></view>
			</view>
		</view>
		<view class="filter-sheet-actions">
			<button class="filter-reset" @click="resetTemplateFilters">重置</button>
			<button class="filter-done" @tap.stop="closeFilterSheet" @touchend.stop.prevent="closeFilterSheet">完成</button>
		</view>
	</xcx-bottom-sheet>

	<xcx-tabbar v-if="!sheetOpen" active="templates" />
</template>

<style lang="scss" scoped>
.templates {
	width: 100%;
	height: 100vh;
	background: #fff;
	padding: calc(20rpx + var(--status-bar-height)) 22rpx 0;
	box-sizing: border-box;
}

.tabs {
	margin-top: 34rpx;
	white-space: nowrap;
}

.tab {
	position: relative;
	display: inline-flex;
	height: 62rpx;
	align-items: center;
	margin-right: 52rpx;
}

.tab-text {
	font-size: 31rpx;
	color: #8f9198;
}

.tab.active .tab-text {
	color: #20242b;
	font-weight: 700;
}

.tab:nth-child(2) .tab-text {
	color: #d0a073;
}

.tab.active:nth-child(2) .tab-text {
	color: #20242b;
}

.tab.active::after {
	content: '';
	position: absolute;
	left: 4rpx;
	right: 4rpx;
	bottom: 0;
	height: 5rpx;
	border-radius: 999rpx;
	background: #20242b;
}

.filters {
	margin-top: 20rpx;
	height: 44rpx;
	display: flex;
	align-items: center;
}

.filter {
	display: flex;
	align-items: center;
	margin-right: 34rpx;
}

.filter-text {
	font-size: 24rpx;
	color: #9a9ca3;
}

.filter.active .filter-text,
.sort.active .filter-text {
	color: #20242b;
	font-weight: 800;
}

.filter.active .filter-arrow,
.sort.active .filter-arrow {
	border-color: #20242b;
}

.filter-arrow {
	margin-left: 8rpx;
	width: 10rpx;
	height: 10rpx;
	border-right: 3rpx solid #9a9ca3;
	border-bottom: 3rpx solid #9a9ca3;
	transform: rotate(45deg);
	box-sizing: border-box;
	margin-top: -4rpx;
	flex-shrink: 0;
}

.sort {
	margin-left: auto;
	display: flex;
	align-items: center;
}

.waterfall {
	margin-top: 22rpx;
	display: flex;
	align-items: flex-start;
	gap: 14rpx;
}

.waterfall-column {
	flex: 1;
	min-width: 0;
	display: flex;
	flex-direction: column;
	gap: 14rpx;
}

.tpl-card {
	position: relative;
	width: 100%;
	min-height: 308rpx;
	border-radius: 14rpx;
	overflow: hidden;
	padding: 22rpx 14rpx;
	box-sizing: border-box;
	border: 2rpx solid #eceef3;
	box-shadow: 0 8rpx 18rpx rgba(32, 36, 43, 0.035);
}

.tpl-card:nth-child(3n + 2) {
	min-height: 436rpx;
}

.tpl-card:nth-child(3n) {
	min-height: 362rpx;
}

.paper {
	background: linear-gradient(135deg, #fff, #f7f7f2);
}

.sky {
	background: linear-gradient(180deg, #dff4ff, #ffffff);
}

.pink {
	background: #f7a9d1;
}

.white {
	background: #fff;
}

.blue {
	background: linear-gradient(180deg, #9bd1ff, #447dec);
}

.cyan {
	background: linear-gradient(180deg, #2ba7f4, #8fe7ff);
}

.green {
	background: #a7be54;
}

.red {
	background: linear-gradient(180deg, #b80b0d, #e32122);
}

.track {
	background: linear-gradient(135deg, #1a6a4b, #4fa1d8);
}

.brand-dot {
	position: absolute;
	left: 16rpx;
	top: 16rpx;
	width: 18rpx;
	height: 18rpx;
	border-radius: 50%;
	background: rgba(0, 0, 0, 0.12);
	z-index: 3;
}

.card-title {
	position: relative;
	z-index: 2;
	display: block;
	white-space: pre-line;
	font-size: 28rpx;
	line-height: 1.25;
	font-weight: 900;
	color: #4a2b2b;
}

.bold .card-title {
	font-size: 40rpx;
	color: #4c1c18;
}

.poem .card-title {
	margin-top: 74rpx;
	font-size: 28rpx;
	font-weight: 500;
	text-align: center;
	color: #598fb5;
}

.portrait .card-title {
	margin-top: 20rpx;
	font-family: serif;
	font-style: italic;
	font-size: 34rpx;
	color: #d07dae;
}

.course .card-title,
.summer .card-title {
	margin-top: 36rpx;
	font-size: 32rpx;
	color: #fff;
	text-align: center;
	text-shadow: 0 3rpx 0 rgba(0, 0, 0, 0.28);
}

.exam .card-title {
	margin-top: 40rpx;
	font-size: 42rpx;
	color: #fbe09d;
	writing-mode: vertical-rl;
}

.sport .card-title {
	margin-top: 60rpx;
	font-size: 36rpx;
	color: #fff36a;
	transform: rotate(-8deg);
}

.photo .card-title {
	position: absolute;
	left: 18rpx;
	bottom: 24rpx;
	font-size: 26rpx;
	color: #fff;
	background: rgba(255, 255, 255, 0.9);
	color: #6a7930;
	padding: 8rpx 12rpx;
	border-radius: 8rpx;
	transform: rotate(-7deg);
}

.card-art {
	position: absolute;
	left: 0;
	right: 0;
	bottom: 0;
	height: 52%;
	pointer-events: none;
}

.art {
	position: absolute;
	border-radius: 12rpx;
	background: rgba(255, 255, 255, 0.52);
}

.art.a {
	left: 22rpx;
	bottom: 22rpx;
	width: 92rpx;
	height: 112rpx;
}

.art.b {
	right: 18rpx;
	bottom: 42rpx;
	width: 62rpx;
	height: 62rpx;
	border-radius: 50%;
}

.art.c {
	right: 34rpx;
	bottom: 112rpx;
	width: 34rpx;
	height: 34rpx;
}

.art.d {
	display: none;
}

.tpl-card::before,
.tpl-card::after,
.art::before,
.art::after {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.note {
	background:
		radial-gradient(circle at 18% 14%, #f4c94b 0 19rpx, transparent 20rpx),
		repeating-linear-gradient(0deg, transparent 0 26rpx, rgba(210, 215, 220, 0.28) 26rpx 28rpx),
		linear-gradient(135deg, #fff, #f8f8f3);
}

.note::before {
	left: 18rpx;
	top: 18rpx;
	width: 38rpx;
	height: 38rpx;
	border-radius: 50%;
	background: #f0c23d;
	box-shadow:
		-8rpx -4rpx 0 -3rpx #8d6b16,
		8rpx -4rpx 0 -3rpx #8d6b16,
		0 7rpx 0 -5rpx #8d6b16;
	z-index: 2;
}

.note::after {
	left: 54rpx;
	top: 20rpx;
	width: 7rpx;
	height: 44rpx;
	border-radius: 5rpx;
	background: #5aa6a0;
	transform: rotate(4deg);
	z-index: 2;
}

.note .card-title {
	margin-top: 48rpx;
	font-size: 31rpx;
	line-height: 1.18;
	color: #d06b9a;
	text-shadow: 0 2rpx 0 rgba(255, 255, 255, 0.72);
}

.note .brand-dot {
	left: 48rpx;
	top: 18rpx;
	width: 8rpx;
	height: 48rpx;
	border-radius: 5rpx;
	background: #2f9f9a;
	transform: rotate(3deg);
}

.note .art.a {
	left: 28rpx;
	bottom: 28rpx;
	width: 70rpx;
	height: 82rpx;
	border: 2rpx solid rgba(220, 223, 228, 0.82);
	background:
		repeating-linear-gradient(0deg, transparent 0 16rpx, rgba(130, 150, 170, 0.16) 16rpx 18rpx),
		linear-gradient(180deg, rgba(255, 255, 255, 0.92), rgba(244, 244, 237, 0.74));
	transform: rotate(-6deg);
}

.note .art.a::after {
	right: 5rpx;
	bottom: 7rpx;
	width: 26rpx;
	height: 20rpx;
	border-radius: 50%;
	background: #e8bed3;
}

.note .art.b {
	right: 22rpx;
	bottom: 48rpx;
	width: 72rpx;
	height: 72rpx;
	border-radius: 50%;
	background:
		radial-gradient(circle at 48% 35%, #f2c3a0 0 15rpx, transparent 16rpx),
		linear-gradient(180deg, #f1e7d8 0 42rpx, #fff 43rpx);
	box-shadow: 0 0 0 8rpx rgba(255, 255, 255, 0.42);
}

.note .art.c {
	display: block;
	left: 35rpx;
	right: auto;
	bottom: 130rpx;
	width: 96rpx;
	height: 12rpx;
	border-radius: 9rpx;
	background: rgba(240, 201, 75, 0.72);
	transform: rotate(-4deg);
}

.poem {
	background:
		radial-gradient(circle at 52% 18%, rgba(255, 255, 255, .88) 0 38rpx, transparent 39rpx),
		linear-gradient(180deg, rgba(255,255,255,.75), transparent 32%),
		repeating-linear-gradient(0deg, transparent 0 32rpx, rgba(255,255,255,.45) 32rpx 34rpx),
		linear-gradient(180deg, #dff4ff, #fff);
}

.poem::before,
.poem::after {
	left: 46rpx;
	right: 46rpx;
	height: 5rpx;
	border-radius: 5rpx;
	background: rgba(83, 155, 190, 0.34);
}

.poem::before {
	top: 134rpx;
	box-shadow: 0 30rpx 0 rgba(83, 155, 190, 0.25), 18rpx 60rpx 0 -1rpx rgba(83, 155, 190, 0.22);
}

.poem::after {
	top: 254rpx;
	background: rgba(255, 255, 255, 0.7);
	box-shadow: 0 18rpx 0 rgba(255, 255, 255, 0.58), 0 36rpx 0 rgba(255, 255, 255, 0.42);
}

.poem .art.a {
	left: 0;
	right: 0;
	bottom: 0;
	width: auto;
	height: 118rpx;
	border-radius: 0;
	background: linear-gradient(180deg, rgba(91, 173, 207, 0.25), rgba(60, 145, 184, 0.42));
}

.poem .art.b,
.poem .art.c {
	left: 36rpx;
	right: 36rpx;
	width: auto;
	height: 4rpx;
	border-radius: 4rpx;
	background: rgba(78, 153, 188, 0.46);
}
.poem .art.b { bottom: 128rpx; }
.poem .art.c { bottom: 148rpx; }

.poem .art.d {
	display: block;
	left: 24rpx;
	right: 24rpx;
	bottom: 34rpx;
	width: auto;
	height: 56rpx;
	border-radius: 50%;
	background: rgba(255, 255, 255, 0.52);
	box-shadow: 0 16rpx 0 -8rpx rgba(66, 153, 190, 0.3);
}

.bold {
	background:
		radial-gradient(circle at 86% 78%, rgba(255, 238, 121, 0.72) 0 42rpx, transparent 43rpx),
		linear-gradient(180deg, #f7a9d1 0%, #f5acd4 100%);
}

.bold::before {
	right: 24rpx;
	bottom: 32rpx;
	width: 54rpx;
	height: 54rpx;
	border-radius: 50%;
	background: #ffe061;
	box-shadow:
		-12rpx -12rpx 0 -9rpx #3a2a28,
		12rpx -12rpx 0 -9rpx #3a2a28,
		0 11rpx 0 -8rpx #3a2a28;
	z-index: 1;
}

.bold::after {
	left: 22rpx;
	top: 26rpx;
	width: 42rpx;
	height: 12rpx;
	border-radius: 10rpx;
	background: rgba(255, 255, 255, 0.58);
	box-shadow: 0 22rpx 0 rgba(255, 255, 255, 0.38), 0 44rpx 0 rgba(255, 255, 255, 0.26);
}

.bold .card-title {
	margin-top: 34rpx;
	font-size: 42rpx;
	line-height: 1.12;
	color: #4d151b;
}

.bold .art.a {
	left: 32rpx;
	bottom: 38rpx;
	width: 92rpx;
	height: 84rpx;
	border-radius: 20rpx;
	background: rgba(255, 255, 255, 0.5);
}

.bold .art.b {
	right: 24rpx;
	bottom: 34rpx;
	width: 74rpx;
	height: 74rpx;
	border-radius: 50%;
	background: #f7cf27;
	box-shadow: 0 0 0 8rpx rgba(255,255,255,.55);
}

.bold .art.c {
	display: block;
	left: 20rpx;
	right: auto;
	bottom: 24rpx;
	width: 86rpx;
	height: 14rpx;
	border-radius: 10rpx;
	background: rgba(255, 255, 255, 0.72);
	box-shadow: 0 24rpx 0 rgba(255, 255, 255, 0.55);
}

.portrait {
	background:
		radial-gradient(circle at 50% 64%, rgba(241, 190, 212, .58), transparent 33%),
		linear-gradient(180deg, #fff, #fbedf2);
}

.portrait::before {
	left: 25rpx;
	top: 34rpx;
	width: 98rpx;
	height: 34rpx;
	border-top: 4rpx solid rgba(216, 130, 170, 0.68);
	border-bottom: 4rpx solid rgba(216, 130, 170, 0.36);
	border-radius: 50%;
	transform: rotate(-8deg);
}

.portrait::after {
	right: 20rpx;
	bottom: 26rpx;
	width: 48rpx;
	height: 48rpx;
	border-radius: 50%;
	background:
		radial-gradient(circle at 50% 50%, #f6c1ce 0 11rpx, transparent 12rpx),
		radial-gradient(circle at 30% 28%, #f0a7b9 0 8rpx, transparent 9rpx),
		radial-gradient(circle at 72% 30%, #f0a7b9 0 8rpx, transparent 9rpx),
		radial-gradient(circle at 28% 72%, #f0a7b9 0 8rpx, transparent 9rpx),
		radial-gradient(circle at 72% 72%, #f0a7b9 0 8rpx, transparent 9rpx);
}

.portrait .art.a {
	left: 52rpx;
	bottom: 30rpx;
	width: 104rpx;
	height: 170rpx;
	border-radius: 52rpx 52rpx 18rpx 18rpx;
	background: radial-gradient(circle at 50% 38rpx, #f1c4a4 0 34rpx, transparent 36rpx),
		linear-gradient(180deg, transparent 0 78rpx, #f6e1ed 79rpx);
}

.portrait .art.b {
	left: 42rpx;
	bottom: 132rpx;
	width: 124rpx;
	height: 54rpx;
	border-radius: 30rpx 30rpx 12rpx 12rpx;
	background: #2f2424;
}

.portrait .art.c {
	display: block;
	left: 24rpx;
	right: auto;
	bottom: 26rpx;
	width: 56rpx;
	height: 80rpx;
	border-radius: 12rpx;
	background:
		repeating-linear-gradient(0deg, transparent 0 13rpx, rgba(196, 126, 166, 0.26) 13rpx 16rpx),
		linear-gradient(180deg, #fff, #f7dfea);
	transform: rotate(-6deg);
}

.course {
	background:
		radial-gradient(circle at 16% 20%, #ffde4f 0 24rpx, transparent 25rpx),
		linear-gradient(180deg, #79c2ff 0%, #3f8df4 40%, #3476e5 100%);
}

.course::before {
	left: 15rpx;
	top: 16rpx;
	width: 58rpx;
	height: 30rpx;
	border-radius: 0 0 18rpx 18rpx;
	background: rgba(255, 233, 76, 0.95);
	box-shadow: 62rpx 0 0 -8rpx rgba(255, 255, 255, 0.82);
}

.course::after {
	right: 20rpx;
	bottom: 28rpx;
	width: 50rpx;
	height: 50rpx;
	border: 6rpx solid #fff;
	border-radius: 6rpx;
	background:
		linear-gradient(90deg, #25304a 0 8rpx, transparent 9rpx),
		linear-gradient(0deg, #25304a 0 8rpx, transparent 9rpx);
	opacity: 0.9;
}

.course .card-title {
	margin-top: 54rpx;
	font-size: 32rpx;
	line-height: 1.12;
	color: #ffe84e;
	text-align: center;
	text-shadow: 0 5rpx 0 rgba(31, 74, 163, 0.46);
	background: rgba(255, 137, 46, 0.92);
	border-radius: 12rpx;
	padding: 8rpx 4rpx;
}

.course .art.a,
.summer .art.a {
	left: 16rpx;
	bottom: 18rpx;
	width: 188rpx;
	height: 74rpx;
	background: rgba(255, 255, 255, 0.68);
}

.course .art.a {
	border-radius: 16rpx;
	background:
		linear-gradient(90deg, #ffcc36 0 42%, #2c75df 43% 100%);
	box-shadow: inset 0 -18rpx 0 rgba(255, 255, 255, 0.5);
}

.course .art.a::before {
	left: 18rpx;
	bottom: 18rpx;
	width: 22rpx;
	height: 22rpx;
	border-radius: 50%;
	background: #23304a;
	box-shadow: 104rpx 0 0 #23304a;
}

.course .art.b {
	right: 18rpx;
	bottom: 18rpx;
	width: 52rpx;
	height: 52rpx;
	border-radius: 50%;
	background: #ffd94a;
}

.course .art.c {
	display: block;
	left: 36rpx;
	right: 36rpx;
	bottom: 124rpx;
	width: auto;
	height: 11rpx;
	border-radius: 8rpx;
	background: rgba(255, 255, 255, 0.7);
	box-shadow: 0 22rpx 0 rgba(255, 255, 255, 0.54), 0 44rpx 0 rgba(255, 255, 255, 0.42);
}

.summer {
	background:
		radial-gradient(circle at 86% 18%, rgba(255, 232, 67, 0.88) 0 34rpx, transparent 35rpx),
		linear-gradient(180deg, #25a8f5 0 30%, #f6df38 31% 100%);
}

.summer::before {
	left: 16rpx;
	bottom: 22rpx;
	width: 56rpx;
	height: 56rpx;
	border-radius: 50%;
	background: #ff9c35;
	box-shadow: 18rpx 16rpx 0 -10rpx #112a34, 38rpx 6rpx 0 -14rpx #112a34;
}

.summer::after {
	right: 14rpx;
	top: 22rpx;
	width: 34rpx;
	height: 34rpx;
	border-radius: 50%;
	background: rgba(255, 255, 255, 0.78);
	box-shadow: -26rpx 14rpx 0 -8rpx rgba(255, 255, 255, 0.66), -52rpx 2rpx 0 -12rpx rgba(255, 255, 255, 0.56);
}

.summer .card-title {
	margin-top: 42rpx;
	font-size: 42rpx;
	line-height: 1.05;
	color: #fff;
	text-align: center;
	text-shadow: 0 4rpx 0 rgba(0, 83, 170, .38);
}

.summer .art.b {
	right: 20rpx;
	bottom: 20rpx;
	width: 72rpx;
	height: 112rpx;
	border-radius: 36rpx 36rpx 12rpx 12rpx;
	background: radial-gradient(circle at 50% 25rpx, #f0c49e 0 23rpx, transparent 24rpx),
		linear-gradient(180deg, transparent 0 58rpx, #51a2ee 59rpx);
}

.summer .art.c {
	display: block;
	left: 26rpx;
	right: 26rpx;
	bottom: 100rpx;
	width: auto;
	height: 14rpx;
	border-radius: 10rpx;
	background: rgba(255, 255, 255, 0.82);
	box-shadow: 0 25rpx 0 rgba(255, 255, 255, 0.58), 0 50rpx 0 rgba(255, 255, 255, 0.42);
}

.photo {
	background: linear-gradient(180deg, #8faa41, #cddc83);
}

.photo .art.a {
	left: 20rpx;
	bottom: 26rpx;
	width: 146rpx;
	height: 110rpx;
	transform: rotate(-8deg);
	background: linear-gradient(180deg, #fff, #f5f3e7);
}

.photo .art.b {
	left: 48rpx;
	bottom: 70rpx;
	width: 104rpx;
	height: 78rpx;
	border-radius: 8rpx;
	background: linear-gradient(135deg, #e7d5b6, #f8f6ef);
}

.photo .art.c {
	right: 18rpx;
	bottom: 20rpx;
	width: 64rpx;
	height: 64rpx;
	border-radius: 50%;
	background: radial-gradient(circle, #fff 0 18rpx, #f5da4e 19rpx 29rpx, #fff 30rpx);
}

.exam {
	background: linear-gradient(180deg, #b80b0d, #e32222);
}

.exam .art.a {
	left: 26rpx;
	right: 26rpx;
	bottom: 32rpx;
	width: auto;
	height: 178rpx;
	background: linear-gradient(180deg, #fbd56c, #cb1e12);
	border-radius: 10rpx;
}

.exam .art.b {
	left: 60rpx;
	bottom: 198rpx;
	width: 110rpx;
	height: 10rpx;
	border-radius: 10rpx;
	background: #fbd56c;
}

.sport {
	background: linear-gradient(135deg, #1d704e, #4fa1d8);
}

.sport .art.a {
	left: 28rpx;
	bottom: 34rpx;
	width: 144rpx;
	height: 160rpx;
	background: linear-gradient(180deg, #73c2df, #f5cc9e);
	transform: rotate(-5deg);
}

.sport .art.b {
	right: 26rpx;
	bottom: 48rpx;
	width: 72rpx;
	height: 72rpx;
	border-radius: 50%;
	background: #fff36a;
}

.free-tag {
	position: absolute;
	left: 12rpx;
	top: 12rpx;
	z-index: 4;
	padding: 6rpx 14rpx;
	border-radius: 10rpx;
	background: rgba(0, 0, 0, 0.62);
}

.free-tag text {
	font-size: 20rpx;
	color: #fff;
}

.vip-tag {
	position: absolute;
	right: 12rpx;
	top: 12rpx;
	z-index: 4;
	padding: 6rpx 14rpx;
	border-radius: 10rpx;
	background: rgba(208, 160, 115, 0.9);
}

.vip-tag text {
	font-size: 20rpx;
	font-weight: 700;
	color: #fff;
}

.tab-space {
	height: 210rpx;
}

.filter-sheet {
	height: 890rpx;
	padding-left: 32rpx;
	padding-right: 32rpx;
}

.sheet-head {
	position: relative;
	height: 104rpx;
	display: flex;
	align-items: center;
	justify-content: flex-start;
}

.sheet-title {
	font-size: 34rpx;
	font-weight: 900;
	color: #20242b;
}

.sheet-close {
	position: absolute;
	right: 0;
	top: 25rpx;
	width: 58rpx;
	height: 58rpx;
	border-radius: 50%;
	background: #f5f6fa;
	display: flex;
	align-items: center;
	justify-content: center;
	color: #20242b;
}

.filter-sheet-tabs {
	height: 76rpx;
	white-space: nowrap;
	border-bottom: 2rpx solid #f0f1f4;
}

.filter-sheet-tab {
	position: relative;
	display: inline-flex;
	align-items: center;
	justify-content: center;
	height: 76rpx;
	margin-right: 48rpx;
}

.filter-sheet-tab text {
	font-size: 28rpx;
	font-weight: 700;
	color: #8f949d;
}

.filter-sheet-tab.active text {
	color: #20242b;
	font-weight: 900;
}

.filter-sheet-tab.active::after {
	content: '';
	position: absolute;
	left: 50%;
	bottom: 0;
	width: 54rpx;
	height: 7rpx;
	border-radius: 4rpx;
	background: #20242b;
	transform: translateX(-50%);
}

.filter-option-list {
	padding-top: 24rpx;
	display: flex;
	flex-direction: column;
	gap: 16rpx;
}

.filter-option {
	min-height: 116rpx;
	border-radius: 24rpx;
	background: #f8f9fc;
	border: 3rpx solid transparent;
	padding: 20rpx 80rpx 20rpx 24rpx;
	box-sizing: border-box;
	position: relative;
	display: flex;
	align-items: center;
}

.filter-option.active {
	background: #fff;
	border-color: #6258ff;
	box-shadow: 0 10rpx 24rpx rgba(98, 88, 255, 0.1);
}

.filter-option-copy {
	display: flex;
	flex-direction: column;
	min-width: 0;
}

.filter-option-title {
	font-size: 29rpx;
	font-weight: 900;
	color: #20242b;
}

.filter-option-desc {
	margin-top: 10rpx;
	font-size: 23rpx;
	line-height: 31rpx;
	color: #858b95;
}

.filter-option-radio {
	position: absolute;
	right: 24rpx;
	top: 50%;
	width: 40rpx;
	height: 40rpx;
	border-radius: 50%;
	border: 4rpx solid #c9ced7;
	box-sizing: border-box;
	transform: translateY(-50%);
}

.filter-option.active .filter-option-radio {
	border-color: #6258ff;
	background: #6258ff;
}

.filter-option.active .filter-option-radio::after {
	content: '';
	position: absolute;
	left: 11rpx;
	top: 7rpx;
	width: 12rpx;
	height: 20rpx;
	border-right: 5rpx solid #fff;
	border-bottom: 5rpx solid #fff;
	transform: rotate(45deg);
	box-sizing: border-box;
}

.filter-sheet-actions {
	position: absolute;
	left: 32rpx;
	right: 32rpx;
	bottom: calc(30rpx + env(safe-area-inset-bottom));
	display: flex;
	align-items: center;
	gap: 18rpx;
}

.filter-reset,
.filter-done {
	height: 88rpx;
	line-height: 88rpx;
	border-radius: 24rpx;
	border: 0;
	font-size: 30rpx;
	font-weight: 900;
}

.filter-reset {
	width: 178rpx;
	background: #f3f4f8;
	color: #20242b;
}

.filter-done {
	flex: 1;
	background: #6258ff;
	color: #fff;
}

.filter-reset::after,
.filter-done::after {
	border: 0;
}

</style>
