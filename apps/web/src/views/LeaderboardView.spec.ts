import { readFileSync } from 'node:fs'
import { flushPromises, mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import Paginator from 'primevue/paginator'
import { createMemoryHistory, createRouter } from 'vue-router'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { ApiError } from '@/api/http'
import {
  getRatingSeason,
  listActivityLeaderboard,
  listRatingLeaderboard,
  listSharingLeaderboard,
  listWealthLeaderboard,
} from '@/api/leaderboard'
import type {
  ActivityLeaderboardRow,
  RatingLeaderboardRow,
  SharingLeaderboardRow,
  WealthLeaderboardRow,
} from '@/api/types'
import RatingLevelName from '@/components/RatingLevelName.vue'
import LeaderboardView from './LeaderboardView.vue'

vi.mock('@/api/leaderboard', () => ({
  listRatingLeaderboard: vi.fn(),
  listActivityLeaderboard: vi.fn(),
  listWealthLeaderboard: vi.fn(),
  listSharingLeaderboard: vi.fn(),
  getRatingSeason: vi.fn(),
}))

const ratingRow: RatingLeaderboardRow = {
  rank: 1,
  userId: 2,
  username: 'm2bsolver1',
  nickname: 'm2bsolver1',
  score: 1516,
  level: { key: 'cyan', name: '青名', color: '#03A89E', accentColor: '' },
  equippedBadges: [],
  equippedTitle: null,
}

const activityRow: ActivityLeaderboardRow = {
  rank: 1,
  userId: 2,
  username: 'm2bsolver1',
  nickname: 'm2bsolver1',
  score: 12345,
  level: { key: 'green', name: '绿名', color: '#008000', accentColor: '' },
  equippedBadges: [],
  equippedTitle: null,
}

const wealthRow: WealthLeaderboardRow = {
  rank: 1,
  userId: 7,
  username: 'alice',
  nickname: 'Alice',
  score: 23000,
  level: { key: 'orange', name: '橙名', color: '#FF8C00', accentColor: '' },
  equippedBadges: [],
  equippedTitle: null,
}

const wealthFullRow: WealthLeaderboardRow = {
  rank: 21,
  userId: 9,
  username: 'full-wealth',
  nickname: '富豪完整榜用户',
  score: 99,
  level: { key: 'red', name: '红名', color: '#FF0000', accentColor: '' },
  equippedBadges: [],
  equippedTitle: null,
}

const sharingRow: SharingLeaderboardRow = {
  rank: 1,
  userId: 1,
  username: 'm2badmin',
  nickname: 'm2badmin',
  score: 120,
  level: { key: 'purple', name: '紫名', color: '#AA00AA', accentColor: '' },
  equippedBadges: [],
  equippedTitle: null,
}

const routes = [
  { path: '/leaderboard', name: 'leaderboard', component: { template: '<div />' } },
  { path: '/users/:id', name: 'user-profile', component: { template: '<div />' } },
]

async function mountPage() {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push('/leaderboard')
  await router.isReady()
  const wrapper = mount(LeaderboardView, { global: { plugins: [router, PrimeVue] } })
  await flushPromises()
  return wrapper
}

let scrollIntoView: ReturnType<typeof vi.fn>

beforeEach(() => {
  vi.mocked(listRatingLeaderboard).mockReset()
  vi.mocked(listActivityLeaderboard).mockReset()
  vi.mocked(listWealthLeaderboard).mockReset()
  vi.mocked(listSharingLeaderboard).mockReset()
  vi.mocked(getRatingSeason).mockReset()
  vi.mocked(listRatingLeaderboard).mockResolvedValue({ total: 1, items: [ratingRow] })
  vi.mocked(listActivityLeaderboard).mockResolvedValue({ total: 1, items: [activityRow] })
  vi.mocked(listWealthLeaderboard).mockResolvedValue({ total: 1, items: [wealthRow] })
  vi.mocked(listSharingLeaderboard).mockResolvedValue({ total: 1, items: [sharingRow] })
  vi.mocked(getRatingSeason).mockResolvedValue({
    key: '2026-11-01',
    name: '2026-11-01 ~ 2027-04-30',
    startsAt: '2026-11-01T00:00:00Z',
    endsAt: '2027-05-01T00:00:00Z',
    nextResetAt: '2027-05-01T00:00:00Z',
  })

  // jsdom does not implement scrollIntoView.
  scrollIntoView = vi.fn()
  Element.prototype.scrollIntoView = scrollIntoView as unknown as Element['scrollIntoView']
})

afterEach(async () => {
  // PrimeVue TabList schedules a 150ms ink-bar update on mount. Let it run
  // before the jsdom environment is torn down, otherwise it throws
  // "HTMLElement is not defined" as an unhandled error.
  await new Promise((resolve) => setTimeout(resolve, 200))
  document.body.innerHTML = ''
})

describe('LeaderboardView', () => {
  it('loads four top10 cards and the rating full table', async () => {
    const wrapper = await mountPage()

    expect(listRatingLeaderboard).toHaveBeenCalledTimes(2)
    expect(listRatingLeaderboard).toHaveBeenCalledWith({ page: 1, pageSize: 10 })
    expect(listRatingLeaderboard).toHaveBeenCalledWith({ page: 1, pageSize: 20 })

    for (const list of [listActivityLeaderboard, listWealthLeaderboard, listSharingLeaderboard]) {
      expect(list).toHaveBeenCalledTimes(1)
      expect(list).toHaveBeenCalledWith({ page: 1, pageSize: 10 })
    }

    const boards = wrapper.findAll('[data-board]')
    expect(boards.map((board) => board.attributes('data-board'))).toEqual([
      'rating',
      'activity',
      'wealth',
      'contribution',
    ])

    const text = wrapper.text()
    expect(text).toContain('Rating 榜')
    expect(text).toContain('活跃榜')
    expect(text).toContain('富豪榜')
    expect(text).toContain('贡献榜')

    const ratingCard = wrapper.find('[data-board="rating"]')
    expect(ratingCard.findComponent(RatingLevelName).props('name')).toBe('m2bsolver1')
    expect(ratingCard.findComponent(RatingLevelName).props('level')!.name).toBe('青名')
    expect(ratingCard.text()).toContain('1516')
    expect(
      wrapper.find('[data-board="activity"]').findComponent(RatingLevelName).props('level')!.key,
    ).toBe('green')
    expect(
      wrapper.find('[data-board="wealth"]').findComponent(RatingLevelName).props('level')!.key,
    ).toBe('orange')
    expect(
      wrapper.find('[data-board="contribution"]').findComponent(RatingLevelName).props('level')!
        .key,
    ).toBe('purple')

    // Wealth scores use thousands separators in the card.
    expect(wrapper.find('[data-board="wealth"]').text()).toContain('23,000')
  })

  it('opens a zoom overlay on card click and closes it with the close button', async () => {
    const wrapper = await mountPage()

    expect(wrapper.find('[data-test="board-overlay"]').exists()).toBe(false)

    await wrapper.find('[data-board="wealth"]').trigger('click')
    await flushPromises()

    const overlay = wrapper.find('[data-test="board-overlay"]')
    expect(overlay.exists()).toBe(true)
    const panel = overlay.find('.board-overlay__panel')
    expect(panel.attributes('role')).toBe('dialog')
    expect(panel.attributes('aria-modal')).toBe('true')
    expect(overlay.text()).toContain('富豪榜')

    await wrapper.find('[data-test="board-overlay-close"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-test="board-overlay"]').exists()).toBe(false)
  })

  it('closes the overlay on Escape and renders no bottom full-rankings section', async () => {
    const wrapper = await mountPage()
    expect(wrapper.find('[data-test="full-rankings"]').exists()).toBe(false)

    await wrapper.find('[data-board="rating"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-test="board-overlay"]').exists()).toBe(true)

    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await flushPromises()
    expect(wrapper.find('[data-test="board-overlay"]').exists()).toBe(false)
  })

  it('opens the clicked board inside the overlay instead of scrolling the page', async () => {
    vi.mocked(listWealthLeaderboard).mockImplementation(async ({ pageSize }) =>
      pageSize === 10 ? { total: 1, items: [wealthRow] } : { total: 21, items: [wealthFullRow] },
    )
    const wrapper = await mountPage()

    await wrapper.find('[data-board="wealth"]').trigger('click')
    await flushPromises()

    expect(listWealthLeaderboard).toHaveBeenLastCalledWith({ page: 1, pageSize: 20 })

    const activeTab = wrapper
      .findAll('[role="tab"]')
      .find((tab) => tab.attributes('aria-selected') === 'true')
    expect(activeTab?.text()).toContain('富豪榜')

    const overlay = wrapper.find('[data-test="board-overlay"]')
    expect(overlay.text()).toContain('富豪完整榜用户')
    expect(overlay.find('.board-overlay__title').text()).toContain('富豪榜')
    expect(scrollIntoView).not.toHaveBeenCalled()
  })

  it('does not refetch an already loaded table', async () => {
    const wrapper = await mountPage()
    const card = () => wrapper.find('[data-board="contribution"]')

    await card().trigger('click')
    await flushPromises()
    await wrapper.find('[data-test="board-overlay-close"]').trigger('click')
    await flushPromises()
    await card().trigger('click')
    await flushPromises()

    const pageSizes = vi.mocked(listSharingLeaderboard).mock.calls.map(([query]) => query.pageSize)
    expect(pageSizes).toEqual([10, 20])
  })

  it('keeps cards independent when one board fails', async () => {
    vi.mocked(listWealthLeaderboard)
      .mockRejectedValueOnce(new ApiError(500, 50000, '财富榜挂了'))
      .mockResolvedValue({ total: 1, items: [wealthRow] })

    const wrapper = await mountPage()

    const wealthCard = wrapper.find('[data-board="wealth"]')
    expect(wealthCard.text()).toContain('财富榜挂了')
    expect(wealthCard.text()).toContain('重试')

    // The other three cards still render their data.
    expect(wrapper.find('[data-board="rating"]').text()).toContain('1516')
    expect(wrapper.find('[data-board="activity"]').text()).toContain('12,345')
    expect(wrapper.find('[data-board="contribution"]').text()).toContain('120')

    await wealthCard.find('button').trigger('click')
    await flushPromises()

    expect(listWealthLeaderboard).toHaveBeenLastCalledWith({ page: 1, pageSize: 10 })
    expect(wrapper.find('[data-board="wealth"]').text()).toContain('23,000')
    // Retrying a card must not also open the complete table.
    expect(listWealthLeaderboard).not.toHaveBeenCalledWith({ page: 1, pageSize: 20 })
  })

  it('paginates the complete table per board', async () => {
    vi.mocked(listRatingLeaderboard).mockImplementation(async ({ pageSize }) =>
      pageSize === 10 ? { total: 1, items: [ratingRow] } : { total: 45, items: [ratingRow] },
    )
    const wrapper = await mountPage()

    await wrapper.find('[data-board="rating"]').trigger('click')
    await flushPromises()

    wrapper.findComponent(Paginator).vm.$emit('page', { page: 1 })
    await flushPromises()
    expect(listRatingLeaderboard).toHaveBeenLastCalledWith({ page: 2, pageSize: 20 })

    await wrapper.findAll('[role="tab"]')[1].trigger('click')
    await flushPromises()
    expect(listActivityLeaderboard).toHaveBeenLastCalledWith({ page: 1, pageSize: 20 })
  })

  it('shows the season and next reset', async () => {
    const wrapper = await mountPage()

    expect(getRatingSeason).toHaveBeenCalledTimes(1)
    expect(wrapper.text()).toContain('2026-11-01 ~ 2027-04-30')
    expect(wrapper.text()).toContain('下次重置')
    expect(wrapper.text()).toContain('2027-05-01')
  })

  it('ignores a season fetch failure', async () => {
    vi.mocked(getRatingSeason).mockRejectedValue(new ApiError(500, 50000, '服务器错误'))
    const wrapper = await mountPage()

    expect(wrapper.text()).not.toContain('服务器错误')
    expect(wrapper.text()).not.toContain('下次重置')
    expect(wrapper.text()).toContain('m2bsolver1')
  })

  it('does not render a manual sign-in entry', async () => {
    const wrapper = await mountPage()
    const text = wrapper.text()

    expect(text).not.toContain('签到 +5 金币')
    expect(text).not.toContain('今日已签到')
    expect(text).not.toContain('登录后签到领金币')
    expect(text).not.toContain('登录 / 注册')
  })

  it('renders the code-board terminal panes with line-number gutters', async () => {
    const wrapper = await mountPage()

    const card = wrapper.find('[data-board="rating"]')
    expect(card.classes()).toContain('board-card--terminal')
    expect(card.text()).toContain('RATING · TOP 10')
    expect(card.find('.board-row__gutter').exists()).toBe(true)
    // Top-3 keep the gold/silver/bronze champion semantics.
    expect(card.find('.board-row.is-first').exists()).toBe(true)
  })

  it('keeps color tokens out of background-image layers', () => {
    // A color is not a valid <image>: a bare var(--kapoj-surface) inside
    // background-image invalidates the whole declaration at computed-value
    // time, silently dropping every gradient layer on that element.
    const src = readFileSync('src/views/LeaderboardView.vue', 'utf8')
    const declarations = src.match(/background-image:[^;]+;/g) ?? []
    expect(declarations.length).toBeGreaterThan(0)
    for (const declaration of declarations) {
      expect(declaration).not.toMatch(/var\(--kapoj-surface\)/)
    }
  })

  it('announces the line-number gutter so ranks 4-10 stay readable', async () => {
    const wrapper = await mountPage()
    const gutter = wrapper.find('[data-board="rating"] .board-row__gutter')
    expect(gutter.exists()).toBe(true)
    expect(gutter.text()).toBe('01')
    expect(gutter.attributes('aria-hidden')).toBeUndefined()
  })

  it('keeps the page structure with boards inside the page container', async () => {
    const wrapper = await mountPage()

    expect(wrapper.find('.leaderboard-page').exists()).toBe(true)
    expect(wrapper.find('.leaderboard-page .boards-grid').exists()).toBe(true)
    expect(wrapper.find('[data-test="full-rankings"]').exists()).toBe(false)
  })

  it('shows the Elo formula above the rating rules list', async () => {
    const wrapper = await mountPage()
    await wrapper.find('[data-test="rules-button"]').trigger('click')
    await flushPromises()

    const formula = document.querySelector('[data-test="rules-formula-rating"]')
    expect(formula).not.toBeNull()
    expect(formula!.textContent).toContain('ΔR = round(32 × (A − E))')
    expect(formula!.textContent).toContain('10^((Rⱼ − Rᵢ) / 400)')

    // The formula block precedes the bullet list inside the rating section.
    const ratingSection = formula!.closest('.rules-section')!
    const items = ratingSection.querySelector('.rules-section__items')!
    expect(formula!.compareDocumentPosition(items) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()

    // Other boards have no formula block.
    expect(document.querySelectorAll('.rules-formula')).toHaveLength(1)
  })

  it('opens the four-board scoring rules dialog', async () => {
    const wrapper = await mountPage()
    await wrapper.find('[data-test="rules-button"]').trigger('click')
    await flushPromises()

    expect(document.querySelector('[data-test="rules-dialog"]')).not.toBeNull()
    const text = document.body.textContent ?? ''
    expect(text).toContain('四榜计分规则')
    expect(text).toContain('Rating 榜')
    expect(text).toContain('活跃榜')
    expect(text).toContain('富豪榜')
    expect(text).toContain('贡献榜')
    expect(text).toContain('+2')
    expect(text).toContain('+10')
    expect(text).toContain('+3')
    expect(text).toContain('+1')
    expect(text).toContain('+20')
    expect(text).toContain('提交代码 +2')
    expect(text).toContain('每日上限')
    expect(text).not.toContain('累计上限')
    expect(text).toContain('定期衰减')
    expect(text).toContain('软重置')
    expect(text).toContain('取消点赞')
    expect(text).toContain('点赞者')
  })
})
