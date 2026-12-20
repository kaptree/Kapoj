<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Button from 'primevue/button'
import Message from 'primevue/message'
import Tag from 'primevue/tag'
import { useToast } from 'primevue/usetoast'

import { getAIHint } from '@/api/ai'
import { getContest } from '@/api/contests'
import { ApiError } from '@/api/http'
import {
  exportProblemPackage,
  getProblem,
  getProblemPackageInfo,
  getStatistics,
} from '@/api/problems'
import type { ContestDetail, ProblemDetail, ProblemPackageInfo, ProblemStats } from '@/api/types'
import MarkdownView from '@/components/MarkdownView.vue'
import RatingLevelName from '@/components/RatingLevelName.vue'
import CompanionAvatar from '@/components/companion/CompanionAvatar.vue'
import ProblemAttachmentsCard from '@/components/ProblemAttachmentsCard.vue'
import AppDifficultyTag from '@/components/ui/AppDifficultyTag.vue'
import AppEmptyState from '@/components/ui/AppEmptyState.vue'
import AppErrorState from '@/components/ui/AppErrorState.vue'
import AppLoadingState from '@/components/ui/AppLoadingState.vue'
import AppPageHeader from '@/components/ui/AppPageHeader.vue'
import AppSurface from '@/components/ui/AppSurface.vue'
import { PERM } from '@/permissions'
import { useAuthStore } from '@/stores/auth'
import { useCompanionStore } from '@/stores/companion'
import { useTheme } from '@/theme/theme'
import { copyText } from '@/utils/clipboard'
import { formatCoins } from '@/utils/gamification'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const companion = useCompanionStore()
const toast = useToast()
const { isDark } = useTheme()

// App.vue loads the store at startup; calling again keeps standalone mounts
// (tests, embeds) in sync without touching the stored preferences.
companion.load()

const contestId = computed(() => {
  const n = Number(route.query?.contestId)
  return Number.isInteger(n) && n > 0 ? n : 0
})

const problem = ref<ProblemDetail | null>(null)
const canEdit = computed(() => problem.value?.canEdit ?? false)
const stats = ref<ProblemStats | null>(null)
const contest = ref<ContestDetail | null>(null)
const loading = ref(false)
const error = ref('')

const aiHint = ref('')
const aiHintCached = ref(false)
const aiHintLoading = ref(false)
const aiHintError = ref('')
const aiConfigMissing = ref(false)
const downloadingPackage = ref(false)
const packageInfo = ref<ProblemPackageInfo | null>(null)

const typeLabels = {
  traditional: '传统题',
  special: '特判题',
  interactive: '交互题',
  objective: '客观题',
} as const

let latest = 0

async function load(id: string) {
  const seq = ++latest
  loading.value = true
  error.value = ''
  problem.value = null
  stats.value = null
  contest.value = null
  packageInfo.value = null

  // AI hints are per-problem; reset local state whenever the problem changes.
  aiHint.value = ''
  aiHintCached.value = false
  aiHintLoading.value = false
  aiHintError.value = ''
  aiConfigMissing.value = false

  try {
    const [detail, nextContest] = await Promise.all([
      getProblem(id),
      contestId.value > 0 ? getContest(contestId.value).catch(() => null) : Promise.resolve(null),
    ])
    if (seq !== latest) return
    problem.value = detail
    contest.value = nextContest
    if (detail.canEdit) void loadPackageInfo(detail.id, seq)

    // Statistics are a nice-to-have; the page works without them, but a late
    // response for a previous problem must not overwrite this one. During a
    // running contest the stats are locked server-side, so skip the request.
    if (contestMode.value) return
    const nextStats = await getStatistics(id).catch(() => null)
    if (seq !== latest) return
    stats.value = nextStats
  } catch (e) {
    if (seq !== latest) return
    error.value =
      e instanceof ApiError && e.code === 40400 ? '题目不存在' : '加载题目失败，请稍后再试'
  } finally {
    if (seq === latest) {
      loading.value = false
    }
  }
}

