<script setup lang="ts">
import { computed, ref } from 'vue';
import { apiSubmitTask, pollTask, type TaskType } from '@/api/ai';
import { apiCompleteUpload } from '@/api/assets';
import type { XcxChosenImage as ChosenImage } from '@/utils/media';
import { uploadAssetFile } from '@/utils/upload';
import { commerceRegressionSamples, formatCommerceSampleContent, type CommerceSampleBrief } from './commerce-suite-samples';

type FormMode = 'commerce' | 'aplus';
type SettingKey = 'platform' | 'market' | 'language' | 'ratio';
type SettingRow = { key: SettingKey; label: string; options: string[] };
type StructureItem = { key: string; label: string; desc: string; count: number; min: number; max: number; badge?: string; role?: string; prompt?: string };
type StructureTemplateItem = Omit<StructureItem, 'min' | 'max'>;
type ModuleItem = { key: string; label: string; desc: string; checked: boolean };
type AssetSlot = { key: string; label: string; desc: string; prompt: string };
type PlatformPreset = {
	label: string;
	market: string;
	language: string;
	ratio: string;
	emphasis: string;
	strategy: string;
	qualityRules: string[];
	avoidRules: string[];
	copyRules: string[];
	structure: StructureTemplateItem[];
};
type BriefField = { key: string; label: string };
type DraftSegment = { key: string; label: string; value: string };

const props = defineProps<{ mode: FormMode }>();

const isCommerce = computed(() => props.mode === 'commerce');
const pageTitle = computed(() => isCommerce.value ? '商品套图' : 'A+详情套图');
const images = ref<ChosenImage[]>([]);
const sellingPoints = ref('');
const aiHelpDraft = ref('');
const activeSettingKey = ref<SettingKey | ''>('');
const structureMode = ref<'smart' | 'custom'>('smart');
const noticeText = ref('');
const aiHelping = ref(false);
const aiFieldRewritingKey = ref('');
const submitting = ref(false);
let noticeTimer: ReturnType<typeof setTimeout> | undefined;

function clearNoticeTimer() {
	if (noticeTimer) {
		clearTimeout(noticeTimer);
		noticeTimer = undefined;
	}
}

const commonQualityRules = [
	'商品主体外观、颜色、材质、LOGO位置必须与上传图一致',
	'整套图片保持同一光线、同一商品比例和统一商业视觉风格',
	'主体边缘清晰，不变形，不增加不存在的配件或功能',
];

const commonAvoidRules = [
	'不要生成夸大功效、医疗功效、绝对化承诺或虚假认证',
	'不要把商品做成拼图、长图截图、水印图或带明显乱码文字的图片',
	'不要改变商品核心结构、颜色和材质，不要混入其他品牌元素',
];

const commonCopyRules = [
	'文案只保留短句卖点，避免大段文字覆盖商品',
	'文字区域留白清楚，后期可替换为真实平台文案',
];

function commercePresetRules(input: {
	quality?: string[];
	avoid?: string[];
	copy?: string[];
} = {}) {
	return {
		qualityRules: [...commonQualityRules, ...(input.quality || [])],
		avoidRules: [...commonAvoidRules, ...(input.avoid || [])],
		copyRules: [...commonCopyRules, ...(input.copy || [])],
	};
}

const platformPresets: PlatformPreset[] = [
	{
		label: '淘宝/天猫',
		market: '中国',
		language: '中文',
		ratio: '1:1',
		emphasis: '首图干净、卖点清晰、详情承接转化',
		strategy: '以主图点击率和详情承接为核心，先建立商品识别，再补齐场景、卖点、细节和保障。',
		...commercePresetRules({
			quality: ['白底主图主体占比稳定，场景图不喧宾夺主'],
			copy: ['中文卖点短句不超过两层信息，适合后期上架图排版'],
		}),
		structure: [
			{ key: 'white', label: '白底主图', desc: '平台首图，干净背景突出商品主体', count: 1, role: 'hero', prompt: '白底或浅灰背景，主体完整居中，边距统一' },
			{ key: 'scene', label: '场景图', desc: '展示真实使用场景和生活氛围', count: 2, role: 'scene', prompt: '结合目标人群生成真实使用场景，保持商品外观一致' },
			{ key: 'selling', label: '卖点图', desc: '表达核心功能、材质和利益点', count: 2, role: 'selling', prompt: '用清晰构图表达核心卖点，预留中文短文案位置' },
			{ key: 'detail', label: '细节/尺寸图', desc: '展示商品结构、材质或尺寸', count: 1, role: 'detail', prompt: '展示材质、结构、尺寸或局部特写，细节真实可信' },
			{ key: 'trust', label: '保障图', desc: '补齐包装、服务或购买保障', count: 1, role: 'trust', prompt: '用包装清单、服务保障或对比信息提升购买决策', badge: '智能补齐' },
		],
	},
	{
		label: '1688',
		market: '中国',
		language: '中文',
		ratio: '1:1',
		emphasis: '货源实力、规格清晰、批发采购决策',
		strategy: '面向采购和分销，突出货源可信、规格清楚、包装清单和批量采购理由。',
		...commercePresetRules({
			quality: ['规格、包装、配件关系要清楚，避免零售风格过重'],
			copy: ['适合采购决策，突出规格、批量、包装和供货稳定性'],
		}),
		structure: [
			{ key: 'white', label: '商品主图', desc: '让采购方快速识别产品', count: 1, role: 'hero', prompt: '主体清晰，背景简洁，适合批发货架' },
			{ key: 'factory', label: '货源实力图', desc: '突出供货能力和稳定性', count: 1, role: 'trust', prompt: '展示供货实力、包装标准或批发优势，画面可信' },
			{ key: 'detail', label: '细节图', desc: '材质、工艺和结构细节', count: 2, role: 'detail', prompt: '展示材质、接口、工艺、局部结构或做工细节' },
			{ key: 'spec', label: '规格/包装图', desc: '规格、尺寸、装箱或配件清单', count: 2, role: 'spec', prompt: '清楚展示规格、尺寸、包装、配件或采购信息' },
			{ key: 'scene', label: '应用场景图', desc: '说明行业用途和使用方式', count: 1, role: 'scene', prompt: '展示采购方容易理解的应用场景和使用方式' },
		],
	},
	{
		label: '京东',
		market: '中国',
		language: '中文',
		ratio: '1:1',
		emphasis: '品质感、参数可信、服务保障明确',
		strategy: '强化品质、参数和售后保障，让用户快速建立信任。',
		...commercePresetRules({
			quality: ['画面质感偏稳重可信，参数图保持信息层级清楚'],
			copy: ['参数、质保、服务信息要可信，避免夸大排名和最高级表达'],
		}),
		structure: [
			{ key: 'white', label: '品质主图', desc: '突出商品质感和品牌可信度', count: 1, role: 'hero', prompt: '干净背景，主体清晰，画面质感高级' },
			{ key: 'selling', label: '参数卖点图', desc: '强化核心参数和功能利益点', count: 2, role: 'selling', prompt: '参数信息层级清楚，预留中文短文案位置' },
			{ key: 'detail', label: '细节/规格图', desc: '整合商品图的细节和规格', count: 2, role: 'detail', prompt: '展示材质、结构、尺寸、包装或规格表' },
			{ key: 'scene', label: '场景图', desc: '说明实际使用场景', count: 1, role: 'scene', prompt: '真实使用环境，突出品质和可靠性' },
			{ key: 'trust', label: '服务保障图', desc: '补齐售后、质保或包装信息', count: 1, role: 'trust', prompt: '用保障、服务、包装或对比信息降低决策顾虑', badge: '智能补齐' },
		],
	},
	{
		label: '拼多多',
		market: '中国',
		language: '中文',
		ratio: '1:1',
		emphasis: '价格利益点、强卖点、快速决策',
		strategy: '用更直接的卖点和对比承接转化，减少用户理解成本。',
		...commercePresetRules({
			quality: ['主体要大、卖点识别强，但不能牺牲商品真实外观'],
			avoid: ['不要出现全网最低、绝对便宜等违规价格承诺'],
			copy: ['卖点短句直接表达利益点，避免过度装饰和复杂排版'],
		}),
		structure: [
			{ key: 'white', label: '商品主图', desc: '一眼识别商品和卖点', count: 1, role: 'hero', prompt: '主体大、背景简洁、转化感强' },
			{ key: 'selling', label: '强卖点图', desc: '突出价格利益点和购买理由', count: 3, role: 'selling', prompt: '高识别度卖点构图，预留促销和利益点文案区' },
			{ key: 'scene', label: '场景图', desc: '快速说明用途', count: 1, role: 'scene', prompt: '一眼看懂用途的真实使用场景' },
			{ key: 'detail', label: '细节图', desc: '提取商品图的关键细节', count: 1, role: 'detail', prompt: '展示材质、尺寸、局部结构或包装清单' },
			{ key: 'trust', label: '对比/保障图', desc: '补齐规格、对比或售后保障', count: 1, role: 'trust', prompt: '用对比、规格或售后保障促进下单', badge: '智能补齐' },
		],
	},
	{
		label: '抖音小店',
		market: '中国',
		language: '中文',
		ratio: '4:5',
		emphasis: '直播封面感、场景吸引力、短平快卖点',
		strategy: '适配短视频和直播货架，优先做强封面、场景吸引和短句卖点。',
		...commercePresetRules({
			quality: ['竖向构图要有封面感，主体在移动端首屏可快速识别'],
			copy: ['适合直播口播卖点，短句强识别，留出标题和价格区'],
		}),
		structure: [
			{ key: 'white', label: '直播封面图', desc: '适合短视频/直播货架首图', count: 1, role: 'hero', prompt: '封面感强，主体醒目，适合竖向信息流' },
			{ key: 'scene', label: '使用场景图', desc: '快速建立使用联想', count: 2, role: 'scene', prompt: '真实使用场景，动态感和生活感更强' },
			{ key: 'selling', label: '卖点转化图', desc: '用短句表达核心利益点', count: 2, role: 'selling', prompt: '强对比、强识别，预留直播卖点短文案区域' },
			{ key: 'detail', label: '细节图', desc: '补充材质、步骤和配件', count: 1, role: 'detail', prompt: '展示材质、细节、使用步骤或配件' },
			{ key: 'trust', label: '背书图', desc: '补齐规格、包装或保障', count: 1, role: 'trust', prompt: '用清单、保障、对比或包装信息承接转化', badge: '智能补齐' },
		],
	},
	{
		label: '小红书商城',
		market: '中国',
		language: '中文',
		ratio: '3:4',
		emphasis: '种草封面、生活方式、质感场景',
		strategy: '用生活方式和质感场景做种草，控制卖点密度，突出真实使用感。',
		...commercePresetRules({
			quality: ['生活方式场景自然真实，色调统一，避免硬广感过强'],
			copy: ['少字、轻卖点、偏体验表达，适合图文种草封面'],
		}),
		structure: [
			{ key: 'white', label: '封面主图', desc: '适合图文种草的第一张封面', count: 1, role: 'hero', prompt: '封面感构图，高颜值但主体清晰' },
			{ key: 'scene', label: '生活场景图', desc: '强化种草氛围和使用联想', count: 3, role: 'scene', prompt: '自然生活方式场景，色调统一' },
			{ key: 'selling', label: '卖点图', desc: '少量文字承接核心卖点', count: 1, role: 'selling', prompt: '用简洁视觉表达最强卖点' },
			{ key: 'detail', label: '质感细节图', desc: '补充材质、纹理和配件细节', count: 1, role: 'detail', prompt: '展示材质、纹理、配件或使用细节' },
			{ key: 'trust', label: '清单/对比图', desc: '补齐参数、规格或适用人群', count: 1, role: 'trust', prompt: '用清单、对比或规格信息帮助决策', badge: '智能补齐' },
		],
	},
	{
		label: 'Amazon',
		market: '美国',
		language: '英文',
		ratio: '1:1',
		emphasis: '白底主图、英文卖点、尺寸参数合规',
		strategy: '符合海外 Listing 习惯，白底主图合规，英文卖点、尺寸、对比和包装信息清楚。',
		...commercePresetRules({
			quality: ['主图遵循白底、单商品主体、无多余道具的海外 Listing 习惯'],
			avoid: ['不要生成平台徽章、虚假认证、折扣标签或未经确认的合规标识'],
			copy: ['英文卖点用短 callout，尺寸和包装信息要留清晰排版空间'],
		}),
		structure: [
			{ key: 'white', label: 'White Main Image', desc: '符合海外平台首图规范', count: 1, role: 'hero', prompt: 'pure white background, product centered, high product occupancy, no extra props' },
			{ key: 'scene', label: 'Lifestyle Image', desc: '欧美生活方式场景', count: 1, role: 'scene', prompt: 'realistic home or outdoor use environment, natural lighting' },
			{ key: 'selling', label: 'Benefit Images', desc: '英文卖点视觉预留', count: 2, role: 'selling', prompt: 'clear visual hierarchy with space reserved for short English callouts' },
			{ key: 'detail', label: 'Detail/Size Images', desc: '展示细节、尺寸、材质或包装规格', count: 2, role: 'detail', prompt: 'show details, dimensions, materials, accessories or package specs' },
			{ key: 'compare', label: 'Comparison Image', desc: '突出差异化优势', count: 1, role: 'compare', prompt: 'use before-after, competitor, or scenario comparison to show purchase reasons', badge: '智能补齐' },
		],
	},
	{
		label: 'Temu',
		market: '美国',
		language: '英文',
		ratio: '1:1',
		emphasis: '主体醒目、价格转化、规格包装清楚',
		strategy: '突出主体识别和快速转化，卖点图更直接，规格包装信息必须清楚。',
		...commercePresetRules({
			quality: ['瀑布流里主体必须醒目，规格和包装信息不能含糊'],
			copy: ['卖点表达直接，适合跨境低理解成本转化'],
		}),
		structure: [
			{ key: 'white', label: '商品主图', desc: '突出主体和价格转化效率', count: 1, role: 'hero', prompt: '主体醒目，背景简洁，适合瀑布流' },
			{ key: 'scene', label: '场景图', desc: '快速说明使用场景', count: 1, role: 'scene', prompt: '一眼看懂用途的真实场景' },
			{ key: 'selling', label: '卖点图', desc: '强化功能、优惠和购买理由', count: 3, role: 'selling', prompt: '高识别度卖点构图，文字区域预留明显' },
			{ key: 'detail', label: '细节图', desc: '抽取商品图的关键细节', count: 1, role: 'detail', prompt: '展示材质、尺寸或细节特写' },
			{ key: 'trust', label: '规格/包装图', desc: '补齐规格、包装或清单信息', count: 1, role: 'trust', prompt: '清楚说明规格、包装清单或售后保障', badge: '智能补齐' },
		],
	},
	{
		label: 'Shopify',
		market: '全球',
		language: '英文',
		ratio: '4:5',
		emphasis: '品牌质感、独立站氛围、详情故事',
		strategy: '服务独立站转化，强调品牌统一、场景情绪和产品故事。',
		...commercePresetRules({
			quality: ['整套图保持品牌调性一致，场景和光线更接近独立站视觉'],
			copy: ['英文文案偏品牌叙事和利益点，不要促销感过重'],
		}),
		structure: [
			{ key: 'hero', label: 'Brand Hero', desc: '独立站首屏品牌主视觉', count: 1, role: 'hero', prompt: 'premium branded hero image, product clear, editorial lighting' },
			{ key: 'scene', label: 'Lifestyle Images', desc: '品牌生活方式场景', count: 2, role: 'scene', prompt: 'cohesive lifestyle scenes matching the brand tone' },
			{ key: 'selling', label: 'Benefit Images', desc: '品牌化卖点图', count: 2, role: 'selling', prompt: 'benefit-focused composition with clean space for English copy' },
			{ key: 'detail', label: 'Detail Image', desc: '材质、细节或使用步骤', count: 1, role: 'detail', prompt: 'macro detail, material, usage step or accessory layout' },
			{ key: 'trust', label: 'Trust Image', desc: '包装、保障或规格说明', count: 1, role: 'trust', prompt: 'package, guarantee, specs or comparison information in brand style', badge: '智能补齐' },
		],
	},
];

