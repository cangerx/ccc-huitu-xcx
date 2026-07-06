export function getStatusBarHeight(defaultHeight = 20) {
	try {
		return uni.getSystemInfoSync().statusBarHeight || defaultHeight;
	} catch (e) {
		return defaultHeight;
	}
}

export function getStatusBarStyle(defaultHeight = 20) {
	return { '--status-bar-height': `${getStatusBarHeight(defaultHeight)}px` };
}
