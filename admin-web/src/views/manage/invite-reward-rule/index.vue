<script setup lang="tsx">
import { computed, onMounted, ref } from 'vue';
import { NButton, NTag, type FormRules } from 'naive-ui';
import { fetchGetInviteRewardRules, fetchUpdateInviteRewardRule } from '@/service/api';
import { useAuth } from '@/hooks/business/auth';
import { useNaiveForm } from '@/hooks/common/form';
import { $t } from '@/locales';

defineOptions({ name: 'ManageInviteRewardRule' });

const { buttonAuth } = useAuth();
const loading = ref(false);
const data = ref<Api.SystemManage.InviteRewardRule[]>([]);
const editVisible = ref(false);
const currentRule = ref<Api.SystemManage.InviteRewardRule | null>(null);
const model = ref<Api.SystemManage.InviteRewardRuleOperateParams>({
  rewardPoints: 0,
  bindWindowDays: 7,
  dailyRewardLimit: 20,
  dailyIpRewardLimit: 5,
  dailyDeviceRewardLimit: 3,
  dailyPayerAccountLimit: 2,
  blockedIps: '',
  blockedUserIds: '',
  blockedPhones: '',
  blockedDeviceFingerprints: '',
  blockedPayerAccounts: '',
  blockSamePhone: true,
  blockSamePayerAccount: true,
  requireInviterPaidVipOrder: false,
  enabled: true
});
const { formRef, validate } = useNaiveForm();

const title = computed(() => (currentRule.value ? `编辑规则：${currentRule.value.name}` : '编辑邀请奖励规则'));
const formRules: FormRules = {
  rewardPoints: { required: true, type: 'number', message: '请输入奖励算力', trigger: 'change' },
  bindWindowDays: { required: true, type: 'number', message: '请输入绑定窗口', trigger: 'change' },
  dailyRewardLimit: { required: true, type: 'number', message: '请输入每日上限', trigger: 'change' },
  dailyIpRewardLimit: { required: true, type: 'number', message: '请输入IP每日上限', trigger: 'change' },
  dailyDeviceRewardLimit: { required: true, type: 'number', message: '请输入设备每日上限', trigger: 'change' },
  dailyPayerAccountLimit: { required: true, type: 'number', message: '请输入支付账号每日上限', trigger: 'change' }
};

