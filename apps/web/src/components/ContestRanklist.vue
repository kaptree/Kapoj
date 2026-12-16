<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import Column from 'primevue/column'
import DataTable from 'primevue/datatable'
import Message from 'primevue/message'
import Tag from 'primevue/tag'

import { getContestRanklist } from '@/api/contests'
import { ApiError } from '@/api/http'
import type { ContestRankCell, ContestRankRow, ContestRanklist } from '@/api/types'
import AppEmptyState from '@/components/ui/AppEmptyState.vue'
import AppErrorState from '@/components/ui/AppErrorState.vue'
import AppLoadingState from '@/components/ui/AppLoadingState.vue'
import UserIdentityName from '@/components/UserIdentityName.vue'
import { formatDateTime } from '@/utils/format'

const props = defineProps<{ contestId: number; refreshTick: number }>()

const ranklist = ref<ContestRanklist | null>(null)
const loading = ref(false)
const error = ref('')
let latest = 0

async function load() {
  const seq = ++latest
  loading.value = true
  error.value = ''
  try {
    const data = await getContestRanklist(props.contestId)
    if (seq === latest) ranklist.value = data
  } catch (e) {
    if (seq !== latest) return
    error.value = e instanceof ApiError ? e.message : '加载榜单失败'
  } finally {
    if (seq === latest) loading.value = false
  }
}

watch(
  () => props.refreshTick,
  () => void load(),
)
onMounted(load)

function cellText(cell: ContestRankCell | undefined, icpc: boolean): string {
  if (!cell) return ''
  if (icpc) {
    if (cell.status === 'accepted') return `-${cell.attempts}`
    return cell.attempts > 0 ? `-${cell.attempts}` : ''
  }
  return cell.attempts > 0 ? String(cell.score) : ''
}

function cellClass(cell: ContestRankCell | undefined) {
  if (!cell) return {}
  return {
    'cell--first': cell.status === 'accepted' && cell.firstBlood,
    'cell--accepted': cell.status === 'accepted' && !cell.firstBlood,
    'cell--failed': cell.status !== 'accepted' && cell.attempts > 0,
  }
}

function rowValue(row: ContestRankRow): string {
  if (!ranklist.value) return ''
  if (ranklist.value.mode === 'icpc') return `${row.solved} / ${row.penalty}`
  return String(row.totalScore)
}

function acceptedAt(row: ContestRankRow, index: number): string {
  const cell = row.problems[index]
  return cell?.acceptedAt ? formatDateTime(cell.acceptedAt) : ''
}

function rankClass(rank: number): string {
  if (rank === 1) return 'rank-badge--gold'
  if (rank === 2) return 'rank-badge--silver'
  if (rank === 3) return 'rank-badge--bronze'
  return 'rank-plain'
}

const podiumRows = computed(() => {
  const data = ranklist.value
  if (!data || data.selfOnly || data.rows.length < 3) return []
  return data.rows
    .filter((row) => row.rank >= 1 && row.rank <= 3)
    .slice()
    .sort((a, b) => a.rank - b.rank)
})

onBeforeUnmount(() => {
  latest++
})
</script>

