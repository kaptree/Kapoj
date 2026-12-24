<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import Button from 'primevue/button'
import InputText from 'primevue/inputtext'
import Message from 'primevue/message'
import AppPaginator from '@/components/ui/AppPaginator.vue'
import Select from 'primevue/select'
import SelectButton from 'primevue/selectbutton'
import Tag from 'primevue/tag'

import { listAchievements } from '@/api/gamification'
import { ApiError } from '@/api/http'
import type { AchievementItem, AchievementProgress } from '@/api/types'
import AppEmptyState from '@/components/ui/AppEmptyState.vue'
import AppErrorState from '@/components/ui/AppErrorState.vue'
import AppLoadingState from '@/components/ui/AppLoadingState.vue'
import AppPageHeader from '@/components/ui/AppPageHeader.vue'
import AppSurface from '@/components/ui/AppSurface.vue'
import { useAuthStore } from '@/stores/auth'
import { formatDateTime } from '@/utils/format'
import { formatCoins } from '@/utils/gamification'

type Filter = 'all' | 'unlocked' | 'locked'

const CATEGORY_OPTIONS = [
  { label: '全部类别', value: 'all' },
  { label: '启程与习惯', value: 'start' },
  { label: '刷题里程碑', value: 'solve' },
  { label: '难度与题型', value: 'difficulty' },
  { label: '语言与代码', value: 'language' },
  { label: '提交与评测', value: 'judge' },
  { label: '比赛与排名', value: 'contest' },
  { label: 'Rating 与赛季', value: 'rating' },
  { label: '出题与社区', value: 'author' },
  { label: '学习与证书', value: 'learning' },
  { label: 'Agent、金币与陪伴', value: 'extra' },
]

const route = useRoute()
const auth = useAuthStore()

const achievements = ref<AchievementItem[]>([])
const loading = ref(false)
const error = ref('')
const filter = ref<Filter>('all')
const category = ref('all')
const search = ref('')
const page = ref(1)
const PAGE_SIZE = 60
let latest = 0

const isLoggedIn = computed(() => auth.isLoggedIn)
const unlockedCount = computed(() => achievements.value.filter((item) => item.unlocked).length)
const filtered = computed(() => {
  const keyword = search.value.trim().toLowerCase()
  return achievements.value.filter((item) => {
    if (filter.value === 'unlocked' && !item.unlocked) return false
    if (filter.value === 'locked' && item.unlocked) return false
    if (category.value !== 'all' && item.category !== category.value) return false
    if (keyword && !item.name.toLowerCase().includes(keyword)) return false
    return true
  })
})
const filterOptions = computed(() => [
  { label: `全部（${achievements.value.length}）`, value: 'all' },
  { label: `已解锁（${unlockedCount.value}）`, value: 'unlocked' },
  { label: `未解锁（${achievements.value.length - unlockedCount.value}）`, value: 'locked' },
])
const loginTarget = computed(() => ({ name: 'login', query: { redirect: route.fullPath } }))
const paged = computed(() =>
  filtered.value.slice((page.value - 1) * PAGE_SIZE, page.value * PAGE_SIZE),
)

watch([filter, category, search], () => {
  page.value = 1
})

function onPage(event: { page: number }) {
  page.value = event.page + 1
}

async function load() {
  const seq = ++latest
  loading.value = true
  error.value = ''
  try {
    const data = await listAchievements()
    if (seq !== latest) return
    achievements.value = data
    page.value = 1
  } catch (e) {
    if (seq !== latest) return
    error.value = e instanceof ApiError ? e.message : '加载成就失败，请稍后再试'
  } finally {
    if (seq === latest) loading.value = false
  }
}

function progressPercent(progress: AchievementProgress): number {
  if (!progress.available || progress.current === null) return 0
  if (progress.compare === 'lte') {
    if (progress.current <= progress.target) return 100
    return Math.min(100, Math.round((progress.target / progress.current) * 100))
  }
  if (progress.target <= 0) return progress.done ? 100 : 0
  return Math.min(100, Math.round((progress.current / progress.target) * 100))
}

