<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'

import type { AdminStats } from '@/api/types'
import AppEmptyState from '@/components/ui/AppEmptyState.vue'
import AppSurface from '@/components/ui/AppSurface.vue'

type SeriesKey = 'visits' | 'submissions' | 'logins'
type ActivityDay = AdminStats['activityTrend'][number]

const props = defineProps<{
  days: ActivityDay[]
}>()

interface SeriesDef {
  key: SeriesKey
  label: string
}

const seriesDefs: SeriesDef[] = [
  { key: 'visits', label: '访问 IP' },
  { key: 'submissions', label: '提交' },
  { key: 'logins', label: '登录' },
]

const CHART_HEIGHT = 248
const PADDING = { top: 18, right: 18, bottom: 32, left: 44 }

const chartWrap = ref<HTMLElement | null>(null)
const svgRef = ref<SVGSVGElement | null>(null)
const chartWidth = ref(720)
const hoveredIndex = ref<number | null>(null)
let resizeObserver: ResizeObserver | null = null
let measureFrame: number | undefined

const plotWidth = computed(() => Math.max(120, chartWidth.value - PADDING.left - PADDING.right))
const plotHeight = CHART_HEIGHT - PADDING.top - PADDING.bottom
const days = computed(() => props.days)

function niceStep(raw: number): number {
  if (!Number.isFinite(raw) || raw <= 0) return 1
  const exponent = Math.floor(Math.log10(raw))
  const fraction = raw / 10 ** exponent
  if (fraction <= 1) return 10 ** exponent
  if (fraction <= 2) return 2 * 10 ** exponent
  if (fraction <= 5) return 5 * 10 ** exponent
  return 10 ** (exponent + 1)
}

const maxValue = computed(() => {
  let max = 0
  for (const day of days.value) {
    for (const def of seriesDefs) max = Math.max(max, day[def.key] ?? 0)
  }
  return max
})

const axisStep = computed(() => Math.max(1, niceStep(Math.max(1, maxValue.value) / 4)))
const yMax = computed(() => axisStep.value * 4)

const yTicks = computed(() =>
  Array.from({ length: 5 }, (_, index) => ({
    value: axisStep.value * index,
    y: yFor(axisStep.value * index),
  })),
)

function xFor(index: number): number {
  const count = days.value.length
  if (count <= 1) return PADDING.left + plotWidth.value / 2
  return PADDING.left + (index / (count - 1)) * plotWidth.value
}

function yFor(value: number): number {
  const ratio = yMax.value === 0 ? 0 : value / yMax.value
  return PADDING.top + (1 - Math.min(1, Math.max(0, ratio))) * plotHeight
}

function smoothPath(points: { x: number; y: number }[]): string {
  if (points.length === 0) return ''
  if (points.length === 1) return `M ${points[0]!.x.toFixed(2)} ${points[0]!.y.toFixed(2)}`
  const clampY = (value: number) => Math.min(PADDING.top + plotHeight, Math.max(PADDING.top, value))
  let path = `M ${points[0]!.x.toFixed(2)} ${points[0]!.y.toFixed(2)}`
  for (let i = 0; i < points.length - 1; i++) {
    const p0 = points[i - 1] ?? points[i]!
    const p1 = points[i]!
    const p2 = points[i + 1]!
    const p3 = points[i + 2] ?? p2
    const cp1x = p1.x + (p2.x - p0.x) / 6
    const cp1y = clampY(p1.y + (p2.y - p0.y) / 6)
    const cp2x = p2.x - (p3.x - p1.x) / 6
    const cp2y = clampY(p2.y - (p3.y - p1.y) / 6)
    path += ` C ${cp1x.toFixed(2)} ${cp1y.toFixed(2)}, ${cp2x.toFixed(2)} ${cp2y.toFixed(2)}, ${p2.x.toFixed(2)} ${p2.y.toFixed(2)}`
  }
  return path
}

const chartSeries = computed(() =>
  seriesDefs.map((def) => {
    const points = days.value.map((day, index) => ({
      x: xFor(index),
      y: yFor(day[def.key] ?? 0),
      value: day[def.key] ?? 0,
    }))
    return { ...def, points, path: smoothPath(points) }
  }),
)

const hoveredDay = computed<ActivityDay | null>(() => {
  if (hoveredIndex.value === null) return null
  return days.value[hoveredIndex.value] ?? null
})

const hoverX = computed(() => (hoveredIndex.value === null ? 0 : xFor(hoveredIndex.value)))

const tooltipStyle = computed(() => {
  if (hoveredIndex.value === null) return {}
  const ratio = hoverX.value / chartWidth.value
  const left = Math.min(83, Math.max(17, ratio * 100))
  return { left: `${left}%` }
})

const todayValues = computed(() => {
  const today = days.value.at(-1)
  return {
    visits: today?.visits ?? 0,
    submissions: today?.submissions ?? 0,
    logins: today?.logins ?? 0,
  }
})

