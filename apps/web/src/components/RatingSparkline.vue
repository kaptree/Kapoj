<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    values: number[]
    label: string
    width?: number
    height?: number
    padding?: number
  }>(),
  {
    width: 320,
    height: 80,
    padding: 10,
  },
)

interface ChartPoint {
  x: number
  y: number
}

const points = computed<ChartPoint[]>(() => {
  const values = props.values
  if (values.length < 2) return []
  const min = Math.min(...values)
  const max = Math.max(...values)
  const span = max - min
  const innerWidth = props.width - props.padding * 2
  const innerHeight = props.height - props.padding * 2
  return values.map((value, index) => ({
    x: props.padding + (index / (values.length - 1)) * innerWidth,
    y:
      span === 0
        ? props.height / 2
        : props.padding + (1 - (value - min) / span) * innerHeight,
  }))
})

const polyline = computed(() =>
  points.value.map((point) => `${point.x.toFixed(2)},${point.y.toFixed(2)}`).join(' '),
)
</script>

<template>
  <svg
    v-if="points.length > 0"
    class="rating-chart"
    :viewBox="`0 0 ${width} ${height}`"
    role="img"
    :aria-label="label"
  >
    <title>{{ label }}</title>
    <polyline class="rating-chart__line" :points="polyline" fill="none" />
    <circle
      v-for="(point, index) in points"
      :key="index"
      class="rating-chart__dot"
      :cx="point.x"
      :cy="point.y"
      r="2.5"
    />
  </svg>
</template>

<style scoped>
.rating-chart {
  display: block;
  width: 100%;
  height: auto;
  overflow: visible;
}

.rating-chart__line {
  stroke: var(--kapoj-primary);
  stroke-width: 2;
  stroke-linecap: round;
  stroke-linejoin: round;
}

.rating-chart__dot {
  fill: var(--kapoj-primary);
}
</style>
