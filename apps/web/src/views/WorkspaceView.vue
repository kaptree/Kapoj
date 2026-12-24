<script setup lang="ts">
import {
  computed,
  defineAsyncComponent,
  nextTick,
  onBeforeUnmount,
  onMounted,
  reactive,
  ref,
  watch,
} from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Button from 'primevue/button'
import Dialog from 'primevue/dialog'
import Message from 'primevue/message'
import Select from 'primevue/select'
import Textarea from 'primevue/textarea'
import ToggleSwitch from 'primevue/toggleswitch'
import { useToast } from 'primevue/usetoast'

import { completeCode, formatCode, getAIConfig, optimizeCode } from '@/api/ai'
import { createCodeRun, getCodeRun, listCodeRuns } from '@/api/codeRuns'
import { getContest } from '@/api/contests'
import { ApiError } from '@/api/http'
import { getProblem } from '@/api/problems'
import { createSubmission } from '@/api/submissions'
import type {
  AIConfigView,
  CodeRunDetail,
  CodeRunListItem,
  CodeRunMode,
  CodeRunStatus,
  ContestDetail,
  ProblemDetail,
} from '@/api/types'
import CodeEditorSkeleton from '@/components/CodeEditorSkeleton.vue'
import MarkdownView from '@/components/MarkdownView.vue'
import CompanionAvatar from '@/components/companion/CompanionAvatar.vue'
import AppDifficultyTag from '@/components/ui/AppDifficultyTag.vue'
import AppEmptyState from '@/components/ui/AppEmptyState.vue'
import AppErrorState from '@/components/ui/AppErrorState.vue'
import AppLoadingState from '@/components/ui/AppLoadingState.vue'
import AppPageHeader from '@/components/ui/AppPageHeader.vue'
import AppStatusTag from '@/components/ui/AppStatusTag.vue'
import AppSurface from '@/components/ui/AppSurface.vue'
import { useMediaQuery } from '@/composables/useMediaQuery'
import { PERM } from '@/permissions'
import { useAuthStore } from '@/stores/auth'
import { useCompanionStore } from '@/stores/companion'
import { usePreferencesStore } from '@/stores/preferences'
import { useTheme } from '@/theme/theme'
import { DEFAULT_CODE_TEMPLATES } from '@/utils/codeTemplates'
import { copyText } from '@/utils/clipboard'
import { formatDateTime } from '@/utils/format'
import {
  editorLanguage,
  languageLabel,
  statusLabel,
  SUBMISSION_LANGUAGES,
  type CodeSubmissionLanguage,
} from '@/utils/submission'
import {
  codeDraftKey,
  EDITOR_FONT_SIZES,
  loadEditorSettings,
  MAX_CODE_BYTES,
  MAX_STDIN_BYTES,
  saveEditorSettings,
  type EditorSettings,
} from '@/utils/workspace'

// Load the CodeMirror bundle only when the submit page renders, after the
// problem header and form. The skeleton keeps the editor slot at a fixed size.
const CodeEditor = defineAsyncComponent({
  loader: () => import('@/components/CodeEditor.vue'),
  loadingComponent: CodeEditorSkeleton,
  delay: 0,
})

const route = useRoute()
const router = useRouter()
const toast = useToast()
const auth = useAuthStore()
const companion = useCompanionStore()
const preferences = usePreferencesStore()
const { isDark } = useTheme()
const isMobile = useMediaQuery('(max-width: 900px)')

// App.vue loads the store at startup; standalone mounts need their own load.
companion.load()

const problemId = computed(() => Number(route.params.id))
const contestId = computed(() => {
  const raw = Array.isArray(route.query.contestId)
    ? route.query.contestId[0]
    : route.query.contestId
  const n = Number(raw)
  return Number.isInteger(n) && n > 0 ? n : 0
})

// Draft keys must stay stable during unmount, when route params may already be
// cleared. The submit route does not reuse the component across problems.
const draftProblemId = problemId.value
const draftContestId = contestId.value
const draftUserId = Number(auth.user?.id ?? 0) || 0
const draftScope = draftContestId > 0 ? `contest:${draftContestId}` : 'practice'

const problem = ref<ProblemDetail | null>(null)
const contest = ref<ContestDetail | null>(null)
const contestTitle = computed(() => contest.value?.title ?? '')
const loading = ref(false)
const submitting = ref(false)
const error = ref('')
const isObjective = computed(() => problem.value?.type === 'objective')
const isTraditional = computed(() => problem.value?.type === 'traditional')
const answer = ref('')
const language = ref<CodeSubmissionLanguage>(preferences.defaultLanguage)
const drafts = reactive<Record<CodeSubmissionLanguage, string>>({
  c: '',
  cpp: '',
  python3: '',
  java: '',
  go: '',
})

const typeLabels = {
  traditional: '传统题',
  special: '特判题',
  interactive: '交互题',
  objective: '客观题',
} as const

const code = computed({
  get: () => drafts[language.value],
  set: (value: string) => {
    drafts[language.value] = value
  },
})

const MAX_CODE_BYTES_LEGACY = MAX_CODE_BYTES

interface CodeEditorInstance {
  getCursorByteOffset(): number
  insertAtCursor(text: string): void
  focus?(): void
}

const editorRef = ref<CodeEditorInstance | null>(null)

const aiConfig = ref<AIConfigView | null>(null)
const aiAvailable = ref(true)
const aiLoadFailed = ref(false)
const aiBusy = ref<'complete' | 'format' | 'optimize' | null>(null)

const formatDialogVisible = ref(false)
const formatPreview = ref('')
const optimizeDialogVisible = ref(false)
const optimizePreview = ref('')
const optimizeSuggestions = ref('')

const aiConfigured = computed(() => aiConfig.value?.configured === true)
const aiKeyConfigured = computed(() => aiConfig.value?.keyConfigured === true)
const contestAIDisabled = computed(
  () =>
    contest.value?.status === 'running' &&
    contest.value.disableAi &&
    !auth.can(PERM.contest.update),
)
const aiButtonsDisabled = computed(
  () =>
    aiBusy.value !== null ||
    !aiAvailable.value ||
    aiLoadFailed.value ||
    !aiKeyConfigured.value ||
    !aiConfigured.value ||
    contestAIDisabled.value,
)
const showKeyMissingBanner = computed(
  () =>
    aiAvailable.value &&
    !aiLoadFailed.value &&
    aiConfig.value !== null &&
    aiConfig.value.keyConfigured === false,
)
const showConfigBanner = computed(
  () =>
    aiAvailable.value &&
    !aiLoadFailed.value &&
    aiConfig.value !== null &&
    aiConfig.value.keyConfigured !== false &&
    !aiConfig.value.configured,
)
const optimizeCanApply = computed(
  () => optimizePreview.value !== '' && optimizePreview.value !== code.value,
)

// ---- Single-component LeetCode-style online workspace ----------------------

const mobileTab = ref<'problem' | 'code'>('code')
const showStatement = computed(() => !isMobile.value || mobileTab.value === 'problem')
const showCode = computed(() => !isMobile.value || mobileTab.value === 'code')
const bottomTab = ref<'testcase' | 'result'>('testcase')
const testPanelCollapsed = ref(true)
const workspaceRef = ref<HTMLElement | null>(null)
const leftWidthPercent = ref(44)
const resultHeightPx = ref(240)
let stopResize: (() => void) | null = null

const editorSettings = reactive<EditorSettings>(loadEditorSettings(draftUserId || undefined))
const settingsOpen = ref(false)
const fullscreen = ref(false)
const fontOptions = EDITOR_FONT_SIZES.map((size) => ({ value: size, label: `${size} px` }))
const themeOptions = [
  { value: 'dark', label: '深色' },
  { value: 'light', label: '浅色' },
]

const ideMainStyle = computed(() => {
  if (isMobile.value || fullscreen.value) return {}
  return {
    gridTemplateColumns: `${leftWidthPercent.value}% 6px minmax(0, 1fr)`,
  }
})
const testPanelStyle = computed(() => {
  if (isMobile.value) return {}
  return { height: testPanelCollapsed.value ? 'auto' : `${resultHeightPx.value}px` }
})

const stdin = ref('')
const expectedOutput = ref('')
const activeRun = ref<CodeRunDetail | null>(null)
const activeRunId = ref<number | null>(null)
const running = ref(false)
const runError = ref('')
const runHistoryOpen = ref(false)
const historyItems = ref<CodeRunListItem[]>([])
const historyLoading = ref(false)
const historyError = ref('')

const stdinBytes = computed(() => byteLength(stdin.value))
const expectedOutputBytes = computed(() => byteLength(expectedOutput.value))
const runIsPending = computed(() => {
  const status = activeRun.value?.status
  return running.value || status === 'pending' || status === 'judging'
})
const runCases = computed(() => activeRun.value?.result?.cases ?? [])
const runIsSample = computed(() => activeRun.value?.mode === 'sample')
const runOutput = computed(() => activeRun.value?.result?.output ?? '')
const runStderr = computed(() => activeRun.value?.result?.stderr ?? '')
const runExpectedOutput = computed(() => activeRun.value?.expectedOutput ?? '')