const chartLabel = computed(() => {
  if (!days.value.length) return '近 7 天平台活动曲线'
  const summary = seriesDefs.map((def) => `${def.label} ${todayValues.value[def.key]}`).join('，')
  return `近 7 天平台活动曲线，今日${summary}`
})

function formatDateLabel(date: string): string {
  return date.length >= 10 ? date.slice(5) : date
}

function onPointerMove(event: PointerEvent) {
  const svg = svgRef.value
  if (!svg || days.value.length === 0) return
  const rect = svg.getBoundingClientRect()
  if (rect.width <= 0) return
  const svgX = ((event.clientX - rect.left) / rect.width) * chartWidth.value
  const ratio = (svgX - PADDING.left) / plotWidth.value
  const index = Math.round(ratio * Math.max(0, days.value.length - 1))
  hoveredIndex.value = Math.min(days.value.length - 1, Math.max(0, index))
}

function measure() {
  const width = chartWrap.value?.clientWidth ?? 0
  if (width <= 0) return
  const next = Math.max(320, Math.round(width))
  if (next !== chartWidth.value) chartWidth.value = next
}

function scheduleMeasure() {
  if (typeof requestAnimationFrame !== 'function') {
    measure()
    return
  }
  if (measureFrame !== undefined) return
  measureFrame = requestAnimationFrame(() => {
    measureFrame = undefined
    measure()
  })
}

onMounted(() => {
  measure()
  if (typeof ResizeObserver !== 'undefined' && chartWrap.value) {
    resizeObserver = new ResizeObserver(scheduleMeasure)
    resizeObserver.observe(chartWrap.value)
  } else if (typeof window !== 'undefined') {
    window.addEventListener('resize', scheduleMeasure)
  }
})

onBeforeUnmount(() => {
  resizeObserver?.disconnect()
  resizeObserver = null
  if (measureFrame !== undefined && typeof cancelAnimationFrame === 'function') {
    cancelAnimationFrame(measureFrame)
  }
  if (typeof window !== 'undefined') window.removeEventListener('resize', scheduleMeasure)
})
</script>

<template>
  <AppSurface padding="lg" class="admin-activity" data-test="admin-activity">
    <header class="admin-activity__head">
      <div>
        <h2 class="admin-activity__title">近 7 天平台活动</h2>
        <p class="admin-activity__hint">每日访问 IP、用户提交与登录次数趋势</p>
      </div>
      <div class="admin-activity__legend" aria-label="图例">
        <span v-for="def in seriesDefs" :key="def.key" class="admin-activity__legend-item">
          <i class="admin-activity__legend-dot" :class="`is-${def.key}`" aria-hidden="true" />
          <span>{{ def.label }}</span>
          <strong class="admin-activity__legend-value num">
            {{ todayValues[def.key] }}
          </strong>
          <span class="admin-activity__legend-note">今日</span>
        </span>
      </div>
    </header>

    <AppEmptyState
      v-if="!days.length"
      icon="pi pi-chart-line"
      title="暂无活动数据"
      description="平台访问、提交与登录活动会显示在这里。"
    />

    <div v-else ref="chartWrap" class="admin-activity__chart">
      <svg
        ref="svgRef"
        class="admin-activity__svg"
        :viewBox="`0 0 ${chartWidth} ${CHART_HEIGHT}`"
        role="img"
        :aria-label="chartLabel"
        @pointermove="onPointerMove"
        @pointerleave="hoveredIndex = null"
      >
        <title>{{ chartLabel }}</title>

        <g class="admin-activity__grid" aria-hidden="true">
          <template v-for="tick in yTicks" :key="tick.value">
            <line :x1="PADDING.left" :x2="PADDING.left + plotWidth" :y1="tick.y" :y2="tick.y" />
            <text
              class="admin-activity__axis-label"
              :x="PADDING.left - 8"
              :y="tick.y + 4"
              text-anchor="end"
            >
              {{ tick.value }}
            </text>
          </template>
        </g>

        <g class="admin-activity__x-axis" aria-hidden="true">
          <text
            v-for="(day, index) in days"
            :key="day.date"
            class="admin-activity__axis-label"
            :x="xFor(index)"
            :y="CHART_HEIGHT - 8"
            text-anchor="middle"
          >
            {{ formatDateLabel(day.date) }}
          </text>
        </g>

        <line
          v-if="hoveredIndex !== null"
          class="admin-activity__guide"
          :x1="hoverX"
          :x2="hoverX"
          :y1="PADDING.top"
          :y2="PADDING.top + plotHeight"
          aria-hidden="true"
        />

        <g v-for="series in chartSeries" :key="series.key" class="admin-activity__series">
          <path
            class="admin-activity__line"
            :class="`admin-activity__line--${series.key}`"
            :d="series.path"
            fill="none"
          />
          <circle
            v-for="(point, index) in series.points"
            :key="index"
            class="admin-activity__dot"
            :class="[`admin-activity__dot--${series.key}`, { 'is-active': hoveredIndex === index }]"
            :cx="point.x"
            :cy="point.y"
            :r="hoveredIndex === index ? 4.5 : 3"
          />
        </g>
      </svg>

      <div v-if="hoveredDay" class="admin-activity__tooltip" :style="tooltipStyle" role="status">
        <span class="admin-activity__tooltip-date num">{{ hoveredDay.date }}</span>
        <span v-for="def in seriesDefs" :key="def.key" class="admin-activity__tooltip-row">
          <i class="admin-activity__legend-dot" :class="`is-${def.key}`" aria-hidden="true" />
          <span>{{ def.label }}</span>
          <strong class="num">{{ hoveredDay[def.key] }}</strong>
        </span>
      </div>

      <table class="sr-only">
        <caption>
          近 7 天平台活动数据
        </caption>
        <thead>
          <tr>
            <th scope="col">日期</th>
            <th scope="col">访问 IP</th>
            <th scope="col">提交</th>
            <th scope="col">登录</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="day in days" :key="`table-${day.date}`">
            <th scope="row">{{ day.date }}</th>
            <td>{{ day.visits }}</td>
            <td>{{ day.submissions }}</td>
            <td>{{ day.logins }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </AppSurface>
</template>

<style scoped>
.admin-activity {
  --activity-visits: var(--kapoj-info);
  --activity-submissions: var(--kapoj-success);
  --activity-logins: var(--kapoj-special);

  display: flex;
  flex-direction: column;
  gap: 14px;
  min-width: 0;
}

.admin-activity__head {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px 18px;
}

.admin-activity__title {
  margin: 0;
  color: var(--kapoj-text);
  font-size: 1rem;
  font-weight: 650;
}

.admin-activity__hint {
  margin: 3px 0 0;
  color: var(--kapoj-text-muted);
  font-size: 12px;
}

.admin-activity__legend {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 14px;
}

.admin-activity__legend-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--kapoj-text-secondary);
  font-size: 12px;
}

