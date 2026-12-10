import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'

import type { SiteFooterView, SitePublicView } from '@/api/types'
import { DEFAULT_COMPANION, DEFAULT_FOOTER, DEFAULT_HOME, useSiteStore } from '@/stores/site'
import SiteFooter from './SiteFooter.vue'

const siteApi = vi.hoisted(() => ({
  getSite: vi.fn(),
  recordSiteVisit: vi.fn(),
}))

vi.mock('@/api/site', () => siteApi)

function siteView(overrides: {
  footer?: Partial<SiteFooterView>
  runningDays?: number
  visitCount?: number
  version?: string
}): SitePublicView {
  return {
    logoUrl: '',
    faviconUrl: '',
    version: overrides.version ?? 'V1.0',
    home: DEFAULT_HOME,
    footer: { ...DEFAULT_FOOTER, ...overrides.footer },
    appearance: { badgeSize: 22, coverMaxBytes: 2097152 },
    companion: { ...DEFAULT_COMPANION },
    startedAt: '2026-01-01T00:00:00Z',
    runningDays: overrides.runningDays ?? 0,
    visitCount: overrides.visitCount ?? 0,
  }
}

async function mountFooter(overrides: Parameters<typeof siteView>[0] = {}) {
  const pinia = createPinia()
  setActivePinia(pinia)
  siteApi.getSite.mockResolvedValue(siteView(overrides))
  const store = useSiteStore()
  await store.ensureLoaded()
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', component: { template: '<div />' } },
      { path: '/about', component: { template: '<div />' } },
      { path: '/thanks', component: { template: '<div />' } },
    ],
  })
  await router.push('/')
  await router.isReady()
  return mount(SiteFooter, { global: { plugins: [pinia, router] } })
}

describe('SiteFooter', () => {
  beforeEach(() => {
    siteApi.getSite.mockReset()
    siteApi.recordSiteVisit.mockReset()
  })

  it('renders two rows: run status and four footer items', async () => {
    const wrapper = await mountFooter({ runningDays: 123, visitCount: 1234, version: 'V1.2' })

    const status = wrapper.find('[data-test="footer-status"]')
    expect(status.text()).toContain('运行中')
    expect(status.text()).toContain('本站已运行 123 天')
    expect(status.text()).toContain('总访问量 1,234')

    const links = wrapper.find('[data-test="footer-links"]')
    const children = links.element.children
    expect(children).toHaveLength(4)

    expect(links.find('[data-test="footer-link-thanks"]').text()).toBe('致谢名单')
    expect(links.find('[data-test="footer-link-thanks"]').attributes('href')).toBe('/thanks')
    expect(links.find('[data-test="footer-link-about"]').text()).toBe('关于平台')
    expect(links.find('[data-test="footer-link-about"]').attributes('href')).toBe('/about')
    expect(links.find('[data-test="footer-version"]').text()).toBe('V1.2')

    const github = links.find('[data-test="footer-github"]')
    expect(github.attributes('href')).toBe('https://github.com/kaptree/Kapoj')
    expect(github.attributes('target')).toBe('_blank')
    expect(github.attributes('rel')).toContain('noopener')
  })

  it('does not bring back the old brand block or three link groups', async () => {
    const wrapper = await mountFooter()

    expect(wrapper.find('.site-footer__brand').exists()).toBe(false)
    expect(wrapper.find('.site-footer__col').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('帮助文档')
    expect(wrapper.text()).not.toContain('隐私政策')
    expect(wrapper.text()).not.toContain('服务条款')
  })

  it('renders copyright, filing links and custom footer text', async () => {
    const wrapper = await mountFooter({
      footer: {
        icpNumber: '京ICP备12345678号',
        policeNumber: '京公网安备11010102000001号',
        policeUrl: 'https://beian.mps.gov.cn/#/query',
        copyright: '© 2026 kapOJ',
        text: '联系邮箱：hi@example.com\n工作日 9:00-18:00',
      },
    })

    const legal = wrapper.find('[data-test="footer-legal"]')
    expect(legal.text()).toContain('© 2026 kapOJ')
    expect(legal.text()).toContain('京ICP备12345678号')
    expect(legal.text()).toContain('京公网安备11010102000001号')
    expect(wrapper.find('a.site-footer__icp').attributes('href')).toBe('https://beian.miit.gov.cn/')
    expect(wrapper.find('a.site-footer__police').attributes('href')).toBe(
      'https://beian.mps.gov.cn/#/query',
    )
    expect(wrapper.find('.site-footer__text').text()).toContain('联系邮箱：hi@example.com')
    expect(wrapper.find('.site-footer__text').text()).toContain('工作日 9:00-18:00')
  })

  it('renders a police number without a URL as plain text', async () => {
    const wrapper = await mountFooter({
      footer: { policeNumber: '京公网安备11010102000001号', policeUrl: '' },
    })

    expect(wrapper.find('a.site-footer__police').exists()).toBe(false)
    expect(wrapper.text()).toContain('京公网安备11010102000001号')
  })

  it('hides the legal row when copyright, filings and text are empty', async () => {
    const wrapper = await mountFooter({
      footer: { copyright: '', icpNumber: '', policeNumber: '', policeUrl: '', text: '' },
    })

    expect(wrapper.find('[data-test="footer-legal"]').exists()).toBe(false)
  })

  it('hides the visit count when showVisits is false', async () => {
    const wrapper = await mountFooter({
      footer: { showVisits: false },
      runningDays: 12,
      visitCount: 9876,
    })

    expect(wrapper.text()).toContain('本站已运行 12 天')
    expect(wrapper.text()).not.toContain('总访问量')
    expect(wrapper.text()).not.toContain('9,876')
  })
})
