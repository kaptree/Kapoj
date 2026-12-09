import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { getSiteThanks } from '@/api/site'
import { ApiError } from '@/api/http'
import ThanksView from './ThanksView.vue'

vi.mock('@/api/site', () => ({
  getSite: vi.fn(),
  recordSiteVisit: vi.fn(),
  getSiteThanks: vi.fn(),
}))

async function mountThanks() {
  const wrapper = mount(ThanksView, {
    global: {
      plugins: [createPinia()],
      stubs: {
        ThanksCodeRain: {
          props: ['names'],
          template: '<div data-test="thanks-rain">{{ names.join(",") }}</div>',
        },
      },
    },
  })
  await flushPromises()
  return wrapper
}

beforeEach(() => {
  vi.mocked(getSiteThanks).mockReset()
})

describe('ThanksView', () => {
  it('renders message, donor count and QR code', async () => {
    vi.mocked(getSiteThanks).mockResolvedValue({
      message: '感谢大家',
      donors: ['Alice', 'Bob'],
      qrUrl: '/api/site/thanks-qr?v=1',
    })
    const wrapper = await mountThanks()

    expect(wrapper.find('[data-test="thanks-title"]').text()).toContain('感谢')
    expect(wrapper.find('[data-test="thanks-message"]').text()).toContain('感谢大家')
    expect(wrapper.find('[data-test="thanks-donor-count"]').text()).toContain('2')
    expect(wrapper.find('[data-test="thanks-qr-image"]').attributes('src')).toBe(
      '/api/site/thanks-qr?v=1',
    )
    expect(wrapper.find('[data-test="thanks-rain"]').text()).toBe('Alice,Bob')
    wrapper.unmount()
  })

  it('shows placeholders when QR and donors are empty', async () => {
    vi.mocked(getSiteThanks).mockResolvedValue({ message: '', donors: [], qrUrl: '' })
    const wrapper = await mountThanks()

    expect(wrapper.find('[data-test="thanks-qr-placeholder"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('名单正在整理中')
    wrapper.unmount()
  })

  it('retries after a failed load', async () => {
    vi.mocked(getSiteThanks)
      .mockRejectedValueOnce(new ApiError(500, 50000, '加载失败'))
      .mockResolvedValueOnce({ message: '', donors: [], qrUrl: '' })
    const wrapper = await mountThanks()

    expect(wrapper.text()).toContain('加载失败')
    await wrapper.find('button').trigger('click')
    await flushPromises()
    expect(getSiteThanks).toHaveBeenCalledTimes(2)
    wrapper.unmount()
  })
})
