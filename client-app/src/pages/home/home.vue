<script setup lang="ts">
import { computed, ref } from 'vue';
import { getStatusBarStyle } from '@/utils/system';
import type { XcxChosenImage as CameraChosenImage } from '@/utils/media';
const pageStyle = getStatusBarStyle();

type TaskType = 'text_gen' | 'image_gen' | 'video_gen' | 'tts';

type FuncItem = {
	label: string;
	icon: string;
	key: string;
	type?: TaskType;
	url?: string;
	new?: boolean;
	hd?: boolean;
};

type CategoryItem = {
	label: string;
	hot?: boolean;
	subtitle: string;
	prompt: string;
	toolType: TaskType;
	toolCode: string;
	asset?: boolean;
	assetTones?: AssetTone[];
	chips: string[];
};

type AssetTone = 'dress' | 'orange' | 'green' | 'hoodie' | 'shirt' | 'model' | 'perfume' | 'video' | 'appliance' | 'shaver';
type AssetPreviewItem = {
	id: string;
	tone: AssetTone;
	label: string;
	source: 'default' | 'local' | 'preset';
	path?: string;
	prompt?: string;
};
type AssetPreset = {
	title: string;
	desc: string;
	tones: AssetTone[];
	prompt: string;
	category: string;
};
type PosterKey = 'social' | 'early' | 'toddler' | 'red' | 'price' | 'melon' | 'graduate' | 'write' | 'summer' | 'luck';

type FeedPoster = {
	key: PosterKey;
	tab: string;
	tags: string[];
	optionTags?: string[];
	weight: number;
};

type PosterAction = {
	title: string;
	prompt: string;
	type: TaskType;
	toolCode: string;
};

type CategorySheetAction = {
	label: string;
	desc: string;
	key: string;
	type?: TaskType;
	url?: string;
	tone: AssetTone;
};
type FeedSheetKey = '行业' | '用途' | '版式' | '更多' | '综合排序';
type FeedSheetOption = {
	label: string;
	desc: string;
	all?: boolean;
};
type InspirationCard = {
	title: string;
	tone: string;
	tag: string;
	category: string;
	prompt: string;
	homeTab?: string;
	assetTones?: AssetTone[];
};

const categories: CategoryItem[] = [
	{
		label: '热门', hot: true,
		subtitle: '爆款灵感一键生成',
		prompt: '输入一句话让我帮你设计',
		toolType: 'image_gen',
		toolCode: 'ai_generate',
		chips: ['AI商品图', '爆款复刻', '详情页A+'],
	},
	{
		label: '电商套图',
		subtitle: '主图/场景/卖点图自动成套',
		prompt: '生成淘宝详情长图，这是户外运动防晒衣，浅天蓝色和浅薄荷绿色两种颜色选择，品牌感干净清爽',
		toolType: 'image_gen',
		toolCode: 'commerce_set',
		asset: true,
		assetTones: ['hoodie', 'shirt', 'model'],
		chips: ['商品主图', '跨境套图', '节日促销'],
	},
	{
		label: '社交媒体',
		subtitle: '小红书/朋友圈/直播封面',
		prompt: '输入主题，我来生成社媒封面和种草文案',
		toolType: 'image_gen',
		toolCode: 'ai_generate',
		chips: ['直播封面', '小红书图文', '朋友圈海报'],
	},
	{
		label: '带货视频',
		subtitle: '无需拍摄，生成真人感短视频',
		prompt: '社媒营销视频生成，帮我生成上传5套穿搭的无口播夏日chill卡点变装视频，背景在夏日的度假场景',
		toolType: 'video_gen',
		toolCode: 'viral_video',
		asset: true,
		assetTones: ['dress', 'orange', 'green'],
		chips: ['真人感', '口播脚本', '商品种草'],
	},
	{
		label: '服饰穿戴',
		subtitle: '服装上身、模特换装、套图生成',
		prompt: '生成多套服装上身图，保持服装版型和颜色准确，模特自然站姿，背景简洁高级',
		toolType: 'image_gen',
		toolCode: 'outfit',
		asset: true,
		assetTones: ['dress', 'model', 'shirt'],
		chips: ['多件混搭', '模特库', '同场景套图'],
	},
	{
		label: '人物互动',
		subtitle: '人物合照、产品互动、氛围照',
		prompt: '上传人物和产品，生成自然互动氛围照，人物手持商品，画面真实有生活感',
		toolType: 'image_gen',
		toolCode: 'image_edit',
		asset: true,
		assetTones: ['model', 'perfume', 'video'],
		chips: ['合照互动', '手持产品', '氛围大片'],
	},
];

const funcs: FuncItem[] = [
	{ label: '电商套图', key: 'commerce_set', icon: 'cards', type: 'image_gen', url: '/pages/tool-intro/commerce-set', new: true },
	{ label: '智能抠图', key: 'cutout', icon: 'cutout', type: 'image_gen' },
	{ label: 'AI消除', key: 'ai_erase', icon: 'eraser', type: 'image_gen' },
	{ label: '画质修复', key: 'quality', icon: 'HD', url: '/pages/quality/quality', hd: true },
	{ label: '空白画布', key: 'canvas', icon: 'file', type: 'image_gen' },
	{ label: '图片编辑', key: 'image_edit', icon: 'image', type: 'image_gen' },
	{ label: '爆款视频', key: 'viral_video', icon: 'video', type: 'video_gen', new: true },
	{ label: '详情页A+', key: 'detail_a_plus', icon: 'detail', type: 'text_gen', url: '/pages/tool-intro/aplus' },
];


const inspirationCards: InspirationCard[] = [
	{
		title: '夏季办公室养生小红书图文',
		tone: 'notes',
		tag: '社媒种草',
		category: '社交媒体',
		homeTab: '推荐',
		prompt: '帮我生成夏季办公室养生小红书图文，内容围绕轻食、下午茶、久坐养生和办公室好物，排版清爽有手写标注感',
	},
	{
		title: '空气炸锅亚马逊套图',
		tone: 'appliance',
		tag: '电商套图',
		category: '电商套图',
		homeTab: '电商主图',
		assetTones: ['appliance', 'appliance'],
		prompt: '生成亚马逊套图，这是空气炸锅，品牌 LUSTRE，卖到美国，使用英文。首图要在空气炸锅旁边展示薯条和礼盒氛围，包含主图、场景图、卖点图和尺寸细节图',
	},
	{
		title: '手绘风格plog夜宵美食',
		tone: 'food',
		tag: 'PLOG海报',
		category: '社交媒体',
		homeTab: '推荐',
		prompt: '生成手绘风格 plog 夜宵美食分享图，画面有火锅、饮品、手写标注和贴纸元素，适合小红书发布',
	},
	{
		title: '电动剃须刀礼盒套图',
		tone: 'shaver',
		tag: '跨境主图',
		category: '电商套图',
		homeTab: '电商主图',
		assetTones: ['shaver', 'video', 'model'],
		prompt: '生成电动剃须刀礼盒跨境电商套图，深蓝科技感背景，突出刀头、续航、防水、礼盒包装和男士使用场景，适合亚马逊主图和详情页',
	},
];

const defaultAssetPreviewCards: AssetTone[] = ['dress', 'orange', 'green'];
const assetToneCycle: AssetTone[] = ['dress', 'orange', 'green', 'hoodie', 'shirt', 'model', 'perfume', 'video', 'appliance', 'shaver'];
const assetPresets: Record<string, AssetPreset[]> = {
	套图配方: [
		{
			title: '跨境电商套图',
			desc: '主图、细节图、卖点图统一出片',
			tones: ['hoodie', 'shirt', 'model'],
			category: '电商套图',
			prompt: '生成淘宝详情长图，这是户外运动防晒衣，浅天蓝色和浅薄荷绿色两种颜色选择，品牌感干净清爽，包含主图、卖点图、穿搭场景图和细节图',
		},
		{
			title: '社媒带货视频',
			desc: '三套穿搭素材，生成卡点短视频',
			tones: ['dress', 'orange', 'green'],
			category: '带货视频',
			prompt: '社媒营销视频生成，帮我生成上传5套穿搭的无口播夏日chill卡点变装视频，背景在夏日的度假场景，节奏轻快有真人感',
		},
		{
			title: '产品互动氛围照',
			desc: '人物、产品、场景组合成生活大片',
			tones: ['model', 'perfume', 'video'],
			category: '人物互动',
			prompt: '上传人物和产品，生成自然互动氛围照，人物手持商品，画面真实有生活感，商业质感强，适合小红书封面',
		},
	],
	模特库: [
		{
			title: '夏日度假女模',
			desc: '自然站姿、清爽户外光感',
			tones: ['dress', 'model', 'green'],
			category: '服饰穿戴',
			prompt: '生成多套服装上身图，保持服装版型和颜色准确，模特自然站姿，背景为夏日度假场景，画面干净高级',
		},
		{
			title: '通勤穿搭模特',
			desc: '适合外套、衬衫、轻商务套图',
			tones: ['shirt', 'hoodie', 'model'],
			category: '服饰穿戴',
			prompt: '生成通勤穿搭模特图，保持服装细节准确，模特姿态自然，背景简洁明亮，适合电商主图和详情页',
		},
		{
			title: '香氛手持模特',
			desc: '人物与产品自然互动',
			tones: ['model', 'perfume', 'orange'],
			category: '人物互动',
			prompt: '生成香氛产品手持模特图，人物与产品自然互动，保留产品包装识别度，背景柔和高级，适合社媒种草',
		},
	],
};

const tabs = ['推荐', '爆款视频', '小暑时节', '电商主图'];
const filters = ['行业', '用途', '版式', '更多'];
const feedSheetTabs: FeedSheetKey[] = ['行业', '用途', '版式', '更多', '综合排序'];
const assetTabs = ['最近保存', '套图配方', '模特库'];
const feedFilterOptions: Record<Exclude<FeedSheetKey, '综合排序'>, FeedSheetOption[]> = {
	行业: [
		{ label: '全部行业', desc: '恢复推荐流全部海报', all: true },
		{ label: '电商零售', desc: '商品图、价格海报、详情长图' },
		{ label: '知识教育', desc: '课程招生、考试、成长学习' },
		{ label: '生活方式', desc: '小红书、朋友圈、节气日常' },
	],
	用途: [
		{ label: '全部用途', desc: '不限使用场景', all: true },
		{ label: '直播封面', desc: '适合直播、短视频封面' },
		{ label: '带货视频', desc: '真人感口播与商品种草' },
		{ label: '招生宣传', desc: '课程海报、暑期活动' },
	],
	版式: [
		{ label: '全部版式', desc: '展示所有排版结构', all: true },
		{ label: '三列卡片', desc: '信息流海报瀑布流' },
		{ label: '竖版长图', desc: '适合详情页和图文种草' },
		{ label: '极简文字', desc: '大标题留白和手写感' },
	],
	更多: [
		{ label: '全部内容', desc: '清空更多筛选', all: true },
		{ label: '免费模板', desc: '优先展示可直接体验内容' },
		{ label: '含人物', desc: '人物、模特、互动类设计' },
		{ label: '夏日热点', desc: '小暑、暑期、毕业季主题' },
	],
};
const sortOptions: FeedSheetOption[] = [
	{ label: '综合排序', desc: '按原型推荐热度展示', all: true },
	{ label: '热度优先', desc: '优先展示转化和点击更高的海报' },
	{ label: '最新发布', desc: '优先查看新主题和新玩法' },
	{ label: '收藏最多', desc: '优先展示高收藏模板' },
];
const defaultSelectedFilterOptions = () => ({
	行业: '全部行业',
	用途: '全部用途',
	版式: '全部版式',
	更多: '全部内容',
});
const feedPosters: FeedPoster[] = [
	{ key: 'social', tab: '爆款视频', tags: ['行业', '用途'], optionTags: ['电商零售', '直播封面', '带货视频', '三列卡片', '含人物'], weight: 100 },
	{ key: 'early', tab: '推荐', tags: ['用途', '版式'], optionTags: ['生活方式', '极简文字'], weight: 96 },
	{ key: 'toddler', tab: '推荐', tags: ['用途', '版式'], optionTags: ['知识教育', '极简文字'], weight: 94 },
	{ key: 'red', tab: '电商主图', tags: ['行业', '用途'], optionTags: ['电商零售', '免费模板', '竖版长图'], weight: 90 },
	{ key: 'price', tab: '电商主图', tags: ['行业', '更多'], optionTags: ['电商零售', '免费模板', '三列卡片'], weight: 86 },
	{ key: 'melon', tab: '爆款视频', tags: ['用途', '更多'], optionTags: ['生活方式', '直播封面', '夏日热点'], weight: 82 },
	{ key: 'graduate', tab: '小暑时节', tags: ['版式', '更多'], optionTags: ['生活方式', '竖版长图', '夏日热点'], weight: 78 },
	{ key: 'write', tab: '推荐', tags: ['版式'], optionTags: ['知识教育', '极简文字'], weight: 74 },
	{ key: 'summer', tab: '小暑时节', tags: ['行业', '用途', '更多'], optionTags: ['知识教育', '招生宣传', '夏日热点', '竖版长图'], weight: 70 },
	{ key: 'luck', tab: '电商主图', tags: ['行业', '版式'], optionTags: ['电商零售', '三列卡片'], weight: 66 },
];
const posterActions: Record<PosterKey, PosterAction> = {
	social: {
		title: '社媒带货视频',
		type: 'video_gen',
		toolCode: 'viral_video',
		prompt: '生成真人感社媒带货短视频，参考口播封面构图，突出商品卖点、人物亲和力和强转化标题',
	},
	early: {
		title: '早起动力海报',
		type: 'image_gen',
		toolCode: 'ai_generate',
		prompt: '生成一张粉色手写风励志海报，主题是早起的动力是什么，字体醒目，留白干净，适合社交媒体发布',
	},
	toddler: {
		title: '育儿知识封面',
		type: 'image_gen',
		toolCode: 'ai_generate',
		prompt: '生成一张育儿知识封面，一岁九个月宝宝会说话了吗，纸张纹理背景，儿童插画风格，标题清晰可读',
	},
	red: {
		title: '喜报战绩海报',
		type: 'image_gen',
		toolCode: 'ai_generate',
		prompt: '生成红金喜报海报，突出700人成绩播报，包含榜单感卷轴、二维码位置和免费标签，适合社群营销',
	},
	price: {
		title: '价格促销海报',
		type: 'image_gen',
		toolCode: 'commerce_set',
		prompt: '生成红色惊喜播报促销海报，突出价格189，包含任选三样提示，整体电商促销氛围强',
	},
	melon: {
		title: '热点吃瓜封面',
		type: 'image_gen',
		toolCode: 'ai_generate',
		prompt: '生成热点吃瓜风格社媒封面，文案为为什么今天这么多瓜好热闹啊，画面轻松有趣，适合内容号',
	},
	graduate: {
		title: '毕业季海报',
		type: 'image_gen',
		toolCode: 'ai_generate',
		prompt: '生成盛夏序章毕业季海报，渐变天空背景，文案温柔，适合2026毕业纪念和朋友圈发布',
	},
	write: {
		title: '上岸经验封面',
		type: 'image_gen',
		toolCode: 'ai_generate',
		prompt: '生成备考经验封面，主题是怎么在短期内上岸编制，手写感标题、黄色重点划线、极简白底',
	},
	summer: {
		title: '暑期招生长图',
		type: 'image_gen',
		toolCode: 'commerce_set',
		prompt: '生成少儿美术暑假招生海报，亮绿色夏日色彩，包含课程日期、优惠券、二维码和儿童插画元素',
	},
	luck: {
		title: '好运签套组海报',
		type: 'image_gen',
		toolCode: 'ai_generate',
		prompt: '生成GOOD LUCK好运签套组海报，粉色背景，国潮好运签主体，适合电商主图和社媒抽签活动',
	},
};
const categorySheetActions: CategorySheetAction[] = [
	{ label: '全部工具', desc: '打开完整工具箱', key: 'tools', url: '/pages/tools/tools', tone: 'video' },
	{ label: '模板中心', desc: '三列模板素材流', key: 'templates', url: '/pages/templates/templates', tone: 'perfume' },
	{ label: '教程中心', desc: '学习工具玩法', key: 'academy', url: '/pages/academy/academy', tone: 'model' },
	{ label: '空白画布', desc: '自定义尺寸作图', key: 'canvas', url: '/pages/canvas/canvas', tone: 'shirt' },
	{ label: '电商套图', desc: '主图/卖点图成套生成', key: 'commerce_set', type: 'image_gen', url: '/pages/tool-intro/commerce-set', tone: 'hoodie' },
	{ label: '爆款视频', desc: '真人感带货短视频', key: 'viral_video', type: 'video_gen', tone: 'dress' },
];
const modeRows = [
	{ name: '图片生成', normal: '2豆/次', pro: '5~15豆/次' },
	{ name: '视频生成', normal: '3豆/秒', pro: '4~35豆/秒' },
	{ name: '图片编辑', normal: '1豆/次', pro: '—' },
	{ name: '视频编辑', normal: '4豆/次', pro: '—' },
];
const noteLines = Array.from({ length: 18 }, (_, index) => index);

