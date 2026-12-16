import { flushPromises, mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import Paginator from 'primevue/paginator'
import { createMemoryHistory, createRouter } from 'vue-router'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { ApiError } from '@/api/http'
import { cloneContest, deleteContest, listContests } from '@/api/contests'
import type { ContestDetail, ContestListItem } from '@/api/types'
import ContestListView from './ContestListView.vue'

const toast = vi.hoisted(() => ({ add: vi.fn() }))
const confirm = vi.hoisted(() => ({ require: vi.fn() }))
const auth = vi.hoisted(() => ({
  isLoggedIn: true,
  can: vi.fn<(code: string) => boolean>(() => false),
}))

vi.mock('primevue/usetoast', () => ({
  useToast: () => toast,
}))
vi.mock('primevue/useconfirm', () => ({
  useConfirm: () => confirm,
}))
vi.mock('@/stores/auth', () => ({
  useAuthStore: () => auth,
}))
vi.mock('@/api/contests', () => ({
  listContests: vi.fn(),
  cloneContest: vi.fn(),
  deleteContest: vi.fn(),
}))

function contest(overrides: Partial<ContestListItem> = {}): ContestListItem {
  return {
    id: 1,
    title: 'Weekly Contest',
    descriptionMd: '',
    startTime: '2026-01-01T00:00:00Z',
    endTime: '2026-01-02T00:00:00Z',
    mode: 'icpc',
    isRated: true,
    isPublic: true,
    disableAi: true,
    registerType: 'open',
    status: 'running',
    problemCount: 5,
    participantCount: 20,
    registered: true,
    createdAt: '2025-12-01T00:00:00Z',
    ...overrides,
  }
}

const routes = [
  { path: '/contests', name: 'contests', component: { template: '<div />' } },
  { path: '/contests/new', name: 'contest-create', component: { template: '<div />' } },
  { path: '/contests/:id(\\d+)', name: 'contest-detail', component: { template: '<div />' } },
  { path: '/contests/:id(\\d+)/edit', name: 'contest-edit', component: { template: '<div />' } },
]

async function mountPage(path = '/contests') {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path)
  await router.isReady()
  const wrapper = mount(ContestListView, { global: { plugins: [router, PrimeVue] } })
  await flushPromises()
  return { wrapper, router }
}

function button(wrapper: Awaited<ReturnType<typeof mountPage>>['wrapper'], label: string) {
  return wrapper.findAll('button').find((item) => item.text().trim() === label)
}

beforeEach(() => {
  auth.isLoggedIn = true
  auth.can.mockReset()
  auth.can.mockReturnValue(true)
  toast.add.mockReset()
  confirm.require.mockReset()
  vi.mocked(listContests).mockReset()
  vi.mocked(cloneContest).mockReset()
  vi.mocked(deleteContest).mockReset()
  vi.mocked(listContests).mockResolvedValue({ total: 45, items: [contest()] })
  vi.mocked(cloneContest).mockResolvedValue({ id: 99 } as ContestDetail)
  vi.mocked(deleteContest).mockResolvedValue(null)
})

