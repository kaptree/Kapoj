<script setup lang="ts">
import Button from 'primevue/button'
import { computed } from 'vue'
import type { RouteLocationRaw } from 'vue-router'

import type { ContestProblemItem } from '@/api/types'

const props = defineProps<{
  problem: ContestProblemItem
  isEnded: boolean
  canSubmit: boolean
  detailTo: RouteLocationRaw
  bankTo: RouteLocationRaw
}>()

const emit = defineEmits<{
  submit: [problemId: number]
}>()

const canOpen = computed(() => !props.isEnded || (props.problem.isPublic && !props.problem.locked))

const myStatusSeverity = computed<'accepted' | 'failed' | 'none'>(() => {
  if (props.problem.myStatus === 'accepted') return 'accepted'
  if (props.problem.myAttempts > 0) return 'failed'
  return 'none'
})

const myStatusText = computed(() => {
  if (props.problem.myStatus === 'accepted') return `已通过 · ${props.problem.myAttempts} 次`
  if (props.problem.myAttempts > 0) return `未通过 · ${props.problem.myAttempts} 次`
  return '未提交'
})
</script>

<template>
  <div class="problem-row" :class="{ 'problem-row--ended': props.isEnded }" role="row">
    <div class="problem-row__id" role="cell">
      <span class="problem-letter">{{ props.problem.displayId }}</span>
    </div>

    <div class="problem-row__title" role="cell">
      <RouterLink v-if="canOpen" :to="props.detailTo" class="problem-link">
        {{ props.problem.title }}
      </RouterLink>
      <span v-else class="problem-title-locked">{{ props.problem.title }}</span>
    </div>

    <div class="problem-row__limits" role="cell">
      <template v-if="props.problem.type === 'objective'">
        <span class="limit-chip limit-chip--objective">客观题</span>
      </template>
      <template v-else>
        <span class="limit-chip">
          <i class="pi pi-clock" aria-hidden="true" />
          <span class="num">{{ props.problem.timeLimitMs }} ms</span>
        </span>
        <span class="limit-chip">
          <i class="pi pi-microchip" aria-hidden="true" />
          <span class="num">{{ props.problem.memoryLimitMb }} MB</span>
        </span>
      </template>
    </div>

    <div class="problem-row__meta">
      <div class="problem-row__score" role="cell">
        <span class="num">{{ props.problem.score }}</span>
        <span class="problem-row__score-unit">分</span>
      </div>

      <div v-if="props.isEnded" class="problem-row__stats" role="cell">
        <span class="num">
          提交 {{ props.problem.submitCount }} / 通过 {{ props.problem.acceptCount }}
        </span>
      </div>

      <div v-if="props.isEnded" class="problem-row__mine" role="cell">
        <span class="mine-tag" :class="`mine-tag--${myStatusSeverity}`">{{ myStatusText }}</span>
      </div>
    </div>

    <div class="problem-row__action" role="cell">
      <template v-if="props.isEnded">
        <span v-if="!props.problem.isPublic" class="action-note">未公开</span>
        <span v-else-if="props.problem.locked" class="action-note action-note--warn">比赛中</span>
        <Button
          v-else
          as="router-link"
          :to="props.bankTo"
          label="题库"
          size="small"
          text
          icon="pi pi-external-link"
          class="problem-bank-link"
          data-test="problem-bank-link"
        />
      </template>
      <Button
        v-else-if="props.canSubmit"
        label="提交"
        size="small"
        outlined
        icon="pi pi-send"
        class="problem-submit-btn"
        @click="emit('submit', props.problem.problemId)"
      />
    </div>
  </div>
</template>

<style scoped>
.problem-row {
  display: grid;
  grid-template-columns: 56px minmax(180px, 1fr) minmax(150px, 190px) 64px 96px;
  gap: 12px;
  align-items: center;
  min-width: 0;
  padding: 12px 14px;
  background: var(--kapoj-surface);
  border-top: 1px solid var(--kapoj-border);
  transition: background-color var(--kapoj-transition);
}

.problem-row--ended {
  grid-template-columns:
    56px minmax(180px, 1fr) minmax(150px, 190px) 64px minmax(130px, 160px)
    minmax(100px, 130px) 96px;
}

.problem-row:hover {
  background: color-mix(in srgb, var(--kapoj-primary) 4%, var(--kapoj-surface));
}

