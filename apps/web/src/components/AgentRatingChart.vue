<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import { getAgentRatingHistory } from '@/api/agents'
import type { AgentRatingRow } from '@/api/types'
import AppEmptyState from '@/components/ui/AppEmptyState.vue'
import AppErrorState from '@/components/ui/AppErrorState.vue'
import AppLoadingState from '@/components/ui/AppLoadingState.vue'
import AppSurface from '@/components/ui/AppSurface.vue'
import { formatDateTime } from '@/utils/format'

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

const CHART_HEIGHT = 280
const MARGIN = { top: 36, right: 32, bottom: 56, left: 62 }

const containerRef = ref<HTMLElement | null>(null)
const containerWidth = ref(720)
const hoverIndex = ref<number | null>(null)
let resizeObserver: ResizeObserver | null = null

onMounted(() => {
  if (typeof ResizeObserver === 'undefined' || !containerRef.value) return
  resizeObserver = new ResizeObserver((entries) => {
    const width = entries[0]?.contentRect.width
    if (width && width > 0) containerWidth.value = Math.floor(width)
  })
  resizeObserver.observe(containerRef.value)
})

onBeforeUnmount(() => {
  resizeObserver?.disconnect()
  resizeObserver = null
})

/** Chronological order: the API returns newest first. */
const series = computed(() =>
  [...rows.value].reverse().map((row) => ({
    rating: row.ratingAfter,
    delta: row.delta,
    createdAt: row.createdAt,
    kind: row.kind,
    title: row.problemTitle,
  })),
)
const values = computed(() => series.value.map((point) => point.rating))

/** Smallest "nice" step (1, 2, 2.5, 5 × 10^n) that yields about `count` ticks. */
function niceStep(range: number, count: number): number {
  const raw = range / count
  const magnitude = 10 ** Math.floor(Math.log10(raw))
  const normalized = raw / magnitude
  const nice =
    normalized <= 1 ? 1 : normalized <= 2 ? 2 : normalized <= 2.5 ? 2.5 : normalized <= 5 ? 5 : 10
  return nice * magnitude
}

const yScale = computed(() => {
  const list = values.value
  if (list.length === 0) return { min: 0, max: 1, ticks: [] as number[] }
  let min = Math.min(...list)
  let max = Math.max(...list)
  if (min === max) {
    min -= 10
    max += 10
  }
  const step = niceStep(max - min, 4)
  const low = Math.floor(min / step) * step
  const high = Math.ceil(max / step) * step
  const ticks: number[] = []
  for (let v = low; v <= high + step / 2; v += step) ticks.push(Math.round(v * 1000) / 1000)
  return { min: low, max: high, ticks }
})

const plot = computed(() => ({
  width: Math.max(containerWidth.value, 280),
  height: CHART_HEIGHT,
  innerWidth: Math.max(containerWidth.value, 280) - MARGIN.left - MARGIN.right,
  innerHeight: CHART_HEIGHT - MARGIN.top - MARGIN.bottom,
}))

function xAt(index: number): number {
  const count = series.value.length
  if (count <= 1) return MARGIN.left + plot.value.innerWidth / 2
  return MARGIN.left + (index / (count - 1)) * plot.value.innerWidth
}

function yAt(value: number): number {
  const { min, max } = yScale.value
  const ratio = (value - min) / (max - min || 1)
  return MARGIN.top + (1 - ratio) * plot.value.innerHeight
}

const points = computed(() =>
  series.value.map((point, index) => ({ x: xAt(index), y: yAt(point.rating), index })),
)

const polyline = computed(() =>
  points.value.map((p) => `${p.x.toFixed(2)},${p.y.toFixed(2)}`).join(' '),
)

const areaPath = computed(() => {
  const list = points.value
  if (list.length === 0) return ''
  const baseline = MARGIN.top + plot.value.innerHeight
  const line = list
    .map((p, i) => `${i === 0 ? 'M' : 'L'}${p.x.toFixed(2)},${p.y.toFixed(2)}`)
    .join(' ')
  const last = list[list.length - 1]!
  const first = list[0]!
  return `${line} L${last.x.toFixed(2)},${baseline} L${first.x.toFixed(2)},${baseline} Z`
})

