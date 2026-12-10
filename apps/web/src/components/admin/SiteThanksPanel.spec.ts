import { flushPromises, mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { deleteAdminSiteThanksQR, updateAdminSiteThanks, uploadAdminSiteThanksQR } from '@/api/site'
import type { SiteAdminView } from '@/api/types'
import { DEFAULT_COMPANION, DEFAULT_FOOTER, DEFAULT_HOME } from '@/stores/site'
import SiteThanksPanel from './SiteThanksPanel.vue'

const toast = vi.hoisted(() => ({ add: vi.fn() }))
const confirm = vi.hoisted(() => ({ require: vi.fn() }))

vi.mock('primevue/usetoast', () => ({ useToast: () => toast }))
vi.mock('primevue/useconfirm', () => ({ useConfirm: () => confirm }))
vi.mock('@/api/site', () => ({
  updateAdminSiteThanks: vi.fn(),
  uploadAdminSiteThanksQR: vi.fn(),
  deleteAdminSiteThanksQR: vi.fn(),
}))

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

function mountPanel(qrUrl = '') {
  return mount(SiteThanksPanel, {
    props: { thanks: { message: '感谢', donors: ['Alice'], qrUrl } },
    global: { plugins: [PrimeVue] },
  })
}

beforeEach(() => {
  toast.add.mockReset()
  confirm.require.mockReset()
  vi.mocked(updateAdminSiteThanks).mockReset()
  vi.mocked(uploadAdminSiteThanksQR).mockReset()
  vi.mocked(deleteAdminSiteThanksQR).mockReset()
})

describe('SiteThanksPanel', () => {
  it('parses, dedupes and saves donors', async () => {
    vi.mocked(updateAdminSiteThanks).mockResolvedValue(siteView())
    const wrapper = mountPanel()

    await wrapper.find('[data-test="thanks-message"]').setValue(' 感谢大家 ')
    await wrapper.find('[data-test="thanks-donors"]').setValue(' Alice \n\n Bob \nAlice ')
    await wrapper.find('form[data-test="thanks-form"]').trigger('submit')
    await flushPromises()

    expect(updateAdminSiteThanks).toHaveBeenCalledWith({
      message: '感谢大家',
      donors: ['Alice', 'Bob'],
    })
    expect(wrapper.emitted('updated')).toBeTruthy()
    expect(wrapper.text()).toContain('清空全部内容并保存，将恢复默认内容')
    wrapper.unmount()
  })

  it('rejects too many donors and too-long names', async () => {
    const wrapper = mountPanel()
    const many = Array.from({ length: 201 }, (_, i) => `user${i}`).join('\n')
    await wrapper.find('[data-test="thanks-donors"]').setValue(many)
    await wrapper.find('form[data-test="thanks-form"]').trigger('submit')
    expect(updateAdminSiteThanks).not.toHaveBeenCalled()
    expect(wrapper.find('[data-test="thanks-error"]').text()).toContain('200')

    await wrapper.find('[data-test="thanks-donors"]').setValue('名'.repeat(31))
    await wrapper.find('form[data-test="thanks-form"]').trigger('submit')
    expect(wrapper.find('[data-test="thanks-error"]').text()).toContain('30')
    wrapper.unmount()
  })

  it('uploads and removes the QR image', async () => {
    vi.mocked(uploadAdminSiteThanksQR).mockResolvedValue(
      siteView({ thanks: { message: '', donors: [], qrUrl: '/api/site/thanks-qr?v=2' } }),
    )
    const wrapper = mountPanel()
    const file = new File(['x'], 'qr.png', { type: 'image/png' })
    const input = wrapper.find('input[data-test="thanks-qr-file"]')
    Object.defineProperty(input.element, 'files', { configurable: true, value: [file] })
    await input.trigger('change')
    await flushPromises()
    expect(uploadAdminSiteThanksQR).toHaveBeenCalledWith(file)
    expect(wrapper.find('[data-test="thanks-qr-preview"]').attributes('src')).toBe(
      '/api/site/thanks-qr?v=2',
    )

    vi.mocked(deleteAdminSiteThanksQR).mockResolvedValue(siteView())
    await wrapper.find('[data-test="thanks-qr-remove"]').trigger('click')
    confirm.require.mock.calls[0][0].accept()
    await flushPromises()
    expect(deleteAdminSiteThanksQR).toHaveBeenCalled()
    expect(wrapper.find('[data-test="thanks-qr-preview"]').exists()).toBe(false)
    wrapper.unmount()
  })
})
