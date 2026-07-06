<script setup lang="ts">
import { computed, ref } from 'vue';
import type { VNode } from 'vue';
import type { FormRules } from 'naive-ui';
import { fetchChangePassword } from '@/service/api';
import { useAuthStore } from '@/store/modules/auth';
import { useNaiveForm, useFormRules } from '@/hooks/common/form';
import { useRouterPush } from '@/hooks/common/router';
import { useSvgIcon } from '@/hooks/common/icon';
import { $t } from '@/locales';

defineOptions({
  name: 'UserAvatar'
});

const authStore = useAuthStore();
const { routerPushByKey, toLogin } = useRouterPush();
const { SvgIconVNode } = useSvgIcon();
const { formRef, validate, restoreValidation } = useNaiveForm();
const { formRules, createConfirmPwdRule } = useFormRules();

const passwordVisible = ref(false);
const passwordModel = ref({
  oldPassword: '',
  newPassword: '',
  confirmPassword: ''
});

const passwordRules = computed<FormRules>(() => ({
  oldPassword: formRules.pwd,
  newPassword: formRules.pwd,
  confirmPassword: createConfirmPwdRule(passwordModel.value.newPassword)
}));

function loginOrRegister() {
  toLogin();
}

type DropdownKey = 'user-center' | 'change-password' | 'logout';

type DropdownOption =
  | {
      key: DropdownKey;
      label: string;
      icon?: () => VNode;
    }
  | {
      type: 'divider';
      key: string;
    };

const options = computed(() => {
  const opts: DropdownOption[] = [
    {
      label: $t('common.userCenter'),
      key: 'user-center',
      icon: SvgIconVNode({ icon: 'ph:user-circle', fontSize: 18 })
    },
    {
      label: $t('common.changePassword'),
      key: 'change-password',
      icon: SvgIconVNode({ icon: 'ph:key', fontSize: 18 })
    },
    {
      type: 'divider',
      key: 'divider'
    },
    {
      label: $t('common.logout'),
      key: 'logout',
      icon: SvgIconVNode({ icon: 'ph:sign-out', fontSize: 18 })
    }
  ];

  return opts;
});

function logout() {
  window.$dialog?.info({
    title: $t('common.tip'),
    content: $t('common.logoutConfirm'),
    positiveText: $t('common.confirm'),
    negativeText: $t('common.cancel'),
    onPositiveClick: () => {
      authStore.resetStore();
    }
  });
}

function openChangePassword() {
  passwordModel.value = {
    oldPassword: '',
    newPassword: '',
    confirmPassword: ''
  };
  passwordVisible.value = true;
  restoreValidation();
}

function closeChangePassword() {
  passwordVisible.value = false;
}

async function submitChangePassword() {
  await validate();
  const { error } = await fetchChangePassword({
    oldPassword: passwordModel.value.oldPassword,
    newPassword: passwordModel.value.newPassword
  });
  if (!error) {
    window.$message?.success($t('common.modifySuccess'));
    closeChangePassword();
    await authStore.resetStore();
  }
}

function handleDropdown(key: DropdownKey) {
  if (key === 'logout') {
    logout();
  } else if (key === 'change-password') {
    openChangePassword();
  } else {
    // If your other options are jumps from other routes, they will be directly supported here
    routerPushByKey(key);
  }
}
</script>

<template>
  <NButton v-if="!authStore.isLogin" quaternary @click="loginOrRegister">
    {{ $t('page.login.common.loginOrRegister') }}
  </NButton>
  <NDropdown v-else placement="bottom" trigger="click" :options="options" @select="handleDropdown">
    <div>
      <ButtonIcon>
        <SvgIcon icon="ph:user-circle" class="text-icon-large" />
        <span class="text-16px font-medium">{{ authStore.userInfo.userName }}</span>
      </ButtonIcon>
    </div>
  </NDropdown>

  <NModal v-model:show="passwordVisible" preset="card" :title="$t('common.changePassword')" class="w-420px">
    <NForm ref="formRef" :model="passwordModel" :rules="passwordRules" label-placement="top">
      <NFormItem :label="$t('common.currentPassword')" path="oldPassword">
        <NInput v-model:value="passwordModel.oldPassword" type="password" show-password-on="click" />
      </NFormItem>
      <NFormItem :label="$t('common.newPassword')" path="newPassword">
        <NInput v-model:value="passwordModel.newPassword" type="password" show-password-on="click" />
      </NFormItem>
      <NFormItem :label="$t('common.confirmNewPassword')" path="confirmPassword">
        <NInput v-model:value="passwordModel.confirmPassword" type="password" show-password-on="click" />
      </NFormItem>
    </NForm>
    <template #footer>
      <NSpace justify="end">
        <NButton @click="closeChangePassword">{{ $t('common.cancel') }}</NButton>
        <NButton type="primary" @click="submitChangePassword">{{ $t('common.confirm') }}</NButton>
      </NSpace>
    </template>
  </NModal>
</template>

<style scoped></style>
