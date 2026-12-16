<script setup lang="ts">
import { computed } from 'vue'

import type { AdminStats } from '@/api/types'
import AppSurface from '@/components/ui/AppSurface.vue'

const props = defineProps<{
  ips: AdminStats['topIps']
  provinces: AdminStats['topProvinces']
}>()

interface VisitorRow {
  key: string
  primary: string
  secondary: string
  visits: number
  mono: boolean
}

interface VisitorCard {
  key: 'ips' | 'provinces'
  title: string
  hint: string
  icon: string
  emptyText: string
  rows: VisitorRow[]
  max: number
}

const cards = computed<VisitorCard[]>(() => {
  const ipRows: VisitorRow[] = (props.ips ?? []).map((item) => ({
    key: item.ip,
    primary: item.ip,
    secondary: item.province,
    visits: item.visits,
    mono: true,
  }))
  const provinceRows: VisitorRow[] = (props.provinces ?? []).map((item) => ({
    key: item.province,
    primary: item.province,
    secondary: `${item.ipCount} 个 IP`,
    visits: item.visits,
    mono: false,
  }))
  return [
    {
      key: 'ips',
      title: '访问 IP Top',
      hint: '近 7 天访问次数 Top 5',
      icon: 'pi pi-globe',
      emptyText: '暂无访问 IP 数据，站点访问后开始统计。',
      rows: ipRows,
      max: Math.max(1, ...ipRows.map((row) => row.visits)),
    },
    {
      key: 'provinces',
      title: 'IP 归属省 Top',
      hint: '近 7 天按 IP 归属省统计访问次数',
      icon: 'pi pi-map-marker',
      emptyText: '暂无归属省数据，站点访问后开始统计。',
      rows: provinceRows,
      max: Math.max(1, ...provinceRows.map((row) => row.visits)),
    },
  ]
})

function barWidth(visits: number, max: number): string {
  const percent = Math.max(4, Math.min(100, (visits / max) * 100))
  return `${percent.toFixed(1)}%`
}
</script>

<template>
  <div class="admin-visitor-top" data-test="admin-visitor-top">
    <AppSurface
      v-for="card in cards"
      :key="card.key"
      padding="lg"
      class="visitor-card"
      :class="`visitor-card--${card.key}`"
      :data-test="card.key === 'ips' ? 'admin-top-ips' : 'admin-top-provinces'"
    >
      <header class="visitor-card__head">
        <span class="visitor-card__icon" aria-hidden="true">
          <i :class="card.icon" />
        </span>
        <div class="visitor-card__titles">
          <h2 class="visitor-card__title">{{ card.title }}</h2>
          <p class="visitor-card__hint">{{ card.hint }}</p>
        </div>
      </header>

      <ol v-if="card.rows.length > 0" class="visitor-list">
        <li v-for="(row, index) in card.rows" :key="row.key" class="visitor-item">
          <span class="visitor-rank num" :class="{ 'is-leading': index === 0 }">
            {{ index + 1 }}
          </span>
          <div class="visitor-item__main">
            <div class="visitor-item__line">
              <span class="visitor-item__primary" :class="{ num: row.mono }" :title="row.primary">
                {{ row.primary }}
              </span>
              <span class="visitor-item__metric">
                <strong class="num">{{ row.visits }}</strong>
                <small>次</small>
              </span>
            </div>
            <div class="visitor-item__meta">
              <span class="visitor-item__secondary">{{ row.secondary }}</span>
              <span class="visitor-bar" aria-hidden="true">
                <span :style="{ width: barWidth(row.visits, card.max) }" />
              </span>
            </div>
          </div>
        </li>
      </ol>

      <div v-else class="visitor-empty">
        <i class="pi pi-inbox" aria-hidden="true" />
        <span>{{ card.emptyText }}</span>
      </div>
    </AppSurface>
  </div>
</template>

<style scoped>
.admin-visitor-top {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--kapoj-space-4);
}

.visitor-card {
  --visitor-accent: var(--kapoj-primary);

  display: flex;
  flex-direction: column;
  gap: 14px;
  min-width: 0;
}

.visitor-card--provinces {
  --visitor-accent: var(--kapoj-special);
}

.visitor-card__head {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.visitor-card__icon {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 34px;
  color: var(--visitor-accent);
  font-size: 15px;
  background: color-mix(in srgb, var(--visitor-accent) 10%, transparent);
  border: 1px solid color-mix(in srgb, var(--visitor-accent) 22%, transparent);
  border-radius: var(--kapoj-radius-md);
}

.visitor-card__titles {
  min-width: 0;
}

.visitor-card__title {
  margin: 0;
  color: var(--kapoj-text);
  font-size: 16px;
  font-weight: 650;
  line-height: 1.35;
}

.visitor-card__hint {
  margin: 2px 0 0;
  color: var(--kapoj-text-muted);
  font-size: 12px;
}

.visitor-list {
  display: flex;
  flex-direction: column;
  gap: 9px;
  padding: 0;
  margin: 0;
  list-style: none;
}

.visitor-item {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
  padding: 8px 10px;
  background: color-mix(in srgb, var(--kapoj-surface-raised) 70%, transparent);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-md);
}

.visitor-rank {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  color: var(--kapoj-text-muted);
  font-size: 11px;
  font-weight: 700;
  background: var(--kapoj-surface);
  border: 1px solid var(--kapoj-border);
  border-radius: 6px;
}

.visitor-rank.is-leading {
  color: var(--visitor-accent);
  background: color-mix(in srgb, var(--visitor-accent) 12%, transparent);
  border-color: color-mix(in srgb, var(--visitor-accent) 32%, transparent);
}

.visitor-item__main {
  display: flex;
  flex: 1 1 auto;
  flex-direction: column;
  gap: 5px;
  min-width: 0;
}

.visitor-item__line {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
  min-width: 0;
}

.visitor-item__primary {
  overflow: hidden;
  color: var(--kapoj-text);
  font-size: 13px;
  font-weight: 600;
  line-height: 1.4;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.visitor-item__metric {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: baseline;
  gap: 2px;
  color: var(--kapoj-text-secondary);
}

.visitor-item__metric strong {
  color: var(--kapoj-text);
  font-size: 14px;
  font-weight: 700;
}

.visitor-item__metric small {
  font-size: 10px;
}

.visitor-item__meta {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.visitor-item__secondary {
  flex: 0 1 auto;
  overflow: hidden;
  color: var(--kapoj-text-muted);
  font-size: 11px;
  line-height: 1.4;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.visitor-bar {
  flex: 1 1 auto;
  height: 4px;
  min-width: 28px;
  overflow: hidden;
  background: color-mix(in srgb, var(--kapoj-text-muted) 16%, transparent);
  border-radius: 999px;
}

.visitor-bar span {
  display: block;
  height: 100%;
  background: var(--visitor-accent);
  border-radius: inherit;
}

.visitor-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  min-height: 150px;
  padding: var(--kapoj-space-4);
  color: var(--kapoj-text-muted);
  font-size: 12px;
  text-align: center;
  border: 1px dashed var(--kapoj-border);
  border-radius: var(--kapoj-radius-md);
}

.visitor-empty .pi {
  color: var(--visitor-accent);
  font-size: 18px;
  opacity: 0.75;
}

@media (max-width: 900px) {
  .admin-visitor-top {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
