<script setup lang="tsx">
import { ref } from 'vue';
import { useRoute } from 'vue-router';
import { NTag, type DataTableColumns } from 'naive-ui';
import {
  fetchCloseExpiredVIPOrders,
  fetchExportVIPOrders,
  fetchGetVIPOrderList,
  fetchReconcileVIPOrderPayments,
  fetchRefundVIPOrderPayment,
  fetchSyncVIPOrderRefund,
  fetchSyncVIPOrderPayment
} from '@/service/api';
import { useAuth } from '@/hooks/business/auth';
import { useAppStore } from '@/store/modules/app';
import { defaultTransform, useNaivePaginatedTable } from '@/hooks/common/table';
import { $t } from '@/locales';

defineOptions({ name: 'ManageVipOrder' });

const appStore = useAppStore();
const { hasButtonAuth } = useAuth();
const route = useRoute();

const statusOptions: CommonType.Option<Api.SystemManage.VIPOrderStatus>[] = [
  { label: '待支付', value: 'pending' },
  { label: '已支付', value: 'paid' },
  { label: '已关闭', value: 'closed' }
];

const refundStatusOptions: CommonType.Option<Api.SystemManage.VIPRefundStatus>[] = [
  { label: '无退款', value: 'none' },
  { label: '退款中', value: 'pending' },
  { label: '已退款', value: 'refunded' },
  { label: '退款失败', value: 'failed' }
];

const searchParams = ref<Api.SystemManage.VIPOrderSearchParams>({
  current: 1,
  size: 10,
  orderNo: queryString('orderNo'),
  userId: queryNumber('userId'),
  planId: queryNumber('planId'),
  payChannel: queryString('payChannel'),
  status: null,
  refundStatus: null
});
const exportLoading = ref(false);
const syncPaymentLoadingOrderNo = ref('');
const syncRefundLoadingOrderNo = ref('');
const refundVisible = ref(false);
const refundLoading = ref(false);
const refundOrder = ref<Api.SystemManage.VIPOrder | null>(null);
const refundModel = ref<Api.SystemManage.VIPOrderRefundParams>({
  reason: ''
});
const closeExpiredVisible = ref(false);
const closeExpiredLoading = ref(false);
const closeExpiredModel = ref<Api.SystemManage.VIPOrderCloseExpiredParams>({
  expireHours: 2
});
const reconcileVisible = ref(false);
const reconcileLoading = ref(false);
const reconcileModel = ref<Api.SystemManage.VIPOrderPaymentReconcileParams>({
  limit: 100,
  payChannel: null,
  before: null
});
const reconcileResult = ref<Api.SystemManage.VIPOrderPaymentReconcileResult | null>(null);
const reconcileColumns: DataTableColumns<Api.SystemManage.VIPOrderPaymentReconcileRecord> = [
  { key: 'orderNo', title: '订单号', minWidth: 190, ellipsis: { tooltip: true } },
  { key: 'userId', title: '用户ID', align: 'center', width: 90 },
  { key: 'payChannel', title: '渠道', align: 'center', width: 90 },
  {
    key: 'amountCents',
    title: '金额',
    align: 'center',
    width: 100,
    render: (row: Api.SystemManage.VIPOrderPaymentReconcileRecord) => `¥${(row.amountCents / 100).toFixed(2)}`
  },
  {
    key: 'status',
    title: '结果',
    align: 'center',
    width: 110,
    render: (row: Api.SystemManage.VIPOrderPaymentReconcileRecord) => {
      if (row.error) return <NTag type="error">失败</NTag>;
      if (row.applied) return <NTag type="success">已同步</NTag>;
      return <NTag type="warning">未支付</NTag>;
    }
  },
  {
    key: 'tradeStatus',
    title: '平台状态',
    minWidth: 120,
    render: (row: Api.SystemManage.VIPOrderPaymentReconcileRecord) => row.query?.tradeStatus || '-'
  },
  {
    key: 'message',
    title: '说明',
    minWidth: 240,
    ellipsis: { tooltip: true },
    render: (row: Api.SystemManage.VIPOrderPaymentReconcileRecord) =>
      row.error || [row.query?.transactionId, row.query?.payerAccount].filter(Boolean).join(' / ') || '-'
  }
];

