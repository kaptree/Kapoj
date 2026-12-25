import { flushPromises, mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { getAgentRatingHistory } from '@/api/agents'
import type { AgentRatingRow, Page } from '@/api/types'
import AgentRatingChart from './AgentRatingChart.vue'

vi.mock('@/api/agents', () => ({
  getAgentRatingHistory: vi.fn(),
}))

const mockHistory = vi.mocked(getAgentRatingHistory)

function row(overrides: Partial<AgentRatingRow> = {}): AgentRatingRow {
  return {
    id: 1,
    problemId: 3,
    problemTitle: '两数之和',
    problemSlug: 'two-sum',
    kind: 'solve',
    difficulty: 2,
    ratingBefore: 1500,
    ratingAfter: 1512,
    delta: 12,
    solveTimeMs: 65_000,
    submissionId: null,
    createdAt: '2026-11-04T08:00:00Z',
    ...overrides,
  }
}

function page(items: AgentRatingRow[]): Page<AgentRatingRow> {
  return { total: items.length, items }
}

async function mountChart(agentId: string | number = 11) {
  const wrapper = mount(AgentRatingChart, {
    props: { agentId, rating: 1532 },
    global: { plugins: [PrimeVue] },
  })
  await flushPromises()
  return wrapper
}

beforeEach(() => {
  mockHistory.mockReset()
  mockHistory.mockResolvedValue(page([]))
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('AgentRatingChart', () => {
  it('loads the latest 20 entries and draws them chronologically', async () => {
    mockHistory.mockResolvedValue(
      page([
        row({ id: 3, ratingAfter: 1600, createdAt: '2026-01-03T00:00:00Z' }),
        row({ id: 2, ratingAfter: 1500, createdAt: '2026-01-02T00:00:00Z' }),
        row({ id: 1, ratingAfter: 1400, createdAt: '2026-01-01T00:00:00Z' }),
      ]),
    )
    const wrapper = await mountChart()

    expect(mockHistory).toHaveBeenCalledWith(11, { page: 1, pageSize: 20 })
    expect(wrapper.text()).toContain('Rating 曲线')
    expect(wrapper.text()).toContain('最近 20 条 Rating 变化')
    expect(wrapper.text()).toContain('当前 Rating')
    expect(wrapper.text()).toContain('1532')

    const points = wrapper.find('polyline').attributes('points')!.trim().split(/\s+/)
    expect(points).toHaveLength(3)
    expect(Number(points[0]!.split(',')[0])).toBeLessThan(Number(points[2]!.split(',')[0]))
    expect(Number(points[0]!.split(',')[1])).toBeGreaterThan(Number(points[2]!.split(',')[1]))
  })

  it('labels both axes with rating ticks and dates', async () => {
    mockHistory.mockResolvedValue(
      page([
        row({ id: 3, ratingAfter: 1620, createdAt: '2026-01-03T00:00:00Z' }),
        row({ id: 2, ratingAfter: 1500, createdAt: '2026-01-02T00:00:00Z' }),
        row({ id: 1, ratingAfter: 1400, createdAt: '2026-01-01T00:00:00Z' }),
      ]),
    )
    const wrapper = await mountChart()

    const yTicks = wrapper.findAll('.rating-chart__grid text').map((t) => Number(t.text()))
    expect(yTicks[0]).toBeLessThanOrEqual(1400)
    expect(yTicks[yTicks.length - 1]).toBeGreaterThanOrEqual(1620)
    expect(yTicks).toEqual([...yTicks].sort((a, b) => a - b))

    const xLabels = wrapper
      .findAll('.rating-chart__xaxis text')
      .map((t) => t.text())
      .filter((text) => /^\d{2}-\d{2} /.test(text))
    expect(xLabels[0]).toMatch(/^01-01 \d{2}:\d{2}$/)
    expect(xLabels[xLabels.length - 1]).toMatch(/^01-03 \d{2}:\d{2}$/)
    expect(wrapper.text()).toContain('Rating')
  })

  it('shows a tooltip with rating, change and date for the hovered point', async () => {
    mockHistory.mockResolvedValue(
      page([
        row({ id: 2, ratingAfter: 1512, delta: 12, createdAt: '2026-01-02T00:00:00Z' }),
        row({ id: 1, ratingAfter: 1500, delta: 0, createdAt: '2026-01-01T00:00:00Z' }),
      ]),
    )
    const wrapper = await mountChart()
    const svg = wrapper.find('svg')
    Object.defineProperty(svg.element, 'getBoundingClientRect', {
      value: () => ({
        left: 0,
        top: 0,
        width: svg.attributes('width') ? Number(svg.attributes('width')) : 720,
        right: 0,
        bottom: 0,
        height: 280,
        x: 0,
        y: 0,
        toJSON() {},
      }),
    })

    svg.element.dispatchEvent(new MouseEvent('pointermove', { clientX: 10_000, bubbles: true }))
    await flushPromises()

    const tooltip = wrapper.find('[data-test="agent-chart-tooltip"]')
    expect(tooltip.exists()).toBe(true)
    expect(tooltip.text()).toContain('1512')
    expect(tooltip.text()).toContain('+12')

    await svg.trigger('pointerleave')
    expect(wrapper.find('[data-test="agent-chart-tooltip"]').exists()).toBe(false)
  })

  it('shows an empty state when there are no rating changes', async () => {
    const wrapper = await mountChart()

    expect(wrapper.text()).toContain('暂无 Rating 变化')
    expect(wrapper.find('svg').exists()).toBe(false)
  })

  it('asks for one more change when only one entry exists', async () => {
    mockHistory.mockResolvedValue(page([row()]))
    const wrapper = await mountChart()

    expect(wrapper.text()).toContain('再完成一次 Rating 变化后显示曲线')
    expect(wrapper.find('svg').exists()).toBe(false)
  })

  it('retries after a load failure', async () => {
    mockHistory
      .mockRejectedValueOnce(new Error('offline'))
      .mockResolvedValueOnce(page([row({ id: 1 }), row({ id: 2, ratingAfter: 1520 })]))
    const wrapper = await mountChart()

    expect(wrapper.text()).toContain('加载 Rating 曲线失败，请稍后再试')
    await wrapper.find('.app-error button').trigger('click')
    await flushPromises()

    expect(wrapper.find('polyline').exists()).toBe(true)
  })

  it('reloads when the agent changes', async () => {
    const wrapper = await mountChart()
    mockHistory.mockResolvedValue(page([row({ id: 1 }), row({ id: 2, ratingAfter: 1520 })]))

    await wrapper.setProps({ agentId: 12 })
    await flushPromises()

    expect(mockHistory).toHaveBeenLastCalledWith(12, { page: 1, pageSize: 20 })
  })
})