const assetSlots: AssetSlot[] = [
	{ key: 'main', label: '主商品图', desc: '主体完整清晰', prompt: '作为商品一致性和白底主图参考' },
	{ key: 'detail', label: '细节/角度图', desc: '材质结构特写', prompt: '用于提取材质、结构、接口、纹理和尺寸细节' },
	{ key: 'package', label: '包装/场景图', desc: '配件或使用环境', prompt: '用于补充包装清单、配件关系或真实使用场景' },
];

const briefFields: BriefField[] = [
	{ key: 'productName', label: '产品名称' },
	{ key: 'sellingPoints', label: '核心卖点' },
	{ key: 'audience', label: '适用人群' },
	{ key: 'scenario', label: '期望场景' },
	{ key: 'specs', label: '具体参数' },
	{ key: 'bannedWords', label: '禁用词' },
];

const sampleBriefs = commerceRegressionSamples;

const platformAliases: Record<string, string> = {
	淘宝天猫1688: '淘宝/天猫',
	淘宝: '淘宝/天猫',
	天猫: '淘宝/天猫',
	亚马逊: 'Amazon',
	小红书: '小红书商城',
	抖音: '抖音小店',
};

const settingRows: SettingRow[] = [
	{ key: 'platform', label: '目标平台', options: platformPresets.map(item => item.label) },
	{ key: 'market', label: '目标市场', options: ['中国', '美国', '日本', '欧洲', '东南亚', '全球'] },
	{ key: 'language', label: '输出语言', options: ['中文', '英文', '日文', '中英双语'] },
	{ key: 'ratio', label: '输出比例', options: ['1:1', '3:4', '4:5', '9:16', '16:9'] },
];

const settingValues = ref<Record<SettingKey, string>>({
	platform: '淘宝/天猫',
	market: '中国',
	language: '中文',
	ratio: '1:1',
});

const structureItems = ref<StructureItem[]>([
	{ key: 'white', label: '白底图', desc: '白底主图，多角度呈现商品细节', count: 1, min: 0, max: 4 },
	{ key: 'scene', label: '场景图', desc: '展示商品的生活使用场景和人物互动', count: 2, min: 0, max: 6 },
	{ key: 'selling', label: '卖点图', desc: '展示商品的核心卖点及细节特写', count: 2, min: 0, max: 6 },
	{ key: 'other', label: '其他', desc: '对比图、尺寸图等，根据商品智能补齐', count: 2, min: 0, max: 6, badge: 'AI智能匹配' },
]);

const moduleItems = ref<ModuleItem[]>([
	{ key: 'hero', label: '首屏展示图', desc: '第一屏高转化视觉', checked: true },
	{ key: 'selling', label: '核心卖点图', desc: '概括核心优势', checked: true },
	{ key: 'use', label: '使用场景图', desc: '呈现真实使用场景', checked: true },
	{ key: 'angle', label: '多角度图', desc: '多角度呈现外观', checked: true },
	{ key: 'scene', label: '场景氛围图', desc: '展示使用场景', checked: true },
	{ key: 'detail', label: '商品细节图', desc: '放大材质与工艺', checked: true },
	{ key: 'brand', label: '品牌故事图', desc: '传达品牌理念', checked: true },
	{ key: 'size', label: '尺寸/容量/尺码图', desc: '展示规格信息', checked: true },
	{ key: 'compare', label: '效果对比图', desc: '使用前后效果对比', checked: true },
	{ key: 'spec', label: '详细规格/参数表', desc: '展示详细商品数据', checked: false },
	{ key: 'craft', label: '工艺制作图', desc: '展示工艺制作过程', checked: false },
	{ key: 'gift', label: '配件/赠品图', desc: '明确收货的所有物品', checked: true },
	{ key: 'series', label: '系列展示图', desc: '多色或多SKU展示', checked: false },
	{ key: 'ingredient', label: '商品成分图', desc: '展示配方/材质/成分', checked: false },
	{ key: 'after', label: '售后保障图', desc: '说明质保退换政策', checked: false },
	{ key: 'tips', label: '使用建议图', desc: '商品使用的注意事项', checked: false },
]);

const activeSettingRow = computed(() => settingRows.find(item => item.key === activeSettingKey.value));
const selectorOpen = computed(() => !!activeSettingRow.value);
const hasImages = computed(() => images.value.length > 0);
const uploadHintText = computed(() => hasImages.value ? `已上传${images.value.length}/3张商品图` : '支持相册/拍照，最多3张');
const uploadSlotItems = computed(() => assetSlots.map((slot, index) => ({
	...slot,
	index: index + 1,
	filled: Boolean(images.value[index]),
	active: images.value.length === index && images.value.length < assetSlots.length,
	status: images.value[index] ? '已上传' : '待补充',
})));
const currentPlatformPreset = computed(() => (
	platformPresets.find(item => item.label === settingValues.value.platform) || platformPresets[0]
));
const customStructureTotal = computed(() => structureItems.value.reduce((sum, item) => sum + item.count, 0));
const smartStructureItems = computed(() => buildSmartStructureItems());
const activeCommerceStructure = computed(() => structureMode.value === 'smart' ? smartStructureItems.value : structureItems.value.filter(item => item.count > 0));
const commerceTotal = computed(() => activeCommerceStructure.value.reduce((sum, item) => sum + item.count, 0));
const commerceQualityRules = computed(() => currentPlatformPreset.value.qualityRules);
const commerceAvoidRules = computed(() => currentPlatformPreset.value.avoidRules);
const commerceCopyRules = computed(() => currentPlatformPreset.value.copyRules);
const commerceQualityText = computed(() => commerceQualityRules.value.join('；'));
const commerceAvoidText = computed(() => commerceAvoidRules.value.join('；'));
const commerceCopyText = computed(() => commerceCopyRules.value.join('；'));
const commerceReadinessItems = computed(() => [
	{ key: 'image', label: '商品图', value: `${images.value.length}/3`, ready: images.value.length > 0 },
	{ key: 'brief', label: '需求字段', value: `${generationBriefCoverage.value.filter(item => item.filled).length}/${briefFields.length}`, ready: generationBriefCoverage.value.some(item => item.filled) },
	{ key: 'structure', label: '套图结构', value: `${commerceTotal.value}张`, ready: commerceTotal.value >= 7 },
	{ key: 'style', label: '平台规则', value: currentPlatformPreset.value.label, ready: Boolean(currentPlatformPreset.value.strategy) },
]);
const selectedModuleCount = computed(() => moduleItems.value.filter(item => item.checked).length);
const briefCoverage = computed(() => briefFields.map(field => ({
	...field,
	filled: hasBriefField(field.label),
})));
const hasAIHelpDraft = computed(() => Boolean(aiHelpDraft.value.trim()));
const aiHelpDraftCoverage = computed(() => briefFields.map(field => ({
	...field,
	filled: hasBriefFieldInText(aiHelpDraft.value, field.label),
})));
const generationDemandText = computed(() => sellingPoints.value.trim() || aiHelpDraft.value.trim());
const generationBriefCoverage = computed(() => briefFields.map(field => ({
	...field,
	filled: hasBriefFieldInText(generationDemandText.value, field.label),
})));
const aiHelpDraftSegments = computed(() => parseDraftSegments(aiHelpDraft.value));
const draftSegmentMap = computed(() => {
	const map: Record<string, DraftSegment> = {};
	for (const segment of aiHelpDraftSegments.value) {
		map[segment.key] = segment;
	}
	return map;
});
const aiHelpFieldRows = computed(() => briefFields.map(field => ({
	...field,
	inputValue: extractBriefFieldValue(sellingPoints.value, field.label),
	draftValue: draftSegmentMap.value[field.key]?.value || '',
})));
const activeSampleBriefs = computed(() => {
	const current = settingValues.value.platform;
	const matched = sampleBriefs.filter(item => item.platform === current);
	if (matched.length) return matched;
	return sampleBriefs.slice(0, 3);
});
const textareaPlaceholder = '建议包含以下信息生成更精准：\n1.产品名称\n2.核心卖点\n3.适用人群\n4.期望场景\n5.具体参数';
const ctaText = computed(() => {
	if (submitting.value) return '正在提交生成...';
	if (isCommerce.value) return `一键生成套图与商品上架文案（${commerceTotal.value}张）`;
	return hasImages.value ? `一键生成A+详情套图（${selectedModuleCount.value}模块）` : '请先上传产品图';
});
const aiHelpText = computed(() => aiHelping.value ? 'AI 帮写中' : 'AI 帮写');
const canSubmit = computed(() => {
	if (submitting.value) return false;
	if (aiHelping.value) return false;
	if (!hasImages.value) return false;
	if (isCommerce.value) return commerceTotal.value >= 7;
	return selectedModuleCount.value > 0;
});