let runSource: EventSource | null = null
let runSeq = 0
let pollTimer: number | undefined
let historySeq = 0

function byteLength(value: string): number {
  return new TextEncoder().encode(value).length
}

function terminalStatus(status: CodeRunStatus): boolean {
  return status !== 'pending' && status !== 'judging'
}

function clearPollTimer() {
  if (pollTimer !== undefined) {
    window.clearTimeout(pollTimer)
    pollTimer = undefined
  }
}

function schedulePoll(id: number, seq: number) {
  clearPollTimer()
  pollTimer = window.setTimeout(() => {
    pollTimer = undefined
    void refreshRun(id, seq)
  }, 600)
}

async function refreshRun(id: number, seq: number) {
  try {
    const detail = await getCodeRun(id)
    if (seq !== runSeq) return
    activeRun.value = detail
    if (terminalStatus(detail.status)) {
      running.value = false
      clearPollTimer()
      if (runHistoryOpen.value) void loadRunHistory()
    } else {
      running.value = true
      schedulePoll(id, seq)
    }
  } catch (e) {
    if (seq !== runSeq) return
    running.value = false
    clearPollTimer()
    runError.value = e instanceof ApiError ? e.message : '获取运行结果失败，请稍后再试'
  }
}

function startTrackingRun(id: number): number {
  const seq = ++runSeq
  clearPollTimer()
  activeRunId.value = id
  runError.value = ''
  running.value = true
  mobileTab.value = 'code'
  bottomTab.value = 'result'
  testPanelCollapsed.value = false
  void refreshRun(id, seq)
  return seq
}

async function loadRunHistory() {
  const seq = ++historySeq
  historyLoading.value = true
  historyError.value = ''
  try {
    const page = await listCodeRuns({ problemId: draftProblemId, pageSize: 20 })
    if (seq !== historySeq) return
    historyItems.value = page.items
  } catch (e) {
    if (seq !== historySeq) return
    historyError.value = e instanceof ApiError ? e.message : '加载运行历史失败'
  } finally {
    if (seq === historySeq) historyLoading.value = false
  }
}

function openRunHistory() {
  runHistoryOpen.value = true
  void loadRunHistory()
}

function openRunHistoryItem(id: number) {
  runHistoryOpen.value = false
  activeRun.value = null
  running.value = true
  startTrackingRun(id)
}

function onRunStreamMessage(event: MessageEvent) {
  if (!running.value || activeRunId.value == null) return
  try {
    const data = JSON.parse(String(event.data)) as { runId?: number }
    if (data.runId === activeRunId.value) {
      clearPollTimer()
      void refreshRun(activeRunId.value, runSeq)
    }
  } catch {
    // Ignore malformed SSE frames; polling remains the safety net.
  }
}

function connectRunStream() {
  if (typeof EventSource === 'undefined') return
  runSource = new EventSource('/api/runs/stream')
  runSource.onmessage = onRunStreamMessage
}

function toggleFullscreen() {
  fullscreen.value = !fullscreen.value
  if (fullscreen.value) {
    void nextTick(() => editorRef.value?.focus?.())
  }
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape' && fullscreen.value) fullscreen.value = false
}

function beginResizeLeft(event: PointerEvent) {
  if (isMobile.value || fullscreen.value) return
  const rect = workspaceRef.value?.getBoundingClientRect()
  if (!rect || rect.width <= 0) return
  event.preventDefault()
  stopResize?.()
  const startX = event.clientX
  const startPercent = leftWidthPercent.value
  const move = (e: PointerEvent) => {
    const delta = ((e.clientX - startX) / rect.width) * 100
    leftWidthPercent.value = Math.min(Math.max(startPercent + delta, 26), 68)
  }
  const up = () => stopResize?.()
  window.addEventListener('pointermove', move)
  window.addEventListener('pointerup', up, { once: true })
  document.body.style.userSelect = 'none'
  stopResize = () => {
    window.removeEventListener('pointermove', move)
    window.removeEventListener('pointerup', up)
    document.body.style.userSelect = ''
    stopResize = null
  }
}

function beginResizeResult(event: PointerEvent) {
  if (isMobile.value) return
  event.preventDefault()
  stopResize?.()
  const startY = event.clientY
  const startHeight = resultHeightPx.value
  const workspaceHeight = workspaceRef.value?.getBoundingClientRect().height || window.innerHeight
  const maxHeight = Math.max(160, workspaceHeight * 0.7)
  const move = (e: PointerEvent) => {
    const next = startHeight - (e.clientY - startY)
    resultHeightPx.value = Math.min(Math.max(Math.round(next), 120), Math.round(maxHeight))
  }
  const up = () => stopResize?.()
  window.addEventListener('pointermove', move)
  window.addEventListener('pointerup', up, { once: true })
  document.body.style.userSelect = 'none'
  stopResize = () => {
    window.removeEventListener('pointermove', move)
    window.removeEventListener('pointerup', up)
    document.body.style.userSelect = ''
    stopResize = null
  }
}

function nudgeLeft(event: KeyboardEvent, delta: number) {
  event.preventDefault()
  leftWidthPercent.value = Math.min(Math.max(leftWidthPercent.value + delta, 26), 68)
}

function nudgeResult(event: KeyboardEvent, delta: number) {
  event.preventDefault()
  resultHeightPx.value = Math.max(120, resultHeightPx.value + delta)
}

function fillSample(index: number) {
  const sample = problem.value?.samples[index]
  if (!sample) return
  stdin.value = sample.input
  expectedOutput.value = sample.output
  bottomTab.value = 'testcase'
  testPanelCollapsed.value = false
}

function toggleTestPanel() {
  testPanelCollapsed.value = !testPanelCollapsed.value
}

function selectBottomTab(tab: 'testcase' | 'result') {
  bottomTab.value = tab
  testPanelCollapsed.value = false
}

function summaryLabel(status: CodeRunStatus, mode: CodeRunMode | undefined): string {
  if (status === 'accepted') return mode === 'sample' ? '样例通过' : '运行成功'
  return statusLabel(status)
}

function caseLabel(status: CodeRunStatus): string {
  return status === 'accepted' ? '样例通过' : statusLabel(status)
}

function modeLabel(mode: CodeRunMode | undefined): string {
  return mode === 'sample' ? '公开样例' : '自定义输入'
}

function historySummaryLabel(run: CodeRunListItem): string {
  if (run.status === 'accepted') return run.mode === 'sample' ? '样例通过' : '运行成功'
  return statusLabel(run.status)
}

async function copySample(text: string) {
  try {
    await copyText(text)
    toast.add({ severity: 'success', summary: '已复制', life: 2000 })
  } catch {
    toast.add({ severity: 'error', summary: '复制失败', detail: '请手动选择文本', life: 3000 })
  }
}

async function runCode(mode: CodeRunMode) {
  if (!problem.value || running.value) return
  if (problem.value.type !== 'traditional') {
    toast.add({ severity: 'warn', summary: '当前题型暂不支持在线运行', life: 3000 })
    return
  }
  const lang = language.value
  const source = code.value
  if (!source.trim()) {
    toast.add({ severity: 'warn', summary: '代码不能为空', life: 3000 })
    return
  }
  if (byteLength(source) > MAX_CODE_BYTES_LEGACY) {
    toast.add({ severity: 'warn', summary: '代码不能超过 64 KiB', life: 3000 })
    return
  }
  if (mode === 'sample' && !problem.value.samples.length) {
    toast.add({ severity: 'warn', summary: '该题目暂无公开样例', life: 3000 })
    return
  }
  if (mode === 'custom' && stdinBytes.value > MAX_STDIN_BYTES) {
    toast.add({ severity: 'warn', summary: '标准输入不能超过 64 KiB', life: 3000 })
    return
  }
  if (mode === 'custom' && expectedOutputBytes.value > MAX_STDIN_BYTES) {
    toast.add({ severity: 'warn', summary: '预期输出不能超过 64 KiB', life: 3000 })
    return
  }
  saveDraft(lang, source)
  running.value = true
  runError.value = ''
  activeRun.value = null
  mobileTab.value = 'code'
  bottomTab.value = 'result'
  testPanelCollapsed.value = false
  try {
    const created = await createCodeRun(problemId.value, {
      language: lang,
      code: source,
      mode,
      ...(mode === 'custom' ? { stdin: stdin.value, expectedOutput: expectedOutput.value } : {}),
      ...(contestId.value > 0 ? { contestId: contestId.value } : {}),
    })
    startTrackingRun(created.id)
  } catch (e) {
    running.value = false
    const message = e instanceof ApiError ? e.message : '运行失败，请稍后再试'
    runError.value = message
    toast.add({
      severity: 'error',
      summary: '运行失败',
      detail: message,
      life: 4000,
    })
  }
}

function runCustom() {
  void runCode('custom')
}

function runSamples() {
  void runCode('sample')
}

// ---- Existing AI / submission flow ----------------------------------------

/**
 * While the async editor loads, its template ref points at the skeleton, which
 * has no editor methods. Fall back to the end of the code in that window.
 */