const xLabels = computed(() => {
  const count = series.value.length
  if (count === 0) return []
  const indices = new Set<number>([0, count - 1])
  if (count > 2) indices.add(Math.floor((count - 1) / 2))
  if (count > 6) {
    indices.add(Math.round((count - 1) / 4))
    indices.add(Math.round(((count - 1) * 3) / 4))
  }
  return [...indices]
    .sort((a, b) => a - b)
    .map((index) => ({ x: xAt(index), label: shortDate(series.value[index]!.createdAt) }))
})

function shortDate(iso: string): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return ''
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

function deltaText(delta: number): string {
  return delta > 0 ? `+${delta}` : String(delta)
}

const hovered = computed(() => {
  const index = hoverIndex.value
  if (index === null) return null
  const point = series.value[index]
  const coord = points.value[index]
  if (!point || !coord) return null
  return { ...point, x: coord.x, y: coord.y }
})

const tooltipStyle = computed(() => {
  const h = hovered.value
  if (!h) return {}
  const left = Math.min(Math.max(h.x, 90), plot.value.width - 90)
  return { left: `${(left / plot.value.width) * 100}%`, top: `${(h.y / plot.value.height) * 100}%` }
})

function onPointerMove(event: PointerEvent) {
  const svg = event.currentTarget as SVGElement
  const rect = svg.getBoundingClientRect()
  const x = ((event.clientX - rect.left) / rect.width) * plot.value.width
  const count = series.value.length
  if (count === 0) return
  let nearest = 0
  let best = Infinity
  for (let i = 0; i < count; i += 1) {
    const d = Math.abs(xAt(i) - x)
    if (d < best) {
      best = d
      nearest = i
    }
  }
  hoverIndex.value = nearest
}

function clearHover() {
  hoverIndex.value = null
}

const lastPoint = computed(() => series.value[series.value.length - 1])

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

    <div v-else ref="containerRef" class="agent-rating-chart__plot">
      <svg
        class="rating-chart"
        :viewBox="`0 0 ${plot.width} ${plot.height}`"
        :width="plot.width"
        :height="plot.height"
        role="img"
        :aria-label="chartLabel"
        @pointermove="onPointerMove"
        @pointerleave="clearHover"
      >
        <title>{{ chartLabel }}</title>
        <defs>
          <linearGradient id="rating-area-fill" x1="0" x2="0" y1="0" y2="1">
            <stop offset="0%" stop-color="var(--kapoj-primary)" stop-opacity="0.28" />
            <stop offset="100%" stop-color="var(--kapoj-primary)" stop-opacity="0" />
          </linearGradient>
        </defs>

        <g class="rating-chart__grid" aria-hidden="true">
          <g v-for="tick in yScale.ticks" :key="`y-${tick}`">
            <line
              :x1="MARGIN.left"
              :x2="plot.width - MARGIN.right"
              :y1="yAt(tick)"
              :y2="yAt(tick)"
            />
            <text :x="MARGIN.left - 10" :y="yAt(tick) + 4" text-anchor="end">{{ tick }}</text>
          </g>
        </g>

        <line
          class="rating-chart__axis"
          :x1="MARGIN.left"
          :x2="plot.width - MARGIN.right"
          :y1="MARGIN.top + plot.innerHeight"
          :y2="MARGIN.top + plot.innerHeight"
        />

        <g class="rating-chart__xaxis" aria-hidden="true">
          <text
            v-for="(tick, index) in xLabels"
            :key="`x-${index}`"
            :x="tick.x"
            :y="MARGIN.top + plot.innerHeight + 20"
            :text-anchor="index === 0 ? 'start' : index === xLabels.length - 1 ? 'end' : 'middle'"
          >
            {{ tick.label }}
          </text>
          <text
            :x="plot.width - MARGIN.right"
            :y="MARGIN.top + plot.innerHeight + 42"
            text-anchor="end"
            class="rating-chart__axis-title"
          >
            时间（按 Rating 变化先后，共 {{ series.length }} 次）
          </text>
        </g>

        <text
          class="rating-chart__axis-title"
          :x="MARGIN.left - 12"
          :y="MARGIN.top - 16"
          text-anchor="end"
        >
          Rating
        </text>

        <path class="rating-chart__area" :d="areaPath" fill="url(#rating-area-fill)" />
        <polyline class="rating-chart__line" :points="polyline" fill="none" />

        <circle
          v-for="p in points"
          :key="`dot-${p.index}`"
          class="rating-chart__dot"
          :class="{ 'is-hovered': hoverIndex === p.index }"
          :cx="p.x"
          :cy="p.y"
          r="3.5"
        />

        <g v-if="lastPoint && points.length" class="rating-chart__latest">
          <circle
            :cx="points[points.length - 1]!.x"
            :cy="points[points.length - 1]!.y"
            r="7"
            class="rating-chart__halo"
          />
          <text
            :x="points[points.length - 1]!.x"
            :y="points[points.length - 1]!.y - 14"
            text-anchor="end"
          >
            {{ lastPoint?.rating }}
          </text>
        </g>

        <line
          v-if="hovered"
          class="rating-chart__cursor"
          :x1="hovered.x"
          :x2="hovered.x"
          :y1="MARGIN.top"
          :y2="MARGIN.top + plot.innerHeight"
        />
      </svg>

      <div
        v-if="hovered"
        class="rating-chart__tooltip"
        :style="tooltipStyle"
        data-test="agent-chart-tooltip"
      >
        <strong class="num">{{ hovered.rating }}</strong>
        <span :class="hovered.delta >= 0 ? 'is-up' : 'is-down'" class="num">
          {{ deltaText(hovered.delta) }}
        </span>
        <span class="rating-chart__tooltip-meta">{{ formatDateTime(hovered.createdAt) }}</span>
        <span v-if="hovered.title" class="rating-chart__tooltip-meta">{{ hovered.title }}</span>
      </div>
    </div>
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
  color: var(--kapoj-primary);
  font-size: 1.05rem;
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

