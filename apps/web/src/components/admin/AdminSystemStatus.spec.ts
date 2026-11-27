import { flushPromises, mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { getAdminSystem } from '@/api/admin'
import type { AdminSystemStatus } from '@/api/types'
import AdminSystemStatusCard from './AdminSystemStatus.vue'

vi.mock('@/api/admin', () => ({
  getAdminSystem: vi.fn(),
}))

function snapshot(overrides: Partial<AdminSystemStatus> = {}): AdminSystemStatus {
  return {
    hostname: 'kapoj-test',
    os: 'linux',
    arch: 'amd64',
    cpu: {
      cores: 8,
      usagePercent: 12.3,
      load1: 0.41,
      load5: 0.33,
      load15: 0.28,
    },
    memory: {
      totalBytes: 15.6 * 1024 ** 3,
      usedBytes: 4 * 1024 ** 3,
      usagePercent: 25.6,
    },
    disk: {
      path: '/',
      totalBytes: 100 * 1024 ** 3,
      usedBytes: 40 * 1024 ** 3,
      usagePercent: 40,
    },
    uptimeSeconds: 90_061,
    collectedAt: '2026-11-26T10:00:00Z',
    ...overrides,
  }
}

async function mountStatus() {
  const wrapper = mount(AdminSystemStatusCard, {
    global: { plugins: [PrimeVue] },
  })
  await flushPromises()
  return wrapper
}

beforeEach(() => {
  vi.mocked(getAdminSystem).mockReset()
  vi.mocked(getAdminSystem).mockResolvedValue(snapshot())
})

afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
})

describe('AdminSystemStatus', () => {
  it('renders cpu, memory, disk and uptime', async () => {
    const wrapper = await mountStatus()

    expect(wrapper.text()).toContain('系统状态')
    expect(wrapper.text()).toContain('12.3%')
    expect(wrapper.text()).toContain('8 核')
    expect(wrapper.text()).toContain('0.41 / 0.33 / 0.28')
    expect(wrapper.text()).toContain('4.0 GiB / 15.6 GiB')
    expect(wrapper.text()).toContain('40.0%')
    expect(wrapper.text()).toContain('40.0 GiB / 100.0 GiB')
    expect(wrapper.text()).toContain('1 天 1 小时')
    expect(wrapper.text()).toContain('kapoj-test')
    expect(wrapper.text()).toContain('linux/amd64')
  })

  it('shows unavailable instead of zero for null metrics', async () => {
    vi.mocked(getAdminSystem).mockResolvedValue(
      snapshot({
        cpu: {
          cores: 8,
          usagePercent: null,
          load1: null,
          load5: null,
          load15: null,
        },
        memory: { totalBytes: null, usedBytes: null, usagePercent: null },
        disk: { path: '/', totalBytes: null, usedBytes: null, usagePercent: null },
        uptimeSeconds: null,
      }),
    )
    const wrapper = await mountStatus()

    expect(wrapper.findAll('[data-test="metric-unavailable"]').length).toBeGreaterThanOrEqual(4)
    expect(wrapper.text()).not.toContain('0%')
  })

  it('polls every 10 seconds and stops on unmount', async () => {
    vi.useFakeTimers()
    const wrapper = await mountStatus()
    expect(getAdminSystem).toHaveBeenCalledTimes(1)

    vi.advanceTimersByTime(10_000)
    await flushPromises()
    expect(getAdminSystem).toHaveBeenCalledTimes(2)

    wrapper.unmount()
    vi.advanceTimersByTime(10_000)
    await flushPromises()
    expect(getAdminSystem).toHaveBeenCalledTimes(2)
  })

  it('skips polling while the document is hidden', async () => {
    vi.useFakeTimers()
    vi.spyOn(document, 'visibilityState', 'get').mockReturnValue('hidden')
    await mountStatus()
    expect(getAdminSystem).toHaveBeenCalledTimes(1)

    vi.advanceTimersByTime(10_000)
    await flushPromises()
    expect(getAdminSystem).toHaveBeenCalledTimes(1)
  })

  it('keeps the initial error visible while an automatic retry is pending', async () => {
    vi.useFakeTimers()
    vi.mocked(getAdminSystem).mockRejectedValueOnce(new Error('offline'))
    const wrapper = await mountStatus()
    expect(wrapper.text()).toContain('加载系统状态失败，请稍后再试')

    let resolveRetry!: (value: AdminSystemStatus) => void
    vi.mocked(getAdminSystem).mockReturnValueOnce(
      new Promise<AdminSystemStatus>((resolve) => {
        resolveRetry = resolve
      }),
    )
    vi.advanceTimersByTime(10_000)
    await flushPromises()

    expect(wrapper.text()).toContain('加载系统状态失败，请稍后再试')
    expect(wrapper.text()).not.toContain('正在加载系统状态')

    resolveRetry(snapshot())
    await flushPromises()
    expect(wrapper.text()).toContain('kapoj-test')
  })

  it('keeps stale data when a refresh fails', async () => {
    vi.useFakeTimers()
    const wrapper = await mountStatus()
    vi.mocked(getAdminSystem).mockRejectedValueOnce(new Error('offline'))

    vi.advanceTimersByTime(10_000)
    await flushPromises()

    expect(wrapper.text()).toContain('kapoj-test')
    expect(wrapper.text()).toContain('更新失败，显示上次数据')
  })

  it('retries after an initial failure', async () => {
    vi.mocked(getAdminSystem)
      .mockRejectedValueOnce(new Error('offline'))
      .mockResolvedValueOnce(snapshot())
    const wrapper = await mountStatus()

    expect(wrapper.text()).toContain('加载系统状态失败，请稍后再试')
    await wrapper.find('.app-error button').trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('kapoj-test')
  })
})
