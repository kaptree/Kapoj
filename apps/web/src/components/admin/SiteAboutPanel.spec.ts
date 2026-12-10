import { flushPromises, mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { updateAdminSiteAbout } from '@/api/site'
import type { SiteAdminView } from '@/api/types'
import { DEFAULT_COMPANION, DEFAULT_FOOTER, DEFAULT_HOME } from '@/stores/site'
import SiteAboutPanel from './SiteAboutPanel.vue'

const toast = vi.hoisted(() => ({ add: vi.fn() }))

vi.mock('primevue/usetoast', () => ({ useToast: () => toast }))
vi.mock('@/api/site', () => ({ updateAdminSiteAbout: vi.fn() }))

const MarkdownEditorStub = {
  props: ['modelValue'],
  emits: ['update:modelValue'],
  template:
    '<textarea :data-test="$attrs[\'data-test\']" :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
}

function siteView(overrides: Partial<SiteAdminView> = {}): SiteAdminView {
  return {
    logoUrl: '',
    faviconUrl: '',
    version: 'V1.0',
    home: DEFAULT_HOME,
    footer: { ...DEFAULT_FOOTER },
    appearance: { badgeSize: 22, coverMaxBytes: 2097152 },
    companion: { ...DEFAULT_COMPANION },
    startedAt: '2026-01-01T00:00:00Z',
    runningDays: 0,
    visitCount: 0,
    thanks: { message: '', donors: [], qrUrl: '' },
    about: { about: '', contact: '', privacy: '', terms: '', help: '' },
    ...overrides,
  }
}

function mountPanel(
  about = { about: '关于', contact: '联系', privacy: '隐私', terms: '条款', help: '帮助' },
) {
  return mount(SiteAboutPanel, {
    props: { about },
    global: { plugins: [PrimeVue], stubs: { MarkdownEditor: MarkdownEditorStub } },
  })
}

beforeEach(() => {
  toast.add.mockReset()
  vi.mocked(updateAdminSiteAbout).mockReset()
})

describe('SiteAboutPanel', () => {
  it('renders five sections and saves markdown', async () => {
    vi.mocked(updateAdminSiteAbout).mockResolvedValue(siteView())
    const wrapper = mountPanel()

    expect(wrapper.find('[data-test="about-editor-about"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="about-editor-contact"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="about-editor-privacy"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="about-editor-terms"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="about-editor-help"]').exists()).toBe(true)

    await wrapper.find('[data-test="about-editor-help"]').setValue('新的帮助')
    await wrapper.find('form[data-test="about-form"]').trigger('submit')
    await flushPromises()

    expect(updateAdminSiteAbout).toHaveBeenCalledWith(expect.objectContaining({ help: '新的帮助' }))
    expect(wrapper.emitted('updated')).toBeTruthy()
    expect(wrapper.text()).toContain('清空全部内容并保存，将恢复默认内容')
    wrapper.unmount()
  })

  it('rejects sections over 20000 characters', async () => {
    const wrapper = mountPanel({ about: '', contact: '', privacy: '', terms: '', help: '' })

    await wrapper.find('[data-test="about-editor-about"]').setValue('长'.repeat(20001))
    await wrapper.find('form[data-test="about-form"]').trigger('submit')

    expect(updateAdminSiteAbout).not.toHaveBeenCalled()
    expect(wrapper.find('[data-test="about-error"]').text()).toContain('20000')
    wrapper.unmount()
  })
})
