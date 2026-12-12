<script setup lang="ts">
import { MoreHorizOutlined } from '@vicons/material';
import type { DropdownMenuItem } from '@nuxt/ui';
import { computed } from 'vue';

import type { Report } from '@/api';

const props = defineProps<{ report: Report; actionsDisabled: boolean }>();
const emit = defineEmits<{
  resolve: [report: Report, status: 1 | 2];
}>();

const statusLabels = ['待处理', '已处理', '已驳回'];

function selectAction(key: 'jump' | 'resolve' | 'dismiss') {
  if (key === 'jump') {
    if (jumpUrl.value) window.open(jumpUrl.value, '_blank', 'noopener');
    return;
  }
  if (props.actionsDisabled) return;
  emit('resolve', props.report, key === 'resolve' ? 1 : 2);
}

const jumpUrl = computed(() => {
  if (props.report.targetType === 0) return `/p/${props.report.targetId}`;
  if (props.report.commentSubjectType === 0 && props.report.commentPostId)
    return `/p/${props.report.commentPostId}`;
  return '';
});

const targetLabel = computed(() => {
  if (props.report.targetType === 0) return `帖子 #${props.report.targetId}`;
  if (props.report.commentSubjectType === 0 && props.report.commentPostId)
    return `帖子评论 #${props.report.targetId} · 帖子 #${props.report.commentPostId}`;
  if (props.report.commentSubjectType === 1 && props.report.commentSubjectKey)
    return `小说评论 #${props.report.targetId} · ${props.report.commentSubjectKey}`;
  return `评论 #${props.report.targetId}`;
});

const actionItems = computed<DropdownMenuItem[][]>(() => {
  const items: DropdownMenuItem[] = [];
  if (jumpUrl.value)
    items.push({ label: '查看现场', onSelect: () => selectAction('jump') });
  if (props.report.status === 0) {
    items.push(
      {
        label: '标记已处理',
        disabled: props.actionsDisabled,
        onSelect: () => selectAction('resolve'),
      },
      {
        label: '驳回',
        color: 'error',
        disabled: props.actionsDisabled,
        onSelect: () => selectAction('dismiss'),
      },
    );
  }
  return [items];
});

function formatDate(value: string) {
  return new Intl.DateTimeFormat('zh-CN', {
    dateStyle: 'medium',
    timeStyle: 'short',
  }).format(new Date(value));
}
</script>

<template>
  <div class="flex flex-col gap-3">
    <div class="flex items-start justify-between gap-3">
      <div class="flex min-w-0 flex-col gap-[3px]">
        <strong class="text-default">{{ report.reason }}</strong>
        <div class="flex flex-wrap items-center gap-x-1 text-xs text-muted">
          <span>#{{ report.id }} ·</span>
          <a
            v-if="jumpUrl"
            class="text-primary hover:underline"
            :href="jumpUrl"
            target="_blank"
            rel="noopener noreferrer"
          >
            {{ targetLabel }}
          </a>
          <span v-else>{{ targetLabel }}</span>
          <span>· {{ formatDate(report.createdAt) }}</span>
        </div>
        <div class="text-xs text-muted">
          举报人 {{ report.reporterUsername }} · 被举报作者
          {{ report.snapshotAuthorUsername }}
        </div>
      </div>
      <div class="flex shrink-0 items-center gap-1.5">
        <span
          class="rounded px-2 py-0.5 text-xs"
          :class="
            report.status === 0
              ? 'bg-warning/10 text-warning'
              : report.status === 1
                ? 'bg-success/10 text-success'
                : 'bg-error/10 text-error'
          "
        >
          {{ statusLabels[report.status] }}
        </span>
        <UDropdownMenu v-if="actionItems[0].length" :items="actionItems">
          <UButton
            :id="`report-actions-${report.id}`"
            color="neutral"
            variant="ghost"
            square
            size="sm"
            aria-label="举报操作"
          >
            <MoreHorizOutlined class="size-5" aria-hidden="true" />
          </UButton>
        </UDropdownMenu>
      </div>
    </div>

    <div class="rounded border border-default bg-muted/30 px-3 py-2.5 text-sm">
      <p v-if="report.snapshotTitle" class="font-medium text-default">
        {{ report.snapshotTitle }}
      </p>
      <p
        class="whitespace-pre-wrap leading-[1.72] text-default [overflow-wrap:anywhere]"
      >
        {{ report.snapshotContent }}
      </p>
    </div>

    <p v-if="report.detail" class="text-sm text-muted">
      补充说明：{{ report.detail }}
    </p>
    <p
      v-if="report.status !== 0 && report.resolverUsername"
      class="text-xs text-muted"
    >
      {{ report.resolverUsername }} 处理于
      {{ report.resolvedAt ? formatDate(report.resolvedAt) : '-' }}
    </p>
  </div>
</template>
