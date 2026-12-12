<script setup lang="ts">
import { useTemplateRef } from 'vue';

import FilterRow from '@/components/FilterRow.vue';
import FilterChoiceGroup from '@/components/FilterChoiceGroup.vue';
import type { ReportStatusFilter, ReportTargetTypeFilter } from '@/api';

const emit = defineEmits<{ search: [] }>();
const targetIdInput = useTemplateRef<{ inputRef: HTMLInputElement | null }>(
  'targetIdInput',
);
const status = defineModel<ReportStatusFilter | ''>('status', {
  required: true,
});
const targetType = defineModel<ReportTargetTypeFilter>('targetType', {
  required: true,
});
const targetId = defineModel<string>('targetId', { required: true });
const statusOptions = [
  { label: '全部', value: '' },
  { label: '待处理', value: '0' },
  { label: '已处理', value: '1' },
  { label: '已驳回', value: '2' },
];
const targetTypeOptions = [
  { label: '全部', value: '' },
  { label: '帖子', value: '0' },
  { label: '评论', value: '1' },
];
function changeStatus(value: string) {
  status.value = value as ReportStatusFilter | '';
  emit('search');
}

function changeTargetType(value: string) {
  targetType.value = value as ReportTargetTypeFilter;
  emit('search');
}
</script>

<template>
  <div class="filters">
    <FilterRow label="状态">
      <FilterChoiceGroup
        :value="status"
        :options="statusOptions"
        @update:value="changeStatus"
      />
    </FilterRow>
    <FilterRow label="对象">
      <FilterChoiceGroup
        :value="targetType"
        :options="targetTypeOptions"
        @update:value="changeTargetType"
      />
    </FilterRow>
    <FilterRow label="对象 ID">
      <UInput
        ref="targetIdInput"
        v-model="targetId"
        aria-label="对象 ID"
        class="field-input"
        placeholder="精确匹配帖子 ID / 评论 ID"
        @change="emit('search')"
        @keyup.enter="emit('search')"
      >
        <template #trailing>
          <UButton
            v-if="targetId"
            color="neutral"
            variant="link"
            size="xs"
            square
            icon="i-lucide-x"
            aria-label="清除对象 ID"
            @mousedown.prevent
            @click="
              targetId = '';
              targetIdInput?.inputRef?.focus();
              emit('search');
            "
          />
        </template>
      </UInput>
    </FilterRow>
  </div>
</template>

<style scoped>
.filters {
  display: grid;
  gap: 12px;
}
.field-input {
  width: min(400px, 100%);
}
</style>
