import fs from 'node:fs';
import path from 'node:path';

const root = process.cwd();
const source = fs.readFileSync(path.join(root, 'src/pages/generate/generate.vue'), 'utf8');
const errors = [];

const required = [
	['multi asset query paths', 'query.assetPaths'],
	['single asset query fallback', 'query.assetPath'],
	['asset query names', 'assetNames'],
	['asset query mimes', 'assetMimes'],
	['asset query sizes', 'assetSizes'],
	['reference asset type', 'type ReferenceAsset'],
	['reference assets state', 'const referenceAssets = ref<ReferenceAsset[]>([])'],
	['reference asset computed', 'const hasReferenceAsset = computed'],
	['reference asset count', 'const referenceAssetCount = computed'],
	['parse reference assets', 'function parseReferenceAssets'],
	['split query list', 'function splitQueryList'],
	['reference card UI', 'class="reference-card"'],
	['reference stack UI', 'class="reference-stack"'],
	['reference image loop', 'referenceAssets.slice(0, 3)'],
	['reference more badge', 'class="reference-more"'],
	['reference copy count', '已添加{{ referenceAssetCount }}张参考图'],
	['reference preview handler', 'function previewReferenceAsset(index = 0)'],
	['reference preview all urls', 'referenceAssets.value.map(item => item.path)'],
	['generation mode type', "type GenerateMode = 'normal' | 'pro'"],
	['generation mode state', "const generateMode = ref<GenerateMode>('pro')"],
	['generation mode route', "query?.mode === 'normal' ? 'normal' : 'pro'"],
	['generation mode label', 'const generateModeLabel = computed'],
	['generation mode UI', '{{ generateModeLabel }}'],
	['upload helper import', "import { uploadAssetFile } from '@/utils/upload'"],
	['complete upload import', "import { apiCompleteUpload } from '@/api/assets'"],
	['suite item retry api import', 'apiRetrySuiteItem'],
	['ensure asset helper', 'async function ensureReferenceAssetIds()'],
	['loop upload reference assets', 'for (let index = 0; index < referenceAssets.value.length; index += 1)'],
	['upload reference asset', 'await uploadAssetFile({'],
	['complete reference asset', 'await apiCompleteUpload({'],
	['submit dynamic extra before upload', 'const extra = buildSubmitExtra()'],
	['submit uploads before task', 'const assetIds = await ensureReferenceAssetIds()'],
	['submit passes asset ids and dynamic extra', 'apiSubmitTask(type.value, prompt.value.trim(), extra, toolCode.value || undefined, assetIds)'],
	['uploading status', '参考图上传中...'],
	['dynamic param field type', 'type DynamicParamField'],
	['dynamic param fields state', 'const dynamicParamFields = ref<DynamicParamField[]>([])'],
	['dynamic param values state', 'const dynamicParamValues = ref<Record<string, string | number | boolean>>({})'],
	['tool schema hydration', 'hydrateDynamicParamFields(tool.paramsSchema)'],
	['dynamic schema parser', 'function parseDynamicParamSchema'],
	['dynamic field normalizer', 'function normalizeDynamicParamField'],
	['dynamic param validation', 'function validateDynamicParams'],
	['dynamic extra builder', 'function buildSubmitExtra'],
	['dynamic param panel UI', 'class="param-panel"'],
	['dynamic param options UI', 'class="param-options"'],
	['dynamic param switch UI', 'class="param-switch"'],
	['dynamic param input UI', 'class="param-input"'],
	['css spark button icon', 'class="btn-spark"'],
	['output asset ids computed', 'const outputAssetIds = computed'],
	['primary output asset id computed', 'const primaryOutputAssetId = computed'],
	['parse output asset ids', 'function parseOutputAssetIds'],
	['failure retry action', 'function retrySubmit'],
	['continue refine action', 'function continueRefine'],
	['save image action', 'function saveImageResult'],
	['save suite action', 'async function saveSuiteResult'],
	['save image url helper', 'function saveImageURL(url: string'],
	['image recreate action', 'function recreateFromResult'],
	['suite item recreate action', 'function recreateSuiteItem'],
	['suite item retry action', 'async function retryFailedSuiteItem'],
	['image recreate helper', 'function recreateFromImage'],
	['open saved asset action', 'function openSavedAsset'],
	['fail action buttons', 'class="fail-actions"'],
	['next action buttons', 'class="next-actions"'],
	['save image button text', '保存图片'],
	['save suite button text', '保存整套'],
	['suite remake button text', '重做'],
	['continue optimize button text', '继续优化'],
	['retry button text', '重新生成'],
	['recreate button text', '参考再创作'],
	['suite manifest type', 'type ResultManifest'],
	['suite manifest computed', 'const resultManifest = computed'],
	['suite items computed', 'const suiteItems = computed'],
	['suite result computed', 'const isSuiteResult = computed'],
	['suite primary image computed', 'const primaryImageUrl = computed'],
	['suite manifest parser', 'function parseResultManifest'],
	['suite failed item computed', 'const failedSuiteItem = computed'],
	['suite item retry computed', 'const canRetrySuiteItem = computed'],
	['suite preview handler', 'function previewSuiteItem(index = 0)'],
	['suite result UI', 'class="suite-result"'],
	['suite grid UI', 'class="suite-grid"'],
	['suite ratio class', 'suiteRatioClass'],
	['suite image labels', 'class="suite-label"'],
];

