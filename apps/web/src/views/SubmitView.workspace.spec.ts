import { flushPromises, mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import { createPinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { getAIConfig } from '@/api/ai'
import { createCodeRun, getCodeRun, listCodeRuns } from '@/api/codeRuns'
import { getContest } from '@/api/contests'
import { getProblem } from '@/api/problems'
import { createSubmission } from '@/api/submissions'
import type { CodeRunDetail, ProblemDetail } from '@/api/types'
import { useCompanionStore } from '@/stores/companion'
import { usePreferencesStore } from '@/stores/preferences'
import { DEFAULT_CODE_TEMPLATES } from '@/utils/codeTemplates'
import WorkspaceView from './WorkspaceView.vue'

const toast = vi.hoisted(() => ({ add: vi.fn() }))
const auth = vi.hoisted(() => ({
  can: vi.fn<(code: string) => boolean>(() => false),
  user: { id: 7 } as { id: number } | null,
}))

vi.mock('primevue/usetoast', () => ({ useToast: () => toast }))
vi.mock('@/api/problems', () => ({ getProblem: vi.fn() }))
vi.mock('@/api/contests', () => ({ getContest: vi.fn() }))
vi.mock('@/api/submissions', () => ({ createSubmission: vi.fn() }))
vi.mock('@/api/codeRuns', () => ({
  createCodeRun: vi.fn(),
  getCodeRun: vi.fn(),
  listCodeRuns: vi.fn(),
}))
vi.mock('@/api/ai', () => ({
  getAIConfig: vi.fn(),
  completeCode: vi.fn(),
  formatCode: vi.fn(),
  optimizeCode: vi.fn(),
}))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => auth }))
vi.mock('@/components/MarkdownView.vue', () => ({
  default: {
    name: 'MarkdownView',
    props: ['source', 'theme'],
    template: '<div class="md-stub">{{ source }}</div>',
  },
}))
vi.mock('@/components/CodeEditor.vue', () => ({
  __esModule: true,
  default: {
    name: 'CodeEditor',
    props: {
      modelValue: { type: String, default: '' },
      language: { type: String },
      height: { type: String },
      fontSize: { type: Number },
      theme: { type: String },
    },
    emits: ['update:modelValue'],
    template: '<div class="code-editor-stub" :data-theme="theme">{{ modelValue }}</div>',
  },
}))

function problem(overrides: Partial<ProblemDetail> = {}): ProblemDetail {
  return {
    id: 1,
    title: 'Problem 1',
    slug: 'problem-1',
    statementMd: 'statement',
    inputFormatMd: '',
    outputFormatMd: '',
    samples: [{ input: '1 2\n', output: '3\n' }],
    hintMd: '',
    type: 'traditional',
    tags: [],
    difficulty: 1,
    timeLimitMs: 1000,
    memoryLimitMb: 256,
    isPublic: true,
    source: '',
    submitCount: 0,
    acceptCount: 0,
    createdAt: '',
    solutionPriceCoins: 0,
    canEdit: false,
    ...overrides,
  } as ProblemDetail
}

function runDetail(overrides: Partial<CodeRunDetail> = {}): CodeRunDetail {
  return {
    id: 77,
    userId: 7,
    problemId: 1,
    contestId: null,
    language: 'cpp',
    mode: 'custom',
    status: 'accepted',
    timeUsedMs: 12,
    cpuUsedMs: 8,
    memoryUsedKb: 256,
    createdAt: '2026-01-01T00:00:00Z',
    completedAt: '2026-01-01T00:00:01Z',
    sourceCode: 'int main() { return 0; }',
    stdin: '1 2\n',
    expectedOutput: '',
    errorMessage: '',
    result: { output: '3\n', stderr: '', cases: [] },
    ...overrides,
  }
}

