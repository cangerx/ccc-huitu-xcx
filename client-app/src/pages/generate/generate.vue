<script setup lang="ts">
import { computed, ref } from 'vue';
import { onLoad } from '@dcloudio/uni-app';
import { apiRetrySuiteItem, apiSubmitTask, pollTask, type TaskType, type AITask } from '@/api/ai';
import { apiCompleteUpload } from '@/api/assets';
import { apiGetToolDetail, type AppTool } from '@/api/content';
import { uploadAssetFile } from '@/utils/upload';

const typeMeta: Record<TaskType, { title: string; placeholder: string; cost: number }> = {
	text_gen: { title: 'AI 文案生成', placeholder: '例如：周末去海边露营，想发一条朋友圈，语气轻松愉快', cost: 1 },
	image_gen: { title: 'AI 图片创作', placeholder: '例如：一只戴墨镜的柯基坐在沙滩上，卡通风格', cost: 5 },
	video_gen: { title: 'AI 视频生成', placeholder: '例如：一段城市夜景延时短视频脚本', cost: 20 },
	tts: { title: 'AI 智能配音', placeholder: '输入需要转成语音的文本内容', cost: 3 },
	quality_repair: { title: '画质修复', placeholder: '描述需要修复的图片问题，例如：提升清晰度、修复模糊、增强细节', cost: 8 },
};

type ReferenceAsset = {
	path: string;
	name: string;
	mimeType: string;
	sizeBytes: number;
	assetId: number;
};
type GenerateMode = 'normal' | 'pro';
type DynamicParamField = {
	key: string;
	label: string;
	type: 'string' | 'number' | 'integer' | 'boolean';
	required: boolean;
	placeholder: string;
	options: string[];
	min?: number;
	max?: number;
	maxLength?: number;
};
type ResultManifestItem = {
	index: number;
	label: string;
	url: string;
};
type SuitePlanItem = {
	index: number;
	key: string;
	label: string;
	count: number;
};
type SuiteProgressItem = {
	index: number;
	label: string;
	state: 'done' | 'active' | 'waiting' | 'failed';
	url: string;
};
type ResultManifestFailure = {
	index: number;
	key?: string;
	label?: string;
	message?: string;
};
type ResultManifest = {
	kind: string;
	toolCode?: string;
	ratio?: string;
	generated?: number;
	status?: string;
	failedItem?: ResultManifestFailure;
	items: ResultManifestItem[];
};
type SuiteInputParams = {
	platform: string;
	market: string;
	language: string;
	ratio: string;
	outputCount: number;
	structureMode: string;
	qualityRules: string[];
	avoidRules: string[];
	copyRules: string[];
};
type SuiteReviewItem = {
	key: string;
	label: string;
	value: string;
	status: 'ok' | 'warn' | 'fail';
};
type FailureHint = {
	title: string;
	detail: string;
	action: string;
};

const type = ref<TaskType>('text_gen');
const toolCode = ref('');
const toolMeta = ref<AppTool | null>(null);
const initialTaskId = ref(0);
const prompt = ref('');
const generateMode = ref<GenerateMode>('pro');
const status = ref<'' | 'running' | 'done' | 'fail'>('');
const statusText = ref('');
const result = ref<AITask | null>(null);
const runningTask = ref<AITask | null>(null);
const referenceAssets = ref<ReferenceAsset[]>([]);
const dynamicParamFields = ref<DynamicParamField[]>([]);
const dynamicParamValues = ref<Record<string, string | number | boolean>>({});
const pageTitle = computed(() => toolMeta.value?.label || typeMeta[type.value].title);
const hasReferenceAsset = computed(() => referenceAssets.value.length > 0);
const referenceAssetCount = computed(() => referenceAssets.value.length);
const generateModeLabel = computed(() => generateMode.value === 'pro' ? '高级模式' : '普通模式');
const outputAssetIds = computed(() => parseOutputAssetIds(result.value?.outputAssets));
const primaryOutputAssetId = computed(() => outputAssetIds.value[0] || 0);
const resultManifest = computed(() => parseResultManifest(result.value?.resultUrl));
const suiteItems = computed(() => resultManifest.value?.items || []);
const isSuiteResult = computed(() => suiteItems.value.length > 0);
const failedSuiteItem = computed(() => resultManifest.value?.failedItem || null);
const canRetrySuiteItem = computed(() => Boolean(result.value?.id && failedSuiteItem.value?.index));
const primaryImageUrl = computed(() => suiteItems.value[0]?.url || result.value?.resultUrl || '');
const suiteProgressItems = computed(() => buildSuiteProgressItems(runningTask.value || result.value));
const isSuiteRunning = computed(() => status.value === 'running' && suiteProgressItems.value.length > 0);
const suiteProgressDoneCount = computed(() => suiteProgressItems.value.filter(item => item.state === 'done').length);
const suiteProgressTotal = computed(() => suiteProgressItems.value.length);
const suiteRatioClass = computed(() => `ratio-${String(resultManifest.value?.ratio || '1:1').replace(':', '-')}`);
const suiteInputParams = computed(() => parseSuiteInputParams(result.value?.inputParams || runningTask.value?.inputParams));
const suiteExpectedCount = computed(() => {
	if (suiteInputParams.value.outputCount > 0) return suiteInputParams.value.outputCount;
	return suiteProgressTotal.value || suiteItems.value.length;
});
const suiteOutputAssetCount = computed(() => outputAssetIds.value.length);
const suiteSuccessCount = computed(() => suiteItems.value.filter(item => item.url).length);
const suiteReviewItems = computed<SuiteReviewItem[]>(() => {
	if (!isSuiteResult.value) return [];
	const expected = suiteExpectedCount.value;
	const generated = suiteSuccessCount.value;
	const assetCount = suiteOutputAssetCount.value;
	const failedIndex = failedSuiteItem.value?.index || 0;
	return [
		{
			key: 'count',
			label: '图片数量',
			value: expected > 0 ? `${generated}/${expected}` : `${generated}张`,
			status: expected > 0 && generated < expected ? 'fail' : 'ok',
		},
		{
			key: 'assets',
			label: '作品沉淀',
			value: assetCount ? `${assetCount}个作品` : '未返回作品ID',
			status: assetCount >= generated && generated > 0 ? 'ok' : 'warn',
		},
		{
			key: 'platform',
			label: '平台规则',
			value: suiteInputParams.value.platform || suiteResultTitle.value,
			status: suiteInputParams.value.platform ? 'ok' : 'warn',
		},
		{
			key: 'failed',
			label: '失败单张',
			value: failedIndex ? `第${failedIndex}张` : '无',
			status: failedIndex ? 'fail' : 'ok',
		},
	];
});
const suiteQualityPreview = computed(() => suiteInputParams.value.qualityRules[0] || '');
const suiteAvoidPreview = computed(() => suiteInputParams.value.avoidRules[0] || '');
const failureHint = computed(() => buildFailureHint(statusText.value, result.value?.errorMsg));
const savedAssetButtonLabel = computed(() => {
	if (isSuiteResult.value && outputAssetIds.value.length) return '查看整套';
	if (primaryOutputAssetId.value > 0) return '查看作品';
	return '我的空间';
});
const suiteResultTitle = computed(() => {
	const kind = resultManifest.value?.kind || suiteRunningKind.value;
	if (kind === 'commerce_suite') return '电商套图';
	if (kind === 'aplus_suite') return 'A+套图';
	return '图片套图';
});
const suiteRunningKind = computed(() => {
	const task = runningTask.value || result.value;
	if (task?.toolCode === 'commerce_set') return 'commerce_suite';
	if (task?.toolCode === 'detail_a_plus') return 'aplus_suite';
	return '';
});

