<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import Button from 'primevue/button'

import { getAdminSystem } from '@/api/admin'
import type { AdminSystemStatus } from '@/api/types'
import AppErrorState from '@/components/ui/AppErrorState.vue'
import AppLoadingState from '@/components/ui/AppLoadingState.vue'
import AppSurface from '@/components/ui/AppSurface.vue'
import { formatBytes, formatDateTime, formatUptime } from '@/utils/format'

const POLL_INTERVAL = 10_000

const system = ref<AdminSystemStatus | null>(null)
const loading = ref(false)
const error = ref('')
let timer: number | undefined
let latest = 0

async function load() {
  if (loading.value) return
  const seq = ++latest
  loading.value = true
  try {
    const data = await getAdminSystem()
    if (seq !== latest) return
    system.value = data
    error.value = ''
  } catch {
    if (seq !== latest) return
    error.value = system.value ? '更新失败，显示上次数据' : '加载系统状态失败，请稍后再试'
  } finally {
    if (seq === latest) loading.value = false
  }
}

onMounted(() => {
  void load()
  timer = window.setInterval(() => {
    if (document.visibilityState === 'visible') void load()
  }, POLL_INTERVAL)
})

onBeforeUnmount(() => {
  latest += 1
  if (timer !== undefined) window.clearInterval(timer)
})

function percentText(value: number | null): string {
  return value == null ? '不可用' : `${value.toFixed(1)}%`
}

function bytesText(value: number | null): string {
  return value == null ? '不可用' : formatBytes(value)
}

function loadText(): string {
  const { load1, load5, load15 } = system.value?.cpu ?? {
    load1: null,
    load5: null,
    load15: null,
  }
  if (load1 == null || load5 == null || load15 == null) return '负载 不可用'
  return `负载 ${load1.toFixed(2)} / ${load5.toFixed(2)} / ${load15.toFixed(2)}`
}

function meterWidth(value: number | null): string {
  return `${Math.min(100, Math.max(0, value ?? 0))}%`
}

function meterClass(value: number | null): string {
  if (value == null) return 'is-unknown'
  if (value >= 90) return 'is-danger'
  if (value >= 70) return 'is-warning'
  return 'is-ok'
}
</script>

<template>
  <AppSurface padding="lg" class="admin-system" data-test="admin-system">
    <header class="admin-system__head">
      <div>
        <h2 class="admin-system__title">系统状态</h2>
        <p class="admin-system__hint">部署服务器资源使用情况</p>
      </div>
      <Button
        label="刷新"
        icon="pi pi-refresh"
        severity="secondary"
        outlined
        size="small"
        :loading="loading"
        @click="load"
      />
    </header>

    <AppLoadingState v-if="loading && !system" label="正在加载系统状态" />
    <AppErrorState
      v-else-if="error && !system"
      :description="error"
      @retry="load"
    />

    <template v-else-if="system">
      <p v-if="error" class="admin-system__warning" role="status">{{ error }}</p>

      <div class="admin-system__grid">
        <section class="admin-system__metric" data-test="system-cpu">
          <header class="admin-system__metric-head">
            <span>CPU</span>
            <strong v-if="system.cpu.usagePercent != null" class="num">
              {{ percentText(system.cpu.usagePercent) }}
            </strong>
            <strong v-else class="admin-system__unavailable" data-test="metric-unavailable">
              不可用
            </strong>
          </header>
          <div
            class="admin-system__meter"
            :class="meterClass(system.cpu.usagePercent)"
            aria-hidden="true"
          >
            <span :style="{ width: meterWidth(system.cpu.usagePercent) }" />
          </div>
          <p class="admin-system__detail">
            {{ system.cpu.cores }} 核 · {{ loadText() }}
          </p>
        </section>

        <section class="admin-system__metric" data-test="system-memory">
          <header class="admin-system__metric-head">
            <span>内存</span>
            <strong v-if="system.memory.usagePercent != null" class="num">
              {{ percentText(system.memory.usagePercent) }}
            </strong>
            <strong v-else class="admin-system__unavailable" data-test="metric-unavailable">
              不可用
            </strong>
          </header>
          <div
            class="admin-system__meter"
            :class="meterClass(system.memory.usagePercent)"
            aria-hidden="true"
          >
            <span :style="{ width: meterWidth(system.memory.usagePercent) }" />
          </div>
          <p class="admin-system__detail">
            已用 {{ bytesText(system.memory.usedBytes) }} /
            {{ bytesText(system.memory.totalBytes) }}
          </p>
        </section>

        <section class="admin-system__metric" data-test="system-disk">
          <header class="admin-system__metric-head">
            <span>磁盘</span>
            <strong v-if="system.disk.usagePercent != null" class="num">
              {{ percentText(system.disk.usagePercent) }}
            </strong>
            <strong v-else class="admin-system__unavailable" data-test="metric-unavailable">
              不可用
            </strong>
          </header>
          <div
            class="admin-system__meter"
            :class="meterClass(system.disk.usagePercent)"
            aria-hidden="true"
          >
            <span :style="{ width: meterWidth(system.disk.usagePercent) }" />
          </div>
          <p class="admin-system__detail">
            已用 {{ bytesText(system.disk.usedBytes) }} /
            {{ bytesText(system.disk.totalBytes) }} · {{ system.disk.path }}
          </p>
        </section>
      </div>

      <dl class="admin-system__meta">
        <div>
          <dt>实例</dt>
          <dd>{{ system.hostname }}</dd>
        </div>
        <div>
          <dt>平台</dt>
          <dd>{{ system.os }}/{{ system.arch }}</dd>
        </div>
        <div>
          <dt>运行时长</dt>
          <dd>
            <span v-if="system.uptimeSeconds == null" data-test="metric-unavailable">不可用</span>
            <span v-else>{{ formatUptime(system.uptimeSeconds) }}</span>
          </dd>
        </div>
        <div>
          <dt>更新于</dt>
          <dd>{{ formatDateTime(system.collectedAt) }}</dd>
        </div>
      </dl>
    </template>
  </AppSurface>
