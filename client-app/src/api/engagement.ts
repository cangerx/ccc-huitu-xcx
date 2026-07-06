import { request } from '@/utils/request';
import type { PageResult } from './assets';

export interface FeedbackRecord {
	id: number;
	userId: number;
	content: string;
	images: string;
	contact: string;
	status: string;
	reply: string;
	handledAt?: string;
	createdAt: string;
}

export interface InviteSummary {
	inviteCode: string;
	inviteCount: number;
	rewardPoints: number;
	bound: boolean;
}

export interface FeedbackSubscribeConfig {
	enabled: boolean;
	feedbackReplyTemplateId: string;
}

export function apiSubmitFeedback(content: string, contact: string, images: string[] = []) {
	return request<FeedbackRecord>({
		url: '/api/v1/feedback',
		method: 'POST',
		data: { content, contact, images },
	});
}

export function apiGetFeedbackList(current = 1, size = 10) {
	return request<PageResult<FeedbackRecord>>({ url: `/api/v1/feedback?current=${current}&size=${size}`, silent: true });
}

export function apiGetFeedbackSubscribeConfig() {
	return request<FeedbackSubscribeConfig>({ url: '/api/v1/feedback/subscribe-config', silent: true });
}

export function apiGetInviteSummary() {
	return request<InviteSummary>({ url: '/api/v1/invite/summary' });
}

export function apiBindInvite(inviteCode: string, deviceFingerprint = getInviteDeviceFingerprint()) {
	return request<{ id: number; inviterId: number; inviteeId: number; rewardStatus: string }>({
		url: '/api/v1/invite/bind',
		method: 'POST',
		data: { inviteCode, deviceFingerprint },
	});
}

function getInviteDeviceFingerprint() {
	const storageKey = 'invite_device_fingerprint';
	const cached = uni.getStorageSync(storageKey);
	if (typeof cached === 'string' && cached) return cached;
	const info = uni.getSystemInfoSync();
	const seed = [
		info.brand,
		info.model,
		info.platform,
		info.system,
		info.screenWidth,
		info.screenHeight,
		Date.now(),
		Math.random().toString(36).slice(2),
	].join('|');
	const fingerprint = `fp_${hashFingerprintSeed(seed)}`;
	uni.setStorageSync(storageKey, fingerprint);
	return fingerprint;
}

function hashFingerprintSeed(seed: string) {
	let hash = 2166136261;
	for (let index = 0; index < seed.length; index += 1) {
		hash ^= seed.charCodeAt(index);
		hash = Math.imul(hash, 16777619);
	}
	return (hash >>> 0).toString(36);
}