function sectionLabel(index: number, label: string) {
	return isCommerce.value ? `${index}、 ${label}` : label;
}

function openSettingSheet(key: SettingKey) {
	uni.hideKeyboard?.();
	activeSettingKey.value = key;
}

function closeSettingSheet() {
	activeSettingKey.value = '';
	uni.hideKeyboard?.();
}

function selectSettingOption(option: string) {
	const key = activeSettingKey.value;
	if (!key) return;
	const next = { ...settingValues.value, [key]: option };
	settingValues.value = key === 'platform' ? applyPlatformPreset(next, option) : next;
	closeSettingSheet();
}

function applyPlatformPreset(values: Record<SettingKey, string>, platform: string) {
	const normalized = normalizePlatformLabel(platform);
	const preset = platformPresets.find(item => item.label === normalized);
	if (!preset) return values;
	return {
		...values,
		platform: preset.label,
		market: preset.market,
		language: preset.language,
		ratio: preset.ratio,
	};
}

function normalizePlatformLabel(platform: string) {
	const value = platform.trim();
	return platformAliases[value] || value;
}

function applySampleBrief(sample: CommerceSampleBrief) {
	settingValues.value = applyPlatformPreset({ ...settingValues.value }, sample.platform);
	sellingPoints.value = formatCommerceSampleContent(sample);
	aiHelpDraft.value = '';
	structureMode.value = 'smart';
	uni.showToast({ title: '已套用样例需求', icon: 'none' });
}

async function aiHelpWrite() {
	if (aiHelping.value) return;
	uni.hideKeyboard?.();
	if (!hasImages.value) {
		uni.showToast({ title: '请先上传产品图', icon: 'none' });
		return;
	}
	aiHelping.value = true;
	let toastMessage = '';
	try {
		uni.showLoading({ title: images.value.some(item => !item.assetId) ? '素材上传中...' : 'AI 帮写中...' });
		const assetIds = await uploadSuiteAssets();
		uni.showLoading({ title: 'AI 帮写中...' });
		const { taskId } = await apiSubmitTask(
			'text_gen',
			buildAIHelpPrompt(),
			buildAIHelpExtra(),
			undefined,
			assetIds,
		);
		const task = await pollTask(taskId, undefined, 1500, 90000);
		if (task.status !== 'succeeded') {
			throw new Error(task.errorMsg || 'AI 帮写失败');
		}
		const text = normalizeAIHelpText(task.resultUrl);
		if (!text) {
			throw new Error('AI 未返回可用文案');
		}
		aiHelpDraft.value = text;
		toastMessage = '已生成帮写草稿';
	} catch (e: any) {
		toastMessage = e?.message || 'AI 帮写失败';
	} finally {
		uni.hideLoading();
		aiHelping.value = false;
		if (toastMessage) {
			uni.showToast({ title: toastMessage, icon: 'none' });
		}
	}
}

async function rewriteAIHelpField(field: BriefField) {
	if (aiHelping.value) return;
	uni.hideKeyboard?.();
	if (!hasImages.value) {
		uni.showToast({ title: '请先上传产品图', icon: 'none' });
		return;
	}
	aiHelping.value = true;
	aiFieldRewritingKey.value = field.key;
	let toastMessage = '';
	try {
		uni.showLoading({ title: images.value.some(item => !item.assetId) ? '素材上传中...' : `${field.label}生成中...` });
		const assetIds = await uploadSuiteAssets();
		uni.showLoading({ title: `${field.label}生成中...` });
		const { taskId } = await apiSubmitTask(
			'text_gen',
			buildAIHelpFieldPrompt(field),
			buildAIHelpFieldExtra(field),
			undefined,
			assetIds,
		);
		const task = await pollTask(taskId, undefined, 1500, 90000);
		if (task.status !== 'succeeded') {
			throw new Error(task.errorMsg || `${field.label}生成失败`);
		}
		const value = normalizeAIHelpFieldValue(field, task.resultUrl);
		if (!value) {
			throw new Error('AI 未返回可用内容');
		}
		const target = aiHelpDraft.value.trim() || sellingPoints.value.trim();
		aiHelpDraft.value = mergeBriefFieldText(target, field.label, value);
		toastMessage = `已更新${field.label}`;
	} catch (e: any) {
		toastMessage = e?.message || `${field.label}生成失败`;
	} finally {
		uni.hideLoading();
		aiHelping.value = false;
		aiFieldRewritingKey.value = '';
		if (toastMessage) {
			uni.showToast({ title: toastMessage, icon: 'none' });
		}
	}
}

function applyAIHelpDraft(mode: 'replace' | 'append') {
	const draft = aiHelpDraft.value.trim();
	if (!draft) return;
	const current = sellingPoints.value.trim();
	const shouldAppend = mode === 'append' && current;
	const next = shouldAppend ? `${current}\n${draft}` : draft;
	const trimmed = next.length > 500 ? next.slice(0, 500).trim() : next;
	sellingPoints.value = trimmed;
	aiHelpDraft.value = '';
	uni.showToast({ title: next.length > 500 ? '已应用，内容已截断' : shouldAppend ? '已追加到输入' : '已应用草稿', icon: 'none' });
}

function clearAIHelpDraft() {
	aiHelpDraft.value = '';
}

function applyAIHelpSegment(segment: DraftSegment) {
	const value = segment.value.trim();
	if (!value) return;
	sellingPoints.value = mergeBriefFieldText(sellingPoints.value, segment.label, value);
	uni.showToast({ title: `已应用${segment.label}`, icon: 'none' });
}

function applyAIHelpField(field: BriefField) {
	const segment = draftSegmentMap.value[field.key];
	if (segment) {
		applyAIHelpSegment(segment);
		return;
	}
	const value = extractBriefFieldValue(aiHelpDraft.value, field.label);
	if (!value) {
		uni.showToast({ title: `草稿缺少${field.label}`, icon: 'none' });
		return;
	}
	applyAIHelpSegment({ key: field.key, label: field.label, value });
}

function setStructureMode(mode: 'smart' | 'custom') {
	structureMode.value = mode;
}

function buildSmartStructureItems(): StructureItem[] {
	const ratio = settingValues.value.ratio;
	const imageCount = images.value.length || 1;
	const common = { min: 0, max: 6 };
	return currentPlatformPreset.value.structure.map(item => ({
		...item,
		...common,
		desc: `${item.desc.replace(/商品图/g, `${imageCount}张商品图`)} · ${ratio}`,
	}));
}

function increaseStructureCount(item: StructureItem) {
	if (item.count >= item.max) return;
	item.count += 1;
	structureMode.value = 'custom';
}

function decreaseStructureCount(item: StructureItem) {
	if (item.count <= item.min) return;
	item.count -= 1;
	structureMode.value = 'custom';
}

function toggleModule(item: ModuleItem) {
	if (item.checked) {
		item.checked = false;
		return;
	}
	if (selectedModuleCount.value >= 10) {
		showCenterNotice('最多可选10个模块');
		return;
	}
	item.checked = true;
}

function showCenterNotice(text: string) {
	noticeText.value = text;
	clearNoticeTimer();
	noticeTimer = setTimeout(() => {
		noticeText.value = '';
		noticeTimer = undefined;
	}, 1500);
}

function closeCenterNotice() {
	clearNoticeTimer();
	noticeText.value = '';
}

function openHistory() {
	uni.navigateTo({ url: '/pages/space/space' });
}

async function submitSuite() {
	if (submitting.value) return;
	if (aiHelping.value) {
		uni.showToast({ title: 'AI 帮写中，请稍候', icon: 'none' });
		return;
	}
	if (!hasImages.value) {
		uni.showToast({ title: '请先上传产品图', icon: 'none' });
		return;
	}
	if (isCommerce.value && commerceTotal.value < 7) {
		uni.showToast({ title: '套图至少选择7张', icon: 'none' });
		return;
	}
	if (!isCommerce.value && selectedModuleCount.value <= 0) {
		uni.showToast({ title: '请至少选择1个模块', icon: 'none' });
		return;
	}
	const type = isCommerce.value ? 'image_gen' : 'text_gen';
	const toolCode = isCommerce.value ? 'commerce_set' : 'detail_a_plus';
	const prompt = isCommerce.value ? buildCommercePrompt() : buildAplusPrompt();
	const legacyUrl = `/pages/generate/generate?type=${type}&toolCode=${toolCode}${buildAssetQuery(images.value)}&prompt=${encodeURIComponent(prompt)}`;
	submitting.value = true;
	try {
		uni.showLoading({ title: '素材上传中...' });
		const assetIds = await uploadSuiteAssets();
		uni.showLoading({ title: '任务提交中...' });
		const { taskId } = await apiSubmitTask(type as TaskType, prompt, buildSuiteExtra(), toolCode, assetIds);
		uni.hideLoading();
		uni.navigateTo({
			url: `/pages/generate/generate?type=${type}&toolCode=${toolCode}&taskId=${taskId}&prompt=${encodeURIComponent(prompt)}`,
		});
	} catch (e: any) {
		uni.hideLoading();
		const message = e?.message || '提交失败';
		uni.showToast({ title: message, icon: 'none' });
		// legacyUrl 保留通用生成页 query 入口，方便低版本或调试场景回退。
		void legacyUrl;
	} finally {
		submitting.value = false;
	}
}