const routes = [
  { path: '/problems/:id/submit', name: 'problem-submit', component: { template: '<div />' } },
  { path: '/submissions', name: 'submissions', component: { template: '<div />' } },
  { path: '/problems', name: 'problems', component: { template: '<div />' } },
  { path: '/problems/:id', name: 'problem-detail', component: { template: '<div />' } },
  {
    path: '/problems/:id/official-solution',
    name: 'problem-official-solution',
    component: { template: '<div />' },
  },
  {
    path: '/problems/:id/solutions',
    name: 'problem-solutions',
    component: { template: '<div />' },
  },
  { path: '/contests/:id', name: 'contest-detail', component: { template: '<div />' } },
  { path: '/settings/ai', name: 'ai-settings', component: { template: '<div />' } },
]

async function mountPage(path = '/problems/1/submit') {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path)
  await router.isReady()
  const pinia = createPinia()
  const companion = useCompanionStore(pinia)
  companion.load()
  const wrapper = mount(WorkspaceView, { global: { plugins: [router, PrimeVue, pinia] } })
  await flushPromises()
  return { wrapper, router }
}

function button(wrapper: Awaited<ReturnType<typeof mountPage>>['wrapper'], label: string) {
  return wrapper.findAll('button').find((item) => item.text().includes(label))
}

beforeEach(() => {
  localStorage.clear()
  toast.add.mockReset()
  auth.can.mockReset()
  auth.can.mockReturnValue(false)
  auth.user = { id: 7 }
  vi.mocked(getProblem).mockReset()
  vi.mocked(getContest).mockReset()
  vi.mocked(createSubmission).mockReset()
  vi.mocked(createCodeRun).mockReset()
  vi.mocked(getCodeRun).mockReset()
  vi.mocked(listCodeRuns).mockReset()
  vi.mocked(getAIConfig).mockReset()
  vi.mocked(getProblem).mockResolvedValue(problem())
  vi.mocked(getAIConfig).mockResolvedValue({
    configured: false,
    keyConfigured: false,
    provider: '',
    modelName: '',
    apiKeyMasked: '',
    providers: [],
  } as never)
  vi.mocked(createSubmission).mockResolvedValue({ id: 42, status: 'pending' })
  vi.mocked(createCodeRun).mockResolvedValue({ id: 77, status: 'pending' })
  vi.mocked(getCodeRun).mockResolvedValue(runDetail())
  vi.mocked(listCodeRuns).mockResolvedValue({ total: 0, items: [] })
})