watch(
  [() => route.params.id, () => contestId.value],
  ([id]) => {
    if (typeof id === 'string') void load(id)
  },
  { immediate: true },
)

function retry() {
  const id = route.params.id
  if (typeof id === 'string') void load(id)
}

async function loadPackageInfo(problemID: number, seq: number) {
  try {
    const info = await getProblemPackageInfo(problemID)
    if (seq === latest && problem.value?.id === problemID) packageInfo.value = info
  } catch {
    if (seq === latest && problem.value?.id === problemID) packageInfo.value = null
  }
}

function formatPackageSize(bytes: number): string {
  if (bytes >= 1024 * 1024) return `${(bytes / (1024 * 1024)).toFixed(1)} MiB`
  if (bytes >= 1024) return `${(bytes / 1024).toFixed(1)} KiB`
  return `${bytes} B`
}

const packageInfoLabel = computed(() => {
  const info = packageInfo.value
  const meta = info ? `${info.fileCount} 个文件 · ${formatPackageSize(info.sizeBytes)} · ` : ''
  return `kapOJ 题包 v1 · ${meta}包含测试数据、checker、附件和题解，请妥善保管`
})

async function requestAIHint() {
  if (!auth.isLoggedIn) {
    void router.push({ name: 'login', query: { redirect: route.fullPath } })
    return
  }
  const pid = problem.value?.id
  if (pid == null) return

  aiHintLoading.value = true
  aiHintError.value = ''
  aiConfigMissing.value = false
  try {
    const result = await getAIHint(pid)
    if (problem.value?.id !== pid) return
    aiHint.value = result.hint
    aiHintCached.value = result.cached
  } catch (e) {
    if (problem.value?.id !== pid) return
    if (e instanceof ApiError && e.code === 40002) {
      aiHintError.value = '管理员尚未配置 AI 密钥'
      aiConfigMissing.value = false
    } else if (e instanceof ApiError && e.code === 40001) {
      aiHintError.value = '尚未配置 AI 模型'
      aiConfigMissing.value = true
    } else if (e instanceof ApiError && e.code === 42903) {
      toast.add({ severity: 'warn', summary: '操作过于频繁，请稍后再试', life: 3000 })
    } else if (e instanceof ApiError && (e.code === 50200 || e.code === 50300)) {
      toast.add({ severity: 'error', summary: 'AI 服务暂时不可用', life: 3000 })
    } else if (e instanceof ApiError && (e.status === 404 || e.code === 40400)) {
      toast.add({ severity: 'error', summary: '题目不存在', life: 3000 })
    } else {
      aiHintError.value = 'AI 提示加载失败，请稍后再试'
    }
  } finally {
    if (problem.value?.id === pid) aiHintLoading.value = false
  }
}

async function copy(text: string) {
  try {
    await copyText(text)
    toast.add({ severity: 'success', summary: '已复制', life: 2000 })
  } catch {
    toast.add({ severity: 'error', summary: '复制失败', detail: '请手动选择文本', life: 3000 })
  }
}

const rate = computed(() => (stats.value ? `${(stats.value.acceptRate * 100).toFixed(1)}%` : '-'))

const solutionPriceLabel = computed(() => {
  const price = problem.value?.solutionPriceCoins ?? 0
  return price > 0 ? `金币 ${formatCoins(price)}` : '免费'
})

const statsLabel = computed(() =>
  stats.value ? `通过率 ${rate.value} · ${stats.value.submitCount} 提交` : '查看提交统计',
)

const contestMode = computed(() => contestId.value > 0 && contest.value?.status === 'running')

const contestProblems = computed(() => contest.value?.problems ?? [])

const aiHintVisible = computed(
  () => !(contestMode.value && contest.value?.disableAi && !auth.can(PERM.contest.update)),
)

const aiHintTitle = computed(() =>
  companion.effectiveEnabled ? `${companion.name} 的提示` : 'AI 提示',
)

const aiHintLoadingLabel = computed(() =>
  companion.effectiveEnabled ? `${companion.name} 正在生成提示…` : 'AI 正在生成提示…',
)