function buildCommercePrompt() {
	const demandText = generationDemandText.value;
	const structureItemsText = activeCommerceStructure.value
		.map(item => `${item.label}${item.count}张（${item.prompt || item.desc}）`)
		.join('，');
	const structure = structureMode.value === 'smart'
		? `套图结构：智能匹配${commerceTotal.value}张Listing套图，${structureItemsText}`
		: `套图结构：${structureItemsText}，共${commerceTotal.value}张`;
	return [
		'生成商品套图与商品上架文案',
		`目标平台：${settingValues.value.platform}`,
		`目标市场：${settingValues.value.market}`,
		`输出语言：${settingValues.value.language}`,
		`输出比例：${settingValues.value.ratio}`,
		`平台重点：${currentPlatformPreset.value.emphasis}`,
		`平台策略：${currentPlatformPreset.value.strategy}`,
		`质量规则：${commerceQualityText.value}`,
		`禁用规则：${commerceAvoidText.value}`,
		`文案排版：${commerceCopyText.value}`,
		`商品图槽位：${buildAssetSlotPrompt()}`,
		`匹配方式：${structureMode.value === 'smart' ? 'AI智能匹配商品图、平台规范和目标市场' : '按用户自定义数量生成'}`,
		structure,
		`商品卖点&要求：${demandText || '请根据上传产品图识别品类、核心卖点、适用人群、期望场景和具体参数，输出适合电商上架的套图方案。'}`,
		'统一化要求：所有图片必须保持同一商品主体、同一色彩风格、同一光线质感、同一边距规范，输出成套可直接用于电商Listing。',
	].join('\n');
}

function buildAplusPrompt() {
	const demandText = generationDemandText.value;
	const modules = moduleItems.value.filter(item => item.checked).map(item => item.label).join('、');
	return [
		'生成电商 A+ 详情页结构和卖点文案',
		`目标平台：${settingValues.value.platform}`,
		`目标市场：${settingValues.value.market}`,
		`输出语言：${settingValues.value.language}`,
		`输出比例：${settingValues.value.ratio}`,
		`平台重点：${currentPlatformPreset.value.emphasis}`,
		`平台策略：${currentPlatformPreset.value.strategy}`,
		`质量规则：${commerceQualityText.value}`,
		`禁用规则：${commerceAvoidText.value}`,
		`文案排版：${commerceCopyText.value}`,
		`商品图槽位：${buildAssetSlotPrompt()}`,
		`包含模块：${modules}`,
		`商品卖点&要求：${demandText || '请根据上传产品图识别产品名称、核心卖点、适用人群、期望场景和具体参数。'}`,
		'要求：按A+详情套图输出模块顺序、画面说明、标题文案、细节卖点与排版建议。',
	].join('\n');
}

function buildAIHelpPrompt() {
	const currentInput = sellingPoints.value.trim();
	const currentDraft = aiHelpDraft.value.trim();
	return [
		'请基于用户上传的商品图片，识别商品品类、外观、材质、使用方式和适合的电商卖点，并结合用户已输入的产品卖点补全商品需求。',
		'只输出下面字段，不要输出解释、Markdown、JSON 或额外标题：',
		'产品名称：',
		'核心卖点：',
		'适用人群：',
		'期望场景：',
		'具体参数：',
		'禁用词：',
		'视觉风格建议：',
		`目标平台：${settingValues.value.platform}`,
		`目标市场：${settingValues.value.market}`,
		`输出语言：${settingValues.value.language}`,
		`输出比例：${settingValues.value.ratio}`,
		`平台重点：${currentPlatformPreset.value.emphasis}`,
		`平台策略：${currentPlatformPreset.value.strategy}`,
		`质量规则：${commerceQualityText.value}`,
		`禁用规则：${commerceAvoidText.value}`,
		`文案排版：${commerceCopyText.value}`,
		`图片数量：${images.value.length}`,
		`图片槽位：${buildAssetSlotPrompt()}`,
		`当前页面：${isCommerce.value ? '商品套图' : 'A+详情套图'}`,
		`用户已输入：${currentInput || '无，请完全根据商品图识别并补全。'}`,
		`已有AI草稿：${currentDraft || '无'}`,
		'要求：内容适合直接作为后续电商图片生成的商品卖点&要求，信息具体、可执行；如不确定禁用词请写“无”；控制在500字以内。',
	].join('\n');
}

function buildAIHelpFieldPrompt(field: BriefField) {
	const currentInput = sellingPoints.value.trim();
	const currentDraft = aiHelpDraft.value.trim();
	const currentValue = extractBriefFieldValue(currentDraft || currentInput, field.label);
	return [
		'请基于用户上传的商品图片和页面上下文，只重写一个商品需求字段。',
		`字段：${field.label}`,
		'输出格式必须严格为一行，不要输出解释、Markdown、JSON 或其他字段：',
		`${field.label}：`,
		`目标平台：${settingValues.value.platform}`,
		`目标市场：${settingValues.value.market}`,
		`输出语言：${settingValues.value.language}`,
		`输出比例：${settingValues.value.ratio}`,
		`平台重点：${currentPlatformPreset.value.emphasis}`,
		`平台策略：${currentPlatformPreset.value.strategy}`,
		`质量规则：${commerceQualityText.value}`,
		`禁用规则：${commerceAvoidText.value}`,
		`文案排版：${commerceCopyText.value}`,
		`图片槽位：${buildAssetSlotPrompt()}`,
		`当前字段内容：${currentValue || '无，请根据商品图和上下文补全。'}`,
		`完整用户输入：${currentInput || '无'}`,
		`已有AI草稿：${currentDraft || '无'}`,
		'要求：内容必须适合后续电商图片生成，具体、可执行；禁用词字段如不确定写“无”；单字段不超过120字。',
	].join('\n');
}

function buildAIHelpExtra() {
	return {
		mode: 'commerce_copy_assist',
		sourceMode: props.mode,
		platform: settingValues.value.platform,
		market: settingValues.value.market,
		language: settingValues.value.language,
		ratio: settingValues.value.ratio,
		platformEmphasis: currentPlatformPreset.value.emphasis,
		platformStrategy: currentPlatformPreset.value.strategy,
		sellingPoints: sellingPoints.value.trim(),
		aiHelpDraft: aiHelpDraft.value.trim(),
		productImageCount: images.value.length,
		assetSlots: buildAssetSlotPayload(),
		briefCoverage: generationBriefCoverage.value,
		qualityRules: commerceQualityRules.value,
		avoidRules: commerceAvoidRules.value,
		copyRules: commerceCopyRules.value,
	};
}

function buildAIHelpFieldExtra(field: BriefField) {
	return {
		...buildAIHelpExtra(),
		mode: 'commerce_copy_field_assist',
		fieldKey: field.key,
		fieldLabel: field.label,
		currentFieldValue: extractBriefFieldValue(aiHelpDraft.value || sellingPoints.value, field.label),
	};
}

