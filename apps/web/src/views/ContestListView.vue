<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Button from 'primevue/button'
import Checkbox from 'primevue/checkbox'
import Dialog from 'primevue/dialog'
import InputText from 'primevue/inputtext'
import Paginator from 'primevue/paginator'
import Select from 'primevue/select'
import { useConfirm } from 'primevue/useconfirm'
import { useToast } from 'primevue/usetoast'

import { cloneContest, deleteContest, listContests } from '@/api/contests'
import { ApiError } from '@/api/http'
import type { ContestListItem, ContestMode, ContestStatus } from '@/api/types'
import ContestCard from '@/components/contest/ContestCard.vue'
import ContestSkeleton from '@/components/contest/ContestSkeleton.vue'
import ContestStatItem from '@/components/contest/ContestStatItem.vue'
import ContestStatusTag from '@/components/contest/ContestStatusTag.vue'
import AppEmptyState from '@/components/ui/AppEmptyState.vue'
import AppErrorState from '@/components/ui/AppErrorState.vue'
import AppFormField from '@/components/ui/AppFormField.vue'
import AppPageHeader from '@/components/ui/AppPageHeader.vue'
import AppSurface from '@/components/ui/AppSurface.vue'
import { PERM } from '@/permissions'
import { useAuthStore } from '@/stores/auth'
import { contestModeLabel, CONTEST_MODES, CONTEST_STATUSES } from '@/utils/contest'
import { formatDateTime } from '@/utils/format'

const PAGE_SIZE = 20
const SPOTLIGHT_SIZE = 3
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const toast = useToast()
const confirm = useConfirm()

/** Spotlight band above the list: real reads only, hidden when they fail. */
const spotlightRunning = ref<ContestListItem[]>([])
const spotlightUpcoming = ref<ContestListItem[]>([])
const spotlightEnded = ref<ContestListItem[]>([])
const spotlightCounts = ref({ running: 0, upcoming: 0, ended: 0 })
const spotlightLoaded = ref(false)
const now = ref(Date.now())
let spotlightTimer: number | undefined

const hasSpotlight = computed(
  () =>
    spotlightLoaded.value &&
    (spotlightRunning.value.length > 0 ||
      spotlightUpcoming.value.length > 0 ||
      spotlightEnded.value.length > 0),
)
const hasStats = computed(() => spotlightLoaded.value)
const allContestCount = computed(
  () =>
    spotlightCounts.value.running + spotlightCounts.value.upcoming + spotlightCounts.value.ended,
)

function formatCount(value: number): string {
  return String(Math.max(0, value)).padStart(2, '0')
}

async function loadSpotlight() {
  try {
    const [running, upcoming, ended] = await Promise.all([
      listContests({ status: 'running', pageSize: SPOTLIGHT_SIZE }),
      listContests({ status: 'upcoming', pageSize: SPOTLIGHT_SIZE }),
      listContests({ status: 'ended', pageSize: SPOTLIGHT_SIZE }),
    ])
    spotlightRunning.value = running.items
    spotlightUpcoming.value = upcoming.items
    spotlightEnded.value = ended.items
    spotlightCounts.value = {
      running: running.total,
      upcoming: upcoming.total,
      ended: ended.total,
    }
  } catch {
    // Decorative band: a failed read hides the whole section instead of
    // interrupting the main list.
    spotlightRunning.value = []
    spotlightUpcoming.value = []
    spotlightEnded.value = []
    spotlightCounts.value = { running: 0, upcoming: 0, ended: 0 }
  } finally {
    spotlightLoaded.value = true
  }
}

/** HH:MM:SS until the contest starts; stable for the 1s ticker. */
function countdown(target: string): string {
  const ms = new Date(target).getTime() - now.value
  if (!Number.isFinite(ms) || ms <= 0) return '即将开始'
  const total = Math.floor(ms / 1000)
  const pad = (value: number) => String(value).padStart(2, '0')
  return `${pad(Math.floor(total / 3600))}:${pad(Math.floor((total % 3600) / 60))}:${pad(total % 60)}`
}

onMounted(() => {
  void loadSpotlight()
  spotlightTimer = window.setInterval(() => {
    now.value = Date.now()
  }, 1000)
})

onBeforeUnmount(() => {
  if (spotlightTimer !== undefined) window.clearInterval(spotlightTimer)
})

const canViewHidden = computed(() => auth.can(PERM.contest.viewHidden))
const canCreate = computed(() => auth.can(PERM.contest.create))
const canEdit = computed(() => auth.can(PERM.contest.update))
const canDelete = computed(() => auth.can(PERM.contest.delete))
const isLoggedIn = computed(() => auth.isLoggedIn)