function getEditorCursorOffset(): number {
  const editor = editorRef.value
  if (!editor || typeof editor.getCursorByteOffset !== 'function') return byteLength(code.value)
  return editor.getCursorByteOffset()
}

/** Insert at the cursor only once the real editor is mounted. */
function insertAtEditorCursor(text: string) {
  const editor = editorRef.value
  if (!editor || typeof editor.insertAtCursor !== 'function') return
  editor.insertAtCursor(text)
}

function handleAIError(e: unknown) {
  if (e instanceof ApiError) {
    if (e.code === 40302) {
      toast.add({ severity: 'warn', summary: '比赛期间已禁用 AI', life: 4000 })
      return
    }
    if (e.code === 40002) {
      aiConfig.value = {
        configured: false,
        keyConfigured: false,
        provider: '',
        modelName: '',
        apiKeyMasked: '',
        providers: aiConfig.value?.providers ?? [],
      }
      toast.add({ severity: 'warn', summary: '管理员尚未配置 AI 密钥', life: 4000 })
      return
    }
    if (e.code === 40001) {
      aiConfig.value = {
        configured: false,
        keyConfigured: true,
        provider: '',
        modelName: '',
        apiKeyMasked: '',
        providers: aiConfig.value?.providers ?? [],
      }
      toast.add({
        severity: 'warn',
        summary: '尚未配置 AI 模型',
        detail: '请先在 AI 设置中配置后使用',
        life: 4000,
      })
      return
    }
    if (e.code === 42903) {
      toast.add({ severity: 'warn', summary: '操作过于频繁，请稍后再试', life: 4000 })
      return
    }
    if (e.code === 50200 || e.code === 50300) {
      toast.add({ severity: 'error', summary: 'AI 服务暂时不可用', life: 4000 })
      return
    }
    if (e.status === 404) {
      toast.add({ severity: 'warn', summary: 'AI 功能未启用', life: 4000 })
      return
    }
  }
  toast.add({ severity: 'error', summary: 'AI 请求失败，请稍后再试', life: 4000 })
}

function guardCodeTooLarge(): boolean {
  if (byteLength(code.value) <= MAX_CODE_BYTES_LEGACY) return false
  toast.add({ severity: 'warn', summary: '代码超过 64 KiB，无法使用 AI', life: 4000 })
  return true
}

async function loadAIConfig() {
  try {
    aiConfig.value = await getAIConfig()
    aiAvailable.value = true
    aiLoadFailed.value = false
  } catch (e) {
    aiConfig.value = null
    if (e instanceof ApiError && e.status === 404) {
      aiAvailable.value = false
      aiLoadFailed.value = false
    } else {
      aiAvailable.value = true
      aiLoadFailed.value = true
    }
  }
}

async function runComplete() {
  if (guardCodeTooLarge()) return
  const source = code.value
  const cursor = getEditorCursorOffset()
  aiBusy.value = 'complete'
  try {
    const result = await completeCode({
      code: source,
      language: language.value,
      cursor,
      problemId: problemId.value,
    })
    const completion = result.completion
    if (!completion || !completion.trim()) {
      toast.add({ severity: 'info', summary: '没有可插入的补全', life: 3000 })
      return
    }
    insertAtEditorCursor(completion)
  } catch (e) {
    handleAIError(e)
  } finally {
    aiBusy.value = null
  }
}

async function runFormat() {
  if (guardCodeTooLarge()) return
  const source = code.value
  aiBusy.value = 'format'
  try {
    const result = await formatCode({
      code: source,
      language: language.value,
      problemId: problemId.value,
    })
    if (result.code === source) {
      toast.add({ severity: 'info', summary: '代码已是格式化状态', life: 3000 })
      return
    }
    formatPreview.value = result.code
    formatDialogVisible.value = true
  } catch (e) {
    handleAIError(e)
  } finally {
    aiBusy.value = null
  }
}

function applyFormat() {
  code.value = formatPreview.value
  formatDialogVisible.value = false
}

async function runOptimize() {
  if (guardCodeTooLarge()) return
  const source = code.value
  aiBusy.value = 'optimize'
  try {
    const result = await optimizeCode({
      code: source,
      language: language.value,
      problemId: problemId.value,
    })
    optimizeSuggestions.value = result.suggestions
    optimizePreview.value = result.code
    optimizeDialogVisible.value = true
  } catch (e) {
    handleAIError(e)
  } finally {
    aiBusy.value = null
  }
}

function applyOptimize() {
  code.value = optimizePreview.value
  optimizeDialogVisible.value = false
}

function storageKey(lang: CodeSubmissionLanguage): string {
  return codeDraftKey(draftScope, draftProblemId, lang, draftUserId || undefined)
}

function loadDraft(lang: CodeSubmissionLanguage) {
  try {
    drafts[lang] = localStorage.getItem(storageKey(lang)) ?? preferences.templateFor(lang)
  } catch {
    drafts[lang] = preferences.templateFor(lang)
  }
}

let languageTouched = false
let applyingDefaultLanguage = false

watch(
  language,
  () => {
    if (!applyingDefaultLanguage) languageTouched = true
  },
  { flush: 'sync' },
)

function applyLoadedPreferences() {
  for (const lang of SUBMISSION_LANGUAGES) {
    const template = preferences.templateFor(lang.value)
    let stored: string | null = null
    try {
      stored = localStorage.getItem(storageKey(lang.value))
    } catch {
      stored = null
    }
    if (stored === null && drafts[lang.value] === DEFAULT_CODE_TEMPLATES[lang.value]) {
      drafts[lang.value] = template
    }
  }
  if (!languageTouched && preferences.defaultLanguage !== language.value) {
    applyingDefaultLanguage = true
    language.value = preferences.defaultLanguage
    applyingDefaultLanguage = false
  }
}

watch(
  () => preferences.loaded,
  (loaded) => {
    if (loaded) applyLoadedPreferences()
  },
  { immediate: true },
)

function saveDraft(lang: CodeSubmissionLanguage, value: string) {
  try {
    localStorage.setItem(storageKey(lang), value)
  } catch {
    // Private browsing or a full quota must not block submissions.
  }
}

let saveTimer: number | undefined

watch(code, () => {
  if (isObjective.value || !editorSettings.autoSave) return
  const lang = language.value
  const value = code.value
  if (saveTimer !== undefined) window.clearTimeout(saveTimer)
  saveTimer = window.setTimeout(() => {
    saveTimer = undefined
    saveDraft(lang, value)
  }, 500)
})

watch(
  editorSettings,
  () => {
    saveEditorSettings({ ...editorSettings }, draftUserId || undefined)
  },
  { deep: true },
)

onBeforeUnmount(() => {
  if (saveTimer !== undefined) window.clearTimeout(saveTimer)
  if (!isObjective.value && editorSettings.autoSave) saveDraft(language.value, code.value)
  clearPollTimer()
  runSource?.close()
  runSource = null
  stopResize?.()
  window.removeEventListener('keydown', onKeydown)
})

async function loadProblem() {
  loading.value = true
  error.value = ''
  try {
    problem.value = await getProblem(problemId.value)
  } catch (e) {
    error.value =
      e instanceof ApiError && e.code === 40400 ? '题目不存在' : '加载题目失败，请稍后再试'
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  // Drafts are keyed by problem/contest, not problem type. Load them before any
  // await so an early unmount flushes saved code instead of an empty draft.
  for (const lang of SUBMISSION_LANGUAGES) loadDraft(lang.value)

  if (route.query.contestId && contestId.value === 0) {
    toast.add({
      severity: 'warn',
      summary: '比赛参数无效',
      detail: '将按练习提交处理',
      life: 4000,
    })
  }

  const contestPromise =
    contestId.value > 0
      ? getContest(contestId.value)
          .then((c) => {
            contest.value = c
          })
          .catch(() => {
            contest.value = null
          })
      : Promise.resolve()

  await loadProblem()

  // Objective problems have no code tools or run stream.
  if (problem.value && !isObjective.value) {
    void loadAIConfig()
    connectRunStream()
    window.addEventListener('keydown', onKeydown)
  }

  await contestPromise
})

async function submitAnswer() {
  const text = answer.value.trim()
  if (!text) {
    toast.add({ severity: 'warn', summary: '答案不能为空', life: 3000 })
    return
  }

  submitting.value = true
  try {
    const created = await createSubmission({
      problemId: problemId.value,
      ...(contestId.value > 0 ? { contestId: contestId.value } : {}),
      answer: text,
    })
    toast.add({
      severity: 'success',
      summary: `已提交 #${created.id}`,
      detail: '正在评测',
      life: 3000,
    })
    const query: Record<string, string> = { problemId: String(problemId.value) }
    if (contestId.value > 0) query.contestId = String(contestId.value)
    await router.push({ name: 'submissions', query })
  } catch (e) {
    toast.add({
      severity: 'error',
      summary: '提交失败',
      detail: e instanceof ApiError ? e.message : '提交失败，请稍后再试',
      life: 4000,
    })
  } finally {
    submitting.value = false
  }
}