const searchKeyword = ref('');
const promptText = ref('');
const activeCategory = ref(categories[0].label);
const activeAssetTab = ref(assetTabs[0]);
const activeHomeTab = ref(tabs[0]);
const activeFeedFilter = ref(filters[0]);
const feedFilterTouched = ref(false);
const sortSelected = ref(false);
const showAssetSheet = ref(false);
const showModeSheet = ref(false);
const showCategorySheet = ref(false);
const showFeedFilterSheet = ref(false);
const activeFeedSheet = ref<FeedSheetKey>('行业');
const inputFocused = ref(false);
const promptFocus = ref(false);
const selectedMode = ref<'normal' | 'pro'>('pro');
const selectedFilterOptions = ref<Record<string, string>>(defaultSelectedFilterOptions());
const selectedSortOption = ref('综合排序');
const compactHero = ref(false);
const selectedAssetPreviews = ref<AssetPreviewItem[]>([]);
const hiddenDefaultAssets = ref<string[]>([]);
const homeScrollStage = ref(0);
let lastHomeScrollStage = 0;

const activeCategoryMeta = computed(() => categories.find(item => item.label === activeCategory.value) || categories[0]);
const modeLabel = computed(() => (selectedMode.value === 'pro' ? '高级模式' : '普通模式'));
const sheetOpen = computed(() => showAssetSheet.value || showModeSheet.value || showCategorySheet.value || showFeedFilterSheet.value);
const activeFeedSheetTitle = computed(() => activeFeedSheet.value === '综合排序' ? '综合排序' : `${activeFeedSheet.value}筛选`);
const activeFeedOptions = computed<FeedSheetOption[]>(() => {
	const key = activeFeedSheet.value;
	if (key === '综合排序') return sortOptions;
	return feedFilterOptions[key] || [];
});
const selectedFeedOptionLabel = computed(() => (
	activeFeedSheet.value === '综合排序'
		? selectedSortOption.value
		: selectedFilterOptions.value[activeFeedSheet.value] || ''
));
const hasAssetCard = computed(() => {
	if (selectedAssetPreviews.value.length > 0) return true;
	if (!activeCategoryMeta.value.asset) return false;
	const tones = activeCategoryMeta.value.assetTones || defaultAssetPreviewCards;
	return tones.some((tone, index) => !hiddenDefaultAssets.value.includes(`${activeCategory.value}-${tone}-${index}`));
});
const promptActive = computed(() => !!promptText.value.trim());
const longPrompt = computed(() => promptText.value.trim().length > 68);
const assetPreviewCards = computed<AssetPreviewItem[]>(() => {
	if (selectedAssetPreviews.value.length) return selectedAssetPreviews.value;
	const tones = activeCategoryMeta.value.assetTones || (activeCategoryMeta.value.asset ? defaultAssetPreviewCards : []);
	return tones
		.map((tone, index) => ({
			id: `${activeCategory.value}-${tone}-${index}`,
			tone,
			label: `${activeCategory.value}素材${index + 1}`,
			source: 'default' as const,
		}))
		.filter(item => !hiddenDefaultAssets.value.includes(item.id));
});
const sheetPresets = computed(() => assetPresets[activeAssetTab.value] || []);
const displayPosterKeys = computed<PosterKey[]>(() => {
	const tabMatched = activeHomeTab.value === '推荐'
		? feedPosters
		: feedPosters.filter(item => item.tab === activeHomeTab.value);
	const broadMatched = feedFilterTouched.value
		? tabMatched.filter(item => item.tags.includes(activeFeedFilter.value))
		: tabMatched;
	const optionLabel = selectedFilterOptions.value[activeFeedFilter.value] || '';
	const filterMatched = feedFilterTouched.value
		? broadMatched.filter(item => matchesFeedOption(item, optionLabel))
		: tabMatched;
	const visible = filterMatched.length ? filterMatched : broadMatched.length ? broadMatched : tabMatched;
	const sorted = [...visible].sort((a, b) => sortSelected.value ? a.weight - b.weight : b.weight - a.weight);
	return sorted.map(item => item.key);
});
const posterDisplayState = computed(() => {
	const state = {} as Record<PosterKey, { visible: boolean; slotClass: string }>;
	feedPosters.forEach(item => {
		state[item.key] = { visible: false, slotClass: 'slot-hidden' };
	});
	displayPosterKeys.value.forEach((key, index) => {
		state[key] = { visible: true, slotClass: `slot-${index}` };
	});
	return state;
});

function matchesFeedOption(item: FeedPoster, optionLabel: string) {
	if (!optionLabel || optionLabel.startsWith('全部')) return true;
	return !!item.optionTags?.includes(optionLabel);
}

function handleHomeScroll(event: any) {
	const top = Number(event?.detail?.scrollTop || 0);
	const stage = top > 900 ? 2 : top > 160 ? 1 : 0;
	if (stage === lastHomeScrollStage) return;
	lastHomeScrollStage = stage;
	homeScrollStage.value = stage;
}

function selectCategory(item: CategoryItem) {
	activeCategory.value = item.label;
	hiddenDefaultAssets.value = [];
	if (item.label === '带货视频') {
		activeHomeTab.value = '爆款视频';
	} else if (item.label === '电商套图') {
		activeHomeTab.value = '电商主图';
	}
}

function selectInspirationCard(card: InspirationCard) {
	const category = categories.find(item => item.label === card.category);
	if (category) {
		activeCategory.value = category.label;
	}
	if (card.homeTab) {
		activeHomeTab.value = card.homeTab;
	}
	promptText.value = card.prompt;
	hiddenDefaultAssets.value = [];
	selectedAssetPreviews.value = (card.assetTones || []).map((tone, index) => ({
		id: `inspire-${card.title}-${tone}-${index}`,
		tone,
		label: card.title,
		source: 'preset',
		prompt: card.prompt,
	}));
}

function toggleCompactHero() {
	compactHero.value = !compactHero.value;
}

function selectHomeTab(tab: string) {
	activeHomeTab.value = tab;
	if (tab === '爆款视频') {
		activeCategory.value = '带货视频';
	}
}

function selectFeedFilter(item: string) {
	activeFeedFilter.value = item;
	feedFilterTouched.value = true;
	openFeedFilterSheet(item);
}

function toggleSort() {
	openFeedFilterSheet('综合排序');
}

function openFeedFilterSheet(item: string) {
	uni.hideKeyboard?.();
	inputFocused.value = false;
	promptFocus.value = false;
	showAssetSheet.value = false;
	showModeSheet.value = false;
	showCategorySheet.value = false;
	activeFeedSheet.value = (feedSheetTabs.includes(item as FeedSheetKey) ? item : '行业') as FeedSheetKey;
	showFeedFilterSheet.value = true;
}

function closeFeedFilterSheet() {
	showFeedFilterSheet.value = false;
	uni.hideKeyboard?.();
}

function chooseFeedSheetOption(option: FeedSheetOption) {
	if (activeFeedSheet.value === '综合排序') {
		selectedSortOption.value = option.label;
		sortSelected.value = option.label !== '综合排序';
		showFeedFilterSheet.value = false;
		return;
	}
	selectedFilterOptions.value = {
		...selectedFilterOptions.value,
		[activeFeedSheet.value]: option.label,
	};
	activeFeedFilter.value = activeFeedSheet.value;
	feedFilterTouched.value = !option.all;
	showFeedFilterSheet.value = false;
}

function resetFeedFilters() {
	selectedFilterOptions.value = defaultSelectedFilterOptions();
	activeFeedFilter.value = filters[0];
	feedFilterTouched.value = false;
	selectedSortOption.value = '综合排序';
	sortSelected.value = false;
}

function dismissKeyboard() {
	if (sheetOpen.value) return;
	inputFocused.value = false;
	promptFocus.value = false;
	uni.hideKeyboard?.();
}

function isPosterVisible(key: PosterKey) {
	return !!posterDisplayState.value[key]?.visible;
}

function posterSlotClass(key: PosterKey) {
	return posterDisplayState.value[key]?.slotClass || 'slot-hidden';
}

function openPoster(key: PosterKey) {
	const meta = posterActions[key];
	if (!meta) return;
	promptText.value = meta.prompt;
	goGenerate(meta.type, meta.prompt, meta.toolCode);
}

function selectedLocalAssetQuery() {
	const locals = selectedAssetPreviews.value.filter(item => item.source === 'local' && item.path);
	if (!locals.length) return '';
	const assetPaths = locals.map(item => encodeURIComponent(item.path || '')).join('|');
	const assetNames = locals.map((item, index) => encodeURIComponent(item.label || `home-asset-${index + 1}.jpg`)).join('|');
	const assetMimes = locals.map(() => 'image/jpeg').join('|');
	const assetSizes = locals.map(() => '0').join('|');
	return `&assetPaths=${assetPaths}&assetNames=${assetNames}&assetMimes=${assetMimes}&assetSizes=${assetSizes}`;
}

function goGenerate(type: TaskType = 'image_gen', prompt = '', code = '') {
	const query = prompt.trim() ? `&prompt=${encodeURIComponent(prompt.trim())}` : '';
	const toolQuery = code ? `&toolCode=${encodeURIComponent(code)}` : '';
	const modeQuery = `&mode=${selectedMode.value}`;
	uni.navigateTo({ url: `/pages/generate/generate?type=${type}${toolQuery}${modeQuery}${selectedLocalAssetQuery()}${query}` });
}

function goToolGenerate(item: FuncItem) {
	const type = item.type || 'image_gen';
	const prompt = `${item.label}：请根据上传素材完成${item.label}任务`;
	uni.navigateTo({
		url: `/pages/generate/generate?type=${type}&toolCode=${encodeURIComponent(item.key)}&mode=${selectedMode.value}&prompt=${encodeURIComponent(prompt)}`,
	});
}

function focusPrompt() {
	if (sheetOpen.value) return;
	promptFocus.value = true;
	inputFocused.value = true;
}

function submitCreate() {
	const text = promptText.value.trim() || activeCategoryMeta.value.prompt;
	goGenerate(activeCategoryMeta.value.toolType, text, activeCategoryMeta.value.toolCode);
}

function openFunc(item: FuncItem) {
	if (['cutout', 'ai_erase', 'image_edit'].includes(item.key)) {
		chooseToolAsset(item);
		return;
	}
	if (item.label === '爆款视频') {
		uni.navigateTo({ url: '/pages/tool-intro/viral' });
		return;
	}
	if (item.label === '空白画布') {
		uni.navigateTo({ url: '/pages/canvas/canvas' });
		return;
	}
	if (item.url) {
		uni.navigateTo({ url: item.url });
		return;
	}
	goToolGenerate(item);
}

function focusSearch() {
	uni.reLaunch({ url: '/pages/templates/templates' });
}

type ChosenImage = { path: string; name: string; size: number };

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

function chooseToolAsset(item: FuncItem) {
	uni.chooseImage({
		count: 1,
		sizeType: ['compressed'],
		sourceType: ['album', 'camera'],
		success: (res) => {
			const [file] = resolveChosenImages(res, `${item.key}.jpg`);
			if (!file?.path) {
				uni.showToast({ title: '图片读取失败，请重试', icon: 'none' });
				return;
			}
			const type = item.type || 'image_gen';
			const prompt = `${item.label}：基于上传图片完成${item.label}任务，保持主体清晰，输出适合商业设计使用的高质量结果`;
			uni.navigateTo({
				url: `/pages/generate/generate?type=${type}&toolCode=${encodeURIComponent(item.key)}&mode=${selectedMode.value}&assetPath=${encodeURIComponent(file.path)}&assetName=${encodeURIComponent(file.name)}&assetMime=image/jpeg&assetSize=${file.size}&prompt=${encodeURIComponent(prompt)}`,
			});
		},
	});
}

function openCameraSearch(images: CameraChosenImage[]) {
	const [file] = images;
	if (!file?.path) {
		uni.showToast({ title: '图片读取失败，请重试', icon: 'none' });
		return;
	}
	const topic = searchKeyword.value.trim() || '直播封面';
	const prompt = `${topic}：参考上传图片生成同款风格封面，保持主体清晰，补充商业设计排版和高质感光影`;
	uni.navigateTo({
		url: `/pages/generate/generate?type=image_gen&toolCode=ai_generate&mode=${selectedMode.value}&assetPath=${encodeURIComponent(file.path)}&assetName=${encodeURIComponent(file.name)}&assetMime=image/jpeg&assetSize=${file.size}&prompt=${encodeURIComponent(prompt)}`,
	});
}

function submitSearch() {
	const keyword = searchKeyword.value.trim();
	if (!keyword) {
		uni.reLaunch({ url: '/pages/templates/templates' });
		return;
	}
	uni.navigateTo({ url: `/pages/generate/generate?type=image_gen&toolCode=ai_generate&mode=${selectedMode.value}&prompt=${encodeURIComponent(keyword)}` });
}

function openAssetSheet(tab = activeAssetTab.value) {
	uni.hideKeyboard?.();
	inputFocused.value = false;
	promptFocus.value = false;
	showModeSheet.value = false;
	showCategorySheet.value = false;
	showFeedFilterSheet.value = false;
	activeAssetTab.value = tab;
	showAssetSheet.value = true;
}

function openModeSheet() {
	uni.hideKeyboard?.();
	inputFocused.value = false;
	promptFocus.value = false;
	showAssetSheet.value = false;
	showCategorySheet.value = false;
	showFeedFilterSheet.value = false;
	showModeSheet.value = true;
}

function openCategorySheet() {
	uni.hideKeyboard?.();
	inputFocused.value = false;
	promptFocus.value = false;
	showAssetSheet.value = false;
	showModeSheet.value = false;
	showFeedFilterSheet.value = false;
	showCategorySheet.value = true;
}

function closeAssetSheet() {
	showAssetSheet.value = false;
	uni.hideKeyboard?.();
}

function closeModeSheet() {
	showModeSheet.value = false;
	uni.hideKeyboard?.();
}

function parseCost(val: string) {
	if (!val) return [];
	const parts: { type: 'text' | 'bean'; text?: string }[] = [];
	const split = val.split('豆');
	split.forEach((part, index) => {
		if (part) {
			parts.push({ type: 'text', text: part });
		}
		if (index < split.length - 1) {
			parts.push({ type: 'bean' });
		}
	});
	return parts;
}

function closeCategorySheet() {
	showCategorySheet.value = false;
	uni.hideKeyboard?.();
}

function selectCategoryFromSheet(item: CategoryItem) {
	selectCategory(item);
	showCategorySheet.value = false;
}

function openCategoryAction(item: CategorySheetAction) {
	showCategorySheet.value = false;
	if (item.url) {
		if (item.url === '/pages/tools/tools' || item.url === '/pages/templates/templates') {
			uni.reLaunch({ url: item.url });
			return;
		}
		uni.navigateTo({ url: item.url });
		return;
	}
	const tool = funcs.find(func => func.key === item.key);
	if (tool) {
		openFunc(tool);
		return;
	}
	goGenerate(item.type || 'image_gen', `${item.label}：根据当前创作需求生成商业设计素材`, item.key);
}

function confirmMode() {
	showModeSheet.value = false;
	uni.showToast({ title: `已切换为${modeLabel.value}`, icon: 'none' });
}

function chooseSheetAssets() {
	uni.chooseImage({
		count: 3,
		sizeType: ['compressed'],
		sourceType: ['album', 'camera'],
		success: (res) => {
			const images = resolveChosenImages(res, 'home-asset.jpg');
			if (!images.length) {
				uni.showToast({ title: '图片读取失败，请重试', icon: 'none' });
				return;
			}
			selectedAssetPreviews.value = images.slice(0, 3).map((item, index) => ({
				id: `local-${Date.now()}-${index}`,
				tone: assetToneCycle[index % assetToneCycle.length],
				label: item.name,
				source: 'local',
				path: item.path,
			}));
			hiddenDefaultAssets.value = [];
			if (!promptText.value.trim()) {
				promptText.value = `${activeCategoryMeta.value.prompt}，参考已上传的${selectedAssetPreviews.value.length}张素材保持主体、风格和商业质感一致`;
			}
			showAssetSheet.value = false;
		},
	});
}

function useAssetPreset(item: AssetPreset) {
	const match = categories.find(category => category.label === item.category);
	if (match) selectCategory(match);
	selectedAssetPreviews.value = item.tones.map((tone, index) => ({
		id: `preset-${item.title}-${tone}-${index}`,
		tone,
		label: item.title,
		source: 'preset',
		prompt: item.prompt,
	}));
	hiddenDefaultAssets.value = [];
	promptText.value = item.prompt;
	showAssetSheet.value = false;
}

function removeAssetPreview(item: AssetPreviewItem) {
	if (item.source === 'default') {
		if (!hiddenDefaultAssets.value.includes(item.id)) {
			hiddenDefaultAssets.value = [...hiddenDefaultAssets.value, item.id];
		}
		return;
	}
	selectedAssetPreviews.value = selectedAssetPreviews.value.filter(asset => asset.id !== item.id);
}

function clearAssetSelection() {
	selectedAssetPreviews.value = [];
	hiddenDefaultAssets.value = [];
}

function handleEmptyAssetClick() {
	if (activeAssetTab.value === '最近保存') {
		chooseSheetAssets();
	}
}

function useVoice() {
	promptText.value = activeCategoryMeta.value.prompt;
	focusPrompt();
	uni.showToast({ title: '已填入推荐提示词', icon: 'none' });
}
</script>