interface Filters {
  keyword: string
  mode: ContestMode | '' | null
  status: ContestStatus | '' | null
  mine: boolean
  includeHidden: boolean
}

function emptyFilters(): Filters {
  return { keyword: '', mode: '', status: '', mine: false, includeHidden: false }
}

const filters = ref<Filters>(emptyFilters())
const applied = ref<Filters & { page: number }>({ ...emptyFilters(), page: 1 })
const first = computed(() => (applied.value.page - 1) * PAGE_SIZE)
const items = ref<ContestListItem[]>([])
const total = ref(0)
const loading = ref(false)
const error = ref('')

const hasActiveFilters = computed(
  () =>
    Boolean(applied.value.keyword.trim()) ||
    Boolean(applied.value.mode) ||
    Boolean(applied.value.status) ||
    applied.value.mine ||
    applied.value.includeHidden,
)

/** The live contest (preferring a registered one) becomes the focus card. */
const featuredContestId = computed<number | null>(() => {
  const list = items.value
  if (list.length === 0) return null
  const running =
    list.find((item) => item.status === 'running' && item.registered) ??
    list.find((item) => item.status === 'running')
  if (running) return running.id
  const registered = list.find((item) => item.registered && item.status !== 'ended')
  return registered?.id ?? null
})

const cloneDialog = ref(false)
const cloneTitle = ref('')
const cloneError = ref('')
const cloneTarget = ref<ContestListItem | null>(null)
const cloning = ref(false)

let latest = 0

function firstValue(value: unknown): string {
  const raw = Array.isArray(value) ? value[0] : value
  return typeof raw === 'string' ? raw : ''
}

function boolQuery(value: unknown): boolean {
  return firstValue(value) === 'true'
}

function intQuery(value: unknown, fallback: number): number {
  const n = Number(firstValue(value))
  return Number.isInteger(n) && n >= 1 ? n : fallback
}

function applyQuery() {
  const parsed: Filters = {
    keyword: firstValue(route.query.keyword),
    mode: (firstValue(route.query.mode) as ContestMode | '') || '',
    status: (firstValue(route.query.status) as ContestStatus | '') || '',
    mine: boolQuery(route.query.mine),
    includeHidden: boolQuery(route.query.includeHidden),
  }
  Object.assign(filters.value, parsed)
  Object.assign(applied.value, parsed)
  applied.value.page = intQuery(route.query.page, 1)
}

async function load() {
  const seq = ++latest
  loading.value = true
  error.value = ''
  try {
    const data = await listContests({
      keyword: applied.value.keyword,
      mode: applied.value.mode || '',
      status: applied.value.status || '',
      mine: applied.value.mine,
      // Defense-in-depth: never request hidden contests without the permission,
      // even if the query string asks for it.
      includeHidden: canViewHidden.value && applied.value.includeHidden,
      page: applied.value.page,
      pageSize: PAGE_SIZE,
    })
    if (seq !== latest) return
    items.value = data.items
    total.value = data.total
  } catch (e) {
    if (seq !== latest) return
    error.value = e instanceof ApiError ? e.message : '加载比赛失败，请稍后再试'
  } finally {
    if (seq === latest) loading.value = false
  }
}

function queryFrom(state: Filters, page: number): Record<string, string> {
  const q: Record<string, string> = {}
  if (state.keyword.trim()) q.keyword = state.keyword.trim()
  if (state.mode) q.mode = state.mode
  if (state.status) q.status = state.status
  if (state.mine) q.mine = 'true'
  if (state.includeHidden) q.includeHidden = 'true'
  if (page > 1) q.page = String(page)
  return q
}

function search() {
  void router.push({ name: 'contests', query: queryFrom(filters.value, 1) })
}

function clearKeyword() {
  filters.value.keyword = ''
  if (applied.value.keyword) search()
}

function reset() {
  const wasEmpty = Object.keys(route.query).length === 0
  Object.assign(filters.value, emptyFilters())
  Object.assign(applied.value, emptyFilters())
  applied.value.page = 1
  if (wasEmpty) {
    void load()
    return
  }
  void router.push({ name: 'contests', query: {} })
}

function changePage(page: number) {
  void router.push({ name: 'contests', query: queryFrom(applied.value, page) })
}

function onPage(event: { page: number }) {
  changePage(event.page + 1)
}