async function submit() {
  const lang = language.value
  const source = code.value
  if (!source.trim()) {
    toast.add({ severity: 'warn', summary: '代码不能为空', life: 3000 })
    return
  }

  saveDraft(lang, source)
  submitting.value = true
  try {
    const created = await createSubmission({
      problemId: problemId.value,
      contestId: contestId.value || undefined,
      language: lang,
      code: source,
    })
    toast.add({
      severity: 'success',
      summary: `已提交 #${created.id}`,
      detail: '正在评测',
      life: 3000,
    })
    const query: Record<string, string> = { problemId: String(problemId.value) }
    if (contestId.value > 0) query.contestId = String(contestId.value)
    await router.push({ name: 'submissions', query })
  } catch (e) {
    toast.add({
      severity: 'error',
      summary: '提交失败',
      detail: e instanceof ApiError ? e.message : '提交失败，请稍后再试',
      life: 4000,
    })
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="submit-page" :class="{ 'is-workspace-page': !!problem && !isObjective }">
    <AppSurface v-if="loading && !problem" padding="lg">
      <AppLoadingState label="正在加载题目" />
    </AppSurface>

    <div v-else-if="error" class="error-panel">
      <AppErrorState :description="error" @retry="loadProblem" />
      <Button as="router-link" to="/problems" label="返回题库" severity="secondary" outlined />
    </div>

    <div v-else-if="problem" class="submit-content" :class="{ 'is-ide-content': !isObjective }">
      <template v-if="isObjective">
        <AppPageHeader eyebrow="SUBMIT" :title="problem?.title ?? ''">
          <template #actions>
            <Button
              v-if="contestId > 0"
              as="router-link"
              :to="{ name: 'contest-detail', params: { id: contestId } }"
              :label="`返回比赛${contestTitle ? `：${contestTitle}` : ''}`"
              icon="pi pi-arrow-left"
              severity="secondary"
              outlined
            />
            <Button
              as="router-link"
              :to="{ name: 'problem-detail', params: { id: problem?.id ?? 0 } }"
              label="返回题目"
              icon="pi pi-book"
              severity="secondary"
              text
            />
          </template>
        </AppPageHeader>

        <div class="meta-bar">
          <span v-if="contestId > 0" class="contest-chip">比赛提交</span>
          <span class="slug-chip">{{ problem?.slug }}</span>
          <AppDifficultyTag :difficulty="problem?.difficulty ?? 0" show-label />
          <span class="type-chip">{{ typeLabels[problem?.type ?? 'traditional'] }}</span>
        </div>

        <AppSurface padding="lg" class="editor-card">
          <div class="answer-field">
            <label class="field-label" for="objective-answer">你的答案</label>
            <Textarea
              id="objective-answer"
              v-model="answer"
              data-test="objective-answer"
              class="answer-input"
              rows="8"
              maxlength="2000"
              placeholder="请输入答案"
              fluid
            />
            <p class="hint">提交时会自动去除答案首尾空白。</p>
          </div>
          <div class="answer-actions">
            <span class="char-count">{{ answer.length }} / 2000</span>
            <Button
              type="button"
              label="提交答案"
              icon="pi pi-send"
              :loading="submitting"
              class="submit-button"
              @click="submitAnswer"
            />
          </div>
        </AppSurface>
      </template>

      <div
        v-else
        class="coding-workspace"
        :class="{ 'is-fullscreen': fullscreen, 'is-mobile': isMobile }"
        data-test="coding-workspace"
      >
        <header class="ide-topbar">
          <div class="ide-topbar__left">
            <RouterLink
              v-if="contestId > 0"
              :to="{ name: 'contest-detail', params: { id: contestId } }"
              class="topbar-back"
            >
              <i class="pi pi-arrow-left" aria-hidden="true" />
              返回比赛{{ contestTitle ? `：${contestTitle}` : '' }}
            </RouterLink>
            <RouterLink
              :to="{ name: 'problem-detail', params: { id: problem.id } }"
              class="topbar-back"
            >
              <i class="pi pi-book" aria-hidden="true" />
              返回题目
            </RouterLink>
            <div class="ide-title">
              <h1>{{ problem.id }}. {{ problem.title }}</h1>
              <div class="ide-meta">
                <span v-if="contestId > 0" class="contest-chip">比赛提交</span>
                <AppDifficultyTag :difficulty="problem.difficulty" show-label />
                <span class="type-chip">{{ typeLabels[problem.type] }}</span>
                <span class="meta-item">
                  <i class="pi pi-clock" aria-hidden="true" />
                  <span class="num">{{ problem.timeLimitMs }} ms</span>
                </span>
                <span class="meta-item">
                  <i class="pi pi-database" aria-hidden="true" />
                  <span class="num">{{ problem.memoryLimitMb }} MB</span>
                </span>
              </div>
            </div>
          </div>
          <div class="ide-topbar__actions">
            <Button
              type="button"
              label="运行"
              icon="pi pi-play"
              size="small"
              severity="secondary"
              :loading="running && bottomTab === 'result'"
              :disabled="running || !isTraditional"
              data-test="run-custom-button"
              @click="runCustom"
            />
            <Button
              type="button"
              label="运行样例"
              icon="pi pi-list-check"
              size="small"
              severity="secondary"
              :disabled="running || !isTraditional || !problem.samples.length"
              data-test="run-sample-button"
              @click="runSamples"
            />
            <Button
              type="button"
              :label="`提交 ${languageLabel(language)} 代码`"
              icon="pi pi-send"
              size="small"
              :loading="submitting"
              class="submit-button"
              @click="submit"
            />
          </div>
        </header>

        <div v-if="isMobile" class="mobile-tabs" role="tablist" aria-label="工作台面板">
          <button
            type="button"
            role="tab"
            class="mobile-tab"
            :class="{ 'is-active': mobileTab === 'problem' }"
            :aria-selected="mobileTab === 'problem'"
            data-test="mobile-problem-tab"
            @click="mobileTab = 'problem'"
          >
            <i class="pi pi-book" aria-hidden="true" /> 题目
          </button>
          <button
            type="button"
            role="tab"
            class="mobile-tab"
            :class="{ 'is-active': mobileTab === 'code' }"
            :aria-selected="mobileTab === 'code'"
            data-test="mobile-code-tab"
            @click="mobileTab = 'code'"
          >
            <i class="pi pi-code" aria-hidden="true" /> 代码
          </button>
        </div>

        <div ref="workspaceRef" class="ide-layout" :style="ideMainStyle">
          <aside v-show="showStatement" class="statement-pane" aria-label="题目描述">
            <div class="pane-tabbar">
              <span class="pane-tab is-active">题目描述</span>
              <RouterLink :to="`/problems/${problem.id}/official-solution`" class="pane-tab">
                官方题解
              </RouterLink>
              <RouterLink :to="`/problems/${problem.id}/solutions`" class="pane-tab">
                解题思路
              </RouterLink>
              <RouterLink
                :to="{
                  path: '/submissions',
                  query: {
                    problemId: String(problem.id),
                    ...(contestId > 0 ? { contestId: String(contestId) } : {}),
                  },
                }"
                class="pane-tab"
              >
                提交记录
              </RouterLink>
            </div>

            <div class="statement-scroll">
              <header class="statement-head">
                <p class="statement-eyebrow">PROBLEM // {{ problem.slug.toUpperCase() }}</p>
                <h2 class="statement-title">{{ problem.id }}. {{ problem.title }}</h2>
                <div class="statement-meta">
                  <AppDifficultyTag :difficulty="problem.difficulty" show-label />
                  <span class="meta-chip">{{ typeLabels[problem.type] }}</span>
                  <span v-for="tag in problem.tags" :key="tag" class="tag-chip">{{ tag }}</span>
                </div>
              </header>

              <section aria-labelledby="workspace-statement-title">
                <h3 id="workspace-statement-title" class="section-title">题目描述</h3>
                <MarkdownView :source="problem.statementMd" :theme="isDark ? 'dark' : 'light'" />
              </section>

              <section v-if="problem.inputFormatMd" aria-labelledby="workspace-input-title">
                <h3 id="workspace-input-title" class="section-title">输入格式</h3>
                <MarkdownView :source="problem.inputFormatMd" :theme="isDark ? 'dark' : 'light'" />
              </section>

              <section v-if="problem.outputFormatMd" aria-labelledby="workspace-output-title">
                <h3 id="workspace-output-title" class="section-title">输出格式</h3>
                <MarkdownView :source="problem.outputFormatMd" :theme="isDark ? 'dark' : 'light'" />
              </section>

              <section aria-labelledby="workspace-limits-title">
                <h3 id="workspace-limits-title" class="section-title">数据范围与限制</h3>
                <dl class="limits-grid">
                  <div>
                    <dt>时间限制</dt>
                    <dd class="num">{{ problem.timeLimitMs }} ms</dd>
                  </div>
                  <div>
                    <dt>内存限制</dt>
                    <dd class="num">{{ problem.memoryLimitMb }} MB</dd>
                  </div>
                  <div>
                    <dt>题目类型</dt>
                    <dd>{{ typeLabels[problem.type] }}</dd>
                  </div>
                  <div v-if="problem.source">
                    <dt>来源</dt>
                    <dd>{{ problem.source }}</dd>
                  </div>
                </dl>
              </section>

              <section v-if="problem.samples.length" aria-labelledby="workspace-samples-title">
                <h3 id="workspace-samples-title" class="section-title">样例</h3>
                <div v-for="(sample, index) in problem.samples" :key="index" class="sample-pair">
                  <div class="sample-panel">
                    <div class="sample-head">
                      <span>输入 {{ index + 1 }}</span>
                      <Button
                        type="button"
                        text
                        size="small"
                        icon="pi pi-copy"
                        label="复制"
                        :aria-label="`复制输入 ${index + 1}`"
                        @click="copySample(sample.input)"
                      />
                    </div>
                    <pre tabindex="0" class="sample-block">{{ sample.input }}</pre>
                  </div>
                  <div class="sample-panel">
                    <div class="sample-head">
                      <span>输出 {{ index + 1 }}</span>
                      <Button
                        type="button"
                        text
                        size="small"
                        icon="pi pi-copy"
                        label="复制"
                        :aria-label="`复制输出 ${index + 1}`"
                        @click="copySample(sample.output)"
                      />
                    </div>
                    <pre tabindex="0" class="sample-block">{{ sample.output }}</pre>
                  </div>
                </div>
              </section>

              <section aria-labelledby="workspace-hint-title">
                <h3 id="workspace-hint-title" class="section-title">题目提示</h3>
                <MarkdownView
                  v-if="problem.hintMd"
                  :source="problem.hintMd"
                  :theme="isDark ? 'dark' : 'light'"
                />
                <p v-else class="empty-hint">暂无提示</p>
              </section>
            </div>
          </aside>

          <div
            v-if="!isMobile && !fullscreen"
            class="resize-handle resize-handle--vertical"
            role="separator"
            aria-orientation="vertical"
            aria-label="调整题目与编辑器宽度"
            tabindex="0"
            data-test="workspace-splitter"
            @pointerdown="beginResizeLeft"
            @keydown.left="nudgeLeft($event, -2)"
            @keydown.right="nudgeLeft($event, 2)"
          />

          <section v-show="showCode" class="editor-pane" aria-label="代码编辑器">
            <div class="editor-pane__head">
              <div class="editor-pane__title">
                <span class="code-label"><i class="pi pi-code" aria-hidden="true" /> Code</span>
                <div class="language-field">
                  <label class="field-label" for="submission-language">语言</label>
                  <Select
                    v-model="language"
                    input-id="submission-language"
                    :options="SUBMISSION_LANGUAGES"
                    option-label="label"
                    option-value="value"
                    class="language-select"
                  />
                </div>
              </div>
              <div class="editor-pane__tools">
                <div class="ai-toolbar">
                  <CompanionAvatar
                    v-if="companion.effectiveEnabled"
                    class="ai-toolbar__avatar"
                    pose="chibi"
                    size="xs"
                  />
                  <Button
                    type="button"
                    label="AI 补全"
                    icon="pi pi-sparkles"
                    size="small"
                    text
                    data-test="ai-complete-button"
                    :loading="aiBusy === 'complete'"
                    :disabled="aiButtonsDisabled"
                    @click="runComplete"
                  />
                  <Button
                    type="button"
                    label="AI 格式化"
                    icon="pi pi-sparkles"
                    size="small"
                    text
                    data-test="ai-format-button"
                    :loading="aiBusy === 'format'"
                    :disabled="aiButtonsDisabled"
                    @click="runFormat"
                  />
                  <Button
                    type="button"
                    label="AI 优化"
                    icon="pi pi-sparkles"
                    size="small"
                    text
                    data-test="ai-optimize-button"
                    :loading="aiBusy === 'optimize'"
                    :disabled="aiButtonsDisabled"
                    @click="runOptimize"
                  />
                </div>
                <Button
                  type="button"
                  label="设置"
                  icon="pi pi-sliders-h"
                  size="small"
                  severity="secondary"
                  outlined
                  data-test="editor-settings-button"
                  @click="settingsOpen = true"
                />
                <Button
                  type="button"
                  :label="fullscreen ? '退出全屏' : '全屏'"
                  :icon="fullscreen ? 'pi pi-window-minimize' : 'pi pi-expand'"
                  size="small"
                  severity="secondary"
                  outlined
                  data-test="editor-fullscreen-button"
                  @click="toggleFullscreen"
                />
              </div>
            </div>

            <div class="editor-pane__body">
              <Message
                v-if="contestAIDisabled"
                data-test="contest-ai-banner"
                severity="warn"
                :closable="false"
              >
                比赛期间已禁用 AI，管理员可在比赛设置中调整。
              </Message>
              <Message v-if="!isTraditional" severity="info" :closable="false">
                当前题型暂不支持在线运行，仍可使用正式提交。
              </Message>
              <Message v-if="!aiAvailable" severity="warn" :closable="false">
                AI 功能未启用
              </Message>
              <Message v-else-if="showKeyMissingBanner" severity="warn" :closable="false">
                管理员尚未配置 AI 密钥
              </Message>
              <Message v-else-if="showConfigBanner" severity="info" :closable="false">
                尚未配置 AI 模型，配置后可使用补全/格式化/优化
                <RouterLink to="/settings/ai" class="ai-config-link">去配置</RouterLink>
              </Message>

              <div class="editor-wrap">
                <CodeEditor
                  ref="editorRef"
                  v-model="code"
                  :language="editorLanguage(language)"
                  :font-size="editorSettings.fontSize"
                  :theme="editorSettings.theme"
                  :height="fullscreen ? '100%' : '520px'"
                />
              </div>
              <p class="workspace-note">
                <i class="pi pi-info-circle" aria-hidden="true" />
                在线运行不会计入提交统计；草稿自动保存于本机
              </p>
            </div>

            <div
              v-if="!isMobile && !testPanelCollapsed"
              class="resize-handle resize-handle--horizontal"
              role="separator"
              aria-orientation="horizontal"
              aria-label="调整测试面板高度"
              tabindex="0"
              data-test="result-splitter"
              @pointerdown="beginResizeResult"
              @keydown.up="nudgeResult($event, 20)"
              @keydown.down="nudgeResult($event, -20)"
            />

            <div
              class="test-panel"
              :class="{ 'is-collapsed': testPanelCollapsed }"
              :style="testPanelStyle"
              data-test="workspace-result-pane"
            >
              <div class="test-panel__head">
                <div class="test-tabs" role="tablist" aria-label="测试面板">
                  <button
                    type="button"
                    role="tab"
                    class="test-tab"
                    :class="{ 'is-active': bottomTab === 'testcase' }"
                    :aria-selected="bottomTab === 'testcase'"
                    data-test="testcase-tab"
                    @click="selectBottomTab('testcase')"
                  >
                    <i class="pi pi-keyboard" aria-hidden="true" /> 测试用例
                  </button>
                  <button
                    type="button"
                    role="tab"
                    class="test-tab"
                    :class="{ 'is-active': bottomTab === 'result' }"
                    :aria-selected="bottomTab === 'result'"
                    data-test="test-result-tab"
                    @click="selectBottomTab('result')"
                  >
                    <i class="pi pi-play" aria-hidden="true" /> 测试结果
                  </button>
                </div>
                <div class="test-panel__actions">
                  <Button
                    type="button"
                    label="运行历史"
                    icon="pi pi-history"
                    size="small"
                    severity="secondary"
                    text
                    data-test="run-history-button"
                    @click="openRunHistory"
                  />
                  <Button
                    type="button"
                    :label="testPanelCollapsed ? '展开测试用例' : '折叠测试用例'"
                    :icon="testPanelCollapsed ? 'pi pi-chevron-up' : 'pi pi-chevron-down'"
                    size="small"
                    severity="secondary"
                    outlined
                    class="test-panel-toggle"
                    :aria-expanded="!testPanelCollapsed"
                    data-test="test-panel-toggle"
                    @click="toggleTestPanel"
                  />
                </div>
              </div>

              <div v-show="!testPanelCollapsed" class="test-panel__body">
                <div v-show="bottomTab === 'testcase'" class="testcase-pane">
                  <div v-if="problem.samples.length" class="sample-fill-row">
                    <span>填入公开样例：</span>
                    <Button
                      v-for="(_, index) in problem.samples"
                      :key="index"
                      type="button"
                      size="small"
                      text
                      :label="`样例 ${index + 1}`"
                      :data-test="`sample-fill-${index}`"
                      @click="fillSample(index)"
                    />
                  </div>
                  <div class="stdin-head">
                    <label for="workspace-stdin">
                      标准输入（自定义输入运行时发送，最多 64 KiB）
                    </label>
                    <span class="num" :class="{ 'is-over': stdinBytes > MAX_STDIN_BYTES }">
                      {{ stdinBytes }} / {{ MAX_STDIN_BYTES }} B
                    </span>
                  </div>
                  <Textarea
                    id="workspace-stdin"
                    v-model="stdin"
                    class="stdin-input"
                    rows="4"
                    fluid
                    placeholder="输入将作为标准输入发送给程序；运行公开样例时忽略此内容"
                    data-test="run-stdin"
                  />
                  <div class="stdin-head">
                    <label for="workspace-expected-output">
                      预期输出（可选，填写后运行会自动与程序输出比对）
                    </label>
                    <span class="num" :class="{ 'is-over': expectedOutputBytes > MAX_STDIN_BYTES }">
                      {{ expectedOutputBytes }} / {{ MAX_STDIN_BYTES }} B
                    </span>
                  </div>
                  <Textarea
                    id="workspace-expected-output"
                    v-model="expectedOutput"
                    class="stdin-input"
                    rows="4"
                    fluid
                    placeholder="留空仅运行并展示输出；填写后自动比对，不一致判定为答案错误"
                    data-test="run-expected-output"
                  />
                </div>

                <div v-show="bottomTab === 'result'" class="result-pane-body">
                  <AppLoadingState
                    v-if="runIsPending"
                    label="正在运行代码，请稍候…"
                    data-test="run-loading"
                  />
                  <div v-else-if="runError" class="result-error" role="alert">
                    <i class="pi pi-exclamation-triangle" aria-hidden="true" />
                    <span>{{ runError }}</span>
                  </div>
                  <AppEmptyState
                    v-else-if="!activeRun"
                    icon="pi pi-play-circle"
                    title="还没有运行结果"
                    description="点击顶部「运行」测试自定义输入，或点击「运行样例」检查全部公开样例。"
                  />
                  <template v-else>
                    <div class="result-summary">
                      <AppStatusTag
                        :status="activeRun.status"
                        :label="summaryLabel(activeRun.status, activeRun.mode)"
                      />
                      <span class="summary-chip">{{ modeLabel(activeRun.mode) }}</span>
                      <span class="summary-metric">
                        <i class="pi pi-clock" aria-hidden="true" />
                        <span class="num">{{ activeRun.timeUsedMs }} ms</span>
                      </span>
                      <span class="summary-metric">
                        <i class="pi pi-database" aria-hidden="true" />
                        <span class="num">{{ activeRun.memoryUsedKb }} KB</span>
                      </span>
                      <span v-if="activeRun.result.message" class="summary-message">
                        {{ activeRun.result.message }}
                      </span>
                    </div>

                    <div
                      v-if="activeRun.errorMessage"
                      class="output-block output-block--error"
                      data-test="run-compile-error"
                    >
                      <h4>编译信息</h4>
                      <pre tabindex="0">{{ activeRun.errorMessage }}</pre>
                    </div>

                    <template v-if="runIsSample">
                      <div v-if="runCases.length" class="sample-results">
                        <article
                          v-for="item in runCases"
                          :key="item.index"
                          class="sample-result"
                          :data-test="`sample-result-${item.index}`"
                        >
                          <header class="sample-result__head">
                            <strong>样例 #{{ item.index }}</strong>
                            <AppStatusTag :status="item.status" :label="caseLabel(item.status)" />
                            <span class="num">{{ item.timeMs }} ms</span>
                            <span class="num">{{ item.memoryKb }} KB</span>
                            <span v-if="item.outputTruncated" class="truncated-chip">
                              输出已截断
                            </span>
                          </header>
                          <p v-if="item.message" class="sample-result__message">
                            {{ item.message }}
                          </p>
                          <div class="sample-result__grid">
                            <div class="output-block">
                              <h4>输入</h4>
                              <pre tabindex="0">{{ item.input || '（空）' }}</pre>
                            </div>
                            <div class="output-block">
                              <h4>期望输出</h4>
                              <pre tabindex="0">{{ item.expectedOutput || '（空）' }}</pre>
                            </div>
                            <div class="output-block">
                              <h4>实际输出</h4>
                              <pre tabindex="0">{{ item.output || '（空）' }}</pre>
                            </div>
                            <div v-if="item.stderr" class="output-block output-block--error">
                              <h4>标准错误</h4>
                              <pre tabindex="0">{{ item.stderr }}</pre>
                            </div>
                          </div>
                        </article>
                      </div>
                      <AppEmptyState
                        v-else-if="
                          activeRun.status !== 'compile_error' &&
                          activeRun.status !== 'system_error'
                        "
                        icon="pi pi-list"
                        title="暂无样例结果"
                      />
                    </template>

                    <template v-else>
                      <div
                        v-if="runExpectedOutput"
                        class="output-block"
                        data-test="run-expected-display"
                      >
                        <h4>期望输出</h4>
                        <pre tabindex="0">{{ runExpectedOutput }}</pre>
                      </div>
                      <div class="output-block" data-test="run-stdout">
                        <h4>
                          {{ runExpectedOutput ? '实际输出' : '标准输出' }}
                          <span v-if="activeRun.result.outputTruncated" class="truncated-chip">
                            输出已截断
                          </span>
                        </h4>
                        <pre tabindex="0">{{ runOutput || '（空）' }}</pre>
                      </div>
                      <div class="output-block output-block--error" data-test="run-stderr">
                        <h4>标准错误</h4>
                        <pre tabindex="0">{{ runStderr || '（空）' }}</pre>
                      </div>
                    </template>
                  </template>
                </div>
              </div>
            </div>
          </section>
        </div>
      </div>

      <Dialog
        v-model:visible="settingsOpen"
        header="编辑器设置"
        modal
        :draggable="false"
        :style="{ width: 'min(92vw, 420px)' }"
      >
        <div class="settings-form">
          <label class="settings-field">
            <span>字体大小</span>
            <Select
              v-model="editorSettings.fontSize"
              :options="fontOptions"
              option-label="label"
              option-value="value"
              data-test="editor-font-size"
            />
          </label>
          <label class="settings-field">
            <span>编辑器主题</span>
            <Select
              v-model="editorSettings.theme"
              :options="themeOptions"
              option-label="label"
              option-value="value"
              data-test="editor-theme"
            />
          </label>
          <div class="settings-switch">
            <div>
              <strong>自动保存</strong>
              <p>按用户、题目和语言隔离保存在本机浏览器。</p>
            </div>
            <ToggleSwitch v-model="editorSettings.autoSave" aria-label="自动保存" />
          </div>
        </div>
        <template #footer>
          <Button label="完成" icon="pi pi-check" @click="settingsOpen = false" />
        </template>
      </Dialog>

      <Dialog
        v-model:visible="runHistoryOpen"
        header="运行历史"
        modal
        :draggable="false"
        :style="{ width: 'min(92vw, 680px)' }"
      >
        <AppLoadingState v-if="historyLoading" label="正在加载运行历史" />
        <AppErrorState
          v-else-if="historyError"
          :description="historyError"
          @retry="loadRunHistory"
        />
        <AppEmptyState
          v-else-if="!historyItems.length"
          icon="pi pi-history"
          title="暂无运行历史"
          description="运行代码或公开样例后，记录会保存在这里。"
        />
        <ul v-else class="run-history-list">
          <li v-for="item in historyItems" :key="item.id">
            <button type="button" class="run-history-item" @click="openRunHistoryItem(item.id)">
              <span class="run-history-item__main">
                <strong>#{{ item.id }}</strong>
                <AppStatusTag :status="item.status" :label="historySummaryLabel(item)" />
                <span class="mode-chip">
                  {{ item.mode === 'sample' ? '公开样例' : '自定义输入' }}
                </span>
                <span class="lang-chip">{{ languageLabel(item.language) }}</span>
              </span>
              <span class="run-history-item__meta">
                <span class="num">{{ item.timeUsedMs }} ms</span>
                <span class="num">{{ item.memoryUsedKb }} KB</span>
                <span>{{ formatDateTime(item.createdAt) }}</span>
              </span>
            </button>
          </li>
        </ul>
        <template #footer>
          <Button label="关闭" severity="secondary" text @click="runHistoryOpen = false" />
        </template>
      </Dialog>

      <Dialog
        v-model:visible="formatDialogVisible"
        header="格式化预览"
        modal
        :draggable="false"
        :style="{ width: 'min(92vw, 720px)' }"
      >
        <pre class="ai-preview">{{ formatPreview }}</pre>
        <template #footer>
          <Button label="取消" severity="secondary" text @click="formatDialogVisible = false" />
          <Button label="应用格式化" icon="pi pi-check" @click="applyFormat" />
        </template>
      </Dialog>

      <Dialog
        v-model:visible="optimizeDialogVisible"
        header="优化建议"
        modal
        :draggable="false"
        :style="{ width: 'min(92vw, 720px)' }"
      >
        <MarkdownView
          v-if="optimizeDialogVisible"
          :source="optimizeSuggestions"
          :theme="isDark ? 'dark' : 'light'"
        />
        <pre class="ai-preview">{{ optimizePreview }}</pre>
        <template #footer>
          <Button label="取消" severity="secondary" text @click="optimizeDialogVisible = false" />
          <Button
            label="应用优化代码"
            icon="pi pi-check"
            :disabled="!optimizeCanApply"
            @click="applyOptimize"
          />
        </template>
      </Dialog>
    </div>
  </div>
</template>

<style scoped>
.submit-page {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-4);
  max-width: var(--kapoj-content-max);
}

