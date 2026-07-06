<script setup lang="tsx">
import { computed, onMounted, ref } from 'vue';
import { NButton, NEmpty, NTag } from 'naive-ui';
import { fetchAdjustAppUserPoints, fetchExportAppUserPointsLedgers, fetchGetAppUserDetail } from '@/service/api';
import { useAuth } from '@/hooks/business/auth';
import { useRouterPush } from '@/hooks/common/router';

defineOptions({ name: 'ManageUserDetail' });

interface Props {
  id: string;
}

const { id } = defineProps<Props>();
const { routerBack } = useRouterPush();
const { hasButtonAuth } = useAuth();

const loading = ref(false);
const adjustVisible = ref(false);
const adjustLoading = ref(false);
const ledgerExportLoading = ref(false);
const detail = ref<Api.SystemManage.AppUserDetail | null>(null);
const adjustModel = ref<Api.SystemManage.AppUserPointsAdjustParams>({
  direction: 'credit',
  amount: 10,
  remark: ''
});

const adjustDirectionOptions: CommonType.Option<Api.SystemManage.AppUserPointsAdjustDirection>[] = [
  { label: '增加算力', value: 'credit' },
  { label: '扣减算力', value: 'debit' }
];

const canAdjustPoints = computed(() => hasButtonAuth('pointsAdjust'));
const canExportPointsLedgers = computed(() => hasButtonAuth('export'));

const stats = computed(() => {
  const data = detail.value?.stats;
  if (!data) return [];
  return [
    { key: 'points', label: '算力余额', value: detail.value?.points.balance || 0, suffix: '' },
    { key: 'assets', label: '作品', value: data.assets, suffix: '个' },
    { key: 'favorites', label: '收藏', value: data.favorites, suffix: '个' },
    { key: 'tasks', label: 'AI任务', value: data.tasks, suffix: '个' },
    { key: 'paidOrders', label: '已支付订单', value: data.paidOrders, suffix: '笔' },
    { key: 'revenue', label: '累计支付', value: formatMoney(data.revenueCents), suffix: '' }
  ];
});

const ledgerColumns: NaiveUI.TableColumn<Api.SystemManage.UserPointsLedger>[] = [
  { key: 'id', title: '流水ID', align: 'center', width: 90 },
  { key: 'bizType', title: '业务类型', width: 130 },
  { key: 'bizId', title: '业务ID', width: 140, ellipsis: { tooltip: true } },
  {
    key: 'changeAmount',
    title: '变动',
    align: 'center',
    width: 100,
    render: (row: Api.SystemManage.UserPointsLedger) => (
      <NTag type={row.changeAmount >= 0 ? 'success' : 'error'}>{row.changeAmount >= 0 ? `+${row.changeAmount}` : row.changeAmount}</NTag>
    )
  },
  { key: 'balanceAfter', title: '变动后', align: 'center', width: 100 },
  { key: 'remark', title: '备注', minWidth: 180, ellipsis: { tooltip: true } },
  { key: 'createdAt', title: '创建时间', width: 180 }
];

const orderColumns: NaiveUI.TableColumn<Api.SystemManage.VIPOrder>[] = [
  { key: 'orderNo', title: '订单号', minWidth: 180, ellipsis: { tooltip: true } },
  { key: 'plan', title: '套餐', minWidth: 120, render: (row: Api.SystemManage.VIPOrder) => row.plan?.name || row.planId },
  { key: 'amountCents', title: '金额', align: 'center', width: 100, render: (row: Api.SystemManage.VIPOrder) => formatMoney(row.amountCents) },
  { key: 'payChannel', title: '渠道', align: 'center', width: 90 },
  {
    key: 'status',
    title: '状态',
    align: 'center',
    width: 90,
    render: (row: Api.SystemManage.VIPOrder) => <NTag type={orderStatusType(row.status)}>{orderStatusLabel(row.status)}</NTag>
  },
  { key: 'paidAt', title: '支付时间', width: 180 },
  { key: 'createdAt', title: '创建时间', width: 180 }
];

