<script setup lang="ts">
import Button from 'primevue/button'
import { computed } from 'vue'

import type { ContestListItem } from '@/api/types'
import ContestStatusTag from '@/components/contest/ContestStatusTag.vue'
import { contestModeLabel, formatDuration, registerTypeLabel } from '@/utils/contest'
import { formatDateTime } from '@/utils/format'

const props = withDefaults(
  defineProps<{
    contest: ContestListItem
    canEdit: boolean
    canClone: boolean
    canDelete: boolean
    featured?: boolean
    now?: number
  }>(),
  { featured: false, now: () => Date.now() },
)

const emit = defineEmits<{
  open: [contest: ContestListItem]
  edit: [contest: ContestListItem]
  clone: [contest: ContestListItem]
  remove: [contest: ContestListItem]
}>()

const detailTo = (contest: ContestListItem) => ({
  name: 'contest-detail',
  params: { id: contest.id },
})

const modeClass = computed(() => `contest-mode-chip--${props.contest.mode}`)

const startMs = computed(() => new Date(props.contest.startTime).getTime())
const endMs = computed(() => new Date(props.contest.endTime).getTime())
const totalMs = computed(() => endMs.value - startMs.value)

const remainingMs = computed(() => Math.max(0, endMs.value - props.now))
const untilStartMs = computed(() => Math.max(0, startMs.value - props.now))

const progress = computed(() => {
  if (!Number.isFinite(startMs.value) || !Number.isFinite(endMs.value) || totalMs.value <= 0) {
    return 0
  }
  const ratio = (props.now - startMs.value) / totalMs.value
  return Math.min(100, Math.max(0, ratio * 100))
})

const remainingText = computed(() => formatDuration(remainingMs.value))
const upcomingText = computed(() =>
  props.now >= startMs.value ? '即将开始' : formatDuration(untilStartMs.value),
)

function formatCardDateTime(value: string): string {
  const full = formatDateTime(value)
  return full.replace(/:\d{2}$/, '')
}
</script>

<template>
  <article
    class="contest-card"
    :class="[
      `contest-card--${props.contest.status}`,
      {
        'contest-card--featured': props.featured,
        'contest-card--registered': props.contest.registered,
      },
    ]"
    :data-contest-id="props.contest.id"
    @click="emit('open', props.contest)"
  >
    <header class="contest-card__top">
      <ContestStatusTag :status="props.contest.status" />
      <div class="contest-card__top-right">
        <span class="contest-mode-chip" :class="modeClass">
          {{ contestModeLabel(props.contest.mode) }}
        </span>
        <span class="contest-card__id num">#{{ props.contest.id }}</span>
      </div>
    </header>

    <RouterLink class="contest-card__title" :to="detailTo(props.contest)" @click.stop>
      {{ props.contest.title }}
    </RouterLink>

    <div class="contest-card__meta">
      <span>{{ props.contest.isPublic ? '公开' : '非公开' }}</span>
      <span class="contest-card__dot" aria-hidden="true">·</span>
      <span>{{ registerTypeLabel(props.contest.registerType) }}</span>
      <span class="contest-card__dot" aria-hidden="true">·</span>
      <span>{{ props.contest.isRated ? 'Rated' : '练习' }}</span>
      <span v-if="props.contest.registered" class="contest-card__registered">
        <i class="pi pi-check" aria-hidden="true" />
        已报名
      </span>
    </div>

    <div class="contest-card__schedule">
      <div class="contest-card__timeline">
        <div class="contest-timeline-point">
          <span class="contest-timeline-point__label">开始</span>
          <span class="contest-timeline-point__value num">
            {{ formatCardDateTime(props.contest.startTime) }}
          </span>
        </div>
        <span class="contest-timeline-track" aria-hidden="true" />
        <div class="contest-timeline-point contest-timeline-point--end">
          <span class="contest-timeline-point__label">结束</span>
          <span class="contest-timeline-point__value num">
            {{ formatCardDateTime(props.contest.endTime) }}
          </span>
        </div>
      </div>

      <div
        v-if="props.contest.status === 'running'"
        class="contest-card__progress"
        role="progressbar"
        :aria-label="`比赛进度 ${Math.round(progress)}%`"
        aria-valuemin="0"
        aria-valuemax="100"
        :aria-valuenow="Math.round(progress)"
      >
        <div class="contest-card__progress-head">
          <span class="contest-card__progress-label">
            <i class="pi pi-play-circle" aria-hidden="true" />
            比赛进行中
          </span>
          <span class="contest-card__progress-time num">剩余 {{ remainingText }}</span>
        </div>
        <div class="contest-card__progress-track" aria-hidden="true">
          <span :style="{ width: `${progress.toFixed(1)}%` }" />
        </div>
      </div>

      <div v-else-if="props.contest.status === 'upcoming'" class="contest-card__countdown">
        <i class="pi pi-hourglass" aria-hidden="true" />
        <span>距开始</span>
        <strong class="num">{{ upcomingText }}</strong>
      </div>
    </div>

    <div class="contest-card__stats">
      <span class="contest-card__scale">
        <i class="pi pi-list" aria-hidden="true" />
        <span class="contest-card__scale-text">
          <strong class="num">{{ props.contest.problemCount }}</strong> 题
          <span class="contest-card__slash" aria-hidden="true">/</span>
          <strong class="num">{{ props.contest.participantCount }}</strong> 人
        </span>
      </span>
    </div>

    <footer class="contest-card__footer">
      <RouterLink
        class="contest-card__enter"
        :class="{ 'is-primary': props.contest.status === 'running' || props.contest.registered }"
        :to="detailTo(props.contest)"
        @click.stop
      >
        进入比赛
        <i class="pi pi-arrow-right" aria-hidden="true" />
      </RouterLink>
      <div v-if="props.canEdit || props.canClone || props.canDelete" class="contest-card__actions">
        <Button
          v-if="props.canEdit"
          label="编辑"
          icon="pi pi-pencil"
          severity="secondary"
          text
          size="small"
          @click.stop="emit('edit', props.contest)"
        />
        <Button
          v-if="props.canClone"
          label="克隆"
          icon="pi pi-copy"
          severity="secondary"
          text
          size="small"
          @click.stop="emit('clone', props.contest)"
        />
        <Button
          v-if="props.canDelete"
          label="删除"
          icon="pi pi-trash"
          severity="danger"
          text
          size="small"
          @click.stop="emit('remove', props.contest)"
        />
      </div>
    </footer>
  </article>