<template>
  <div class="contest-ranklist">
    <AppErrorState v-if="error && !ranklist" :description="error" @retry="load" />

    <AppLoadingState v-else-if="loading && !ranklist" label="正在加载榜单" />

    <template v-else-if="ranklist">
      <Message v-if="error" severity="error" :closable="false">
        {{ error }}
      </Message>

      <header class="ranklist-head">
        <div class="ranklist-heading">
          <h2 class="ranklist-title">
            <i class="pi pi-trophy" aria-hidden="true" />
            比赛排行榜
          </h2>
          <p class="ranklist-subtitle">实时更新 · 当前参赛排名</p>
        </div>
        <div class="ranklist-meta">
          <span class="ranklist-mode">{{ ranklist.mode.toUpperCase() }}</span>
          <span>生成于 {{ formatDateTime(ranklist.generatedAt) }}</span>
          <span class="ranklist-refreshing" :class="{ 'is-active': loading }">
            <i class="pi pi-refresh" aria-hidden="true" />
            {{ loading ? '更新中' : '已同步' }}
          </span>
          <span class="ranklist-legend">
            <span class="legend-item"><i class="legend-swatch legend-swatch--first" />首杀</span>
            <span class="legend-item"><i class="legend-swatch legend-swatch--accepted" />通过</span>
            <span class="legend-item"><i class="legend-swatch legend-swatch--failed" />未通过</span>
          </span>
          <Tag
            v-if="ranklist.selfOnly"
            value="OI 赛时仅显示本人成绩，赛后公布完整榜单"
            severity="warn"
          />
        </div>
      </header>

      <section v-if="podiumRows.length" class="ranklist-podium" aria-label="排行榜前三名">
        <article
          v-for="row in podiumRows"
          :key="`podium-${row.userId}`"
          class="podium-card"
          :class="`podium-card--rank-${row.rank}`"
        >
          <div class="podium-card__top">
            <span class="podium-card__rank num">#{{ row.rank }}</span>
            <span class="podium-card__label">
              {{ ranklist.mode === 'icpc' ? '通过 / 罚时' : '总分' }}
            </span>
          </div>
          <div class="podium-card__user">
            <UserIdentityName
              :nickname="row.nickname"
              :username="row.username"
              :title="row.equippedTitle"
              :badges="row.equippedBadges"
              :rating-level="row.level"
              size="small"
            />
          </div>
          <div class="podium-card__score num">{{ rowValue(row) }}</div>
        </article>
      </section>

      <div class="ranklist-scroll">
        <DataTable
          :value="ranklist.rows"
          :loading="loading"
          data-key="userId"
          size="small"
          responsive-layout="scroll"
          class="ranklist-table"
          :class="{ 'is-refreshing': loading }"
        >
          <Column header="#" style="width: 64px">
            <template #body="{ data }">
              <span
                class="rank-cell num"
                :class="data.rank <= 3 ? ['rank-badge', rankClass(data.rank)] : 'rank-plain'"
              >
                {{ data.rank }}
              </span>
            </template>
          </Column>
          <Column header="选手" style="min-width: 170px">
            <template #body="{ data }">
              <div class="player-cell">
                <UserIdentityName
                  :nickname="data.nickname"
                  :username="data.username"
                  :title="data.equippedTitle"
                  :badges="data.equippedBadges"
                  :rating-level="data.level"
                  size="small"
                />
              </div>
            </template>
          </Column>
          <Column :header="ranklist.mode === 'icpc' ? '通过 / 罚时' : '总分'" style="width: 128px">
            <template #body="{ data }">
              <span class="row-score num">{{ rowValue(data) }}</span>
            </template>
          </Column>
          <Column
            v-for="(problem, index) in ranklist.problems"
            :key="problem.problemId"
            :header="problem.displayId"
            style="width: 92px"
          >
            <template #body="{ data }">
              <span
                class="cell"
                :class="cellClass(data.problems[index])"
                :title="acceptedAt(data, index)"
              >
                {{ cellText(data.problems[index], ranklist.mode === 'icpc') }}
              </span>
            </template>
          </Column>
          <template #empty>
            <AppEmptyState
              icon="pi pi-users"
              title="暂无参赛者"
              description="比赛开始后，参赛者与成绩会显示在这里。"
            />
          </template>
        </DataTable>
      </div>
    </template>
  </div>
</template>

<style scoped>
.contest-ranklist {
  --medal-gold: var(--kapoj-warning);
  --medal-silver: var(--kapoj-text-secondary);
  --medal-bronze: color-mix(in srgb, var(--kapoj-warning) 55%, var(--kapoj-danger));

  display: flex;
  flex-direction: column;
  gap: 14px;
  min-width: 0;
}

.ranklist-head {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px 18px;
}

.ranklist-heading {
  min-width: 0;
}

.ranklist-title {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0;
  color: var(--kapoj-text);
  font-size: 16px;
  font-weight: 650;
}

.ranklist-title .pi {
  color: var(--kapoj-warning);
  font-size: 15px;
}

.ranklist-subtitle {
  margin: 2px 0 0;
  color: var(--kapoj-text-muted);
  font-size: 12px;
}

.ranklist-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px 12px;
  color: var(--kapoj-text-secondary);
  font-size: 12px;
}

.ranklist-mode {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  color: var(--kapoj-primary);
  font-family: var(--kapoj-font-mono);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.08em;
  background: var(--kapoj-primary-soft);
  border: 1px solid color-mix(in srgb, var(--kapoj-primary) 24%, transparent);
  border-radius: 6px;
}

.ranklist-refreshing {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--kapoj-text-muted);
  font-size: 11px;
}

.ranklist-refreshing .pi {
  font-size: 10px;
}

.ranklist-refreshing.is-active .pi {
  animation: ranklist-spin 0.9s linear infinite;
}

/* Podium: only real top-three rows from the ranklist payload. */
.ranklist-podium {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}

.podium-card {
  --podium-color: var(--medal-silver);

  display: flex;
  flex-direction: column;
  gap: 8px;
  min-width: 0;
  padding: 12px 14px;
  background: var(--kapoj-surface-raised);
  border: 1px solid color-mix(in srgb, var(--podium-color) 30%, var(--kapoj-border));
  border-radius: var(--kapoj-radius-lg);
}

.podium-card--rank-1 {
  --podium-color: var(--medal-gold);
}

.podium-card--rank-2 {
  --podium-color: var(--medal-silver);
}

