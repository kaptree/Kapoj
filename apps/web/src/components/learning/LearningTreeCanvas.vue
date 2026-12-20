<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useId, watch } from 'vue'
import Button from 'primevue/button'

import type { LearningPathNodeItem, LearningNodeStatus } from '@/api/types'
import LearningTreeLeaves from './LearningTreeLeaves.vue'
import LearningTreeNode from './LearningTreeNode.vue'
import { buildLearningTreeLayout, computeLearningTreeFitScale } from '@/utils/learningTreeLayout'

const props = defineProps<{
  nodes: LearningPathNodeItem[]
  pathId: number
  selectedId: number | null
}>()

const emit = defineEmits<{
  select: [node: LearningPathNodeItem]
  more: [node: LearningPathNodeItem]
}>()

const MAX_ZOOM = 3
const LABEL_VISIBILITY_SCALE = 0.55

const viewport = ref<HTMLDivElement | null>(null)
const viewportSize = ref({ width: 0, height: 0 })
const zoom = ref(1)
const offset = ref({ x: 0, y: 0 })
const dragging = ref(false)
const userAdjusted = ref(false)
const gridId = `tree-grid-${useId()}`

const layout = computed(() => buildLearningTreeLayout(props.nodes))
const fitScale = computed(() =>
  computeLearningTreeFitScale(
    layout.value.width,
    layout.value.height,
    viewportSize.value.width,
    viewportSize.value.height,
  ),
)
const minZoom = computed(() => Math.max(0.08, Math.min(1, fitScale.value) * 0.6))
const showLabels = computed(() => zoom.value >= LABEL_VISIBILITY_SCALE)
const zoomPercent = computed(() => `${Math.round(zoom.value * 100)}%`)

const stageStyle = computed(() => ({
  width: `${layout.value.width}px`,
  height: `${layout.value.height}px`,
  transform: `translate(${offset.value.x}px, ${offset.value.y}px) scale(${zoom.value})`,
}))

const selectedLeaf = computed(() =>
  layout.value.nodes.find((item) => item.id === props.selectedId && item.children.length === 0),
)

const legendItems: Array<{ status: LearningNodeStatus; label: string }> = [
  { status: 'completed', label: '已完成' },
  { status: 'active', label: '进行中' },
  { status: 'locked', label: '未解锁' },
]

let resizeObserver: ResizeObserver | undefined
let panPointerId: number | null = null
let panStart = { x: 0, y: 0, offsetX: 0, offsetY: 0 }

function clampScale(value: number): number {
  return Math.min(MAX_ZOOM, Math.max(minZoom.value, value))
}

function computeFitTransform() {
  const width = viewportSize.value.width
  const height = viewportSize.value.height
  if (width <= 0 || height <= 0) {
    zoom.value = 1
    offset.value = { x: 0, y: 0 }
    return
  }
  const nextZoom = computeLearningTreeFitScale(
    layout.value.width,
    layout.value.height,
    width,
    height,
  )
  zoom.value = nextZoom
  offset.value = {
    x: (width - layout.value.width * nextZoom) / 2,
    y: (height - layout.value.height * nextZoom) / 2,
  }
}

function fitToViewport() {
  userAdjusted.value = false
  computeFitTransform()
}

function updateViewportSize() {
  if (!viewport.value) return
  const width = viewport.value.clientWidth
  const height = viewport.value.clientHeight
  const changed = width !== viewportSize.value.width || height !== viewportSize.value.height
  viewportSize.value = { width, height }
  if (changed && !userAdjusted.value) computeFitTransform()
}

function zoomAt(px: number, py: number, factor: number) {
  const current = zoom.value
  const next = clampScale(current * factor)
  if (next === current) return
  const contentX = (px - offset.value.x) / current
  const contentY = (py - offset.value.y) / current
  zoom.value = next
  offset.value = {
    x: px - contentX * next,
    y: py - contentY * next,
  }
  userAdjusted.value = true
}

function zoomBy(factor: number) {
  zoomAt(viewportSize.value.width / 2, viewportSize.value.height / 2, factor)
}

function onWheel(event: WheelEvent) {
  event.preventDefault()
  if (!viewport.value) return
  const rect = viewport.value.getBoundingClientRect()
  const px = event.clientX - rect.left
  const py = event.clientY - rect.top
  const delta = event.deltaMode === 1 ? event.deltaY * 16 : event.deltaY
  const factor = Math.exp(-delta * 0.0015)
  zoomAt(px, py, factor)
}

function beginPan(event: PointerEvent) {
  if (event.button !== 0) return
  const target = event.target as HTMLElement | null
  if (target?.closest('button, a')) return
  dragging.value = true
  panPointerId = event.pointerId
  panStart = {
    x: event.clientX,
    y: event.clientY,
    offsetX: offset.value.x,
    offsetY: offset.value.y,
  }
  ;(event.currentTarget as HTMLElement | null)?.setPointerCapture?.(event.pointerId)
}