</template>

<style scoped>
.contest-card {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 11px;
  min-width: 0;
  padding: 18px 20px 16px 22px;
  overflow: hidden;
  cursor: pointer;
  background: var(--kapoj-surface);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-xl);
  box-shadow: var(--kapoj-shadow-xs);
  transition:
    border-color var(--kapoj-transition),
    box-shadow var(--kapoj-transition),
    transform var(--kapoj-transition);
}

.contest-card::before {
  position: absolute;
  top: 0;
  bottom: 0;
  left: 0;
  width: 3px;
  content: '';
  background: var(--kapoj-text-muted);
}

.contest-card--running::before {
  background: var(--kapoj-success);
  box-shadow: 0 0 12px color-mix(in srgb, var(--kapoj-success) 45%, transparent);
}

.contest-card--upcoming::before {
  background: var(--kapoj-info);
}

.contest-card--ended::before {
  background: color-mix(in srgb, var(--kapoj-text-muted) 55%, transparent);
}

.contest-card:hover {
  border-color: color-mix(in srgb, var(--kapoj-primary) 34%, var(--kapoj-border));
  box-shadow: var(--kapoj-shadow-hover);
  transform: translateY(-2px);
}

.contest-card__top {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.contest-card__top-right {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.contest-mode-chip {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  color: var(--kapoj-primary);
  font-family: var(--kapoj-font-mono);
  font-size: 10px;
  font-weight: 700;
  line-height: 1.5;
  letter-spacing: 0.04em;
  background: var(--kapoj-primary-soft);
  border: 1px solid color-mix(in srgb, var(--kapoj-primary) 25%, transparent);
  border-radius: 6px;
}

.contest-mode-chip--ioi {
  color: var(--kapoj-special);
  background: color-mix(in srgb, var(--kapoj-special) 10%, transparent);
  border-color: color-mix(in srgb, var(--kapoj-special) 26%, transparent);
}

.contest-mode-chip--oi {
  color: var(--kapoj-warning);
  background: color-mix(in srgb, var(--kapoj-warning) 10%, transparent);
  border-color: color-mix(in srgb, var(--kapoj-warning) 26%, transparent);
}

.contest-card__id {
  color: var(--kapoj-text-muted);
  font-size: 10px;
  opacity: 0.8;
}

.contest-card__title {
  display: -webkit-box;
  overflow: hidden;
  color: var(--kapoj-text);
  font-size: 17px;
  font-weight: 650;
  line-height: 1.4;
  letter-spacing: -0.01em;
  text-decoration: none;
  overflow-wrap: anywhere;
  transition: color var(--kapoj-transition);
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}

.contest-card__title:hover {
  color: var(--kapoj-primary);
  text-decoration: none;
}

.contest-card__meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 5px;
  color: var(--kapoj-text-secondary);
  font-size: 12px;
  line-height: 1.5;
}

.contest-card__dot {
  color: var(--kapoj-text-muted);
}

.contest-card__registered {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  margin-left: 2px;
  padding: 1px 7px;
  color: var(--kapoj-success);
  font-size: 11px;
  font-weight: 600;
  background: color-mix(in srgb, var(--kapoj-success) 10%, transparent);
  border: 1px solid color-mix(in srgb, var(--kapoj-success) 26%, transparent);
  border-radius: 999px;
}

.contest-card__registered .pi {
  font-size: 9px;
}

.contest-card__schedule {
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-width: 0;
}

.contest-card__timeline {
  display: grid;
  grid-template-columns: minmax(0, auto) minmax(16px, 1fr) minmax(0, auto);
  gap: 8px;
  align-items: center;
  min-width: 0;
}

.contest-timeline-point {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 0;
}

.contest-timeline-point--end {
  align-items: flex-end;
}

.contest-timeline-point__label {
  color: var(--kapoj-text-muted);
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 0.04em;
}

.contest-timeline-point__value {
  color: var(--kapoj-text-secondary);
  font-size: 11px;
  line-height: 1.5;
  white-space: nowrap;
}

.contest-timeline-track {
  position: relative;
  height: 1px;
  margin-top: 8px;
  background: var(--kapoj-border-strong);
}

.contest-timeline-track::before,
.contest-timeline-track::after {
  position: absolute;
  top: 50%;
  width: 5px;
  height: 5px;
  content: '';
  background: var(--kapoj-surface);
  border: 1px solid var(--kapoj-border-strong);
  border-radius: 50%;
  transform: translateY(-50%);
}

.contest-timeline-track::before {
  left: 0;
}

.contest-timeline-track::after {
  right: 0;
}

.contest-card__progress {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 8px 10px;
  background: color-mix(in srgb, var(--kapoj-success) 6%, var(--kapoj-surface-raised));
  border: 1px solid color-mix(in srgb, var(--kapoj-success) 22%, var(--kapoj-border));
  border-radius: var(--kapoj-radius-md);
}

.contest-card__progress-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 4px 10px;
  font-size: 11px;
}

