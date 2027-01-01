<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Button from 'primevue/button'
import Column from 'primevue/column'
import DataTable from 'primevue/datatable'
import Dialog from 'primevue/dialog'
import InputNumber from 'primevue/inputnumber'
import InputText from 'primevue/inputtext'
import Message from 'primevue/message'
import AppPaginator from '@/components/ui/AppPaginator.vue'
import Select from 'primevue/select'
import MultiSelect from 'primevue/multiselect'
import ToggleSwitch from 'primevue/toggleswitch'

import { ApiError } from '@/api/http'
import {
  bulkProblemAction,
  exportProblems,
  listProblems,
  listProblemTags,
  type ProblemTagCount,
} from '@/api/problems'
import type { BulkProblemResult, ProblemListItem } from '@/api/types'
import AppDifficultyTag from '@/components/ui/AppDifficultyTag.vue'
import AppEmptyState from '@/components/ui/AppEmptyState.vue'
import AppErrorState from '@/components/ui/AppErrorState.vue'
import AppLoadingState from '@/components/ui/AppLoadingState.vue'
import AppPageHeader from '@/components/ui/AppPageHeader.vue'
import AppSurface from '@/components/ui/AppSurface.vue'
import { PERM } from '@/permissions'
import { useAuthStore } from '@/stores/auth'
import { useMediaQuery } from '@/composables/useMediaQuery'
import {
  MAX_TAG_FILTERS,
  parseProblemQuery,
  toRouteQuery,
  type ProblemScope,
} from '@/utils/problemQuery'
import { DIFFICULTY_BANDS, difficultyBand, type DifficultyBand } from '@/utils/difficulty'

const PAGE_SIZE = 20

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const isMobile = useMediaQuery('(max-width: 640px)')
const filtersOpen = ref(false)

const canCreate = computed(() => auth.can(PERM.problem.create))
const canManageAll = computed(() => auth.can(PERM.problem.manageAll))
const canManageOwn = computed(
  () =>
    canManageAll.value ||
    [
      PERM.problem.create,
      PERM.problem.update,
      PERM.problem.publish,
      PERM.problem.delete,
      PERM.problem.testcase.manage,
      PERM.problem.checker.manage,
    ].some((code) => auth.can(code)),
)
const query = computed(() => parseProblemQuery(route.query))
const defaultScope = computed<ProblemScope>(() =>
  canManageAll.value ? 'all' : canManageOwn.value ? 'mine' : 'public',
)
const scope = computed<ProblemScope>(() => query.value.scope || defaultScope.value)
const scopeOptions = computed(() => {
  const options = [{ label: '公开题库', value: 'public' }]
  if (canManageOwn.value) options.push({ label: '我的题目', value: 'mine' })
  if (canManageAll.value) options.push({ label: '全部题目', value: 'all' })
  return options
})

const filters = ref({
  keyword: '',
  tags: [] as string[],
  difficultyMin: null as number | null,
  difficultyMax: null as number | null,
})
const showHidden = ref(true)
const tagCounts = ref<ProblemTagCount[]>([])
const tagsLoading = ref(false)
const items = ref<ProblemListItem[]>([])
const total = ref(0)
const loading = ref(false)
const error = ref('')

type BulkAction = 'publish' | 'hide' | 'delete'

const bulkMode = ref(false)
const selectedById = ref(new Map<number, ProblemListItem>())
const bulkBusy = ref(false)
const bulkError = ref('')
const bulkResults = ref<BulkProblemResult[]>([])
const bulkConfirmOpen = ref(false)
const pendingBulkAction = ref<BulkAction | null>(null)
const lastBulkAction = ref<BulkAction | null>(null)

const bulkLabels: Record<BulkAction, string> = {
  publish: '公开',
  hide: '隐藏',
  delete: '删除',
}

