<script setup lang="ts">
withDefaults(defineProps<{ count?: number; label?: string }>(), {
  count: 6,
  label: '正在加载比赛',
})
</script>

<template>
  <div class="contest-skeleton" role="status" aria-live="polite" :aria-label="label">
    <article v-for="item in count" :key="item" class="contest-skeleton__card" aria-hidden="true">
      <div class="contest-skeleton__row">
        <span class="contest-skeleton__block contest-skeleton__block--pill" />
        <span class="contest-skeleton__block contest-skeleton__block--chip" />
      </div>
      <span class="contest-skeleton__block contest-skeleton__block--title" />
      <span class="contest-skeleton__block contest-skeleton__block--line" />
      <div class="contest-skeleton__row">
        <span class="contest-skeleton__block contest-skeleton__block--chip" />
        <span class="contest-skeleton__block contest-skeleton__block--chip" />
      </div>
    </article>
    <span class="sr-only">{{ label }}</span>
  </div>
</template>

<style scoped>
.contest-skeleton {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 16px;
}

.contest-skeleton__card {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 18px 20px;
  background: var(--kapoj-surface);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-xl);
}

.contest-skeleton__row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.contest-skeleton__block {
  display: block;
  background: linear-gradient(
    90deg,
    var(--kapoj-surface-raised) 0%,
    var(--kapoj-surface-hover) 50%,
    var(--kapoj-surface-raised) 100%
  );
  background-size: 200% 100%;
  border-radius: 6px;
  animation: contest-skeleton-shimmer 1.4s ease-in-out infinite;
}

.contest-skeleton__block--pill {
  width: 72px;
  height: 22px;
  border-radius: 999px;
}

.contest-skeleton__block--chip {
  width: 56px;
  height: 20px;
}

.contest-skeleton__block--title {
  width: 68%;
  height: 20px;
}

.contest-skeleton__block--line {
  width: 88%;
  height: 14px;
}

@keyframes contest-skeleton-shimmer {
  0% {
    background-position: 200% 0;
  }

  100% {
    background-position: -200% 0;
  }
}

@media (prefers-reduced-motion: reduce) {
  .contest-skeleton__block {
    animation: none;
  }
}

@media (max-width: 640px) {
  .contest-skeleton {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