function openDetail(row: ContestListItem) {
  void router.push({ name: 'contest-detail', params: { id: row.id } })
}

function edit(row: ContestListItem) {
  void router.push({ name: 'contest-edit', params: { id: row.id } })
}

function createContest() {
  void router.push({ name: 'contest-create' })
}

function openClone(row: ContestListItem) {
  cloneTarget.value = row
  cloneTitle.value = `${row.title}（副本）`
  cloneError.value = ''
  cloneDialog.value = true
}

function resetClone() {
  cloneTarget.value = null
  cloneTitle.value = ''
  cloneError.value = ''
}

async function submitClone() {
  const target = cloneTarget.value
  if (!target) return
  const title = cloneTitle.value.trim()
  if (!title) {
    cloneError.value = '请输入比赛标题'
    return
  }

  cloning.value = true
  cloneError.value = ''
  try {
    const created = await cloneContest(target.id, { title })
    toast.add({ severity: 'success', summary: '比赛已克隆', life: 3000 })
    cloneDialog.value = false
    await router.push({ name: 'contest-edit', params: { id: created.id } })
  } catch (e) {
    cloneError.value = e instanceof ApiError ? e.message : '克隆失败'
    toast.add({
      severity: 'error',
      summary: '克隆失败',
      detail: cloneError.value,
      life: 4000,
    })
  } finally {
    cloning.value = false
  }
}

function remove(row: ContestListItem) {
  confirm.require({
    header: '删除比赛',
    message: `确定删除比赛「${row.title}」吗？`,
    icon: 'pi pi-exclamation-triangle',
    acceptLabel: '删除',
    rejectLabel: '取消',
    acceptProps: { severity: 'danger' },
    rejectProps: { severity: 'secondary', outlined: true },
    accept: () => {
      void doRemove(row)
    },
  })
}

async function doRemove(row: ContestListItem) {
  try {
    await deleteContest(row.id)
    toast.add({ severity: 'success', summary: '已删除', life: 3000 })
    await load()
  } catch (e) {
    toast.add({
      severity: 'error',
      summary: '删除失败',
      detail: e instanceof ApiError ? e.message : '删除失败',
      life: 4000,
    })
  }
}

watch(
  () => route.query,
  () => {
    applyQuery()
    void load()
  },
  { immediate: true },
)
</script>