const selectedRows = computed(() => [...selectedById.value.values()])
const selectedIds = computed(() => [...selectedById.value.keys()])
const bulkFailures = computed(() => bulkResults.value.filter((r) => r.status === 'failed'))
const bulkNotes = computed(() =>
  bulkResults.value.filter((r) => r.status === 'success' && r.message),
)
const bulkSuccessCount = computed(
  () => bulkResults.value.filter((r) => r.status === 'success').length,
)
const bulkOfflinedCount = computed(
  () => bulkResults.value.filter((r) => r.status === 'success' && r.offlined).length,
)
const bulkSummary = computed(() => {
  if (!bulkResults.value.length) return ''
  let summary = `成功 ${bulkSuccessCount.value} 道，失败 ${bulkFailures.value.length} 道`
  if (lastBulkAction.value === 'delete' && bulkOfflinedCount.value > 0) {
    summary += `，其中 ${bulkOfflinedCount.value} 道因已有提交已下线`
  }
  return summary
})
const confirmTitle = computed(() =>
  pendingBulkAction.value ? `${bulkLabels[pendingBulkAction.value]}题目` : '批量操作',
)
const confirmText = computed(() => {
  const action = pendingBulkAction.value
  if (!action) return ''
  const count = selectedIds.value.length
  if (action === 'delete') {
    return `确认删除已选的 ${count} 道题？无提交记录的题会被物理删除，有提交记录的题只会下线。此操作不可撤销。`
  }
  if (action === 'publish') {
    return `确认公开已选的 ${count} 道题？缺少测试点、checker 或受学习路线限制的题目会单独失败。`
  }
  return `确认隐藏已选的 ${count} 道题？被活跃学习路线引用的题目会单独失败。`
})
const confirmButtonLabel = computed(() =>
  pendingBulkAction.value ? `确认${bulkLabels[pendingBulkAction.value]}` : '确认',
)

const scopeModel = computed<ProblemScope>({
  get: () => scope.value,
  set: (value) => go({ scope: value, page: 1 }),
})

const first = computed(() => (query.value.page - 1) * PAGE_SIZE)

// Only the newest request may update the page; slow older ones are ignored.
let latest = 0

async function load() {
  const seq = ++latest
  loading.value = true
  error.value = ''
  try {
    const page = await listProblems({
      ...query.value,
      scope: scope.value,
      includeHidden: scope.value !== 'public' && showHidden.value,
      pageSize: PAGE_SIZE,
    })
    if (seq !== latest) return
    items.value = page.items
    total.value = page.total
  } catch (e) {
    if (seq !== latest) return
    error.value = e instanceof ApiError ? e.message : '加载题目失败，请稍后再试'
  } finally {
    if (seq === latest) loading.value = false
  }
}

watch(
  () => route.query,
  () => {
    const q = query.value
    filters.value.keyword = q.keyword
    filters.value.tags = [...q.tags]
    filters.value.difficultyMin = q.difficultyMin
    filters.value.difficultyMax = q.difficultyMax
    void load()
  },
  { immediate: true },
)
watch(showHidden, () => void load())

let latestTags = 0

async function loadTags() {
  const seq = ++latestTags
  tagsLoading.value = true
  try {
    const counts = await listProblemTags({
      scope: scope.value,
      includeHidden: scope.value !== 'public' && showHidden.value,
    })
    if (seq === latestTags) tagCounts.value = counts
  } catch {
    if (seq === latestTags) tagCounts.value = []
  } finally {
    if (seq === latestTags) tagsLoading.value = false
  }
}

watch(
  () => [scope.value, showHidden.value] as const,
  () => void loadTags(),
  { immediate: true },
)

function go(next: Partial<ReturnType<typeof parseProblemQuery>>) {
  void router.push({ name: 'problems', query: toRouteQuery({ ...query.value, ...next }) })
}

// The API accepts integer scores only. InputNumber already hides fractions,
// but programmatic or pasted values must not reach the route query.
function integerDifficulty(value: number | null): number | null {
  if (typeof value !== 'number' || !Number.isFinite(value)) return null
  const rounded = Math.round(value)
  return rounded >= 1 && rounded <= 100 ? rounded : null
}

function setTags(next: string[]) {
  go({ tags: next.slice(0, MAX_TAG_FILTERS), page: 1 })
}

const tagOptions = computed<ProblemTagCount[]>(() => {
  const known = new Set(tagCounts.value.map((t) => t.tag))
  const extra = filters.value.tags.filter((t) => !known.has(t)).map((tag) => ({ tag, count: 0 }))
  return [...tagCounts.value, ...extra]
})