const { columns, columnChecks, data, getData, getDataByPage, loading, mobilePagination } = useNaivePaginatedTable({
  api: () => fetchGetVIPOrderList(searchParams.value),
  transform: response => defaultTransform(response),
  onPaginationParamsChange: params => {
    searchParams.value.current = params.page;
    searchParams.value.size = params.pageSize;
  },
  columns: () => [
    { key: 'id', title: '订单ID', align: 'center', width: 90 },
    { key: 'orderNo', title: '订单号', minWidth: 220, ellipsis: { tooltip: true } },
    { key: 'userId', title: '用户ID', align: 'center', width: 90 },
    {
      key: 'plan',
      title: '套餐',
      minWidth: 140,
      render: row => row.plan?.name || row.planId
    },
    {
      key: 'amountCents',
      title: '金额',
      align: 'center',
      width: 110,
      render: row => `¥${(row.amountCents / 100).toFixed(2)}`
    },
    { key: 'payChannel', title: '支付渠道', align: 'center', width: 110 },
    {
      key: 'status',
      title: '状态',
      align: 'center',
      width: 100,
      render: row => <NTag type={orderStatusType(row.status)}>{orderStatusLabel(row.status)}</NTag>
    },
    {
      key: 'refundStatus',
      title: '退款',
      align: 'center',
      width: 100,
      render: row => <NTag type={refundStatusType(row.refundStatus)}>{refundStatusLabel(row.refundStatus)}</NTag>
    },
    {
      key: 'refundAmountCents',
      title: '退款金额',
      align: 'center',
      width: 110,
      render: row => (row.refundAmountCents ? `¥${(row.refundAmountCents / 100).toFixed(2)}` : '-')
    },
    { key: 'refundNo', title: '退款单号', minWidth: 190, ellipsis: { tooltip: true } },
    { key: 'transactionId', title: '交易号', minWidth: 220, ellipsis: { tooltip: true } },
    { key: 'payerAccount', title: '支付账号', minWidth: 180, ellipsis: { tooltip: true } },
    { key: 'paidAt', title: '支付时间', width: 180 },
    { key: 'refundedAt', title: '退款时间', width: 180 },
    { key: 'createdAt', title: '创建时间', width: 180 },
    {
      key: 'operate',
      title: '操作',
      align: 'center',
      fixed: 'right',
      width: 230,
      render: row => {
        const actions = [];
        if (row.status === 'pending' && hasButtonAuth('syncPayment')) {
          actions.push(
            <NPopconfirm onPositiveClick={() => syncOrderPayment(row.orderNo)}>
              {{
                trigger: () => (
                  <NButton size="small" type="primary" ghost loading={syncPaymentLoadingOrderNo.value === row.orderNo}>
                    同步支付
                  </NButton>
                ),
                default: () => '确认主动查询该订单支付状态？'
              }}
            </NPopconfirm>
          );
        }
        if (canRefundOrder(row)) {
          actions.push(
            <NButton size="small" type="warning" ghost onClick={() => openRefund(row)}>
              {row.refundStatus === 'failed' ? '重试退款' : '退款'}
            </NButton>
          );
        }
        if (canSyncRefund(row)) {
          actions.push(
            <NPopconfirm onPositiveClick={() => syncOrderRefund(row.orderNo)}>
              {{
                trigger: () => (
                  <NButton size="small" type="primary" ghost loading={syncRefundLoadingOrderNo.value === row.orderNo}>
                    同步退款
                  </NButton>
                ),
                default: () => '确认主动查询该订单退款状态？'
              }}
            </NPopconfirm>
          );
        }
        if (actions.length === 0) return <span class="text-#999">-</span>;
        return <NSpace size={6} justify="center">{actions}</NSpace>;
      }
    }
  ]
});

function resetSearch() {
  Object.assign(searchParams.value, {
    current: 1,
    size: searchParams.value.size || 10,
    orderNo: null,
    userId: null,
    planId: null,
    payChannel: null,
    status: null,
    refundStatus: null
  });
  getDataByPage();
}

function queryString(key: string) {
  const value = route.query[key];
  if (Array.isArray(value)) return value[0] || null;
  return value || null;
}

function queryNumber(key: string) {
  const value = queryString(key);
  if (!value) return null;
  const parsed = Number(value);
  return Number.isFinite(parsed) && parsed > 0 ? parsed : null;
}

function vipOrderExportParams(): Api.SystemManage.VIPOrderExportParams {
  return {
    orderNo: searchParams.value.orderNo,
    userId: searchParams.value.userId,
    planId: searchParams.value.planId,
    payChannel: searchParams.value.payChannel,
    status: searchParams.value.status,
    refundStatus: searchParams.value.refundStatus
  };
}

