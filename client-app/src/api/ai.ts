import { request } from '@/utils/request';

export type TaskType = 'text_gen' | 'image_gen' | 'video_gen' | 'tts' | 'quality_repair';

export interface AITask {
	id: number;
	userId: number;
	taskType: TaskType;
	providerId: number;
	status: 'pending' | 'processing' | 'succeeded' | 'failed' | 'canceled';
	toolCode: string;
	inputParams: string;
	inputAssets: string;
	outputAssets: string;
	resultUrl: string;
	costPoints: number;
	progress: number;
	refundStatus: 'none' | 'pending' | 'refunded';
	errorMsg: string;
	startedAt: string | null;
	finishedAt: string | null;
	createdAt: string;
	updatedAt: string;
}

export interface AITaskPage {
	current: number;
	size: number;
	total: number;
	records: AITask[];
}

/** 提交生成任务，返回 taskId */
export function apiSubmitTask(type: TaskType, prompt: string, extra?: Record<string, any>, toolCode?: string, assetIds?: number[]) {
	return request<{ taskId: number; task: AITask }>({
		url: '/api/v1/ai/tasks',
		method: 'POST',
		data: { taskType: type, prompt, extra, toolCode, assetIds },
	});
}

export function apiGetTasks(params?: { current?: number; size?: number; taskType?: TaskType; status?: AITask['status']; toolCode?: string }) {
	const query = new URLSearchParams();
	if (params?.current) query.set('current', String(params.current));
	if (params?.size) query.set('size', String(params.size));
	if (params?.taskType) query.set('taskType', params.taskType);
	if (params?.status) query.set('status', params.status);
	if (params?.toolCode) query.set('toolCode', params.toolCode);
	const suffix = query.toString() ? `?${query.toString()}` : '';
	return request<AITaskPage>({ url: `/api/v1/ai/tasks${suffix}` });
}

/** 查询任务状态（前端轮询用） */
export function apiGetTask(taskId: number) {
	return request<AITask>({ url: `/api/v1/ai/tasks/${taskId}` });
}

export function apiCancelTask(taskId: number) {
	return request<AITask>({
		url: `/api/v1/ai/tasks/${taskId}/cancel`,
		method: 'POST',
	});
}

export function apiRetrySuiteItem(taskId: number, suiteIndex: number, remark?: string) {
	return request<{ taskId: number; task: AITask }>({
		url: `/api/v1/ai/tasks/${taskId}/retry-suite-item`,
		method: 'POST',
		data: { suiteIndex, remark },
	});
}

/** 轮询任务直到完成，返回最终结果。默认 2s 间隔、最多 60s。 */
export function pollTask(taskId: number, onTick?: (t: AITask) => void, intervalMs = 2000, maxMs = 60000): Promise<AITask> {
	const start = Date.now();
	return new Promise((resolve, reject) => {
		const tick = async () => {
			try {
				const task = await apiGetTask(taskId);
				if (onTick) onTick(task);
				if (task.status === 'succeeded' || task.status === 'failed' || task.status === 'canceled') {
					resolve(task);
					return;
				}
				if (Date.now() - start > maxMs) {
					reject(new Error('任务超时'));
					return;
				}
				setTimeout(tick, intervalMs);
			} catch (e) {
				reject(e);
			}
		};
		tick();
	});
}
