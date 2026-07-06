import { computed } from 'vue';
import { useRoute } from 'vue-router';
import { useAuthStore } from '@/store/modules/auth';

export function useAuth() {
  const route = useRoute();
  const authStore = useAuthStore();

  function hasAuth(codes: string | string[]) {
    if (!authStore.isLogin) {
      return false;
    }

    if (authStore.isSuperRole) {
      return true;
    }

    if (typeof codes === 'string') {
      return authStore.userInfo.buttons.includes(codes);
    }

    return codes.some(code => authStore.userInfo.buttons.includes(code));
  }

  function hasButtonAuth(code: string, routeName = route.name?.toString()) {
    if (!authStore.isLogin) {
      return false;
    }

    if (authStore.isSuperRole) {
      return true;
    }

    if (!routeName) {
      return hasAuth(code);
    }

    return authStore.userInfo.buttons.includes(`${routeName}:${code}`);
  }

  const buttonAuth = computed(() => ({
    query: hasButtonAuth('query'),
    add: hasButtonAuth('add'),
    edit: hasButtonAuth('edit'),
    delete: hasButtonAuth('delete'),
    status: hasButtonAuth('status'),
    restore: hasButtonAuth('restore'),
    handle: hasButtonAuth('handle'),
    test: hasButtonAuth('test'),
    healthCheck: hasButtonAuth('healthCheck'),
    menuAuth: hasButtonAuth('menuAuth'),
    buttonAuth: hasButtonAuth('buttonAuth')
  }));

  return {
    hasAuth,
    hasButtonAuth,
    buttonAuth
  };
}