async function exportVIPOrders() {
  exportLoading.value = true;
  try {
    const { error, data: blob } = await fetchExportVIPOrders(vipOrderExportParams());
    if (error || !blob) return;
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = `vip-orders-${new Date().toISOString().replace(/[-:T]/g, '').slice(0, 14)}.csv`;
    document.body.append(link);
    link.click();
    link.remove();
    URL.revokeObjectURL(url);
    window.$message?.success('VIP订单导出已开始');
  } finally {
    exportLoading.value = false;
  }
}

function openCloseExpired() {
  closeExpiredModel.value.expireHours = 2;
  closeExpiredVisible.value = true;
}

async function closeExpiredOrders() {
  closeExpiredLoading.value = true;
  try {
    const { error, data: result } = await fetchCloseExpiredVIPOrders(closeExpiredModel.value);
    if (error || !result) return;
    window.$message?.success(`已关闭 ${result.closed} 个超时订单`);
    closeExpiredVisible.value = false;
    getDataByPage();
  } finally {
    closeExpiredLoading.value = false;
  }
}

async function syncOrderPayment(orderNo: string) {
  syncPaymentLoadingOrderNo.value = orderNo;
  try {
    const { error, data: result } = await fetchSyncVIPOrderPayment(orderNo);
    if (error || !result) return;
    if (result.applied) {
      window.$message?.success('支付状态已同步，会员权益已开通');
    } else if (result.query) {
      window.$message?.info(`支付状态：${result.query.tradeStatus || '未支付'}`);
    } else {
      window.$message?.info('订单无需同步');
    }
    getDataByPage();
  } finally {
    syncPaymentLoadingOrderNo.value = '';
  }
}

function canRefundOrder(row: Api.SystemManage.VIPOrder) {
  return Boolean(row.status === 'paid' && row.refundStatus !== 'refunded' && hasButtonAuth('refund'));
}

function canSyncRefund(row: Api.SystemManage.VIPOrder) {
  return Boolean(row.refundNo && row.refundStatus !== 'none' && hasButtonAuth('syncRefund'));
}

function openRefund(row: Api.SystemManage.VIPOrder) {
  refundOrder.value = row;
  refundModel.value = {
    reason: ''
  };
  refundVisible.value = true;
}

async function submitRefund() {
  const orderNo = refundOrder.value?.orderNo;
  const reason = refundModel.value.reason.trim();
  if (!orderNo) return;
  if (!reason) {
    window.$message?.warning('退款原因不能为空');
    return;
  }
  refundLoading.value = true;
  try {
    const { error, data: result } = await fetchRefundVIPOrderPayment(orderNo, { reason });
    if (error || !result) return;
    const label = refundStatusLabel(result.order.refundStatus);
    window.$message?.success(`退款请求已提交：${label}`);
    refundVisible.value = false;
    await getDataByPage();
  } finally {
    refundLoading.value = false;
  }
}

async function syncOrderRefund(orderNo: string) {
  syncRefundLoadingOrderNo.value = orderNo;
  try {
    const { error, data: result } = await fetchSyncVIPOrderRefund(orderNo);
    if (error || !result) return;
    const status = refundStatusLabel(result.order.refundStatus);
    if (result.applied) {
      window.$message?.success(`退款状态已同步：${status}`);
    } else {
      window.$message?.info(`退款状态：${status}`);
    }
    await getDataByPage();
  } finally {
    syncRefundLoadingOrderNo.value = '';
  }
}

function openReconcilePayments() {
  reconcileModel.value = {
    limit: 100,
    payChannel: searchParams.value.payChannel,
    before: null
  };
  reconcileResult.value = null;
  reconcileVisible.value = true;
}

