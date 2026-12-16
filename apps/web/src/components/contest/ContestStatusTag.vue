<script setup lang="ts">
import { computed } from 'vue'

import type { ContestStatus } from '@/api/types'
import { contestStatusLabel } from '@/utils/contest'

const props = withDefaults(
  defineProps<{
    status: ContestStatus
    size?: 'sm' | 'md'
    showDot?: boolean
  }>(),
  { size: 'md', showDot: true },
)

const label = computed(() => contestStatusLabel(props.status))
</script>

<template>
  <span
    class="contest-status-tag"
    :class="[`contest-status-tag--${status}`, `contest-status-tag--${size}`]"
    :data-status="status"
  >
    <span v-if="showDot" class="contest-status-tag__dot" aria-hidden="true" />
    <span class="contest-status-tag__label">{{ label }}</span>
  </span>
</template>

<style scoped>
.contest-status-tag {
  --contest-status-color: var(--kapoj-text-secondary);

  display: inline-flex;
  align-items: center;
  gap: 6px;
  width: fit-content;
  padding: 3px 10px;
  color: var(--contest-status-color);
  font-size: 12px;
  font-weight: 600;
  line-height: 1.5;
  white-space: nowrap;
  background: color-mix(in srgb, var(--contest-status-color) 12%, transparent);
  border: 1px solid color-mix(in srgb, var(--contest-status-color) 30%, transparent);
  border-radius: 999px;
}

.contest-status-tag--sm {
  gap: 5px;
  padding: 2px 8px;
  font-size: 11px;
}

.contest-status-tag--upcoming {
  --contest-status-color: var(--kapoj-info);
}

.contest-status-tag--running {
  --contest-status-color: var(--kapoj-success);
}

.contest-status-tag--ended {
  --contest-status-color: var(--kapoj-text-secondary);
  background: color-mix(in srgb, var(--kapoj-text-muted) 10%, transparent);
  border-color: var(--kapoj-border);
}

.contest-status-tag__dot {
  width: 6px;
  height: 6px;
  background: currentColor;
  border-radius: 50%;
}

.contest-status-tag--running .contest-status-tag__dot {
  animation: contest-status-pulse 1.8s ease-in-out infinite;
}

@keyframes contest-status-pulse {
  0%,
  100% {
    opacity: 1;
    box-shadow: 0 0 0 0 color-mix(in srgb, var(--kapoj-success) 35%, transparent);
  }

  50% {
    opacity: 0.6;
    box-shadow: 0 0 0 4px color-mix(in srgb, var(--kapoj-success) 0%, transparent);
  }
}

@media (prefers-reduced-motion: reduce) {
  .contest-status-tag--running .contest-status-tag__dot {
    animation: none;
  }
}
</style>
