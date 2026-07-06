<script setup lang="ts">
import { ref } from 'vue';
import { apiWechatLogin } from '@/api/auth';
import { setToken } from '@/utils/auth';
import { ALLOW_MOCK_LOGIN } from '@/utils/config';

const loading = ref(false);
const loginTip = ref(ALLOW_MOCK_LOGIN ? '本地预览会自动使用模拟微信身份' : '将使用微信身份完成登录');

// #ifdef MP-WEIXIN
loginTip.value = '将使用微信身份完成登录';
// #endif

async function handleLogin() {
	loading.value = true;
	try {
		const res = await loginByWechatCode();
		setToken(res.token, res.refreshToken);
		uni.showToast({ title: '登录成功', icon: 'success' });
		setTimeout(() => {
			uni.reLaunch({ url: '/pages/home/home' });
		}, 600);
	} catch (e) {
		// request 层已弹 toast
	} finally {
		loading.value = false;
	}
}

function loginByWechatCode() {
	return new Promise<Awaited<ReturnType<typeof apiWechatLogin>>>((resolve, reject) => {
		uni.login({
			provider: 'weixin',
			success: async (loginRes) => {
				try {
					const code = loginRes.code;
					if (code) {
						resolve(await apiWechatLogin({ code, mock: false, nickName: '创作者' }));
						return;
					}
					if (import.meta.env.DEV && ALLOW_MOCK_LOGIN) {
						resolve(await apiWechatLogin({ code: 'local_preview', mock: true, nickName: '创作者' }));
						return;
					}
					if (!code) {
						reject(new Error('未获取到微信登录凭证'));
						return;
					}
				} catch (e) {
					reject(e);
				}
			},
			fail: async () => {
				if (import.meta.env.DEV && ALLOW_MOCK_LOGIN) {
					try {
						resolve(await apiWechatLogin({ code: 'local_preview', mock: true, nickName: '创作者' }));
					} catch (e) {
						reject(e);
					}
					return;
				}
				reject(new Error('微信登录失败'));
			},
		});
	});
}
</script>

<template>
	<view class="login">
		<xcx-nav show-back title="登录" />
		<view class="glow"></view>
		<view class="header">
			<view class="logo">AI</view>
			<text class="title">AI创作助手</text>
			<text class="subtitle">文案 · 绘画 · 视频 · 配音，一站创作</text>
		</view>

		<view class="form">
			<button class="btn" :loading="loading" @click="handleLogin">微信一键登录</button>
			<text class="tip">{{ loginTip }}</text>
		</view>
	</view>
</template>

<style lang="scss" scoped>
.login {
	position: relative;
	min-height: 100vh;
	background: $bg-page;
	padding: 0 48rpx 48rpx;
	overflow: hidden;
}
.glow {
	position: absolute;
	top: -160rpx;
	left: -80rpx;
	width: 600rpx;
	height: 600rpx;
	border-radius: 50%;
	background: radial-gradient(circle, rgba(123, 92, 250, 0.35), rgba(123, 92, 250, 0));
}
.header {
	position: relative;
	padding-top: 80rpx;
	display: flex;
	flex-direction: column;
	align-items: center;
}
.logo {
	width: 120rpx;
	height: 120rpx;
	border-radius: 32rpx;
	background: linear-gradient(135deg, $accent-primary, $accent-secondary);
	color: #fff;
	font-size: 52rpx;
	font-weight: 700;
	display: flex;
	align-items: center;
	justify-content: center;
	box-shadow: 0 12rpx 32rpx rgba(123, 92, 250, 0.35);
}
.title {
	margin-top: 32rpx;
	font-size: 44rpx;
	font-weight: 700;
	color: $text-primary;
}
.subtitle {
	margin-top: 16rpx;
	font-size: 26rpx;
	color: $text-secondary;
}
.form {
	position: relative;
	margin-top: 100rpx;
}
.btn {
	margin-top: 48rpx;
	height: 96rpx;
	line-height: 96rpx;
	border-radius: $radius-md;
	background: linear-gradient(135deg, $accent-primary, $accent-secondary);
	color: #fff;
	font-size: 32rpx;
	font-weight: 700;
	border: none;
}
.btn::after {
	border: none;
}
.tip {
	display: block;
	margin-top: 28rpx;
	text-align: center;
	font-size: 24rpx;
	color: $text-tertiary;
}
</style>