.is-workspace-page {
  max-width: none;
}

.submit-content {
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

.contest-chip,
.slug-chip,
.type-chip {
  padding: 1px 8px;
  font-size: 11px;
  border-radius: var(--kapoj-radius-xs);
}

.contest-chip {
  color: var(--kapoj-success);
  border: 1px solid color-mix(in srgb, var(--kapoj-success) 32%, transparent);
}

.slug-chip {
  color: var(--kapoj-text-secondary);
  font-family: var(--kapoj-font-mono);
  border: 1px solid var(--kapoj-border);
}

.type-chip {
  color: var(--kapoj-info);
  border: 1px solid color-mix(in srgb, var(--kapoj-info) 32%, transparent);
}

.meta-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.meta-item i {
  color: var(--kapoj-text-muted);
  font-size: 12px;
}

.editor-card {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-3);
}

.answer-field {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.answer-input {
  width: 100%;
  font-family: var(--kapoj-font-mono);
  font-size: 14px;
  line-height: 1.6;
}

.answer-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: var(--kapoj-space-3);
}

.char-count {
  color: var(--kapoj-text-muted);
  font-family: var(--kapoj-font-mono);
  font-size: 11px;
}

/* ---- LeetCode-style single-component online workspace -------------------- */

.is-ide-content {
  gap: 0;
}

