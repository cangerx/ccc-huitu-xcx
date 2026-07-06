export type CommerceSampleBriefField =
	| 'productName'
	| 'sellingPoints'
	| 'audience'
	| 'scenario'
	| 'specs'
	| 'bannedWords';

export type CommerceSampleBrief = {
	key: string;
	title: string;
	platform: string;
	tags: string[];
	brief: Record<CommerceSampleBriefField, string>;
	expected: {
		outputCount: number;
		structureKeys: string[];
		primaryChecks: string[];
		avoidChecks: string[];
	};
};

export const commerceSampleFieldLabels: Record<CommerceSampleBriefField, string> = {
	productName: '产品名称',
	sellingPoints: '核心卖点',
	audience: '适用人群',
	scenario: '期望场景',
	specs: '具体参数',
	bannedWords: '禁用词',
};

export const commerceRegressionSamples: CommerceSampleBrief[] = [
	{
		key: 'air-fryer-amazon',
		title: '空气炸锅跨境套图',
		platform: 'Amazon',
		tags: ['白底图', '场景图', '尺寸图'],
		brief: {
			productName: '6L 可视化空气炸锅',
			sellingPoints: '大容量、少油烹饪、透明视窗、易清洁炸篮、薯条鸡翅快速出餐',
			audience: '美国小家庭、健身控油人群、厨房新手',
			scenario: '现代厨房台面、家庭聚餐、周末零食准备',
			specs: '6L 容量，1500W，触控面板，可拆洗炸篮',
			bannedWords: '医疗功效、绝对化词、虚假认证',
		},
		expected: {
			outputCount: 7,
			structureKeys: ['white', 'scene', 'selling', 'detail', 'compare'],
			primaryChecks: ['首图白底单商品', '英文短卖点预留', '容量和尺寸信息清楚', '商品视窗和炸篮不变形'],
			avoidChecks: ['不出现平台徽章', '不生成虚假认证', '不改变面板和透明视窗位置'],
		},
	},
	{
		key: 'shaver-jd',
		title: '剃须刀礼盒品质套图',
		platform: '京东',
		tags: ['品质主图', '参数卖点', '礼盒包装'],
		brief: {
			productName: '男士电动剃须刀礼盒',
			sellingPoints: '浮动三刀头、全身水洗、Type-C 快充、长续航、礼盒包装',
			audience: '商务男士、送礼人群、日常通勤用户',
			scenario: '浴室台面、商务出差、节日礼赠',
			specs: 'IPX7 防水，60 分钟续航，5 分钟快充',
			bannedWords: '永久、第一、最高级',
		},
		expected: {
			outputCount: 7,
			structureKeys: ['white', 'selling', 'detail', 'scene', 'trust'],
			primaryChecks: ['刀头结构一致', '礼盒包装完整', '参数层级清楚', '服务保障可信'],
			avoidChecks: ['不夸大续航', '不生成医疗功效', '不改变刀头数量'],
		},
	},
	{
		key: 'storage-pdd',
		title: '桌面收纳强卖点套图',
		platform: '拼多多',
		tags: ['强卖点', '对比图', '细节图'],
		brief: {
			productName: '多层桌面收纳盒',
			sellingPoints: '大容量分区、抽屉防尘、桌面立刻整洁、透明可视、安装简单',
			audience: '学生宿舍、办公室白领、租房用户',
			scenario: '书桌整理前后对比、办公桌、化妆台',
			specs: '三层抽屉，可叠放，透明 PET 材质',
			bannedWords: '全网最低、绝对便宜、永久防尘',
		},
		expected: {
			outputCount: 8,
			structureKeys: ['white', 'selling', 'scene', 'detail', 'trust'],
			primaryChecks: ['主体足够大', '收纳前后对比明确', '抽屉层数正确', '透明材质可识别'],
			avoidChecks: ['不出现绝对低价承诺', '不改变抽屉层数', '不混入其他品牌文具'],
		},
	},
	{
		key: 'bottle-xhs',
		title: '保温杯种草套图',
		platform: '小红书商城',
		tags: ['封面图', '生活方式', '质感细节'],
		brief: {
			productName: '轻量便携保温杯',
			sellingPoints: '316 不锈钢内胆、长效保温、单手开盖、防漏杯盖、通勤轻便',
			audience: '上班族、学生、户外轻旅行用户',
			scenario: '通勤包内、咖啡桌、露营野餐、办公室桌面',
			specs: '480ml，约 230g，食品级硅胶密封圈',
			bannedWords: '治疗、永久保温、绝对不漏',
		},
		expected: {
			outputCount: 7,
			structureKeys: ['white', 'scene', 'selling', 'detail', 'trust'],
			primaryChecks: ['生活方式自然', '杯身颜色和杯盖一致', '轻卖点不硬广', '细节展示内胆和密封圈'],
			avoidChecks: ['不承诺永久保温', '不生成医疗饮水功效', '不改变杯身比例'],
		},
	},
	{
		key: 'pet-cleaner-taobao',
		title: '宠物除味喷雾淘宝套图',
		platform: '淘宝/天猫',
		tags: ['白底主图', '场景图', '保障图'],
		brief: {
			productName: '宠物除味喷雾',
			sellingPoints: '快速除味、猫狗家庭适用、温和配方、沙发猫窝鞋柜多场景',
			audience: '养猫养狗家庭、租房用户、宠物店',
			scenario: '客厅沙发、猫砂盆旁、宠物窝、玄关鞋柜',
			specs: '500ml 喷雾瓶，植物来源香型，按压喷头',
			bannedWords: '杀菌、消毒、医疗功效、百分百除味',
		},
		expected: {
			outputCount: 7,
			structureKeys: ['white', 'scene', 'selling', 'detail', 'trust'],
			primaryChecks: ['喷雾瓶标签位置一致', '宠物场景干净真实', '卖点短句留白', '包装和使用步骤清楚'],
			avoidChecks: ['不写杀菌消毒', '不生成药品认证', '不夸大百分百效果'],
		},
	},
	{
		key: 'packing-box-1688',
		title: '包装纸箱批发套图',
		platform: '1688',
		tags: ['货源实力', '规格图', '包装清单'],
		brief: {
			productName: '加厚快递包装纸箱',
			sellingPoints: '五层瓦楞、抗压耐摔、多规格可选、批量采购、适合电商发货',
			audience: '电商商家、仓储发货团队、批发采购商',
			scenario: '仓库打包台、快递发货区、纸箱承重对比',
			specs: '三种常用尺寸，五层 BE 楞，支持定制印刷',
			bannedWords: '最强、绝对抗压、官方认证',
		},
		expected: {
			outputCount: 7,
			structureKeys: ['white', 'factory', 'detail', 'spec', 'scene'],
			primaryChecks: ['规格尺寸清楚', '批发货源可信', '瓦楞结构细节真实', '装箱和承重场景可理解'],
			avoidChecks: ['不做零售礼盒风', '不虚构认证', '不改变纸箱材质层数'],
		},
	},
	{
		key: 'camping-lamp-douyin',
		title: '露营灯直播套图',
		platform: '抖音小店',
		tags: ['直播封面', '场景图', '卖点图'],
		brief: {
			productName: '可充电复古露营灯',
			sellingPoints: '三档调光、长续航、挂钩手提两用、复古造型、户外氛围感',
			audience: '露营爱好者、庭院用户、夜钓用户、礼品用户',
			scenario: '帐篷内、营地桌面、庭院晚餐、车尾箱露营',
			specs: 'USB-C 充电，4000mAh，IPX4 防泼水，暖白光',
			bannedWords: '永久续航、防爆、绝对防水',
		},
		expected: {
			outputCount: 7,
			structureKeys: ['white', 'scene', 'selling', 'detail', 'trust'],
			primaryChecks: ['竖图封面主体醒目', '灯光氛围自然', '三档调光可视化', '充电口和挂钩细节清楚'],
			avoidChecks: ['不承诺永久续航', '不夸大防水等级', '不改变灯体复古造型'],
		},
	},
	{
		key: 'fitness-band-temu',
		title: '阻力带跨境套图',
		platform: 'Temu',
		tags: ['强卖点', '规格包装', '场景图'],
		brief: {
			productName: '家用健身阻力带套装',
			sellingPoints: '五档阻力、便携收纳、居家训练、腿臀塑形、入门友好',
			audience: '居家健身用户、瑜伽普拉提人群、旅行健身用户',
			scenario: '客厅训练、瑜伽垫、旅行收纳袋、动作示范',
			specs: '5 条不同阻力，天然乳胶，附收纳袋和训练指南',
			bannedWords: '减肥保证、医疗康复、绝对塑形',
		},
		expected: {
			outputCount: 7,
			structureKeys: ['white', 'scene', 'selling', 'detail', 'trust'],
			primaryChecks: ['五条阻力带颜色/数量正确', '包装清单完整', '动作场景清楚', '跨境英文卖点短'],
			avoidChecks: ['不承诺减肥效果', '不生成医疗康复场景', '不改变套装数量'],
		},
	},
	{
		key: 'skincare-shopify',
		title: '护肤精华独立站套图',
		platform: 'Shopify',
		tags: ['品牌主视觉', '生活方式', '信任图'],
		brief: {
			productName: '玻尿酸保湿精华',
			sellingPoints: '轻薄水感、保湿滋润、滴管瓶设计、日常护肤、清爽不黏',
			audience: '年轻护肤用户、干燥肌人群、独立站品牌受众',
			scenario: '浴室洗漱台、晨间护肤、白色毛巾、植物背景',
			specs: '30ml 滴管瓶，透明质地，外盒包装',
			bannedWords: '治疗、修复疾病、医生推荐、永久改善',
		},
		expected: {
			outputCount: 7,
			structureKeys: ['hero', 'scene', 'selling', 'detail', 'trust'],
			primaryChecks: ['品牌调性统一', '瓶身和滴管一致', '独立站首屏氛围', '包装和质地细节可信'],
			avoidChecks: ['不出现医疗功效', '不虚构医生背书', '不改变瓶身标签'],
		},
	},
];

export function formatCommerceSampleContent(sample: CommerceSampleBrief) {
	return (Object.keys(commerceSampleFieldLabels) as CommerceSampleBriefField[])
		.map(key => `${commerceSampleFieldLabels[key]}：${sample.brief[key]}`)
		.join('\n');
}