function normalizeAIHelpText(text: string) {
	let value = String(text || '').trim();
	value = value.replace(/^```(?:\w+)?\s*/i, '').replace(/```$/i, '').trim();
	value = value.replace(/^\s*#+\s*/gm, '').trim();
	if (value.length > 500) {
		value = value.slice(0, 500).trim();
	}
	return value;
}

function normalizeAIHelpFieldValue(field: BriefField, text: string) {
	let value = normalizeAIHelpText(text);
	const extracted = extractBriefFieldValue(value, field.label);
	if (extracted) {
		value = extracted;
	}
	value = value.replace(new RegExp(`^${field.label}\\s*[：:]\\s*`), '').trim();
	return value.length > 120 ? value.slice(0, 120).trim() : value;
}

function buildSuiteExtra() {
	const demandText = generationDemandText.value;
	const base = {
		mode: props.mode,
		platform: settingValues.value.platform,
		market: settingValues.value.market,
		language: settingValues.value.language,
		ratio: settingValues.value.ratio,
		platformEmphasis: currentPlatformPreset.value.emphasis,
		platformStrategy: currentPlatformPreset.value.strategy,
		qualityRules: commerceQualityRules.value,
		avoidRules: commerceAvoidRules.value,
		copyRules: commerceCopyRules.value,
		sellingPoints: demandText,
		aiHelpDraft: aiHelpDraft.value.trim(),
		productImageCount: images.value.length,
		assetSlots: buildAssetSlotPayload(),
		briefCoverage: briefCoverage.value,
	};
	if (isCommerce.value) {
		return {
			...base,
			structureMode: structureMode.value,
			outputCount: commerceTotal.value,
			structure: activeCommerceStructure.value.map(item => ({
				key: item.key,
				label: item.label,
				count: item.count,
				role: item.role || item.key,
				desc: item.desc,
				prompt: item.prompt || item.desc,
			})),
		};
	}
	return {
		...base,
		selectedModuleCount: selectedModuleCount.value,
		modules: moduleItems.value
			.filter(item => item.checked)
			.map(item => ({ key: item.key, label: item.label })),
	};
}

function buildAssetSlotPrompt() {
	return assetSlots
		.map((slot, index) => `${index + 1}.${slot.label}${images.value[index] ? '已上传' : '未上传'}，${slot.prompt}`)
		.join('；');
}

function buildAssetSlotPayload() {
	return assetSlots.map((slot, index) => ({
		key: slot.key,
		label: slot.label,
		desc: slot.desc,
		prompt: slot.prompt,
		assetId: images.value[index]?.assetId || 0,
		uploaded: Boolean(images.value[index]),
	}));
}

function hasBriefField(label: string) {
	return hasBriefFieldInText(sellingPoints.value, label);
}

function hasBriefFieldInText(rawText: string, label: string) {
	const text = rawText.trim();
	if (!text) return false;
	const escaped = label.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
	const pattern = new RegExp(`${escaped}\\s*[：:]\\s*([^\\n]+)`);
	const matched = text.match(pattern);
	return Boolean(matched?.[1]?.trim());
}

function parseDraftSegments(rawText: string): DraftSegment[] {
	const text = rawText.trim();
	if (!text) return [];
	const segments: DraftSegment[] = [];
	for (const field of briefFields) {
		const value = extractBriefFieldValue(text, field.label);
		if (value) {
			segments.push({ key: field.key, label: field.label, value });
		}
	}
	return segments;
}

function extractBriefFieldValue(rawText: string, label: string) {
	const text = rawText.trim();
	if (!text) return '';
	const labels = briefFields.map(field => field.label.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')).join('|');
	const escaped = label.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
	const pattern = new RegExp(`${escaped}\\s*[：:]\\s*([\\s\\S]*?)(?=\\n\\s*(?:${labels})\\s*[：:]|$)`);
	const matched = text.match(pattern);
	return matched?.[1]?.trim() || '';
}

function mergeBriefFieldText(rawText: string, label: string, value: string) {
	const text = rawText.trim();
	const line = `${label}：${value}`;
	if (!text) return line;
	const labels = briefFields.map(field => field.label.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')).join('|');
	const escaped = label.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
	const pattern = new RegExp(`${escaped}\\s*[：:]\\s*[\\s\\S]*?(?=\\n\\s*(?:${labels})\\s*[：:]|$)`);
	const next = pattern.test(text) ? text.replace(pattern, line) : `${text}\n${line}`;
	return next.length > 500 ? next.slice(0, 500).trim() : next.trim();
}

async function uploadSuiteAssets() {
	const ids: number[] = [];
	for (let index = 0; index < images.value.length; index += 1) {
		const image = images.value[index];
		if (image.assetId && image.assetId > 0) {
			ids.push(image.assetId);
			continue;
		}
		const upload = await uploadAssetFile({
			path: image.path,
			name: image.name || `${props.mode}-product-${index + 1}.jpg`,
			assetType: 'image',
			mimeType: image.mimeType || 'image/jpeg',
			sizeBytes: image.size || undefined,
		});
		const asset = await apiCompleteUpload({
			assetType: 'image',
			url: upload.url,
			title: image.name || `${pageTitle.value}商品图${index + 1}`,
			mimeType: upload.mimeType || image.mimeType || 'image/jpeg',
			sizeBytes: upload.sizeBytes || image.size || undefined,
		});
		image.assetId = asset.id;
		image.uploadedUrl = upload.url;
		image.mimeType = upload.mimeType || image.mimeType || 'image/jpeg';
		ids.push(asset.id);
	}
	return ids;
}

function buildAssetQuery(images: ChosenImage[]) {
	if (!images.length) return '';
	const assetPaths = images.map(item => encodeURIComponent(item.path)).join('|');
	const assetNames = images.map(item => encodeURIComponent(item.name)).join('|');
	const assetMimes = images.map(() => 'image/jpeg').join('|');
	const assetSizes = images.map(item => String(item.size || 0)).join('|');
	return `&assetPaths=${assetPaths}&assetNames=${assetNames}&assetMimes=${assetMimes}&assetSizes=${assetSizes}`;
}
</script>

<template>
	<view class="suite-page" :class="[{ commerce: isCommerce, aplus: !isCommerce }, { 'sheet-open': selectorOpen }]">
		<xcx-nav :title="pageTitle" show-back>
			<template #right>
				<view class="history-hit" @tap="openHistory"><view class="history-clock"></view></view>
			</template>
		</xcx-nav>

		<scroll-view class="suite-scroll" :scroll-y="!selectorOpen" enhanced :show-scrollbar="false" :scroll-anchoring="true">
			<view class="suite-content">
				<view class="form-card upload-card">
					<view class="section-head">
						<text class="section-title">{{ sectionLabel(1, '上传商品图') }}</text>
						<view v-if="isCommerce" class="help-dot" @tap.stop="showCenterNotice('最多上传3张商品图，支持相册或拍照')"><text>?</text></view>
					</view>
					<xcx-asset-picker v-model="images" :max-count="3" :fallback-name="`${props.mode}-material.jpg`" empty-error="请至少选择一张商品图" :disabled="submitting || aiHelping" />
					<text class="upload-hint">{{ uploadHintText }}</text>
					<view class="slot-list">
						<view v-for="slot in uploadSlotItems" :key="slot.key" class="slot-item" :class="{ filled: slot.filled, active: slot.active }">
							<view class="slot-index"><text>{{ slot.index }}</text></view>
							<view class="slot-copy">
								<text class="slot-title">{{ slot.label }}</text>
								<text class="slot-desc">{{ slot.desc }}</text>
							</view>
							<text class="slot-status">{{ slot.status }}</text>
						</view>
					</view>
				</view>

				<view class="form-card settings-card">
					<view class="section-head"><text class="section-title">{{ sectionLabel(2, '生成设置') }}</text></view>
					<view class="setting-list">
						<view v-for="row in settingRows" :key="row.key" class="setting-row" :class="{ active: activeSettingKey === row.key }" @tap="openSettingSheet(row.key)">
							<view class="setting-left"><view class="setting-dot"></view><text class="setting-label">{{ row.label }}</text></view>
							<view class="setting-right">
								<text class="setting-value">{{ settingValues[row.key] }}</text>
								<view class="row-chevron"></view>
							</view>
						</view>
					</view>
					<view v-if="isCommerce" class="preset-card">
						<view class="preset-head">
							<text>{{ currentPlatformPreset.label }} 默认策略</text>
							<text>{{ currentPlatformPreset.ratio }}</text>
						</view>
						<text class="preset-desc">{{ currentPlatformPreset.emphasis }}</text>
						<text class="preset-strategy">{{ currentPlatformPreset.strategy }}</text>
						<view class="preset-structure">
							<text v-for="item in smartStructureItems" :key="item.key">{{ item.label }}{{ item.count }}</text>
						</view>
					</view>
				</view>

				<view v-if="isCommerce" class="form-card sample-card">
					<view class="section-head">
						<text class="section-title">{{ sectionLabel(3, '真实样例回归') }}</text>
						<text class="sample-note">用于联调复测</text>
					</view>
					<scroll-view class="sample-scroll" scroll-x :show-scrollbar="false">
						<view class="sample-strip">
							<view v-for="sample in activeSampleBriefs" :key="sample.key" class="sample-item" @tap="applySampleBrief(sample)">
								<text class="sample-title">{{ sample.title }}</text>
								<text class="sample-platform">{{ sample.platform }}</text>
								<view class="sample-tags">
									<text v-for="tag in sample.tags" :key="tag">{{ tag }}</text>
								</view>
								<view class="sample-expect">
									<text>{{ sample.expected.outputCount }}张</text>
									<text>{{ sample.expected.primaryChecks[0] }}</text>
								</view>
								<text class="sample-action">套用</text>
							</view>
						</view>
					</scroll-view>
					<view class="plan-preview">
						<view class="plan-head">
							<text class="plan-title">当前生成方案</text>
							<text class="plan-total">{{ commerceTotal }}张 · {{ settingValues.ratio }}</text>
						</view>
						<view class="plan-grid">
							<view v-for="item in activeCommerceStructure" :key="item.key" class="plan-item">
								<text class="plan-label">{{ item.label }}</text>
								<text class="plan-count">{{ item.count }}张</text>
							</view>
						</view>
						<view class="quality-panel">
							<view class="quality-head">
								<text class="quality-title">联调检查点</text>
								<text class="quality-sub">{{ currentPlatformPreset.label }} · {{ structureMode === 'smart' ? '智能结构' : '自定义结构' }}</text>
							</view>
							<view class="readiness-grid">
								<view v-for="item in commerceReadinessItems" :key="item.key" class="readiness-item" :class="{ ready: item.ready }">
									<view class="readiness-dot"></view>
									<text class="readiness-label">{{ item.label }}</text>
									<text class="readiness-value">{{ item.value }}</text>
								</view>
							</view>
							<view class="rule-block">
								<text class="rule-label">质量</text>
								<text class="rule-text">{{ commerceQualityRules[0] }}</text>
							</view>
							<view class="rule-block">
								<text class="rule-label">禁用</text>
								<text class="rule-text">{{ commerceAvoidRules[0] }}</text>
							</view>
						</view>
					</view>
				</view>

				<view class="form-card demand-card">
					<view class="section-head demand-head">
						<text class="section-title">{{ sectionLabel(isCommerce ? 4 : 3, '商品卖点&要求') }}</text>
						<view class="ai-help" :class="{ loading: aiHelping }" @tap="aiHelpWrite"><view class="ai-bulb"></view><text>{{ aiHelpText }}</text></view>
					</view>
					<textarea
						v-if="!selectorOpen"
						v-model="sellingPoints"
						class="demand-input"
						:placeholder="textareaPlaceholder"
						placeholder-class="input-ph"
						:maxlength="500"
						:show-confirm-bar="false"
					/>
					<view v-else class="demand-input demand-static">
						<text :class="{ muted: !sellingPoints.trim() }">{{ sellingPoints.trim() || textareaPlaceholder }}</text>
					</view>
					<view class="demand-foot"><text>{{ sellingPoints.length }}/500</text></view>
					<view class="brief-tags">
						<view v-for="field in briefCoverage" :key="field.key" class="brief-tag" :class="{ filled: field.filled }">
							<view class="brief-dot"></view>
							<text>{{ field.label }}</text>
						</view>
					</view>
					<view v-if="isCommerce" class="field-assist-list">
						<view v-for="field in aiHelpFieldRows" :key="field.key" class="field-assist-row">
							<view class="field-copy">
								<text class="field-label">{{ field.label }}</text>
								<text class="field-value">{{ field.draftValue || field.inputValue || '待补全' }}</text>
							</view>
							<view class="field-actions">
								<button class="field-btn" :class="{ loading: aiFieldRewritingKey === field.key }" @tap="rewriteAIHelpField(field)">{{ field.draftValue || field.inputValue ? '重写' : '补写' }}</button>
								<button class="field-btn primary" :class="{ disabled: !field.draftValue }" @tap="applyAIHelpField(field)">应用</button>
							</view>
						</view>
					</view>
					<view v-if="hasAIHelpDraft" class="ai-draft-card">
						<view class="draft-head">
							<view class="draft-title-wrap">
								<view class="draft-dot"></view>
								<text class="draft-title">AI 帮写草稿</text>
							</view>
							<text class="draft-count">{{ aiHelpDraft.length }}/500</text>
						</view>
						<text class="draft-text">{{ aiHelpDraft }}</text>
						<view v-if="aiHelpDraftSegments.length" class="draft-segments">
							<view v-for="segment in aiHelpDraftSegments" :key="segment.key" class="draft-segment">
								<view class="segment-copy">
									<text class="segment-label">{{ segment.label }}</text>
									<text class="segment-value">{{ segment.value }}</text>
								</view>
								<button class="segment-btn" @tap="applyAIHelpSegment(segment)">应用本项</button>
							</view>
						</view>
						<view class="draft-tags">
							<view v-for="field in aiHelpDraftCoverage" :key="field.key" class="draft-tag" :class="{ filled: field.filled }">
								<text>{{ field.label }}</text>
							</view>
						</view>
						<view class="draft-actions">
							<button class="draft-btn primary" @tap="applyAIHelpDraft('replace')">替换输入</button>
							<button class="draft-btn" @tap="applyAIHelpDraft('append')">追加</button>
							<button class="draft-btn" :class="{ loading: aiHelping }" @tap="aiHelpWrite">重写</button>
							<button class="draft-btn ghost" @tap="clearAIHelpDraft">清除</button>
						</view>
					</view>
				</view>

				<view v-if="isCommerce" class="form-card structure-card">
					<view class="section-head"><text class="section-title">{{ sectionLabel(5, '套图结构配置') }}</text></view>
					<view class="structure-option" :class="{ active: structureMode === 'smart' }" @tap="setStructureMode('smart')">
						<view class="check-square" :class="{ active: structureMode === 'smart' }"></view>
						<view class="option-copy">
							<text class="option-title">智能匹配</text>
							<text class="option-desc">AI智能分析商品图，匹配最佳Listing套图</text>
							<view v-if="structureMode === 'smart'" class="smart-plan">
								<view v-for="item in smartStructureItems" :key="item.key" class="smart-plan-item">
									<text class="smart-plan-label">{{ item.label }}</text>
									<text class="smart-plan-count">{{ item.count }}张</text>
								</view>
							</view>
						</view>
					</view>
					<view class="structure-custom" :class="{ active: structureMode === 'custom' }" @tap="setStructureMode('custom')">
						<view class="custom-head">
							<view class="check-square" :class="{ active: structureMode === 'custom' }"></view>
							<view class="option-copy">
								<text class="option-title">自定义配置</text>
								<text class="option-desc">可自由调整各类型图片数量，至少选择7张</text>
							</view>
						</view>
						<view v-if="structureMode === 'custom'" class="structure-list">
							<view v-for="item in structureItems" :key="item.key" class="structure-row" @tap.stop="setStructureMode('custom')">
								<view class="structure-copy">
									<view class="structure-title-row"><text class="structure-title">{{ item.label }}</text><text v-if="item.badge" class="smart-badge">{{ item.badge }}</text></view>
									<text class="structure-desc">{{ item.desc }}</text>
								</view>
								<view class="counter">
									<view class="counter-btn" :class="{ disabled: item.count <= item.min }" @tap.stop="decreaseStructureCount(item)"><view class="minus-line"></view></view>
									<text class="counter-num">{{ item.count }}</text>
									<view class="counter-btn" :class="{ disabled: item.count >= item.max }" @tap.stop="increaseStructureCount(item)"><view class="plus-line"></view></view>
								</view>
							</view>
						</view>
					</view>
				</view>

				<view v-else class="form-card module-card">
					<view class="section-head"><text class="section-title">包含模块</text><text class="module-count">已选{{ selectedModuleCount }}/10</text></view>
					<view class="module-grid">
						<view v-for="item in moduleItems" :key="item.key" class="module-item" :class="{ active: item.checked }" @tap="toggleModule(item)">
							<view class="module-check" :class="{ active: item.checked }"></view>
							<text class="module-title">{{ item.label }}</text>
							<text class="module-desc">{{ item.desc }}</text>
						</view>
					</view>
				</view>
			</view>
		</scroll-view>

		<view class="bottom-action-wrap">
			<view class="bottom-action" :class="{ disabled: !canSubmit }" @tap="submitSuite"><text>{{ ctaText }}</text></view>
		</view>

		<view v-if="noticeText" class="center-notice" @touchmove.stop.prevent @tap.stop @touchend.stop>
			<view class="notice-close" @tap.stop="closeCenterNotice" @touchend.stop.prevent="closeCenterNotice"><xcx-close-icon class="close-icon" /></view>
			<text>{{ noticeText }}</text>
		</view>

		<view v-if="selectorOpen" class="selector-mask" @touchmove.stop.prevent @tap="closeSettingSheet" @touchend.stop.prevent="closeSettingSheet">
			<view class="selector-sheet" @touchmove.stop @tap.stop @touchend.stop>
				<view class="sheet-grabber"></view>
				<view class="sheet-head">
					<text class="sheet-title">选择{{ activeSettingRow?.label }}</text>
					<view class="sheet-close" @tap.stop="closeSettingSheet" @touchend.stop.prevent="closeSettingSheet"><xcx-close-icon class="close-icon" size="small" /></view>
				</view>
				<view class="option-list">
					<view
						v-for="option in activeSettingRow?.options || []"
						:key="option"
						class="sheet-option"
						:class="{ active: activeSettingRow && settingValues[activeSettingRow.key] === option }"
						@tap="selectSettingOption(option)"
					>
						<text>{{ option }}</text>
						<view class="sheet-check" :class="{ active: activeSettingRow && settingValues[activeSettingRow.key] === option }"></view>
					</view>
				</view>
			</view>
		</view>
	</view>
</template>

<style lang="scss" scoped>
.suite-page {
	position: relative;
	width: 100%;
	height: 100vh;
	background: #f5f6f8;
	display: flex;
	flex-direction: column;
	color: #20242b;
	overflow: hidden;
}

.suite-scroll {
	flex: 1;
	min-height: 0;
	background: #f5f6f8;
	-webkit-overflow-scrolling: touch;
}

.suite-content {
	padding: 20rpx 28rpx 184rpx;
	box-sizing: border-box;
}

.form-card {
	position: relative;
	margin-bottom: 20rpx;
	padding: 34rpx 26rpx 30rpx;
	border-radius: 22rpx;
	background: #fff;
	border: 1rpx solid rgba(227, 229, 234, 0.5);
	box-shadow: 0 8rpx 28rpx rgba(166, 179, 194, 0.08);
	box-sizing: border-box;
}

.upload-card {
	min-height: 266rpx;
}

.section-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
	min-height: 44rpx;
}

.section-title {
	font-size: 32rpx;
	line-height: 44rpx;
	font-weight: 800;
	color: #20242b;
}

.help-dot {
	margin-left: 10rpx;
	width: 34rpx;
	height: 34rpx;
	border-radius: 50%;
	border: 3rpx solid #b7bbc4;
	box-sizing: border-box;
	display: flex;
	align-items: center;
	justify-content: center;
	font-size: 22rpx;
	font-weight: 800;
	color: #a1a6b0;
}

.upload-card .section-head {
	justify-content: flex-start;
}

.upload-hint {
	display: block;
	margin-top: 18rpx;
	font-size: 24rpx;
	line-height: 32rpx;
	color: #a1a6b0;
}

.slot-list {
	margin-top: 18rpx;
	display: grid;
	grid-template-columns: repeat(3, minmax(0, 1fr));
	gap: 12rpx;
}

.slot-item {
	min-height: 116rpx;
	padding: 16rpx 14rpx;
	border-radius: 16rpx;
	border: 2rpx solid #edf0f4;
	background: #fafbfc;
	display: flex;
	flex-direction: column;
	gap: 8rpx;
	box-sizing: border-box;
}

.slot-item.filled {
	border-color: #bfe0ff;
	background: #f7fbff;
}

.slot-item.active {
	border-style: dashed;
	border-color: #8ebeed;
}

.slot-index {
	width: 30rpx;
	height: 30rpx;
	border-radius: 50%;
	background: #e6eaf0;
	display: flex;
	align-items: center;
	justify-content: center;
}

.slot-index text {
	font-size: 18rpx;
	font-weight: 800;
	color: #5c6675;
}

.slot-copy {
	min-width: 0;
	display: flex;
	flex-direction: column;
	gap: 4rpx;
}

.slot-title {
	font-size: 23rpx;
	line-height: 30rpx;
	font-weight: 800;
	color: #20242b;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.slot-desc,
.slot-status {
	font-size: 20rpx;
	line-height: 27rpx;
	color: #9aa1ad;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.slot-item.filled .slot-index {
	background: #5ba7ed;
}

.slot-item.filled .slot-index text {
	color: #fff;
}

.slot-item.filled .slot-status {
	color: #377fd1;
	font-weight: 700;
}

.settings-card {
	padding-bottom: 22rpx;
}

.setting-list {
	margin-top: 24rpx;
}

.setting-row {
	height: 108rpx;
	display: flex;
	align-items: center;
	justify-content: space-between;
	border-bottom: 2rpx solid #f0f1f3;
}

.setting-row.active .setting-value {
	color: #377fd1;
}

.setting-row:last-child {
	border-bottom: 0;
}

.preset-card {
	margin-top: 22rpx;
	padding: 20rpx 22rpx;
	border-radius: 16rpx;
	background: #f7fbff;
	border: 2rpx solid #dcecff;
	box-sizing: border-box;
}

.preset-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 16rpx;
}

.preset-head text {
	font-size: 25rpx;
	line-height: 32rpx;
	font-weight: 800;
	color: #2f75bb;
}

.preset-desc {
	display: block;
	margin-top: 8rpx;
	font-size: 23rpx;
	line-height: 31rpx;
	color: #768294;
}

.preset-strategy {
	display: block;
	margin-top: 8rpx;
	font-size: 22rpx;
	line-height: 30rpx;
	color: #526072;
}

.preset-structure {
	margin-top: 14rpx;
	display: flex;
	flex-wrap: wrap;
	gap: 8rpx;
}

.preset-structure text {
	height: 36rpx;
	line-height: 36rpx;
	padding: 0 10rpx;
	border-radius: 9rpx;
	background: #fff;
	font-size: 20rpx;
	font-weight: 800;
	color: #377fd1;
}

.sample-card {
	padding-bottom: 26rpx;
}

.sample-note {
	height: 38rpx;
	line-height: 38rpx;
	padding: 0 14rpx;
	border-radius: 12rpx;
	background: #f2f6fb;
	font-size: 22rpx;
	font-weight: 700;
	color: #7b8798;
}

.sample-scroll {
	margin-top: 22rpx;
	width: 100%;
	white-space: nowrap;
}

.sample-strip {
	display: inline-flex;
	gap: 14rpx;
	padding-bottom: 2rpx;
}

.sample-item {
	position: relative;
	width: 258rpx;
	min-height: 178rpx;
	padding: 20rpx 18rpx 54rpx;
	border-radius: 18rpx;
	background: #f8fafc;
	border: 2rpx solid #e8edf4;
	box-sizing: border-box;
	white-space: normal;
}

.sample-title {
	display: block;
	font-size: 27rpx;
	line-height: 34rpx;
	font-weight: 800;
	color: #20242b;
}

.sample-platform {
	display: block;
	margin-top: 7rpx;
	font-size: 22rpx;
	line-height: 30rpx;
	color: #5f9bd7;
	font-weight: 800;
}

.sample-tags {
	margin-top: 12rpx;
	display: flex;
	flex-wrap: wrap;
	gap: 7rpx;
}

.sample-tags text {
	height: 34rpx;
	line-height: 34rpx;
	padding: 0 10rpx;
	border-radius: 9rpx;
	background: #fff;
	font-size: 19rpx;
	font-weight: 700;
	color: #7f8a9a;
}

.sample-expect {
	margin-top: 12rpx;
	display: flex;
	align-items: center;
	gap: 8rpx;
	min-width: 0;
}

.sample-expect text {
	min-width: 0;
	max-width: 160rpx;
	height: 34rpx;
	line-height: 34rpx;
	padding: 0 10rpx;
	border-radius: 9rpx;
	background: #edf6ff;
	color: #2463a6;
	font-size: 20rpx;
	font-weight: 700;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.sample-action {
	position: absolute;
	right: 16rpx;
	bottom: 14rpx;
	width: 70rpx;
	height: 34rpx;
	line-height: 34rpx;
	border-radius: 10rpx;
	background: #20242b;
	text-align: center;
	font-size: 20rpx;
	font-weight: 800;
	color: #fff;
}

.plan-preview {
	margin-top: 20rpx;
	padding: 20rpx 22rpx;
	border-radius: 18rpx;
	background: #f7fbff;
	border: 2rpx solid #dcecff;
	box-sizing: border-box;
}

.plan-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 16rpx;
}

.plan-title {
	font-size: 26rpx;
	line-height: 34rpx;
	font-weight: 800;
	color: #2f75bb;
}

.plan-total {
	font-size: 23rpx;
	line-height: 32rpx;
	font-weight: 800;
	color: #768294;
	flex-shrink: 0;
}

.plan-grid {
	margin-top: 15rpx;
	display: grid;
	grid-template-columns: repeat(2, minmax(0, 1fr));
	gap: 10rpx;
}

.plan-item {
	height: 48rpx;
	padding: 0 12rpx;
	border-radius: 12rpx;
	background: #fff;
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 10rpx;
	box-sizing: border-box;
}

.plan-label {
	min-width: 0;
	font-size: 22rpx;
	font-weight: 800;
	color: #364154;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.plan-count {
	font-size: 20rpx;
	font-weight: 800;
	color: #377fd1;
	flex-shrink: 0;
}

.quality-panel {
	margin-top: 16rpx;
	padding: 16rpx;
	border-radius: 16rpx;
	background: #fff;
	border: 2rpx solid #e8edf4;
	box-sizing: border-box;
}

.quality-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 12rpx;
}

.quality-title {
	font-size: 24rpx;
	line-height: 32rpx;
	font-weight: 800;
	color: #2f75bb;
}

.quality-sub {
	max-width: 300rpx;
	font-size: 21rpx;
	line-height: 30rpx;
	color: #7b8798;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.readiness-grid {
	margin-top: 12rpx;
	display: grid;
	grid-template-columns: repeat(2, minmax(0, 1fr));
	gap: 8rpx;
}

.readiness-item {
	min-width: 0;
	height: 46rpx;
	padding: 0 10rpx;
	border-radius: 12rpx;
	background: #f5f7fa;
	display: flex;
	align-items: center;
	gap: 7rpx;
	box-sizing: border-box;
}

.readiness-dot {
	width: 9rpx;
	height: 9rpx;
	border-radius: 50%;
	background: #c8ced8;
	flex-shrink: 0;
}

.readiness-item.ready .readiness-dot {
	background: #39a86b;
}

.readiness-label {
	font-size: 20rpx;
	line-height: 28rpx;
	color: #7b8798;
	flex-shrink: 0;
}

.readiness-value {
	min-width: 0;
	font-size: 20rpx;
	line-height: 28rpx;
	font-weight: 800;
	color: #364154;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.rule-block {
	margin-top: 10rpx;
	display: flex;
	align-items: flex-start;
	gap: 10rpx;
}

.rule-label {
	width: 48rpx;
	height: 30rpx;
	line-height: 30rpx;
	border-radius: 8rpx;
	background: #eff6ff;
	text-align: center;
	font-size: 19rpx;
	font-weight: 800;
	color: #377fd1;
	flex-shrink: 0;
}

.rule-text {
	flex: 1;
	min-width: 0;
	font-size: 21rpx;
	line-height: 30rpx;
	color: #526072;
	display: -webkit-box;
	-webkit-line-clamp: 2;
	-webkit-box-orient: vertical;
	overflow: hidden;
}

.setting-left {
	display: flex;
	align-items: center;
	min-width: 0;
	flex-shrink: 0;
}

@keyframes dot-pulse {
	0%, 100% { box-shadow: 0 0 0 4rpx rgba(91, 167, 237, 0.12); }
	50% { box-shadow: 0 0 0 9rpx rgba(91, 167, 237, 0.22); }
}

.setting-dot {
	width: 12rpx;
	height: 12rpx;
	border-radius: 50%;
	background: #e0e4eb;
	margin-right: 18rpx;
	flex-shrink: 0;
	transition: all 0.2s ease;
}

.setting-row.active .setting-dot {
	background: #5ba7ed;
	animation: dot-pulse 1.6s infinite ease-in-out;
}

.setting-label {
	flex-shrink: 0;
	font-size: 30rpx;
	font-weight: 500;
	color: #20242b;
}

.setting-right {
	flex: 1;
	min-width: 0;
	display: flex;
	align-items: center;
	justify-content: flex-end;
	gap: 16rpx;
}

.setting-value {
	max-width: 310rpx;
	font-size: 29rpx;
	line-height: 1;
	color: #85878d;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.row-chevron {
	width: 16rpx;
	height: 16rpx;
	border-top: 3rpx solid #6f737c;
	border-right: 3rpx solid #6f737c;
	transform: rotate(45deg);
	box-sizing: border-box;
}

.demand-card {
	padding-bottom: 24rpx;
}

.demand-head {
	align-items: center;
}

.ai-help {
	height: 58rpx;
	padding: 0 18rpx;
	border-radius: 30rpx;
	border: 2rpx solid #edf1f5;
	background: #fff;
	display: flex;
	align-items: center;
	gap: 8rpx;
	box-sizing: border-box;
}

.ai-help.loading {
	opacity: 0.72;
	pointer-events: none;
}

.ai-help text {
	font-size: 27rpx;
	color: #5a98d8;
}

@keyframes bulb-glow {
	0%, 100% {
		background: transparent;
		box-shadow: none;
		border-color: #78b9ea;
	}
	50% {
		background: rgba(255, 222, 102, 0.45);
		box-shadow: 0 0 12rpx rgba(255, 206, 68, 0.7);
		border-color: #ffcc44;
	}
}

.ai-bulb {
	position: relative;
	width: 28rpx;
	height: 28rpx;
	border-radius: 50%;
	border: 3rpx solid #78b9ea;
	box-sizing: border-box;
	animation: bulb-glow 2s infinite ease-in-out;
}

.ai-bulb::before {
	content: '';
	position: absolute;
	left: 8rpx;
	bottom: -7rpx;
	width: 10rpx;
	height: 6rpx;
	border-radius: 3rpx;
	background: #78b9ea;
}

.ai-bulb::after {
	content: '';
	position: absolute;
	left: 7rpx;
	top: 8rpx;
	width: 10rpx;
	height: 8rpx;
	border-left: 3rpx solid #78b9ea;
	border-right: 3rpx solid #78b9ea;
	box-sizing: border-box;
}

.demand-input {
	margin-top: 22rpx;
	width: 100%;
	height: 224rpx;
	padding: 18rpx 20rpx;
	border-radius: 18rpx;
	border: 2rpx solid #e6e9ee;
	background: #fbfcfd;
	box-sizing: border-box;
	font-size: 28rpx;
	line-height: 36rpx;
	color: #20242b;
}

.demand-input:focus,
.demand-card:active .demand-input {
	border-color: #d8ecff;
	background: #fff;
}

.demand-foot {
	margin-top: 12rpx;
	display: flex;
	justify-content: flex-end;
}

.demand-foot text {
	font-size: 22rpx;
	color: #a5aab3;
}

.brief-tags {
	margin-top: 16rpx;
	display: flex;
	flex-wrap: wrap;
	gap: 10rpx;
}

.brief-tag {
	height: 44rpx;
	padding: 0 13rpx;
	border-radius: 12rpx;
	background: #f4f6f9;
	display: flex;
	align-items: center;
	gap: 7rpx;
	box-sizing: border-box;
}

.brief-tag text {
	font-size: 21rpx;
	font-weight: 700;
	color: #8b95a3;
}

.brief-dot {
	width: 9rpx;
	height: 9rpx;
	border-radius: 50%;
	background: #c8ced8;
}

.brief-tag.filled {
	background: #edf8f1;
}

.brief-tag.filled text {
	color: #388357;
}

.brief-tag.filled .brief-dot {
	background: #39a86b;
}

.field-assist-list {
	margin-top: 16rpx;
	display: flex;
	flex-direction: column;
	gap: 10rpx;
}

.field-assist-row {
	min-height: 78rpx;
	padding: 12rpx 12rpx 12rpx 16rpx;
	border-radius: 14rpx;
	background: #f8fafc;
	border: 2rpx solid #e8edf4;
	display: flex;
	align-items: center;
	gap: 14rpx;
	box-sizing: border-box;
}

.field-copy {
	flex: 1;
	min-width: 0;
	display: flex;
	flex-direction: column;
	gap: 4rpx;
}

.field-label {
	font-size: 21rpx;
	line-height: 28rpx;
	font-weight: 800;
	color: #2f75bb;
}

.field-value {
	font-size: 23rpx;
	line-height: 31rpx;
	color: #536072;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.field-actions {
	display: flex;
	align-items: center;
	gap: 8rpx;
	flex-shrink: 0;
}

.field-btn {
	width: 82rpx;
	height: 52rpx;
	margin: 0;
	padding: 0;
	border-radius: 12rpx;
	background: #fff;
	border: 2rpx solid #dbe5f0;
	color: #526072;
	font-size: 21rpx;
	font-weight: 800;
	line-height: 48rpx;
	box-sizing: border-box;
}

.field-btn::after {
	border: 0;
}

.field-btn.primary {
	border-color: #20242b;
	background: #20242b;
	color: #fff;
}

.field-btn.loading,
.field-btn.disabled {
	opacity: 0.45;
	pointer-events: none;
}

.ai-draft-card {
	margin-top: 18rpx;
	padding: 20rpx;
	border-radius: 18rpx;
	border: 2rpx solid #dcecff;
	background: #f7fbff;
	box-sizing: border-box;
}

.draft-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 16rpx;
}