function onPointerMove(event: PointerEvent) {
  if (!dragging.value || panPointerId !== event.pointerId) return
  offset.value = {
    x: panStart.offsetX + (event.clientX - panStart.x),
    y: panStart.offsetY + (event.clientY - panStart.y),
  }
  userAdjusted.value = true
}

function endPan(event: PointerEvent) {
  if (panPointerId !== null && event.pointerId === panPointerId) {
    ;(event.currentTarget as HTMLElement | null)?.releasePointerCapture?.(event.pointerId)
  }
  dragging.value = false
  panPointerId = null
}

watch(
  layout,
  () => {
    if (!userAdjusted.value) {
      void nextTick(computeFitTransform)
    } else {
      zoom.value = clampScale(zoom.value)
    }
  },
  { flush: 'post' },
)

onMounted(async () => {
  await nextTick()
  updateViewportSize()
  if (typeof ResizeObserver !== 'undefined' && viewport.value) {
    resizeObserver = new ResizeObserver(updateViewportSize)
    resizeObserver.observe(viewport.value)
  }
  computeFitTransform()
  viewport.value?.addEventListener('wheel', onWheel, { passive: false })
})

onBeforeUnmount(() => {
  resizeObserver?.disconnect()
  viewport.value?.removeEventListener('wheel', onWheel)
})
</script>

<template>
  <section class="learning-tree-canvas">
    <div
      ref="viewport"
      class="tree-viewport"
      :class="{ 'is-dragging': dragging }"
      role="group"
      aria-label="学习路线星形图"
      data-test="tree-viewport"
      @pointerdown="beginPan"
      @pointermove="onPointerMove"
      @pointerup="endPan"
      @pointercancel="endPan"
      @pointerleave="endPan"
    >
      <div class="tree-stage" :style="stageStyle" data-test="tree-stage">
        <svg
          class="tree-decoration"
          :viewBox="`0 0 ${layout.width} ${layout.height}`"
          preserveAspectRatio="none"
          aria-hidden="true"
        >
          <defs>
            <pattern :id="gridId" width="28" height="28" patternUnits="userSpaceOnUse">
              <path d="M 28 0 L 0 0 0 28" class="tree-decoration__grid-line" />
            </pattern>
          </defs>
          <rect width="100%" height="100%" :fill="`url(#${gridId})`" />
          <g class="tree-star-cores">
            <circle
              v-for="root in layout.roots"
              :key="`star-core-${root.id}`"
              class="tree-star-core"
              :cx="root.x"
              :cy="root.y"
              :r="root.size * 1.95"
            />
          </g>
        </svg>

        <svg
          class="tree-connectors"
          :viewBox="`0 0 ${layout.width} ${layout.height}`"
          preserveAspectRatio="none"
          aria-hidden="true"
        >
          <path
            v-for="edge in layout.edges"
            :key="`${edge.parentId}-${edge.childId}`"
            :d="edge.path"
            :class="`tree-edge status-${edge.status}`"
          />
        </svg>

        <LearningTreeNode
          v-for="layoutNode in layout.nodes"
          :key="layoutNode.id"
          :layout-node="layoutNode"
          :selected="layoutNode.id === selectedId"
          :show-label="showLabels"
          @select="emit('select', $event)"
        />

        <LearningTreeLeaves
          v-if="selectedLeaf"
          :layout-node="selectedLeaf"
          :problems="selectedLeaf.node.problems"
          :canvas-width="layout.width"
          :canvas-height="layout.height"
          @more="emit('more', $event)"
        />
      </div>

      <div class="tree-controls" aria-label="缩放控制" @pointerdown.stop>
        <Button
          type="button"
          icon="pi pi-minus"
          text
          rounded
          size="small"
          aria-label="缩小"
          data-test="tree-zoom-out"
          @click="zoomBy(0.8)"
        />
        <span class="tree-zoom-label" data-test="tree-zoom-label">{{ zoomPercent }}</span>
        <Button
          type="button"
          icon="pi pi-plus"
          text
          rounded
          size="small"
          aria-label="放大"
          data-test="tree-zoom-in"
          @click="zoomBy(1.25)"
        />
        <Button
          type="button"
          icon="pi pi-expand"
          text
          rounded
          size="small"
          aria-label="重置适配画布"
          data-test="tree-reset-zoom"
          @click="fitToViewport"
        />
      </div>
      <span class="tree-hint">滚轮缩放 · 拖动平移</span>
    </div>

    <ul class="tree-legend" aria-label="节点状态图例">
      <li v-for="item in legendItems" :key="item.status" :class="`status-${item.status}`">
        <span class="tree-legend__dot" aria-hidden="true" />
        {{ item.label }}
      </li>
      <li class="tree-legend__leaf-item">
        <span class="tree-legend__leaf" aria-hidden="true">✓</span>
        已通过题目
      </li>
    </ul>
  </section>