.problem-row__id {
  display: flex;
  justify-content: center;
}

.problem-letter {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  color: var(--kapoj-primary);
  font-family: var(--kapoj-font-mono);
  font-size: 13px;
  font-weight: 700;
  background: var(--kapoj-primary-soft);
  border: 1px solid color-mix(in srgb, var(--kapoj-primary) 22%, transparent);
  border-radius: 6px;
}

.problem-row__title {
  min-width: 0;
}

.problem-link {
  display: inline;
  color: var(--kapoj-text);
  font-size: 14px;
  font-weight: 600;
  line-height: 1.5;
  text-decoration: none;
  overflow-wrap: anywhere;
  transition: color var(--kapoj-transition);
}

.problem-link:hover {
  color: var(--kapoj-primary);
  text-decoration: none;
}

.problem-title-locked {
  color: var(--kapoj-text-secondary);
  font-weight: 600;
  overflow-wrap: anywhere;
}

.problem-row__limits {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.limit-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 24px;
  padding: 0 7px;
  color: var(--kapoj-text-secondary);
  font-family: var(--kapoj-font-mono);
  font-size: 11px;
  line-height: 1;
  white-space: nowrap;
  background: var(--kapoj-surface-raised);
  border: 1px solid var(--kapoj-border);
  border-radius: 6px;
}

.limit-chip .pi {
  color: var(--kapoj-text-muted);
  font-size: 10px;
}

.limit-chip--objective {
  color: var(--kapoj-special);
  font-family: var(--kapoj-font-sans);
  font-weight: 600;
  background: color-mix(in srgb, var(--kapoj-special) 10%, transparent);
  border-color: color-mix(in srgb, var(--kapoj-special) 24%, transparent);
}

.problem-row__meta {
  display: contents;
}

.problem-row__score {
  display: inline-flex;
  align-items: baseline;
  gap: 2px;
  color: var(--kapoj-text);
  font-size: 13px;
  font-weight: 600;
}

.problem-row__score-unit {
  color: var(--kapoj-text-muted);
  font-size: 10px;
  font-weight: 500;
}

.problem-row__stats {
  color: var(--kapoj-text-secondary);
  font-size: 11px;
  line-height: 1.5;
}

.problem-row__mine {
  min-width: 0;
}

.mine-tag {
  display: inline-flex;
  align-items: center;
  max-width: 100%;
  padding: 2px 7px;
  color: var(--kapoj-text-secondary);
  font-size: 11px;
  font-weight: 600;
  line-height: 1.5;
  background: var(--kapoj-surface-raised);
  border: 1px solid var(--kapoj-border);
  border-radius: 6px;
}

.mine-tag--accepted {
  color: var(--kapoj-success);
  background: color-mix(in srgb, var(--kapoj-success) 10%, transparent);
  border-color: color-mix(in srgb, var(--kapoj-success) 26%, transparent);
}

.mine-tag--failed {
  color: var(--kapoj-danger);
  background: color-mix(in srgb, var(--kapoj-danger) 10%, transparent);
  border-color: color-mix(in srgb, var(--kapoj-danger) 26%, transparent);
}

.problem-row__action {
  display: flex;
  justify-content: flex-end;
  min-width: 0;
}

.action-note {
  color: var(--kapoj-text-muted);
  font-size: 11px;
  white-space: nowrap;
}

.action-note--warn {
  color: var(--kapoj-warning);
}

.problem-row__action :deep(.p-button) {
  min-height: 32px;
  font-size: 12px;
}

.problem-submit-btn {
  color: var(--kapoj-primary);
}

@media (max-width: 780px) {
  .problem-row,
  .problem-row--ended {
    grid-template-areas:
      'id title action'
      'id limits action'
      'id meta action';
    grid-template-columns: 40px minmax(0, 1fr) auto;
    gap: 6px 10px;
    align-items: start;
    padding: 12px;
  }

  .problem-row__id {
    grid-area: id;
    justify-content: flex-start;
  }

  .problem-row__title {
    grid-area: title;
  }

  .problem-row__limits {
    grid-area: limits;
  }

  .problem-row__meta {
    display: flex;
    grid-area: meta;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px 12px;
  }

  .problem-row__action {
    grid-area: action;
    align-self: center;
  }

  .problem-row__action :deep(.p-button) {
    min-height: 40px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .problem-row,
  .problem-link {
    transition: none;
  }
}
</style>