onLoad((query) => {
	const t = (query?.type as TaskType) || 'text_gen';
	toolCode.value = (query?.toolCode as string) || '';
	initialTaskId.value = Number(query?.taskId || 0);
	prompt.value = decodeURIComponent((query?.prompt as string) || '');
	referenceAssets.value = parseReferenceAssets(query || {});
	generateMode.value = query?.mode === 'normal' ? 'normal' : 'pro';
	if (typeMeta[t]) type.value = t;
	uni.setNavigationBarTitle({ title: typeMeta[type.value].title });
	if (toolCode.value) {
		loadTool(toolCode.value);
	}
	if (initialTaskId.value > 0) {
		loadExistingTask(initialTaskId.value);
	}
});

async function submit() {
	if (!prompt.value.trim()) {
		uni.showToast({ title: '请输入创作需求', icon: 'none' });
		return;
	}
	const extra = buildSubmitExtra();
	if (!extra) return;
	status.value = 'running';
	statusText.value = hasReferenceAsset.value && referenceAssets.value.some(item => !item.assetId) ? '参考图上传中...' : '任务提交中...';
	result.value = null;
	runningTask.value = null;
	try {
		const assetIds = await ensureReferenceAssetIds();
		statusText.value = '任务提交中...';
		const { taskId, task: createdTask } = await apiSubmitTask(type.value, prompt.value.trim(), extra, toolCode.value || undefined, assetIds);
		runningTask.value = createdTask || null;
		statusText.value = 'AI 正在创作，请稍候...';
		const task = await pollTask(taskId, (t) => {
			runningTask.value = t;
			statusText.value = t.status === 'processing' ? 'AI 正在创作，请稍候...' : '排队中...';
		});
		if (task.status === 'succeeded') {
			status.value = 'done';
			result.value = task;
			runningTask.value = null;
		} else {
			status.value = 'fail';
			result.value = task;
			runningTask.value = null;
			statusText.value = task.errorMsg || '生成失败';
		}
	} catch (e: any) {
		status.value = 'fail';
		runningTask.value = null;
		statusText.value = e?.message || '生成失败';
	}
}

function copyResult() {
	const data = isSuiteResult.value
		? suiteItems.value.map(item => item.url).join('\n')
		: result.value?.resultUrl;
	if (data) {
		uni.setClipboardData({
			data,
			success: () => uni.showToast({ title: '已复制', icon: 'none' }),
		});
	}
}

function previewResult() {
	previewSuiteItem(0);
}

function previewSuiteItem(index = 0) {
	if (isSuiteResult.value) {
		const urls = suiteItems.value.map(item => item.url).filter(Boolean);
		if (urls.length) {
			uni.previewImage({ urls, current: urls[index] || urls[0] });
		}
		return;
	}
	const url = primaryImageUrl.value;
	if (!url) return;
	if (type.value === 'image_gen' || type.value === 'quality_repair') {
		uni.previewImage({ urls: [url], current: url });
		return;
	}
	copyResult();
}

function retrySubmit() {
	if (status.value === 'running') return;
	submit();
}

async function retryFailedSuiteItem() {
	const taskID = result.value?.id || initialTaskId.value;
	const target = failedSuiteItem.value;
	if (!taskID || !target?.index || status.value === 'running') return;
	status.value = 'running';
	statusText.value = `正在重试${target.label || `第${target.index}张`}...`;
	try {
		const { taskId } = await apiRetrySuiteItem(taskID, target.index, target.label || '用户重试套图单张');
		await pollTask(taskId, (t) => {
			runningTask.value = t;
			statusText.value = t.status === 'processing' ? '正在重试单张...' : '重试任务排队中...';
		}, 1500, 90000);
		const parent = await pollTask(taskID, (t) => {
			runningTask.value = t;
			statusText.value = t.status === 'processing' ? '正在回写套图...' : '正在刷新套图...';
		}, 1200, 30000);
		result.value = parent;
		runningTask.value = null;
		if (parent.status === 'succeeded') {
			status.value = 'done';
			statusText.value = '';
			uni.showToast({ title: '单张重试完成', icon: 'success' });
		} else {
			status.value = 'fail';
			statusText.value = parent.errorMsg || '单张重试完成，整套仍未完成';
		}
	} catch (e: any) {
		status.value = 'fail';
		runningTask.value = null;
		statusText.value = e?.message || '单张重试失败';
	}
}

function continueRefine() {
	const base = prompt.value.trim();
	prompt.value = base
		? `${base}\n\n请基于上一次结果继续优化：强化主体质感、调整细节、保持商业设计风格统一。`
		: '请基于上一次结果继续优化：强化主体质感、调整细节、保持商业设计风格统一。';
	status.value = '';
	statusText.value = '';
	result.value = null;
	runningTask.value = null;
}

function saveImageResult() {
	if (isSuiteResult.value) {
		saveSuiteResult();
		return;
	}
	const url = primaryImageUrl.value;
	if (!url || !isImageResult()) return;
	saveImageURL(url, {
		success: '已保存到相册',
		downloadFail: '下载失败，已复制地址',
		saveFail: '保存失败，已复制地址',
	});
}

async function saveSuiteResult() {
	const urls = suiteItems.value.map(item => item.url).filter(Boolean);
	if (!urls.length) return;
	uni.showLoading({ title: '保存整套中...' });
	const failed: string[] = [];
	for (const url of urls) {
		try {
			await saveImageURL(url, { silent: true });
		} catch {
			failed.push(url);
		}
	}
	uni.hideLoading();
	if (failed.length) {
		uni.setClipboardData({
			data: failed.join('\n'),
			success: () => uni.showToast({ title: `已保存${urls.length - failed.length}张，失败地址已复制`, icon: 'none' }),
		});
		return;
	}
	uni.showToast({ title: `已保存${urls.length}张`, icon: 'success' });
}

function saveSuiteItem(item: ResultManifestItem) {
	if (!item.url) return;
	saveImageURL(item.url, {
		success: '已保存单张',
		downloadFail: '下载失败，已复制地址',
		saveFail: '保存失败，已复制地址',
	});
}

function saveImageURL(url: string, options: { silent?: boolean; success?: string; downloadFail?: string; saveFail?: string } = {}) {
	return new Promise<void>((resolve, reject) => {
		const failWithCopy = (message: string, err?: any) => {
			if (options.silent) {
				reject(err || new Error(message));
				return;
			}
			uni.setClipboardData({
				data: url,
				success: () => uni.showToast({ title: message, icon: 'none' }),
			});
			reject(err || new Error(message));
		};
		uni.downloadFile({
			url,
			success: (download) => {
				if (download.statusCode < 200 || download.statusCode >= 300 || !download.tempFilePath) {
					failWithCopy(options.downloadFail || '下载失败，已复制地址');
					return;
				}
				uni.saveImageToPhotosAlbum({
					filePath: download.tempFilePath,
					success: () => {
						if (!options.silent && options.success) {
							uni.showToast({ title: options.success, icon: 'success' });
						}
						resolve();
					},
					fail: (err) => failWithCopy(options.saveFail || '保存失败，已复制地址', err),
				});
			},
			fail: (err) => failWithCopy(options.downloadFail || '下载失败，已复制地址', err),
		});
	});
}

function copySuiteItem(item: ResultManifestItem) {
	if (!item.url) return;
	uni.setClipboardData({
		data: item.url,
		success: () => uni.showToast({ title: '已复制单张地址', icon: 'none' }),
	});
}

function recreateFromResult() {
	const url = primaryImageUrl.value;
	if (!url || !isImageResult()) return;
	recreateFromImage(url, `result-${result.value?.id || Date.now()}.jpg`);
}