.draft-title-wrap {
	min-width: 0;
	display: flex;
	align-items: center;
	gap: 10rpx;
}

.draft-dot {
	width: 14rpx;
	height: 14rpx;
	border-radius: 50%;
	background: #5ba7ed;
	box-shadow: 0 0 0 7rpx rgba(91, 167, 237, 0.12);
	flex-shrink: 0;
}

.draft-title {
	font-size: 26rpx;
	line-height: 34rpx;
	font-weight: 800;
	color: #2f75bb;
}

.draft-count {
	font-size: 22rpx;
	line-height: 30rpx;
	color: #7f8da1;
	flex-shrink: 0;
}

.draft-text {
	display: block;
	margin-top: 14rpx;
	max-height: 216rpx;
	font-size: 25rpx;
	line-height: 36rpx;
	color: #354154;
	white-space: pre-line;
	overflow: hidden;
}

.draft-segments {
	margin-top: 16rpx;
	display: flex;
	flex-direction: column;
	gap: 10rpx;
}

.draft-segment {
	min-height: 72rpx;
	padding: 12rpx 12rpx 12rpx 16rpx;
	border-radius: 14rpx;
	background: #fff;
	border: 2rpx solid #e8edf4;
	display: flex;
	align-items: center;
	gap: 14rpx;
	box-sizing: border-box;
}

