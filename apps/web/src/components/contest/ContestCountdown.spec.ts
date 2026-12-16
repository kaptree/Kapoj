import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import ContestCountdown from './ContestCountdown.vue'

function iso(offsetMs: number): string {
  return new Date(Date.parse('2026-01-01T00:00:00Z') + offsetMs).toISOString()
}

describe('ContestCountdown', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-01-01T00:00:00Z'))
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('renders a padded upcoming countdown', () => {
    const wrapper = mount(ContestCountdown, {
      props: {
        startTime: iso(2 * 86_400_000 + 8 * 3_600_000 + 10_000),
        endTime: iso(3 * 86_400_000),
      },
    })

    expect(wrapper.text()).toContain('距离比赛开始')
    expect(wrapper.findAll('.contest-countdown__unit strong').map((item) => item.text())).toEqual([
      '02',
      '08',
      '00',
      '10',
    ])
    wrapper.unmount()
  })

  it('applies the server clock skew and ticks while running', async () => {
    const wrapper = mount(ContestCountdown, {
      props: {
        startTime: iso(-60_000),
        endTime: iso(3_600_000),
        serverSkewMs: 30 * 60_000,
      },
    })

    expect(wrapper.text()).toContain('距离比赛结束')
    const digits = () =>
      wrapper.findAll('.contest-countdown__unit strong').map((item) => item.text())
    expect(digits()).toEqual(['00', '00', '30', '00'])
    vi.advanceTimersByTime(1000)
    await Promise.resolve()
    expect(digits()).toEqual(['00', '00', '29', '59'])
    wrapper.unmount()
  })

  it('emits phase changes and stops its timer on unmount', async () => {
    const wrapper = mount(ContestCountdown, {
      props: {
        startTime: iso(1000),
        endTime: iso(5000),
      },
    })
    expect(wrapper.text()).toContain('距离比赛开始')

    vi.advanceTimersByTime(1000)
    await Promise.resolve()
    expect(wrapper.emitted('phaseChange')?.[0]).toEqual(['running'])
    expect(wrapper.text()).toContain('距离比赛结束')

    const clearSpy = vi.spyOn(globalThis, 'clearInterval')
    wrapper.unmount()
    expect(clearSpy).toHaveBeenCalled()
  })

  it('shows the ended label after the end time', () => {
    const wrapper = mount(ContestCountdown, {
      props: {
        startTime: iso(-7_200_000),
        endTime: iso(-3_600_000),
      },
    })

    expect(wrapper.text()).toContain('比赛已结束')
    expect(wrapper.find('.contest-countdown__digits').exists()).toBe(false)
    wrapper.unmount()
  })
})