function recreateSuiteItem(item: ResultManifestItem, index: number) {
	if (!item.url) return;
	const safeLabel = item.label || `suite-${index + 1}`;
	recreateFromImage(item.url, `${safeLabel}-${item.index || index + 1}.jpg`, item.label);
}

function recreateFromImage(url: string, name: string, label = '') {
	const nextPrompt = `参考刚生成的图片继续创作，保留主体构图和商业设计质感，输出一版更精修、更适合投放的新图。原始需求：${prompt.value.trim() || typeMeta[type.value].placeholder}`;
	const promptText = label ? `${nextPrompt}\n重点优化：${label}` : nextPrompt;
	uni.navigateTo({
		url: `/pages/generate/generate?type=image_gen&toolCode=image_edit&mode=${generateMode.value}&assetPath=${encodeURIComponent(url)}&assetName=${encodeURIComponent(name)}&assetMime=image/jpeg&assetSize=0&prompt=${encodeURIComponent(promptText)}`,
	});
}

function openSuiteSavedAsset(index: number) {
	const id = outputAssetIds.value[index] || 0;
	if (id > 0) {
		uni.navigateTo({ url: `/pages/asset/detail?id=${id}` });
		return;
	}
	uni.navigateTo({ url: '/pages/space/space' });
}

function openSavedAsset() {
	if (primaryOutputAssetId.value > 0) {
		uni.navigateTo({ url: `/pages/asset/detail?id=${primaryOutputAssetId.value}` });
		return;
	}
	uni.navigateTo({ url: '/pages/space/space' });
}

function openSuiteAssetCollection() {
	if (primaryOutputAssetId.value > 0) {
		uni.navigateTo({ url: `/pages/asset/detail?id=${primaryOutputAssetId.value}` });
		return;
	}
	uni.navigateTo({ url: '/pages/space/space' });
}

function parseReferenceAssets(query: Record<string, any>) {
	const multiPaths = splitQueryList(query.assetPaths as string);
	const paths = multiPaths.length ? multiPaths : splitQueryList(query.assetPath as string);
	const names = splitQueryList((query.assetNames || query.assetName) as string);
	const mimes = splitQueryList((query.assetMimes || query.assetMime) as string);
	const sizes = splitQueryList((query.assetSizes || query.assetSize) as string);
	const ids = splitQueryList((query.assetIds || query.assetId) as string);
	return paths.map((path, index) => ({
		path,
		name: names[index] || `reference-${index + 1}.jpg`,
		mimeType: mimes[index] || 'image/jpeg',
		sizeBytes: Number(sizes[index] || 0),
		assetId: Number(ids[index] || 0),
	})).filter(item => !!item.path);
}

function splitQueryList(value?: string) {
	if (!value) return [];
	return String(value).split('|').map(item => decodeURIComponent(item)).filter(Boolean);
}

function parseOutputAssetIds(value?: string) {
	if (!value) return [];
	try {
		const parsed = JSON.parse(value);
		if (Array.isArray(parsed)) {
			return parsed.map(item => Number(item)).filter(item => item > 0);
		}
	} catch (e) {}
	return String(value)
		.split(',')
		.map(item => Number(item.trim()))
		.filter(item => item > 0);
}

function parseResultManifest(value?: string): ResultManifest | null {
	if (!value) return null;
	const text = String(value).trim();
	if (!text.startsWith('{')) return null;
	try {
		const parsed = JSON.parse(text) as Partial<ResultManifest>;
		const rawItems = Array.isArray(parsed.items) ? parsed.items : [];
		const items = rawItems
			.map((item, index) => {
				const record = item as Record<string, any>;
				return {
					index: Number(record.index || index + 1),
					label: String(record.label || `套图${index + 1}`),
					url: String(record.url || ''),
				};
			});
		if (!items.length) return null;
		return {
			kind: String(parsed.kind || 'image_set'),
			toolCode: parsed.toolCode,
			ratio: String(parsed.ratio || '1:1'),
			generated: Number(parsed.generated || items.length),
			status: parsed.status,
			failedItem: parsed.failedItem,
			items,
		};
	} catch (e) {
		return null;
	}
}

function parseSuiteInputParams(inputParams?: string): SuiteInputParams {
	const empty: SuiteInputParams = {
		platform: '',
		market: '',
		language: '',
		ratio: '',
		outputCount: 0,
		structureMode: '',
		qualityRules: [],
		avoidRules: [],
		copyRules: [],
	};
	if (!inputParams) return empty;
	try {
		const params = JSON.parse(inputParams) as Record<string, any>;
		return {
			platform: stringFromRecord(params, 'platform'),
			market: stringFromRecord(params, 'market'),
			language: stringFromRecord(params, 'language'),
			ratio: stringFromRecord(params, 'ratio'),
			outputCount: Number(params.outputCount || 0),
			structureMode: stringFromRecord(params, 'structureMode'),
			qualityRules: stringArrayFromRecord(params, 'qualityRules'),
			avoidRules: stringArrayFromRecord(params, 'avoidRules'),
			copyRules: stringArrayFromRecord(params, 'copyRules'),
		};
	} catch (e) {
		return empty;
	}
}

function stringFromRecord(record: Record<string, any>, key: string) {
	const value = record[key];
	return typeof value === 'string' ? value.trim() : '';
}

function stringArrayFromRecord(record: Record<string, any>, key: string) {
	const value = record[key];
	if (Array.isArray(value)) {
		return value.map(item => String(item || '').trim()).filter(Boolean);
	}
	if (typeof value === 'string') {
		return value.split(/[;\n]/).map(item => item.trim()).filter(Boolean);
	}
	return [];
}

function buildFailureHint(...messages: Array<string | undefined>): FailureHint | null {
	const text = messages.filter(Boolean).join(' ').toLowerCase();
	if (!text || text === '生成失败') return null;
	const match = (patterns: RegExp[]) => patterns.some(pattern => pattern.test(text));
	if (match([/api[_ -]?key/, /secret/, /secret ref/, /unauthorized/, /forbidden/, /\b401\b/, /\b403\b/, /authentication/, /invalid key/])) {
		return {
			title: 'AI 渠道密钥异常',
			detail: '后台渠道密钥、Secret Ref 或环境变量可能未配置/已失效。',
			action: '到后台 AI渠道页检查密钥后，先跑测试和探活。',
		};
	}
	if (match([/public url/, /localhost/, /127\.0\.0\.1/, /private url/, /storage/, /download url/, /url reference/, /公网/, /内网/])) {
		return {
			title: '素材访问地址异常',
			detail: '真实图片上游可能无法访问本地或内网图片地址。',
			action: '开发阶段填公网 HTTPS tunnel，生产切 OSS/CDN Public URL。',
		};
	}
	if (match([/timeout/, /deadline/, /context canceled/, /timed out/, /超时/])) {
		return {
			title: '上游调用超时',
			detail: '模型响应时间超过渠道超时或 worker 等待窗口。',
			action: '适当调大渠道 timeoutMs，并查看 Provider 调用日志耗时。',
		};
	}
	if (match([/rate limit/, /\b429\b/, /too many requests/, /qps/, /限流/])) {
		return {
			title: '渠道限流',
			detail: '当前渠道请求频率过高或厂商额度不足。',
			action: '稍后重试，或在后台调整 QPS/切换备用渠道。',
		};
	}
	if (match([/no provider/, /no candidate/, /mock provider/, /mock channel/, /未启用/, /没有启用/])) {
		return {
			title: '真实渠道未就绪',
			detail: '当前任务没有可用的真实 AI provider。',
			action: '启用真实 text_gen/image_gen 渠道，停用 mock 后再联调。',
		};
	}
	if (match([/reference image/, /image download/, /download failed/, /asset/, /multipart/, /参考图/, /素材/])) {
		return {
			title: '参考图处理失败',
			detail: '用户上传图下载、转发或厂商编辑接口可能失败。',
			action: '检查上传资产 URL、存储配置和图片渠道参考图测试。',
		};
	}
	return {
		title: '查看后台调用日志',
		detail: '该错误未命中常见分类，需要看具体厂商返回。',
		action: '到 AI任务详情和 Provider调用日志核对错误码、请求模式和渠道。',
	};
}