.contest-card__progress-label {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--kapoj-success);
  font-weight: 600;
}

.contest-card__progress-label .pi {
  font-size: 11px;
}

.contest-card__progress-time {
  color: var(--kapoj-text-secondary);
  font-size: 11px;
}

.contest-card__progress-track {
  height: 5px;
  overflow: hidden;
  background: color-mix(in srgb, var(--kapoj-text-muted) 18%, transparent);
  border-radius: 999px;
}

.contest-card__progress-track span {
  display: block;
  height: 100%;
  background: linear-gradient(
    90deg,
    color-mix(in srgb, var(--kapoj-success) 80%, var(--kapoj-primary)),
    var(--kapoj-success)
  );
  border-radius: inherit;
  transition: width 400ms ease-out;
}

.contest-card__countdown {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  align-self: flex-start;
  padding: 4px 9px;
  color: var(--kapoj-info);
  font-size: 11px;
  background: color-mix(in srgb, var(--kapoj-info) 8%, transparent);
  border: 1px solid color-mix(in srgb, var(--kapoj-info) 22%, transparent);
  border-radius: 6px;
}

.contest-card__countdown strong {
  font-size: 12px;
  font-weight: 700;
}

.contest-card__stats {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  min-width: 0;
}

.contest-card__scale {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  max-width: 100%;
  padding: 4px 8px;
  color: var(--kapoj-text-secondary);
  font-size: 12px;
  line-height: 1.4;
  background: var(--kapoj-surface-raised);
  border: 1px solid var(--kapoj-border);
  border-radius: 6px;
}

.contest-card__scale > .pi {
  color: var(--kapoj-text-muted);
  font-size: 11px;
}

.contest-card__scale-text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.contest-card__scale strong {
  color: var(--kapoj-text);
  font-size: 12px;
  font-weight: 700;
}

.contest-card__slash {
  color: var(--kapoj-text-muted);
}