.segment-copy {
	flex: 1;
	min-width: 0;
	display: flex;
	flex-direction: column;
	gap: 4rpx;
}

.segment-label {
	font-size: 21rpx;
	line-height: 28rpx;
	font-weight: 800;
	color: #2f75bb;
}

.segment-value {
	font-size: 23rpx;
	line-height: 31rpx;
	color: #536072;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.segment-btn {
	width: 126rpx;
	height: 52rpx;
	margin: 0;
	padding: 0;
	border-radius: 12rpx;
	background: #eff6ff;
	color: #2f75bb;
	font-size: 21rpx;
	font-weight: 800;
	line-height: 52rpx;
	flex-shrink: 0;
}

.segment-btn::after {
	border: 0;
}

.draft-tags {
	margin-top: 16rpx;
	display: flex;
	flex-wrap: wrap;
	gap: 8rpx;
}

.draft-tag {
	height: 38rpx;
	padding: 0 12rpx;
	border-radius: 10rpx;
	background: #fff;
	border: 2rpx solid #e8edf4;
	box-sizing: border-box;
	display: flex;
	align-items: center;
}

.draft-tag text {
	font-size: 20rpx;
	font-weight: 700;
	color: #8b95a3;
}

.draft-tag.filled {
	border-color: #bce8cd;
	background: #eef9f2;
}

.draft-tag.filled text {
	color: #388357;
}

.draft-actions {
	margin-top: 18rpx;
	display: grid;
	grid-template-columns: 1.15fr 0.82fr 0.82fr 0.82fr;
	gap: 10rpx;
}

