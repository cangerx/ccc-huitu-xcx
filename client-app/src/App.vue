<script setup lang="ts">
import { onLaunch } from '@dcloudio/uni-app';

onLaunch(() => {
	try {
		const info = uni.getSystemInfoSync();
		const statusBarHeight = info.statusBarHeight || 0;
		uni.setStorageSync('statusBarHeight', statusBarHeight);
	} catch (e) {}
});
</script>

<style>
page {
	--status-bar-height: 20px;
	background: #fff;
}
</style>