for (const [label, snippet] of required) {
	if (!source.includes(snippet)) {
		errors.push(`generate missing ${label}: ${snippet}`);
	}
}

if (!/onLoad\(\(query\) =>[\s\S]*referenceAssets\.value = parseReferenceAssets\(query \|\| \{\}\)/.test(source)) {
	errors.push('generate page must hydrate single or multiple reference assets from route query');
}

if (!/function parseReferenceAssets\(query: Record<string, any>\)[\s\S]*const multiPaths = splitQueryList\(query\.assetPaths as string\)[\s\S]*multiPaths\.length \? multiPaths : splitQueryList\(query\.assetPath as string\)[\s\S]*assetId: Number\(ids\[index\] \|\| 0\)/.test(source)) {
	errors.push('generate page must parse assetPaths with assetPath fallback and align names/mimes/sizes/ids by index');
}

if (!/async function ensureReferenceAssetIds\(\)[\s\S]*if \(!hasReferenceAsset\.value\) return undefined[\s\S]*const ids: number\[\] = \[\][\s\S]*if \(file\.assetId > 0\)[\s\S]*file\.assetId = asset\.id[\s\S]*return ids\.length \? ids : undefined/.test(source)) {
	errors.push('generate page must reuse existing reference asset ids and upload/register every selected reference image');
}

if (!/function parseDynamicParamSchema\(schemaText: string\)[\s\S]*JSON\.parse\(text\)[\s\S]*schema\?\.properties[\s\S]*normalizeDynamicParamField/.test(source)) {
	errors.push('generate page must parse both simplified params schema and JSON Schema properties into dynamic fields');
}

if (!/function normalizeDynamicParamField\(key: string[\s\S]*key === 'prompt' \|\| key === 'assetId' \|\| key === 'assetIds'[\s\S]*rawType === 'array' \|\| rawType === 'object' \|\| rawType === 'any'[\s\S]*conf\.enum/.test(source)) {
	errors.push('generate page must skip prompt/assets/object fields and render scalar enum-capable dynamic params');
}

if (!/function buildSubmitExtra\(\)[\s\S]*const extra: Record<string, any> = \{ mode: generateMode\.value \}[\s\S]*dynamicParamFields\.value\.forEach[\s\S]*extra\[field\.key\]/.test(source)) {
	errors.push('generate page must merge dynamic param values into submit extra alongside generation mode');
}

if (!/function parseOutputAssetIds\(value\?: string\)[\s\S]*JSON\.parse\(value\)[\s\S]*Array\.isArray\(parsed\)[\s\S]*String\(value\)[\s\S]*split\(','\)/.test(source)) {
	errors.push('generate page must parse outputAssets JSON or comma-list ids for opening saved works');
}

if (!/function continueRefine\(\)[\s\S]*prompt\.value =[\s\S]*继续优化[\s\S]*status\.value = ''[\s\S]*result\.value = null/.test(source)) {
	errors.push('generate page must offer a continue-refine action that preserves and extends the prompt');
}

if (!/function retrySubmit\(\)[\s\S]*if \(status\.value === 'running'\) return[\s\S]*submit\(\)/.test(source)) {
	errors.push('generate page must offer a retry action for failed or completed tasks');
}

if (!/function saveImageResult\(\)[\s\S]*if \(isSuiteResult\.value\)[\s\S]*saveSuiteResult\(\)[\s\S]*saveImageURL\(url/.test(source)) {
	errors.push('generate image results must route single images and suites through the correct save helpers');
}

if (!/async function saveSuiteResult\(\)[\s\S]*suiteItems\.value\.map\(item => item\.url\)[\s\S]*for \(const url of urls\)[\s\S]*await saveImageURL\(url, \{ silent: true \}\)[\s\S]*failed\.join\('\\n'\)/.test(source)) {
	errors.push('generate suite results must support saving the whole image set and copying failed urls');
}

if (!/function saveImageURL\(url: string[\s\S]*new Promise<void>[\s\S]*uni\.downloadFile\(\{[\s\S]*uni\.saveImageToPhotosAlbum\(\{[\s\S]*filePath: download\.tempFilePath/.test(source)) {
	errors.push('generate image save helper must download and save one image with Promise semantics');
}

if (!/function recreateFromResult\(\)[\s\S]*recreateFromImage\(url, `result-\$\{result\.value\?\.id \|\| Date\.now\(\)\}\.jpg`\)/.test(source)) {
	errors.push('generate single image results must route recreation through the shared image recreation helper');
}

if (!/function recreateSuiteItem\(item: ResultManifestItem, index: number\)[\s\S]*recreateFromImage\(item\.url[\s\S]*item\.label\)/.test(source)) {
	errors.push('generate suite results must support recreating a single suite item');
}

if (!/function recreateFromImage\(url: string, name: string[\s\S]*type=image_gen&toolCode=image_edit[\s\S]*assetPath=\$\{encodeURIComponent\(url\)\}[\s\S]*assetName=\$\{encodeURIComponent\(name\)\}[\s\S]*prompt=\$\{encodeURIComponent\(promptText\)\}/.test(source)) {
	errors.push('generate image results must support reference recreation with generated image as assetPath');
}

if (!/function openSavedAsset\(\)[\s\S]*primaryOutputAssetId\.value > 0[\s\S]*\/pages\/asset\/detail\?id=\$\{primaryOutputAssetId\.value\}[\s\S]*\/pages\/space\/space/.test(source)) {
	errors.push('generate result workbench must open saved asset detail when outputAssets is available and fallback to space');
}

if (!/function parseResultManifest\(value\?: string\)[\s\S]*JSON\.parse\(text\)[\s\S]*Array\.isArray\(parsed\.items\)[\s\S]*url: String\(record\.url \|\| ''\)[\s\S]*failedItem: parsed\.failedItem/.test(source)) {
	errors.push('generate page must parse suite result manifests including failed empty-url items');
}

if (!/async function retryFailedSuiteItem\(\)[\s\S]*apiRetrySuiteItem\(taskID, target\.index[\s\S]*pollTask\(taskId[\s\S]*const parent = await pollTask\(taskID[\s\S]*单张重试完成/.test(source)) {
	errors.push('generate page must retry failed suite items and refresh the parent suite task');
}

if (!/function previewSuiteItem\(index = 0\)[\s\S]*suiteItems\.value\.map\(item => item\.url\)[\s\S]*uni\.previewImage\(\{ urls, current: urls\[index\] \|\| urls\[0\] \}\)/.test(source)) {
	errors.push('generate suite results must preview the whole image set from the tapped item');
}

if (!/const primaryImageUrl = computed\(\(\) => suiteItems\.value\[0\]\?\.url \|\| result\.value\?\.resultUrl \|\| ''\)/.test(source)) {
	errors.push('generate suite results must use the first manifest image for save and recreate actions');
}

if (!/v-else-if="isSuiteResult"[\s\S]*class="suite-summary"[\s\S]*suiteItems\.length[\s\S]*class="suite-grid"[\s\S]*v-for="\(\item, index\) in suiteItems"[\s\S]*previewSuiteItem\(index\)[\s\S]*recreateSuiteItem\(item, index\)/.test(source)) {
	errors.push('generate success state must render suite manifests as a unified image grid');
}

if (!/v-if="status === 'fail'"[\s\S]*class="fail-actions"[\s\S]*continueRefine[\s\S]*retrySubmit/.test(source)) {
	errors.push('generate failure state must show concrete modify/retry actions');
}

if (!/class="next-actions"[\s\S]*saveImageResult[\s\S]*保存整套[\s\S]*recreateFromResult[\s\S]*continueRefine[\s\S]*retrySubmit[\s\S]*openSavedAsset/.test(source)) {
	errors.push('generate success state must show next actions: save/recreate/refine/retry/open workspace');
}

if (source.includes('✨')) {
	errors.push('generate page must draw the submit spark with CSS instead of an emoji glyph');
}

for (const forbidden of ['class="status-bar"', 'class="fake-status"', 'class="battery"', 'class="signal"', '9:41', 'filter:', 'blur(', 'backdrop-filter', 'clip-path']) {
	if (source.includes(forbidden)) {
		errors.push(`generate page must not use fake/high-risk UI: ${forbidden}`);
	}
}

if (errors.length) {
	console.error('Generate prototype check failed:');
	for (const err of errors) console.error(`- ${err}`);
	process.exit(1);
}

console.log('Generate prototype check passed.');