.coding-workspace {
  display: flex;
  flex-direction: column;
  height: calc(100vh - var(--kapoj-header-height) - 48px);
  min-height: 620px;
  overflow: hidden;
  background: var(--kapoj-bg-elevated);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-md);
  box-shadow: var(--kapoj-shadow-sm);
}

.coding-workspace.is-fullscreen {
  position: fixed;
  inset: 0;
  z-index: 200;
  height: 100vh;
  min-height: 0;
  border: 0;
  border-radius: 0;
  background: var(--kapoj-bg);
}

.ide-topbar {
  display: flex;
  flex: 0 0 auto;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: var(--kapoj-space-3);
  padding: 8px 12px;
  background: var(--kapoj-surface);
  border-bottom: 1px solid var(--kapoj-border);
}

.ide-topbar__left {
  display: flex;
  flex: 1 1 320px;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.topbar-back {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--kapoj-text-secondary);
  font-size: 12px;
  white-space: nowrap;
  text-decoration: none;
}

.topbar-back:hover {
  color: var(--kapoj-primary);
  text-decoration: none;
}

.topbar-back i {
  font-size: 11px;
}

.ide-title {
  min-width: 0;
}

.ide-title h1 {
  margin: 0;
  overflow: hidden;
  color: var(--kapoj-text);
  font-size: 15px;
  line-height: 1.35;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ide-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-top: 2px;
  color: var(--kapoj-text-secondary);
  font-size: 11px;
}