function buildSuiteProgressItems(task?: AITask | null): SuiteProgressItem[] {
	if (!task || task.toolCode !== 'commerce_set') return [];
	const manifest = parseResultManifest(task.resultUrl);
	const planned = buildSuitePlanFromInput(task.inputParams);
	const total = Math.max(planned.length, manifest?.items?.length || 0);
	if (total <= 0) return [];
	const doneByIndex = new Map<number, ResultManifestItem>();
	(manifest?.items || []).forEach((item) => {
		if (item.url) doneByIndex.set(item.index, item);
	});
	const failedIndex = manifest?.failedItem?.index || 0;
	const doneCount = doneByIndex.size;
	const activeIndex = Math.min(total, Math.max(doneCount + 1, Math.ceil((Math.max(task.progress || 0, 20) / 100) * total)));
	return Array.from({ length: total }, (_, index) => {
		const itemIndex = index + 1;
		const done = doneByIndex.get(itemIndex);
		const plan = planned[index];
		let state: SuiteProgressItem['state'] = itemIndex === activeIndex ? 'active' : 'waiting';
		if (done) state = 'done';
		if (failedIndex === itemIndex) state = 'failed';
		return {
			index: itemIndex,
			label: done?.label || plan?.label || `套图${itemIndex}`,
			state,
			url: done?.url || '',
		};
	});
}

function buildSuitePlanFromInput(inputParams?: string): SuitePlanItem[] {
	if (!inputParams) return [];
	try {
		const params = JSON.parse(inputParams) as Record<string, any>;
		const structure = Array.isArray(params.structure) ? params.structure : [];
		const plans: SuitePlanItem[] = [];
		structure.forEach((raw, structureIndex) => {
			const item = raw as Record<string, any>;
			const count = Math.max(0, Number(item.count || 0));
			for (let offset = 0; offset < count; offset += 1) {
				plans.push({
					index: plans.length + 1,
					key: String(item.key || `item-${structureIndex + 1}`),
					label: String(item.label || `套图${plans.length + 1}`),
					count,
				});
			}
		});
		if (plans.length) return plans;
		const outputCount = Number(params.outputCount || 0);
		return Array.from({ length: Math.max(0, outputCount) }, (_, index) => ({
			index: index + 1,
			key: `item-${index + 1}`,
			label: `套图${index + 1}`,
			count: 1,
		}));
	} catch (e) {
		return [];
	}
}

function previewReferenceAsset(index = 0) {
	const urls = referenceAssets.value.map(item => item.path).filter(Boolean);
	if (!urls.length) return;
	uni.previewImage({ urls, current: urls[index] || urls[0] });
}

async function ensureReferenceAssetIds() {
	if (!hasReferenceAsset.value) return undefined;
	const ids: number[] = [];
	for (let index = 0; index < referenceAssets.value.length; index += 1) {
		const file = referenceAssets.value[index];
		if (file.assetId > 0) {
			ids.push(file.assetId);
			continue;
		}
		const upload = await uploadAssetFile({
			path: file.path,
			name: file.name || `reference-${index + 1}.jpg`,
			assetType: 'image',
			mimeType: file.mimeType || 'image/jpeg',
			sizeBytes: file.sizeBytes || undefined,
		});
		const asset = await apiCompleteUpload({
			assetType: 'image',
			url: upload.url,
			title: file.name || `参考图${index + 1}`,
			mimeType: upload.mimeType || file.mimeType || 'image/jpeg',
			sizeBytes: upload.sizeBytes || file.sizeBytes || undefined,
		});
		file.assetId = asset.id;
		ids.push(asset.id);
	}
	return ids.length ? ids : undefined;
}

const isTextType = () => type.value === 'text_gen';
const isImageResult = () => isSuiteResult.value || type.value === 'image_gen' || type.value === 'quality_repair';

async function loadTool(code: string) {
	try {
		const tool = await apiGetToolDetail(code);
		toolMeta.value = tool;
		if (tool.type && typeMeta[tool.type]) {
			type.value = tool.type;
		}
		hydrateDynamicParamFields(tool.paramsSchema);
		uni.setNavigationBarTitle({ title: tool.label || typeMeta[type.value].title });
	} catch (e) {
		toolMeta.value = null;
		hydrateDynamicParamFields('');
	}
}

function hydrateDynamicParamFields(schemaText?: string) {
	const fields = parseDynamicParamSchema(schemaText || '');
	dynamicParamFields.value = fields;
	const nextValues: Record<string, string | number | boolean> = {};
	fields.forEach((field) => {
		const current = dynamicParamValues.value[field.key];
		if (typeof current !== 'undefined') {
			nextValues[field.key] = current;
			return;
		}
		if (field.type === 'boolean') {
			nextValues[field.key] = false;
		} else if (field.options.length) {
			nextValues[field.key] = '';
		} else {
			nextValues[field.key] = '';
		}
	});
	dynamicParamValues.value = nextValues;
}

function parseDynamicParamSchema(schemaText: string): DynamicParamField[] {
	const text = schemaText.trim();
	if (!text) return [];
	try {
		const schema = JSON.parse(text);
		const requiredSet = new Set<string>(Array.isArray(schema?.required) ? schema.required : []);
		const properties = schema?.properties && typeof schema.properties === 'object' ? schema.properties : schema;
		return Object.entries(properties || {})
			.map(([key, raw]) => normalizeDynamicParamField(key, raw, requiredSet))
			.filter((field): field is DynamicParamField => !!field);
	} catch (e) {
		return [];
	}
}

function normalizeDynamicParamField(key: string, raw: unknown, requiredSet: Set<string>): DynamicParamField | null {
	if (key === 'prompt' || key === 'assetId' || key === 'assetIds') return null;
	if (!raw || typeof raw !== 'object' || Array.isArray(raw)) return null;
	const conf = raw as Record<string, any>;
	const rawType = String(conf.type || 'string').toLowerCase();
	if (rawType === 'array' || rawType === 'object' || rawType === 'any') return null;
	const fieldType = rawType === 'bool' ? 'boolean' : rawType;
	if (!['string', 'number', 'integer', 'boolean'].includes(fieldType)) return null;
	const title = String(conf.title || conf.label || key);
	const options = Array.isArray(conf.enum) ? conf.enum.map((item: any) => String(item)) : [];
	return {
		key,
		label: title,
		type: fieldType as DynamicParamField['type'],
		required: requiredSet.has(key) || conf.required === true,
		placeholder: String(conf.placeholder || dynamicParamPlaceholder(title, fieldType, options)),
		options,
		min: numberOrUndefined(conf.minimum ?? conf.min),
		max: numberOrUndefined(conf.maximum ?? conf.max),
		maxLength: numberOrUndefined(conf.maxLength),
	};
}

function dynamicParamPlaceholder(label: string, type: string, options: string[]) {
	if (options.length) return `请选择${label}`;
	if (type === 'number' || type === 'integer') return `请输入${label}`;
	if (type === 'boolean') return label;
	return `请输入${label}`;
}

function numberOrUndefined(value: any) {
	const n = Number(value);
	return Number.isFinite(n) ? n : undefined;
}

