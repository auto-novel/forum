<script setup lang="ts">
import { XPage } from '@novelia/web-kit';
import AdminAlert from '@/components/AdminAlert.vue';
import { computed, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';

import {
  useForumApi,
  type Report,
  type ReportStatusFilter,
  type ReportTargetTypeFilter,
} from '@/api';

import ReportFilters from './ReportFilters.vue';
import ReportList from './ReportList.vue';

const PAGE_SIZE = 20;
const api = useForumApi();
const route = useRoute();
const router = useRouter();
const statusInput = ref<ReportStatusFilter | ''>('0');
const targetTypeInput = ref<ReportTargetTypeFilter>('');
const targetIdInput = ref('');
const activeStatus = ref<ReportStatusFilter | ''>('0');
const activeTargetType = ref<ReportTargetTypeFilter>('');
const activeTargetId = ref<number>();
const hasFilters = computed(() =>
  Boolean(activeStatus.value || activeTargetType.value || activeTargetId.value),
);
const reports = ref<Report[]>([]);
const total = ref(0);
const page = ref(1);
const loading = ref(false);
const actionSaving = ref(false);
const errorMessage = ref('');
const successMessage = ref('');
const actionErrorMessage = ref('');
const actionsDisabled = computed(() => actionSaving.value);
let requestId = 0;

async function loadReports() {
  const currentRequestId = ++requestId;
  loading.value = true;
  errorMessage.value = '';
  try {
    const result = await api.getReports({
      page: page.value,
      pageSize: PAGE_SIZE,
      status: activeStatus.value || undefined,
      targetType: activeTargetType.value || undefined,
      targetId: activeTargetId.value,
    });
    if (currentRequestId !== requestId) return;
    if (result.total > 0 && page.value > Math.ceil(result.total / PAGE_SIZE)) {
      page.value = Math.ceil(result.total / PAGE_SIZE);
      await loadReports();
      return;
    }
    reports.value = result.items;
    total.value = result.total;
  } catch (error) {
    if (currentRequestId !== requestId) return;
    reports.value = [];
    total.value = 0;
    errorMessage.value = error instanceof Error ? error.message : String(error);
  } finally {
    if (currentRequestId === requestId) loading.value = false;
  }
}

function search() {
  const query = {
    status: statusInput.value || undefined,
    target_type: targetTypeInput.value || undefined,
    target_id: targetIdInput.value.trim() || undefined,
  };
  if (
    ['status', 'target_type', 'target_id'].every(
      (key) => route.query[key] === query[key as keyof typeof query],
    )
  ) {
    page.value = 1;
    void loadReports();
  } else {
    void router.replace({ query });
  }
}

function resetFilters() {
  statusInput.value = '';
  targetTypeInput.value = '';
  targetIdInput.value = '';
  search();
}

function changePage(nextPage: number) {
  page.value = nextPage;
  void loadReports();
}

async function resolveReport(report: Report, status: 1 | 2) {
  if (actionSaving.value) return;
  actionSaving.value = true;
  actionErrorMessage.value = '';
  successMessage.value = '';
  try {
    await api.setReportStatus(report.id, status);
    successMessage.value =
      status === 1
        ? `举报 #${report.id} 已标记处理`
        : `举报 #${report.id} 已驳回`;
    await loadReports();
  } catch (error) {
    actionErrorMessage.value =
      error instanceof Error ? error.message : String(error);
  } finally {
    actionSaving.value = false;
  }
}

watch(
  () => route.query,
  (query) => {
    const text = (value: unknown) => (typeof value === 'string' ? value : '');
    const status = text(query.status);
    activeStatus.value = statusInput.value =
      status === '0' || status === '1' || status === '2' ? status : '0';
    const targetType = text(query.target_type);
    activeTargetType.value = targetTypeInput.value =
      targetType === '0' || targetType === '1' ? targetType : '';
    const targetIdText = text(query.target_id).trim();
    const parsedTargetId = /^\d+$/.test(targetIdText)
      ? Number(targetIdText)
      : 0;
    activeTargetId.value = parsedTargetId > 0 ? parsedTargetId : undefined;
    targetIdInput.value = parsedTargetId > 0 ? targetIdText : '';
    page.value = 1;
    void loadReports();
  },
  { immediate: true },
);
</script>

<template>
  <XPage>
    <UPageHeader title="举报处理" />
    <div class="flex flex-col gap-4">
      <ReportFilters
        v-model:status="statusInput"
        v-model:target-type="targetTypeInput"
        v-model:target-id="targetIdInput"
        @search="search"
      />

      <AdminAlert
        v-if="successMessage"
        type="success"
        closable
        @close="successMessage = ''"
      >
        {{ successMessage }}
      </AdminAlert>
      <AdminAlert v-if="errorMessage" type="error" title="举报加载失败">
        <div class="flex flex-col items-start gap-2">
          <p>{{ errorMessage }}</p>
          <UButton
            size="lg"
            color="neutral"
            variant="outline"
            @click="loadReports"
          >
            重新加载
          </UButton>
        </div>
      </AdminAlert>

      <AdminAlert
        v-if="actionErrorMessage"
        type="error"
        closable
        @close="actionErrorMessage = ''"
      >
        {{ actionErrorMessage }}
      </AdminAlert>

      <ReportList
        v-if="!errorMessage"
        :reports="reports"
        :loading="loading"
        :total="total"
        :page="page"
        :page-size="PAGE_SIZE"
        :target-type="activeTargetType"
        :has-filters="hasFilters"
        :actions-disabled="actionsDisabled"
        @update-page="changePage"
        @resolve="resolveReport"
        @reset-filters="resetFilters"
      />
    </div>
  </XPage>
</template>