function toggleTag(tag: string) {
  const selected = query.value.tags
  setTags(selected.includes(tag) ? selected.filter((t) => t !== tag) : [...selected, tag])
}

function search() {
  let difficultyMin = integerDifficulty(filters.value.difficultyMin)
  let difficultyMax = integerDifficulty(filters.value.difficultyMax)
  if (difficultyMin !== null && difficultyMax !== null && difficultyMin > difficultyMax) {
    ;[difficultyMin, difficultyMax] = [difficultyMax, difficultyMin]
  }
  go({
    keyword: filters.value.keyword.trim(),
    tags: filters.value.tags,
    difficultyMin,
    difficultyMax,
    page: 1,
  })
}

function reset() {
  go({ keyword: '', tags: [], difficultyMin: null, difficultyMax: null, page: 1 })
}

function onPage(event: { page: number }) {
  go({ page: event.page + 1 })
}

function rate(p: ProblemListItem) {
  return p.submitCount === 0 ? '-' : `${Math.round((p.acceptCount / p.submitCount) * 100)}%`
}

function acceptPercent(p: ProblemListItem): number {
  return p.submitCount === 0 ? 0 : Math.round((p.acceptCount / p.submitCount) * 100)
}

/** Band matched exactly by the current min/max range, 0 when none. */
const activeBand = computed(() => {
  const { difficultyMin, difficultyMax } = query.value
  if (difficultyMin === null || difficultyMax === null) return 0
  return (
    DIFFICULTY_BANDS.find((band) => band.min === difficultyMin && band.max === difficultyMax)
      ?.value ?? 0
  )
})

/** Clicking the active band clears the range; otherwise it applies the band. */
function quickBand(band: DifficultyBand) {
  if (activeBand.value === band.value) {
    go({ difficultyMin: null, difficultyMax: null, page: 1 })
    return
  }
  go({ difficultyMin: band.min, difficultyMax: band.max, page: 1 })
}

function bandColor(band: number): string {
  return band >= 1 && band <= 5
    ? `var(--kapoj-difficulty-${band})`
    : 'var(--kapoj-difficulty-unknown)'
}

function clearSelection() {
  selectedById.value = new Map()
}

function onRowSelect(event: { data: ProblemListItem }) {
  const next = new Map(selectedById.value)
  next.set(event.data.id, event.data)
  selectedById.value = next
}

function onRowUnselect(event: { data: ProblemListItem }) {
  const next = new Map(selectedById.value)
  next.delete(event.data.id)
  selectedById.value = next
}

function onRowSelectAll(event: { data: ProblemListItem[] }) {
  const next = new Map(selectedById.value)
  for (const item of event.data) next.set(item.id, item)
  selectedById.value = next
}

function onRowUnselectAll() {
  clearSelection()
}

function enterBulkMode() {
  bulkMode.value = true
  clearSelection()
  bulkResults.value = []
  bulkError.value = ''
  lastBulkAction.value = null
}

function exitBulkMode() {
  bulkMode.value = false
  clearSelection()
  bulkResults.value = []
  bulkError.value = ''
  lastBulkAction.value = null
}

function askBulk(action: BulkAction) {
  if (!selectedIds.value.length || bulkBusy.value) return
  pendingBulkAction.value = action
  bulkConfirmOpen.value = true
}

async function confirmBulk() {
  const action = pendingBulkAction.value
  bulkConfirmOpen.value = false
  if (!action || !selectedIds.value.length) return
  await runBulk(action)
}

async function runBulk(action: BulkAction) {
  const ids = [...selectedIds.value]
  if (!ids.length) return
  bulkBusy.value = true
  bulkError.value = ''
  bulkResults.value = []
  try {
    const data = await bulkProblemAction({ action, problemIds: ids })
    bulkResults.value = data.results
    lastBulkAction.value = action
    clearSelection()
    await load()
  } catch (e) {
    bulkError.value = e instanceof ApiError ? e.message : '批量操作失败，请稍后再试'
  } finally {
    bulkBusy.value = false
  }
}