.admin-activity__legend-dot {
  display: inline-block;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex: 0 0 auto;
}

.admin-activity__legend-dot.is-visits {
  background: var(--activity-visits);
}

.admin-activity__legend-dot.is-submissions {
  background: var(--activity-submissions);
}

.admin-activity__legend-dot.is-logins {
  background: var(--activity-logins);
}

.admin-activity__legend-value {
  color: var(--kapoj-text);
  font-size: 12px;
  font-weight: 700;
}

.admin-activity__legend-note {
  color: var(--kapoj-text-muted);
  font-size: 10px;
}

.admin-activity__chart {
  position: relative;
  min-width: 0;
}

.admin-activity__svg {
  display: block;
  width: 100%;
  height: auto;
  overflow: visible;
  touch-action: pan-y;
}

.admin-activity__grid line {
  stroke: var(--kapoj-border);
  stroke-width: 1;
  stroke-dasharray: 3 4;
}

.admin-activity__axis-label {
  fill: var(--kapoj-text-muted);
  font-family: var(--kapoj-font-mono);
  font-size: 10px;
  font-variant-numeric: tabular-nums;
}

.admin-activity__guide {
  stroke: var(--kapoj-border-strong);
  stroke-width: 1;
  stroke-dasharray: 4 4;
}

.admin-activity__line {
  stroke-width: 2.2;
  stroke-linecap: round;
  stroke-linejoin: round;
}

.admin-activity__line--visits {
  stroke: var(--activity-visits);
}

.admin-activity__line--submissions {
  stroke: var(--activity-submissions);
}

.admin-activity__line--logins {
  stroke: var(--activity-logins);
}

.admin-activity__dot {
  stroke: var(--kapoj-surface);
  stroke-width: 1.5;
  transition: r var(--kapoj-transition);
}

.admin-activity__dot--visits {
  fill: var(--activity-visits);
}

.admin-activity__dot--submissions {
  fill: var(--activity-submissions);
}

.admin-activity__dot--logins {
  fill: var(--activity-logins);
}

.admin-activity__tooltip {
  position: absolute;
  top: 4px;
  z-index: 2;
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 132px;
  padding: 9px 11px;
  pointer-events: none;
  background: var(--kapoj-bg-elevated);
  border: 1px solid var(--kapoj-border-strong);
  border-radius: var(--kapoj-radius-md);
  box-shadow: var(--kapoj-shadow-md);
  transform: translateX(-50%);
}

.admin-activity__tooltip-date {
  color: var(--kapoj-text-muted);
  font-size: 11px;
}

.admin-activity__tooltip-row {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--kapoj-text-secondary);
  font-size: 12px;
}

.admin-activity__tooltip-row strong {
  margin-left: auto;
  color: var(--kapoj-text);
  font-weight: 700;
}

@media (max-width: 640px) {
  .admin-activity__legend {
    gap: 6px 10px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .admin-activity__dot {
    transition: none;
  }
}
</style>