function selectDynamicParamOption(field: DynamicParamField, option: string) {
	dynamicParamValues.value[field.key] = option;
}

function updateDynamicParamSwitch(field: DynamicParamField, event: any) {
	dynamicParamValues.value[field.key] = Boolean(event?.detail?.value);
}

function validateDynamicParams() {
	for (const field of dynamicParamFields.value) {
		const value = dynamicParamValues.value[field.key];
		if (field.required) {
			const empty = field.type === 'boolean' ? value !== true : String(value ?? '').trim() === '';
			if (empty) {
				uni.showToast({ title: `请填写${field.label}`, icon: 'none' });
				return false;
			}
		}
		if ((field.type === 'number' || field.type === 'integer') && String(value ?? '').trim() !== '') {
			const n = Number(value);
			if (!Number.isFinite(n)) {
				uni.showToast({ title: `${field.label}必须是数字`, icon: 'none' });
				return false;
			}
			if (field.type === 'integer' && !Number.isInteger(n)) {
				uni.showToast({ title: `${field.label}必须是整数`, icon: 'none' });
				return false;
			}
			if (typeof field.min === 'number' && n < field.min) {
				uni.showToast({ title: `${field.label}不能小于${field.min}`, icon: 'none' });
				return false;
			}
			if (typeof field.max === 'number' && n > field.max) {
				uni.showToast({ title: `${field.label}不能大于${field.max}`, icon: 'none' });
				return false;
			}
		}
	}
	return true;
}

function buildSubmitExtra() {
	if (!validateDynamicParams()) {
		return null;
	}
	const extra: Record<string, any> = { mode: generateMode.value };
	dynamicParamFields.value.forEach((field) => {
		const value = dynamicParamValues.value[field.key];
		if (field.type !== 'boolean' && String(value ?? '').trim() === '') return;
		if (field.type === 'number' || field.type === 'integer') {
			extra[field.key] = Number(value);
		} else {
			extra[field.key] = value;
		}
	});
	return extra;
}

async function loadExistingTask(taskId: number) {
	status.value = 'running';
	statusText.value = 'AI 正在创作，请稍候...';
	try {
		const task = await pollTask(taskId, (t) => {
			runningTask.value = t;
			statusText.value = t.status === 'processing' ? 'AI 正在创作，请稍候...' : '排队中...';
		});
		type.value = task.taskType;
		if (task.status === 'succeeded') {
			status.value = 'done';
			result.value = task;
			runningTask.value = null;
		} else {
			status.value = 'fail';
			result.value = task;
			runningTask.value = null;
			statusText.value = task.errorMsg || '生成失败';
		}
	} catch (e: any) {
		status.value = 'fail';
		runningTask.value = null;
		statusText.value = e?.message || '生成失败';
	}
}
</script>