async function downloadSelected() {
  const ids = [...selectedIds.value]
  if (!ids.length || bulkBusy.value) return
  bulkBusy.value = true
  bulkError.value = ''
  try {
    const blob = await exportProblems(ids)
    const url = URL.createObjectURL(blob)
    const anchor = document.createElement('a')
    anchor.href = url
    anchor.download = `problems-export-${new Date().toISOString().slice(0, 10)}.zip`
    document.body.appendChild(anchor)
    anchor.click()
    anchor.remove()
    setTimeout(() => URL.revokeObjectURL(url), 0)
  } catch (e) {
    bulkError.value = e instanceof ApiError ? e.message : '下载题包失败，请稍后再试'
  } finally {
    bulkBusy.value = false
  }
}
</script>

<template>
  <div class="problem-page">
    <AppPageHeader
      eyebrow="PROBLEMS // ARCHIVE"
      title="题库"
      description="筛选题目、查看难度与通过率，开始一次练习。"
    >
      <template #actions>
        <span v-if="!loading || total > 0" class="result-count">{{ total }} 道题</span>
        <Button
          v-if="canCreate"
          as="router-link"
          :to="{ name: 'problem-create' }"
          label="新建题目"
          icon="pi pi-plus"
        />
        <Button
          v-if="canCreate"
          as="router-link"
          :to="{ name: 'problem-import' }"
          label="导入题包"
          icon="pi pi-upload"
          severity="secondary"
          outlined
        />
        <Button
          v-if="canManageAll && !bulkMode"
          label="批量管理"
          icon="pi pi-check-square"
          severity="secondary"
          outlined
          data-test="bulk-enter"
          @click="enterBulkMode"
        />
      </template>
    </AppPageHeader>

    <AppSurface padding="none" class="problem-surface">
      <div class="problem-toolbar">
        <div
          v-show="filtersOpen"
          class="band-row"
          data-test="difficulty-quick"
          role="group"
          aria-label="按难度快捷筛选"
        >
          <button
            v-for="band in DIFFICULTY_BANDS"
            :key="band.value"
            type="button"
            class="band-chip"
            :class="{ 'is-active': activeBand === band.value }"
            :style="{ '--band-color': `var(--kapoj-difficulty-${band.value})` }"
            :aria-pressed="activeBand === band.value"
            @click="quickBand(band)"
          >
            {{ band.label }}
          </button>
        </div>

        <form class="filter-bar" role="search" @submit.prevent="search">
          <div class="filter-fields">
            <Select
              v-if="canManageOwn"
              v-model="scopeModel"
              :options="scopeOptions"
              option-label="label"
              option-value="value"
              aria-label="题库范围"
              data-test="problem-scope"
            />
            <InputText
              v-model="filters.keyword"
              class="filter-keyword"
              fluid
              placeholder="搜索标题或标识"
              aria-label="搜索标题或标识"
            />
            <MultiSelect
              v-show="filtersOpen"
              v-model="filters.tags"
              class="filter-tags"
              :options="tagOptions"
              option-label="tag"
              option-value="tag"
              display="chip"
              filter
              :selection-limit="MAX_TAG_FILTERS"
              :loading="tagsLoading"
              placeholder="标签（需同时包含）"
              aria-label="按标签筛选"
              data-test="tag-filter"
            >
              <template #option="{ option }">
                <span class="tag-option">
                  <span>{{ option.tag }}</span>
                  <span class="tag-option__count">{{ option.count }}</span>
                </span>
              </template>
            </MultiSelect>
            <InputNumber
              v-show="filtersOpen"
              v-model="filters.difficultyMin"
              class="filter-difficulty"
              fluid
              :min="1"
              :max="100"
              :use-grouping="false"
              :min-fraction-digits="0"
              :max-fraction-digits="0"
              placeholder="最低难度"
              aria-label="最低难度"
              data-test="difficulty-min"
            />
            <InputNumber
              v-show="filtersOpen"
              v-model="filters.difficultyMax"
              class="filter-difficulty"
              fluid
              :min="1"
              :max="100"
              :use-grouping="false"
              :min-fraction-digits="0"
              :max-fraction-digits="0"
              placeholder="最高难度"
              aria-label="最高难度"
              data-test="difficulty-max"
            />
          </div>
          <div class="filter-actions">
            <Button type="submit" label="搜索" icon="pi pi-search" />
            <Button
              type="button"
              :label="filtersOpen ? '收起筛选' : '更多筛选'"
              :icon="filtersOpen ? 'pi pi-chevron-up' : 'pi pi-filter'"
              severity="secondary"
              text
              :aria-expanded="filtersOpen"
              @click="filtersOpen = !filtersOpen"
            />
            <Button type="button" label="重置" severity="secondary" text @click="reset" />
          </div>
          <div v-if="canManageOwn && scope !== 'public'" class="filter-admin">
            <ToggleSwitch v-model="showHidden" input-id="show-hidden" />
            <label for="show-hidden">显示未公开</label>
          </div>
        </form>
      </div>

      <div class="problem-body">
        <div v-if="bulkMode" class="bulk-bar" data-test="bulk-bar">
          <span class="bulk-count">已选 {{ selectedIds.length }} 道</span>
          <Button
            label="公开"
            icon="pi pi-eye"
            size="small"
            :disabled="!selectedIds.length || bulkBusy"
            @click="askBulk('publish')"
          />
          <Button
            label="隐藏"
            icon="pi pi-eye-slash"
            size="small"
            severity="secondary"
            outlined
            :disabled="!selectedIds.length || bulkBusy"
            @click="askBulk('hide')"
          />
          <Button
            label="删除"
            icon="pi pi-trash"
            size="small"
            severity="danger"
            outlined
            :disabled="!selectedIds.length || bulkBusy"
            @click="askBulk('delete')"
          />
          <Button
            label="下载"
            icon="pi pi-download"
            size="small"
            severity="secondary"
            outlined
            :disabled="!selectedIds.length || bulkBusy"
            @click="downloadSelected"
          />
          <Button
            label="取消"
            size="small"
            severity="secondary"
            text
            :disabled="bulkBusy"
            class="bulk-cancel"
            @click="exitBulkMode"
          />
        </div>

        <Message v-if="bulkError" severity="error" :closable="false">{{ bulkError }}</Message>
        <Message
          v-if="bulkResults.length"
          :severity="bulkFailures.length ? 'warn' : 'success'"
          :closable="false"
        >
          <div>{{ bulkSummary }}</div>
          <ul v-if="bulkNotes.length" class="bulk-notes">
            <li v-for="item in bulkNotes" :key="item.id">#{{ item.id }}：{{ item.message }}</li>
          </ul>
          <ul v-if="bulkFailures.length" class="bulk-failures">
            <li v-for="item in bulkFailures" :key="item.id">#{{ item.id }}：{{ item.error }}</li>
          </ul>
        </Message>

        <AppErrorState v-if="error" :description="error" class="page-error" @retry="load" />

        <AppLoadingState v-if="loading && items.length === 0" label="正在加载题目" />
        <DataTable
          v-else-if="(!error || items.length > 0) && !isMobile"
          :selection="selectedRows"
          :value="items"
          :loading="loading"
          :selection-mode="bulkMode ? 'multiple' : undefined"
          data-key="id"
          size="small"
          row-hover
          responsive-layout="scroll"
          class="problem-table"
          @row-select="onRowSelect"
          @row-unselect="onRowUnselect"
          @row-select-all="onRowSelectAll"
          @row-unselect-all="onRowUnselectAll"
        >
          <Column v-if="bulkMode" selection-mode="multiple" header-style="width: 3rem" />
          <Column header="编号" style="width: 64px">
            <template #body="{ data }">
              <span
                class="num problem-id"
                :style="{ '--band-color': bandColor(difficultyBand(data.difficulty)) }"
              >
                {{ data.id }}
              </span>
            </template>
          </Column>
          <Column header="题目" style="min-width: 190px">
            <template #body="{ data }">
              <RouterLink
                :to="{ name: 'problem-detail', params: { id: data.id } }"
                class="problem-link"
              >
                {{ data.title }}
              </RouterLink>
              <span v-if="!data.isPublic" class="private-tag">未公开</span>
            </template>
          </Column>
          <Column header="难度" style="width: 84px">
            <template #body="{ data }">
              <AppDifficultyTag :difficulty="data.difficulty" />
            </template>
          </Column>
          <Column header="标签" style="min-width: 120px">
            <template #body="{ data }">
              <div class="tag-list">
                <button
                  v-for="t in data.tags"
                  :key="t"
                  type="button"
                  class="tag-chip"
                  :class="{ 'is-active': query.tags.includes(t) }"
                  :aria-pressed="query.tags.includes(t)"
                  @click="toggleTag(t)"
                >
                  {{ t }}
                </button>
              </div>
            </template>
          </Column>
          <Column header="通过 / 提交" style="width: 140px">
            <template #body="{ data }">
              <span class="accept-cell">
                <span class="num">{{ data.acceptCount }} / {{ data.submitCount }}</span>
                <span class="rate">（{{ rate(data) }}）</span>
              </span>
              <span
                class="accept-progress"
                role="progressbar"
                :aria-valuenow="acceptPercent(data)"
                aria-valuemin="0"
                aria-valuemax="100"
                :aria-label="`通过率 ${rate(data)}`"
              >
                <span :style="{ width: `${acceptPercent(data)}%` }" />
              </span>
            </template>
          </Column>
          <template #empty>
            <AppEmptyState
              icon="pi pi-search"
              title="没有找到符合条件的题目"
              description="调整筛选条件，或清空搜索后重试。"
            >
              <template #actions>
                <Button label="重置筛选" severity="secondary" outlined @click="reset" />
              </template>
            </AppEmptyState>
          </template>
        </DataTable>

        <div v-else-if="!error || items.length > 0" class="problem-card-list" aria-label="题目列表">
          <article v-for="data in items" :key="data.id" class="problem-card">
            <div class="problem-card__head">
              <span
                class="num problem-id"
                :style="{ '--band-color': bandColor(difficultyBand(data.difficulty)) }"
              >
                #{{ data.id }}
              </span>
              <AppDifficultyTag :difficulty="data.difficulty" />
              <span v-if="!data.isPublic" class="private-tag">未公开</span>
            </div>
            <RouterLink
              :to="{ name: 'problem-detail', params: { id: data.id } }"
              class="problem-card__title"
            >
              {{ data.title }}
            </RouterLink>
            <div v-if="data.tags.length" class="tag-list">
              <button
                v-for="t in data.tags"
                :key="t"
                type="button"
                class="tag-chip"
                :class="{ 'is-active': query.tags.includes(t) }"
                :aria-pressed="query.tags.includes(t)"
                @click="toggleTag(t)"
              >
                {{ t }}
              </button>
            </div>
            <p class="problem-card__meta">
              通过 <span class="num">{{ data.acceptCount }}</span> / {{ data.submitCount }} ·
              {{ rate(data) }}
            </p>
            <span
              class="accept-progress"
              role="progressbar"
              :aria-valuenow="acceptPercent(data)"
              aria-valuemin="0"
              aria-valuemax="100"
              :aria-label="`通过率 ${rate(data)}`"
            >
              <span :style="{ width: `${acceptPercent(data)}%` }" />
            </span>
          </article>
        </div>

        <AppPaginator
          v-if="total > PAGE_SIZE"
          :rows="PAGE_SIZE"
          :total-records="total"
          :first="first"
          :page-link-size="5"
          class="pager"
          @page="onPage"
        />
      </div>
    </AppSurface>

    <Dialog
      v-model:visible="bulkConfirmOpen"
      :header="confirmTitle"
      modal
      :draggable="false"
      :style="{ width: 'min(92vw, 460px)' }"
    >
      <p class="bulk-confirm-text">{{ confirmText }}</p>
      <template #footer>
        <Button
          label="取消"
          severity="secondary"
          text
          :disabled="bulkBusy"
          @click="bulkConfirmOpen = false"
        />
        <Button
          :label="confirmButtonLabel"
          :severity="pendingBulkAction === 'delete' ? 'danger' : undefined"
          :loading="bulkBusy"
          data-test="bulk-confirm-submit"
          @click="confirmBulk"
        />
      </template>
    </Dialog>
  </div>