const showSolutionResources = computed(
  () =>
    !contestMode.value && (problem.value?.isPublic !== false || auth.can(PERM.problem.viewHidden)),
)

const authorName = computed(() => {
  const author = problem.value?.author
  if (!author) return ''
  return author.nickname || author.username
})

async function downloadPackage() {
  if (!problem.value || downloadingPackage.value) return
  downloadingPackage.value = true
  try {
    const blob = await exportProblemPackage(problem.value.id)
    const url = URL.createObjectURL(blob)
    const anchor = document.createElement('a')
    anchor.href = url
    anchor.download = `${problem.value.slug}.zip`
    document.body.appendChild(anchor)
    anchor.click()
    anchor.remove()
    setTimeout(() => URL.revokeObjectURL(url), 0)
  } catch (e) {
    toast.add({
      severity: 'error',
      summary: '下载题包失败',
      detail: e instanceof ApiError ? e.message : '请稍后再试',
      life: 3000,
    })
  } finally {
    downloadingPackage.value = false
  }
}
</script>

<template>
  <div class="problem-detail-page">
    <AppSurface v-if="loading && !problem" padding="lg">
      <AppLoadingState label="正在加载题目" />
    </AppSurface>

    <div v-else-if="error" class="error-panel">
      <AppErrorState :description="error" @retry="retry" />
      <Button as="router-link" to="/problems" label="返回题库" severity="secondary" outlined />
    </div>

    <div v-else-if="problem" class="problem-content">
      <AppPageHeader
        :eyebrow="`PROBLEM // ${problem?.slug.toUpperCase() ?? ''}`"
        :title="problem?.title ?? ''"
      >
        <template #actions>
          <Button
            v-if="contestId"
            as="router-link"
            :to="{ name: 'contest-detail', params: { id: contestId } }"
            :label="`返回比赛 #${contestId}`"
            icon="pi pi-arrow-left"
            severity="secondary"
            outlined
          />
          <Button
            v-if="problem?.type !== 'objective'"
            as="router-link"
            :to="{
              path: `/problems/${problem?.id ?? 0}/workspace`,
              query: contestId ? { contestId: String(contestId) } : {},
            }"
            label="在线编写"
            icon="pi pi-code"
            data-test="problem-online-ide"
          />
          <Button
            as="router-link"
            :to="{
              name: 'problem-submit',
              params: { id: problem?.id ?? 0 },
              query: contestId ? { contestId: String(contestId) } : {},
            }"
            :label="problem?.type === 'objective' ? '提交答案' : '提交代码'"
            icon="pi pi-send"
            :severity="problem?.type === 'objective' ? undefined : 'secondary'"
            :outlined="problem?.type !== 'objective'"
          />
          <Button
            v-if="canEdit"
            as="router-link"
            :to="{ name: 'problem-edit', params: { id: problem?.id ?? 0 } }"
            label="编辑"
            icon="pi pi-pencil"
            severity="secondary"
            outlined
          />
        </template>
      </AppPageHeader>

      <div class="meta-bar">
        <AppDifficultyTag :difficulty="problem?.difficulty ?? 0" show-label />
        <span class="type-chip">{{ typeLabels[problem?.type ?? 'traditional'] }}</span>
        <Tag
          v-if="problem?.type === 'objective'"
          value="直接作答"
          severity="secondary"
          class="objective-chip"
        />
        <span v-if="problem?.type !== 'objective'" class="meta-item">
          <i class="pi pi-clock" aria-hidden="true" /> {{ problem?.timeLimitMs }} ms
        </span>
        <span v-if="problem?.type !== 'objective'" class="meta-item">
          <i class="pi pi-database" aria-hidden="true" /> {{ problem?.memoryLimitMb }} MB
        </span>
        <span v-if="problem?.source" class="meta-item">来源：{{ problem?.source }}</span>
        <span v-if="problem?.author" class="meta-item author-item">
          <i class="pi pi-user" aria-hidden="true" /> 创建者
          <RouterLink :to="`/users/${problem.author.id}`" class="author-link">
            <RatingLevelName :name="authorName" :level="problem.author.level" inherit-typography />
          </RouterLink>
        </span>
        <span v-if="problem?.tags.length" class="tag-list">
          <span v-for="t in problem?.tags ?? []" :key="t" class="tag-chip">{{ t }}</span>
        </span>
      </div>

      <Message
        v-if="problem?.isPublic === false"
        severity="warn"
        :closable="false"
        class="visibility-banner"
      >
        {{
          contestId
            ? '这道题目正在比赛中，比赛结束后将公开。'
            : '这道题目尚未公开，只有题目管理员能看到。'
        }}
      </Message>

      <div class="detail-grid">
        <div class="left-column">
          <AppSurface as="article" padding="lg" class="statement-card">
            <section aria-labelledby="problem-statement-title">
              <h2 id="problem-statement-title" class="section-title">题目描述</h2>
              <MarkdownView
                :source="problem?.statementMd ?? ''"
                :theme="isDark ? 'dark' : 'light'"
              />
            </section>

            <section v-if="problem?.inputFormatMd" aria-labelledby="problem-input-title">
              <h2 id="problem-input-title" class="section-title">输入格式</h2>
              <MarkdownView
                :source="problem?.inputFormatMd ?? ''"
                :theme="isDark ? 'dark' : 'light'"
              />
            </section>

            <section v-if="problem?.outputFormatMd" aria-labelledby="problem-output-title">
              <h2 id="problem-output-title" class="section-title">输出格式</h2>
              <MarkdownView
                :source="problem?.outputFormatMd ?? ''"
                :theme="isDark ? 'dark' : 'light'"
              />
            </section>

            <section v-if="problem?.samples.length" aria-labelledby="problem-samples-title">
              <h2 id="problem-samples-title" class="section-title">样例</h2>
              <div v-for="(s, i) in problem?.samples ?? []" :key="i" class="sample-grid">
                <div class="sample-panel">
                  <div class="sample-head">
                    <span>输入 {{ i + 1 }}</span>
                    <Button
                      type="button"
                      text
                      size="small"
                      icon="pi pi-copy"
                      label="复制"
                      class="sample-copy"
                      :aria-label="`复制输入 ${i + 1}`"
                      @click="copy(s.input)"
                    />
                  </div>
                  <pre tabindex="0" class="sample-block">{{ s.input }}</pre>
                </div>
                <div class="sample-panel">
                  <div class="sample-head">
                    <span>输出 {{ i + 1 }}</span>
                    <Button
                      type="button"
                      text
                      size="small"
                      icon="pi pi-copy"
                      label="复制"
                      class="sample-copy"
                      :aria-label="`复制输出 ${i + 1}`"
                      @click="copy(s.output)"
                    />
                  </div>
                  <pre tabindex="0" class="sample-block">{{ s.output }}</pre>
                </div>
              </div>
            </section>
          </AppSurface>

          <AppSurface as="section" padding="lg" class="hint-card">
            <div class="hint-header">
              <h2 id="problem-hint-title" class="section-title">提示</h2>
              <Button
                v-if="aiHintVisible"
                data-test="ai-hint-button"
                type="button"
                size="small"
                icon="pi pi-sparkles"
                label="AI 提示"
                :loading="aiHintLoading"
                :disabled="aiHintLoading"
                @click="requestAIHint"
              />
            </div>
            <MarkdownView
              v-if="problem?.hintMd"
              :source="problem?.hintMd ?? ''"
              :theme="isDark ? 'dark' : 'light'"
            />
            <AppEmptyState v-else icon="pi pi-lightbulb" title="暂无提示" />

            <div v-if="aiHintLoading" class="ai-hint-loading">{{ aiHintLoadingLabel }}</div>
            <div v-else-if="aiHint" class="ai-hint">
              <div class="ai-hint__head">
                <CompanionAvatar
                  v-if="companion.effectiveEnabled"
                  class="ai-hint__avatar"
                  pose="chibi"
                  size="xs"
                />
                <span class="ai-hint__title">{{ aiHintTitle }}</span>
                <span v-if="aiHintCached" class="ai-hint__cached">来自缓存</span>
              </div>
              <MarkdownView :source="aiHint" :theme="isDark ? 'dark' : 'light'" />
            </div>
            <div v-else-if="aiConfigMissing" class="ai-hint-config">
              <Message severity="info" :closable="false">
                {{ aiHintError }}
                <RouterLink to="/settings/ai">去配置</RouterLink>
              </Message>
            </div>
            <div v-else-if="aiHintError" class="ai-hint-error">{{ aiHintError }}</div>
          </AppSurface>
        </div>

        <aside class="info-column" aria-label="题目资源">
          <AppSurface
            v-if="contestMode"
            as="nav"
            padding="md"
            class="contest-problem-nav"
            aria-label="本场题目"
            data-test="contest-problem-list"
          >
            <h2 class="contest-problem-nav__title">本场题目</h2>
            <RouterLink
              v-for="p in contestProblems"
              :key="p.problemId"
              class="contest-problem-link"
              :class="{ active: p.problemId === problem?.id }"
              :to="{
                name: 'problem-detail',
                params: { id: p.problemId },
                query: { contestId: String(contestId) },
              }"
            >
              <span class="contest-problem-link__id">{{ p.displayId }}</span>
              <span class="contest-problem-link__title">{{ p.title }}</span>
              <i class="pi pi-angle-right contest-problem-link__arrow" aria-hidden="true" />
            </RouterLink>
            <AppEmptyState v-if="!contestProblems.length" icon="pi pi-list" title="本场暂无题目" />
          </AppSurface>

          <template v-else>
            <RouterLink
              v-if="showSolutionResources"
              class="resource-link"
              :to="`/problems/${problem?.id}/official-solution`"
            >
              <AppSurface as="div" padding="md" interactive class="resource-card">
                <span class="resource-card__icon" aria-hidden="true">
                  <i class="pi pi-book" />
                </span>
                <span class="resource-card__body">
                  <span class="resource-card__title">官方题解</span>
                  <span class="resource-card__sub">{{ solutionPriceLabel }}</span>
                </span>
                <i class="pi pi-chevron-right resource-card__arrow" aria-hidden="true" />
              </AppSurface>
            </RouterLink>

            <RouterLink
              v-if="showSolutionResources"
              class="resource-link"
              :to="`/problems/${problem?.id}/solutions`"
            >
              <AppSurface as="div" padding="md" interactive class="resource-card">
                <span class="resource-card__icon" aria-hidden="true">
                  <i class="pi pi-comments" />
                </span>
                <span class="resource-card__body">
                  <span class="resource-card__title">解题思路</span>
                  <span class="resource-card__sub">帖子 / 回复</span>
                </span>
                <i class="pi pi-chevron-right resource-card__arrow" aria-hidden="true" />
              </AppSurface>
            </RouterLink>

            <RouterLink class="resource-link" :to="`/problems/${problem?.id}/statistics`">
              <AppSurface as="div" padding="md" interactive class="resource-card">
                <span class="resource-card__icon" aria-hidden="true">
                  <i class="pi pi-chart-bar" />
                </span>
                <span class="resource-card__body">
                  <span class="resource-card__title">提交统计</span>
                  <span class="resource-card__sub">{{ statsLabel }}</span>
                </span>
                <i class="pi pi-chevron-right resource-card__arrow" aria-hidden="true" />
              </AppSurface>
            </RouterLink>

            <RouterLink class="resource-link" :to="`/problems/${problem?.id}/contests`">
              <AppSurface as="div" padding="md" interactive class="resource-card">
                <span class="resource-card__icon" aria-hidden="true">
                  <i class="pi pi-trophy" />
                </span>
                <span class="resource-card__body">
                  <span class="resource-card__title">关联比赛</span>
                  <span class="resource-card__sub">查看包含本题的比赛</span>
                </span>
                <i class="pi pi-chevron-right resource-card__arrow" aria-hidden="true" />
              </AppSurface>
            </RouterLink>
          </template>

          <AppSurface
            v-if="canEdit && problem"
            as="div"
            padding="md"
            class="resource-card package-card"
            data-test="problem-package-card"
          >
            <span class="resource-card__icon" aria-hidden="true">
              <i class="pi pi-box" />
            </span>
            <span class="resource-card__body">
              <span class="resource-card__title">题目题包</span>
              <span class="resource-card__sub">{{ packageInfoLabel }}</span>
            </span>
            <Button
              label="下载 ZIP"
              icon="pi pi-download"
              size="small"
              severity="secondary"
              outlined
              :loading="downloadingPackage"
              data-test="problem-package-download"
              @click="downloadPackage"
            />
          </AppSurface>

          <ProblemAttachmentsCard v-if="problem" :problem-id="problem.id" />
        </aside>
      </div>
    </div>
  </div>
