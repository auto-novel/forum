<script setup lang="ts">
import { XPagination } from '@novelia/web-kit';
import { computed, useTemplateRef } from 'vue';

import AdminSpinner from '@/components/AdminSpinner.vue';
import type { Report, ReportTargetTypeFilter } from '@/api';

import ReportListItem from './ReportListItem.vue';

const props = defineProps<{
  reports: Report[];
  loading: boolean;
  total: number;
  page: number;
  pageSize: number;
  targetType: ReportTargetTypeFilter;
  hasFilters: boolean;
  actionsDisabled: boolean;
}>();

const paginationScope = useTemplateRef<HTMLElement>('paginationScope');

const emit = defineEmits<{
  updatePage: [page: number];
  resolve: [report: Report, status: 1 | 2];
  resetFilters: [];
}>();

const pageCount = computed(() =>
  Math.max(1, Math.ceil(props.total / props.pageSize)),
);
</script>

<template>
  <div
    ref="paginationScope"
    tabindex="0"
    aria-label="举报列表"
    class="flex flex-col gap-3"
  >
    <div class="flex min-h-7 items-center justify-between gap-3">
      <span class="text-muted">
        {{
          targetType === '0' ? '帖子' : targetType === '1' ? '评论' : '全部对象'
        }}
        · 最新举报优先
      </span>
      <span
        class="shrink-0 rounded bg-warning/10 px-2 py-0.5 text-xs text-warning"
      >
        {{ total }} 条举报
      </span>
    </div>

    <section class="rounded border-y border-default bg-surface">
      <div v-if="loading && !reports.length" class="px-2.5 md:px-4">
        <div
          v-for="index in 5"
          :key="index"
          class="border-t border-default py-[18px] first:border-t-0"
        >
          <div aria-hidden="true" class="grid gap-2">
            <USkeleton class="h-3.5" />
            <USkeleton class="h-3.5" />
            <USkeleton class="h-3.5 w-3/5" />
          </div>
        </div>
      </div>
      <div v-else class="relative" :aria-busy="loading || undefined">
        <div
          v-if="loading"
          class="absolute inset-0 z-10 cursor-progress bg-surface/60"
          aria-hidden="true"
        ></div>
        <AdminSpinner
          v-if="loading"
          label="正在加载举报"
          class="absolute top-4 right-4 z-20"
        />
        <ul
          v-if="reports.length"
          class="m-0 list-none divide-y divide-default p-0"
        >
          <li
            v-for="report in reports"
            :key="report.id"
            class="px-2.5 py-3 md:px-4 md:py-3.5"
          >
            <ReportListItem
              :report="report"
              :actions-disabled="actionsDisabled"
              @resolve="(item, status) => emit('resolve', item, status)"
            />
          </li>
        </ul>
        <div
          v-else
          class="flex flex-col items-center gap-3 px-4 py-16 text-sm text-muted"
        >
          <p>{{ hasFilters ? '没有符合筛选条件的举报' : '暂无举报' }}</p>
          <UButton
            v-if="hasFilters"
            size="lg"
            color="neutral"
            variant="outline"
            @click="emit('resetFilters')"
          >
            重置筛选
          </UButton>
        </div>
      </div>
    </section>

    <XPagination
      v-if="total > pageSize"
      :page="page"
      :total-pages="pageCount"
      :keyboard="!loading && !actionsDisabled"
      :keyboard-scope="paginationScope"
      class="border-t-0 px-0 sm:px-0"
      @update:page="emit('updatePage', $event)"
    />
  </div>
</template>
