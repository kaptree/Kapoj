import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { getSiteAbout } from '@/api/site'
import AboutView from './AboutView.vue'

vi.mock('@/api/site', () => ({
  getSite: vi.fn(),
  recordSiteVisit: vi.fn(),
  getSiteAbout: vi.fn(),
}))

async function mountAbout() {
  const wrapper = mount(AboutView, {
    global: {
      plugins: [createPinia()],
      stubs: {
        MarkdownView: {
          props: ['source'],
          template: '<div class="md-stub">{{ source }}</div>',
        },
      },
    },
  })
  await flushPromises()
  return wrapper
}

beforeEach(() => {
  vi.mocked(getSiteAbout).mockReset()
})

describe('AboutView', () => {
  it('renders five sections and anchors', async () => {
    vi.mocked(getSiteAbout).mockResolvedValue({
      about: '关于内容',
      contact: '联系内容',
      privacy: '隐私内容',
      terms: '条款内容',
      help: '帮助内容',
    })
    const wrapper = await mountAbout()

    expect(wrapper.find('[data-test="about-title"]').text()).toContain('关于平台')
    for (const key of ['about', 'contact', 'privacy', 'terms', 'help']) {
      expect(wrapper.find(`[data-test="about-section-${key}"]`).exists()).toBe(true)
    }
    expect(wrapper.find('[data-test="about-nav"]').text()).toContain('帮助文档')
    expect(wrapper.text()).toContain('关于内容')
    wrapper.unmount()
  })

  it('renders placeholders for empty sections', async () => {
    vi.mocked(getSiteAbout).mockResolvedValue({
      about: '关于',
      contact: '',
      privacy: '',
      terms: '',
      help: '',
    })
    const wrapper = await mountAbout()

    expect(wrapper.find('[data-test="about-empty-contact"]').text()).toContain('暂未完善')
    expect(wrapper.find('[data-test="about-empty-help"]').text()).toContain('暂未完善')
    wrapper.unmount()
  })
})