<template>
  <div class="contests-page">
    <AppPageHeader
      eyebrow="CONTESTS / ARENA"
      title="比赛"
      description="发现精彩竞赛，挑战算法极限，与更多选手同场竞技。"
    >
      <template #actions>
        <Button
          v-if="canCreate"
          label="新建比赛"
          icon="pi pi-plus"
          class="create-contest-btn"
          @click="createContest"
        />
      </template>
    </AppPageHeader>

    <section v-if="hasStats" class="contest-stats" aria-label="比赛概览">
      <ContestStatItem label="全部比赛" :value="formatCount(allContestCount)" icon="pi pi-trophy" />
      <ContestStatItem
        label="进行中"
        :value="formatCount(spotlightCounts.running)"
        icon="pi pi-play-circle"
        tone="running"
      />
      <ContestStatItem
        label="即将开始"
        :value="formatCount(spotlightCounts.upcoming)"
        icon="pi pi-calendar-clock"
        tone="upcoming"
      />
      <ContestStatItem
        label="已结束"
        :value="formatCount(spotlightCounts.ended)"
        icon="pi pi-flag"
        tone="ended"
      />
    </section>

    <section
      v-if="hasSpotlight"
      class="spotlight-section"
      data-test="contest-spotlight"
      aria-label="赛事速览"
    >
      <div class="section-heading">
        <h2 class="section-heading__title">赛事速览</h2>
        <span class="section-heading__hint">进行中 · 即将开始 · 最近结束</span>
      </div>
      <div class="spotlight">
        <article
          v-for="item in spotlightRunning"
          :key="`running-${item.id}`"
          class="spotlight-card is-running"
        >
          <header class="spotlight-card__head">
            <ContestStatusTag status="running" size="sm" />
            <span class="spotlight-mode">{{ contestModeLabel(item.mode) }}</span>
          </header>
          <RouterLink
            class="spotlight-card__title"
            :to="{ name: 'contest-detail', params: { id: item.id } }"
          >
            {{ item.title }}
          </RouterLink>
          <p class="spotlight-card__meta">
            <span class="num">{{ formatDateTime(item.startTime) }}</span>
            至
            <span class="num">{{ formatDateTime(item.endTime) }}</span>
          </p>
          <p class="spotlight-card__meta num">
            {{ item.problemCount }} 题 / {{ item.participantCount }} 人
          </p>
          <RouterLink
            class="spotlight-card__link"
            :to="{ name: 'contest-detail', params: { id: item.id } }"
          >
            进入比赛
            <i class="pi pi-arrow-right" aria-hidden="true" />
          </RouterLink>
        </article>

        <article
          v-for="item in spotlightUpcoming"
          :key="`upcoming-${item.id}`"
          class="spotlight-card is-upcoming"
        >
          <header class="spotlight-card__head">
            <ContestStatusTag status="upcoming" size="sm" />
            <span class="spotlight-mode">{{ contestModeLabel(item.mode) }}</span>
          </header>
          <RouterLink
            class="spotlight-card__title"
            :to="{ name: 'contest-detail', params: { id: item.id } }"
          >
            {{ item.title }}
          </RouterLink>
          <p class="spotlight-card__meta">
            <span class="num">{{ formatDateTime(item.startTime) }}</span>
            开赛
          </p>
          <p class="spotlight-card__meta num">
            {{ item.problemCount }} 题 / {{ item.participantCount }} 人
          </p>
          <p class="spotlight-card__countdown" :title="formatDateTime(item.startTime)">
            倒计时 <span class="num">{{ countdown(item.startTime) }}</span>
          </p>
        </article>

        <article
          v-for="item in spotlightEnded"
          :key="`ended-${item.id}`"
          class="spotlight-card is-ended"
        >
          <header class="spotlight-card__head">
            <ContestStatusTag status="ended" size="sm" />
            <span class="spotlight-mode">{{ contestModeLabel(item.mode) }}</span>
          </header>
          <RouterLink
            class="spotlight-card__title"
            :to="{ name: 'contest-detail', params: { id: item.id } }"
          >
            {{ item.title }}
          </RouterLink>
          <p class="spotlight-card__meta num">
            {{ item.problemCount }} 题 / {{ item.participantCount }} 人
          </p>
        </article>
      </div>
    </section>

    <AppSurface padding="lg" class="filter-surface">
      <form class="filter-bar" role="search" @submit.prevent="search">
        <div class="filter-search">
          <label for="filter-keyword" class="filter-label">关键词</label>
          <div class="search-control">
            <i class="pi pi-search search-control__icon" aria-hidden="true" />
            <InputText
              id="filter-keyword"
              v-model="filters.keyword"
              fluid
              placeholder="搜索比赛名称"
              class="search-input"
            />
            <button
              v-if="filters.keyword"
              type="button"
              class="search-clear"
              aria-label="清空搜索"
              @click="clearKeyword"
            >
              <i class="pi pi-times" aria-hidden="true" />
            </button>
          </div>
        </div>

        <div class="filter-field">
          <label for="filter-mode" class="filter-label">赛制</label>
          <Select
            v-model="filters.mode"
            input-id="filter-mode"
            :options="CONTEST_MODES"
            option-label="label"
            option-value="value"
            placeholder="全部赛制"
            show-clear
            fluid
          />
        </div>

        <div class="filter-field">
          <label for="filter-status" class="filter-label">状态</label>
          <Select
            v-model="filters.status"
            input-id="filter-status"
            :options="CONTEST_STATUSES"
            option-label="label"
            option-value="value"
            placeholder="全部状态"
            show-clear
            fluid
          />
        </div>

        <div class="filter-toggles">
          <div v-if="isLoggedIn" class="filter-check">
            <Checkbox v-model="filters.mine" input-id="filter-mine" binary />
            <label for="filter-mine">只看我报名的</label>
          </div>
          <div v-if="canViewHidden" class="filter-check">
            <Checkbox v-model="filters.includeHidden" input-id="filter-hidden" binary />
            <label for="filter-hidden">包含非公开比赛</label>
          </div>
        </div>

        <div class="filter-actions">
          <Button type="submit" label="筛选" icon="pi pi-filter" />
          <Button
            type="button"
            label="重置"
            icon="pi pi-refresh"
            severity="secondary"
            outlined
            @click="reset"
          />
        </div>
      </form>
    </AppSurface>

    <section class="contest-list-section" aria-label="比赛列表">
      <div class="section-heading">
        <h2 class="section-heading__title">比赛列表</h2>
        <span v-if="!loading || total > 0" class="result-count">共 {{ total }} 场比赛</span>
      </div>

      <AppErrorState v-if="error" :description="error" @retry="load" />

      <ContestSkeleton v-if="loading && items.length === 0 && !error" label="正在加载比赛" />

      <div
        v-else-if="!error || items.length > 0"
        class="contests-table"
        :class="{ 'contests-table--grid': items.length > 0, 'is-loading': loading }"
      >
        <template v-if="items.length > 0">
          <ContestCard
            v-for="item in items"
            :key="item.id"
            :contest="item"
            :can-edit="canEdit"
            :can-clone="canCreate"
            :can-delete="canDelete"
            :featured="item.id === featuredContestId"
            :now="now"
            @open="openDetail"
            @edit="edit"
            @clone="openClone"
            @remove="remove"
          />
        </template>
        <AppEmptyState
          v-else
          icon="pi pi-trophy"
          title="暂无比赛"
          description="调整筛选条件，或等待新的比赛发布。"
        >
          <template v-if="hasActiveFilters" #actions>
            <Button
              label="清空筛选"
              icon="pi pi-filter-slash"
              severity="secondary"
              outlined
              size="small"
              @click="reset"
            />
          </template>
        </AppEmptyState>
      </div>

      <Paginator
        v-if="total > 0"
        :rows="PAGE_SIZE"
        :total-records="total"
        :first="first"
        :page-link-size="5"
        template="PrevPageLink PageLinks NextPageLink"
        class="pager"
        @page="onPage"
      />
    </section>

    <Dialog
      v-model:visible="cloneDialog"
      header="克隆比赛"
      modal
      :draggable="false"
      :style="{ width: 'min(92vw, 420px)' }"
      @hide="resetClone"
    >
      <AppFormField
        v-slot="{ id, invalid, describedby }"
        label="新比赛标题"
        :error="cloneError"
        required
      >
        <InputText
          :id="id"
          v-model="cloneTitle"
          fluid
          :invalid="invalid"
          :aria-describedby="describedby"
          @update:model-value="cloneError = ''"
        />
      </AppFormField>
      <template #footer>
        <Button label="取消" severity="secondary" text @click="cloneDialog = false" />
        <Button
          label="克隆"
          icon="pi pi-copy"
          :loading="cloning"
          class="clone-submit"
          @click="submitClone"
        />
      </template>
    </Dialog>
  </div>
