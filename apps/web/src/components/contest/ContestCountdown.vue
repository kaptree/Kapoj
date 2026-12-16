<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'

type CountdownPhase = 'upcoming' | 'running' | 'ended'

interface CountdownState {
  phase: CountdownPhase
  parts: { days: string; hours: string; minutes: string; seconds: string } | null
}

const props = withDefaults(
  defineProps<{
    startTime: string
    endTime: string
    serverSkewMs?: number
  }>(),
  { serverSkewMs: 0 },
)

const emit = defineEmits<{
  phaseChange: [phase: CountdownPhase]
}>()

const nowMs = ref(Date.now())
let ticker: number | undefined

function pad(value: number): string {
  return String(Math.max(0, value)).padStart(2, '0')
}

const state = computed<CountdownState | null>(() => {
  const start = new Date(props.startTime).getTime()
  const end = new Date(props.endTime).getTime()
  if (!Number.isFinite(start) || !Number.isFinite(end)) return null

  const skew = Number.isFinite(props.serverSkewMs) ? props.serverSkewMs : 0
  const serverNow = nowMs.value + skew
  let phase: CountdownPhase
  let target: number

  if (serverNow < start) {
    phase = 'upcoming'
    target = start
  } else if (serverNow < end) {
    phase = 'running'
    target = end
  } else {
    return { phase: 'ended', parts: null }
  }

  const totalSeconds = Math.max(0, Math.floor((target - serverNow) / 1000))
  return {
    phase,
    parts: {
      days: pad(Math.floor(totalSeconds / 86400)),
      hours: pad(Math.floor((totalSeconds % 86400) / 3600)),
      minutes: pad(Math.floor((totalSeconds % 3600) / 60)),
      seconds: pad(totalSeconds % 60),
    },
  }
})

const phase = computed<CountdownPhase | null>(() => state.value?.phase ?? null)

watch(phase, (next, previous) => {
  if (next && previous && next !== previous) emit('phaseChange', next)
})

onMounted(() => {
  ticker = window.setInterval(() => {
    nowMs.value = Date.now()
  }, 1000)
})

onBeforeUnmount(() => {
  if (ticker !== undefined) window.clearInterval(ticker)
})
</script>

<template>
  <div
    v-if="state"
    class="contest-countdown"
    :class="`contest-countdown--${state.phase}`"
    role="timer"
    aria-live="off"
  >
    <template v-if="state.parts">
      <span class="contest-countdown__label">
        <i
          class="pi"
          :class="state.phase === 'upcoming' ? 'pi-hourglass' : 'pi-stopwatch'"
          aria-hidden="true"
        />
        {{ state.phase === 'upcoming' ? '距离比赛开始' : '距离比赛结束' }}
      </span>
      <span class="contest-countdown__digits">
        <span class="contest-countdown__unit">
          <strong class="num">{{ state.parts.days }}</strong>
          <small>天</small>
        </span>
        <span class="contest-countdown__unit">
          <strong class="num">{{ state.parts.hours }}</strong>
          <small>小时</small>
        </span>
        <span class="contest-countdown__unit">
          <strong class="num">{{ state.parts.minutes }}</strong>
          <small>分</small>
        </span>
        <span class="contest-countdown__unit">
          <strong class="num">{{ state.parts.seconds }}</strong>
          <small>秒</small>
        </span>
      </span>
    </template>
    <span v-else class="contest-countdown__ended">
      <i class="pi pi-check-circle" aria-hidden="true" />
      比赛已结束
    </span>
  </div>
</template>

<style scoped>
.contest-countdown {
  display: inline-flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 14px;
  max-width: 100%;
  padding: 10px 14px;
  background: color-mix(in srgb, var(--kapoj-primary) 7%, var(--kapoj-surface-raised));
  border: 1px solid color-mix(in srgb, var(--kapoj-primary) 22%, var(--kapoj-border));
  border-radius: var(--kapoj-radius-lg);
}

.contest-countdown--ended {
  color: var(--kapoj-text-secondary);
  background: var(--kapoj-surface-raised);
  border-color: var(--kapoj-border);
}

.contest-countdown__label {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--kapoj-text-secondary);
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
}

.contest-countdown--running .contest-countdown__label {
  color: var(--kapoj-success);
}

.contest-countdown--upcoming .contest-countdown__label {
  color: var(--kapoj-info);
}

.contest-countdown__digits {
  display: inline-flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 6px 10px;
}

.contest-countdown__unit {
  display: inline-flex;
  align-items: baseline;
  gap: 3px;
}

.contest-countdown__unit strong {
  color: var(--kapoj-text);
  font-size: 18px;
  font-weight: 700;
  line-height: 1;
  letter-spacing: -0.02em;
}

.contest-countdown__unit small {
  color: var(--kapoj-text-muted);
  font-size: 11px;
}

.contest-countdown__ended {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--kapoj-text-secondary);
  font-size: 13px;
  font-weight: 600;
}

@media (max-width: 640px) {
  .contest-countdown {
    display: flex;
    width: 100%;
  }

  .contest-countdown__unit strong {
    font-size: 16px;
  }
}
</style>
