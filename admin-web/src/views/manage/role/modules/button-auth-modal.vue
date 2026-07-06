<script setup lang="ts">
import { computed, shallowRef, watch } from 'vue';
import type { TreeOption } from 'naive-ui';
import { fetchGetAllButtons, fetchGetRoleButtons, fetchSaveRoleButton } from '@/service/api';
import { $t } from '@/locales';

defineOptions({
  name: 'ButtonAuthModal'
});

interface Props {
  /** the roleId */
  roleId: number;
}

const props = defineProps<Props>();

const visible = defineModel<boolean>('visible', {
  default: false
});

function closeModal() {
  visible.value = false;
}

const title = computed(() => $t('common.edit') + $t('page.manage.role.buttonAuth'));

const tree = shallowRef<TreeOption[]>([]);

function buttonKey(menuId: number, code: string) {
  return `${menuId}:${code}`;
}

async function getAllButtons() {
  const { error, data } = await fetchGetAllButtons();

  if (error) return;

  const grouped = data.reduce<Record<number, Api.SystemManage.MenuButton[]>>((acc, button) => {
    const menuId = button.menuId || 0;
    if (!acc[menuId]) {
      acc[menuId] = [];
    }
    acc[menuId].push(button);
    return acc;
  }, {});

  tree.value = Object.entries(grouped).map(([menuId, buttons]) => ({
    key: `menu:${menuId}`,
    label: `菜单 ${menuId}`,
    children: buttons.map(button => ({
      key: buttonKey(Number(menuId), button.code),
      label: button.desc ? `${button.desc} (${button.code})` : button.code
    }))
  }));
}

const checks = shallowRef<string[]>([]);

async function getChecks() {
  const { error, data } = await fetchGetRoleButtons(props.roleId);

  if (!error) {
    checks.value = data.map(item => buttonKey(item.menuId, item.buttonCode));
  }
}

async function handleSubmit() {
  const buttons = checks.value
    .filter(key => !key.startsWith('menu:'))
    .map(key => {
      const [menuId, buttonCode] = key.split(':');
      return {
        menuId: Number(menuId),
        buttonCode
      };
    })
    .filter(item => item.menuId > 0 && item.buttonCode);

  await fetchSaveRoleButton({
    roleId: props.roleId,
    buttons
  });
  window.$message?.success?.($t('common.modifySuccess'));

  closeModal();
}

function init() {
  getAllButtons();
  getChecks();
}

watch(visible, val => {
  if (val) {
    init();
  }
});
</script>

<template>
  <NModal v-model:show="visible" :title="title" preset="card" class="w-480px">
    <NTree
      v-model:checked-keys="checks"
      :data="tree"
      block-line
      checkable
      expand-on-click
      virtual-scroll
      class="h-280px"
    />
    <template #footer>
      <NSpace justify="end">
        <NButton size="small" class="mt-16px" @click="closeModal">
          {{ $t('common.cancel') }}
        </NButton>
        <NButton type="primary" size="small" class="mt-16px" @click="handleSubmit">
          {{ $t('common.confirm') }}
        </NButton>
      </NSpace>
    </template>
  </NModal>
</template>

<style scoped></style>