</template>

<style scoped>
.contests-page {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-5);
  max-width: var(--kapoj-content-max);
}

.create-contest-btn {
  min-height: 42px;
  padding-inline: 18px;
  border-radius: 12px;
}

.contest-stats {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 14px;
}

.section-heading {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  justify-content: space-between;
  gap: 6px 12px;
  margin-bottom: 12px;
}

.section-heading__title {
  margin: 0;
  color: var(--kapoj-text);
  font-size: 18px;
  font-weight: 650;
  letter-spacing: -0.01em;
}

.section-heading__hint {
  color: var(--kapoj-text-muted);
  font-size: 12px;
}

.result-count {
  color: var(--kapoj-text-muted);
  font-family: var(--kapoj-font-mono);
  font-size: 12px;
}

/* Spotlight band: real reads only, three status tiers. */
.spotlight {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
}

.spotlight-card {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-width: 0;
  padding: 14px 16px;
  background: var(--kapoj-surface);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-lg);
  box-shadow: var(--kapoj-shadow-xs);
  transition:
    border-color var(--kapoj-transition),
    box-shadow var(--kapoj-transition),
    transform var(--kapoj-transition);
}

.spotlight-card:hover {
  border-color: var(--kapoj-border-strong);
  box-shadow: var(--kapoj-shadow-hover);
  transform: translateY(-1px);
}

.spotlight-card.is-running {
  border-color: color-mix(in srgb, var(--kapoj-success) 32%, var(--kapoj-border));
}

.spotlight-card.is-upcoming {
  border-color: color-mix(in srgb, var(--kapoj-info) 32%, var(--kapoj-border));
}

.spotlight-card__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.spotlight-mode {
  color: var(--kapoj-text-muted);
  font-family: var(--kapoj-font-mono);
  font-size: 10px;
  letter-spacing: 0.04em;
}

.spotlight-card__title {
  display: -webkit-box;
  overflow: hidden;
  color: var(--kapoj-text);
  font-size: 14px;
  font-weight: 600;
  line-height: 1.45;
  text-decoration: none;
  overflow-wrap: anywhere;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}

.spotlight-card__title:hover {
  color: var(--kapoj-primary);
  text-decoration: none;
}