const taskColumns: NaiveUI.TableColumn<Api.SystemManage.AITask>[] = [
  { key: 'id', title: '任务ID', align: 'center', width: 90 },
  { key: 'taskType', title: '类型', align: 'center', width: 120 },
  { key: 'providerId', title: '渠道', align: 'center', width: 90 },
  {
    key: 'status',
    title: '状态',
    align: 'center',
    width: 100,
    render: (row: Api.SystemManage.AITask) => <NTag type={taskStatusType(row.status)}>{taskStatusLabel(row.status)}</NTag>
  },
  { key: 'costPoints', title: '扣算力', align: 'center', width: 90 },
  { key: 'resultUrl', title: '结果', minWidth: 220, ellipsis: { tooltip: true } },
  { key: 'errorMsg', title: '错误', minWidth: 180, ellipsis: { tooltip: true } },
  { key: 'createdAt', title: '创建时间', width: 180 }
];

const assetColumns: NaiveUI.TableColumn<Api.SystemManage.Asset>[] = [
  { key: 'id', title: '作品ID', align: 'center', width: 90 },
  { key: 'assetType', title: '类型', align: 'center', width: 90 },
  { key: 'title', title: '标题', minWidth: 160, ellipsis: { tooltip: true } },
  { key: 'sourceType', title: '来源', align: 'center', width: 100, render: (row: Api.SystemManage.Asset) => sourceLabel(row.sourceType) },
  { key: 'sourceId', title: '来源ID', align: 'center', width: 90 },
  { key: 'url', title: '地址', minWidth: 240, ellipsis: { tooltip: true } },
  { key: 'createdAt', title: '创建时间', width: 180 }
];

onMounted(fetchDetail);

async function fetchDetail() {
  const userId = Number(id);
  if (!userId) return;
  loading.value = true;
  try {
    const { error, data } = await fetchGetAppUserDetail(userId);
    if (!error) {
      detail.value = data;
    }
  } finally {
    loading.value = false;
  }
}

function openAdjustPoints(direction: Api.SystemManage.AppUserPointsAdjustDirection) {
  adjustModel.value = {
    direction,
    amount: 10,
    remark: ''
  };
  adjustVisible.value = true;
}

async function submitAdjustPoints() {
  if (!detail.value) return;
  const amount = Number(adjustModel.value.amount);
  const remark = adjustModel.value.remark.trim();
  if (!amount || amount <= 0) {
    window.$message?.warning('调整算力必须大于0');
    return;
  }
  if (!remark) {
    window.$message?.warning('调整原因不能为空');
    return;
  }
  adjustLoading.value = true;
  try {
    const { error } = await fetchAdjustAppUserPoints(detail.value.user.id, {
      direction: adjustModel.value.direction,
      amount,
      remark
    });
    if (!error) {
      window.$message?.success('算力已调整');
      adjustVisible.value = false;
      await fetchDetail();
    }
  } finally {
    adjustLoading.value = false;
  }
}

async function exportPointsLedgers() {
  if (!detail.value) return;
  ledgerExportLoading.value = true;
  try {
    const { error, data: blob } = await fetchExportAppUserPointsLedgers(detail.value.user.id);
    if (error || !blob) return;
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = `app-user-${detail.value.user.id}-points-ledgers-${new Date().toISOString().replace(/[-:T]/g, '').slice(0, 14)}.csv`;
    document.body.append(link);
    link.click();
    link.remove();
    URL.revokeObjectURL(url);
    window.$message?.success('算力流水导出已开始');
  } finally {
    ledgerExportLoading.value = false;
  }
}

function formatMoney(cents = 0) {
  return `¥${(cents / 100).toFixed(2)}`;
}

function orderStatusLabel(status: Api.SystemManage.VIPOrderStatus) {
  const map: Record<Api.SystemManage.VIPOrderStatus, string> = {
    pending: '待支付',
    paid: '已支付',
    closed: '已关闭'
  };
  return map[status] || status;
}

function orderStatusType(status: Api.SystemManage.VIPOrderStatus): NaiveUI.ThemeColor {
  const map: Record<Api.SystemManage.VIPOrderStatus, NaiveUI.ThemeColor> = {
    pending: 'warning',
    paid: 'success',
    closed: 'default'
  };
  return map[status] || 'default';
}