</template>

<style scoped>
.problem-page {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-5);
  max-width: var(--kapoj-content-max);
}

.problem-surface {
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.problem-toolbar {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-3);
  padding: var(--kapoj-space-4) var(--kapoj-space-5);
  background: var(--kapoj-surface-raised);
  border-bottom: 1px solid var(--kapoj-border);
}

.problem-body {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-4);
  padding: var(--kapoj-space-4) var(--kapoj-space-4) var(--kapoj-space-5);
}

@media (max-width: 640px) {
  .problem-toolbar {
    padding: var(--kapoj-space-3);
  }

  .problem-body {
    padding: var(--kapoj-space-3);
  }
}

.result-count {
  color: var(--kapoj-text-muted);
  font-family: var(--kapoj-font-mono);
  font-size: 11px;
}

/* Difficulty quick filter: five tier chips colored by band. */
.band-row {
  display: flex;
  flex-wrap: wrap;
  gap: var(--kapoj-space-2);
}

.band-chip {
  display: inline-flex;
  align-items: center;
  min-height: 30px;
  padding: 2px var(--kapoj-space-3);
  color: var(--band-color, var(--kapoj-text-secondary));
  font: inherit;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  background: color-mix(in srgb, var(--band-color, var(--kapoj-text-secondary)) 8%, transparent);
  border: 1px solid color-mix(in srgb, var(--band-color, var(--kapoj-border)) 30%, transparent);
  border-radius: 999px;
  transition:
    color var(--kapoj-transition),
    background var(--kapoj-transition),
    border-color var(--kapoj-transition),
    box-shadow var(--kapoj-transition);
}