</template>

<style scoped>
.admin-system {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-4);
  min-width: 0;
}

.admin-system__head {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--kapoj-space-3);
}

.admin-system__title {
  margin: 0;
  color: var(--kapoj-text);
  font-size: 1rem;
  font-weight: 600;
}

.admin-system__hint {
  margin: var(--kapoj-space-1) 0 0;
  color: var(--kapoj-text-secondary);
  font-size: 0.8125rem;
}

.admin-system__warning {
  margin: 0;
  color: var(--kapoj-warning);
  font-size: 0.8125rem;
}

.admin-system__grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(190px, 1fr));
  gap: var(--kapoj-space-3);
}

.admin-system__metric {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-2);
  min-width: 0;
  padding: var(--kapoj-space-3);
  background: var(--kapoj-bg-elevated);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-md);
}

.admin-system__metric-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: var(--kapoj-space-2);
  color: var(--kapoj-text-secondary);
  font-size: 0.8125rem;
}

.admin-system__metric-head strong {
  color: var(--kapoj-text);
  font-size: 1.05rem;
}

.admin-system__unavailable {
  color: var(--kapoj-text-muted) !important;
  font-size: 0.8125rem !important;
  font-weight: 500 !important;
}

.admin-system__meter {
  height: 8px;
  overflow: hidden;
  background: var(--kapoj-surface-raised);
  border-radius: 999px;
}

.admin-system__meter span {
  display: block;
  height: 100%;
  background: var(--kapoj-success);
  border-radius: inherit;
  transition: width var(--kapoj-transition);
}

.admin-system__meter.is-warning span {
  background: var(--kapoj-warning);
}

.admin-system__meter.is-danger span {
  background: var(--kapoj-danger);
}

.admin-system__meter.is-unknown span {
  width: 0 !important;
}

.admin-system__detail {
  margin: 0;
  overflow: hidden;
  color: var(--kapoj-text-muted);
  font-family: var(--kapoj-font-mono);
  font-size: 0.75rem;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.admin-system__meta {
  display: flex;
  flex-wrap: wrap;
  gap: var(--kapoj-space-2) var(--kapoj-space-5);
  padding: var(--kapoj-space-3) 0 0;
  margin: 0;
  border-top: 1px solid var(--kapoj-border);
}

.admin-system__meta div {
  display: flex;
  align-items: baseline;
  gap: var(--kapoj-space-2);
  min-width: 0;
}

.admin-system__meta dt {
  color: var(--kapoj-text-muted);
  font-size: 0.75rem;
}

.admin-system__meta dd {
  margin: 0;
  overflow: hidden;
  color: var(--kapoj-text-secondary);
  font-family: var(--kapoj-font-mono);
  font-size: 0.75rem;
  text-overflow: ellipsis;
  white-space: nowrap;
}

@media (prefers-reduced-motion: reduce) {
  .admin-system__meter span {
    transition: none;
  }
}
</style>