.ide-topbar__actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--kapoj-space-2);
}

.ide-topbar__actions .submit-button {
  min-width: 140px;
}

.mobile-tabs {
  display: grid;
  flex: 0 0 auto;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 6px;
  padding: 8px;
  background: var(--kapoj-surface);
  border-bottom: 1px solid var(--kapoj-border);
}

.mobile-tab {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 7px 10px;
  color: var(--kapoj-text-secondary);
  font: inherit;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  background: var(--kapoj-surface-raised);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-sm);
}

.mobile-tab.is-active {
  color: var(--kapoj-primary);
  background: var(--kapoj-primary-soft);
  border-color: color-mix(in srgb, var(--kapoj-primary) 35%, transparent);
}

.ide-layout {
  display: grid;
  flex: 1 1 auto;
  min-width: 0;
  min-height: 0;
  overflow: hidden;
}

.coding-workspace.is-fullscreen .ide-layout {
  grid-template-columns: minmax(0, 1fr);
}

.coding-workspace.is-fullscreen .statement-pane,
.coding-workspace.is-fullscreen .resize-handle--vertical {
  display: none !important;
}

.statement-pane {
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  overflow: hidden;
  background: var(--kapoj-surface);
}

.pane-tabbar {
  display: flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 2px;
  padding: 0 10px;
  overflow-x: auto;
  background: var(--kapoj-surface);
  border-bottom: 1px solid var(--kapoj-border);
}

.pane-tab {
  display: inline-flex;
  align-items: center;
  padding: 9px 10px;
  color: var(--kapoj-text-secondary);
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
  text-decoration: none;
  border-bottom: 2px solid transparent;
}

.pane-tab:hover {
  color: var(--kapoj-text);
  text-decoration: none;
}

.pane-tab.is-active {
  color: var(--kapoj-primary);
  border-bottom-color: var(--kapoj-primary);
}

.statement-scroll {
  display: flex;
  flex: 1 1 auto;
  flex-direction: column;
  gap: var(--kapoj-space-5);
  min-height: 0;
  padding: var(--kapoj-space-4);
  overflow: auto;
}

.statement-head {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-2);
  padding-bottom: var(--kapoj-space-4);
  border-bottom: 1px solid var(--kapoj-border);
}

.statement-eyebrow {
  margin: 0;
  color: var(--kapoj-primary);
  font-family: var(--kapoj-font-mono);
  font-size: 11px;
  letter-spacing: 0.12em;
}

.statement-title {
  margin: 0;
  color: var(--kapoj-text);
  font-size: 1.35rem;
  line-height: 1.3;
  overflow-wrap: anywhere;
}

.statement-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--kapoj-space-2);
}

.meta-chip,
.tag-chip {
  padding: 2px 8px;
  font-size: 11px;
  border-radius: var(--kapoj-radius-xs);
}

.meta-chip {
  color: var(--kapoj-info);
  border: 1px solid color-mix(in srgb, var(--kapoj-info) 32%, transparent);
}

.tag-chip {
  color: var(--kapoj-primary);
  background: var(--kapoj-primary-soft);
  border: 1px solid color-mix(in srgb, var(--kapoj-primary) 28%, transparent);
}

.section-title {
  margin: 0 0 var(--kapoj-space-3);
  color: var(--kapoj-text);
  font-size: 1rem;
  line-height: 1.3;
}

.limits-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(130px, 1fr));
  gap: var(--kapoj-space-2);
  margin: 0;
}

.limits-grid > div {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: var(--kapoj-space-2) var(--kapoj-space-3);
  background: var(--kapoj-surface-raised);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-sm);
}

.limits-grid dt {
  color: var(--kapoj-text-muted);
  font-size: 10px;
  text-transform: uppercase;
  letter-spacing: 0.06em;
}

.limits-grid dd {
  margin: 0;
  color: var(--kapoj-text);
  font-size: 13px;
}

.sample-pair {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: var(--kapoj-space-3);
}

.sample-pair + .sample-pair {
  margin-top: var(--kapoj-space-3);
}

.sample-panel {
  min-width: 0;
  overflow: hidden;
  background: var(--kapoj-bg-elevated);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-sm);
}

.sample-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--kapoj-space-2);
  padding: 2px var(--kapoj-space-2) 2px var(--kapoj-space-3);
  color: var(--kapoj-text-secondary);
  font-size: 11px;
  border-bottom: 1px solid var(--kapoj-border);
}

.sample-block {
  margin: 0;
  padding: var(--kapoj-space-3);
  overflow: auto;
  color: var(--kapoj-text);
  font-family: var(--kapoj-font-mono);
  font-size: 12px;
  line-height: 1.55;
  white-space: pre;
}

.empty-hint {
  margin: 0;
  color: var(--kapoj-text-muted);
  font-size: 13px;
}

.resize-handle {
  position: relative;
  flex: 0 0 auto;
  background: transparent;
  touch-action: none;
}

.resize-handle::after {
  position: absolute;
  background: var(--kapoj-border-strong);
  border-radius: 999px;
  content: '';
  transition: background-color var(--kapoj-transition);
}

.resize-handle:hover::after,
.resize-handle:focus-visible::after {
  background: var(--kapoj-primary);
}

.resize-handle--vertical {
  width: 6px;
  cursor: col-resize;
  background: var(--kapoj-bg-elevated);
  border-right: 1px solid var(--kapoj-border);
  border-left: 1px solid var(--kapoj-border);
}

.resize-handle--vertical::after {
  top: 50%;
  left: 2px;
  width: 2px;
  height: 36px;
  transform: translateY(-50%);
}

.resize-handle--horizontal {
  height: 6px;
  cursor: row-resize;
  background: var(--kapoj-surface);
  border-top: 1px solid var(--kapoj-border);
  border-bottom: 1px solid var(--kapoj-border);
}

.resize-handle--horizontal::after {
  top: 2px;
  left: 50%;
  width: 36px;
  height: 2px;
  transform: translateX(-50%);
}

.editor-pane {
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  overflow: hidden;
  background: var(--kapoj-surface);
}

.editor-pane__head {
  display: flex;
  flex: 0 0 auto;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 6px 10px;
  border-bottom: 1px solid var(--kapoj-border);
}

