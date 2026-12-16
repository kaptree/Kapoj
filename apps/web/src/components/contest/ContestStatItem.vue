<script setup lang="ts">
withDefaults(
  defineProps<{
    label: string
    value: string | number
    icon?: string
    tone?: 'default' | 'running' | 'upcoming' | 'ended'
  }>(),
  { icon: 'pi pi-chart-bar', tone: 'default' },
)
</script>

<template>
  <article class="contest-stat" :class="`contest-stat--${tone}`">
    <span class="contest-stat__icon" aria-hidden="true">
      <i :class="icon" />
    </span>
    <div class="contest-stat__body">
      <span class="contest-stat__label">{{ label }}</span>
      <strong class="contest-stat__value num">{{ value }}</strong>
    </div>
  </article>
</template>

<style scoped>
.contest-stat {
  --contest-stat-color: var(--kapoj-text-secondary);

  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
  padding: 14px 16px;
  background: var(--kapoj-surface);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-lg);
  box-shadow: var(--kapoj-shadow-xs);
  transition:
    border-color var(--kapoj-transition),
    box-shadow var(--kapoj-transition);
}

.contest-stat:hover {
  border-color: var(--kapoj-border-strong);
  box-shadow: var(--kapoj-shadow-sm);
}

.contest-stat--running {
  --contest-stat-color: var(--kapoj-success);
}

.contest-stat--upcoming {
  --contest-stat-color: var(--kapoj-info);
}

.contest-stat--ended {
  --contest-stat-color: var(--kapoj-text-muted);
}

.contest-stat__icon {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  color: var(--contest-stat-color);
  font-size: 15px;
  background: color-mix(in srgb, var(--contest-stat-color) 10%, transparent);
  border: 1px solid color-mix(in srgb, var(--contest-stat-color) 18%, transparent);
  border-radius: var(--kapoj-radius-md);
}

.contest-stat__body {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.contest-stat__label {
  overflow: hidden;
  color: var(--kapoj-text-secondary);
  font-size: 12px;
  font-weight: 500;
  line-height: 1.4;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.contest-stat__value {
  color: var(--kapoj-text);
  font-size: 20px;
  font-weight: 700;
  line-height: 1.25;
}

@media (prefers-reduced-motion: reduce) {
  .contest-stat {
    transition: none;
  }
}
</style>