</template>

<style scoped>
.learning-tree-canvas {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: var(--kapoj-space-3);
}

.tree-viewport {
  position: relative;
  width: 100%;
  height: min(74vh, 760px);
  min-height: 380px;
  overflow: hidden;
  cursor: grab;
  touch-action: none;
  overscroll-behavior: contain;
  background:
    radial-gradient(ellipse at 50% 50%, var(--kapoj-tree-glow), transparent 58%),
    var(--kapoj-bg-elevated);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-lg);
  user-select: none;
}

.tree-viewport.is-dragging {
  cursor: grabbing;
}

.tree-stage {
  position: absolute;
  top: 0;
  left: 0;
  transform-origin: 0 0;
  will-change: transform;
}

.tree-decoration,
.tree-connectors {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  overflow: visible;
  pointer-events: none;
}

.tree-decoration {
  z-index: 0;
}

.tree-decoration__grid-line {
  fill: none;
  stroke: var(--kapoj-tree-grid);
  stroke-width: 0.8;
}

.tree-star-core {
  fill: none;
  stroke: var(--kapoj-tree-branch-active);
  stroke-width: 1.4;
  opacity: 0.22;
  transform-box: fill-box;
  transform-origin: center;
  animation: tree-star-pulse 3.8s ease-in-out infinite alternate;
}

.tree-connectors {
  z-index: 1;
}

.tree-edge {
  fill: none;
  stroke: var(--kapoj-tree-branch);
  stroke-linecap: round;
  stroke-width: 3.5;
  opacity: 0.68;
}

.tree-edge.status-completed {
  stroke: var(--kapoj-tree-branch-done);
}

.tree-edge.status-active {
  stroke: var(--kapoj-tree-branch-active);
  stroke-dasharray: 7 5;
  animation: tree-flow 3s linear infinite;
}

.tree-edge.status-locked {
  stroke: var(--kapoj-tree-branch-locked);
  stroke-dasharray: 3 7;
}

.tree-controls {
  position: absolute;
  top: 10px;
  right: 10px;
  z-index: 6;
  display: inline-flex;
  align-items: center;
  gap: 2px;
  padding: 3px;
  background: color-mix(in srgb, var(--kapoj-surface) 92%, transparent);
  border: 1px solid var(--kapoj-border);
  border-radius: 999px;
  box-shadow: var(--kapoj-shadow-sm);
  backdrop-filter: blur(8px);
}

.tree-zoom-label {
  min-width: 38px;
  color: var(--kapoj-text-secondary);
  font-family: var(--kapoj-font-mono);
  font-size: 10px;
  text-align: center;
}

.tree-hint {
  position: absolute;
  bottom: 10px;
  left: 12px;
  z-index: 6;
  padding: 2px 8px;
  color: var(--kapoj-text-muted);
  font-size: 10px;
  pointer-events: none;
  background: color-mix(in srgb, var(--kapoj-bg-elevated) 78%, transparent);
  border-radius: 999px;
}

.tree-legend {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--kapoj-space-2) var(--kapoj-space-4);
  margin: 0;
  padding: 0 var(--kapoj-space-1);
  color: var(--kapoj-text-secondary);
  font-size: 11px;
  list-style: none;
}

.tree-legend li {
  display: inline-flex;
  align-items: center;
  gap: 7px;
}

.tree-legend__dot {
  width: 9px;
  height: 9px;
  background: var(--kapoj-tree-branch-active);
  border-radius: 50%;
  box-shadow: 0 0 8px var(--kapoj-tree-glow);
}

.tree-legend .status-completed .tree-legend__dot {
  background: var(--kapoj-tree-branch-done);
}

.tree-legend .status-locked .tree-legend__dot {
  background: var(--kapoj-tree-branch-locked);
}

.tree-legend__leaf {
  display: inline-grid;
  width: 16px;
  height: 16px;
  color: var(--kapoj-tree-branch-done);
  font-size: 10px;
  font-weight: 800;
  place-items: center;
  border: 1px solid var(--kapoj-tree-branch-done);
  border-radius: 50%;
}

@keyframes tree-flow {
  to {
    stroke-dashoffset: -24;
  }
}

@keyframes tree-star-pulse {
  from {
    opacity: 0.12;
  }

  to {
    opacity: 0.34;
  }
}

@media (max-width: 640px) {
  .tree-viewport {
    height: min(68vh, 620px);
    min-height: 360px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .tree-edge.status-active,
  .tree-star-core {
    animation: none;
  }
}
</style>