.draft-btn {
	height: 58rpx;
	margin: 0;
	padding: 0 8rpx;
	border-radius: 14rpx;
	border: 2rpx solid #dbe5f0;
	background: #fff;
	color: #526072;
	font-size: 23rpx;
	font-weight: 800;
	line-height: 54rpx;
	box-sizing: border-box;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.draft-btn::after {
	border: 0;
}

.draft-btn.primary {
	border-color: #20242b;
	background: #20242b;
	color: #fff;
}

.draft-btn.ghost {
	color: #8b95a3;
}

.draft-btn.loading {
	opacity: 0.6;
	pointer-events: none;
}

.input-ph,
.demand-static .muted {
	color: #9b9fa8;
}

.demand-static {
	display: block;
	white-space: pre-line;
	overflow: hidden;
}

.demand-static text {
	font-size: 28rpx;
	line-height: 36rpx;
}

.structure-card {
	padding-bottom: 26rpx;
}

.structure-option,
.structure-custom {
	margin-top: 24rpx;
	border-radius: 18rpx;
	background: #f8f9fb;
	box-sizing: border-box;
}

.structure-option {
	min-height: 132rpx;
	padding: 28rpx 30rpx;
	display: flex;
	align-items: flex-start;
	gap: 14rpx;
	border: 2rpx solid transparent;
}

.structure-option.active {
	border-color: #6aa7e8;
	background: #fbfdff;
}

.structure-custom {
	padding: 26rpx 30rpx 30rpx;
	border: 2rpx solid transparent;
}

.structure-custom.active {
	border-color: #6aa7e8;
	background: #fbfdff;
}

.custom-head {
	display: flex;
	align-items: flex-start;
	gap: 14rpx;
}

.check-square {
	position: relative;
	width: 34rpx;
	height: 34rpx;
	border-radius: 10rpx;
	border: 3rpx solid #d4d8df;
	background: #fff;
	box-sizing: border-box;
	flex-shrink: 0;
	margin-top: 3rpx;
}

.check-square.active {
	background: #5ba7ed;
	border-color: #5ba7ed;
}

.check-square.active::before,
.module-check.active::before,
.sheet-check.active::before {
	content: '';
	position: absolute;
	left: 8rpx;
	top: 5rpx;
	width: 12rpx;
	height: 7rpx;
	border-left: 4rpx solid #fff;
	border-bottom: 4rpx solid #fff;
	transform: rotate(-45deg);
	box-sizing: border-box;
}

.option-copy {
	display: flex;
	flex-direction: column;
	min-width: 0;
}

.option-title {
	font-size: 30rpx;
	line-height: 38rpx;
	font-weight: 800;
	color: #20242b;
}

.option-desc {
	margin-top: 8rpx;
	font-size: 26rpx;
	line-height: 34rpx;
	color: #a2a6ad;
}

.smart-plan {
	margin-top: 20rpx;
	display: flex;
	flex-wrap: wrap;
	gap: 10rpx;
}

.smart-plan-item {
	height: 46rpx;
	padding: 0 12rpx;
	border-radius: 10rpx;
	background: #fff;
	border: 2rpx solid #e8edf4;
	display: flex;
	align-items: center;
	gap: 8rpx;
	box-sizing: border-box;
}

.smart-plan-label {
	font-size: 22rpx;
	font-weight: 700;
	color: #364154;
}

.smart-plan-count {
	font-size: 20rpx;
	font-weight: 800;
	color: #377fd1;
}

.structure-list {
	margin-top: 24rpx;
	display: flex;
	flex-direction: column;
	gap: 22rpx;
}

.structure-row {
	min-height: 118rpx;
	padding: 24rpx 22rpx;
	border-radius: 16rpx;
	background: #fff;
	display: flex;
	align-items: center;
	justify-content: space-between;
	box-sizing: border-box;
	box-shadow: 0 10rpx 26rpx rgba(28, 42, 64, 0.04);
}

.structure-copy {
	min-width: 0;
	padding-right: 18rpx;
}

.structure-title-row {
	display: flex;
	align-items: center;
	gap: 10rpx;
}

.structure-title {
	font-size: 30rpx;
	line-height: 38rpx;
	font-weight: 800;
	color: #20242b;
}

.smart-badge {
	height: 30rpx;
	line-height: 30rpx;
	padding: 0 8rpx;
	border-radius: 6rpx;
	background: #e9f4ff;
	font-size: 19rpx;
	font-weight: 800;
	color: #2f75bb;
}

.structure-desc {
	margin-top: 8rpx;
	max-width: 360rpx;
	font-size: 25rpx;
	line-height: 32rpx;
	color: #a0a4ab;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.counter {
	height: 60rpx;
	padding: 0 6rpx;
	border-radius: 14rpx;
	background: #f1f3f7;
	display: flex;
	align-items: center;
	justify-content: center;
	gap: 6rpx;
	box-sizing: border-box;
	flex-shrink: 0;
}

.counter-btn {
	position: relative;
	width: 48rpx;
	height: 48rpx;
	border-radius: 10rpx;
	background: #ffffff;
	box-shadow: 0 2rpx 6rpx rgba(0, 0, 0, 0.04);
	display: flex;
	align-items: center;
	justify-content: center;
	color: #20242b;
	transition: transform 0.1s ease, background-color 0.1s ease;
}

.counter-btn:not(.disabled):active {
	transform: scale(0.9);
	background: #eef0f5;
}

.counter-btn.disabled {
	color: #d7dbe2;
	background: transparent;
	box-shadow: none;
}

.minus-line,
.plus-line {
	position: relative;
	width: 18rpx;
	height: 18rpx;
}

.minus-line::before,
.plus-line::before,
.plus-line::after {
	content: '';
	position: absolute;
	left: 50%;
	top: 50%;
	border-radius: 3rpx;
	background: currentColor;
	transform: translate(-50%, -50%);
}

.minus-line::before,
.plus-line::before {
	width: 18rpx;
	height: 3rpx;
}

.plus-line::after {
	width: 3rpx;
	height: 18rpx;
}

.counter-num {
	min-width: 20rpx;
	font-size: 30rpx;
	font-weight: 800;
	line-height: 1;
	text-align: center;
	color: #20242b;
}

.module-card {
	padding-bottom: 28rpx;
}

.module-count {
	font-size: 24rpx;
	color: #8c929c;
}

.module-grid {
	margin-top: 24rpx;
	display: grid;
	grid-template-columns: 1fr 1fr;
	gap: 18rpx;
}

.module-item {
	position: relative;
	min-height: 146rpx;
	padding: 36rpx 18rpx 20rpx 32rpx;
	border-radius: 16rpx;
	border: 2rpx solid #eceff3;
	background: #fff;
	box-sizing: border-box;
}

.module-item.active {
	border-color: #b9dbff;
	background: #fbfdff;
}

.module-check {
	position: absolute;
	right: 18rpx;
	top: 18rpx;
	width: 34rpx;
	height: 34rpx;
	border-radius: 10rpx;
	border: 3rpx solid #d8dce2;
	background: #fff;
	box-sizing: border-box;
}

.module-check.active {
	border-color: #56a5ec;
	background: #56a5ec;
}

.module-title {
	display: block;
	font-size: 29rpx;
	line-height: 38rpx;
	font-weight: 800;
	color: #20242b;
}

.module-desc {
	display: block;
	margin-top: 8rpx;
	font-size: 24rpx;
	line-height: 32rpx;
	color: #a0a4ab;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.bottom-action-wrap {
	position: fixed;
	left: 0;
	right: 0;
	bottom: 0;
	z-index: 50;
	padding: 20rpx 28rpx calc(28rpx + env(safe-area-inset-bottom));
	background: linear-gradient(180deg, rgba(245, 246, 248, 0), #fff 22%, #fff 100%);
	box-sizing: border-box;
}

.bottom-action {
	height: 92rpx;
	border-radius: 20rpx;
	background: #17191f;
	display: flex;
	align-items: center;
	justify-content: center;
	transition: transform 0.12s ease, background-color 0.12s ease;
}

.bottom-action.disabled {
	background: #8d8d90;
}

.bottom-action text {
	max-width: 100%;
	font-size: 30rpx;
	font-weight: 800;
	color: #fff;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}

.history-hit {
	width: 72rpx;
	height: 72rpx;
	display: flex;
	align-items: center;
	justify-content: center;
}

.history-clock {
	position: relative;
	width: 42rpx;
	height: 42rpx;
	border-radius: 50%;
	border: 5rpx solid #20242b;
	box-sizing: border-box;
}

.history-clock::before,
.history-clock::after {
	content: '';
	position: absolute;
	left: 16rpx;
	top: 9rpx;
	border-radius: 3rpx;
	background: #20242b;
	transform-origin: center bottom;
}

.history-clock::before {
	width: 4rpx;
	height: 13rpx;
}

.history-clock::after {
	width: 14rpx;
	height: 4rpx;
	top: 19rpx;
	transform: rotate(28deg);
	transform-origin: left center;
}

.center-notice {
	position: fixed;
	left: 50%;
	top: 50%;
	z-index: 90;
	width: 330rpx;
	height: 182rpx;
	margin-left: -165rpx;
	margin-top: -91rpx;
	border-radius: 24rpx;
	background: rgba(32, 32, 32, 0.62);
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	color: #fff;
}

.notice-close {
	position: relative;
	width: 70rpx;
	height: 70rpx;
	border-radius: 50%;
	border: 5rpx solid #fff;
	box-sizing: border-box;
	display: flex;
	align-items: center;
	justify-content: center;
	margin-bottom: 16rpx;
}

.notice-close .close-icon {
	width: 34rpx;
	height: 34rpx;
}

.notice-close .close-icon::before,
.notice-close .close-icon::after {
	width: 38rpx;
	height: 5rpx;
}

.center-notice text {
	font-size: 32rpx;
	font-weight: 800;
}

.selector-mask {
	position: fixed;
	left: 0;
	right: 0;
	top: 0;
	bottom: 0;
	z-index: 80;
	background: rgba(0, 0, 0, 0.28);
	touch-action: none;
}

.selector-sheet {
	position: absolute;
	left: 0;
	right: 0;
	bottom: 0;
	padding: 14rpx 28rpx calc(36rpx + env(safe-area-inset-bottom));
	border-radius: 32rpx 32rpx 0 0;
	background: #fff;
	box-sizing: border-box;
}

.sheet-grabber {
	width: 72rpx;
	height: 8rpx;
	border-radius: 8rpx;
	background: #e3e5ea;
	margin: 0 auto 22rpx;
}

.sheet-head {
	height: 74rpx;
	display: flex;
	align-items: center;
	justify-content: space-between;
}

.sheet-title {
	font-size: 32rpx;
	font-weight: 800;
	color: #20242b;
}

.sheet-close {
	position: relative;
	z-index: 3;
	width: 56rpx;
	height: 56rpx;
	border-radius: 50%;
	background: #f3f4f7;
	color: #7a7e86;
	display: flex;
	align-items: center;
	justify-content: center;
}

.option-list {
	padding-top: 4rpx;
}

.sheet-option {
	height: 92rpx;
	padding: 0 4rpx;
	border-bottom: 2rpx solid #f0f1f4;
	display: flex;
	align-items: center;
	justify-content: space-between;
	box-sizing: border-box;
}

.sheet-option:last-child {
	border-bottom: 0;
}

.sheet-option text {
	font-size: 30rpx;
	font-weight: 600;
	color: #20242b;
}

.sheet-option.active text {
	color: #377fd1;
}

.sheet-check {
	position: relative;
	width: 34rpx;
	height: 34rpx;
	border-radius: 50%;
	border: 3rpx solid #d8dce3;
	box-sizing: border-box;
}

.sheet-check.active {
	border-color: #5ba7ed;
	background: #5ba7ed;
}

.aplus .suite-content {
	padding-top: 34rpx;
}

.aplus .form-card {
	margin-bottom: 28rpx;
	padding-top: 34rpx;
}

.aplus .upload-card {
	min-height: 238rpx;
}

.aplus .settings-card {
	padding-bottom: 24rpx;
}

.aplus .demand-card {
	padding-bottom: 26rpx;
}
</style>