function progressText(progress: AchievementProgress): string {
  if (!progress.available || progress.current === null) return '暂无数据'
  if (progress.compare === 'lte') return `${progress.current} / ≤ ${progress.target}`
  return `${progress.current} / ${progress.target}`
}

onMounted(load)
// Re-fetch when the user logs in or out so unlock state and progress stay correct.
watch(
  () => auth.isLoggedIn,
  () => void load(),
)
</script>

<template>
  <div class="achievements-page">
    <AppPageHeader
      eyebrow="ACHIEVEMENTS // WALL"
      title="成就墙"
      description="完成条件即可解锁成就并获得奖励。"
    >
      <template #actions>
        <Tag severity="success" :value="`已解锁 ${unlockedCount} / ${achievements.length}`" />
      </template>
    </AppPageHeader>

    <div v-if="!isLoggedIn" class="login-cta">
      <span>登录后可查看自己的成就解锁进度；达成后奖励自动发放。</span>
      <RouterLink :to="loginTarget">
        <Button label="登录 / 注册" icon="pi pi-sign-in" size="small" outlined />
      </RouterLink>
    </div>

    <div class="toolbar">
      <SelectButton
        v-model="filter"
        :options="filterOptions"
        option-label="label"
        option-value="value"
        :allow-empty="false"
      />
      <Select
        v-model="category"
        :options="CATEGORY_OPTIONS"
        option-label="label"
        option-value="value"
        class="category-select"
        aria-label="按分类筛选"
      />
      <InputText v-model="search" placeholder="搜索成就名称" class="search-input" />
    </div>

    <AppErrorState v-if="error && !achievements.length" :description="error" @retry="load" />

    <AppLoadingState v-else-if="loading && !achievements.length" label="正在加载成就" />

    <template v-else>
      <Message v-if="error" severity="error" :closable="false">{{ error }}</Message>

      <AppEmptyState
        v-if="!error && filtered.length === 0"
        icon="pi pi-star"
        title="暂无符合条件的成就"
        description="切换筛选条件，或等待新的成就上线。"
      />

      <div v-else class="achievement-grid">
        <AppSurface
          v-for="item in paged"
          :key="item.id"
          as="article"
          padding="none"
          class="achievement-card"
          :class="[`tier-${item.tier}`, { 'is-unlocked': item.unlocked }]"
        >
          <div class="card-top">
            <span class="achievement-icon" :aria-label="`成就分类：${item.categoryName}`">
              <i :class="[item.icon, 'category-icon']" aria-hidden="true" />
            </span>
            <span class="status" :class="{ 'is-on': item.unlocked }">
              <i class="status-dot" aria-hidden="true" />
              {{ item.unlocked ? '已解锁' : '未解锁' }}
            </span>
          </div>

          <div class="card-copy">
            <h2 class="achievement-name">{{ item.name }}</h2>
            <p class="achievement-desc">{{ item.description || '暂无描述' }}</p>
          </div>

          <div class="card-meta">
            <span class="achievement-category">{{ item.categoryName }}</span>
            <span class="tier"><i class="tier-dot" aria-hidden="true" />{{ item.tierName }}</span>
            <span class="reward"
              ><span aria-hidden="true">◆</span> +{{ formatCoins(item.rewardCoins) }}</span
            >
          </div>

          <div v-if="item.unlocked" class="card-footer unlocked-at">
            <span class="foot-label">解锁于</span>
            <span class="foot-value">{{
              item.unlockedAt ? formatDateTime(item.unlockedAt) : '—'
            }}</span>
          </div>
          <div
            v-else
            class="card-footer progress-item"
            :class="{ 'is-done': item.progress.done, 'is-empty': !item.progress.available }"
          >
            <div class="progress-label">
              <span class="progress-name">{{ item.progress.label }}</span>
              <span class="progress-value">{{ progressText(item.progress) }}</span>
            </div>
            <div class="progress-track">
              <span
                class="progress-fill"
                :style="{ width: `${progressPercent(item.progress)}%` }"
              />
            </div>
          </div>
        </AppSurface>
      </div>

      <AppPaginator
        v-if="filtered.length > PAGE_SIZE"
        class="achievement-pagination"
        :rows="PAGE_SIZE"
        :total-records="filtered.length"
        :first="(page - 1) * PAGE_SIZE"
        @page="onPage"
      />
    </template>
  </div>