function taskStatusLabel(status: Api.SystemManage.AITaskStatus) {
  const map: Record<Api.SystemManage.AITaskStatus, string> = {
    pending: '排队中',
    processing: '处理中',
    succeeded: '成功',
    failed: '失败',
    canceled: '已取消'
  };
  return map[status] || status;
}

function taskStatusType(status: Api.SystemManage.AITaskStatus): NaiveUI.ThemeColor {
  const map: Record<Api.SystemManage.AITaskStatus, NaiveUI.ThemeColor> = {
    pending: 'default',
    processing: 'info',
    succeeded: 'success',
    failed: 'error',
    canceled: 'warning'
  };
  return map[status] || 'default';
}

function sourceLabel(sourceType: string) {
  const map: Record<string, string> = {
    ai_task: 'AI任务',
    ai_task_suite: 'AI套图',
    upload: '用户上传'
  };
  return map[sourceType] || sourceType;
}
</script>

<template>
  <NSpin :show="loading">
    <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
      <NCard :bordered="false" size="small" class="card-wrapper">
        <template #header>
          <NSpace align="center" justify="space-between" class="w-full">
            <span>C端用户详情</span>
            <NButton size="small" @click="routerBack">返回</NButton>
          </NSpace>
        </template>

        <template v-if="detail">
          <NGrid :x-gap="16" :y-gap="16" cols="24" responsive="screen" item-responsive>
            <NGi span="24 m:10">
              <NDescriptions :column="1" label-placement="left" bordered size="small">
                <NDescriptionsItem label="用户ID">{{ detail.user.id }}</NDescriptionsItem>
                <NDescriptionsItem label="昵称">{{ detail.user.nickname || '-' }}</NDescriptionsItem>
                <NDescriptionsItem label="手机号">{{ detail.user.phone || '-' }}</NDescriptionsItem>
                <NDescriptionsItem label="OpenID">{{ detail.user.openid || '-' }}</NDescriptionsItem>
                <NDescriptionsItem label="UnionID">{{ detail.user.unionid || '-' }}</NDescriptionsItem>
                <NDescriptionsItem label="状态">
                  <NTag :type="detail.user.status === '1' ? 'success' : 'warning'">
                    {{ detail.user.status === '1' ? '启用' : '禁用' }}
                  </NTag>
                </NDescriptionsItem>
                <NDescriptionsItem label="最近登录">{{ detail.user.lastLoginAt || '-' }}</NDescriptionsItem>
                <NDescriptionsItem label="创建时间">{{ detail.user.createdAt }}</NDescriptionsItem>
              </NDescriptions>
            </NGi>

            <NGi span="24 m:14">
              <div class="stat-grid">
                <div v-for="item in stats" :key="item.key" class="stat-cell">
                  <span class="stat-label">{{ item.label }}</span>
                  <span class="stat-value">{{ item.value }}{{ item.suffix }}</span>
                </div>
              </div>
            </NGi>
          </NGrid>
        </template>
        <NEmpty v-else description="暂无用户详情" />
      </NCard>

      <NGrid v-if="detail" :x-gap="16" :y-gap="16" cols="24" responsive="screen" item-responsive>
        <NGi span="24 m:12">
          <NCard title="会员状态" :bordered="false" size="small" class="card-wrapper">
            <NDescriptions v-if="detail.membership" :column="1" label-placement="left" bordered size="small">
              <NDescriptionsItem label="会员等级">{{ detail.membership.level }}</NDescriptionsItem>
              <NDescriptionsItem label="来源套餐">
                {{ detail.membership.plan?.name || detail.membership.planId }}
              </NDescriptionsItem>
              <NDescriptionsItem label="状态">
                <NTag :type="detail.membership.status === 'active' ? 'success' : 'default'">
                  {{ detail.membership.status === 'active' ? '有效' : '已过期' }}
                </NTag>
              </NDescriptionsItem>
              <NDescriptionsItem label="开始时间">{{ detail.membership.startedAt }}</NDescriptionsItem>
              <NDescriptionsItem label="到期时间">{{ detail.membership.expireAt }}</NDescriptionsItem>
            </NDescriptions>
            <NEmpty v-else description="暂无会员权益" />
          </NCard>
        </NGi>

        <NGi span="24 m:12">
          <NCard title="算力账户" :bordered="false" size="small" class="card-wrapper">
            <template #header-extra>
              <NSpace v-if="canAdjustPoints" size="small">
                <NButton size="small" type="primary" ghost @click="openAdjustPoints('credit')">增加</NButton>
                <NButton size="small" type="warning" ghost @click="openAdjustPoints('debit')">扣减</NButton>
              </NSpace>
            </template>
            <NDescriptions :column="1" label-placement="left" bordered size="small">
              <NDescriptionsItem label="余额">{{ detail.points.balance }}</NDescriptionsItem>
              <NDescriptionsItem label="冻结">{{ detail.points.frozen }}</NDescriptionsItem>
              <NDescriptionsItem label="成功任务">{{ detail.stats.succeededTasks }}</NDescriptionsItem>
              <NDescriptionsItem label="失败任务">{{ detail.stats.failedTasks }}</NDescriptionsItem>
              <NDescriptionsItem label="快照时间">{{ detail.generatedAt }}</NDescriptionsItem>
            </NDescriptions>
          </NCard>
        </NGi>
      </NGrid>

      <NCard v-if="detail" title="最近算力流水" :bordered="false" size="small" class="card-wrapper">
        <template #header-extra>
          <NButton
            v-if="canExportPointsLedgers"
            size="small"
            type="primary"
            ghost
            :loading="ledgerExportLoading"
            @click="exportPointsLedgers"
          >
            <template #icon>
              <icon-carbon-download class="text-icon" />
            </template>
            导出
          </NButton>
        </template>
        <NDataTable
          :columns="ledgerColumns"
          :data="detail.recentLedgers"
          size="small"
          :pagination="false"
          :scroll-x="920"
        />
      </NCard>

      <NCard v-if="detail" title="最近订单" :bordered="false" size="small" class="card-wrapper">
        <NDataTable
          :columns="orderColumns"
          :data="detail.recentOrders"
          size="small"
          :pagination="false"
          :scroll-x="1050"
        />
      </NCard>

      <NCard v-if="detail" title="最近AI任务" :bordered="false" size="small" class="card-wrapper">
        <NDataTable
          :columns="taskColumns"
          :data="detail.recentTasks"
          size="small"
          :pagination="false"
          :scroll-x="1150"
        />
      </NCard>

      <NCard v-if="detail" title="最近作品" :bordered="false" size="small" class="card-wrapper">
        <NDataTable
          :columns="assetColumns"
          :data="detail.recentAssets"
          size="small"
          :pagination="false"
          :scroll-x="1050"
        />
      </NCard>

      <NDrawer v-model:show="adjustVisible" :width="420">
        <NDrawerContent title="调整算力" closable>
          <NForm :model="adjustModel" label-placement="left" :label-width="82">
            <NFormItem label="调整方向">
              <NRadioGroup v-model:value="adjustModel.direction">
                <NSpace>
                  <NRadioButton
                    v-for="item in adjustDirectionOptions"
                    :key="item.value"
                    :value="item.value"
                    :label="item.label"
                  />
                </NSpace>
              </NRadioGroup>
            </NFormItem>
            <NFormItem label="数量">
              <NInputNumber v-model:value="adjustModel.amount" class="w-full" :min="1" :precision="0" />
            </NFormItem>
            <NFormItem label="原因">
              <NInput
                v-model:value="adjustModel.remark"
                type="textarea"
                placeholder="填写客服补偿、活动补发、误发扣回等原因"
                :maxlength="120"
                show-count
              />
            </NFormItem>
          </NForm>
          <template #footer>
            <NSpace justify="end">
              <NButton @click="adjustVisible = false">取消</NButton>
              <NButton type="primary" :loading="adjustLoading" @click="submitAdjustPoints">确认调整</NButton>
            </NSpace>
          </template>
        </NDrawerContent>
      </NDrawer>
    </div>
  </NSpin>
</template>

<style scoped>
.stat-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}

.stat-cell {
  min-height: 78px;
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: 8px;
  padding: 14px 16px;
  border: 1px solid var(--n-border-color);
  border-radius: 8px;
}

.stat-label {
  color: var(--text-color-3);
  font-size: 13px;
}

.stat-value {
  color: var(--text-color-1);
  font-size: 22px;
  font-weight: 700;
}

@media (max-width: 768px) {
  .stat-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