.band-chip:hover {
  color: var(--kapoj-text);
  background: color-mix(in srgb, var(--band-color, var(--kapoj-brand)) 16%, transparent);
  border-color: var(--band-color, var(--kapoj-border-strong));
}

.band-chip.is-active {
  color: var(--kapoj-text);
  background: color-mix(in srgb, var(--band-color, var(--kapoj-brand)) 22%, transparent);
  border-color: var(--band-color, var(--kapoj-primary));
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--band-color) 40%, transparent);
}

.band-chip:focus-visible {
  outline: 2px solid var(--kapoj-border-focus);
  outline-offset: 2px;
}

/* Acceptance micro progress bar. */
.accept-cell {
  display: inline-flex;
  gap: 2px;
  align-items: baseline;
}

.accept-progress {
  display: block;
  height: 4px;
  overflow: hidden;
  margin-top: 5px;
  background: var(--kapoj-surface-hover);
  border-radius: 999px;
}

.accept-progress > span {
  display: block;
  height: 100%;
  background: var(--kapoj-primary);
  border-radius: inherit;
  transition: width var(--kapoj-transition-slow);
}

/* Problem id carries its difficulty band color on a thin left edge. */
.problem-id {
  display: inline-block;
  padding-left: 6px;
  border-left: 3px solid var(--band-color, var(--kapoj-border-strong));
}