</template>

<style scoped>
.achievements-page {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-4);
  max-width: var(--kapoj-content-max);
}

.login-cta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: var(--kapoj-space-3);
  padding: var(--kapoj-space-3) var(--kapoj-space-4);
  color: var(--kapoj-text-secondary);
  font-size: 0.875rem;
  background: var(--kapoj-primary-soft);
  border: 1px solid color-mix(in srgb, var(--kapoj-primary) 26%, var(--kapoj-border));
  border-radius: var(--kapoj-radius-md);
}

.toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--kapoj-space-2);
}

.category-select {
  min-width: 170px;
}

.search-input {
  flex: 1 1 200px;
  max-width: 280px;
}

.achievement-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(286px, 1fr));
  gap: var(--kapoj-space-3);
}

.achievement-pagination {
  align-self: center;
  margin-top: var(--kapoj-space-2);
}

.achievement-card {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-3);
  min-width: 0;
  padding: var(--kapoj-space-4);
  overflow: hidden;
  isolation: isolate;
  background: var(--kapoj-surface);
  transition:
    transform var(--kapoj-transition),
    border-color var(--kapoj-transition),
    box-shadow var(--kapoj-transition);
}

.achievement-card::before {
  position: absolute;
  inset: 0 0 auto;
  height: 1px;
  content: '';
  background: linear-gradient(
    90deg,
    transparent,
    color-mix(in srgb, var(--achievement-tier) 58%, transparent),
    transparent
  );
  opacity: 0.6;
}

.achievement-card::after {
  position: absolute;
  inset: 0;
  z-index: -1;
  pointer-events: none;
  content: '';
  background:
    linear-gradient(var(--kapoj-grid-line) 1px, transparent 1px),
    linear-gradient(90deg, var(--kapoj-grid-line) 1px, transparent 1px),
    radial-gradient(
      circle at 100% 0,
      color-mix(in srgb, var(--achievement-tier) 9%, transparent),
      transparent 46%
    );
  background-size:
    18px 18px,
    18px 18px,
    auto;
  opacity: 0.65;
}

.tier-bronze {
  --achievement-tier: #cd7f32;
}

.tier-silver {
  --achievement-tier: #94a3b8;
}

.tier-gold {
  --achievement-tier: #eab308;
}

.tier-platinum {
  --achievement-tier: #38bdf8;
}

.tier-diamond {
  --achievement-tier: #c084fc;
}

.achievement-card:hover {
  border-color: color-mix(in srgb, var(--achievement-tier) 38%, var(--kapoj-border));
  box-shadow: var(--kapoj-shadow-md);
  transform: translateY(-2px);
}

.achievement-card.is-unlocked {
  border-color: color-mix(in srgb, var(--kapoj-success) 38%, var(--kapoj-border));
  box-shadow:
    0 0 0 1px color-mix(in srgb, var(--kapoj-success) 14%, transparent),
    0 0 28px color-mix(in srgb, var(--kapoj-success) 7%, transparent);
}

.card-top {
  display: flex;
  align-items: center;
  gap: var(--kapoj-space-2);
  min-width: 0;
}

.achievement-icon {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  color: var(--kapoj-text-secondary);
  font-size: 0.9375rem;
  background: color-mix(in srgb, var(--kapoj-primary) 5%, transparent);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-xs);
}

.achievement-card:not(.is-unlocked) .achievement-icon {
  color: var(--kapoj-text-secondary);
  background: color-mix(in srgb, var(--kapoj-text-secondary) 8%, transparent);
  border-color: var(--kapoj-border-strong);
}

.is-unlocked .achievement-icon {
  color: var(--kapoj-success);
  border-color: color-mix(in srgb, var(--kapoj-success) 25%, var(--kapoj-border));
}

.status {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 5px;
  padding: 3px 8px;
  margin-left: auto;
  color: var(--kapoj-text-secondary);
  font-family: var(--kapoj-font-mono);
  font-size: 12px;
  letter-spacing: 0.02em;
  white-space: nowrap;
  border: 1px solid var(--kapoj-border);
  border-radius: 999px;
}