</template>

<style scoped>
.problem-detail-page {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-4);
  max-width: var(--kapoj-content-max);
}

.problem-content {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-4);
}

.error-panel {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-3);
  align-items: flex-start;
}

.meta-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--kapoj-space-3);
  color: var(--kapoj-text-secondary);
  font-size: 12px;
}

.meta-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 2px 10px;
  background: var(--kapoj-surface-raised);
  border: 1px solid var(--kapoj-border);
  border-radius: 999px;
}

.meta-item .num,
.meta-item .author-link {
  font-family: var(--kapoj-font-mono);
}

.meta-item i {
  color: var(--kapoj-text-muted);
  font-size: 12px;
}

.author-link {
  color: var(--kapoj-primary);
  font-weight: 600;
  text-decoration: none;
}

.author-link:hover {
  text-decoration: underline;
}

.type-chip {
  padding: 1px 8px;
  color: var(--kapoj-info);
  font-size: 11px;
  border: 1px solid color-mix(in srgb, var(--kapoj-info) 32%, transparent);
  border-radius: var(--kapoj-radius-xs);
}

.objective-chip {
  padding: 1px 8px;
  font-size: 11px;
}

.tag-list {
  display: inline-flex;
  flex-wrap: wrap;
  gap: var(--kapoj-space-1);
}

