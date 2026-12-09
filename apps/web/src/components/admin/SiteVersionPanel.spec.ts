import { flushPromises, mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { updateAdminSiteVersion } from '@/api/site'
import type { SiteAdminView } from '@/api/types'
import { DEFAULT_COMPANION, DEFAULT_FOOTER, DEFAULT_HOME } from '@/stores/site'
import SiteVersionPanel from './SiteVersionPanel.vue'

const toast = vi.hoisted(() => ({ add: vi.fn() }))

vi.mock('primevue/usetoast', () => ({ useToast: () => toast }))
vi.mock('@/api/site', () => ({ updateAdminSiteVersion: vi.fn() }))

function siteView(overrides: Partial<SiteAdminView> = {}): SiteAdminView {
  return {
    logoUrl: '',
    faviconUrl: '',
    version: 'V1.0',
    home: DEFAULT_HOME,
    footer: { ...DEFAULT_FOOTER },
    appearance: { badgeSize: 22 },
    companion: { ...DEFAULT_COMPANION },
    startedAt: '2026-01-01T00:00:00Z',
    runningDays: 0,
    visitCount: 0,
    thanks: { message: '', donors: [], qrUrl: '' },
    about: { about: '', contact: '', privacy: '', terms: '', help: '' },
    ...overrides,
  }
}

function mountPanel(version = 'V1.0') {
  return mount(SiteVersionPanel, {
    props: { version },
    global: { plugins: [PrimeVue] },
  })
}

beforeEach(() => {
  toast.add.mockReset()
  vi.mocked(updateAdminSiteVersion).mockReset()
})

describe('SiteVersionPanel', () => {
  it('validates and saves the version', async () => {
    vi.mocked(updateAdminSiteVersion).mockResolvedValue(siteView({ version: 'V1.1' }))
    const wrapper = mountPanel()

    await wrapper.find('[data-test="version-input"]').setValue('1.0')
    await wrapper.find('form[data-test="version-form"]').trigger('submit')
    await flushPromises()

    expect(updateAdminSiteVersion).not.toHaveBeenCalled()
    expect(wrapper.find('[data-test="version-error"]').text()).toContain('V主版本.次版本')

    await wrapper.find('[data-test="version-input"]').setValue('v1.1')
    await wrapper.find('form[data-test="version-form"]').trigger('submit')
    await flushPromises()

    expect(updateAdminSiteVersion).toHaveBeenCalledWith({ version: 'V1.1' })
    expect(wrapper.emitted('updated')?.[0]?.[0]).toMatchObject({ version: 'V1.1' })
    expect(toast.add).toHaveBeenCalledWith(expect.objectContaining({ severity: 'success' }))
    wrapper.unmount()
  })

  it('bumps minor and major versions', async () => {
    const wrapper = mountPanel('V1.9')

    await wrapper.find('[data-test="version-bump-minor"]').trigger('click')
    expect((wrapper.find('[data-test="version-input"]').element as HTMLInputElement).value).toBe(
      'V1.10',
    )

    await wrapper.find('[data-test="version-bump-major"]').trigger('click')
    expect((wrapper.find('[data-test="version-input"]').element as HTMLInputElement).value).toBe(
      'V2.0',
    )
    wrapper.unmount()
  })

  it('does not populate a bumped version outside the 1-3 digit limit', async () => {
    const wrapper = mountPanel('V1.999')

    await wrapper.find('[data-test="version-bump-minor"]').trigger('click')
    expect((wrapper.find('[data-test="version-input"]').element as HTMLInputElement).value).toBe(
      'V1.999',
    )
    expect(wrapper.find('[data-test="version-error"]').text()).toContain('V主版本.次版本')

    await wrapper.find('[data-test="version-input"]').setValue('V999.2')
    await wrapper.find('[data-test="version-bump-major"]').trigger('click')
    expect((wrapper.find('[data-test="version-input"]').element as HTMLInputElement).value).toBe(
      'V999.2',
    )
    expect(wrapper.find('[data-test="version-error"]').text()).toContain('V主版本.次版本')
    wrapper.unmount()
  })
})
