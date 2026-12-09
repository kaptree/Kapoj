import { flushPromises, mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import Select from 'primevue/select'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'

import { listAchievements } from '@/api/gamification'
import { ApiError } from '@/api/http'
import type { AchievementItem } from '@/api/types'
import { useAuthStore } from '@/stores/auth'
import AchievementsView from './AchievementsView.vue'

vi.mock('@/api/gamification', () => ({
  listAchievements: vi.fn(),
}))

const CATEGORIES = [
  { category: 'start', categoryName: '启程与习惯', icon: 'pi pi-flag' },
  { category: 'solve', categoryName: '刷题里程碑', icon: 'pi pi-check-circle' },
  { category: 'difficulty', categoryName: '难度与题型', icon: 'pi pi-chart-line' },
  { category: 'language', categoryName: '语言与代码', icon: 'pi pi-code' },
  { category: 'judge', categoryName: '提交与评测', icon: 'pi pi-bolt' },
  { category: 'contest', categoryName: '比赛与排名', icon: 'pi pi-trophy' },
  { category: 'rating', categoryName: 'Rating 与赛季', icon: 'pi pi-star' },
  { category: 'author', categoryName: '出题与社区', icon: 'pi pi-pencil' },
  { category: 'learning', categoryName: '学习与证书', icon: 'pi pi-book' },
  { category: 'extra', categoryName: 'Agent、金币与陪伴', icon: 'pi pi-microchip-ai' },
] as const

function achievement(index: number, overrides: Partial<AchievementItem> = {}): AchievementItem {
  const category = CATEGORIES[index % CATEGORIES.length]!
  return {
    id: index + 1,
    code: `achievement.${index + 1}`,
    name: `成就 ${index + 1}`,
    description: '累计 AC 题数 ≥ 10',
    category: category.category,
    categoryName: category.categoryName,
    tier: 'bronze',
    tierName: '铜',
    icon: category.icon,
    rewardCoins: 2,
    sortOrder: index + 1,
    unlocked: false,
    unlockedAt: null,
    progress: {
      label: '累计 AC 题数',
      compare: 'gte',
      current: 3,
      target: 10,
      done: false,
      available: true,
    },
    ...overrides,
  }
}

function catalog(): AchievementItem[] {
  return Array.from({ length: 200 }, (_, index) => achievement(index))
}

const routes = [
  { path: '/achievements', name: 'achievements', component: { template: '<div />' } },
  { path: '/login', name: 'login', component: { template: '<div />' } },
]

async function mountPage(path = '/achievements', loggedIn = true) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path)
  await router.isReady()
  const pinia = createPinia()
  setActivePinia(pinia)
  const auth = useAuthStore()
  if (loggedIn) {
    auth.setTokens({ accessToken: 'access', refreshToken: 'refresh', sessionId: 's1' })
  }
  const wrapper = mount(AchievementsView, {
    global: { plugins: [router, PrimeVue, pinia] },
  })
  await flushPromises()
  return { wrapper, router, auth }
}

function filterButton(wrapper: Awaited<ReturnType<typeof mountPage>>['wrapper'], label: string) {
  return wrapper.findAll('button').find((item) => item.text().trim() === label)
}

beforeEach(() => {
  localStorage.clear()
  vi.mocked(listAchievements).mockReset()
  vi.mocked(listAchievements).mockResolvedValue(catalog())
})