.agent-rating-chart__plot {
  position: relative;
  width: 100%;
  min-width: 0;
  padding: var(--kapoj-space-2) 0 0;
  background: var(--kapoj-bg);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-md);
}

.rating-chart {
  display: block;
  width: 100%;
  height: auto;
  overflow: visible;
  cursor: crosshair;
  touch-action: pan-y;
}

.rating-chart text {
  fill: var(--kapoj-text-muted);
  font-family: var(--kapoj-font-mono);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}

.rating-chart__grid line {
  stroke: var(--kapoj-border);
  stroke-dasharray: 3 4;
}

.rating-chart__axis {
  stroke: var(--kapoj-border-strong);
}

.rating-chart__axis-title {
  fill: var(--kapoj-text-secondary) !important;
  font-size: 11px !important;
}

.rating-chart__line {
  stroke: var(--kapoj-primary);
  stroke-width: 2.25;
  stroke-linecap: round;
  stroke-linejoin: round;
  filter: drop-shadow(0 0 6px color-mix(in srgb, var(--kapoj-primary) 45%, transparent));
}

.rating-chart__dot {
  fill: var(--kapoj-bg-elevated);
  stroke: var(--kapoj-primary);
  stroke-width: 1.75;
  transition: r var(--kapoj-transition);
}

.rating-chart__dot.is-hovered {
  r: 5.5;
  fill: var(--kapoj-primary);
}

.rating-chart__halo {
  fill: color-mix(in srgb, var(--kapoj-primary) 22%, transparent);
  stroke: var(--kapoj-primary);
  stroke-width: 2;
}

.rating-chart__latest text {
  fill: var(--kapoj-text) !important;
  font-size: 12px !important;
  font-weight: 700;
}

.rating-chart__cursor {
  stroke: var(--kapoj-border-strong);
  stroke-dasharray: 2 3;
}

.rating-chart__tooltip {
  position: absolute;
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 140px;
  padding: 8px 10px;
  transform: translate(-50%, calc(-100% - 14px));
  pointer-events: none;
  color: var(--kapoj-text);
  font-size: 12px;
  background: var(--kapoj-surface-raised);
  border: 1px solid var(--kapoj-border-strong);
  border-radius: var(--kapoj-radius-sm);
  box-shadow: var(--kapoj-shadow-md);
}

.rating-chart__tooltip strong {
  font-size: 14px;
}

.rating-chart__tooltip .is-up {
  color: var(--kapoj-success);
}

.rating-chart__tooltip .is-down {
  color: var(--kapoj-danger);
}

.rating-chart__tooltip-meta {
  color: var(--kapoj-text-muted);
  font-size: 11px;
}

@media (max-width: 640px) {
  .agent-rating-chart__plot {
    padding: var(--kapoj-space-1) 0 0;
  }
}

@media (prefers-reduced-motion: reduce) {
  .rating-chart__dot {
    transition: none;
  }
}
</style>