.contest-card__footer {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-top: auto;
  padding-top: 11px;
  border-top: 1px solid var(--kapoj-border);
}

.contest-card__enter {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 32px;
  padding: 4px 11px;
  color: var(--kapoj-primary);
  font-size: 12px;
  font-weight: 650;
  text-decoration: none;
  border: 1px solid color-mix(in srgb, var(--kapoj-primary) 32%, transparent);
  border-radius: 8px;
  transition:
    color var(--kapoj-transition),
    background-color var(--kapoj-transition),
    border-color var(--kapoj-transition);
}

.contest-card__enter:hover {
  color: var(--kapoj-primary-strong);
  text-decoration: none;
  background: var(--kapoj-primary-soft);
  border-color: color-mix(in srgb, var(--kapoj-primary) 50%, transparent);
}

.contest-card__enter.is-primary {
  color: var(--kapoj-text-inverted);
  background: var(--kapoj-primary);
  border-color: var(--kapoj-primary);
}

.contest-card__enter.is-primary:hover {
  color: var(--kapoj-text-inverted);
  background: var(--kapoj-primary-strong);
  border-color: var(--kapoj-primary-strong);
}

.contest-card__enter .pi {
  font-size: 10px;
  transition: transform var(--kapoj-transition);
}

.contest-card__enter:hover .pi {
  transform: translateX(2px);
}

.contest-card__actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 1px;
}

.contest-card__actions :deep(.p-button) {
  min-height: 32px;
  padding: 4px 7px;
  font-size: 12px;
  font-weight: 500;
}

/* Focus card: the live / registered contest becomes a full-width feature. */
.contest-card--featured {
  grid-column: 1 / -1;
  display: grid;
  grid-template-columns: minmax(0, 1.2fr) minmax(300px, 0.9fr);
  grid-template-areas:
    'top top'
    'title schedule'
    'meta schedule'
    'stats footer';
  gap: 10px 28px;
  padding: 20px 24px 18px 26px;
  background:
    radial-gradient(
      80% 120% at 100% 0%,
      color-mix(in srgb, var(--kapoj-primary) 7%, transparent),
      transparent 62%
    ),
    var(--kapoj-surface);
  border-color: color-mix(in srgb, var(--kapoj-primary) 22%, var(--kapoj-border));
  box-shadow: var(--kapoj-shadow-sm);
}

.contest-card--featured::before {
  width: 4px;
}

.contest-card--featured .contest-card__top {
  grid-area: top;
}

.contest-card--featured .contest-card__title {
  grid-area: title;
  align-self: end;
  font-size: 21px;
  line-height: 1.3;
}

.contest-card--featured .contest-card__meta {
  grid-area: meta;
  align-self: start;
}

.contest-card--featured .contest-card__schedule {
  grid-area: schedule;
  align-self: stretch;
  justify-content: center;
  padding: 12px 14px;
  background: color-mix(in srgb, var(--kapoj-surface-raised) 78%, transparent);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-lg);
}

.contest-card--featured .contest-card__stats {
  grid-area: stats;
  align-self: center;
}

.contest-card--featured .contest-card__footer {
  grid-area: footer;
  align-self: end;
  margin-top: 0;
  padding-top: 0;
  border-top: 0;
}

.contest-card--featured .contest-card__progress-track {
  height: 6px;
}

.contest-card--featured .contest-timeline-point__value {
  font-size: 12px;
}

@media (max-width: 960px) {
  .contest-card--featured {
    grid-template-columns: minmax(0, 1fr);
    grid-template-areas:
      'top'
      'title'
      'meta'
      'schedule'
      'stats'
      'footer';
    gap: 10px;
  }

  .contest-card--featured .contest-card__footer {
    padding-top: 11px;
    border-top: 1px solid var(--kapoj-border);
  }
}

@media (max-width: 640px) {
  .contest-card {
    padding: 16px 16px 14px 19px;
  }

  .contest-card--featured {
    padding: 18px 16px 16px 19px;
  }

  .contest-card--featured .contest-card__title {
    font-size: 19px;
  }

  .contest-card__enter {
    min-height: 40px;
  }

  .contest-card__actions :deep(.p-button) {
    min-height: 40px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .contest-card,
  .contest-card__title,
  .contest-card__enter,
  .contest-card__enter .pi {
    transition: none;
  }

  .contest-card:hover {
    transform: none;
  }

  .contest-card__enter:hover .pi {
    transform: none;
  }

  .contest-card__progress-track span {
    transition: none;
  }
}
</style>