describe('ContestListView', () => {
  it('loads the running/upcoming/ended spotlight and renders a countdown', async () => {
    const { wrapper } = await mountPage()

    expect(listContests).toHaveBeenCalledWith(
      expect.objectContaining({ status: 'running', pageSize: 3 }),
    )
    expect(listContests).toHaveBeenCalledWith(
      expect.objectContaining({ status: 'upcoming', pageSize: 3 }),
    )
    expect(listContests).toHaveBeenCalledWith(
      expect.objectContaining({ status: 'ended', pageSize: 3 }),
    )
    expect(wrapper.find('[data-test="contest-spotlight"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('keeps the page structure with the spotlight inside the page container', async () => {
    const { wrapper } = await mountPage()

    expect(wrapper.find('.contests-page').exists()).toBe(true)
    expect(wrapper.find('.contests-page [data-test="contest-spotlight"]').exists()).toBe(true)
    expect(wrapper.find('.contests-page .contests-table').exists()).toBe(true)
    wrapper.unmount()
  })

  it('loads from the route query and renders a contest row', async () => {
    const { wrapper } = await mountPage(
      '/contests?keyword=spring&mode=icpc&status=running&mine=true&includeHidden=true&page=2',
    )

    expect(listContests).toHaveBeenCalledWith({
      keyword: 'spring',
      mode: 'icpc',
      status: 'running',
      mine: true,
      includeHidden: true,
      page: 2,
      pageSize: 20,
    })
    expect(wrapper.text()).toContain('Weekly Contest')
    expect(wrapper.text()).toContain('已报名')
    expect(wrapper.text()).toContain('公开报名')
    expect(wrapper.text()).toContain('ICPC')
    expect(wrapper.text()).toContain('进行中')
    expect(wrapper.text()).toContain('5 题 / 20 人')
    // Contest cards expose a direct link to the detail page.
    expect(wrapper.find('.contests-table a[href="/contests/1"]').exists()).toBe(true)
    // A registered running contest becomes the focus card with live progress.
    expect(wrapper.find('.contest-card--featured').exists()).toBe(true)
    expect(wrapper.find('.contest-card__progress').exists()).toBe(true)
    expect(wrapper.text()).toContain('剩余')
    wrapper.unmount()
  })

  it('shows an upcoming countdown and live progress from the shared clock', async () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-01-01T12:00:00Z'))
    const running = contest({
      id: 11,
      title: 'Live Contest',
      startTime: '2026-01-01T10:00:00Z',
      endTime: '2026-01-01T14:00:00Z',
      status: 'running',
      registered: false,
    })
    const upcoming = contest({
      id: 12,
      title: 'Upcoming Contest',
      startTime: '2026-01-01T14:00:00Z',
      endTime: '2026-01-01T16:00:00Z',
      status: 'upcoming',
      registered: false,
    })
    vi.mocked(listContests).mockImplementation(async (query = {}) => {
      if (query.status) return { total: 1, items: [] }
      return { total: 2, items: [running, upcoming] }
    })
    const { wrapper } = await mountPage()

    const featured = wrapper.find('.contest-card--featured')
    expect(featured.exists()).toBe(true)
    expect(featured.text()).toContain('Live Contest')
    expect(featured.find('.contest-card__progress').attributes('aria-valuenow')).toBe('50')
    expect(featured.text()).toContain('剩余 02:00:00')

    const upcomingCard = wrapper.find('.contest-card--upcoming')
    expect(upcomingCard.exists()).toBe(true)
    expect(upcomingCard.find('.contest-card__countdown').text()).toContain('距开始')
    expect(upcomingCard.find('.contest-card__countdown').text()).toContain('02:00:00')
    wrapper.unmount()
    vi.useRealTimers()
  })

  it('applies keyword filters and page changes through the URL', async () => {
    const { wrapper, router } = await mountPage()

    await wrapper.find('#filter-keyword').setValue(' spring ')
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(router.currentRoute.value.query).toEqual({ keyword: 'spring' })
    expect(listContests).toHaveBeenLastCalledWith(
      expect.objectContaining({ keyword: 'spring', page: 1 }),
    )

    wrapper.findComponent(Paginator).vm.$emit('page', { page: 1 })
    await flushPromises()
    expect(router.currentRoute.value.query).toEqual({ keyword: 'spring', page: '2' })

    await button(wrapper, '重置')!.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query).toEqual({})
    wrapper.unmount()
  })

  it('hides my/mine and hidden controls from guests', async () => {
    auth.isLoggedIn = false
    auth.can.mockReturnValue(false)
    const { wrapper } = await mountPage()

    expect(wrapper.find('#filter-mine').exists()).toBe(false)
    expect(wrapper.find('#filter-hidden').exists()).toBe(false)
    expect(button(wrapper, '新建比赛')).toBeUndefined()
    expect(button(wrapper, '编辑')).toBeUndefined()
    wrapper.unmount()
  })

  it('opens the detail page on card click', async () => {
    const { wrapper, router } = await mountPage()

    await wrapper.find('.contest-card').trigger('click')
    await flushPromises()

    expect(router.currentRoute.value.fullPath).toBe('/contests/1')
    wrapper.unmount()
  })

  it('renders real overview stats from the status reads', async () => {
    vi.mocked(listContests).mockImplementation(async (query = {}) => {
      const totals = { running: 3, upcoming: 5, ended: 12 } as const
      const status = query.status as keyof typeof totals | undefined
      return {
        total: status ? totals[status] : 20,
        items: status ? [] : [contest()],
      }
    })
    const { wrapper } = await mountPage()

    const stats = wrapper.findAll('.contest-stat')
    expect(stats).toHaveLength(4)
    expect(stats.map((item) => item.text())).toEqual([
      expect.stringContaining('全部比赛'),
      expect.stringContaining('进行中'),
      expect.stringContaining('即将开始'),
      expect.stringContaining('已结束'),
    ])
    expect(wrapper.find('.contest-stats').text()).toContain('20')
    expect(wrapper.find('.contest-stats').text()).toContain('03')
    expect(wrapper.find('.contest-stats').text()).toContain('05')
    expect(wrapper.find('.contest-stats').text()).toContain('12')
    wrapper.unmount()
  })

  it('clears the keyword search from the search box', async () => {
    const { wrapper, router } = await mountPage('/contests?keyword=spring')

    expect(wrapper.find('#filter-keyword').element).toHaveProperty('value', 'spring')
    await wrapper.find('.search-clear').trigger('click')
    await flushPromises()

    expect(router.currentRoute.value.query).toEqual({})
    wrapper.unmount()
  })

  it('splits create/edit/delete/clone visibility by permission', async () => {
    auth.can.mockImplementation((code: string) => code === 'contest.update')
    const { wrapper } = await mountPage()

    expect(button(wrapper, '新建比赛')).toBeUndefined()
    expect(button(wrapper, '编辑')).toBeTruthy()
    expect(button(wrapper, '克隆')).toBeUndefined()
    expect(button(wrapper, '删除')).toBeUndefined()
    wrapper.unmount()

    auth.can.mockImplementation((code: string) => code === 'contest.create')
    const createOnly = await mountPage()
    expect(button(createOnly.wrapper, '新建比赛')).toBeTruthy()
    expect(button(createOnly.wrapper, '克隆')).toBeTruthy()
    expect(button(createOnly.wrapper, '编辑')).toBeUndefined()
    expect(button(createOnly.wrapper, '删除')).toBeUndefined()
    createOnly.wrapper.unmount()

    auth.can.mockImplementation((code: string) => code === 'contest.delete')
    const deleteOnly = await mountPage()
    expect(button(deleteOnly.wrapper, '删除')).toBeTruthy()
    expect(button(deleteOnly.wrapper, '编辑')).toBeUndefined()
    expect(button(deleteOnly.wrapper, '克隆')).toBeUndefined()
    deleteOnly.wrapper.unmount()
  })

  it('contest.view_hidden only controls the hidden filter', async () => {
    auth.can.mockImplementation((code: string) => code === 'contest.view_hidden')
    const { wrapper } = await mountPage()

    expect(wrapper.find('#filter-hidden').exists()).toBe(true)
    expect(button(wrapper, '新建比赛')).toBeUndefined()
    expect(button(wrapper, '编辑')).toBeUndefined()
    expect(button(wrapper, '删除')).toBeUndefined()
    wrapper.unmount()
  })

  it('gates includeHidden by permission even when the query requests it', async () => {
    auth.can.mockImplementation((code: string) => code === 'contest.create')
    const { wrapper } = await mountPage('/contests?includeHidden=true')

    expect(wrapper.find('#filter-hidden').exists()).toBe(false)
    expect(listContests).toHaveBeenCalledWith(expect.objectContaining({ includeHidden: false }))
    wrapper.unmount()
  })

  it('clones a contest through a dialog and navigates to the editor', async () => {
    const { wrapper, router } = await mountPage()

    await button(wrapper, '克隆')!.trigger('click')
    await flushPromises()
    const dialog = document.querySelector('.p-dialog')
    expect(dialog).toBeTruthy()
    const input = dialog!.querySelector('input') as HTMLInputElement
    input.value = 'Copy Contest'
    input.dispatchEvent(new Event('input', { bubbles: true }))
    ;(dialog!.querySelector('.clone-submit') as HTMLElement).click()
    await flushPromises()

    expect(cloneContest).toHaveBeenCalledWith(1, { title: 'Copy Contest' })
    expect(toast.add).toHaveBeenCalledWith(expect.objectContaining({ severity: 'success' }))
    expect(router.currentRoute.value.fullPath).toBe('/contests/99/edit')
    wrapper.unmount()
  })

  it('confirms deletion with Chinese labels and reloads the list', async () => {
    const { wrapper } = await mountPage()

    await button(wrapper, '删除')!.trigger('click')
    expect(confirm.require).toHaveBeenCalled()
    const options = confirm.require.mock.calls[0]![0] as {
      header?: string
      message?: string
      acceptLabel?: string
      rejectLabel?: string
      accept?: () => void
    }
    expect(options.header).toBe('删除比赛')
    expect(options.message).toContain('Weekly Contest')
    expect(options.acceptLabel).toBe('删除')
    expect(options.rejectLabel).toBe('取消')

    options.accept?.()
    await flushPromises()
    expect(deleteContest).toHaveBeenCalledWith(1)
    // Main load + reload, plus the three spotlight reads fired once on mount.
    expect(listContests).toHaveBeenCalledTimes(5)
    expect(toast.add).toHaveBeenCalledWith(expect.objectContaining({ severity: 'success' }))
    wrapper.unmount()
  })

  it('shows empty and error states', async () => {
    vi.mocked(listContests).mockResolvedValueOnce({ total: 0, items: [] })
    const empty = await mountPage()
    expect(empty.wrapper.text()).toContain('暂无比赛')
    empty.wrapper.unmount()

    vi.mocked(listContests).mockRejectedValueOnce(new ApiError(500, 50000, '加载比赛失败'))
    const failed = await mountPage()
    expect(failed.wrapper.text()).toContain('加载比赛失败')
    expect(button(failed.wrapper, '重试')).toBeTruthy()
    failed.wrapper.unmount()
  })
})