const columns: NaiveUI.TableColumn<Api.SystemManage.InviteRewardRule>[] = [
  { key: 'id', title: '规则ID', align: 'center', width: 90 },
  { key: 'name', title: '规则名称', minWidth: 180 },
  { key: 'rewardPoints', title: '奖励算力', align: 'center', width: 110 },
  { key: 'bindWindowDays', title: '绑定窗口', align: 'center', width: 110, render: row => `${row.bindWindowDays || 7}天` },
  { key: 'dailyRewardLimit', title: '每日上限', align: 'center', width: 110, render: row => `${row.dailyRewardLimit || 20}次` },
  {
    key: 'dailyIpRewardLimit',
    title: 'IP上限',
    align: 'center',
    width: 100,
    render: row => `${row.dailyIpRewardLimit || 5}次`
  },
  {
    key: 'dailyDeviceRewardLimit',
    title: '设备上限',
    align: 'center',
    width: 110,
    render: row => `${row.dailyDeviceRewardLimit || 3}次`
  },
  {
    key: 'dailyPayerAccountLimit',
    title: '支付账号上限',
    align: 'center',
    width: 130,
    render: row => `${row.dailyPayerAccountLimit || 2}次`
  },
  {
    key: 'blockedIps',
    title: 'IP黑名单',
    align: 'center',
    width: 110,
    render: row => <NTag type={row.blockedIps?.trim() ? 'warning' : 'default'}>{row.blockedIps?.trim() ? '已配置' : '未配置'}</NTag>
  },
  {
    key: 'blockedUserIds',
    title: '用户黑名单',
    align: 'center',
    width: 120,
    render: row => <NTag type={row.blockedUserIds?.trim() ? 'warning' : 'default'}>{row.blockedUserIds?.trim() ? '已配置' : '未配置'}</NTag>
  },
  {
    key: 'blockedPhones',
    title: '手机号黑名单',
    align: 'center',
    width: 130,
    render: row => <NTag type={row.blockedPhones?.trim() ? 'warning' : 'default'}>{row.blockedPhones?.trim() ? '已配置' : '未配置'}</NTag>
  },
  {
    key: 'blockedDeviceFingerprints',
    title: '设备黑名单',
    align: 'center',
    width: 130,
    render: row => (
      <NTag type={row.blockedDeviceFingerprints?.trim() ? 'warning' : 'default'}>
        {row.blockedDeviceFingerprints?.trim() ? '已配置' : '未配置'}
      </NTag>
    )
  },
  {
    key: 'blockedPayerAccounts',
    title: '支付账号黑名单',
    align: 'center',
    width: 140,
    render: row => (
      <NTag type={row.blockedPayerAccounts?.trim() ? 'warning' : 'default'}>
        {row.blockedPayerAccounts?.trim() ? '已配置' : '未配置'}
      </NTag>
    )
  },
  {
    key: 'blockSamePhone',
    title: '同手机号',
    align: 'center',
    width: 110,
    render: row => <NTag type={row.blockSamePhone ? 'warning' : 'default'}>{row.blockSamePhone ? '拦截' : '放行'}</NTag>
  },
  {
    key: 'blockSamePayerAccount',
    title: '同支付账号',
    align: 'center',
    width: 120,
    render: row => <NTag type={row.blockSamePayerAccount ? 'warning' : 'default'}>{row.blockSamePayerAccount ? '拦截' : '放行'}</NTag>
  },
  {
    key: 'requireInviterPaidVipOrder',
    title: '付费门槛',
    align: 'center',
    width: 120,
    render: row => (
      <NTag type={row.requireInviterPaidVipOrder ? 'warning' : 'default'}>
        {row.requireInviterPaidVipOrder ? '需付费' : '不限制'}
      </NTag>
    )
  },
  {
    key: 'enabled',
    title: '启用状态',
    align: 'center',
    width: 110,
    render: (row: Api.SystemManage.InviteRewardRule) => (
      <NTag type={row.enabled ? 'success' : 'default'}>{row.enabled ? '启用' : '停用'}</NTag>
    )
  },
  { key: 'updatedAt', title: '更新时间', width: 180 },
  {
    key: 'operate',
    title: $t('common.operate'),
    align: 'center',
    width: 110,
    render: (row: Api.SystemManage.InviteRewardRule) =>
      buttonAuth.value.edit ? (
        <NButton type="primary" ghost size="small" onClick={() => openEdit(row)}>
          {$t('common.edit')}
        </NButton>
      ) : null
  }
];

async function getData() {
  loading.value = true;
  try {
    const { error, data: rules } = await fetchGetInviteRewardRules();
    if (!error) {
      data.value = rules;
    }
  } finally {
    loading.value = false;
  }
}

function openEdit(row: Api.SystemManage.InviteRewardRule) {
  currentRule.value = row;
  model.value = {
    rewardPoints: row.rewardPoints,
    bindWindowDays: row.bindWindowDays || 7,
    dailyRewardLimit: row.dailyRewardLimit || 20,
    dailyIpRewardLimit: row.dailyIpRewardLimit || 5,
    dailyDeviceRewardLimit: row.dailyDeviceRewardLimit || 3,
    dailyPayerAccountLimit: row.dailyPayerAccountLimit || 2,
    blockedIps: row.blockedIps || '',
    blockedUserIds: row.blockedUserIds || '',
    blockedPhones: row.blockedPhones || '',
    blockedDeviceFingerprints: row.blockedDeviceFingerprints || '',
    blockedPayerAccounts: row.blockedPayerAccounts || '',
    blockSamePhone: row.blockSamePhone,
    blockSamePayerAccount: row.blockSamePayerAccount,
    requireInviterPaidVipOrder: row.requireInviterPaidVipOrder,
    enabled: row.enabled
  };
  editVisible.value = true;
}

async function submit() {
  if (!currentRule.value) return;
  await validate();
  await fetchUpdateInviteRewardRule(currentRule.value.id, model.value);
  window.$message?.success($t('common.updateSuccess'));
  editVisible.value = false;
  getData();
}

onMounted(getData);
</script>