<template>
	<view class="gen">
		<xcx-nav show-back :title="pageTitle" />
		<view class="card">
			<view class="label-row">
				<text class="label">描述你的需求</text>
				<text class="mode-pill">{{ generateModeLabel }}</text>
			</view>
			<view v-if="hasReferenceAsset" class="reference-card" @click="previewReferenceAsset(0)">
				<view class="reference-stack">
					<image v-for="(asset, index) in referenceAssets.slice(0, 3)" :key="asset.path" class="reference-image" :class="`ref-${index}`" :src="asset.path" mode="aspectFill" @click.stop="previewReferenceAsset(index)" />
					<view v-if="referenceAssetCount > 3" class="reference-more"><text>+{{ referenceAssetCount - 3 }}</text></view>
				</view>
				<view class="reference-copy">
					<text class="reference-title">已添加{{ referenceAssetCount }}张参考图</text>
					<text class="reference-sub">点击预览，提交时会作为生成素材</text>
				</view>
			</view>
			<textarea class="input" v-model="prompt" :placeholder="typeMeta[type].placeholder" placeholder-class="ph" :maxlength="500" />
			<view v-if="dynamicParamFields.length" class="param-panel">
				<view class="param-head">
					<text class="param-title">生成参数</text>
					<text class="param-sub">按工具配置填写</text>
				</view>
				<view v-for="field in dynamicParamFields" :key="field.key" class="param-item">
					<view class="param-label-row">
						<text class="param-label">{{ field.label }}</text>
						<text v-if="field.required" class="param-required">必填</text>
					</view>
					<view v-if="field.options.length" class="param-options">
						<view
							v-for="option in field.options"
							:key="option"
							class="param-chip"
							:class="{ active: dynamicParamValues[field.key] === option }"
							@click="selectDynamicParamOption(field, option)"
						>
							<text>{{ option }}</text>
						</view>
					</view>
					<view v-else-if="field.type === 'boolean'" class="param-switch">
						<text class="param-switch-text">{{ dynamicParamValues[field.key] ? '已开启' : '未开启' }}</text>
						<switch :checked="Boolean(dynamicParamValues[field.key])" color="#6258ff" @change="updateDynamicParamSwitch(field, $event)" />
					</view>
					<input
						v-else
						v-model="dynamicParamValues[field.key]"
						class="param-input"
						:type="field.type === 'number' || field.type === 'integer' ? 'number' : 'text'"
						:placeholder="field.placeholder"
						placeholder-class="ph"
						:maxlength="field.maxLength || 140"
					/>
				</view>
			</view>
			<view class="cost">
				<text class="cost-t">消耗算力 {{ toolMeta?.costPoints ?? typeMeta[type].cost }}</text>
			</view>
		</view>

		<button class="btn" :loading="status === 'running'" :disabled="status === 'running'" @click="submit">
			<view class="btn-spark"><view></view></view><text class="btn-t">开始生成</text>
		</button>

		<view v-if="status === 'running'" class="running">
			<text class="running-t">{{ statusText }}</text>
			<view v-if="isSuiteRunning" class="suite-progress">
				<view class="suite-summary">
					<text class="suite-title">{{ suiteResultTitle }}</text>
					<text class="suite-meta">{{ suiteProgressDoneCount }}/{{ suiteProgressTotal }} 张</text>
				</view>
				<view class="suite-grid progress-grid">
					<view v-for="item in suiteProgressItems" :key="item.index" class="suite-card progress-card" :class="`state-${item.state}`">
						<view class="suite-image-wrap progress-wrap" :class="suiteRatioClass">
							<image v-if="item.url" class="suite-image" :src="item.url" mode="aspectFill" />
							<view v-else class="suite-progress-placeholder">
								<view class="progress-spinner"></view>
								<text>{{ item.state === 'active' ? '生成中' : item.state === 'failed' ? '失败' : '等待中' }}</text>
							</view>
						</view>
						<view class="suite-card-foot">
							<text class="suite-index">{{ item.index }}</text>
							<text class="suite-label">{{ item.label }}</text>
						</view>
					</view>
				</view>
			</view>
		</view>

		<view v-if="status === 'fail'" class="fail">
			<text class="fail-t">{{ statusText }}</text>
			<view v-if="failureHint" class="failure-hint">
				<view class="failure-hint-head">
					<text class="failure-hint-label">联调提示</text>
					<text class="failure-hint-title">{{ failureHint.title }}</text>
				</view>
				<text class="failure-hint-detail">{{ failureHint.detail }}</text>
				<text class="failure-hint-action">{{ failureHint.action }}</text>
			</view>
			<view v-if="isSuiteResult" class="suite-result fail-suite">
				<view class="suite-summary">
					<text class="suite-title">{{ suiteResultTitle }}</text>
					<text class="suite-meta">第{{ failedSuiteItem?.index || '-' }}张失败 · 可单张重试</text>
				</view>
				<view class="suite-review compact">
					<view v-for="item in suiteReviewItems" :key="item.key" class="review-item" :class="`status-${item.status}`">
						<text class="review-label">{{ item.label }}</text>
						<text class="review-value">{{ item.value }}</text>
					</view>
				</view>
				<view class="suite-grid">
					<view v-for="(item, index) in suiteItems" :key="`${item.index}-${item.url || 'empty'}`" class="suite-card" @click="item.url && previewSuiteItem(index)">
						<view class="suite-image-wrap" :class="suiteRatioClass">
							<image v-if="item.url" class="suite-image" :src="item.url" mode="aspectFill" />
							<view v-else class="suite-missing">
								<text>生成失败</text>
							</view>
						</view>
						<view class="suite-card-foot">
							<text class="suite-index">{{ index + 1 }}</text>
							<text class="suite-label">{{ item.label }}</text>
							<text v-if="failedSuiteItem?.index === item.index" class="suite-remake" @click.stop="retryFailedSuiteItem">重试本张</text>
						</view>
						<view v-if="item.url" class="suite-item-actions">
							<text class="suite-action" @click.stop="saveSuiteItem(item)">保存</text>
							<text class="suite-action" @click.stop="copySuiteItem(item)">复制</text>
							<text class="suite-action" @click.stop="recreateSuiteItem(item, index)">重做</text>
						</view>
					</view>
				</view>
			</view>
			<view class="fail-actions">
				<button class="mini-btn secondary" @click="continueRefine">修改需求</button>
				<button v-if="canRetrySuiteItem" class="mini-btn primary" @click="retryFailedSuiteItem">重试失败单张</button>
				<button class="mini-btn primary" @click="retrySubmit">重新提交</button>
			</view>
		</view>

		<view v-if="status === 'done' && result" class="result">
			<view class="result-head">
				<text class="result-label">生成结果</text>
				<view class="result-actions">
					<text v-if="!isTextType()" class="result-copy" @click="previewResult">预览</text>
					<text class="result-copy" @click="copyResult">复制</text>
				</view>
			</view>
			<view class="result-body">
				<text v-if="isTextType()" class="result-text">{{ result.resultUrl }}</text>
				<view v-else-if="isSuiteResult" class="suite-result">
					<view class="suite-summary">
						<text class="suite-title">{{ suiteResultTitle }}</text>
						<text class="suite-meta">{{ suiteItems.length }}张 · {{ resultManifest?.ratio || '1:1' }}</text>
					</view>
					<view class="suite-review">
						<view class="review-head">
							<view class="review-copy">
								<text class="review-title">整套复核</text>
								<text class="review-sub">{{ suiteInputParams.platform || '未记录平台' }} · {{ suiteInputParams.structureMode || '默认结构' }}</text>
							</view>
							<button class="review-open" @click.stop="openSuiteAssetCollection">进入作品集</button>
						</view>
						<view class="review-grid">
							<view v-for="item in suiteReviewItems" :key="item.key" class="review-item" :class="`status-${item.status}`">
								<text class="review-label">{{ item.label }}</text>
								<text class="review-value">{{ item.value }}</text>
							</view>
						</view>
						<view v-if="suiteQualityPreview" class="review-rule">
							<text class="review-rule-label">质量</text>
							<text class="review-rule-text">{{ suiteQualityPreview }}</text>
						</view>
						<view v-if="suiteAvoidPreview" class="review-rule">
							<text class="review-rule-label">禁用</text>
							<text class="review-rule-text">{{ suiteAvoidPreview }}</text>
						</view>
					</view>
					<view class="suite-grid">
						<view v-for="(item, index) in suiteItems" :key="`${item.index}-${item.url || 'empty'}`" class="suite-card" @click="item.url && previewSuiteItem(index)">
							<view class="suite-image-wrap" :class="suiteRatioClass">
								<image v-if="item.url" class="suite-image" :src="item.url" mode="aspectFill" />
								<view v-else class="suite-missing">
									<text>生成失败</text>
								</view>
							</view>
							<view class="suite-card-foot">
								<text class="suite-index">{{ index + 1 }}</text>
								<text class="suite-label">{{ item.label }}</text>
								<text v-if="failedSuiteItem?.index === item.index" class="suite-remake" @click.stop="retryFailedSuiteItem">重试本张</text>
							</view>
							<view v-if="item.url" class="suite-item-actions">
								<text class="suite-action" @click.stop="saveSuiteItem(item)">保存</text>
								<text class="suite-action" @click.stop="copySuiteItem(item)">复制</text>
								<text class="suite-action" @click.stop="recreateSuiteItem(item, index)">重做</text>
								<text class="suite-action" @click.stop="openSuiteSavedAsset(index)">作品</text>
							</view>
						</view>
					</view>
				</view>
				<image v-else-if="isImageResult()" class="result-image" :src="primaryImageUrl" mode="aspectFit" @click="previewResult" />
				<video
					v-else-if="type === 'video_gen'"
					class="result-video"
					:src="result.resultUrl"
					controls
					:show-center-play-btn="false"
					:enable-progress-gesture="false"
					:show-fullscreen-btn="true"
				/>
				<view v-else class="result-media">
					<text class="result-media-t">结果文件：</text>
					<text class="result-media-url">{{ result.resultUrl }}</text>
				</view>
			</view>
			<view class="next-actions">
				<button v-if="isTextType()" class="mini-btn primary" @click="copyResult">复制文案</button>
				<button v-if="isImageResult()" class="mini-btn primary" @click="saveImageResult">{{ isSuiteResult ? '保存整套' : '保存图片' }}</button>
				<button v-if="isImageResult() && !isSuiteResult" class="mini-btn secondary" @click="recreateFromResult">参考再创作</button>
				<button v-if="!isTextType() && !isImageResult()" class="mini-btn primary" @click="copyResult">复制地址</button>
				<button class="mini-btn secondary" @click="continueRefine">继续优化</button>
				<button class="mini-btn secondary" @click="retrySubmit">重新生成</button>
				<button class="mini-btn secondary" @click="openSavedAsset">{{ savedAssetButtonLabel }}</button>
			</view>
		</view>
	</view>
</template>