.tag-chip {
  padding: 2px 8px;
  color: var(--kapoj-primary);
  font-size: 12px;
  background: var(--kapoj-primary-soft);
  border: 1px solid color-mix(in srgb, var(--kapoj-primary) 28%, transparent);
  border-radius: var(--kapoj-radius-xs);
}

.visibility-banner {
  margin: 0;
}

.detail-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(320px, 380px);
  gap: var(--kapoj-space-5);
  align-items: start;
}

.left-column {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-4);
  min-width: 0;
}

.statement-card {
  min-width: 0;
}

.statement-card section + section {
  margin-top: var(--kapoj-space-6);
}

.section-title {
  margin: 0 0 var(--kapoj-space-3);
  color: var(--kapoj-text);
  font-size: 1.1rem;
  line-height: 1.3;
}

.hint-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--kapoj-space-3);
  margin-bottom: var(--kapoj-space-3);
}

.hint-header .section-title {
  margin: 0;
}

.ai-hint-loading {
  margin-top: var(--kapoj-space-4);
  color: var(--kapoj-text-secondary);
  font-size: 0.875rem;
}

.ai-hint {
  margin-top: var(--kapoj-space-4);
  padding-top: var(--kapoj-space-4);
  border-top: 1px solid var(--kapoj-border);
}