<template>
	<scroll-view class="home" :class="`scroll-stage-${homeScrollStage}`" :style="pageStyle" :scroll-y="!sheetOpen" enhanced :show-scrollbar="false" :scroll-with-animation="false" :scroll-anchoring="true" @scroll="handleHomeScroll">
		<view class="top-screen" :class="{ compact: compactHero, 'asset-active': hasAssetCard, 'prompt-active': promptActive, 'long-prompt': longPrompt }" @click="dismissKeyboard">
			<view class="top-icon search-btn" @click="focusSearch"><view class="search-lens"></view></view>
			<view class="hero-orbit one"></view>
			<view class="hero-orbit two"></view>

			<text class="hero-title">AI团队- 让商业设计 好看又见效</text>

			<scroll-view class="inspiration-scroll" scroll-x :show-scrollbar="false">
				<view class="inspiration-track">
					<view v-for="card in inspirationCards" :key="card.title" class="inspiration-card" :class="`tone-${card.tone}`" @click="selectInspirationCard(card)">
						<view class="corner-scan"></view>
						<view class="inspire-figure"></view>
						<text class="inspire-title">{{ card.title }}</text>
						<text class="inspire-tag">{{ card.tag }}</text>
					</view>
				</view>
			</scroll-view>

			<scroll-view class="category-row" scroll-x :show-scrollbar="false">
				<view
					v-for="item in categories"
					:key="item.label"
					class="category-chip"
					:class="{ active: item.label === activeCategory }"
					@click="selectCategory(item)"
				>
					<text>{{ item.label }}</text>
					<view v-if="item.hot" class="hot-flame"><view></view></view>
				</view>
				<view class="more-chip" @click="openCategorySheet"><view class="more-grid"><view></view><view></view><view></view><view></view></view></view>
			</scroll-view>

			<view class="ai-card" :class="{ focused: inputFocused, 'has-asset': hasAssetCard }" @click.stop="focusPrompt">
				<view class="ai-card-inner">
					<view class="ai-tag">
						<view class="atom-icon"><view></view></view>
						<text>AI团队</text>
					</view>
					<view v-if="hasAssetCard" class="asset-thumbs" @click.stop="openAssetSheet()">
						<view v-for="item in assetPreviewCards" :key="item.id" class="asset-chip">
							<image v-if="item.path" class="asset-art asset-img" :src="item.path" mode="aspectFill" />
							<view v-else class="asset-art" :class="`art-${item.tone}`"></view>
							<view class="asset-remove" @click.stop="removeAssetPreview(item)"><xcx-close-icon class="close-icon" /></view>
						</view>
					</view>
					<textarea
						v-if="!sheetOpen"
						v-model="promptText"
						class="prompt-input"
						:class="{ 'with-thumb': hasAssetCard }"
						:placeholder="activeCategoryMeta.prompt"
						placeholder-class="prompt-placeholder"
						:maxlength="300"
						:show-confirm-bar="false"
						:adjust-position="true"
						:focus="promptFocus"
						@focus="inputFocused = true"
						@blur="inputFocused = false; promptFocus = false"
					/>
					<view v-else class="prompt-input prompt-static" :class="{ 'with-thumb': hasAssetCard }">
						<text :class="{ muted: !promptText.trim() }">{{ promptText.trim() || activeCategoryMeta.prompt }}</text>
					</view>
					<view class="ai-actions">
						<view class="quick-icons">
							<view class="quick add" @click.stop="openAssetSheet()"></view>
							<view class="quick material" @click.stop="openAssetSheet()"></view>
							<view class="quick magic" @click.stop="openModeSheet"></view>
						</view>
						<view class="send-actions">
							<view class="round light" @click.stop="useVoice"><view class="mic-icon"></view></view>
							<view class="round dark" :class="{ ready: promptActive }" @click.stop="submitCreate"><view class="send-icon"></view></view>
						</view>
					</view>
				</view>
			</view>

			<view class="compact-toggle" @click="toggleCompactHero">
				<view class="toggle-chevron" :class="{ down: compactHero, up: !compactHero }"></view>
			</view>
			<view class="top-fade"></view>

			<view class="func-grid">
				<view v-for="item in funcs" :key="item.label" class="func-item" @click="openFunc(item)">
					<view class="func-icon">
						<view v-if="item.hd" class="hd-mark"><text>HD</text></view>
						<view v-else class="func-symbol" :class="`symbol-${item.icon}`"></view>
						<view v-if="item.new" class="new-tag"><text>NEW</text></view>
					</view>
					<text class="func-label">{{ item.label }}</text>
				</view>
			</view>


			<view class="commerce-banner" @click="submitCreate">
				<view class="banner-glow"></view>
				<view class="banner-copy">
					<text class="banner-title">{{ activeCategory === '带货视频' ? '社媒带货视频' : activeCategory === '服饰穿戴' ? 'AI服饰穿戴' : '跨境电商套图' }}</text>
					<text class="banner-sub">{{ activeCategoryMeta.subtitle }}</text>
				</view>
				<view class="agent"><text>Agent</text></view>
				<view class="one-click"><text>一键\n生成</text></view>
				<view class="product-card">
					<text class="product-title">ELECTRIC</text>
					<view class="shaver"></view>
					<view class="mini-tile a"></view>
					<view class="mini-tile b"></view>
				</view>
				<view class="video-card"><view class="person"></view></view>
				<view class="arrow-curve"></view>
			</view>

		</view>

		<view class="feed-screen">
			<view class="search-bar">
				<view class="search-mark" @click="submitSearch"><view class="search-lens feed"></view></view>
				<input
					v-if="!sheetOpen"
					v-model="searchKeyword"
					class="search-input"
					placeholder="直播封面"
					placeholder-class="search-placeholder"
					confirm-type="search"
					@confirm="submitSearch"
				/>
				<view v-else class="search-input search-input-static">
					<text :class="{ muted: !searchKeyword.trim() }">{{ searchKeyword.trim() || '直播封面' }}</text>
				</view>
				<xcx-camera-trigger class="feed-camera-trigger" fallback-name="home-camera.jpg" @take="openCameraSearch" />
			</view>

			<view class="home-tabs feed-tabs">
				<text v-for="tab in tabs" :key="tab" :class="{ active: tab === activeHomeTab }" @click="selectHomeTab(tab)">{{ tab }}</text>
				<view class="tabs-down"></view>
				<view class="tab-line" :class="`line-${tabs.indexOf(activeHomeTab)}`"></view>
			</view>

			<view class="filter-row">
				<view v-for="item in filters" :key="item" class="filter-item" :class="{ active: item === activeFeedFilter }" @click="selectFeedFilter(item)">
					<text>{{ item }}</text>
					<view class="filter-arrow"></view>
				</view>
				<view class="filter-sort" :class="{ active: sortSelected }" @click="toggleSort">
					<text>综合排序</text>
					<view class="filter-arrow"></view>
				</view>
			</view>

			<view class="poster-board">
				<view v-show="isPosterVisible('social')" class="poster social" :class="posterSlotClass('social')" @click="openPoster('social')">
					<view class="tiny-brand"><view class="brand-grid"></view><text>苍图设计室</text></view>
					<text class="social-title">社媒\n带货视频</text>
					<text class="real-tag">(真人感)</text>
					<text class="social-sub">AI 一键成片 · 无需拍摄</text>
					<view class="photo-box"><view class="avatar-head"></view><view class="avatar-hair"></view><view class="avatar-body"></view><view class="hand-item"></view></view>
				</view>

				<view v-show="isPosterVisible('early')" class="poster early" :class="posterSlotClass('early')" @click="openPoster('early')">
					<text class="early-pink">早起的</text>
					<text class="early-black one">动力</text>
					<view class="pink-stroke"></view>
					<text class="early-black two">是什么</text>
				</view>

				<view v-show="isPosterVisible('toddler')" class="poster toddler-full" :class="posterSlotClass('toddler')" @click="openPoster('toddler')">
					<view v-for="i in noteLines" :key="i" class="note-line"></view>
					<view class="purple-ring"></view>
					<view class="sun"></view>
					<view class="kid-face"></view>
					<view class="kid-hair"></view>
					<text class="toddler-copy a">一岁</text>
					<text class="toddler-copy b">九个月的</text>
					<text class="toddler-copy c">宝宝会</text>
					<text class="toddler-copy d">说话了吗</text>
				</view>

				<view v-show="isPosterVisible('red')" class="poster red-long" :class="posterSlotClass('red')" @click="openPoster('red')">
					<view class="free">免费</view>
					<text class="good-news">喜报</text>
					<view class="scroll-stick"></view>
					<view class="paper">
						<text class="paper-small">热烈祝贺</text>
						<text class="paper-num">700人</text>
						<text class="paper-foot">再接再厉 再创辉煌！</text>
					</view>
					<view class="qr">
						<view></view><view></view><view></view><view></view>
					</view>
				</view>

				<view v-show="isPosterVisible('price')" class="poster price" :class="posterSlotClass('price')" @click="openPoster('price')">
					<view class="free">免费</view>
					<view class="price-card">
						<text class="price-title">惊喜播报</text>
						<text class="price-num">189</text>
						<view class="price-strip"><text>任选三样 不可重复</text></view>
					</view>
				</view>

				<view v-show="isPosterVisible('melon')" class="poster melon" :class="posterSlotClass('melon')" @click="openPoster('melon')">
					<view class="jump-head"></view>
					<view class="jump-body"></view>
					<view class="yellow-line"></view>
					<view class="melon-line l1"><text>为什么</text><view class="surprise-face"></view></view>
					<text class="melon-line l2">今天这么多瓜</text>
					<text class="melon-line l3">好热闹啊</text>
				</view>

				<view v-show="isPosterVisible('graduate')" class="poster graduate" :class="posterSlotClass('graduate')" @click="openPoster('graduate')">
					<text class="graduate-title">盛夏\n序章</text>
					<text class="graduate-sub">2026毕业纪</text>
					<text class="graduate-foot">愿昨日成为序章\n也愿我们奔赴热烈</text>
				</view>

				<view v-show="isPosterVisible('write')" class="poster write" :class="posterSlotClass('write')" @click="openPoster('write')">
					<view class="toolbar"><view class="tool-back"></view><view class="tool-undo"></view><view class="tool-redo"></view></view>
					<view class="cat"></view>
					<text class="write-line w1">怎么在</text>
					<text class="write-line w2">短期内</text>
					<view class="yellow-brush"></view>
					<text class="write-line w3">上岸编制</text>
				</view>

				<view v-show="isPosterVisible('summer')" class="poster summer" :class="posterSlotClass('summer')" @click="openPoster('summer')">
					<view class="tiny-brand dark"><view class="brand-grid"></view><text>苍图设计室</text></view>
					<view class="green-title-bg"></view>
					<text class="summer-title">暑期计划</text>
					<text class="summer-sub">CT美术暑假招生</text>
					<text class="summer-date">第一期 7/10-7/20\n第二期 8/5-8/15</text>
					<view class="palette"></view>
					<view class="hand"></view>
					<view class="croc"><view></view></view>
					<view class="ladybug"><view></view><view></view><view></view><view></view></view>
					<view class="coupon">立减100元</view>
					<view class="signup"></view>
					<view class="summer-qr"></view>
				</view>

				<view v-show="isPosterVisible('luck')" class="poster luck" :class="posterSlotClass('luck')" @click="openPoster('luck')">
					<view class="set-tag">套组</view>
					<text class="luck-en">GOOD LUCK</text>
					<view class="rank">榜</view>
					<view class="lucky-stick"></view>
				</view>
			</view>
		</view>
	</scroll-view>

	<view v-if="showAssetSheet" class="sheet-mask" @touchmove.stop.prevent @tap="closeAssetSheet" @touchend.stop.prevent="closeAssetSheet">
		<view class="bottom-sheet asset-sheet" @touchmove.stop @tap.stop @touchend.stop>
			<view class="sheet-handle"></view>
			<view class="sheet-head">
				<view class="sheet-close left" @tap.stop="closeAssetSheet" @touchend.stop.prevent="closeAssetSheet"><xcx-close-icon class="close-icon" /></view>
				<text class="sheet-title">资产库</text>
			</view>
			<view class="asset-tabs">
				<view v-for="tab in assetTabs" :key="tab" class="asset-tab" :class="{ active: tab === activeAssetTab }" @click="activeAssetTab = tab">
					<text>{{ tab }}</text>
				</view>
			</view>
			<view v-if="activeAssetTab === '最近保存' && (selectedAssetPreviews.length || hiddenDefaultAssets.length)" class="asset-action-row">
				<button class="asset-upload" @click="chooseSheetAssets">从相册/相机添加素材</button>
				<button v-if="selectedAssetPreviews.length || hiddenDefaultAssets.length" class="asset-clear" @click="clearAssetSelection">清空</button>
			</view>
			<view v-if="activeAssetTab === '最近保存' && selectedAssetPreviews.length" class="asset-current-list">
				<view v-for="item in selectedAssetPreviews" :key="item.id" class="asset-current" @click="promptText = item.prompt || promptText">
					<image v-if="item.path" class="current-art current-img" :src="item.path" mode="aspectFill" />
					<view v-else class="current-art" :class="`art-${item.tone}`"></view>
					<view class="current-copy">
						<text class="current-title">{{ item.label }}</text>
						<text class="current-sub">{{ item.source === 'local' ? '已添加到当前创作' : '原型推荐素材' }}</text>
					</view>
					<view class="current-remove" @click.stop="removeAssetPreview(item)"><xcx-close-icon class="close-icon" /></view>
				</view>
			</view>
			<view v-if="sheetPresets.length" class="preset-list">
				<view v-for="item in sheetPresets" :key="item.title" class="preset-card" @click="useAssetPreset(item)">
					<view class="preset-thumbs">
						<view v-for="tone in item.tones" :key="`${item.title}-${tone}`" class="preset-thumb">
							<view class="asset-art" :class="`art-${tone}`"></view>
						</view>
					</view>
					<view class="preset-copy">
						<text class="preset-title">{{ item.title }}</text>
						<text class="preset-desc">{{ item.desc }}</text>
					</view>
					<view class="preset-use"><text>使用</text></view>
				</view>
			</view>
			<view v-if="!selectedAssetPreviews.length && !sheetPresets.length" class="empty-state" @click="handleEmptyAssetClick">
				<view class="empty-illu">
					<view class="empty-box"></view>
					<view class="empty-card one"></view>
					<view class="empty-card two"></view>
				</view>
				<text>这里还什么都没有呢~</text>
			</view>
		</view>
	</view>

	<view v-if="showFeedFilterSheet" class="sheet-mask" @touchmove.stop.prevent @tap="closeFeedFilterSheet" @touchend.stop.prevent="closeFeedFilterSheet">
		<view class="bottom-sheet filter-sheet" @touchmove.stop @tap.stop @touchend.stop>
			<view class="sheet-head filter-sheet-head">
				<text class="sheet-title">{{ activeFeedSheetTitle }}</text>
				<view class="sheet-close right" @tap.stop="closeFeedFilterSheet" @touchend.stop.prevent="closeFeedFilterSheet"><xcx-close-icon class="close-icon" /></view>
			</view>
			<scroll-view class="filter-sheet-tabs" scroll-x :show-scrollbar="false">
				<view
					v-for="tab in feedSheetTabs"
					:key="tab"
					class="filter-sheet-tab"
					:class="{ active: activeFeedSheet === tab }"
					@click="activeFeedSheet = tab"
				>
					<text>{{ tab }}</text>
				</view>
			</scroll-view>
			<view class="filter-option-list">
				<view
					v-for="option in activeFeedOptions"
					:key="`${activeFeedSheet}-${option.label}`"
					class="filter-option"
					:class="{ active: selectedFeedOptionLabel === option.label }"
					@click="chooseFeedSheetOption(option)"
				>
					<view class="filter-option-copy">
						<text class="filter-option-title">{{ option.label }}</text>
						<text class="filter-option-desc">{{ option.desc }}</text>
					</view>
					<view class="filter-option-radio"></view>
				</view>
			</view>
			<view class="filter-sheet-actions">
				<button class="filter-reset" @click="resetFeedFilters">重置</button>
				<button class="filter-done" @tap.stop="closeFeedFilterSheet" @touchend.stop.prevent="closeFeedFilterSheet">完成</button>
			</view>
		</view>
	</view>

	<view v-if="showCategorySheet" class="sheet-mask" @touchmove.stop.prevent @tap="closeCategorySheet" @touchend.stop.prevent="closeCategorySheet">
		<view class="bottom-sheet category-sheet" @touchmove.stop @tap.stop @touchend.stop>
			<view class="sheet-head">
				<text class="sheet-title">全部创作入口</text>
				<view class="sheet-close right" @tap.stop="closeCategorySheet" @touchend.stop.prevent="closeCategorySheet"><xcx-close-icon class="close-icon" /></view>
			</view>
			<view class="category-sheet-grid">
				<view
					v-for="item in categories"
					:key="item.label"
					class="category-sheet-card"
					:class="{ active: item.label === activeCategory }"
					@click="selectCategoryFromSheet(item)"
				>
					<view class="category-card-icon">
						<view class="asset-art" :class="`art-${item.assetTones?.[0] || 'perfume'}`"></view>
					</view>
					<view class="category-card-copy">
						<text class="category-card-title">{{ item.label }}</text>
						<text class="category-card-sub">{{ item.subtitle }}</text>
					</view>
					<view class="category-card-check"></view>
				</view>
			</view>
			<view class="sheet-section-title"><text>常用功能</text></view>
			<view class="category-action-list">
				<view v-for="item in categorySheetActions" :key="item.key" class="category-action" @click="openCategoryAction(item)">
					<view class="category-action-icon">
						<view class="asset-art" :class="`art-${item.tone}`"></view>
					</view>
					<view class="category-action-copy">
						<text class="category-action-title">{{ item.label }}</text>
						<text class="category-action-desc">{{ item.desc }}</text>
					</view>
					<view class="category-action-arrow"></view>
				</view>
			</view>
		</view>
	</view>

	<view v-if="showModeSheet" class="sheet-mask" @touchmove.stop.prevent @tap="closeModeSheet" @touchend.stop.prevent="closeModeSheet">
		<view class="bottom-sheet mode-sheet" @touchmove.stop @tap.stop @touchend.stop>
			<view class="sheet-handle"></view>
			<view class="sheet-head">
				<text class="sheet-title">选择模式</text>
				<view class="sheet-close right" @tap.stop="closeModeSheet" @touchend.stop.prevent="closeModeSheet"><xcx-close-icon class="close-icon" /></view>
			</view>
			<view class="mode-cards">
				<view class="mode-card" :class="{ active: selectedMode === 'normal' }" @click="selectedMode = 'normal'">
					<view class="mode-radio"></view>
					<view class="mode-copy">
						<text class="mode-name">普通模式</text>
						<text class="mode-desc">适合日常简单创作，节省算力</text>
					</view>
				</view>
				<view class="mode-card pro" :class="{ active: selectedMode === 'pro' }" @click="selectedMode = 'pro'">
					<view class="mode-radio"></view>
					<view class="mode-copy">
						<view class="mode-name-row"><text class="mode-name">高级模式</text><text class="recommend">推荐</text></view>
						<text class="mode-desc">生成增加更多模型，保持更高还原度的商品</text>
					</view>
				</view>
			</view>
			<view class="cost-table">
				<view class="cost-row head"><text></text><text>普通模式</text><text>高级模式</text></view>
				<view v-for="row in modeRows" :key="row.name" class="cost-row">
					<text>{{ row.name }}</text>
					<view class="cost-value">
						<block v-for="(part, idx) in parseCost(row.normal)" :key="idx">
							<text v-if="part.type === 'text'">{{ part.text }}</text>
							<view v-else-if="part.type === 'bean'" class="bean-icon-inline"></view>
						</block>
					</view>
					<view class="cost-value">
						<block v-for="(part, idx) in parseCost(row.pro)" :key="idx">
							<text v-if="part.type === 'text'">{{ part.text }}</text>
							<view v-else-if="part.type === 'bean'" class="bean-icon-inline"></view>
						</block>
					</view>
				</view>
			</view>
			<button class="confirm-mode" @tap.stop="confirmMode">确认</button>
		</view>
	</view>

	<xcx-tabbar v-if="!sheetOpen" active="home" />