<style lang="scss" scoped>
.gen {
	min-height: 100vh;
	background: $bg-page;
	padding: 0 40rpx 40rpx;
	box-sizing: border-box;
}
.card {
	margin-top: 20rpx;
	background: $bg-card;
	border-radius: $radius-md;
	padding: 32rpx;
}
.label-row {
	display: flex;
	align-items: center;
	justify-content: space-between;
}
.label {
	font-size: 28rpx;
	font-weight: 600;
	color: $text-primary;
}
.mode-pill {
	height: 42rpx;
	line-height: 42rpx;
	border-radius: 22rpx;
	padding: 0 18rpx;
	background: #eff1ff;
	color: #6258ff;
	font-size: 22rpx;
	font-weight: 800;
}
.reference-card {
	margin-top: 24rpx;
	min-height: 152rpx;
	border-radius: 24rpx;
	background: #f7f8fb;
	border: 2rpx solid #eceef4;
	display: flex;
	align-items: center;
	padding: 18rpx;
	box-sizing: border-box;
}
.reference-stack {
	position: relative;
	width: 156rpx;
	height: 122rpx;
	flex-shrink: 0;
}
.reference-image {
	position: absolute;
	width: 116rpx;
	height: 116rpx;
	border-radius: 18rpx;
	background: #e9edf4;
	box-shadow: 0 8rpx 18rpx rgba(32, 36, 43, 0.08);
}
.reference-image.ref-0 {
	left: 0;
	top: 0;
	z-index: 3;
}
.reference-image.ref-1 {
	left: 24rpx;
	top: 4rpx;
	z-index: 2;
}
.reference-image.ref-2 {
	left: 46rpx;
	top: 8rpx;
	z-index: 1;
}
.reference-more {
	position: absolute;
	right: 0;
	bottom: 0;
	width: 46rpx;
	height: 46rpx;
	border-radius: 50%;
	background: rgba(32, 36, 43, 0.74);
	display: flex;
	align-items: center;
	justify-content: center;
	z-index: 4;
}
.reference-more text {
	font-size: 20rpx;
	font-weight: 800;
	color: #fff;
}
.reference-copy {
	margin-left: 22rpx;
	display: flex;
	flex-direction: column;
}
.reference-title {
	font-size: 28rpx;
	font-weight: 700;
	color: $text-primary;
}
.reference-sub {
	margin-top: 12rpx;
	font-size: 24rpx;
	line-height: 1.45;
	color: $text-tertiary;
}
.input {
	margin-top: 24rpx;
	width: 100%;
	height: 240rpx;
	font-size: 28rpx;
	color: $text-primary;
	line-height: 1.6;
}
.ph {
	color: $text-tertiary;
}
.param-panel {
	margin-top: 22rpx;
	border-radius: 24rpx;
	background: #f7f8fb;
	border: 2rpx solid #eceef4;
	padding: 24rpx;
	box-sizing: border-box;
}
.param-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
	margin-bottom: 16rpx;
}
.param-title {
	font-size: 26rpx;
	font-weight: 800;
	color: $text-primary;
}
.param-sub {
	font-size: 22rpx;
	color: $text-tertiary;
}
.param-item + .param-item {
	margin-top: 20rpx;
}
.param-label-row {
	display: flex;
	align-items: center;
	gap: 10rpx;
	margin-bottom: 12rpx;
}
.param-label {
	font-size: 24rpx;
	font-weight: 700;
	color: $text-secondary;
}
.param-required {
	height: 30rpx;
	line-height: 30rpx;
	border-radius: 15rpx;
	padding: 0 10rpx;
	background: #fff0f0;
	color: #dd524d;
	font-size: 18rpx;
	font-weight: 800;
}
.param-options {
	display: flex;
	flex-wrap: wrap;
	gap: 12rpx;
}
.param-chip {
	min-height: 56rpx;
	border-radius: 28rpx;
	padding: 0 22rpx;
	background: #fff;
	border: 2rpx solid #e6e8ef;
	display: flex;
	align-items: center;
	justify-content: center;
	box-sizing: border-box;
}
.param-chip text {
	font-size: 24rpx;
	font-weight: 700;
	color: $text-secondary;
}
.param-chip.active {
	background: #eff1ff;
	border-color: #6258ff;
}
.param-chip.active text {
	color: #6258ff;
}
.param-switch {
	min-height: 72rpx;
	border-radius: 20rpx;
	background: #fff;
	padding: 0 18rpx;
	display: flex;
	align-items: center;
	justify-content: space-between;
}
.param-switch-text {
	font-size: 24rpx;
	color: $text-secondary;
}
.param-input {
	width: 100%;
	height: 72rpx;
	border-radius: 20rpx;
	background: #fff;
	padding: 0 18rpx;
	font-size: 26rpx;
	color: $text-primary;
	box-sizing: border-box;
}
.cost {
	margin-top: 16rpx;
	display: flex;
	justify-content: flex-end;
}
.cost-t {
	font-size: 24rpx;
	color: $text-tertiary;
}
.btn {
	margin-top: 40rpx;
	height: 104rpx;
	line-height: 104rpx;
	border-radius: $radius-md;
	background: linear-gradient(135deg, $accent-primary, #7a5cf7);
	border: none;
	display: flex;
	align-items: center;
	justify-content: center;
}
.btn::after {
	border: none;
}
.btn-spark {
	position: relative;
	width: 34rpx;
	height: 34rpx;
	margin-right: 12rpx;
	color: #fff;
}

.btn-spark::before,
.btn-spark::after,
.btn-spark view {
	content: '';
	position: absolute;
	left: 50%;
	top: 50%;
	width: 7rpx;
	height: 34rpx;
	border-radius: 6rpx;
	background: currentColor;
	transform: translate(-50%, -50%);
	box-sizing: border-box;
}

.btn-spark::after {
	transform: translate(-50%, -50%) rotate(90deg);
}

.btn-spark view {
	height: 25rpx;
	width: 5rpx;
	opacity: 0.86;
	transform: translate(-50%, -50%) rotate(45deg);
}

.btn-spark view::after {
	content: '';
	position: absolute;
	left: 0;
	top: 0;
	width: 5rpx;
	height: 25rpx;
	border-radius: 5rpx;
	background: currentColor;
	transform: rotate(90deg);
}

.btn-t {
	color: #fff;
	font-size: 32rpx;
	font-weight: 700;
}
.running {
	margin-top: 48rpx;
	display: flex;
	flex-direction: column;
	align-items: center;
}
.running-t {
	font-size: 28rpx;
	color: $accent-primary;
}
.suite-progress {
	margin-top: 28rpx;
	width: 100%;
	border-radius: $radius-md;
	background: $bg-card;
	padding: 28rpx;
	box-sizing: border-box;
}
.progress-grid {
	margin-top: 8rpx;
}
.progress-card {
	border-color: #edf0f5;
}
.progress-card.state-done {
	border-color: #c8f0d8;
	background: #f7fff9;
}
.progress-card.state-active {
	border-color: #cfd6ff;
	background: #fbfbff;
}
.progress-card.state-failed {
	border-color: #fecdd3;
	background: #fff7f8;
}
.progress-wrap {
	background: #f2f4f8;
}
.suite-progress-placeholder {
	position: absolute;
	inset: 0;
	display: flex;
	flex-direction: column;
	align-items: center;
	justify-content: center;
	gap: 14rpx;
	color: #8b94a3;
	font-size: 23rpx;
	font-weight: 800;
}
.state-active .suite-progress-placeholder {
	color: #6258ff;
}
.state-failed .suite-progress-placeholder {
	color: #ef4444;
	background: #fff1f2;
}
.progress-spinner {
	width: 32rpx;
	height: 32rpx;
	border-radius: 50%;
	border: 4rpx solid #d9deea;
	border-top-color: #6258ff;
	box-sizing: border-box;
}
.state-waiting .progress-spinner,
.state-failed .progress-spinner,
.state-done .progress-spinner {
	display: none;
}
.fail {
	margin-top: 48rpx;
	background: #fff0f0;
	border-radius: $radius-md;
	padding: 32rpx;
}
.fail-t {
	font-size: 28rpx;
	color: #dd524d;
}
.failure-hint {
	margin-top: 18rpx;
	padding: 18rpx;
	border-radius: 18rpx;
	background: #fff;
	border: 2rpx solid #ffd6d6;
	display: flex;
	flex-direction: column;
	gap: 8rpx;
}
.failure-hint-head {
	display: flex;
	align-items: center;
	gap: 12rpx;
	min-width: 0;
}
.failure-hint-label {
	height: 34rpx;
	line-height: 34rpx;
	padding: 0 12rpx;
	border-radius: 10rpx;
	background: #fff1f2;
	color: #dc2626;
	font-size: 21rpx;
	font-weight: 800;
	flex-shrink: 0;
}
.failure-hint-title {
	min-width: 0;
	font-size: 25rpx;
	line-height: 34rpx;
	font-weight: 800;
	color: $text-primary;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}
.failure-hint-detail,
.failure-hint-action {
	font-size: 23rpx;
	line-height: 34rpx;
	color: $text-secondary;
}
.failure-hint-action {
	color: #9f1239;
	font-weight: 700;
}
.fail-actions,
.next-actions {
	margin-top: 28rpx;
	display: flex;
	flex-wrap: wrap;
	gap: 16rpx;
}

.mini-btn {
	flex: 1 0 30%;
	min-width: 190rpx;
	height: 76rpx;
	line-height: 76rpx;
	border-radius: 18rpx;
	font-size: 26rpx;
	font-weight: 800;
	border: 0;
}

.mini-btn::after {
	border: 0;
}

.mini-btn.primary {
	background: #6258ff;
	color: #fff;
}

.mini-btn.secondary {
	background: #f4f5fa;
	color: #313846;
}

.result {
	margin-top: 48rpx;
	background: $bg-card;
	border-radius: $radius-md;
	padding: 32rpx;
}
.result-head {
	display: flex;
	justify-content: space-between;
	align-items: center;
}
.result-label {
	font-size: 28rpx;
	font-weight: 600;
	color: $text-primary;
}
.result-actions {
	display: flex;
	align-items: center;
	gap: 28rpx;
}

.result-copy {
	font-size: 26rpx;
	color: $accent-primary;
}

.result-image,
.result-video {
	width: 100%;
	height: 420rpx;
	border-radius: $radius-sm;
	background: #f5f6f8;
}
.result-body {
	margin-top: 24rpx;
}
.suite-result {
	width: 100%;
}
.fail-suite {
	margin-top: 24rpx;
}
.suite-summary {
	min-height: 56rpx;
	display: flex;
	align-items: center;
	justify-content: space-between;
	margin-bottom: 20rpx;
}
.suite-title {
	font-size: 28rpx;
	font-weight: 800;
	color: $text-primary;
}
.suite-meta {
	font-size: 24rpx;
	color: $text-tertiary;
}
.suite-review {
	margin-bottom: 22rpx;
	padding: 20rpx;
	border-radius: 18rpx;
	background: #f7f8fb;
	border: 2rpx solid #eceef4;
	box-sizing: border-box;
}
.suite-review.compact {
	margin-bottom: 20rpx;
	padding: 16rpx;
}
.review-head {
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 16rpx;
}
.review-copy {
	min-width: 0;
	display: flex;
	flex-direction: column;
	gap: 6rpx;
}
.review-title {
	font-size: 26rpx;
	line-height: 34rpx;
	font-weight: 800;
	color: $text-primary;
}
.review-sub {
	font-size: 22rpx;
	line-height: 30rpx;
	color: $text-tertiary;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}
.review-open {
	width: 168rpx;
	height: 58rpx;
	line-height: 58rpx;
	margin: 0;
	padding: 0;
	border-radius: 16rpx;
	background: #6258ff;
	color: #fff;
	font-size: 23rpx;
	font-weight: 800;
	flex-shrink: 0;
}
.review-open::after {
	border: 0;
}
.review-grid,
.suite-review.compact {
	display: grid;
	grid-template-columns: repeat(2, minmax(0, 1fr));
	gap: 10rpx;
}
.review-grid {
	margin-top: 16rpx;
}
.review-item {
	min-width: 0;
	height: 58rpx;
	padding: 0 12rpx;
	border-radius: 14rpx;
	background: #fff;
	display: flex;
	align-items: center;
	justify-content: space-between;
	gap: 8rpx;
	box-sizing: border-box;
}
.review-item.status-ok {
	background: #f0fbf4;
}
.review-item.status-warn {
	background: #fff8e8;
}
.review-item.status-fail {
	background: #fff1f2;
}
.review-label {
	font-size: 21rpx;
	line-height: 30rpx;
	color: $text-tertiary;
	flex-shrink: 0;
}
.review-value {
	min-width: 0;
	font-size: 21rpx;
	line-height: 30rpx;
	font-weight: 800;
	color: $text-secondary;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}
.status-ok .review-value {
	color: #2f8d55;
}
.status-warn .review-value {
	color: #b7791f;
}
.status-fail .review-value {
	color: #dc2626;
}
.review-rule {
	margin-top: 12rpx;
	display: flex;
	align-items: flex-start;
	gap: 10rpx;
}
.review-rule-label {
	width: 52rpx;
	height: 32rpx;
	line-height: 32rpx;
	border-radius: 9rpx;
	background: #eef0ff;
	text-align: center;
	font-size: 20rpx;
	font-weight: 800;
	color: #6258ff;
	flex-shrink: 0;
}
.review-rule-text {
	flex: 1;
	min-width: 0;
	font-size: 22rpx;
	line-height: 32rpx;
	color: $text-secondary;
	display: -webkit-box;
	-webkit-line-clamp: 2;
	-webkit-box-orient: vertical;
	overflow: hidden;
}
.suite-grid {
	display: grid;
	grid-template-columns: repeat(2, minmax(0, 1fr));
	gap: 18rpx;
}
.suite-card {
	min-width: 0;
	border-radius: 18rpx;
	background: #f7f8fb;
	border: 2rpx solid #eceef4;
	overflow: hidden;
}
.suite-image-wrap {
	position: relative;
	width: 100%;
	aspect-ratio: 1 / 1;
	background: #eef1f5;
}
.suite-image-wrap.ratio-3-4 {
	aspect-ratio: 3 / 4;
}
.suite-image-wrap.ratio-4-5 {
	aspect-ratio: 4 / 5;
}
.suite-image-wrap.ratio-9-16 {
	aspect-ratio: 9 / 16;
}
.suite-image-wrap.ratio-16-9 {
	aspect-ratio: 16 / 9;
}
.suite-image {
	position: absolute;
	inset: 0;
	width: 100%;
	height: 100%;
}
.suite-missing {
	position: absolute;
	inset: 0;
	display: flex;
	align-items: center;
	justify-content: center;
	color: #ef4444;
	font-size: 24rpx;
	font-weight: 800;
	background: #fff1f2;
}
.suite-card-foot {
	min-height: 70rpx;
	padding: 12rpx 14rpx;
	display: flex;
	align-items: center;
	box-sizing: border-box;
}
.suite-index {
	width: 34rpx;
	height: 34rpx;
	line-height: 34rpx;
	border-radius: 17rpx;
	background: #6258ff;
	color: #fff;
	font-size: 20rpx;
	font-weight: 800;
	text-align: center;
	flex-shrink: 0;
}
.suite-label {
	margin-left: 10rpx;
	min-width: 0;
	flex: 1;
	font-size: 24rpx;
	font-weight: 700;
	color: $text-secondary;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}
.suite-remake {
	margin-left: 10rpx;
	height: 42rpx;
	line-height: 42rpx;
	border-radius: 21rpx;
	padding: 0 16rpx;
	background: #eef0ff;
	color: #6258ff;
	font-size: 22rpx;
	font-weight: 800;
	flex-shrink: 0;
}
.suite-item-actions {
	min-height: 64rpx;
	border-top: 2rpx solid #eceef4;
	display: grid;
	grid-template-columns: repeat(4, minmax(0, 1fr));
	align-items: center;
	background: #fff;
}
.fail-suite .suite-item-actions {
	grid-template-columns: repeat(3, minmax(0, 1fr));
}
.suite-action {
	height: 64rpx;
	line-height: 64rpx;
	text-align: center;
	font-size: 23rpx;
	font-weight: 800;
	color: #316fd7;
	white-space: nowrap;
	overflow: hidden;
	text-overflow: ellipsis;
}
.suite-action + .suite-action {
	border-left: 2rpx solid #eef0f5;
}
.result-text {
	font-size: 30rpx;
	color: $text-primary;
	line-height: 1.7;
}
.result-media-t {
	font-size: 26rpx;
	color: $text-secondary;
}
.result-media-url {
	font-size: 26rpx;
	color: $accent-secondary;
	word-break: break-all;
}
</style>