async function reconcilePayments() {
  reconcileLoading.value = true;
  try {
    const { error, data: result } = await fetchReconcileVIPOrderPayments({
      limit: reconcileModel.value.limit || 100,
      payChannel: reconcileModel.value.payChannel || null,
      before: reconcileModel.value.before || null
    });
    if (error || !result) return;
    reconcileResult.value = result;
    window.$message?.success(`已检查 ${result.checked} 个待支付订单，同步 ${result.applied} 个`);
    getDataByPage();
  } finally {
    reconcileLoading.value = false;
  }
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

function refundStatusLabel(status: Api.SystemManage.VIPRefundStatus) {
  const map: Record<string, string> = {
    none: '无退款',
    pending: '退款中',
    refunded: '已退款',
    failed: '退款失败'
  };
  return map[status] || status || '无退款';
}

function refundStatusType(status: Api.SystemManage.VIPRefundStatus): NaiveUI.ThemeColor {
  const map: Record<string, NaiveUI.ThemeColor> = {
    none: 'default',
    pending: 'warning',
    refunded: 'success',
    failed: 'error'
  };
  return map[status] || 'default';
}
</script>

<template>
  <div class="min-h-500px flex-col-stretch gap-16px overflow-hidden lt-sm:overflow-auto">
    <NCard :bordered="false" size="small" class="card-wrapper">
      <NCollapse>
        <NCollapseItem title="搜索" name="vip-order-search">
          <NForm :model="searchParams" label-placement="left" :label-width="82">
            <NGrid responsive="screen" item-responsive>
              <NFormItemGi span="24 s:12 m:6" label="订单号" class="pr-24px">
                <NInput v-model:value="searchParams.orderNo" placeholder="请输入订单号" />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="用户ID" class="pr-24px">
                <NInputNumber v-model:value="searchParams.userId" class="w-full" :min="0" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="套餐ID" class="pr-24px">
                <NInputNumber v-model:value="searchParams.planId" class="w-full" :min="0" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="状态" class="pr-24px">
                <NSelect v-model:value="searchParams.status" :options="statusOptions" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 s:12 m:6" label="退款状态" class="pr-24px">
                <NSelect v-model:value="searchParams.refundStatus" :options="refundStatusOptions" clearable />
              </NFormItemGi>
              <NFormItemGi span="24 m:12" class="pr-24px">
                <NSpace class="w-full" justify="end">
                  <NButton @click="resetSearch">{{ $t('common.reset') }}</NButton>
                  <NButton type="primary" ghost @click="getDataByPage()">{{ $t('common.search') }}</NButton>
                </NSpace>
              </NFormItemGi>
            </NGrid>
          </NForm>
        </NCollapseItem>
      </NCollapse>
    </NCard>

    <NCard title="VIP订单列表" :bordered="false" size="small" class="card-wrapper sm:flex-1-hidden">
      <template #header-extra>
        <TableHeaderOperation v-model:columns="columnChecks" :loading="loading" @refresh="getData">
          <template #prefix>
            <NSpace size="small">
              <NButton
                v-if="hasButtonAuth('reconcilePayment')"
                size="small"
                type="primary"
                ghost
                @click="openReconcilePayments"
              >
                <template #icon>
                  <icon-carbon-activity class="text-icon" />
                </template>
                批量对账
              </NButton>
              <NButton v-if="hasButtonAuth('closeExpired')" size="small" type="warning" ghost @click="openCloseExpired">
                <template #icon>
                  <icon-carbon-time class="text-icon" />
                </template>
                关闭超时订单
              </NButton>
              <NButton
                v-if="hasButtonAuth('export')"
                size="small"
                type="primary"
                ghost
                :loading="exportLoading"
                @click="exportVIPOrders"
              >
                <template #icon>
                  <icon-carbon-download class="text-icon" />
                </template>
                导出
              </NButton>
            </NSpace>
          </template>
          <template #default></template>
        </TableHeaderOperation>
      </template>
      <NDataTable
        :columns="columns"
        :data="data"
        size="small"
        :flex-height="!appStore.isMobile"
        :scroll-x="2300"
        :loading="loading"
        remote
        :row-key="row => row.id"
        :pagination="mobilePagination"
        class="sm:h-full"
      />
    </NCard>

    <NDrawer v-model:show="closeExpiredVisible" :width="420">
      <NDrawerContent title="关闭超时订单" closable>
        <NForm label-placement="left" :label-width="104">
          <NFormItem label="超时小时数">
            <NInputNumber v-model:value="closeExpiredModel.expireHours" class="w-full" :min="1" :precision="0" />
          </NFormItem>
          <NAlert type="warning" :show-icon="false">仅关闭超过该小时数仍处于待支付状态的 VIP 订单。</NAlert>
        </NForm>
        <template #footer>
          <NSpace justify="end">
            <NButton @click="closeExpiredVisible = false">取消</NButton>
            <NPopconfirm @positive-click="closeExpiredOrders">
              <template #trigger>
                <NButton type="warning" :loading="closeExpiredLoading">确认关闭</NButton>
              </template>
              确认关闭超时待支付订单？
            </NPopconfirm>
          </NSpace>
        </template>
      </NDrawerContent>
    </NDrawer>

    <NDrawer v-model:show="refundVisible" :width="460">
      <NDrawerContent title="VIP订单退款" closable>
        <NForm label-placement="left" :label-width="92">
          <NFormItem label="订单号">
            <NInput :value="refundOrder?.orderNo || '-'" readonly />
          </NFormItem>
          <NFormItem label="支付金额">
            <NInput :value="refundOrder ? `¥${(refundOrder.amountCents / 100).toFixed(2)}` : '-'" readonly />
          </NFormItem>
          <NFormItem label="退款状态">
            <NTag :type="refundStatusType(refundOrder?.refundStatus || 'none')">
              {{ refundStatusLabel(refundOrder?.refundStatus || 'none') }}
            </NTag>
          </NFormItem>
          <NFormItem v-if="refundOrder?.refundNo" label="退款单号">
            <NInput :value="refundOrder.refundNo" readonly />
          </NFormItem>
          <NFormItem label="退款原因">
            <NInput
              v-model:value="refundModel.reason"
              type="textarea"
              placeholder="填写重复支付、客服确认、商户平台异常补退等原因"
              :maxlength="120"
              show-count
            />
          </NFormItem>
          <NAlert type="warning" :show-icon="false">
            此操作仅发起原路支付退款并记录退款状态，不会自动回收会员权益或扣回赠送算力。
          </NAlert>
        </NForm>
        <template #footer>
          <NSpace justify="end">
            <NButton @click="refundVisible = false">取消</NButton>
            <NPopconfirm @positive-click="submitRefund">
              <template #trigger>
                <NButton type="warning" :loading="refundLoading">确认退款</NButton>
              </template>
              确认向支付平台发起该订单全额退款？
            </NPopconfirm>
          </NSpace>
        </template>
      </NDrawerContent>
    </NDrawer>

    <NDrawer v-model:show="reconcileVisible" :width="720">
      <NDrawerContent title="批量支付对账" closable>
        <NSpace vertical :size="16">
          <NForm :model="reconcileModel" label-placement="left" :label-width="104">
            <NGrid responsive="screen" item-responsive>
              <NFormItemGi span="24 m:8" label="扫描数量">
                <NInputNumber v-model:value="reconcileModel.limit" class="w-full" :min="1" :max="500" :precision="0" />
              </NFormItemGi>
              <NFormItemGi span="24 m:8" label="支付渠道">
                <NInput v-model:value="reconcileModel.payChannel" clearable placeholder="留空扫描全部渠道" />
              </NFormItemGi>
              <NFormItemGi span="24 m:8" label="截止时间">
                <NDatePicker
                  v-model:formatted-value="reconcileModel.before"
                  class="w-full"
                  type="datetime"
                  clearable
                  value-format="yyyy-MM-dd'T'HH:mm:ssXXX"
                />
              </NFormItemGi>
            </NGrid>
            <NAlert type="info" :show-icon="false">
              仅扫描待支付订单，逐单调用支付渠道查询接口；已支付结果会开通会员并赠送算力，单笔失败不会中断整批。
            </NAlert>
          </NForm>

          <NCard v-if="reconcileResult" size="small" :bordered="false" embedded>
            <NGrid responsive="screen" item-responsive>
              <NFormItemGi span="12 m:6" label="已检查">{{ reconcileResult.checked }}</NFormItemGi>
              <NFormItemGi span="12 m:6" label="已同步">{{ reconcileResult.applied }}</NFormItemGi>
              <NFormItemGi span="12 m:6" label="未支付">{{ reconcileResult.unpaid }}</NFormItemGi>
              <NFormItemGi span="12 m:6" label="失败">{{ reconcileResult.failed }}</NFormItemGi>
            </NGrid>
          </NCard>

          <NDataTable
            v-if="reconcileResult"
            :columns="reconcileColumns"
            :data="reconcileResult.records"
            size="small"
            :scroll-x="960"
            :pagination="{ pageSize: 8 }"
          />
        </NSpace>
        <template #footer>
          <NSpace justify="end">
            <NButton @click="reconcileVisible = false">关闭</NButton>
            <NPopconfirm @positive-click="reconcilePayments">
              <template #trigger>
                <NButton type="primary" :loading="reconcileLoading">开始对账</NButton>
              </template>
              确认批量查询待支付订单？
            </NPopconfirm>
          </NSpace>
        </template>
      </NDrawerContent>
    </NDrawer>
  </div>
</template>