.podium-card--rank-3 {
  --podium-color: var(--medal-bronze);
}

.podium-card__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.podium-card__rank {
  display: inline-flex;
  align-items: center;
  padding: 1px 7px;
  color: var(--podium-color);
  font-size: 11px;
  font-weight: 700;
  background: color-mix(in srgb, var(--podium-color) 12%, transparent);
  border: 1px solid color-mix(in srgb, var(--podium-color) 30%, transparent);
  border-radius: 6px;
}

.podium-card__label {
  color: var(--kapoj-text-muted);
  font-size: 10px;
}

.podium-card__user {
  min-width: 0;
  color: var(--kapoj-text);
  font-size: 13px;
}

.podium-card__score {
  color: var(--kapoj-text);
  font-size: 16px;
  font-weight: 700;
}

.ranklist-scroll {
  min-width: 0;
  max-width: 100%;
  overflow-x: auto;
}

.ranklist-table {
  overflow: hidden;
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-lg);
  transition: opacity var(--kapoj-transition);
}

.ranklist-table.is-refreshing {
  opacity: 0.78;
}

.ranklist-table :deep(.p-datatable-thead > tr > th) {
  padding: 9px var(--kapoj-space-3);
  color: var(--kapoj-text-muted);
  font-family: var(--kapoj-font-mono);
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  background: var(--kapoj-bg-elevated);
  border-color: var(--kapoj-border);
}

.ranklist-table :deep(.p-datatable-tbody > tr > td) {
  padding: 9px var(--kapoj-space-3);
  color: var(--kapoj-text-secondary);
  border-color: var(--kapoj-border);
}

.ranklist-table :deep(.p-datatable-tbody > tr:hover > td) {
  background: color-mix(in srgb, var(--kapoj-primary) 4%, transparent);
}

.rank-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 26px;
  height: 24px;
  padding: 0 5px;
  font-size: 11px;
  font-weight: 700;
  border: 1px solid transparent;
  border-radius: 6px;
}

.rank-badge--gold {
  color: var(--medal-gold);
  background: color-mix(in srgb, var(--medal-gold) 12%, transparent);
  border-color: color-mix(in srgb, var(--medal-gold) 32%, transparent);
}

.rank-badge--silver {
  color: var(--medal-silver);
  background: color-mix(in srgb, var(--medal-silver) 10%, transparent);
  border-color: color-mix(in srgb, var(--medal-silver) 28%, transparent);
}

.rank-badge--bronze {
  color: var(--medal-bronze);
  background: color-mix(in srgb, var(--medal-bronze) 12%, transparent);
  border-color: color-mix(in srgb, var(--medal-bronze) 30%, transparent);
}

.rank-plain {
  color: var(--kapoj-text-muted);
  font-size: 12px;
}

.player-cell {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 2px;
  min-width: 0;
}

.row-score {
  color: var(--kapoj-text);
  font-size: 12px;
  font-weight: 600;
}

.cell {
  display: inline-block;
  font-family: var(--kapoj-font-mono);
  font-size: 12px;
  line-height: 1.5;
}

.cell--first,
.cell--accepted,
.cell--failed {
  padding: 1px 6px;
  border-radius: 4px;
}

.cell--first {
  color: var(--kapoj-success);
  font-weight: 700;
  background: color-mix(in srgb, var(--kapoj-success) 20%, transparent);
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--kapoj-success) 40%, transparent);
}

.cell--accepted {
  color: var(--kapoj-success);
  background: color-mix(in srgb, var(--kapoj-success) 10%, transparent);
}

.cell--failed {
  color: var(--kapoj-danger);
  background: color-mix(in srgb, var(--kapoj-danger) 10%, transparent);
}

.ranklist-legend {
  display: inline-flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--kapoj-space-2);
}

.legend-item {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.legend-swatch {
  display: inline-block;
  width: 10px;
  height: 10px;
  border-radius: 3px;
}

.legend-swatch--first {
  background: color-mix(in srgb, var(--kapoj-success) 55%, transparent);
  box-shadow: inset 0 0 0 1px var(--kapoj-success);
}

.legend-swatch--accepted {
  background: color-mix(in srgb, var(--kapoj-success) 20%, transparent);
}

.legend-swatch--failed {
  background: color-mix(in srgb, var(--kapoj-danger) 20%, transparent);
}

@keyframes ranklist-spin {
  to {
    transform: rotate(360deg);
  }
}

@media (max-width: 700px) {
  .ranklist-podium {
    grid-template-columns: minmax(0, 1fr);
  }

  .ranklist-meta {
    gap: 6px 10px;
  }

  .ranklist-table :deep(.p-datatable-table) {
    min-width: 560px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .ranklist-refreshing.is-active .pi {
    animation: none;
  }

  .ranklist-table {
    transition: none;
  }
}
</style>
