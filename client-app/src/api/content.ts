import { request } from '@/utils/request';
import type { TaskType } from './ai';

export interface ToolCategory {
	id: number;
	name: string;
	code: string;
	sort: number;
	enabled: boolean;
}

export interface AppTool {
	id: number;
	categoryId: number;
	categoryCode: string;
	key: string;
	label: string;
	icon: string;
	coverUrl: string;
	bg: string;
	preview: string;
	art: string;
	url: string;
	type: TaskType;
	description: string;
	introTitle: string;
	introContent: string;
	paramsSchema: string;
	costPoints: number;
	sort: number;
	isHot: boolean;
	new: boolean;
	hd: boolean;
	vipOnly: boolean;
	requiredMemberType: string;
	status: string;
}

export interface ToolCatalog {
	categories: ToolCategory[];
	records: AppTool[];
}

export interface TemplateCategory {
	id: number;
	name: string;
	code: string;
	sort: number;
	enabled: boolean;
}

export interface AppTemplate {
	id: number;
	categoryId: number;
	categoryCode: string;
	key: string;
	title: string;
	category: string;
	tone: string;
	variant: string;
	coverUrl: string;
	previewUrls: string;
	taskType: TaskType;
	promptTemplate: string;
	materialSchema: string;
	tags: string[];
	free: boolean;
	vipOnly: boolean;
	requiredMemberType: string;
	useCount: number;
	sort: number;
	status: string;
}

export interface TemplateCatalog {
	categories: TemplateCategory[];
	records: AppTemplate[];
}

export function apiGetTools(params?: { categoryCode?: string }) {
	const suffix = params?.categoryCode ? `?categoryCode=${encodeURIComponent(params.categoryCode)}` : '';
	return request<ToolCatalog>({ url: `/api/v1/tools${suffix}`, noAuth: true, silent: true });
}

export function apiGetToolDetail(code: string) {
	return request<AppTool>({ url: `/api/v1/tools/${encodeURIComponent(code)}`, noAuth: true, silent: true });
}

export function apiGetTemplates(params?: { categoryCode?: string; keyword?: string; free?: boolean; vipOnly?: boolean }) {
	const query = new URLSearchParams();
	if (params?.categoryCode) query.set('categoryCode', params.categoryCode);
	if (params?.keyword) query.set('keyword', params.keyword);
	if (typeof params?.free === 'boolean') query.set('free', String(params.free));
	if (typeof params?.vipOnly === 'boolean') query.set('vipOnly', String(params.vipOnly));
	const suffix = query.toString() ? `?${query.toString()}` : '';
	return request<TemplateCatalog>({ url: `/api/v1/templates${suffix}`, noAuth: true, silent: true });
}

export function apiGetTemplateDetail(code: string) {
	return request<AppTemplate>({ url: `/api/v1/templates/${encodeURIComponent(code)}`, noAuth: true, silent: true });
}

export function apiUseTemplate(code: string, data: { prompt?: string; extra?: Record<string, any>; assetIds?: number[] }) {
	return request<{ taskId: number; task: any }>({
		url: `/api/v1/templates/${encodeURIComponent(code)}/use`,
		method: 'POST',
		data,
	});
}