.spotlight-card__meta {
  margin: 0;
  color: var(--kapoj-text-secondary);
  font-size: 12px;
  line-height: 1.6;
}

.spotlight-card__countdown {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  align-self: flex-start;
  margin: 0;
  padding: 2px 8px;
  color: var(--kapoj-info);
  font-size: 11px;
  background: color-mix(in srgb, var(--kapoj-info) 8%, transparent);
  border: 1px solid color-mix(in srgb, var(--kapoj-info) 22%, transparent);
  border-radius: 6px;
}

.spotlight-card__countdown .num {
  font-weight: 600;
}

.spotlight-card__link {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  margin-top: auto;
  padding-top: 2px;
  color: var(--kapoj-primary);
  font-size: 12px;
  font-weight: 600;
  text-decoration: none;
}

.spotlight-card__link:hover {
  color: var(--kapoj-primary-strong);
  text-decoration: none;
}

.spotlight-card__link .pi {
  font-size: 10px;
}

/* Filter bar */
.filter-surface {
  border-radius: var(--kapoj-radius-lg);
}

.filter-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  gap: 12px 14px;
}

.filter-search {
  flex: 1 1 280px;
  min-width: 220px;
}

.filter-label {
  display: block;
  margin-bottom: 6px;
  color: var(--kapoj-text-secondary);
  font-size: 12px;
  font-weight: 600;
}

.filter-field {
  flex: 0 1 150px;
  min-width: 130px;
}

.search-control {
  position: relative;
  display: flex;
  align-items: center;
}

.search-control__icon {
  position: absolute;
  left: 12px;
  z-index: 1;
  color: var(--kapoj-text-muted);
  font-size: 13px;
  pointer-events: none;
}

.search-control :deep(.p-inputtext) {
  padding-left: 34px;
}

.search-control:has(.search-clear) :deep(.p-inputtext) {
  padding-right: 36px;
}

.search-clear {
  position: absolute;
  right: 6px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  padding: 0;
  color: var(--kapoj-text-muted);
  cursor: pointer;
  background: transparent;
  border: 0;
  border-radius: 6px;
  transition:
    color var(--kapoj-transition),
    background-color var(--kapoj-transition);
}

.search-clear:hover {
  color: var(--kapoj-text);
  background: var(--kapoj-surface-hover);
}

.filter-toggles {
  display: flex;
  flex: 1 1 auto;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 14px;
  min-height: 40px;
}

.filter-check {
  display: flex;
  align-items: center;
  gap: 8px;
  min-height: 36px;
}

.filter-check label {
  color: var(--kapoj-text-secondary);
  font-size: 13px;
  cursor: pointer;
}

.filter-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-left: auto;
}

.filter-actions :deep(.p-button) {
  min-height: 40px;
}

/* Contest card list */
.contest-list-section {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-width: 0;
}

.contests-table {
  transition: opacity var(--kapoj-transition);
}

.contests-table--grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 16px;
}

.contests-table.is-loading {
  opacity: 0.65;
}

.pager {
  align-self: flex-end;
  margin-top: 4px;
}

.contests-page :deep(.p-paginator) {
  padding: 6px 8px;
  background: var(--kapoj-surface);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-lg);
}

.contests-page :deep(.p-paginator-page),
.contests-page :deep(.p-paginator-prev),
.contests-page :deep(.p-paginator-next) {
  min-width: 32px;
  height: 32px;
  border-radius: 8px;
}

.contests-page :deep(.p-paginator-page.p-paginator-page-selected) {
  color: var(--kapoj-text-inverted);
  background: var(--kapoj-primary);
}

@media (max-width: 960px) {
  .contest-stats {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .spotlight {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 700px) {
  .contests-page {
    gap: var(--kapoj-space-4);
  }

  .spotlight {
    grid-template-columns: minmax(0, 1fr);
  }

  .contests-table--grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .filter-bar {
    gap: 10px;
  }

  .filter-search,
  .filter-field {
    flex: 1 1 100%;
    min-width: 0;
  }

  .filter-toggles {
    flex-basis: 100%;
  }

  .filter-actions {
    width: 100%;
    margin-left: 0;
  }

  .filter-actions :deep(.p-button) {
    flex: 1 1 auto;
    min-height: 40px;
  }

  .pager {
    align-self: stretch;
    overflow-x: auto;
  }
}

@media (prefers-reduced-motion: reduce) {
  .spotlight-card,
  .search-clear,
  .contests-table {
    transition: none;
  }

  .spotlight-card:hover {
    transform: none;
  }
}
</style>
