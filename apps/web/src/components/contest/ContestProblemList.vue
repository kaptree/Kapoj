<script setup lang="ts">
import { computed } from 'vue'

import type { ContestProblemItem } from '@/api/types'
import ContestProblemRow from '@/components/contest/ContestProblemRow.vue'

const props = defineProps<{
  contestId: number
  problems: ContestProblemItem[]
  isEnded: boolean
  canSubmit: boolean
}>()

const emit = defineEmits<{
  submit: [problemId: number]
}>()

function detailTo(problem: ContestProblemItem) {
  return {
    name: 'problem-detail',
    params: { id: problem.problemId },
    query: props.isEnded ? {} : { contestId: String(props.contestId) },
  }
}

function bankTo(problem: ContestProblemItem) {
  return {
    name: 'problem-detail',
    params: { id: problem.problemId },
  }
}

const listClass = computed(() => ({ 'problem-list--ended': props.isEnded }))
</script>

<template>
  <div class="problem-list" :class="listClass" role="table" aria-label="比赛题目">
    <div class="problem-list__head" role="row">
      <span role="columnheader">编号</span>
      <span role="columnheader">题目</span>
      <span role="columnheader">资源限制</span>
      <span role="columnheader">分数</span>
      <span v-if="props.isEnded" role="columnheader">本场</span>
      <span v-if="props.isEnded" role="columnheader">我的</span>
      <span role="columnheader" class="problem-list__head-action">操作</span>
    </div>

    <ContestProblemRow
      v-for="problem in props.problems"
      :key="problem.problemId"
      :problem="problem"
      :is-ended="props.isEnded"
      :can-submit="props.canSubmit"
      :detail-to="detailTo(problem)"
      :bank-to="bankTo(problem)"
      @submit="emit('submit', $event)"
    />
  </div>
</template>

<style scoped>
.problem-list {
  overflow: hidden;
  background: var(--kapoj-surface);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-lg);
}

.problem-list__head {
  display: grid;
  grid-template-columns: 56px minmax(180px, 1fr) minmax(150px, 190px) 64px 96px;
  gap: 12px;
  align-items: center;
  padding: 9px 14px;
  color: var(--kapoj-text-muted);
  font-family: var(--kapoj-font-mono);
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  background: var(--kapoj-bg-elevated);
}

.problem-list--ended .problem-list__head {
  grid-template-columns:
    56px minmax(180px, 1fr) minmax(150px, 190px) 64px minmax(130px, 160px)
    minmax(100px, 130px) 96px;
}

.problem-list__head > span:first-child {
  text-align: center;
}

.problem-list__head-action {
  text-align: right;
}

@media (max-width: 780px) {
  .problem-list__head {
    display: none;
  }
}
</style>
