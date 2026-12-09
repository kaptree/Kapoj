import { mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { ADMIN_ACCESS_PERMISSIONS, GUEST_PERM } from '@/permissions'
import AppNav from './AppNav.vue'

const auth = vi.hoisted(() => ({
  isLoggedIn: false,
  canAny: vi.fn(() => false),
}))

const guest = vi.hoisted(() => ({
  permissions: [] as string[],
  loaded: false,
  ensureLoaded: vi.fn(),
  can: vi.fn<(code: string) => boolean>(() => false),
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => auth,
}))

vi.mock('@/stores/guest', () => ({
  useGuestStore: () => guest,
}))

const routes = [
  { path: '/', component: { template: '<div />' } },
  { path: '/problems', component: { template: '<div />' } },
  { path: '/problems/:id', component: { template: '<div />' } },
  { path: '/learning-paths', component: { template: '<div />' } },
  { path: '/leaderboard', component: { template: '<div />' } },
  { path: '/agents', component: { template: '<div />' } },
  { path: '/achievements', component: { template: '<div />' } },
  { path: '/tasks', component: { template: '<div />' } },
  { path: '/shop/badges', component: { template: '<div />' } },
  { path: '/shop/titles', component: { template: '<div />' } },
  { path: '/appearance', component: { template: '<div />' } },
  { path: '/admin', component: { template: '<div />' } },
]

async function mountNav(path = '/', props: Record<string, unknown> = {}) {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push(path)
  await router.isReady()
  return mount(AppNav, { props, global: { plugins: [router] } })
}

beforeEach(() => {
  auth.isLoggedIn = false
  auth.canAny.mockReset()
  auth.canAny.mockReturnValue(false)
  guest.permissions = []
  guest.loaded = false
  guest.can.mockReset()
  guest.can.mockReturnValue(false)
})

describe('AppNav', () => {
  it('renders only the core group for guests by default', async () => {
    const wrapper = await mountNav()

    for (const label of ['首页', '题库', '测评记录', '比赛', '学习路线', '排行榜']) {
      expect(wrapper.text()).toContain(label)
    }
    expect(wrapper.text()).not.toContain('成长')
    expect(wrapper.find('a[href="/achievements"]').exists()).toBe(false)
    expect(wrapper.find('nav').attributes('aria-label')).toBe('主导航')
  })

  it('supports icon-only mode with accessible link labels', async () => {
    const wrapper = await mountNav('/', { collapsed: true })

    expect(wrapper.find('nav').classes()).toContain('app-nav--collapsed')
    const problems = wrapper.find('a[href="/problems"]')
    expect(problems.attributes('title')).toBe('题库')
    expect(problems.attributes('aria-label')).toBe('题库')
  })

  it('does not add tooltips in expanded mode', async () => {
    const wrapper = await mountNav()

    const problems = wrapper.find('a[href="/problems"]')
    expect(problems.attributes('title')).toBeUndefined()
    expect(problems.attributes('aria-label')).toBeUndefined()
  })

  it('shows the growth group without appearance for guests with guest.growth.view', async () => {
    guest.can.mockReturnValue(true)
    const wrapper = await mountNav()

    expect(wrapper.text()).toContain('成长')
    expect(wrapper.find('a[href="/achievements"]').exists()).toBe(true)
    expect(wrapper.find('a[href="/tasks"]').exists()).toBe(true)
    expect(wrapper.find('a[href="/shop/badges"]').exists()).toBe(true)
    expect(wrapper.find('a[href="/shop/titles"]').exists()).toBe(true)
    expect(wrapper.find('a[href="/appearance"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('管理后台')
    expect(guest.can).toHaveBeenCalledWith(GUEST_PERM.growth)
  })

  it('keeps the full growth group for logged-in users', async () => {
    auth.isLoggedIn = true
    const wrapper = await mountNav()

    expect(wrapper.text()).toContain('成长')
    expect(wrapper.find('a[href="/achievements"]').exists()).toBe(true)
    expect(wrapper.find('a[href="/appearance"]').exists()).toBe(true)
    expect(wrapper.text()).not.toContain('管理后台')
  })

  it('links the learning path entry for both guests and logged-in users', async () => {
    let wrapper = await mountNav()
    const guestLink = wrapper.find('a[href="/learning-paths"]')
    expect(guestLink.exists()).toBe(true)
    expect(guestLink.text()).toContain('学习路线')

    auth.isLoggedIn = true
    wrapper = await mountNav()
    const loggedInLink = wrapper.find('a[href="/learning-paths"]')
    expect(loggedInLink.exists()).toBe(true)
    expect(loggedInLink.text()).toContain('学习路线')
  })

  it('shows 管理后台 for any admin permission, not for normal users', async () => {
    auth.isLoggedIn = true
    let wrapper = await mountNav()
    expect(wrapper.text()).not.toContain('管理后台')

    auth.canAny.mockReturnValue(true)
    wrapper = await mountNav()
    expect(wrapper.text()).toContain('管理后台')
    expect(auth.canAny).toHaveBeenCalledWith(ADMIN_ACCESS_PERMISSIONS)
  })

  it('keeps the admin entry in its own group for visual separation', async () => {
    auth.isLoggedIn = true
    auth.canAny.mockReturnValue(true)
    const wrapper = await mountNav()

    const groups = wrapper.findAll('.app-nav__group')
    const adminGroup = groups[groups.length - 1]
    expect(adminGroup.classes()).toContain('app-nav__group--admin')
    expect(adminGroup.text()).toContain('管理')
    expect(adminGroup.find('a[href="/admin"]').exists()).toBe(true)
  })

  it('links the leaderboard now that it is available', async () => {
    const wrapper = await mountNav()
    const leaderboard = wrapper.find('a[href="/leaderboard"]')

    expect(leaderboard.exists()).toBe(true)
    expect(leaderboard.text()).toContain('排行榜')
    expect(leaderboard.attributes('aria-disabled')).toBeUndefined()
  })

  it('links the Agents leaderboard right after the ranking board', async () => {
    const wrapper = await mountNav()
    const coreItems = wrapper.find('.app-nav__group').findAll('.app-nav__item')
    const keys = coreItems.map((item) => item.attributes('data-nav'))

    expect(keys.indexOf('agents')).toBe(keys.indexOf('leaderboard') + 1)

    const agents = wrapper.find('a[href="/agents"]')
    expect(agents.exists()).toBe(true)
    expect(agents.text()).toContain('Agent 榜单')
    expect(agents.attributes('aria-disabled')).toBeUndefined()
  })

  it('marks prefix routes active and sets aria-current', async () => {
    const wrapper = await mountNav('/problems/42')
    const link = wrapper.find('a[href="/problems"]')

    expect(link.classes()).toContain('is-active')
    expect(link.attributes('aria-current')).toBe('page')
  })
})