.status-dot {
  display: inline-block;
  width: 5px;
  height: 5px;
  background: currentColor;
  border-radius: 50%;
}

.status.is-on {
  color: color-mix(in srgb, var(--kapoj-success) 78%, var(--kapoj-text));
  background: color-mix(in srgb, var(--kapoj-success) 7%, transparent);
  border-color: color-mix(in srgb, var(--kapoj-success) 30%, var(--kapoj-border));
}

.status.is-on .status-dot {
  box-shadow: 0 0 8px color-mix(in srgb, var(--kapoj-success) 70%, transparent);
}

.card-copy {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-1);
  min-height: 54px;
}

.achievement-name {
  margin: 0;
  color: var(--kapoj-text);
  font-size: 15px;
  font-weight: 600;
  line-height: 1.35;
  letter-spacing: -0.01em;
  word-break: break-word;
}

.achievement-desc {
  display: -webkit-box;
  margin: 0;
  overflow: hidden;
  color: var(--kapoj-text-secondary);
  font-size: 12px;
  line-height: 1.5;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  line-clamp: 2;
}

.card-meta {
  display: flex;
  align-items: center;
  gap: 10px;
  min-height: 24px;
  padding-top: 10px;
  color: var(--kapoj-text-secondary);
  font-size: 12px;
  border-top: 1px solid var(--kapoj-border);
}

.achievement-category {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.tier {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 5px;
  color: var(--kapoj-text-secondary);
}

.tier-dot {
  display: inline-block;
  width: 6px;
  height: 6px;
  background: var(--achievement-tier);
  border-radius: 50%;
  box-shadow: 0 0 6px color-mix(in srgb, var(--achievement-tier) 40%, transparent);
}

.reward {
  flex: 0 0 auto;
  margin-left: auto;
  color: color-mix(in srgb, var(--kapoj-warning) 78%, var(--kapoj-text));
  font-family: var(--kapoj-font-mono);
  font-size: 12px;
  white-space: nowrap;
}

.card-footer {
  display: flex;
  flex-direction: column;
  justify-content: center;
  gap: var(--kapoj-space-1);
  min-height: 34px;
  padding-top: 10px;
  margin-top: auto;
  border-top: 1px solid var(--kapoj-border);
}

.unlocked-at {
  flex-direction: row;
  align-items: center;
  justify-content: space-between;
  gap: var(--kapoj-space-2);
  color: var(--kapoj-text-muted);
  font-family: var(--kapoj-font-mono);
  font-size: 12px;
  letter-spacing: 0.02em;
}

.foot-label {
  color: var(--kapoj-text-secondary);
  font-size: 12px;
  letter-spacing: 0.04em;
}

.foot-value {
  color: var(--kapoj-text-secondary);
}

.progress-label {
  display: flex;
  justify-content: space-between;
  gap: var(--kapoj-space-2);
  color: var(--kapoj-text-secondary);
  font-size: 12px;
}

.progress-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.progress-value {
  flex: 0 0 auto;
  color: var(--kapoj-text-secondary);
  font-family: var(--kapoj-font-mono);
}

.progress-track {
  height: 3px;
  margin-top: 7px;
  overflow: hidden;
  background: var(--kapoj-bg);
  border-radius: 999px;
}

.progress-fill {
  display: block;
  height: 100%;
  background: linear-gradient(90deg, var(--kapoj-primary), var(--kapoj-primary-strong));
  border-radius: inherit;
  transition: width var(--kapoj-transition-slow);
}

.progress-item.is-done .progress-fill {
  background: linear-gradient(90deg, var(--kapoj-success), #6ee7b7);
}

.progress-item.is-empty .progress-track {
  background: transparent;
  box-shadow: inset 0 0 0 1px var(--kapoj-border);
}

@media (prefers-reduced-motion: reduce) {
  .achievement-card,
  .progress-fill {
    transition: none;
  }

  .achievement-card:hover {
    transform: none;
  }
}

@media (max-width: 640px) {
  .achievement-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .achievement-card {
    padding: var(--kapoj-space-3);
  }

  .login-cta :deep(.p-button) {
    width: 100%;
  }
}
</style>
