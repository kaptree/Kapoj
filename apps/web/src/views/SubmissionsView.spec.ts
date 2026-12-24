import { flushPromises, mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import DataTable from 'primevue/datatable'
import Paginator from 'primevue/paginator'
import Select from 'primevue/select'
import { createMemoryHistory, createRouter } from 'vue-router'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'

import { ApiError } from '@/api/http'
import { listProblems } from '@/api/problems'
import { getSubmission, listSubmissions, rejudgeSubmission } from '@/api/submissions'
import type { SubmissionDetail, SubmissionListItem } from '@/api/types'
import ProblemSearchInput from '@/components/ProblemSearchInput.vue'
import RatingLevelName from '@/components/RatingLevelName.vue'
import SubmissionsView from './SubmissionsView.vue'

const toast = vi.hoisted(() => ({ add: vi.fn() }))
const auth = vi.hoisted(() => ({ can: vi.fn<(code: string) => boolean>(() => false) }))

vi.mock('primevue/usetoast', () => ({
  useToast: () => toast,
}))
vi.mock('@/api/submissions', () => ({
  listSubmissions: vi.fn(),
  getSubmission: vi.fn(),
  rejudgeSubmission: vi.fn(),
}))
vi.mock('@/api/problems', () => ({
  listProblems: vi.fn(),
}))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => auth }))

class FakeEventSource {
  static instances: FakeEventSource[] = []

  onopen: (() => void) | null = null
  onerror: (() => void) | null = null
  onmessage: (() => void) | null = null
  close = vi.fn()

  constructor(readonly url: string) {
    FakeEventSource.instances.push(this)
  }
}

function item(overrides: Partial<SubmissionListItem> = {}): SubmissionListItem {
  return {
    id: 1,
    userId: 7,
    username: 'alice',
    nickname: 'Alice',
    agentId: null,
    agentName: '',
    agentLevel: { key: 'gray', name: '灰名', color: '#808080', accentColor: '' },
    level: { key: 'cyan', name: '青名', color: '#03A89E', accentColor: '' },
    equippedBadges: [],
    equippedTitle: null,
    problemId: 3,
    problemTitle: 'Two Sum',
    problemSlug: 'two-sum',
    language: 'cpp',
    status: 'accepted',
    timeUsedMs: 100,
    cpuUsedMs: 80,
    memoryUsedKb: 1024,
    score: 100,
    codeLength: 13,
    createdAt: '2026-01-01T00:00:00Z',
    ...overrides,
  }
}

function detail(overrides: Partial<SubmissionDetail> = {}): SubmissionDetail {
  return {
    ...item(),
    code: 'int main() {}',
    codeHidden: false,
    answerHidden: false,
    judgeResult: [
      {
        testcaseId: 1,
        status: 'accepted',
        timeMs: 10,
        cpuMs: 8,
        memoryKb: 512,
        message: 'ok',
        score: 100,
      },
    ],
    ...overrides,
  }
}

const routes = [
  { path: '/submissions', name: 'submissions', component: { template: '<div />' } },
  { path: '/users/:id', name: 'user-profile', component: { template: '<div />' } },
  { path: '/problems/:id', name: 'problem-detail', component: { template: '<div />' } },
]

async function mountPage(path = '/submissions') {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path)
  await router.isReady()
  const wrapper = mount(SubmissionsView, { global: { plugins: [router, PrimeVue] } })
  await flushPromises()
  return { wrapper, router }
}

function buttons(wrapper: Awaited<ReturnType<typeof mountPage>>['wrapper']) {
  return wrapper.findAll('button')
}

function findButton(wrapper: Awaited<ReturnType<typeof mountPage>>['wrapper'], label: string) {
  return buttons(wrapper).find((button) => button.text().trim() === label)
}

beforeEach(() => {
  FakeEventSource.instances = []
  vi.stubGlobal('EventSource', FakeEventSource)
  toast.add.mockReset()
  auth.can.mockReset()
  auth.can.mockReturnValue(false)
  vi.mocked(listSubmissions).mockReset()
  vi.mocked(getSubmission).mockReset()
  vi.mocked(rejudgeSubmission).mockReset()
  vi.mocked(listProblems).mockReset()
  vi.mocked(listProblems).mockResolvedValue({ total: 0, items: [] })
  vi.mocked(listSubmissions).mockResolvedValue({ total: 45, items: [item()] })
  vi.mocked(getSubmission).mockResolvedValue(detail())
})

afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
  document.body.innerHTML = ''
})

describe('SubmissionsView', () => {
  it('loads from the route query and renders a submission row', async () => {
    const { wrapper } = await mountPage(
      '/submissions?problemId=1&language=cpp&status=accepted&page=2',
    )

    expect(listSubmissions).toHaveBeenCalledWith({
      problemId: 1,
      contestId: undefined,
      userId: undefined,
      language: 'cpp',
      status: 'accepted',
      nickname: '',
      page: 2,
      pageSize: 20,
    })
    expect(wrapper.text()).toContain('Alice')
    expect(wrapper.text()).toContain('Two Sum')
    expect(wrapper.text()).toContain('通过')
    expect(wrapper.text()).toContain('C++')
    expect(wrapper.text()).toContain('100 ms')
    expect(wrapper.text()).toContain('1024 KB')
    expect(wrapper.find('a[href="/users/7"]').exists()).toBe(true)
    expect(wrapper.find('a[href="/problems/3"]').exists()).toBe(true)
    expect(wrapper.findComponent(RatingLevelName).props('level')!.key).toBe('cyan')
    wrapper.unmount()
  })

  it('filters by a selected problem title', async () => {
    const { wrapper, router } = await mountPage()

    wrapper.findComponent(ProblemSearchInput).vm.$emit('update:modelValue', 3)
    await flushPromises()
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(router.currentRoute.value.query).toEqual({ problemId: '3' })
    expect(listSubmissions).toHaveBeenLastCalledWith(
      expect.objectContaining({ problemId: 3, page: 1 }),
    )
    wrapper.unmount()
  })

  it('shows #id for a problem id from the route', async () => {
    const { wrapper } = await mountPage('/submissions?problemId=1')

    expect((wrapper.find('#filter-problem').element as HTMLInputElement).value).toBe('#1')
    wrapper.unmount()
  })

  it('filters by a numeric problem id', async () => {
    const { wrapper, router } = await mountPage()

    wrapper.findComponent(ProblemSearchInput).vm.$emit('update:modelValue', 42)
    await flushPromises()
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(router.currentRoute.value.query).toEqual({ problemId: '42' })
    expect(listSubmissions).toHaveBeenLastCalledWith(expect.objectContaining({ problemId: 42 }))
    wrapper.unmount()
  })

  it('clears the problem draft when reset is clicked on a clean URL', async () => {
    const { wrapper, router } = await mountPage()

    wrapper.findComponent(ProblemSearchInput).vm.$emit('update:modelValue', 3)
    await flushPromises()
    expect(wrapper.findComponent(ProblemSearchInput).props('modelValue')).toBe(3)

    await findButton(wrapper, '重置')!.trigger('click')
    await flushPromises()

    expect(router.currentRoute.value.query).toEqual({})
    expect(wrapper.findComponent(ProblemSearchInput).props('modelValue')).toBeNull()
    expect((wrapper.find('#filter-problem').element as HTMLInputElement).value).toBe('')
    wrapper.unmount()
  })

  it('tags Agent submissions and shows the agent name', async () => {
    vi.mocked(listSubmissions).mockResolvedValue({
      total: 1,
      items: [
        item({
          agentId: 11,
          agentName: 'Arena Agent',
          agentLevel: { key: 'purple', name: '紫名', color: '#AA00AA', accentColor: '' },
        }),
      ],
    })
    const { wrapper } = await mountPage()

    expect(wrapper.text()).toContain('Agent')
    expect(wrapper.text()).toContain('Arena Agent')
    const agentName = wrapper
      .findAllComponents(RatingLevelName)
      .find((node) => node.props('name') === 'Arena Agent')
    expect(agentName?.props('level')!.key).toBe('purple')
    wrapper.unmount()
  })

  it('applies nickname filters and page changes through the URL', async () => {
    const { wrapper, router } = await mountPage()

    await wrapper.find('#filter-nickname').setValue(' alice ')
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(router.currentRoute.value.query).toEqual({ nickname: 'alice' })
    expect(listSubmissions).toHaveBeenLastCalledWith(
      expect.objectContaining({ nickname: 'alice', page: 1 }),
    )

    wrapper.findComponent(Paginator).vm.$emit('page', { page: 1 })
    await flushPromises()
    expect(router.currentRoute.value.query).toEqual({ nickname: 'alice', page: '2' })
    expect(listSubmissions).toHaveBeenLastCalledWith(
      expect.objectContaining({ nickname: 'alice', page: 2 }),
    )

    await findButton(wrapper, '重置')!.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query).toEqual({})
    wrapper.unmount()
  })

  it('shows live state and reloads on SSE events', async () => {
    vi.useFakeTimers()
    const { wrapper } = await mountPage()
    const source = FakeEventSource.instances[0]!

    expect(source.url).toBe('/api/submissions/stream')
    expect(listSubmissions).toHaveBeenCalledTimes(1)

    source.onopen?.()
    await nextTick()
    expect(wrapper.text()).toContain('实时刷新')

    vi.advanceTimersByTime(300)
    await flushPromises()
    expect(listSubmissions).toHaveBeenCalledTimes(2)

    source.onmessage?.()
    vi.advanceTimersByTime(300)
    await flushPromises()
    expect(listSubmissions).toHaveBeenCalledTimes(3)

    source.onerror?.()
    await nextTick()
    expect(wrapper.text()).toContain('连接中断，正在重连')

    wrapper.unmount()
    expect(source.close).toHaveBeenCalled()
  })

  it('shows objective submissions with dashes instead of time and memory', async () => {
    vi.mocked(listSubmissions).mockResolvedValue({
      total: 1,
      items: [item({ language: 'answer', timeUsedMs: 0, memoryUsedKb: 0 })],
    })
    const { wrapper } = await mountPage()

    expect(wrapper.text()).toContain('客观题')
    expect(wrapper.text()).toContain('—')
    expect(wrapper.text()).not.toContain('0 ms')
    expect(wrapper.text()).not.toContain('0 KB')
    wrapper.unmount()
  })

  it('shows dashes for system errors instead of zero time and memory', async () => {
    vi.mocked(listSubmissions).mockResolvedValue({
      total: 1,
      items: [
        item({
          status: 'system_error',
          timeUsedMs: 0,
          memoryUsedKb: 0,
          score: 0,
        }),
      ],
    })
    const { wrapper } = await mountPage()

    expect(wrapper.text()).toContain('系统错误')
    expect(wrapper.text()).not.toContain('0 ms')
    expect(wrapper.text()).not.toContain('0 KB')
    wrapper.unmount()
  })

  it('shows an all placeholder on the language and status filters', async () => {
    const { wrapper } = await mountPage()

    const selects = wrapper.findAllComponents(Select)
    const languageSelect = selects.find((select) => select.props('inputId') === 'filter-language')
    const statusSelect = selects.find((select) => select.props('inputId') === 'filter-status')

    expect(languageSelect!.props('placeholder')).toBe('全部')
    expect(statusSelect!.props('placeholder')).toBe('全部')
    wrapper.unmount()
  })

  it('offers objective answers in the language filter', async () => {
    const { wrapper } = await mountPage()

    const languageSelect = wrapper
      .findAllComponents(Select)
      .find((select) => select.props('inputId') === 'filter-language')
    const values = (languageSelect!.props('options') as { value: string }[]).map(
      (option) => option.value,
    )

    expect(values).toContain('answer')
    expect(values).toContain('cpp')
    wrapper.unmount()
  })

  it('renders an objective answer instead of a code block', async () => {
    vi.mocked(getSubmission).mockResolvedValue(
      detail({
        language: 'answer',
        answer: 'A',
        answerHidden: false,
        code: undefined,
        judgeResult: [],
        timeUsedMs: 0,
        memoryUsedKb: 0,
      }),
    )
    const { wrapper } = await mountPage()

    wrapper.findComponent(DataTable).vm.$emit('row-click', { data: item({ language: 'answer' }) })
    await flushPromises()
    await nextTick()

    const body = document.body.textContent ?? ''
    expect(body).toContain('客观题')
    expect(document.querySelector('[data-test="submission-answer"]')?.textContent).toBe('A')
    expect(body).not.toContain('代码')
    expect(body).toContain('—')
    expect(body).not.toContain('0 ms')
    expect(body).not.toContain('0 KB')
    wrapper.unmount()
  })

  it('hides other users objective answers', async () => {
    vi.mocked(getSubmission).mockResolvedValue(
      detail({
        language: 'answer',
        answer: undefined,
        answerHidden: true,
        code: undefined,
        judgeResult: [],
      }),
    )
    const { wrapper } = await mountPage()

    wrapper.findComponent(DataTable).vm.$emit('row-click', { data: item({ language: 'answer' }) })
    await flushPromises()
    await nextTick()

    const body = document.body.textContent ?? ''
    expect(body).toContain('该提交的答案暂不可见。')
    expect(document.querySelector('[data-test="submission-answer"]')).toBeNull()
    wrapper.unmount()
  })

  it('opens the detail drawer with code and judge results', async () => {
    const { wrapper } = await mountPage()

    wrapper.findComponent(DataTable).vm.$emit('row-click', { data: item() })
    await flushPromises()
    await nextTick()

    expect(getSubmission).toHaveBeenCalledWith(1)
    const body = document.body.textContent ?? ''
    expect(body).toContain('测评详情')
    expect(body).toContain('int main() {}')
    expect(body).toContain('测试点')
    expect(body).toContain('通过')
    expect(body).toContain('CPU 时间')
    expect(body).toContain('80 ms')
    expect(body).toContain('测试点总分：100')
    expect(body).toContain('100')
    wrapper.unmount()
  })

  it('does not fake a testcase total for historical rows without scores', async () => {
    vi.mocked(getSubmission).mockResolvedValue(
      detail({
        judgeResult: [
          { testcaseId: 1, status: 'accepted', timeMs: 10, memoryKb: 512, message: 'ok' },
        ],
      }),
    )
    const { wrapper } = await mountPage()

    wrapper.findComponent(DataTable).vm.$emit('row-click', { data: item() })
    await flushPromises()
    await nextTick()

    const body = document.body.textContent ?? ''
    expect(body).toContain('—')
    expect(body).not.toContain('测试点总分：')
    wrapper.unmount()
  })

  it('shows and runs rejudge only for administrators', async () => {
    auth.can.mockReturnValue(true)
    vi.mocked(rejudgeSubmission).mockResolvedValue({ id: 1, status: 'pending' })
    const { wrapper } = await mountPage()
    wrapper.findComponent(DataTable).vm.$emit('row-click', { data: item() })
    await flushPromises()
    await nextTick()

    const button = document.querySelector('[data-test="rejudge"]') as HTMLButtonElement
    expect(button).toBeTruthy()
    button.click()
    await flushPromises()

    expect(rejudgeSubmission).toHaveBeenCalledWith(1)
    expect(toast.add).toHaveBeenCalledWith(
      expect.objectContaining({ severity: 'success', summary: '已提交重测' }),
    )
    wrapper.unmount()
  })

  it('hides code and test details when the server marks them hidden', async () => {
    vi.mocked(getSubmission).mockResolvedValue(
      detail({ codeHidden: true, code: undefined, judgeResult: [] }),
    )
    const { wrapper } = await mountPage()

    wrapper.findComponent(DataTable).vm.$emit('row-click', { data: item() })
    await flushPromises()
    await nextTick()

    const body = document.body.textContent ?? ''
    expect(body).toContain('该提交的代码暂不可见。')
    expect(body).not.toContain('int main() {}')
    wrapper.unmount()
  })

  it('reports detail loading failures and keeps the page usable', async () => {
    vi.mocked(getSubmission).mockRejectedValue(new ApiError(404, 40400, '记录不存在'))
    const { wrapper } = await mountPage()

    wrapper.findComponent(DataTable).vm.$emit('row-click', { data: item() })
    await flushPromises()

    expect(toast.add).toHaveBeenCalledWith(
      expect.objectContaining({ severity: 'error', detail: '记录不存在' }),
    )
    expect(listSubmissions).toHaveBeenCalled()
    wrapper.unmount()
  })
})