<template>
  <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
    <NCard title="邀请奖励规则" :bordered="false" size="small" class="card-wrapper sm:flex-1-hidden">
      <template #header-extra>
        <NButton :loading="loading" @click="getData">{{ $t('common.refresh') }}</NButton>
      </template>
      <NDataTable
        :columns="columns"
        :data="data"
        size="small"
        :scroll-x="1650"
        :loading="loading"
        :row-key="row => row.id"
      />
    </NCard>

    <NDrawer v-model:show="editVisible" :width="460">
      <NDrawerContent :title="title" closable>
        <NForm ref="formRef" :model="model" :rules="formRules">
          <NFormItem label="奖励算力" path="rewardPoints">
            <NInputNumber v-model:value="model.rewardPoints" class="w-full" :min="0" />
          </NFormItem>
          <NFormItem label="绑定窗口" path="bindWindowDays">
            <NInputNumber v-model:value="model.bindWindowDays" class="w-full" :min="1">
              <template #suffix>天</template>
            </NInputNumber>
          </NFormItem>
          <NFormItem label="邀请人每日上限" path="dailyRewardLimit">
            <NInputNumber v-model:value="model.dailyRewardLimit" class="w-full" :min="1">
              <template #suffix>次</template>
            </NInputNumber>
          </NFormItem>
          <NFormItem label="绑定IP每日上限" path="dailyIpRewardLimit">
            <NInputNumber v-model:value="model.dailyIpRewardLimit" class="w-full" :min="1">
              <template #suffix>次</template>
            </NInputNumber>
          </NFormItem>
          <NFormItem label="设备每日上限" path="dailyDeviceRewardLimit">
            <NInputNumber v-model:value="model.dailyDeviceRewardLimit" class="w-full" :min="1">
              <template #suffix>次</template>
            </NInputNumber>
          </NFormItem>
          <NFormItem label="支付账号每日上限" path="dailyPayerAccountLimit">
            <NInputNumber v-model:value="model.dailyPayerAccountLimit" class="w-full" :min="1">
              <template #suffix>次</template>
            </NInputNumber>
          </NFormItem>
          <NFormItem label="IP黑名单" path="blockedIps">
            <NInput
              v-model:value="model.blockedIps"
              type="textarea"
              :autosize="{ minRows: 3, maxRows: 6 }"
              placeholder="每行一个 IP，或用逗号分隔"
            />
          </NFormItem>
          <NFormItem label="用户ID黑名单" path="blockedUserIds">
            <NInput
              v-model:value="model.blockedUserIds"
              type="textarea"
              :autosize="{ minRows: 3, maxRows: 6 }"
              placeholder="邀请人或被邀请人用户ID，每行一个或用逗号分隔"
            />
          </NFormItem>
          <NFormItem label="手机号黑名单" path="blockedPhones">
            <NInput
              v-model:value="model.blockedPhones"
              type="textarea"
              :autosize="{ minRows: 3, maxRows: 6 }"
              placeholder="邀请人或被邀请人手机号，每行一个或用逗号分隔"
            />
          </NFormItem>
          <NFormItem label="设备黑名单" path="blockedDeviceFingerprints">
            <NInput
              v-model:value="model.blockedDeviceFingerprints"
              type="textarea"
              :autosize="{ minRows: 3, maxRows: 6 }"
              placeholder="设备指纹，每行一个或用逗号分隔"
            />
          </NFormItem>
          <NFormItem label="支付账号黑名单" path="blockedPayerAccounts">
            <NInput
              v-model:value="model.blockedPayerAccounts"
              type="textarea"
              :autosize="{ minRows: 3, maxRows: 6 }"
              placeholder="微信 openid、支付宝 buyer_id 或 buyer_logon_id，每行一个或用逗号分隔"
            />
          </NFormItem>
          <NFormItem label="同手机号拦截" path="blockSamePhone">
            <NSwitch v-model:value="model.blockSamePhone" />
          </NFormItem>
          <NFormItem label="同支付账号拦截" path="blockSamePayerAccount">
            <NSwitch v-model:value="model.blockSamePayerAccount" />
          </NFormItem>
          <NFormItem label="要求邀请人已付费" path="requireInviterPaidVipOrder">
            <NSwitch v-model:value="model.requireInviterPaidVipOrder" />
          </NFormItem>
          <NFormItem label="启用状态" path="enabled">
            <NSwitch v-model:value="model.enabled" />
          </NFormItem>
        </NForm>
        <template #footer>
          <NSpace justify="end">
            <NButton @click="editVisible = false">{{ $t('common.cancel') }}</NButton>
            <NButton type="primary" @click="submit">{{ $t('common.confirm') }}</NButton>
          </NSpace>
        </template>
      </NDrawerContent>
    </NDrawer>
  </div>
</template>