.editor-pane__title {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.code-label {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--kapoj-text);
  font-size: 13px;
  font-weight: 700;
  white-space: nowrap;
}

.code-label i {
  color: var(--kapoj-primary);
}

.language-field {
  display: flex;
  align-items: center;
  gap: 6px;
}

.field-label {
  color: var(--kapoj-text-secondary);
  font-size: 11px;
  font-weight: 600;
}

.language-select {
  width: 130px;
}

.editor-pane__tools {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.ai-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--kapoj-space-2);
}

.ai-toolbar__avatar {
  display: inline-flex;
  flex: 0 0 auto;
  width: 24px;
  height: 24px;
}

.editor-pane__body {
  display: flex;
  flex: 1 1 auto;
  flex-direction: column;
  gap: 6px;
  min-height: 0;
  padding: 8px 10px 6px;
  overflow: hidden;
}

.editor-wrap {
  flex: 1 1 auto;
  min-height: 0;
  overflow: hidden;
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-sm);
}

.editor-wrap :deep(.code-editor),
.editor-wrap :deep(.code-editor-skeleton) {
  height: 100% !important;
}

.workspace-note {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  gap: 5px;
  color: var(--kapoj-text-muted);
  font-size: 11px;
}

.ai-config-link {
  margin-left: var(--kapoj-space-2);
  color: var(--kapoj-info);
  font-weight: 600;
  text-decoration: none;
}

.ai-config-link:hover {
  text-decoration: underline;
}

.test-panel {
  display: flex;
  flex: 0 0 auto;
  flex-direction: column;
  min-height: 120px;
  overflow: hidden;
  background: var(--kapoj-surface);
}

.test-panel__head {
  display: flex;
  flex: 0 0 auto;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  padding: 2px 10px;
  border-bottom: 1px solid var(--kapoj-border);
}

.test-panel__actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.test-panel-toggle {
  font-weight: 600;
}

.test-panel.is-collapsed {
  min-height: 0;
}

.test-panel.is-collapsed .test-panel__body {
  display: none;
}

.test-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 2px;
}

.test-tab {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 6px 9px;
  color: var(--kapoj-text-secondary);
  font: inherit;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  background: transparent;
  border: 0;
  border-bottom: 2px solid transparent;
}

.test-tab:hover {
  color: var(--kapoj-text);
}

.test-tab.is-active {
  color: var(--kapoj-primary);
  border-bottom-color: var(--kapoj-primary);
}

.test-panel__body {
  flex: 1 1 auto;
  min-height: 0;
  padding: 8px 10px;
  overflow: auto;
}

.testcase-pane {
  display: flex;
  flex-direction: column;
  gap: 6px;
  height: 100%;
}

.sample-fill-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
  color: var(--kapoj-text-muted);
  font-size: 11px;
}

.stdin-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: var(--kapoj-space-2);
  color: var(--kapoj-text-secondary);
  font-size: 12px;
}

.stdin-head .is-over {
  color: var(--kapoj-danger);
}

.stdin-input {
  flex: 1 1 auto;
  min-height: 76px;
  font-family: var(--kapoj-font-mono);
  font-size: 13px;
  line-height: 1.5;
}

.result-pane-body {
  display: flex;
  flex-direction: column;
}

.result-error {
  display: flex;
  align-items: center;
  gap: var(--kapoj-space-2);
  padding: var(--kapoj-space-3);
  color: var(--kapoj-danger);
  font-size: 13px;
  background: color-mix(in srgb, var(--kapoj-danger) 8%, transparent);
  border: 1px solid color-mix(in srgb, var(--kapoj-danger) 28%, transparent);
  border-radius: var(--kapoj-radius-sm);
}

.result-summary {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--kapoj-space-2);
  color: var(--kapoj-text-secondary);
  font-size: 12px;
}

.summary-chip,
.truncated-chip {
  padding: 1px 7px;
  font-size: 10px;
  border-radius: var(--kapoj-radius-xs);
}

.summary-chip {
  color: var(--kapoj-info);
  border: 1px solid color-mix(in srgb, var(--kapoj-info) 32%, transparent);
}

.truncated-chip {
  margin-left: var(--kapoj-space-2);
  color: var(--kapoj-warning);
  border: 1px solid color-mix(in srgb, var(--kapoj-warning) 32%, transparent);
}

.summary-metric {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-family: var(--kapoj-font-mono);
}

.summary-message {
  color: var(--kapoj-text);
}

.output-block {
  min-width: 0;
  margin-top: var(--kapoj-space-2);
  overflow: hidden;
  background: var(--kapoj-bg-elevated);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-sm);
}

.output-block h4 {
  display: flex;
  align-items: center;
  margin: 0;
  padding: 4px var(--kapoj-space-3);
  color: var(--kapoj-text-secondary);
  font-size: 11px;
  font-weight: 600;
  border-bottom: 1px solid var(--kapoj-border);
}

.output-block pre {
  max-height: 220px;
  margin: 0;
  padding: var(--kapoj-space-2) var(--kapoj-space-3);
  overflow: auto;
  color: var(--kapoj-text);
  font-family: var(--kapoj-font-mono);
  font-size: 12px;
  line-height: 1.5;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.output-block--error {
  border-color: color-mix(in srgb, var(--kapoj-danger) 28%, var(--kapoj-border));
}

.output-block--error pre {
  color: var(--kapoj-re);
}

.sample-results {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-2);
}

.sample-result {
  padding: var(--kapoj-space-3);
  background: var(--kapoj-bg-elevated);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-sm);
}

.sample-result__head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--kapoj-space-2);
  margin-bottom: var(--kapoj-space-2);
  color: var(--kapoj-text-secondary);
  font-size: 12px;
}

.sample-result__head strong {
  color: var(--kapoj-text);
}

.sample-result__message {
  margin: 0 0 var(--kapoj-space-2);
  color: var(--kapoj-text-secondary);
  font-size: 12px;
}

.sample-result__grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: var(--kapoj-space-2);
}

.sample-result__grid .output-block {
  margin-top: 0;
}

.ai-preview {
  margin: 0;
  padding: var(--kapoj-space-3);
  overflow: auto;
  font-family: var(--kapoj-font-mono);
  font-size: 13px;
  line-height: 1.5;
  white-space: pre;
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-sm);
}

.hint {
  margin: 0;
  color: var(--kapoj-text-muted);
  font-size: 12px;
}

/* ---- Dialogs ------------------------------------------------------------ */

.settings-form {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-4);
}

.settings-field {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--kapoj-space-3);
  color: var(--kapoj-text);
  font-size: 13px;
}

.settings-field :deep(.p-select) {
  width: 140px;
}

.settings-switch {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--kapoj-space-3);
  padding-top: var(--kapoj-space-3);
  border-top: 1px solid var(--kapoj-border);
}

.settings-switch strong {
  font-size: 13px;
}

.settings-switch p {
  margin: 2px 0 0;
  color: var(--kapoj-text-muted);
  font-size: 11px;
}

.run-history-list {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-2);
  padding: 0;
  margin: 0;
  list-style: none;
}

.run-history-item {
  display: flex;
  flex-direction: column;
  gap: 6px;
  width: 100%;
  padding: var(--kapoj-space-3);
  color: var(--kapoj-text);
  font: inherit;
  text-align: left;
  cursor: pointer;
  background: var(--kapoj-surface-raised);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-sm);
  transition:
    border-color var(--kapoj-transition),
    background-color var(--kapoj-transition);
}

.run-history-item:hover {
  background: var(--kapoj-surface-hover);
  border-color: var(--kapoj-border-strong);
}

.run-history-item__main,
.run-history-item__meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--kapoj-space-2);
}

.run-history-item__meta {
  color: var(--kapoj-text-secondary);
  font-size: 11px;
}

.mode-chip,
.lang-chip {
  padding: 1px 7px;
  font-size: 10px;
  border-radius: var(--kapoj-radius-xs);
}

.mode-chip {
  color: var(--kapoj-info);
  border: 1px solid color-mix(in srgb, var(--kapoj-info) 32%, transparent);
}

.lang-chip {
  color: var(--kapoj-text-secondary);
  border: 1px solid var(--kapoj-border);
}

@media (max-width: 900px) {
  .coding-workspace {
    height: calc(100vh - var(--kapoj-header-height) - 24px);
    min-height: 560px;
  }

  .ide-layout {
    display: block;
  }

  .statement-pane,
  .editor-pane {
    height: 100%;
    overflow: hidden;
  }

  .statement-scroll {
    height: 100%;
  }

  .test-panel {
    height: 300px !important;
  }

  .test-panel__body {
    overflow: auto;
  }
}

@media (max-width: 600px) {
  .ide-topbar {
    padding: 6px 8px;
  }

  .ide-topbar__actions {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    width: 100%;
  }

  .ide-topbar__actions :deep(.p-button),
  .submit-button {
    width: 100%;
    min-width: 0;
  }

  .editor-pane__head {
    align-items: flex-start;
  }

  .editor-pane__tools {
    width: 100%;
  }

  .language-select {
    width: 120px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .resize-handle::after,
  .run-history-item {
    transition: none;
  }
}
</style>
