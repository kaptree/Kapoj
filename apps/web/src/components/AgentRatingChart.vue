<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'

import { getAgentRatingHistory } from '@/api/agents'
import type { AgentRatingRow } from '@/api/types'
import RatingSparkline from '@/components/RatingSparkline.vue'
import AppEmptyState from '@/components/ui/AppEmptyState.vue'
import AppErrorState from '@/components/ui/AppErrorState.vue'
import AppLoadingState from '@/components/ui/AppLoadingState.vue'
import AppSurface from '@/components/ui/AppSurface.vue'

const PAGE_SIZE = 20

const props = defineProps<{
  agentId: string | number
  rating: number
}>()

const rows = ref<AgentRatingRow[]>([])
const loading = ref(false)
const loaded = ref(false)
const error = ref('')
let latest = 0

async function load() {
  const seq = ++latest
  loading.value = true
  error.value = ''
  try {
    const page = await getAgentRatingHistory(props.agentId, {
      page: 1,
      pageSize: PAGE_SIZE,
    })
    if (seq !== latest) return
    rows.value = page.items
    loaded.value = true
  } catch {
    if (seq !== latest) return
    rows.value = []
    loaded.value = false
    error.value = '加载 Rating 曲线失败，请稍后再试'
  } finally {
    if (seq === latest) loading.value = false
  }
}

watch(
  () => props.agentId,
  () => {
    rows.value = []
    loaded.value = false
    void load()
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  latest += 1
})

const values = computed(() => [...rows.value].reverse().map((row) => row.ratingAfter))
const chartLabel = computed(
  () =>
    `Agent Rating 曲线：共 ${values.value.length} 条 Rating 变化，Rating 从 ${
      values.value[0]
    } 到 ${values.value[values.value.length - 1]}。`,
)
</script>

<template>
  <AppSurface as="section" padding="lg" class="agent-rating-chart" data-test="agent-rating-chart">
    <header class="agent-rating-chart__head">
      <div>
        <h2 class="agent-rating-chart__title">Rating 曲线</h2>
        <p class="agent-rating-chart__hint">最近 {{ PAGE_SIZE }} 条 Rating 变化</p>
      </div>
      <p class="agent-rating-chart__current">
        当前 Rating
        <strong class="num" data-test="agent-chart-current">{{ rating }}</strong>
      </p>
    </header>

    <AppLoadingState v-if="loading && !loaded" label="正在加载 Rating 曲线" />

    <AppErrorState v-else-if="error" :description="error" @retry="load" />

    <AppEmptyState
      v-else-if="rows.length === 0"
      icon="pi pi-chart-line"
      title="暂无 Rating 变化"
      description="Agent 完成题目后，Rating 变化会在这里显示曲线。"
    />

    <p v-else-if="rows.length === 1" class="agent-rating-chart__single">
      再完成一次 Rating 变化后显示曲线
    </p>

    <figure v-else class="agent-rating-chart__figure">
      <RatingSparkline :values="values" :label="chartLabel" />
    </figure>
  </AppSurface>
</template>

<style scoped>
.agent-rating-chart {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-4);
  min-width: 0;
}

.agent-rating-chart__head {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--kapoj-space-3);
}

.agent-rating-chart__title {
  margin: 0;
  color: var(--kapoj-text);
  font-size: 1rem;
  font-weight: 600;
}

.agent-rating-chart__hint {
  margin: var(--kapoj-space-1) 0 0;
  color: var(--kapoj-text-secondary);
  font-size: 0.8125rem;
}

.agent-rating-chart__current {
  margin: 0;
  color: var(--kapoj-text-secondary);
  font-size: 0.8125rem;
}

.agent-rating-chart__current strong {
  color: var(--kapoj-text);
  font-size: 1rem;
}

.agent-rating-chart__single {
  padding: var(--kapoj-space-3);
  margin: 0;
  color: var(--kapoj-text-secondary);
  font-size: 0.875rem;
  background: var(--kapoj-bg-elevated);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-md);
}

.agent-rating-chart__figure {
  padding: var(--kapoj-space-2) var(--kapoj-space-3);
  margin: 0;
  background: var(--kapoj-bg-elevated);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-md);
}

@media (max-width: 640px) {
  .agent-rating-chart__figure {
    padding: var(--kapoj-space-2);
  }
}
</style>