.filter-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  gap: var(--kapoj-space-3);
}

.filter-fields {
  display: flex;
  flex: 1 1 640px;
  flex-wrap: wrap;
  gap: var(--kapoj-space-2);
}

.filter-fields > * {
  flex: 1 1 120px;
  min-width: 0;
}

.filter-keyword {
  flex: 1.6 1 180px;
}

.filter-tags {
  flex: 1.4 1 200px;
}

.tag-option {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--kapoj-space-3);
  width: 100%;
}

.tag-option__count {
  font-family: var(--kapoj-font-mono);
  font-size: 11px;
  color: var(--kapoj-text-muted);
}

.filter-difficulty {
  flex: 0 1 110px;
}

.filter-actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--kapoj-space-1);
}

.filter-admin {
  display: flex;
  align-items: center;
  gap: var(--kapoj-space-2);
  margin-left: auto;
  color: var(--kapoj-text-secondary);
  font-size: 13px;
}

.filter-admin label {
  cursor: pointer;
}

.page-error {
  margin-bottom: var(--kapoj-space-1);
}

.bulk-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--kapoj-space-2);
  padding: var(--kapoj-space-2) var(--kapoj-space-3);
  background: var(--kapoj-bg-elevated);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-md);
}

.bulk-count {
  margin-right: auto;
  color: var(--kapoj-text-secondary);
  font-family: var(--kapoj-font-mono);
  font-size: 12px;
}

.bulk-cancel {
  margin-left: var(--kapoj-space-1);
}