.ai-hint__head {
  display: flex;
  align-items: center;
  gap: var(--kapoj-space-2);
  margin-bottom: var(--kapoj-space-2);
}

.ai-hint__title {
  color: var(--kapoj-text);
  font-weight: 600;
}

.ai-hint__avatar {
  display: inline-flex;
  flex: 0 0 auto;
  width: 24px;
  height: 24px;
}

.ai-hint__cached {
  padding: 0 8px;
  color: var(--kapoj-info);
  font-size: 11px;
  border: 1px solid color-mix(in srgb, var(--kapoj-info) 32%, transparent);
  border-radius: var(--kapoj-radius-xs);
}

.ai-hint-config,
.ai-hint-error {
  margin-top: var(--kapoj-space-4);
}

.ai-hint-error {
  color: var(--kapoj-text-secondary);
  font-size: 0.875rem;
}

.sample-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--kapoj-space-3);
  margin-bottom: var(--kapoj-space-3);
}

.sample-panel {
  min-width: 0;
  overflow: hidden;
  background: var(--kapoj-bg);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-sm);
}

.sample-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--kapoj-space-2);
  padding: 6px var(--kapoj-space-3);
  color: var(--kapoj-text-secondary);
  font-size: 12px;
  border-bottom: 1px solid var(--kapoj-border);
}