describe('WorkspaceView coding workspace', () => {
  it('runs code with custom stdin and shows the result without creating a submission', async () => {
    localStorage.setItem('kapoj:code:u:7:practice:1:cpp', 'int main() { return 0; }')
    vi.mocked(getCodeRun).mockResolvedValue(runDetail({ expectedOutput: '3\n' }))
    const { wrapper } = await mountPage()
    expect(wrapper.find('.test-panel').classes()).toContain('is-collapsed')

    await wrapper.find('[data-test="test-panel-toggle"]').trigger('click')
    await wrapper.find('[data-test="run-stdin"]').setValue('1 2\n')
    await wrapper.find('[data-test="run-expected-output"]').setValue('3\n')
    await wrapper.find('[data-test="run-custom-button"]').trigger('click')
    await flushPromises()

    expect(createCodeRun).toHaveBeenCalledWith(1, {
      language: 'cpp',
      code: 'int main() { return 0; }',
      mode: 'custom',
      stdin: '1 2\n',
      expectedOutput: '3\n',
    })
    expect(createSubmission).not.toHaveBeenCalled()
    expect(getCodeRun).toHaveBeenCalledWith(77)
    expect(wrapper.find('[data-test="run-stdout"]').text()).toContain('3')
    expect(wrapper.find('[data-test="run-expected-display"]').text()).toContain('3')
    expect(wrapper.find('[data-test="test-result-tab"]').classes()).toContain('is-active')
    expect(wrapper.text()).toContain('运行成功')
    wrapper.unmount()
  })

  it('runs all public samples in sample mode and keeps contestId', async () => {
    vi.mocked(getContest).mockResolvedValue({
      id: 5,
      title: 'Weekly',
      descriptionMd: '',
      startTime: '2026-01-01T00:00:00Z',
      endTime: '2026-01-01T02:00:00Z',
      mode: 'icpc',
      isRated: false,
      isPublic: true,
      disableAi: false,
      registerType: 'open',
      status: 'running',
      problemCount: 1,
      participantCount: 1,
      registered: true,
      canManage: false,
      serverTime: '2026-01-01T01:00:00Z',
      createdAt: '2025-12-01T00:00:00Z',
      problems: [],
    })
    vi.mocked(getCodeRun).mockResolvedValue(
      runDetail({
        mode: 'sample',
        contestId: 5,
        result: {
          cases: [
            {
              index: 1,
              status: 'accepted',
              timeMs: 4,
              cpuMs: 3,
              memoryKb: 100,
              input: '1 2\n',
              expectedOutput: '3\n',
              output: '3\n',
            },
          ],
        },
      }),
    )
    const { wrapper } = await mountPage('/problems/1/submit?contestId=5')

    await wrapper.find('[data-test="run-sample-button"]').trigger('click')
    await flushPromises()

    expect(createCodeRun).toHaveBeenCalledWith(1, {
      language: 'cpp',
      code: expect.any(String),
      mode: 'sample',
      contestId: 5,
    })
    expect(wrapper.find('[data-test="sample-result-1"]').text()).toContain('样例通过')
    wrapper.unmount()
  })

  it('uses the account default language and custom template for a new draft', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes })
    await router.push('/problems/1/workspace')
    await router.isReady()
    const pinia = createPinia()
    const companion = useCompanionStore(pinia)
    companion.load()
    const preferences = usePreferencesStore(pinia)
    preferences.defaultLanguage = 'go'
    preferences.templates = { ...DEFAULT_CODE_TEMPLATES, go: 'package main\n// pref\n' }
    preferences.loaded = true
    const wrapper = mount(WorkspaceView, { global: { plugins: [router, PrimeVue, pinia] } })
    await flushPromises()

    const editor = wrapper.findComponent({ name: 'CodeEditor' })
    expect(editor.props('language')).toBe('go')
    expect(editor.props('modelValue')).toBe('package main\n// pref\n')
  })

  it('loads user-scoped drafts and editor settings', async () => {
    localStorage.setItem('kapoj:code:practice:1:cpp', 'legacy draft')
    localStorage.setItem('kapoj:code:u:7:practice:1:cpp', 'user 7 draft')
    localStorage.setItem(
      'kapoj:editor:settings:u:7',
      JSON.stringify({ fontSize: 18, theme: 'light', autoSave: true }),
    )
    const { wrapper } = await mountPage()

    const editor = wrapper.findComponent({ name: 'CodeEditor' })
    expect(editor.props('modelValue')).toBe('user 7 draft')
    expect(editor.props('fontSize')).toBe(18)
    expect(editor.props('theme')).toBe('light')
    wrapper.unmount()
  })

  it('renders LeetCode-style left statement and right editor with test panel', async () => {
    const { wrapper } = await mountPage()
    expect(wrapper.find('[data-test="coding-workspace"]').exists()).toBe(true)
    expect(wrapper.find('.ide-topbar').exists()).toBe(true)
    expect(wrapper.find('.statement-pane').isVisible()).toBe(true)
    expect(wrapper.find('.editor-pane').isVisible()).toBe(true)
    expect(wrapper.find('[data-test="workspace-splitter"]').exists()).toBe(true)
    expect(wrapper.find('.test-panel').classes()).toContain('is-collapsed')
    expect(wrapper.find('.test-panel__body').isVisible()).toBe(false)
    expect(wrapper.find('[data-test="result-splitter"]').exists()).toBe(false)
    expect(wrapper.find('[data-test="testcase-tab"]').classes()).toContain('is-active')
    expect(wrapper.find('[data-test="run-stdin"]').exists()).toBe(true)

    await wrapper.find('[data-test="test-panel-toggle"]').trigger('click')
    expect(wrapper.find('[data-test="result-splitter"]').exists()).toBe(true)
    await wrapper.find('[data-test="sample-fill-0"]').trigger('click')
    expect((wrapper.find('[data-test="run-stdin"]').element as HTMLTextAreaElement).value).toBe(
      '1 2\n',
    )
    expect(
      (wrapper.find('[data-test="run-expected-output"]').element as HTMLTextAreaElement).value,
    ).toBe('3\n')

    await wrapper.find('[data-test="test-result-tab"]').trigger('click')
    expect(wrapper.find('[data-test="test-result-tab"]').classes()).toContain('is-active')
    expect(wrapper.find('[data-test="run-stdin"]').isVisible()).toBe(false)
    wrapper.unmount()
  })

  it('collapses the testcase panel by default and expands with the toggle button', async () => {
    const { wrapper } = await mountPage()
    const toggle = wrapper.find('[data-test="test-panel-toggle"]')
    expect(toggle.classes()).toContain('p-button')
    expect(toggle.classes()).not.toContain('p-button-text')
    expect(wrapper.find('.test-panel').classes()).toContain('is-collapsed')
    expect(wrapper.find('.test-panel__body').isVisible()).toBe(false)
    expect(wrapper.find('[data-test="result-splitter"]').exists()).toBe(false)

    await toggle.trigger('click')
    expect(wrapper.find('.test-panel').classes()).not.toContain('is-collapsed')
    expect(wrapper.find('.test-panel__body').isVisible()).toBe(true)
    expect(wrapper.find('[data-test="result-splitter"]').exists()).toBe(true)

    await wrapper.find('[data-test="test-panel-toggle"]').trigger('click')
    expect(wrapper.find('.test-panel').classes()).toContain('is-collapsed')
    expect(wrapper.find('.test-panel__body').isVisible()).toBe(false)
    expect(wrapper.find('[data-test="result-splitter"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('supports fullscreen editor and mobile problem/code tabs', async () => {
    const { wrapper } = await mountPage()
    await wrapper.find('[data-test="editor-fullscreen-button"]').trigger('click')
    expect(wrapper.find('[data-test="coding-workspace"]').classes()).toContain('is-fullscreen')
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await wrapper.vm.$nextTick()
    expect(wrapper.find('[data-test="coding-workspace"]').classes()).not.toContain('is-fullscreen')
    wrapper.unmount()

    window.matchMedia = vi.fn().mockImplementation((query: string) => ({
      matches: query === '(max-width: 900px)',
      media: query,
      onchange: null,
      addListener: () => undefined,
      removeListener: () => undefined,
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
      dispatchEvent: () => false,
    }))
    const mobile = await mountPage()
    expect(mobile.wrapper.find('[data-test="mobile-code-tab"]').exists()).toBe(true)
    await mobile.wrapper.find('[data-test="mobile-problem-tab"]').trigger('click')
    expect(mobile.wrapper.find('.statement-pane').isVisible()).toBe(true)
    expect(mobile.wrapper.find('.editor-pane').isVisible()).toBe(false)
    mobile.wrapper.unmount()
  })

  it('rejects sample runs when the problem has no public samples', async () => {
    vi.mocked(getProblem).mockResolvedValue(problem({ samples: [] }))
    const { wrapper } = await mountPage()
    const runSamples = wrapper.find('[data-test="run-sample-button"]')
    expect((runSamples.element as HTMLButtonElement).disabled).toBe(true)
    wrapper.unmount()
  })

  it('opens the run history dialog and loads history on demand', async () => {
    const { wrapper } = await mountPage()
    expect(listCodeRuns).not.toHaveBeenCalled()
    await button(wrapper, '运行历史')!.trigger('click')
    await flushPromises()
    expect(listCodeRuns).toHaveBeenCalledWith({ problemId: 1, pageSize: 20 })
    wrapper.unmount()
  })
})