.bulk-failures,
.bulk-notes {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 0;
  margin: var(--kapoj-space-1) 0 0;
  font-size: 12px;
  list-style: none;
}

.bulk-notes {
  color: var(--kapoj-text-secondary);
}

.bulk-confirm-text {
  margin: 0;
  color: var(--kapoj-text-secondary);
  line-height: 1.6;
}

.problem-table {
  overflow: hidden;
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-md);
}

.problem-table :deep(.p-datatable-table) {
  min-width: 610px;
}

.problem-table :deep(.p-datatable-thead > tr > th) {
  padding: 8px var(--kapoj-space-3);
  color: var(--kapoj-text-muted);
  font-family: var(--kapoj-font-mono);
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  background: var(--kapoj-bg-elevated);
  border-color: var(--kapoj-border);
}

.problem-table :deep(.p-datatable-tbody > tr > td) {
  padding: 8px var(--kapoj-space-3);
  color: var(--kapoj-text-secondary);
  border-color: var(--kapoj-border);
}

.problem-card-list {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-3);
}

.problem-card {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-2);
  padding: var(--kapoj-space-3);
  background: var(--kapoj-surface);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-sm);
}

.problem-card__head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--kapoj-space-2);
}

.problem-card__title {
  color: var(--kapoj-text);
  font-size: 0.95rem;
  font-weight: 600;
  line-height: 1.4;
}

.problem-card__title:hover {
  color: var(--kapoj-primary);
}

.problem-card__meta {
  margin: 0;
  color: var(--kapoj-text-secondary);
  font-size: 12px;
}

.problem-link {
  color: var(--kapoj-text);
  font-weight: 600;
}

.problem-link:hover {
  color: var(--kapoj-primary);
}

.private-tag {
  display: inline-flex;
  margin-left: var(--kapoj-space-2);
  padding: 1px 6px;
  color: var(--kapoj-warning);
  font-size: 10px;
  border: 1px solid color-mix(in srgb, var(--kapoj-warning) 32%, transparent);
  border-radius: var(--kapoj-radius-xs);
}

.tag-list {
  display: flex;
  flex-wrap: wrap;
  gap: var(--kapoj-space-1);
}

.tag-chip.is-active {
  color: var(--kapoj-primary);
  border-color: color-mix(in srgb, var(--kapoj-primary) 45%, transparent);
  background: color-mix(in srgb, var(--kapoj-primary) 12%, transparent);
}

.tag-chip {
  display: inline-flex;
  align-items: center;
  min-height: 28px;
  padding: 2px 8px;
  color: var(--kapoj-primary);
  font: inherit;
  font-size: 12px;
  cursor: pointer;
  background: var(--kapoj-primary-soft);
  border: 1px solid color-mix(in srgb, var(--kapoj-primary) 28%, transparent);
  border-radius: var(--kapoj-radius-xs);
  transition:
    color var(--kapoj-transition),
    background var(--kapoj-transition),
    border-color var(--kapoj-transition);
}

.tag-chip:hover {
  color: var(--kapoj-text);
  background: color-mix(in srgb, var(--kapoj-primary) 18%, transparent);
  border-color: var(--kapoj-primary);
}

.rate {
  color: var(--kapoj-text-muted);
  font-size: 12px;
}

.pager {
  align-self: flex-end;
  margin-top: var(--kapoj-space-1);
}

@media (max-width: 900px) {
  .filter-fields {
    flex-basis: 100%;
  }

  .filter-keyword {
    flex-basis: 220px;
  }

  .filter-admin {
    margin-left: 0;
  }
}

@media (max-width: 600px) {
  .problem-page {
    gap: var(--kapoj-space-4);
  }

  .filter-fields {
    flex-direction: column;
    align-items: stretch;
  }

  .filter-fields > * {
    flex-basis: auto;
    width: 100%;
  }

  .filter-actions {
    width: 100%;
  }

  .filter-actions :deep(.p-button) {
    flex: 1 1 auto;
  }

  .filter-admin {
    width: 100%;
  }

  .pager {
    align-self: stretch;
  }
}

@media (prefers-reduced-motion: reduce) {
  .band-chip {
    transition: none;
  }

  .accept-progress > span {
    transition: none;
  }

  .tag-chip {
    transition: none;
  }
}
</style>
