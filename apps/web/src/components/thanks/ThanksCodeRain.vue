<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'

const props = defineProps<{ names: string[] }>()

const COLORS = ['#35cfe0', '#7ce8f1', '#a78bfa', '#94a3b8']
const COLUMN_WIDTH = 128
const NAME_GAP = 26
const NAMES_PER_COLUMN = 4

interface Column {
  x: number
  y: number
  speed: number
  color: string
  index: number
}

const prefersReducedMotion =
  typeof window !== 'undefined' &&
  (window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ?? false)

const host = ref<HTMLDivElement | null>(null)
const canvas = ref<HTMLCanvasElement | null>(null)
const staticMode = ref(prefersReducedMotion || props.names.length === 0)
const paused = ref(false)

let ctx: CanvasRenderingContext2D | null = null
let columns: Column[] = []
let width = 0
let height = 0
let raf = 0
let last = 0
let running = false
let observer: ResizeObserver | null = null

function resetColumns() {
  columns = []
  if (!width || !height) return
  const count = Math.max(1, Math.floor(width / COLUMN_WIDTH))
  const step = width / count
  for (let i = 0; i < count; i += 1) {
    columns.push({
      x: step * (i + 0.5),
      y: -Math.random() * height,
      speed: 24 + Math.random() * 48,
      color: COLORS[i % COLORS.length]!,
      index: i % Math.max(1, props.names.length),
    })
  }
}

function resize() {
  if (!host.value || !canvas.value || !ctx) return
  const rect = host.value.getBoundingClientRect()
  width = Math.max(1, rect.width)
  height = Math.max(1, rect.height)
  const dpr = Math.min(window.devicePixelRatio || 1, 2)
  canvas.value.width = Math.round(width * dpr)
  canvas.value.height = Math.round(height * dpr)
  canvas.value.style.width = `${width}px`
  canvas.value.style.height = `${height}px`
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
  resetColumns()
}

function draw() {
  if (!ctx) return
  ctx.fillStyle = 'rgba(7, 11, 18, 0.18)'
  ctx.fillRect(0, 0, width, height)
  ctx.font = '600 12px "JetBrains Mono", "SFMono-Regular", Menlo, monospace'
  ctx.textBaseline = 'middle'
  ctx.shadowBlur = 8

  for (const column of columns) {
    for (let i = 0; i < NAMES_PER_COLUMN; i += 1) {
      const name = props.names[(column.index + i) % props.names.length]
      if (!name) continue
      const y = column.y + i * NAME_GAP
      if (y < -NAME_GAP || y > height + NAME_GAP) continue
      ctx.fillStyle = i === 0 ? column.color : `${column.color}99`
      ctx.shadowColor = column.color
      ctx.fillText(name, column.x, y)
    }
  }
  ctx.shadowBlur = 0
}

function advance(dt: number) {
  if (!height) return
  for (const column of columns) {
    column.y += column.speed * dt
    const streamHeight = NAMES_PER_COLUMN * NAME_GAP
    if (column.y > height + streamHeight) {
      column.y = -streamHeight - Math.random() * height * 0.6
      column.index = (column.index + NAMES_PER_COLUMN) % Math.max(1, props.names.length)
    }
  }
}

function frame(timestamp: number) {
  if (!running) return
  const dt = Math.min((timestamp - last) / 1000, 0.05)
  last = timestamp
  if (!paused.value && !document.hidden) {
    advance(dt)
    draw()
  }
  raf = requestAnimationFrame(frame)
}

function start() {
  const el = canvas.value
  if (!el || !props.names.length) {
    staticMode.value = true
    return
  }
  try {
    ctx = el.getContext('2d')
  } catch {
    ctx = null
  }
  if (!ctx) {
    staticMode.value = true
    return
  }
  staticMode.value = false
  resize()
  running = true
  last = performance.now()
  raf = requestAnimationFrame(frame)
}

function onVisibilityChange() {
  last = performance.now()
}

onMounted(async () => {
  if (staticMode.value) return
  await nextTick()
  start()
  if (typeof ResizeObserver !== 'undefined' && host.value) {
    observer = new ResizeObserver(() => resize())
    observer.observe(host.value)
  }
  document.addEventListener('visibilitychange', onVisibilityChange)
})

watch(
  () => props.names,
  async () => {
    if (!running) {
      if (props.names.length === 0) staticMode.value = true
      return
    }
    await nextTick()
    resetColumns()
  },
)

onBeforeUnmount(() => {
  running = false
  cancelAnimationFrame(raf)
  observer?.disconnect()
  observer = null
  document.removeEventListener('visibilitychange', onVisibilityChange)
})
</script>

<template>
  <div
    ref="host"
    class="thanks-rain"
    data-test="thanks-rain"
    @mouseenter="paused = true"
    @mouseleave="paused = false"
  >
    <canvas
      v-if="!staticMode"
      ref="canvas"
      class="thanks-rain__canvas"
      data-test="thanks-canvas"
      aria-hidden="true"
    />
    <ul v-else class="thanks-rain__static" data-test="thanks-static-list">
      <li v-for="(name, index) in names" :key="`${name}-${index}`">{{ name }}</li>
    </ul>

    <p v-if="names.length === 0" class="thanks-rain__empty">名单正在整理中</p>

    <ul class="visually-hidden" data-test="thanks-donor-list">
      <li v-for="(name, index) in names" :key="`sr-${name}-${index}`">{{ name }}</li>
    </ul>
  </div>
</template>

<style scoped>
.thanks-rain {
  position: relative;
  min-height: 420px;
  overflow: hidden;
  background:
    radial-gradient(circle at 20% 10%, rgb(53 207 224 / 10%), transparent 36%),
    rgb(7 11 18 / 82%);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-lg);
  mask-image: linear-gradient(to bottom, transparent 0, #000 8%, #000 92%, transparent 100%);
}

.thanks-rain__canvas {
  position: absolute;
  inset: 0;
  display: block;
}

.thanks-rain__static {
  display: block;
  max-height: 520px;
  padding: var(--kapoj-space-5);
  margin: 0;
  overflow-y: auto;
  columns: 2;
  column-gap: var(--kapoj-space-5);
  list-style: none;
}

.thanks-rain__static li {
  padding: 4px 0;
  color: var(--kapoj-primary);
  font-family: var(--kapoj-font-mono);
  font-size: 13px;
  break-inside: avoid;
}

.thanks-rain__static li:nth-child(3n) {
  color: var(--kapoj-text-secondary);
}

.thanks-rain__static li:nth-child(4n) {
  color: var(--kapoj-special);
}

.thanks-rain__empty {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0;
  color: var(--kapoj-text-muted);
  font-family: var(--kapoj-font-mono);
  font-size: 12px;
  letter-spacing: 0.08em;
}

@media (max-width: 640px) {
  .thanks-rain {
    min-height: 340px;
  }

  .thanks-rain__static {
    columns: 1;
  }
}

@media (prefers-reduced-motion: reduce) {
  .thanks-rain {
    mask-image: none;
  }
}
</style>
