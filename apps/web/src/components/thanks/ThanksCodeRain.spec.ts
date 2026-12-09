import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import ThanksCodeRain from './ThanksCodeRain.vue'

function media(matches: boolean): MediaQueryList {
  return {
    matches,
    media: '(prefers-reduced-motion: reduce)',
    onchange: null,
    addListener: () => undefined,
    removeListener: () => undefined,
    addEventListener: () => undefined,
    removeEventListener: () => undefined,
    dispatchEvent: () => false,
  }
}

beforeEach(() => {
  vi.mocked(window.matchMedia).mockReturnValue(media(false))
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('ThanksCodeRain', () => {
  it('renders all names in an accessible list', () => {
    const wrapper = mount(ThanksCodeRain, { props: { names: ['Alice', 'Bob'] } })
    expect(wrapper.find('[data-test="thanks-donor-list"]').text()).toContain('Alice')
    expect(wrapper.find('[data-test="thanks-donor-list"]').text()).toContain('Bob')
    wrapper.unmount()
  })

  it('uses the static list when reduced motion is requested', () => {
    vi.mocked(window.matchMedia).mockReturnValue(media(true))
    const wrapper = mount(ThanksCodeRain, { props: { names: ['Alice', 'Bob'] } })
    expect(wrapper.find('[data-test="thanks-static-list"]').text()).toContain('Alice')
    expect(wrapper.find('[data-test="thanks-canvas"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('falls back to the static list when canvas is unavailable', async () => {
    vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(null)
    const wrapper = mount(ThanksCodeRain, { props: { names: ['Alice'] } })
    await flushPromises()
    expect(wrapper.find('[data-test="thanks-static-list"]').exists()).toBe(true)
    wrapper.unmount()
  })
})