.sample-panel pre,
.sample-panel .sample-block {
  padding: var(--kapoj-space-3);
  margin: 0;
  overflow: auto;
  color: var(--kapoj-text);
  font-family: var(--kapoj-font-mono);
  font-size: 12px;
  line-height: 1.6;
}

.info-column {
  position: sticky;
  top: calc(var(--kapoj-header-height) + var(--kapoj-space-4));
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-3);
}

.resource-link {
  display: block;
  color: inherit;
  text-decoration: none;
}

.resource-card {
  display: flex;
  align-items: center;
  gap: var(--kapoj-space-3);
}

.resource-card__icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 auto;
  width: 40px;
  height: 40px;
  color: var(--kapoj-primary);
  font-size: 1.1rem;
  background: var(--kapoj-primary-soft);
  border: 1px solid color-mix(in srgb, var(--kapoj-primary) 28%, transparent);
  border-radius: var(--kapoj-radius-md);
}

.resource-card__body {
  display: flex;
  flex: 1 1 auto;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.resource-card__title {
  color: var(--kapoj-text);
  font-size: 0.95rem;
  font-weight: 600;
}

.resource-card__sub {
  color: var(--kapoj-text-secondary);
  font-size: 0.8125rem;
}

.resource-card__arrow {
  color: var(--kapoj-text-muted);
  font-size: 0.85rem;
}

.package-card {
  flex-wrap: wrap;
}

.package-card .resource-card__sub {
  line-height: 1.5;
}

.contest-problem-nav {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-1);
}

.contest-problem-nav__title {
  margin: 0 0 var(--kapoj-space-2);
  color: var(--kapoj-text);
  font-size: 0.95rem;
  font-weight: 600;
}

.contest-problem-link {
  display: flex;
  align-items: center;
  gap: var(--kapoj-space-2);
  padding: var(--kapoj-space-2) var(--kapoj-space-3);
  color: var(--kapoj-text-secondary);
  font-size: 0.875rem;
  text-decoration: none;
  border: 1px solid transparent;
  border-radius: var(--kapoj-radius-sm);
  transition:
    background var(--kapoj-transition),
    border-color var(--kapoj-transition),
    color var(--kapoj-transition);
}

.contest-problem-link:hover {
  color: var(--kapoj-text);
  background: var(--kapoj-bg);
  border-color: var(--kapoj-border);
}

.contest-problem-link.active {
  color: var(--kapoj-text);
  background: var(--kapoj-primary-soft);
  border-color: color-mix(in srgb, var(--kapoj-primary) 35%, transparent);
}

.contest-problem-link__id {
  flex: 0 0 auto;
  min-width: 1.4em;
  color: var(--kapoj-primary);
  font-weight: 700;
  text-align: center;
}

.contest-problem-link__title {
  flex: 1 1 auto;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.contest-problem-link__arrow {
  flex: 0 0 auto;
  color: var(--kapoj-text-muted);
  font-size: 0.75rem;
}

@media (max-width: 1024px) {
  .detail-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .info-column {
    position: static;
  }
}

@media (max-width: 700px) {
  .sample-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .meta-bar {
    gap: var(--kapoj-space-2);
  }
}
</style>