</template>

<style lang="scss" scoped>
.home {
	width: 100%;
	height: 100vh;
	background: #fff;
	-webkit-overflow-scrolling: touch;
	overscroll-behavior: contain;
	scroll-behavior: auto;
}

.top-screen,
.feed-screen {
	position: relative;
	width: 750rpx;
	overflow: hidden;
}

.top-screen {
	height: calc(var(--status-bar-height) + 1340rpx);
	background:
		radial-gradient(circle at 11% 6%, rgba(214, 207, 255, 0.9), rgba(214, 207, 255, 0) 22%),
		radial-gradient(circle at 82% 5%, rgba(207, 244, 255, 0.86), rgba(207, 244, 255, 0) 24%),
		radial-gradient(circle at 54% 16%, rgba(255, 255, 255, 0.55), rgba(255, 255, 255, 0) 17%),
		linear-gradient(180deg, #f0f1ff 0%, #eefcff 18%, #ffffff 34%, #ffffff 100%);
}

.top-screen.asset-active {
	height: calc(var(--status-bar-height) + 1540rpx);
}

.top-screen.prompt-active {
	height: calc(var(--status-bar-height) + 1470rpx);
}

.top-screen.asset-active.long-prompt {
	height: calc(var(--status-bar-height) + 1620rpx);
}

.top-screen.compact {
	height: 100vh;
	min-height: 1210rpx;
}

.top-screen.compact.prompt-active {
	min-height: 1260rpx;
}

.top-screen.compact.asset-active.long-prompt {
	min-height: 1280rpx;
}

.feed-screen {
	height: 1680rpx;
	background: #fff;
	padding-bottom: calc(170rpx + env(safe-area-inset-bottom));
}


.top-icon {
	position: absolute;
	top: calc(var(--status-bar-height) + 24rpx);
	width: 74rpx;
	height: 74rpx;
	border-radius: 50%;
	background: rgba(255, 255, 255, 0.72);
	border: 1rpx solid rgba(255, 255, 255, 0.6);
	box-shadow: 0 12rpx 34rpx rgba(191, 210, 236, 0.28);
	display: flex;
	align-items: center;
	justify-content: center;
	z-index: 5;
	transition: all 0.18s ease;
}

.top-icon:active {
	transform: scale(0.92);
	background: rgba(255, 255, 255, 0.88);
}

.top-icon text {
	font-size: 42rpx;
	font-weight: 700;
	color: #20242b;
	line-height: 1;
}

.search-lens {
	position: relative;
	width: 32rpx;
	height: 32rpx;
	border: 4rpx solid #20242b;
	border-radius: 50%;
	box-sizing: border-box;
}

.search-lens::after {
	content: '';
	position: absolute;
	right: -10rpx;
	bottom: -8rpx;
	width: 16rpx;
	height: 4rpx;
	border-radius: 4rpx;
	background: #20242b;
	transform: rotate(45deg);
	transform-origin: left center;
}

.search-btn {
	left: 24rpx;
}

@keyframes float-orbit-one {
	0%, 100% { transform: translateY(0) scale(1); }
	50% { transform: translateY(-12rpx) scale(1.08); }
}

@keyframes float-orbit-two {
	0%, 100% { transform: translateY(0) scale(1); }
	50% { transform: translateY(8rpx) scale(0.92); }
}

.hero-orbit {
	position: absolute;
	border-radius: 50%;
	background: rgba(255, 255, 255, 0.34);
	pointer-events: none;
}

.hero-orbit.one {
	left: 108rpx;
	top: calc(var(--status-bar-height) + 118rpx);
	width: 110rpx;
	height: 110rpx;
	animation: float-orbit-one 6s ease-in-out infinite;
}

.hero-orbit.two {
	right: 72rpx;
	top: calc(var(--status-bar-height) + 226rpx);
	width: 78rpx;
	height: 78rpx;
	background: rgba(221, 250, 255, 0.45);
	animation: float-orbit-two 8s ease-in-out infinite;
}

.hero-title {
	position: absolute;
	left: 50%;
	top: calc(var(--status-bar-height) + 181rpx);
	width: 690rpx;
	transform: translateX(-50%);
	font-size: 33rpx;
	font-weight: 800;
	letter-spacing: -0.2rpx;
	line-height: 1.26;
	text-align: center;
	color: #20242b;
	white-space: nowrap;
	overflow: visible;
}

.inspiration-scroll {
	position: absolute;
	left: 0;
	right: 0;
	top: calc(var(--status-bar-height) + 132rpx);
	height: 456rpx;
	white-space: nowrap;
	opacity: 0;
	pointer-events: none;
	transform: translateY(-18rpx);
	transition: opacity 0.18s ease, transform 0.18s ease;
}

.compact .hero-title {
	opacity: 0;
	pointer-events: none;
}

.compact .hero-orbit {
	display: none;
}

.compact .inspiration-scroll {
	opacity: 1;
	pointer-events: auto;
	transform: translateY(0);
}

.inspiration-track {
	display: inline-flex;
	align-items: center;
	gap: 38rpx;
	padding: 0 34rpx;
	box-sizing: border-box;
	height: 456rpx;
}

.inspiration-card {
	position: relative;
	width: 230rpx;
	height: 332rpx;
	border-radius: 24rpx;
	overflow: hidden;
	background: linear-gradient(180deg, #cbe7ff, #95b9d8);
	box-shadow: 0 18rpx 40rpx rgba(91, 111, 138, 0.14);
	flex-shrink: 0;
	transform: rotate(-7deg) translateY(18rpx);
	transform-origin: center bottom;
}

.inspiration-card:nth-child(2) {
	width: 256rpx;
	height: 376rpx;
	transform: rotate(0deg) translateY(0);
}

.inspiration-card:nth-child(3) {
	transform: rotate(7deg) translateY(18rpx);
}

.inspiration-card:nth-child(4) {
	transform: rotate(-7deg) translateY(18rpx);
}

.tone-face {
	background: linear-gradient(180deg, #dce9f5, #8c8b83);
}

.tone-dress {
	background: linear-gradient(180deg, #cbe7ff 0%, #b8d6f0 45%, #93b8ce 100%);
}

.tone-perfume {
	background: linear-gradient(180deg, #fff8f3 0%, #ead7cf 100%);
}

.tone-shirt {
	background: linear-gradient(180deg, #cbe8ff 0%, #eef8ff 100%);
}

.tone-notes {
	background:
		linear-gradient(180deg, rgba(255,255,255,.12), rgba(255,255,255,0)),
		linear-gradient(135deg, #f1e2c5 0%, #e9c895 42%, #c7d8cf 100%);
}

.tone-appliance {
	background:
		radial-gradient(circle at 51% 34%, rgba(255,255,255,.92) 0 44rpx, rgba(255,255,255,0) 47rpx),
		linear-gradient(180deg, #bfe8ff 0%, #d6f3ff 46%, #c9d4dc 100%);
}

.tone-food {
	background:
		radial-gradient(circle at 58% 50%, #ffb43d 0 62rpx, rgba(255,180,61,0) 64rpx),
		linear-gradient(180deg, #171d25 0%, #462f20 60%, #c69a6b 100%);
}

.tone-shaver {
	background:
		radial-gradient(circle at 50% 46%, rgba(80, 170, 255, .5) 0 52rpx, rgba(80,170,255,0) 54rpx),
		linear-gradient(180deg, #0d1830 0%, #162e50 57%, #88a0bd 100%);
}

.corner-scan {
	position: absolute;
	right: 14rpx;
	top: 14rpx;
	width: 46rpx;
	height: 46rpx;
	border-radius: 50%;
	background: rgba(37, 48, 62, 0.42);
}

.corner-scan::before,
.corner-scan::after {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.corner-scan::before {
	left: 14rpx;
	top: 14rpx;
	width: 18rpx;
	height: 18rpx;
	border-top: 4rpx solid #fff;
	border-right: 4rpx solid #fff;
}

.corner-scan::after {
	right: 11rpx;
	bottom: 11rpx;
	width: 18rpx;
	height: 18rpx;
	border-bottom: 4rpx solid #fff;
	border-left: 4rpx solid #fff;
}

.inspire-figure {
	position: absolute;
	left: 50%;
	top: 70rpx;
	width: 98rpx;
	height: 150rpx;
	border-radius: 42rpx 42rpx 16rpx 16rpx;
	transform: translateX(-50%);
	background: radial-gradient(circle at 50% 25rpx, #eab792 0 25rpx, transparent 27rpx),
		linear-gradient(180deg, transparent 0 58rpx, #e8b9b8 58rpx 124rpx, #f3d9cf 124rpx);
}

.tone-perfume .inspire-figure {
	width: 76rpx;
	height: 128rpx;
	border-radius: 40rpx 40rpx 18rpx 18rpx;
	background: linear-gradient(180deg, #f8d4c0 0 40rpx, #f6e5dd 40rpx 100%);
}

.tone-shirt .inspire-figure {
	width: 116rpx;
	height: 126rpx;
	border-radius: 18rpx;
	background: linear-gradient(180deg, #f5fbff 0 72rpx, #b8e6ff 72rpx);
}

.tone-notes .inspire-figure {
	top: 48rpx;
	width: 168rpx;
	height: 210rpx;
	border-radius: 18rpx;
	background:
		linear-gradient(90deg, rgba(255,255,255,.78) 0 46%, transparent 47%),
		linear-gradient(180deg, #fef4d8 0 46%, #c8e8f4 47% 100%);
	box-shadow: 0 0 0 5rpx rgba(255,255,255,.4);
}

.tone-notes .inspire-figure::before,
.tone-appliance .inspire-figure::before,
.tone-food .inspire-figure::before,
.tone-shaver .inspire-figure::before,
.tone-notes .inspire-figure::after,
.tone-appliance .inspire-figure::after,
.tone-food .inspire-figure::after,
.tone-shaver .inspire-figure::after {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.tone-notes .inspire-figure::before {
	left: 20rpx;
	top: 22rpx;
	width: 42rpx;
	height: 72rpx;
	border-radius: 22rpx;
	border: 5rpx solid rgba(136, 191, 198, .75);
	background: rgba(255,255,255,.42);
}

.tone-notes .inspire-figure::after {
	right: 20rpx;
	bottom: 28rpx;
	width: 76rpx;
	height: 9rpx;
	border-radius: 9rpx;
	background: rgba(66, 95, 118, .5);
	box-shadow: 0 20rpx 0 rgba(66,95,118,.34), -50rpx 40rpx 0 rgba(255,255,255,.46);
}

.tone-appliance .inspire-figure {
	top: 54rpx;
	width: 168rpx;
	height: 214rpx;
	border-radius: 18rpx;
	background:
		linear-gradient(90deg, rgba(255,255,255,.78) 0 48%, transparent 49%),
		linear-gradient(180deg, #e8f9ff 0 48%, #fff8ed 49% 100%);
	box-shadow: 0 0 0 5rpx rgba(255,255,255,.38);
}

.tone-appliance .inspire-figure::before {
	left: 53rpx;
	top: 18rpx;
	width: 68rpx;
	height: 74rpx;
	border-radius: 18rpx;
	background: linear-gradient(180deg, #fff, #f0efe8);
	box-shadow: -34rpx 94rpx 0 -18rpx rgba(255,255,255,.9), 42rpx 92rpx 0 -17rpx rgba(255,255,255,.9);
}

.tone-appliance .inspire-figure::after {
	left: 18rpx;
	bottom: 22rpx;
	width: 132rpx;
	height: 8rpx;
	border-radius: 8rpx;
	background: rgba(82, 120, 150, .28);
	box-shadow: 0 -30rpx 0 rgba(82,120,150,.22), 0 -60rpx 0 rgba(82,120,150,.18);
}

.tone-food .inspire-figure {
	top: 66rpx;
	width: 168rpx;
	height: 178rpx;
	border-radius: 22rpx;
	background: transparent;
}

.tone-food .inspire-figure::before {
	left: 22rpx;
	top: 12rpx;
	width: 124rpx;
	height: 124rpx;
	border-radius: 50%;
	border: 12rpx solid #f9c55c;
	background: radial-gradient(circle at 50% 50%, #c75124 0 46rpx, #592b17 47rpx);
	box-shadow: 30rpx 64rpx 0 -18rpx #ef8a35, -28rpx 74rpx 0 -20rpx #ffe1a2;
}

.tone-food .inspire-figure::after {
	left: 12rpx;
	top: 18rpx;
	width: 140rpx;
	height: 116rpx;
	border: 4rpx dashed rgba(255,255,255,.58);
	border-radius: 24rpx;
}

.tone-shaver .inspire-figure {
	top: 62rpx;
	width: 168rpx;
	height: 196rpx;
	border-radius: 16rpx;
	background:
		linear-gradient(180deg, rgba(255,255,255,.18) 0 50%, rgba(255,255,255,0) 51%),
		linear-gradient(90deg, #203a62 0 34%, #0b1324 35% 100%);
}

.tone-shaver .inspire-figure::before {
	left: 65rpx;
	top: 32rpx;
	width: 36rpx;
	height: 102rpx;
	border-radius: 18rpx;
	background: linear-gradient(180deg, #dce8f3, #5ea8e7 52%, #0a1326);
	box-shadow: -42rpx 86rpx 0 -14rpx rgba(255,255,255,.22), 48rpx 86rpx 0 -14rpx rgba(255,255,255,.22);
}

.tone-shaver .inspire-figure::after {
	left: 16rpx;
	bottom: 18rpx;
	width: 136rpx;
	height: 8rpx;
	border-radius: 8rpx;
	background: rgba(130, 191, 246, .48);
	box-shadow: 0 -26rpx 0 rgba(130,191,246,.28);
}

.inspire-title {
	position: absolute;
	left: 18rpx;
	right: 18rpx;
	bottom: 45rpx;
	font-size: 24rpx;
	font-weight: 800;
	color: #fff;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
	text-shadow: 0 3rpx 10rpx rgba(0, 0, 0, 0.2);
}

.inspire-tag {
	position: absolute;
	left: 18rpx;
	bottom: 17rpx;
	font-size: 19rpx;
	font-weight: 700;
	color: rgba(255, 255, 255, 0.86);
}

.category-row {
	position: absolute;
	left: 32rpx;
	right: 20rpx;
	top: calc(var(--status-bar-height) + 300rpx);
	height: 78rpx;
	white-space: nowrap;
	transition: top 0.18s ease;
}

.compact .category-row {
	top: calc(var(--status-bar-height) + 586rpx);
}

@keyframes flame-pulse {
	0%, 100% { transform: scale(1) translateY(0); }
	50% { transform: scale(1.12) translateY(-2rpx); }
}

.category-chip {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	height: 62rpx;
	border-radius: 35rpx;
	background: rgba(255, 255, 255, 0.72);
	border: 2rpx solid #e3e5ea;
	box-shadow: 0 4rpx 12rpx rgba(0, 0, 0, 0.035);
	margin-right: 13rpx;
	padding: 0 27rpx;
	box-sizing: border-box;
	vertical-align: top;
	transition: all 0.16s cubic-bezier(0.25, 0.8, 0.25, 1);
}

.category-chip.active {
	border-color: #20242b;
	background: rgba(255, 255, 255, 0.96);
	transform: scale(1.04);
	box-shadow: 0 6rpx 16rpx rgba(32, 36, 43, 0.08);
}

.category-chip:active {
	transform: scale(0.96);
}

.more-chip {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	height: 62rpx;
	border-radius: 35rpx;
	background: rgba(255, 255, 255, 0.85);
	border: 2rpx solid #ebeef3;
	box-shadow: 0 4rpx 12rpx rgba(0, 0, 0, 0.035);
	margin-right: 13rpx;
	padding: 0 27rpx;
	box-sizing: border-box;
	vertical-align: top;
	transition: all 0.16s ease;
}

.more-chip:active {
	transform: scale(0.92);
}

.category-chip text {
	font-size: 25rpx;
	font-weight: 800;
	color: #20242b;
}

.hot-flame {
	position: relative;
	width: 22rpx;
	height: 25rpx;
	margin-left: 5rpx;
	animation: flame-pulse 1.4s ease-in-out infinite;
}

.hot-flame::before,
.hot-flame::after,
.hot-flame view {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.hot-flame::before {
	left: 4rpx;
	top: 1rpx;
	width: 15rpx;
	height: 21rpx;
	border-radius: 12rpx 12rpx 12rpx 2rpx;
	background: linear-gradient(180deg, #ffbf3f, #ff6a2a);
	transform: rotate(38deg);
}

.hot-flame::after {
	left: 7rpx;
	top: 9rpx;
	width: 9rpx;
	height: 13rpx;
	border-radius: 8rpx 8rpx 8rpx 1rpx;
	background: #fff1a8;
	transform: rotate(35deg);
}

.hot-flame view {
	left: 3rpx;
	top: 9rpx;
	width: 9rpx;
	height: 9rpx;
	border-radius: 8rpx 0 8rpx 8rpx;
	background: #ff8a2d;
}

.more-chip {
	width: 72rpx;
	padding: 0;
	background: rgba(255, 255, 255, 0.85);
	border-color: #ebeef3;
}

.more-chip text {
	font-size: 34rpx;
	color: #22262e;
}

.more-grid {
	display: grid;
	grid-template-columns: repeat(2, 1fr);
	gap: 7rpx;
	width: 38rpx;
	height: 38rpx;
}

.more-grid view {
	border: 4rpx solid #20242b;
	border-radius: 7rpx;
	box-sizing: border-box;
}

.ai-card {
	position: absolute;
	left: 31rpx;
	top: calc(var(--status-bar-height) + 374rpx);
	width: 690rpx;
	height: 272rpx;
	border-radius: 40rpx;
	padding: 4rpx;
	background: linear-gradient(120deg, #8de970 0%, #4ed9d2 52%, #44aaff 100%);
	box-shadow: 0 20rpx 46rpx rgba(74, 159, 199, 0.16);
	box-sizing: border-box;
	transition: transform 0.18s ease, box-shadow 0.18s ease;
}

.ai-card.has-asset {
	height: 472rpx;
}

.prompt-active .ai-card {
	height: 392rpx;
}

.asset-active.prompt-active .ai-card.has-asset {
	height: 472rpx;
}

.asset-active.long-prompt .ai-card.has-asset {
	height: 548rpx;
}

.compact .ai-card {
	top: calc(var(--status-bar-height) + 680rpx);
}

.compact .ai-card.has-asset {
	height: 404rpx;
}

.compact.long-prompt .ai-card.has-asset {
	height: 438rpx;
}

.compact .ai-card.has-asset .prompt-input.with-thumb {
	height: 94rpx;
}

.compact.long-prompt .ai-card.has-asset .prompt-input.with-thumb {
	height: 128rpx;
}

.ai-card.focused {
	box-shadow: 0 24rpx 58rpx rgba(74, 159, 199, 0.24);
}

.ai-card-inner {
	position: relative;
	width: 100%;
	height: 100%;
	border-radius: 36rpx;
	background: rgba(248, 250, 255, 0.94);
}

.ai-tag {
	position: absolute;
	left: 24rpx;
	top: 22rpx;
	height: 52rpx;
	min-width: 148rpx;
	border-radius: 33rpx;
	background: #eff1f6;
	display: flex;
	align-items: center;
	justify-content: center;
	padding: 0 18rpx;
	box-sizing: border-box;
}

.ai-tag text {
	font-size: 24rpx;
	font-weight: 700;
	color: #20242b;
}

@keyframes spin-atom-one {
	0% { transform: translate(-50%, -50%) rotate(0deg); }
	100% { transform: translate(-50%, -50%) rotate(360deg); }
}

@keyframes spin-atom-two {
	0% { transform: translate(-50%, -50%) rotate(60deg); }
	100% { transform: translate(-50%, -50%) rotate(420deg); }
}

@keyframes spin-atom-three {
	0% { transform: translate(-50%, -50%) rotate(-60deg); }
	100% { transform: translate(-50%, -50%) rotate(300deg); }
}

@keyframes pulse-nucleus {
	0%, 100% { transform: translate(-50%, -50%) scale(1); background: #20242b; }
	50% { transform: translate(-50%, -50%) scale(1.4); background: #5f5cff; }
}

.atom-icon {
	position: relative;
	width: 31rpx;
	height: 31rpx;
	margin-right: 8rpx;
	color: #20242b;
	flex-shrink: 0;
}

.atom-icon::before,
.atom-icon::after,
.atom-icon view {
	content: '';
	position: absolute;
	left: 50%;
	top: 50%;
	width: 27rpx;
	height: 13rpx;
	border: 3rpx solid currentColor;
	border-radius: 50%;
	box-sizing: border-box;
	transform-origin: center;
}

.atom-icon::before {
	animation: spin-atom-one 8s linear infinite;
}

.atom-icon::after {
	animation: spin-atom-two 8s linear infinite;
}

.atom-icon view {
	animation: spin-atom-three 8s linear infinite;
}

.atom-icon view::after {
	content: '';
	position: absolute;
	left: 50%;
	top: 50%;
	width: 7rpx;
	height: 7rpx;
	border-radius: 50%;
	transform: translate(-50%, -50%);
	animation: pulse-nucleus 2s ease-in-out infinite;
}

.asset-thumbs {
	position: absolute;
	left: 26rpx;
	top: 91rpx;
	height: 98rpx;
	display: flex;
	align-items: center;
	gap: 18rpx;
	z-index: 3;
}

.asset-chip {
	position: relative;
	width: 88rpx;
	height: 88rpx;
	border-radius: 14rpx;
	background: #fff;
	overflow: visible;
	box-shadow: 0 6rpx 14rpx rgba(32, 36, 43, 0.08);
	flex-shrink: 0;
}

.asset-chip:nth-child(n + 4) {
	display: none;
}

.asset-art {
	position: relative;
	width: 100%;
	height: 100%;
	border-radius: 14rpx;
	overflow: hidden;
}

.asset-img {
	display: block;
	background: #edf1f7;
}

.art-dress {
	background: linear-gradient(135deg, #f2e7ff 0 28%, #d4b9fa 29% 60%, #efdfd8 61% 100%);
}

.art-orange {
	background: linear-gradient(135deg, #fff 0 34%, #ef6034 35% 70%, #2b2f38 71% 100%);
}

.art-green {
	background: linear-gradient(135deg, #fbf0e5 0 40%, #b9e3c2 41% 100%);
}

.art-hoodie {
	background: linear-gradient(135deg, #f7fbff 0 28%, #d9f1ff 29% 55%, #a9def6 56% 100%);
}

.art-shirt {
	background: linear-gradient(135deg, #f6fbff 0 34%, #bedff4 35% 70%, #7cb4dc 71% 100%);
}

.art-model {
	background: linear-gradient(135deg, #d9edff 0 35%, #e7b48d 36% 55%, #75b5dc 56% 100%);
}

.art-perfume {
	background: radial-gradient(circle at 62% 50%, rgba(255, 228, 190, 0.95) 0 24rpx, transparent 26rpx), linear-gradient(135deg, #fff7f2, #e7c3b9);
}

.art-video {
	background: linear-gradient(135deg, #cbe2ff 0 38%, #1b2639 39% 72%, #e9c0a3 73% 100%);
}

.art-appliance {
	background:
		radial-gradient(circle at 52% 44%, rgba(255,255,255,.92) 0 25rpx, transparent 27rpx),
		linear-gradient(135deg, #d9f4ff 0 48%, #f7f0df 49% 100%);
}

.art-shaver {
	background:
		radial-gradient(circle at 50% 46%, rgba(85, 166, 240, .55) 0 22rpx, transparent 24rpx),
		linear-gradient(135deg, #0f1b33 0 44%, #21446d 45% 72%, #d7e2ef 73% 100%);
}

.asset-art::after {
	content: '';
	position: absolute;
	left: 30rpx;
	top: 18rpx;
	width: 30rpx;
	height: 54rpx;
	border-radius: 15rpx 15rpx 8rpx 8rpx;
	background: rgba(255, 255, 255, 0.54);
}

.asset-img::after {
	display: none;
}

.art-hoodie::after,
.art-shirt::after {
	left: 24rpx;
	top: 14rpx;
	width: 42rpx;
	height: 54rpx;
	border-radius: 18rpx 18rpx 8rpx 8rpx;
	background: rgba(255, 255, 255, 0.72);
}

.art-model::after,
.art-video::after {
	left: 31rpx;
	top: 15rpx;
	width: 28rpx;
	height: 55rpx;
	border-radius: 16rpx 16rpx 8rpx 8rpx;
	background: rgba(255, 245, 236, 0.74);
}

.art-appliance::after {
	left: 28rpx;
	top: 17rpx;
	width: 34rpx;
	height: 44rpx;
	border-radius: 12rpx;
	background: rgba(255,255,255,.9);
	box-shadow: 0 34rpx 0 -20rpx rgba(96, 124, 142, .25);
}

.art-shaver::after {
	left: 36rpx;
	top: 12rpx;
	width: 18rpx;
	height: 58rpx;
	border-radius: 10rpx;
	background: linear-gradient(180deg, #e7eff7, #62a9e6 58%, #13213a);
}

.asset-remove {
	position: absolute;
	right: -9rpx;
	top: -9rpx;
	width: 28rpx;
	height: 28rpx;
	border-radius: 50%;
	background: rgba(54, 61, 70, 0.78);
	display: flex;
	align-items: center;
	justify-content: center;
	color: #fff;
}

.asset-remove .close-icon {
	width: 16rpx;
	height: 16rpx;
}

.asset-remove .close-icon::before,
.asset-remove .close-icon::after {
	width: 17rpx;
	height: 3rpx;
}

.prompt-input {
	position: absolute;
	left: 24rpx;
	right: 24rpx;
	top: 108rpx;
	height: 88rpx;
	font-size: 29rpx;
	line-height: 42rpx;
	font-weight: 600;
	color: #20242b;
	z-index: 2;
}

.prompt-active .prompt-input {
	height: 174rpx;
}

.prompt-input.with-thumb {
	left: 30rpx;
	right: 30rpx;
	top: 206rpx;
	height: 154rpx;
}

.asset-active.long-prompt .prompt-input.with-thumb {
	height: 244rpx;
}

.prompt-placeholder {
	color: #b9bdc6;
	font-weight: 500;
}

.prompt-static {
	overflow: hidden;
}

.prompt-static text {
	display: block;
	font-size: 29rpx;
	line-height: 42rpx;
	font-weight: 600;
	color: #20242b;
}

.prompt-static .muted {
	color: #b9bdc6;
	font-weight: 500;
}

.ai-actions {
	position: absolute;
	left: 42rpx;
	right: 12rpx;
	bottom: 10rpx;
	height: 84rpx;
	display: flex;
	align-items: center;
	justify-content: space-between;
}

.quick-icons {
	display: flex;
	align-items: center;
	gap: 53rpx;
}

.quick-icons text {
	font-size: 40rpx;
	font-weight: 500;
	color: #20242b;
}

.send-actions {
	display: flex;
	align-items: center;
	gap: 8rpx;
}

.round {
	width: 82rpx;
	height: 82rpx;
	border-radius: 50%;
	display: flex;
	align-items: center;
	justify-content: center;
}

.round.light {
	background: #eff1f4;
}

.round.dark {
	background: #909398;
}

.round.dark.ready {
	background: #050506;
}

.round text {
	font-size: 36rpx;
	color: #20242b;
}

.round.dark text {
	color: #fff;
	font-size: 32rpx;
}

.func-grid {
	position: absolute;
	left: 22rpx;
	right: 22rpx;
	top: calc(var(--status-bar-height) + 748rpx);
	display: grid;
	grid-template-columns: repeat(4, 1fr);
	row-gap: 30rpx;
}

.asset-active .func-grid {
	top: calc(var(--status-bar-height) + 954rpx);
}

.prompt-active .func-grid {
	top: calc(var(--status-bar-height) + 876rpx);
}

.asset-active.prompt-active .func-grid {
	top: calc(var(--status-bar-height) + 954rpx);
}

.asset-active.long-prompt .func-grid {
	top: calc(var(--status-bar-height) + 1032rpx);
}

.compact .func-grid,
.compact .top-fade,
.compact .commerce-banner {
	display: none;
}

.top-fade {
	position: absolute;
	left: 0;
	right: 0;
	top: calc(var(--status-bar-height) + 666rpx);
	height: 90rpx;
	background: linear-gradient(180deg, rgba(255, 255, 255, 0), #fff 72%);
	pointer-events: none;
}

.asset-active .top-fade {
	top: calc(var(--status-bar-height) + 874rpx);
}

.prompt-active .top-fade {
	top: calc(var(--status-bar-height) + 794rpx);
}

.asset-active.prompt-active .top-fade {
	top: calc(var(--status-bar-height) + 874rpx);
}

.asset-active.long-prompt .top-fade {
	top: calc(var(--status-bar-height) + 964rpx);
}

.compact-toggle {
	position: absolute;
	left: 50%;
	top: calc(var(--status-bar-height) + 674rpx);
	width: 72rpx;
	height: 44rpx;
	border-radius: 24rpx;
	background: rgba(247, 248, 251, 0.95);
	display: flex;
	align-items: center;
	justify-content: center;
	transform: translateX(-50%);
	z-index: 6;
	box-shadow: 0 6rpx 18rpx rgba(32, 36, 43, 0.05);
}

.asset-active .compact-toggle {
	top: calc(var(--status-bar-height) + 886rpx);
}

.prompt-active .compact-toggle {
	top: calc(var(--status-bar-height) + 812rpx);
}

.asset-active.prompt-active .compact-toggle {
	top: calc(var(--status-bar-height) + 886rpx);
}

.asset-active.long-prompt .compact-toggle {
	top: calc(var(--status-bar-height) + 968rpx);
}

.compact .compact-toggle {
	top: calc(var(--status-bar-height) + 984rpx);
}

.compact.prompt-active .compact-toggle {
	top: calc(var(--status-bar-height) + 1118rpx);
}

.compact.asset-active .compact-toggle {
	top: calc(var(--status-bar-height) + 1112rpx);
}

.compact.asset-active.long-prompt .compact-toggle {
	top: calc(var(--status-bar-height) + 1148rpx);
}

.toggle-chevron {
	width: 17rpx;
	height: 17rpx;
	border-right: 5rpx solid #20242b;
	border-bottom: 5rpx solid #20242b;
	box-sizing: border-box;
}

.toggle-chevron.down {
	margin-top: -7rpx;
	transform: rotate(45deg);
}

.toggle-chevron.up {
	margin-top: 9rpx;
	transform: rotate(-135deg);
}

.func-item {
	position: relative;
	height: 148rpx;
	display: flex;
	flex-direction: column;
	align-items: center;
	transition: transform 0.16s cubic-bezier(0.25, 0.8, 0.25, 1);
}

.func-item:active {
	transform: scale(0.95);
}

.func-icon {
	position: relative;
	width: 110rpx;
	height: 110rpx;
	border-radius: 50%;
	background: #f7f8fd;
	display: flex;
	align-items: center;
	justify-content: center;
	transition: all 0.16s ease;
	box-shadow: 0 4rpx 12rpx rgba(191, 210, 236, 0.15);
}

.func-item:active .func-icon {
	background: #eef1fc;
	box-shadow: 0 2rpx 6rpx rgba(191, 210, 236, 0.25);
}

.func-symbol {
	position: relative;
	width: 54rpx;
	height: 54rpx;
	color: #20242b;
}

.func-symbol::before,
.func-symbol::after {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.symbol-cards::before {
	left: 11rpx;
	top: 7rpx;
	width: 31rpx;
	height: 42rpx;
	border: 5rpx solid currentColor;
	border-radius: 9rpx;
	transform: rotate(-11deg);
}
.symbol-cards::after {
	left: 21rpx;
	top: 4rpx;
	width: 28rpx;
	height: 39rpx;
	border: 5rpx solid currentColor;
	border-radius: 8rpx;
	transform: rotate(10deg);
}
.symbol-cutout::before {
	left: 6rpx;
	top: 6rpx;
	width: 42rpx;
	height: 42rpx;
	border: 5rpx dashed currentColor;
	border-radius: 50%;
}
.symbol-cutout::after {
	right: 2rpx;
	bottom: 2rpx;
	width: 0;
	height: 0;
	border-left: 18rpx solid currentColor;
	border-top: 12rpx solid transparent;
	border-bottom: 12rpx solid transparent;
	transform: rotate(-35deg);
}
.symbol-eraser::before {
	left: 8rpx;
	top: 17rpx;
	width: 38rpx;
	height: 24rpx;
	border: 5rpx solid currentColor;
	border-radius: 7rpx;
	transform: rotate(-42deg);
}
.symbol-eraser::after {
	left: 5rpx;
	bottom: 7rpx;
	width: 46rpx;
	height: 5rpx;
	border-radius: 3rpx;
	background: currentColor;
}
.symbol-file::before {
	left: 10rpx;
	top: 5rpx;
	width: 36rpx;
	height: 44rpx;
	border: 5rpx solid currentColor;
	border-radius: 5rpx;
}
.symbol-file::after {
	right: 7rpx;
	top: 4rpx;
	width: 16rpx;
	height: 16rpx;
	border-left: 5rpx solid currentColor;
	border-bottom: 5rpx solid currentColor;
	background: #f7f8fd;
}
.symbol-image::before {
	left: 6rpx;
	top: 10rpx;
	width: 45rpx;
	height: 36rpx;
	border: 5rpx solid currentColor;
	border-radius: 8rpx;
}
.symbol-image::after {
	left: 13rpx;
	bottom: 12rpx;
	width: 29rpx;
	height: 17rpx;
	border-left: 5rpx solid currentColor;
	border-top: 5rpx solid currentColor;
	transform: rotate(45deg);
}
.symbol-video::before {
	left: 8rpx;
	top: 11rpx;
	width: 39rpx;
	height: 32rpx;
	border: 5rpx solid currentColor;
	border-radius: 7rpx;
}
.symbol-video::after {
	right: 1rpx;
	top: 19rpx;
	width: 0;
	height: 0;
	border-left: 15rpx solid currentColor;
	border-top: 10rpx solid transparent;
	border-bottom: 10rpx solid transparent;
}
.symbol-detail::before {
	left: 11rpx;
	top: 6rpx;
	width: 34rpx;
	height: 43rpx;
	border: 5rpx solid currentColor;
	border-radius: 7rpx;
}
.symbol-detail::after {
	left: 20rpx;
	top: 18rpx;
	width: 18rpx;
	height: 5rpx;
	border-radius: 3rpx;
	background: currentColor;
	box-shadow: 0 11rpx 0 currentColor, 0 22rpx 0 currentColor;
}
.quick {
	position: relative;
	width: 44rpx;
	height: 44rpx;
	color: #20242b;
}
.quick::before,
.quick::after,
.mic-icon::before,
.mic-icon::after,
.send-icon::before,
.send-icon::after {
	content: '';
	position: absolute;
	box-sizing: border-box;
}
.quick.add::before {
	left: 4rpx;
	top: 4rpx;
	width: 36rpx;
	height: 36rpx;
	border: 5rpx solid currentColor;
	border-radius: 50%;
}
.quick.add::after {
	left: 19rpx;
	top: 11rpx;
	width: 5rpx;
	height: 22rpx;
	background: currentColor;
	box-shadow: -8rpx 8rpx 0 -2rpx currentColor, 8rpx 8rpx 0 -2rpx currentColor;
}
.quick.material::before {
	left: 7rpx;
	top: 4rpx;
	width: 8rpx;
	height: 36rpx;
	border-radius: 4rpx;
	background: currentColor;
	box-shadow: 12rpx 0 0 currentColor, 24rpx 0 0 currentColor;
}
.quick.material::after {
	left: 31rpx;
	top: 5rpx;
	width: 8rpx;
	height: 35rpx;
	border-radius: 4rpx;
	border: 3rpx solid currentColor;
	transform: rotate(-16deg);
}
.quick.magic::before {
	left: 5rpx;
	top: 5rpx;
	width: 34rpx;
	height: 34rpx;
	border: 5rpx solid currentColor;
	border-radius: 11rpx;
	transform: rotate(45deg);
}
.quick.magic::after {
	left: 19rpx;
	top: 10rpx;
	width: 6rpx;
	height: 24rpx;
	background: currentColor;
	box-shadow: -9rpx 9rpx 0 -2rpx currentColor, 9rpx 9rpx 0 -2rpx currentColor;
}
.mic-icon {
	position: relative;
	width: 46rpx;
	height: 46rpx;
}
.mic-icon::before {
	left: 15rpx;
	top: 2rpx;
	width: 17rpx;
	height: 28rpx;
	border: 5rpx solid #20242b;
	border-radius: 12rpx;
}
.mic-icon::after {
	left: 8rpx;
	top: 20rpx;
	width: 30rpx;
	height: 19rpx;
	border: 5rpx solid #20242b;
	border-top: 0;
	border-radius: 0 0 18rpx 18rpx;
	box-shadow: 10rpx 19rpx 0 -8rpx #20242b;
}
.send-icon {
	position: relative;
	width: 44rpx;
	height: 44rpx;
}
.send-icon::before {
	left: 7rpx;
	top: 8rpx;
	width: 0;
	height: 0;
	border-left: 31rpx solid #fff;
	border-top: 18rpx solid transparent;
	border-bottom: 18rpx solid transparent;
	transform: rotate(-18deg);
}

.hd-mark {
	border: 4rpx solid #20242b;
	border-radius: 9rpx;
	height: 36rpx;
	min-width: 49rpx;
	display: flex;
	align-items: center;
	justify-content: center;
	padding: 0 5rpx;
	box-sizing: border-box;
}

.hd-mark text {
	font-size: 22rpx;
	font-weight: 900;
}

.new-tag {
	position: absolute;
	right: -7rpx;
	top: -4rpx;
	width: 55rpx;
	height: 26rpx;
	border-radius: 13rpx;
	background: linear-gradient(90deg, #61cbff, #1ef690);
	display: flex;
	align-items: center;
	justify-content: center;
}

.new-tag text {
	font-size: 16rpx;
	font-weight: 900;
	color: #081019;
}

.func-label {
	margin-top: 13rpx;
	font-size: 24rpx;
	color: #20242b;
	font-weight: 500;
}


.commerce-banner {
	position: absolute;
	left: 20rpx;
	top: calc(var(--status-bar-height) + 1184rpx);
	width: 710rpx;
	height: 132rpx;
	border-radius: 17rpx;
	background:
		radial-gradient(circle at 91% 50%, rgba(255, 70, 198, 0.18), transparent 16%),
		linear-gradient(90deg, #d9fbff 0%, #b8f2ff 52%, #e9fbff 100%);
	overflow: hidden;
	box-shadow: 0 8rpx 24rpx rgba(62, 183, 218, 0.1);
}

.asset-active .commerce-banner {
	top: calc(var(--status-bar-height) + 1380rpx);
}

.prompt-active .commerce-banner {
	top: calc(var(--status-bar-height) + 1312rpx);
}

.asset-active.prompt-active .commerce-banner {
	top: calc(var(--status-bar-height) + 1380rpx);
}

.asset-active.long-prompt .commerce-banner {
	top: calc(var(--status-bar-height) + 1458rpx);
}

.banner-glow {
	position: absolute;
	left: 0;
	top: 7rpx;
	width: 245rpx;
	height: 124rpx;
	background: radial-gradient(ellipse at 20% 50%, rgba(123, 217, 255, 0.4), rgba(123, 217, 255, 0));
}

.banner-copy {
	position: absolute;
	left: 46rpx;
	top: 32rpx;
	display: flex;
	flex-direction: column;
	z-index: 2;
}

.banner-title {
	font-size: 34rpx;
	line-height: 1;
	color: #004d83;
	font-weight: 900;
	letter-spacing: 1rpx;
}

.banner-sub {
	margin-top: 9rpx;
	font-size: 18rpx;
	color: #1775a7;
	font-weight: 700;
	max-width: 266rpx;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.agent {
	position: absolute;
	left: 302rpx;
	top: 29rpx;
	width: 64rpx;
	height: 29rpx;
	border-radius: 7rpx;
	background: #306dff;
	display: flex;
	align-items: center;
	justify-content: center;
}

.agent text {
	font-size: 16rpx;
	font-weight: 700;
	color: #fff;
}

.one-click {
	position: absolute;
	right: 20rpx;
	top: 27rpx;
	width: 80rpx;
	height: 80rpx;
	border-radius: 50%;
	background: linear-gradient(135deg, #6ebeff, #3184ff);
	display: flex;
	align-items: center;
	justify-content: center;
	z-index: 3;
	box-shadow: 0 6rpx 14rpx rgba(35, 111, 230, 0.2);
}

.one-click text {
	font-size: 18rpx;
	line-height: 21rpx;
	text-align: center;
	font-weight: 900;
	color: #fff;
	white-space: pre-line;
}

.product-card {
	position: absolute;
	left: 422rpx;
	top: 17rpx;
	width: 136rpx;
	height: 98rpx;
	border-radius: 8rpx;
	background: linear-gradient(180deg, #111c31 0%, #0b1120 100%);
	box-shadow: 0 4rpx 14rpx rgba(0, 80, 140, 0.1);
	overflow: hidden;
}

.product-title {
	position: absolute;
	left: 8rpx;
	top: 8rpx;
	font-size: 16rpx;
	color: #fff;
	font-weight: 700;
}

.shaver {
	position: absolute;
	left: 56rpx;
	top: 32rpx;
	width: 17rpx;
	height: 48rpx;
	border-radius: 10rpx;
	background: linear-gradient(135deg, #6cc8ff 0%, #1e8ae6 100%);
	box-shadow: inset 1rpx 1rpx 0 rgba(255, 255, 255, 0.4), 0 4rpx 8rpx rgba(30, 138, 230, 0.25);
}

.shaver::before {
	content: '';
	position: absolute;
	left: -5rpx;
	top: -10rpx;
	width: 28rpx;
	height: 15rpx;
	border-radius: 8rpx;
	background: linear-gradient(180deg, #ffffff 0%, #d5ebff 100%);
	box-shadow: 0 2rpx 4rpx rgba(0, 0, 0, 0.1);
}

.mini-tile {
	position: absolute;
	width: 35rpx;
	height: 32rpx;
	border-radius: 5rpx;
	background: rgba(255, 255, 255, 0.18);
}

.mini-tile.a {
	right: 8rpx;
	top: 14rpx;
}

.mini-tile.b {
	right: 8rpx;
	bottom: 9rpx;
	background: rgba(97, 190, 255, 0.26);
}

.video-card {
	position: absolute;
	left: 566rpx;
	top: 25rpx;
	width: 68rpx;
	height: 80rpx;
	border-radius: 8rpx;
	background: linear-gradient(180deg, #f2e2d7, #b7d8ef);
}

.person {
	position: absolute;
	left: 18rpx;
	top: 16rpx;
	width: 25rpx;
	height: 39rpx;
	border-radius: 18rpx 18rpx 8rpx 8rpx;
	background: #d6b395;
}

.arrow-curve {
	position: absolute;
	left: 378rpx;
	top: 62rpx;
	width: 38rpx;
	height: 20rpx;
	border-top: 4rpx solid #1c86c8;
	border-radius: 50%;
}

.home-tabs {
	position: absolute;
	left: 24rpx;
	right: 23rpx;
	height: 58rpx;
	display: flex;
	align-items: flex-start;
}

.home-tabs text {
	margin-right: 68rpx;
	font-size: 29rpx;
	font-weight: 500;
	color: #9b9ea4;
	line-height: 43rpx;
	white-space: nowrap;
	transition: color 0.14s ease, font-weight 0.14s ease;
}

.home-tabs text.active {
	font-size: 33rpx;
	font-weight: 800;
	color: #20242b;
}

.home-tabs .tabs-down {
	position: absolute;
	right: 0;
	top: 8rpx;
	width: 18rpx;
	height: 18rpx;
	border-right: 4rpx solid #20242b;
	border-bottom: 4rpx solid #20242b;
	transform: rotate(45deg);
	box-sizing: border-box;
}

.tab-line {
	position: absolute;
	left: 13rpx;
	bottom: 0;
	width: 73rpx;
	height: 7rpx;
	border-radius: 4rpx;
	background: #20242b;
	transition: transform 0.16s ease, width 0.16s ease;
}

.tab-line.line-1 {
	width: 112rpx;
	transform: translateX(135rpx);
}

.tab-line.line-2 {
	width: 112rpx;
	transform: translateX(300rpx);
}

.tab-line.line-3 {
	width: 112rpx;
	transform: translateX(458rpx);
}

.search-bar {
	position: absolute;
	left: 28rpx;
	right: 28rpx;
	top: 18rpx;
	height: 61rpx;
	border-radius: 31rpx;
	border: 2rpx solid #eef0f4;
	background: #f8f9fc;
	box-sizing: border-box;
	display: flex;
	align-items: center;
	padding: 0 24rpx 0 31rpx;
	box-shadow: 0 0 0 rgba(32, 36, 43, 0);
	transform: translateZ(0);
	transition: transform 0.18s ease, box-shadow 0.18s ease, background 0.18s ease;
	will-change: transform;
}

.scroll-stage-1 .search-bar,
.scroll-stage-2 .search-bar {
	transform: translate3d(0, -4rpx, 0);
	box-shadow: 0 10rpx 24rpx rgba(32, 36, 43, 0.05);
	background: #fff;
}

.search-mark {
	width: 38rpx;
	height: 38rpx;
	display: flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;
}

.search-lens.feed {
	width: 24rpx;
	height: 24rpx;
	border-width: 3rpx;
	border-color: #8b9096;
}

.search-lens.feed::after {
	right: -8rpx;
	bottom: -6rpx;
	width: 13rpx;
	height: 3rpx;
	background: #8b9096;
}

.search-input {
	flex: 1;
	margin-left: 16rpx;
	height: 65rpx;
	font-size: 26rpx;
	font-weight: 500;
	color: #20242b;
}

.search-input-static {
	display: flex;
	align-items: center;
	overflow: hidden;
}

.search-input-static text {
	font-size: 26rpx;
	font-weight: 500;
	color: #20242b;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.search-input-static .muted {
	color: #8b9096;
}

.search-placeholder {
	color: #8b9096;
}

.feed-camera-trigger {
	margin-left: auto;
}

.feed-tabs {
	top: 112rpx;
	transition: transform 0.18s ease;
	will-change: transform;
}

.scroll-stage-1 .feed-tabs,
.scroll-stage-2 .feed-tabs {
	transform: translate3d(0, -3rpx, 0);
}

.filter-row {
	position: absolute;
	left: 13rpx;
	right: 21rpx;
	top: 196rpx;
	display: flex;
	align-items: center;
	transition: transform 0.18s ease, opacity 0.18s ease;
	will-change: transform;
}

.scroll-stage-1 .filter-row,
.scroll-stage-2 .filter-row {
	transform: translate3d(0, -4rpx, 0);
}

.filter-item,
.filter-sort {
	display: flex;
	align-items: center;
	margin-right: 36rpx;
}

.filter-sort {
	margin-left: auto;
	margin-right: 0;
}

.filter-item text,
.filter-sort text {
	font-size: 26rpx;
	color: #8e949a;
	font-weight: 500;
}

.filter-item.active text,
.filter-sort.active text {
	color: #20242b;
	font-weight: 800;
}

.filter-item.active .filter-arrow,
.filter-sort.active .filter-arrow {
	border-color: #20242b;
	transform: rotate(-135deg);
	margin-top: 6rpx;
}

.filter-arrow {
	margin-left: 8rpx;
	width: 10rpx;
	height: 10rpx;
	border-right: 3rpx solid #8e949a;
	border-bottom: 3rpx solid #8e949a;
	transform: rotate(45deg);
	box-sizing: border-box;
	margin-top: -4rpx;
	flex-shrink: 0;
	transition: transform 0.16s ease, border-color 0.16s ease, margin-top 0.16s ease;
}

.poster-board {
	position: absolute;
	left: 0;
	top: 0;
	width: 750rpx;
	height: 1528rpx;
	transition: transform 0.18s ease;
	will-change: transform;
}

.scroll-stage-1 .poster-board {
	transform: translate3d(0, -4rpx, 0);
}

.scroll-stage-2 .poster-board {
	transform: translate3d(0, -8rpx, 0);
}

.poster {
	position: absolute;
	width: 225rpx;
	border-radius: 13rpx;
	border: 2rpx solid #e6e7ea;
	box-sizing: border-box;
	overflow: hidden;
	transition: left 0.18s ease, top 0.18s ease, transform 0.16s ease, box-shadow 0.16s ease;
	will-change: transform;
}

.poster:active {
	transform: scale(0.985);
	box-shadow: 0 10rpx 28rpx rgba(32, 36, 43, 0.08);
}

.poster::after {
	content: '';
	position: absolute;
	right: 10rpx;
	bottom: 10rpx;
	width: 42rpx;
	height: 42rpx;
	border-radius: 50%;
	background: rgba(255, 255, 255, 0.86);
	box-shadow: 0 6rpx 16rpx rgba(32, 36, 43, 0.1);
	z-index: 8;
}

.poster::before {
	content: '';
	position: absolute;
	right: 24rpx;
	bottom: 24rpx;
	width: 0;
	height: 0;
	border-left: 15rpx solid #20242b;
	border-top: 9rpx solid transparent;
	border-bottom: 9rpx solid transparent;
	z-index: 9;
	transform: translateX(2rpx);
}

.poster.slot-0 { left: 21rpx; top: 270rpx; }
.poster.slot-1 { left: 264rpx; top: 270rpx; }
.poster.slot-2 { left: 507rpx; top: 270rpx; }
.poster.slot-3 { left: 21rpx; top: 591rpx; }
.poster.slot-4 { left: 264rpx; top: 591rpx; }
.poster.slot-5 { left: 507rpx; top: 591rpx; }
.poster.slot-6 { left: 21rpx; top: 1012rpx; }
.poster.slot-7 { left: 264rpx; top: 834rpx; }
.poster.slot-8 { left: 507rpx; top: 911rpx; }
.poster.slot-9 { left: 264rpx; top: 1144rpx; }
.poster.slot-hidden {
	left: 21rpx;
	top: 270rpx;
	pointer-events: none;
}

.social {
	left: 21rpx;
	top: 270rpx;
	height: 305rpx;
	background: linear-gradient(180deg, #050508 0%, #061a47 72%, #5247ff 100%);
}

.early {
	left: 264rpx;
	top: 270rpx;
	height: 305rpx;
	background: #fff;
}

.toddler-full {
	left: 507rpx;
	top: 270rpx;
	height: 305rpx;
	background: #fafaf7;
}

.red-long {
	left: 21rpx;
	top: 591rpx;
	height: 403rpx;
	background: linear-gradient(180deg, #d71920, #8b0004);
}

.price {
	left: 264rpx;
	top: 591rpx;
	height: 227rpx;
	background: linear-gradient(180deg, #c81e2e, #a90510);
}

.melon {
	left: 507rpx;
	top: 591rpx;
	height: 302rpx;
	background: #fffdf2;
}

.graduate {
	left: 21rpx;
	top: 1012rpx;
	height: 310rpx;
	background: linear-gradient(180deg, #58d4d4, #f6c8d8);
}

.write {
	left: 264rpx;
	top: 834rpx;
	height: 292rpx;
	background: #fff;
}

.summer {
	left: 507rpx;
	top: 911rpx;
	height: 487rpx;
	background: #f7ff8e;
}

.luck {
	left: 264rpx;
	top: 1144rpx;
	height: 401rpx;
	background: #f9e2e2;
}

.tiny-brand {
	position: absolute;
	left: 18rpx;
	top: 16rpx;
	font-size: 10rpx;
	font-weight: 700;
	color: #fff;
	display: flex;
	align-items: center;
	gap: 4rpx;
	z-index: 2;
}

.tiny-brand.dark {
	color: #1c1c1c;
	font-size: 12rpx;
}

.brand-grid {
	position: relative;
	width: 12rpx;
	height: 12rpx;
	border-radius: 2rpx;
	border: 2rpx solid currentColor;
	box-sizing: border-box;
	flex-shrink: 0;
}

.brand-grid::before,
.brand-grid::after {
	content: '';
	position: absolute;
	background: currentColor;
}

.brand-grid::before {
	left: 3rpx;
	top: 0;
	width: 2rpx;
	height: 10rpx;
}

.brand-grid::after {
	left: 0;
	top: 3rpx;
	width: 10rpx;
	height: 2rpx;
}

.social-title {
	position: absolute;
	left: 46rpx;
	top: 57rpx;
	white-space: pre-line;
	font-size: 36rpx;
	line-height: 33rpx;
	font-weight: 900;
	color: #fff;
}

.real-tag {
	position: absolute;
	left: 130rpx;
	top: 81rpx;
	font-size: 15rpx;
	font-weight: 800;
	color: #54e6ff;
}

.social-sub {
	position: absolute;
	left: 70rpx;
	top: 135rpx;
	font-size: 10rpx;
	font-weight: 600;
	color: #fff;
}

.photo-box {
	position: absolute;
	left: 68rpx;
	top: 166rpx;
	width: 121rpx;
	height: 122rpx;
	border-radius: 8rpx;
	border: 4rpx solid #fff;
	background: linear-gradient(180deg, #edeef6, #dbd5f2);
}

.avatar-head {
	position: absolute;
	left: 47rpx;
	top: 26rpx;
	width: 41rpx;
	height: 47rpx;
	border-radius: 50%;
	background: #e6b48c;
}

.avatar-hair {
	position: absolute;
	left: 36rpx;
	top: 16rpx;
	width: 64rpx;
	height: 34rpx;
	border-radius: 18rpx;
	background: #6a432e;
}

.avatar-body {
	position: absolute;
	left: 34rpx;
	top: 75rpx;
	width: 68rpx;
	height: 50rpx;
	border-radius: 13rpx;
	background: #8ea2de;
}

.hand-item {
	position: absolute;
	left: 13rpx;
	top: 46rpx;
	width: 29rpx;
	height: 29rpx;
	border-radius: 50%;
	background: #b45a24;
}

.early-pink,
.early-black {
	position: absolute;
	font-weight: 900;
	color: #030303;
}

.early-pink {
	left: 33rpx;
	top: 57rpx;
	font-size: 46rpx;
	line-height: 46rpx;
	color: #f48bc8;
}

.early-black {
	font-size: 51rpx;
	line-height: 51rpx;
}

.early-black.one {
	left: 60rpx;
	top: 117rpx;
}

.early-black.two {
	left: 51rpx;
	top: 176rpx;
}

.pink-stroke {
	position: absolute;
	left: 42rpx;
	top: 195rpx;
	width: 141rpx;
	height: 15rpx;
	border-radius: 8rpx;
	background: rgba(245, 159, 209, 0.31);
	transform: rotate(-2deg);
}

.note-line {
	position: absolute;
	left: 0;
	width: 225rpx;
	height: 2rpx;
	background: #e8e8e8;
}

.note-line:nth-child(1) { top: 14rpx; }
.note-line:nth-child(2) { top: 30rpx; }
.note-line:nth-child(3) { top: 46rpx; }
.note-line:nth-child(4) { top: 62rpx; }
.note-line:nth-child(5) { top: 78rpx; }
.note-line:nth-child(6) { top: 94rpx; }
.note-line:nth-child(7) { top: 110rpx; }
.note-line:nth-child(8) { top: 126rpx; }
.note-line:nth-child(9) { top: 142rpx; }
.note-line:nth-child(10) { top: 158rpx; }
.note-line:nth-child(11) { top: 174rpx; }
.note-line:nth-child(12) { top: 190rpx; }
.note-line:nth-child(13) { top: 206rpx; }
.note-line:nth-child(14) { top: 222rpx; }
.note-line:nth-child(15) { top: 238rpx; }
.note-line:nth-child(16) { top: 254rpx; }
.note-line:nth-child(17) { top: 270rpx; }
.note-line:nth-child(18) { top: 286rpx; }

.purple-ring {
	position: absolute;
	left: 28rpx;
	top: 130rpx;
	width: 95rpx;
	height: 55rpx;
	border-radius: 50%;
	background: rgba(217, 139, 255, 0.33);
}

.sun {
	position: absolute;
	left: 163rpx;
	top: 205rpx;
	width: 49rpx;
	height: 49rpx;
	border-radius: 50%;
	background: #ffcb27;
}

.kid-face {
	position: absolute;
	left: 148rpx;
	top: 233rpx;
	width: 36rpx;
	height: 39rpx;
	border-radius: 50%;
	border: 2rpx solid #151515;
	background: #fff;
}

.kid-hair {
	position: absolute;
	left: 158rpx;
	top: 238rpx;
	width: 38rpx;
	height: 29rpx;
	border-radius: 13rpx;
	background: #ffd15b;
}

.toddler-copy {
	position: absolute;
	left: 36rpx;
	color: #030303;
	font-weight: 900;
}

.toddler-copy.a,
.toddler-copy.c {
	font-size: 39rpx;
}

.toddler-copy.b,
.toddler-copy.d {
	font-size: 34rpx;
}

.toddler-copy.a {
	top: 51rpx;
}

.toddler-copy.b {
	top: 104rpx;
}

.toddler-copy.c {
	top: 156rpx;
}

.toddler-copy.d {
	top: 212rpx;
}

.free {
	position: absolute;
	left: 11rpx;
	top: 11rpx;
	height: 36rpx;
	line-height: 36rpx;
	padding: 0 13rpx;
	border-radius: 11rpx;
	background: #8f1a24;
	color: #fff;
	font-size: 21rpx;
	font-weight: 900;
}

.good-news {
	position: absolute;
	left: 62rpx;
	top: 64rpx;
	font-size: 51rpx;
	line-height: 51rpx;
	font-weight: 900;
	color: #f4c45e;
}

.scroll-stick {
	position: absolute;
	left: 26rpx;
	top: 171rpx;
	width: 174rpx;
	height: 16rpx;
	border-radius: 8rpx;
	background: #e64030;
}

.paper {
	position: absolute;
	left: 41rpx;
	top: 183rpx;
	width: 143rpx;
	height: 150rpx;
	border-radius: 0 0 46rpx 46rpx;
	border: 2rpx solid #dfa848;
	background: #fff3d5;
}

.paper-small {
	position: absolute;
	left: 37rpx;
	top: 28rpx;
	font-size: 18rpx;
	color: #c93d1d;
	font-weight: 800;
}

.paper-num {
	position: absolute;
	left: 16rpx;
	top: 73rpx;
	font-size: 49rpx;
	color: #d71920;
	font-weight: 900;
}

.paper-foot {
	position: absolute;
	left: 15rpx;
	top: 131rpx;
	width: 114rpx;
	font-size: 13rpx;
	line-height: 13rpx;
	color: #b01810;
	font-weight: 800;
}

.qr,
.summer-qr {
	position: absolute;
	background: #fff;
}

.qr {
	left: 95rpx;
	top: 352rpx;
	width: 39rpx;
	height: 39rpx;
}

.qr view {
	position: absolute;
	width: 7rpx;
	height: 7rpx;
	background: #111;
}

.qr view:nth-child(1) {
	left: 5rpx;
	top: 5rpx;
}

.qr view:nth-child(2) {
	left: 13rpx;
	top: 16rpx;
}

.qr view:nth-child(3) {
	left: 21rpx;
	top: 5rpx;
}

.qr view:nth-child(4) {
	left: 30rpx;
	top: 16rpx;
}

.price .free {
	background: #7e1420;
}

.price-card {
	position: absolute;
	left: 51rpx;
	top: 62rpx;
	width: 142rpx;
	height: 111rpx;
	border-radius: 7rpx;
	background: #fff;
}

.price-title {
	position: absolute;
	left: 36rpx;
	top: 16rpx;
	font-size: 11rpx;
	font-weight: 600;
	color: #222;
}

.price-num {
	position: absolute;
	left: 28rpx;
	top: 29rpx;
	font-size: 51rpx;
	font-weight: 900;
	color: #c6202b;
}

.price-strip {
	position: absolute;
	left: 37rpx;
	top: 90rpx;
	width: 83rpx;
	height: 18rpx;
	border-radius: 3rpx;
	background: #111;
	display: flex;
	align-items: center;
	justify-content: center;
}

.price-strip text {
	font-size: 8rpx;
	color: #fff;
	font-weight: 700;
}

.jump-head {
	position: absolute;
	left: 111rpx;
	top: 29rpx;
	width: 28rpx;
	height: 28rpx;
	border-radius: 50%;
	background: #f1c5a4;
}

.jump-body {
	position: absolute;
	left: 82rpx;
	top: 52rpx;
	width: 73rpx;
	height: 50rpx;
	border-left: 4rpx solid #222;
	border-top: 4rpx solid #222;
	transform: rotate(-12deg);
}

.jump-body::after {
	content: '';
	position: absolute;
	left: 16rpx;
	top: 24rpx;
	width: 47rpx;
	height: 31rpx;
	background: #f6d937;
	transform: rotate(180deg);
}

.yellow-line {
	position: absolute;
	left: 143rpx;
	top: 208rpx;
	width: 64rpx;
	height: 12rpx;
	border-radius: 7rpx;
	background: #f7d91b;
	transform: rotate(12deg);
}

.melon-line {
	position: absolute;
	left: 39rpx;
	font-size: 29rpx;
	color: #4b4b4b;
}

.melon-line.l1 {
	display: flex;
	align-items: center;
	gap: 8rpx;
}

.melon-line.l1 {
	top: 140rpx;
}

.surprise-face {
	position: relative;
	width: 30rpx;
	height: 30rpx;
	border-radius: 50%;
	background: #ffd94d;
	box-sizing: border-box;
}

.surprise-face::before,
.surprise-face::after {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.surprise-face::before {
	left: 8rpx;
	top: 9rpx;
	width: 4rpx;
	height: 4rpx;
	border-radius: 50%;
	background: #5c3a10;
	box-shadow: 11rpx 0 0 #5c3a10;
}

.surprise-face::after {
	left: 12rpx;
	top: 18rpx;
	width: 7rpx;
	height: 8rpx;
	border-radius: 50%;
	background: #5c3a10;
}

.melon-line.l2 {
	top: 187rpx;
}

.melon-line.l3 {
	top: 236rpx;
}

.graduate-title {
	position: absolute;
	left: 51rpx;
	top: 88rpx;
	white-space: pre-line;
	font-size: 41rpx;
	line-height: 46rpx;
	font-weight: 500;
	color: #f7f5aa;
}

.graduate-sub {
	position: absolute;
	left: 88rpx;
	top: 160rpx;
	font-size: 15rpx;
	color: #fff;
}

.graduate-foot {
	position: absolute;
	left: 46rpx;
	top: 212rpx;
	width: 143rpx;
	white-space: pre-line;
	font-size: 12rpx;
	line-height: 18rpx;
	color: #fff;
}

.toolbar {
	position: absolute;
	left: 16rpx;
	top: 12rpx;
	display: flex;
	align-items: center;
	gap: 14rpx;
	color: #b9b9b9;
}

.tool-back,
.tool-undo,
.tool-redo {
	position: relative;
	width: 18rpx;
	height: 18rpx;
	box-sizing: border-box;
}

.tool-back::before {
	content: '';
	position: absolute;
	left: 5rpx;
	top: 2rpx;
	width: 12rpx;
	height: 12rpx;
	border-left: 3rpx solid currentColor;
	border-bottom: 3rpx solid currentColor;
	transform: rotate(45deg);
	box-sizing: border-box;
}

.tool-undo::before,
.tool-redo::before {
	content: '';
	position: absolute;
	left: 3rpx;
	top: 4rpx;
	width: 13rpx;
	height: 10rpx;
	border-top: 3rpx solid currentColor;
	border-left: 3rpx solid currentColor;
	border-radius: 10rpx 0 0 0;
	box-sizing: border-box;
}

.tool-undo::after,
.tool-redo::after {
	content: '';
	position: absolute;
	left: 0;
	top: 2rpx;
	width: 0;
	height: 0;
	border-right: 7rpx solid currentColor;
	border-top: 5rpx solid transparent;
	border-bottom: 5rpx solid transparent;
}

.tool-redo {
	transform: scaleX(-1);
}

.cat {
	position: absolute;
	left: 83rpx;
	top: 44rpx;
	width: 46rpx;
	height: 38rpx;
	border-radius: 20rpx 20rpx 14rpx 14rpx;
	border: 4rpx solid #111;
	box-sizing: border-box;
}

.cat::before,
.cat::after {
	content: '';
	position: absolute;
	box-sizing: border-box;
}

.cat::before {
	left: 7rpx;
	top: -11rpx;
	width: 13rpx;
	height: 16rpx;
	border-left: 4rpx solid #111;
	border-top: 4rpx solid #111;
	transform: rotate(22deg);
	border-radius: 5rpx 0 0 0;
	box-shadow: 20rpx -8rpx 0 -4rpx #fff, 20rpx -8rpx 0 0 #111;
}

.cat::after {
	left: 12rpx;
	top: 16rpx;
	width: 5rpx;
	height: 5rpx;
	border-radius: 50%;
	background: #111;
	box-shadow: 15rpx 0 0 #111, 8rpx 8rpx 0 -1rpx #111;
}

.write-line {
	position: absolute;
	left: 57rpx;
	font-size: 36rpx;
	color: #111;
}

.write-line.w1 {
	top: 114rpx;
}

.write-line.w2 {
	top: 169rpx;
}

.write-line.w3 {
	left: 51rpx;
	top: 225rpx;
}

.yellow-brush {
	position: absolute;
	left: 63rpx;
	top: 231rpx;
	width: 101rpx;
	height: 12rpx;
	border-radius: 7rpx;
	background: #f4d91c;
	transform: rotate(5deg);
}

.green-title-bg {
	position: absolute;
	left: 47rpx;
	top: 56rpx;
	width: 137rpx;
	height: 64rpx;
	border-radius: 7rpx;
	background: #c5f05b;
	transform: rotate(4deg);
}

.summer-title {
	position: absolute;
	left: 34rpx;
	top: 68rpx;
	width: 166rpx;
	font-size: 42rpx;
	line-height: 41rpx;
	font-weight: 900;
	color: #142e1a;
}

.summer-sub {
	position: absolute;
	left: 39rpx;
	top: 135rpx;
	font-size: 18rpx;
	font-weight: 800;
	color: #2b4b28;
}

.summer-date {
	position: absolute;
	left: 34rpx;
	top: 176rpx;
	width: 127rpx;
	white-space: pre-line;
	font-size: 13rpx;
	line-height: 20rpx;
	font-weight: 700;
	color: #222;
}

.palette {
	position: absolute;
	left: 39rpx;
	top: 261rpx;
	width: 78rpx;
	height: 65rpx;
	border-radius: 50%;
	background: #5fb9dc;
}

.palette::after {
	content: '';
	position: absolute;
	left: 31rpx;
	top: 13rpx;
	width: 15rpx;
	height: 15rpx;
	border-radius: 50%;
	background: #fff;
}

.hand {
	position: absolute;
	left: 90rpx;
	top: 227rpx;
	width: 82rpx;
	height: 101rpx;
	border-radius: 46rpx 46rpx 18rpx 18rpx;
	background: #f8e62e;
}

.croc {
	position: absolute;
	left: 124rpx;
	top: 169rpx;
	width: 65rpx;
	height: 111rpx;
	border-radius: 13rpx;
	background: #25b83a;
	transform: rotate(-8deg);
}

.croc view {
	position: absolute;
	left: 20rpx;
	top: 10rpx;
	width: 13rpx;
	height: 13rpx;
	border-radius: 50%;
	background: #fff;
}

.ladybug {
	position: absolute;
	left: 142rpx;
	top: 310rpx;
	width: 62rpx;
	height: 51rpx;
	border-radius: 50%;
	background: #f58220;
}

.ladybug view {
	position: absolute;
	width: 10rpx;
	height: 10rpx;
	border-radius: 50%;
	background: #111;
}

.ladybug view:nth-child(1) {
	left: 15rpx;
	top: 15rpx;
}

.ladybug view:nth-child(2) {
	right: 15rpx;
	top: 15rpx;
}

.ladybug view:nth-child(3) {
	left: 15rpx;
	top: 30rpx;
}

.ladybug view:nth-child(4) {
	right: 15rpx;
	top: 30rpx;
}

.coupon {
	position: absolute;
	left: 117rpx;
	top: 364rpx;
	width: 98rpx;
	height: 41rpx;
	line-height: 41rpx;
	border-radius: 20rpx;
	background: #f58420;
	text-align: center;
	font-size: 16rpx;
	font-weight: 900;
	color: #fff;
}

.signup {
	position: absolute;
	left: 20rpx;
	top: 424rpx;
	width: 183rpx;
	height: 33rpx;
	border-radius: 5rpx;
	background: #d3ee5c;
}

.summer-qr {
	left: 169rpx;
	top: 430rpx;
	width: 36rpx;
	height: 36rpx;
}

.set-tag {
	position: absolute;
	left: 0;
	top: 15rpx;
	width: 65rpx;
	height: 39rpx;
	line-height: 39rpx;
	border-radius: 0 13rpx 13rpx 0;
	background: #7a68ff;
	text-align: center;
	font-size: 23rpx;
	font-weight: 900;
	color: #fff;
}

.luck-en {
	position: absolute;
	left: 78rpx;
	top: 24rpx;
	font-size: 18rpx;
	font-weight: 900;
	color: #111;
}

.rank {
	position: absolute;
	right: 5rpx;
	top: 18rpx;
	width: 31rpx;
	height: 31rpx;
	border-radius: 50%;
	border: 2rpx solid #111;
	background: #f6efef;
	text-align: center;
	line-height: 31rpx;
	font-size: 16rpx;
	color: #111;
}

.lucky-stick {
	position: absolute;
	left: 49rpx;
	top: 146rpx;
	width: 132rpx;
	height: 202rpx;
	border-radius: 66rpx 66rpx 20rpx 20rpx;
	background: linear-gradient(180deg, #f6f3f3, #d9c1bd);
}

.lucky-stick::after {
	content: '';
	position: absolute;
	left: 39rpx;
	top: 48rpx;
	width: 77rpx;
	height: 202rpx;
	border-radius: 38rpx;
	background: #8b5549;
}

.tab-space {
	height: 210rpx;
}

.sheet-mask {
	position: fixed;
	left: 0;
	right: 0;
	top: 0;
	bottom: 0;
	background: rgba(0, 0, 0, 0.52);
	z-index: 999;
	display: flex;
	align-items: flex-end;
	justify-content: center;
	touch-action: none;
}

.bottom-sheet {
	position: relative;
	width: 750rpx;
	background: #fff;
	border-radius: 42rpx 42rpx 0 0;
	box-shadow: 0 -20rpx 60rpx rgba(0, 0, 0, 0.14);
	padding-bottom: calc(34rpx + env(safe-area-inset-bottom));
	box-sizing: border-box;
}

.sheet-handle {
	display: none;
}

.sheet-head {
	position: relative;
	height: 104rpx;
	display: flex;
	align-items: center;
	justify-content: center;
	padding-top: 18rpx;
	box-sizing: border-box;
}

.asset-sheet .sheet-head {
	padding-top: 0;
}

.sheet-title {
	font-size: 34rpx;
	font-weight: 900;
	color: #20242b;
}

.sheet-close {
	position: absolute;
	top: 34rpx;
	width: 54rpx;
	height: 54rpx;
	border-radius: 50%;
	display: flex;
	align-items: center;
	justify-content: center;
	background: #f4f5f7;
	color: #20242b;
}

.sheet-close.left {
	left: 28rpx;
}

.sheet-close.right {
	right: 28rpx;
}


.asset-sheet {
	height: 1000rpx;
}

.category-sheet {
	height: 1160rpx;
	padding-left: 30rpx;
	padding-right: 30rpx;
}

.category-sheet .sheet-head {
	height: 112rpx;
	padding-top: 0;
}

.category-sheet-grid {
	display: grid;
	grid-template-columns: repeat(2, 1fr);
	gap: 18rpx;
}

.category-sheet-card {
	position: relative;
	min-height: 154rpx;
	border-radius: 26rpx;
	background: #f8f9fc;
	border: 3rpx solid transparent;
	padding: 22rpx 54rpx 20rpx 18rpx;
	display: flex;
	align-items: center;
	box-sizing: border-box;
}

.category-sheet-card.active {
	border-color: #6258ff;
	background: #fff;
	box-shadow: 0 10rpx 24rpx rgba(98, 88, 255, 0.11);
}

.category-card-icon {
	width: 82rpx;
	height: 82rpx;
	border-radius: 20rpx;
	overflow: hidden;
	background: #fff;
	flex-shrink: 0;
}

.category-card-copy {
	margin-left: 16rpx;
	min-width: 0;
	display: flex;
	flex-direction: column;
}

.category-card-title {
	font-size: 27rpx;
	font-weight: 900;
	color: #20242b;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.category-card-sub {
	margin-top: 9rpx;
	font-size: 22rpx;
	line-height: 30rpx;
	color: #7f8590;
	display: -webkit-box;
	-webkit-line-clamp: 2;
	-webkit-box-orient: vertical;
	overflow: hidden;
}

.category-card-check {
	position: absolute;
	right: 18rpx;
	top: 50%;
	width: 28rpx;
	height: 28rpx;
	border-radius: 50%;
	border: 4rpx solid #d1d5de;
	transform: translateY(-50%);
	box-sizing: border-box;
}

.category-sheet-card.active .category-card-check {
	border-color: #6258ff;
	background: #6258ff;
}

.category-sheet-card.active .category-card-check::after {
	content: '';
	position: absolute;
	left: 7rpx;
	top: 3rpx;
	width: 8rpx;
	height: 14rpx;
	border-right: 4rpx solid #fff;
	border-bottom: 4rpx solid #fff;
	transform: rotate(45deg);
	box-sizing: border-box;
}

.sheet-section-title {
	margin-top: 30rpx;
	height: 54rpx;
	display: flex;
	align-items: center;
}

.sheet-section-title text {
	font-size: 28rpx;
	font-weight: 900;
	color: #20242b;
}

.category-action-list {
	display: grid;
	grid-template-columns: repeat(2, 1fr);
	gap: 16rpx;
}

.category-action {
	min-height: 126rpx;
	border-radius: 24rpx;
	background: #f8f9fc;
	padding: 18rpx 48rpx 18rpx 18rpx;
	box-sizing: border-box;
	display: flex;
	align-items: center;
	position: relative;
}

.category-action-icon {
	width: 66rpx;
	height: 66rpx;
	border-radius: 17rpx;
	overflow: hidden;
	flex-shrink: 0;
}

.category-action-copy {
	margin-left: 14rpx;
	min-width: 0;
	display: flex;
	flex-direction: column;
}

.category-action-title {
	font-size: 26rpx;
	font-weight: 900;
	color: #20242b;
}

.category-action-desc {
	margin-top: 8rpx;
	font-size: 21rpx;
	line-height: 28rpx;
	color: #858b95;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.category-action-arrow {
	position: absolute;
	right: 20rpx;
	top: 50%;
	width: 15rpx;
	height: 15rpx;
	border-right: 4rpx solid #aeb4bf;
	border-bottom: 4rpx solid #aeb4bf;
	transform: translateY(-50%) rotate(-45deg);
	box-sizing: border-box;
}

.filter-sheet {
	height: 890rpx;
	padding-left: 32rpx;
	padding-right: 32rpx;
}

.filter-sheet-head {
	height: 104rpx;
	padding-top: 0;
	justify-content: flex-start;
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

.asset-tabs {
	display: flex;
	align-items: center;
	justify-content: space-between;
	padding: 0 52rpx;
	box-sizing: border-box;
	height: 82rpx;
	border-bottom: 2rpx solid #f0f1f4;
}

.asset-tab {
	position: relative;
	height: 82rpx;
	display: flex;
	align-items: center;
	justify-content: center;
}

.asset-tab text {
	font-size: 28rpx;
	font-weight: 700;
	color: #8f949d;
}

.asset-tab.active text {
	color: #20242b;
	font-weight: 900;
}

.asset-tab.active::after {
	content: '';
	position: absolute;
	left: 50%;
	bottom: 0;
	width: 58rpx;
	height: 7rpx;
	border-radius: 4rpx;
	background: #20242b;
	transform: translateX(-50%);
}

.asset-action-row {
	display: flex;
	align-items: center;
	gap: 18rpx;
	padding: 26rpx 34rpx 0;
	box-sizing: border-box;
}

.asset-upload,
.asset-clear {
	height: 76rpx;
	line-height: 76rpx;
	border-radius: 22rpx;
	border: 0;
	font-size: 27rpx;
	font-weight: 800;
	box-sizing: border-box;
}

.asset-upload {
	flex: 1;
	background: #20242b;
	color: #fff;
}

.asset-clear {
	width: 138rpx;
	background: #f4f5f8;
	color: #20242b;
}

.asset-upload::after,
.asset-clear::after {
	border: 0;
}

.asset-current-list,
.preset-list {
	padding: 24rpx 34rpx 0;
	box-sizing: border-box;
	display: flex;
	flex-direction: column;
	gap: 18rpx;
}

.asset-current,
.preset-card {
	min-height: 138rpx;
	border-radius: 24rpx;
	background: #f8f9fc;
	border: 2rpx solid #eef0f4;
	padding: 18rpx;
	box-sizing: border-box;
	display: flex;
	align-items: center;
}

.current-art {
	width: 92rpx;
	height: 92rpx;
	border-radius: 16rpx;
	overflow: hidden;
	flex-shrink: 0;
}

.current-img {
	display: block;
	background: #edf1f7;
}

.current-img::after {
	display: none;
}

.current-copy,
.preset-copy {
	margin-left: 20rpx;
	min-width: 0;
	flex: 1;
	display: flex;
	flex-direction: column;
}

.current-title,
.preset-title {
	font-size: 28rpx;
	font-weight: 900;
	color: #20242b;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.current-sub,
.preset-desc {
	margin-top: 10rpx;
	font-size: 23rpx;
	color: #838995;
	line-height: 1.35;
}

.current-remove {
	width: 52rpx;
	height: 52rpx;
	border-radius: 50%;
	background: #eff1f5;
	display: flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;
	color: #20242b;
}

.preset-thumbs {
	position: relative;
	width: 144rpx;
	height: 92rpx;
	flex-shrink: 0;
}

.preset-thumb {
	position: absolute;
	top: 0;
	width: 78rpx;
	height: 92rpx;
	border-radius: 16rpx;
	overflow: hidden;
	box-shadow: 0 8rpx 18rpx rgba(32, 36, 43, 0.08);
}

.preset-thumb:nth-child(1) {
	left: 0;
	transform: rotate(-6deg);
}

.preset-thumb:nth-child(2) {
	left: 34rpx;
	z-index: 2;
}

.preset-thumb:nth-child(3) {
	left: 68rpx;
	transform: rotate(6deg);
}

.preset-use {
	width: 84rpx;
	height: 52rpx;
	border-radius: 27rpx;
	background: #20242b;
	display: flex;
	align-items: center;
	justify-content: center;
	flex-shrink: 0;
}

.preset-use text {
	font-size: 23rpx;
	font-weight: 900;
	color: #fff;
}

.empty-state {
	height: 760rpx;
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	padding-top: 18rpx;
	box-sizing: border-box;
}

.empty-state > text {
	margin-top: 34rpx;
	font-size: 28rpx;
	font-weight: 600;
	color: #b3b7bf;
}

.empty-illu {
	position: relative;
	width: 176rpx;
	height: 150rpx;
}

.empty-illu::before {
	content: '';
	position: absolute;
	left: 18rpx;
	top: 0;
	width: 140rpx;
	height: 140rpx;
	border-radius: 50%;
	background: #f7f8fb;
}

.empty-box {
	position: absolute;
	left: 48rpx;
	top: 48rpx;
	width: 82rpx;
	height: 70rpx;
	border-radius: 16rpx;
	background: linear-gradient(180deg, #5c626c, #2f343c);
	border: 4rpx solid #dfe3ea;
	box-shadow: 0 12rpx 26rpx rgba(32, 36, 43, 0.12);
}

.empty-box::before {
	content: '';
	position: absolute;
	left: 21rpx;
	top: -17rpx;
	width: 40rpx;
	height: 26rpx;
	border-radius: 18rpx 18rpx 0 0;
	border: 6rpx solid #3e444d;
	border-bottom: 0;
	box-sizing: border-box;
}

.empty-box::after {
	content: '';
	position: absolute;
	left: 18rpx;
	top: 25rpx;
	width: 46rpx;
	height: 18rpx;
	border-radius: 50%;
	background: linear-gradient(90deg, #45d7ff, #ff4cc0);
}

.empty-card {
	position: absolute;
	width: 58rpx;
	height: 74rpx;
	border-radius: 14rpx;
	background: linear-gradient(180deg, #fff, #eef1f7);
	border: 2rpx solid #e4e7ed;
	box-shadow: 0 8rpx 20rpx rgba(32, 36, 43, 0.05);
}

.empty-card.one {
	left: 24rpx;
	top: 34rpx;
	transform: rotate(-18deg);
}

.empty-card.two {
	right: 20rpx;
	top: 26rpx;
	transform: rotate(16deg);
}

.mode-sheet {
	height: 1320rpx;
	padding-left: 32rpx;
	padding-right: 32rpx;
}

.mode-sheet .sheet-head {
	height: 118rpx;
	justify-content: flex-start;
	padding-top: 0;
}

.mode-sheet .sheet-title {
	font-size: 32rpx;
	font-weight: 600;
}

.mode-cards {
	display: flex;
	flex-direction: column;
	gap: 22rpx;
}

.mode-card {
	position: relative;
	min-height: 160rpx;
	border-radius: 24rpx;
	background: #f7f8fb;
	border: 3rpx solid transparent;
	display: flex;
	align-items: flex-start;
	padding: 32rpx 88rpx 28rpx 28rpx;
	box-sizing: border-box;
}

.mode-card.active {
	border-color: #20242b;
	background: #fff;
	box-shadow: 0 12rpx 30rpx rgba(32, 36, 43, 0.08);
}

.mode-card.pro.active {
	border-color: #6258ff;
	background: linear-gradient(135deg, #f7fbff 0%, #ffffff 100%);
}

.mode-radio {
	position: absolute;
	right: 28rpx;
	top: 37rpx;
	width: 42rpx;
	height: 42rpx;
	border-radius: 50%;
	border: 4rpx solid #c9ced7;
	box-sizing: border-box;
}

.mode-card.active .mode-radio {
	border-color: #6258ff;
	background: #6258ff;
}

.mode-card.active .mode-radio::after {
	content: '';
	position: absolute;
	left: 12rpx;
	top: 8rpx;
	width: 14rpx;
	height: 22rpx;
	border-right: 5rpx solid #fff;
	border-bottom: 5rpx solid #fff;
	transform: rotate(45deg);
	box-sizing: border-box;
}

.mode-card.pro.active .mode-radio {
	border-color: #6258ff;
}

.mode-card.pro.active .mode-radio::after {
	border-color: #fff;
}

.mode-copy {
	display: flex;
	flex-direction: column;
}

.mode-name-row {
	display: flex;
	align-items: center;
	gap: 12rpx;
}

.mode-name {
	font-size: 30rpx;
	font-weight: 900;
	color: #20242b;
}

.recommend {
	height: 30rpx;
	line-height: 30rpx;
	padding: 0 12rpx;
	border-radius: 16rpx;
	background: #20242b;
	font-size: 18rpx;
	font-weight: 900;
	color: #fff;
}

.mode-desc {
	margin-top: 12rpx;
	font-size: 24rpx;
	line-height: 34rpx;
	color: #777d87;
}

.cost-table {
	margin-top: 34rpx;
	border-radius: 24rpx;
	overflow: hidden;
	border: 2rpx solid #eceef3;
}

.cost-row {
	display: grid;
	grid-template-columns: 1.3fr 1fr 1fr;
	min-height: 146rpx;
	align-items: center;
	background: #fff;
	border-bottom: 2rpx solid #f1f2f5;
}

.cost-row.head {
	min-height: 104rpx;
}

.cost-row:last-child {
	border-bottom: 0;
}

.cost-row.head {
	background: #f7f8fb;
}

.cost-row text {
	padding-left: 24rpx;
	font-size: 28rpx;
	font-weight: 700;
	color: #5f6670;
}

.cost-row text:not(:first-child) {
	padding-left: 0;
	text-align: center;
}

.cost-row.head text {
	font-weight: 900;
	color: #20242b;
}

.cost-value {
	display: flex;
	align-items: center;
	justify-content: center;
	gap: 4rpx;
}

.cost-value text {
	padding-left: 0 !important;
	text-align: center !important;
	font-size: 28rpx;
	font-weight: 700;
	color: #5f6670;
}

.bean-icon-inline {
	width: 20rpx;
	height: 26rpx;
	border-radius: 50% 50% 50% 50% / 40% 40% 60% 60%;
	background: #ff9e47;
	transform: rotate(-15deg);
	display: inline-block;
	vertical-align: middle;
	box-shadow: inset -2rpx -2rpx 0 rgba(0, 0, 0, 0.15);
	margin: 0 4rpx;
}


.confirm-mode {
	margin-top: 38rpx;
	height: 96rpx;
	line-height: 96rpx;
	border-radius: 24rpx;
	background: linear-gradient(90deg, #5f5cff, #6258ff);
	color: #fff;
	font-size: 32rpx;
	font-weight: 900;
	border: 0;
}

.confirm-mode::after {
	border: 0;
}


</style>