describe('AchievementsView', () => {
  it('renders all 200 achievements with icon, tier and reward', async () => {
    const items = catalog()
    items[0] = achievement(0, { unlocked: true, unlockedAt: '2026-01-01T00:00:00Z' })
    items[1] = achievement(1, { unlocked: true, unlockedAt: '2026-01-01T00:00:00Z' })
    items[2] = achievement(2, { unlocked: true, unlockedAt: '2026-01-01T00:00:00Z' })
    vi.mocked(listAchievements).mockResolvedValue(items)
    const { wrapper } = await mountPage()

    expect(listAchievements).toHaveBeenCalledWith()
    expect(wrapper.text()).toContain('成就墙')
    expect(wrapper.text()).toContain('已解锁 3 / 200')
    expect(wrapper.findAll('.achievement-card')).toHaveLength(60)
    expect(wrapper.findAll('.achievement-card.is-unlocked')).toHaveLength(3)
    expect(wrapper.find('.category-icon.pi-flag').exists()).toBe(true)
    expect(wrapper.find('.achievement-card.tier-bronze .tier-dot').exists()).toBe(true)
    expect(wrapper.find('.achievement-card.is-unlocked .status.is-on').text()).toContain('已解锁')
    expect(wrapper.find('.achievement-card:not(.is-unlocked) .status').text()).toContain('未解锁')
    expect(wrapper.find('.card-ref').exists()).toBe(false)
    expect(wrapper.find('.reward').text()).toContain('+2')
    expect(wrapper.find('.achievement-card.is-unlocked .progress-item').exists()).toBe(false)
    expect(wrapper.text()).toContain('2026/1/1')
    wrapper.unmount()
  })

  it('paginates the filtered catalog', async () => {
    const { wrapper } = await mountPage()

    expect(wrapper.findAll('.achievement-card')).toHaveLength(60)
    expect(wrapper.find('.achievement-card .achievement-name').text()).toBe('成就 1')

    await wrapper.find('.p-paginator-next').trigger('click')
    await nextTick()

    expect(wrapper.findAll('.achievement-card')).toHaveLength(60)
    expect(wrapper.find('.achievement-card .achievement-name').text()).toBe('成就 61')
    wrapper.unmount()
  })

  it('filters by category and name search', async () => {
    const items = catalog()
    items[0] = achievement(0, { name: '百题斩' })
    vi.mocked(listAchievements).mockResolvedValue(items)
    const { wrapper } = await mountPage()

    await wrapper.findComponent(Select).vm.$emit('update:modelValue', 'solve')
    await nextTick()
    expect(wrapper.findAll('.achievement-card')).toHaveLength(20)

    await wrapper.findComponent(Select).vm.$emit('update:modelValue', 'all')
    await nextTick()
    const search = wrapper.find('input[placeholder="搜索成就名称"]')
    await search.setValue('百题')
    await nextTick()
    expect(wrapper.findAll('.achievement-card')).toHaveLength(1)
    expect(wrapper.text()).toContain('百题斩')

    await search.setValue('不存在的成就')
    await nextTick()
    expect(wrapper.text()).toContain('暂无符合条件的成就')
    wrapper.unmount()
  })

  it('filters by unlocked and locked', async () => {
    const items = catalog()
    items[0] = achievement(0, { unlocked: true, unlockedAt: '2026-01-01T00:00:00Z' })
    vi.mocked(listAchievements).mockResolvedValue(items)
    const { wrapper } = await mountPage()

    await filterButton(wrapper, '已解锁（1）')!.trigger('click')
    await nextTick()
    expect(wrapper.findAll('.achievement-card')).toHaveLength(1)

    await filterButton(wrapper, '未解锁（199）')!.trigger('click')
    await nextTick()
    expect(wrapper.findAll('.achievement-card')).toHaveLength(60)

    await filterButton(wrapper, '全部（200）')!.trigger('click')
    await nextTick()
    expect(wrapper.findAll('.achievement-card')).toHaveLength(60)
    wrapper.unmount()
  })

  it('renders lte progress in reverse', async () => {
    vi.mocked(listAchievements).mockResolvedValue([
      achievement(0, {
        code: 'contest.top10',
        name: '前十',
        progress: {
          label: '比赛最佳名次',
          compare: 'lte',
          current: 20,
          target: 10,
          done: false,
          available: true,
        },
      }),
    ])
    const { wrapper } = await mountPage()

    expect(wrapper.text()).toContain('20 / ≤ 10')
    expect(wrapper.find('.progress-fill').attributes('style')).toContain('width: 50%')
    wrapper.unmount()
  })

  it('shows no-data state when progress is unavailable', async () => {
    vi.mocked(listAchievements).mockResolvedValue([
      achievement(0, {
        progress: {
          label: '比赛最佳名次',
          compare: 'lte',
          current: null,
          target: 10,
          done: false,
          available: false,
        },
      }),
    ])
    const { wrapper } = await mountPage()

    expect(wrapper.find('.progress-value').text()).toBe('暂无数据')
    expect(wrapper.find('.progress-item.is-empty').exists()).toBe(true)
    expect(wrapper.text()).not.toContain('0 / ≤ 10')
    expect(wrapper.find('.progress-fill').attributes('style')).toContain('width: 0%')
    wrapper.unmount()
  })

  it('shows the guest login call to action', async () => {
    const items = catalog()
    items[0] = achievement(0, { unlocked: true, unlockedAt: '2026-01-01T00:00:00Z' })
    vi.mocked(listAchievements).mockResolvedValue(items)
    const { wrapper } = await mountPage('/achievements', false)

    expect(wrapper.text()).toContain('登录后可查看自己的成就解锁进度')
    const link = wrapper.findAll('a').find((item) => item.text().includes('登录 / 注册'))
    expect(link).toBeTruthy()
    expect(link!.attributes('href')).toBe('/login?redirect=/achievements')
    expect(wrapper.text()).toContain('已解锁 1 / 200')
    wrapper.unmount()
  })

  it('reloads when the login state changes', async () => {
    vi.mocked(listAchievements).mockResolvedValueOnce(catalog()).mockResolvedValueOnce(catalog())
    const { wrapper, auth } = await mountPage()
    expect(listAchievements).toHaveBeenCalledTimes(1)

    auth.clear()
    await flushPromises()
    expect(listAchievements).toHaveBeenCalledTimes(2)
    wrapper.unmount()
  })

  it('shows an error and retries', async () => {
    vi.mocked(listAchievements)
      .mockRejectedValueOnce(new ApiError(500, 50000, '加载成就失败'))
      .mockResolvedValueOnce(catalog())
    const { wrapper } = await mountPage()

    expect(wrapper.text()).toContain('加载成就失败')
    const retry = wrapper.findAll('button').find((item) => item.text().trim() === '重试')
    expect(retry).toBeTruthy()
    await retry!.trigger('click')
    await flushPromises()
    expect(wrapper.findAll('.achievement-card')).toHaveLength(60)
    wrapper.unmount()
  })
})
