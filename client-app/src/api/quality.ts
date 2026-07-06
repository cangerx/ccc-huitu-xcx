import { request } from '@/utils/request';
import type { PageResult } from './assets';

export type QualityMode = 'hd' | 'uhd' | 'ai_uhd' | 'portrait' | 'product' | 'text';
export type QualityScene = 'general' | 'portrait' | 'product' | 'text';

export interface QualityTask {
	id: number;
	userId: number;
	taskType: 'quality_repair';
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
	createdAt: string;
	updatedAt: string;
}

export interface QualityPollMeta {
	elapsedMs: number;
	attempt: number;
	nextIntervalMs: number;
	remainingMs: number;
	longRunning: boolean;
}

export type QualityPollTimeoutError = Error & {
	code: 'QUALITY_POLL_TIMEOUT';
	task?: QualityTask;
	elapsedMs: number;
};

export function apiSubmitQualityTask(data: { sourceAssetId: number; mode: QualityMode; scene?: QualityScene }) {
	return request<{ taskId: number; task: QualityTask }>({
		url: '/api/v1/quality/tasks',
		method: 'POST',
		data,
	});
}

export function apiGetQualityTasks(current = 1, size = 10) {
	return request<PageResult<QualityTask>>({ url: `/api/v1/quality/tasks?current=${current}&size=${size}` });
}

export function apiGetQualityTask(taskId: number) {
	return request<QualityTask>({ url: `/api/v1/quality/tasks/${taskId}` });
}

export function isQualityPollTimeout(error: unknown): error is QualityPollTimeoutError {
	return Boolean(error && typeof error === 'object' && (error as QualityPollTimeoutError).code === 'QUALITY_POLL_TIMEOUT');
}

export function pollQualityTask(
	taskId: number,
	onTick?: (task: QualityTask, meta: QualityPollMeta) => void,
	intervalMs = 2000,
	maxMs = 180000,
): Promise<QualityTask> {
	const start = Date.now();
	let attempt = 0;
	return new Promise((resolve, reject) => {
		const tick = async () => {
			try {
				attempt += 1;
				const task = await apiGetQualityTask(taskId);
				const elapsedMs = Date.now() - start;
				const nextIntervalMs = nextQualityPollInterval(elapsedMs, intervalMs);
				onTick?.(task, {
					elapsedMs,
					attempt,
					nextIntervalMs,
					remainingMs: Math.max(maxMs - elapsedMs, 0),
					longRunning: elapsedMs >= 45000,
				});
				if (isQualityTaskFinished(task)) {
					resolve(task);
					return;
				}
				if (elapsedMs > maxMs) {
					reject(createQualityPollTimeoutError(task, elapsedMs));
					return;
				}
				setTimeout(tick, nextIntervalMs);
			} catch (e) {
				reject(e);
			}
		};
		tick();
	});
}

function isQualityTaskFinished(task: QualityTask) {
	return task.status === 'succeeded' || task.status === 'failed' || task.status === 'canceled';
}

function nextQualityPollInterval(elapsedMs: number, intervalMs: number) {
	if (elapsedMs >= 120000) return Math.max(intervalMs, 8000);
	if (elapsedMs >= 45000) return Math.max(intervalMs, 5000);
	return intervalMs;
}

function createQualityPollTimeoutError(task: QualityTask, elapsedMs: number): QualityPollTimeoutError {
	const error = new Error('任务仍在处理中，可到最近任务继续查看') as QualityPollTimeoutError;
	error.code = 'QUALITY_POLL_TIMEOUT';
	error.task = task;
	error.elapsedMs = elapsedMs;
	return error;
}

export function parseQualityInput(task: Pick<QualityTask, 'inputParams'>) {
	try {
		return JSON.parse(task.inputParams || '{}') as {
			mode?: QualityMode;
			modeLabel?: string;
			scene?: QualityScene;
			sourceAssetId?: number;
			sourceUrl?: string;
			sourceType?: 'image' | 'video';
			sourceTitle?: string;
		};
	} catch {
		return {};
	}
}
