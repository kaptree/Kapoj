import { flushPromises, mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import { createMemoryHistory, createRouter } from 'vue-router'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { getAdminStats } from '@/api/admin'
import type { AdminAuditItem, AdminStats } from '@/api/types'
import { PERM } from '@/permissions'
import AdminDashboardView from './AdminDashboardView.vue'

const auth = vi.hoisted(() => ({
  can: vi.fn<(code: string) => boolean>(() => false),
  canAny: vi.fn(() => false),
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => auth,
}))

vi.mock('@/api/admin', () => ({
  getAdminStats: vi.fn(),
  getAdminSystem: vi.fn(),
}))

const routes = [
  { path: '/admin', component: { template: '<div />' } },
  { path: '/admin/gamification', component: { template: '<div />' } },
  { path: '/admin/users', component: { template: '<div />' } },
  { path: '/admin/roles', component: { template: '<div />' } },
  { path: '/admin/audit', component: { template: '<div />' } },
  { path: '/problems', component: { template: '<div />' } },
  { path: '/contests', component: { template: '<div />' } },
]

function audit(overrides: Partial<AdminAuditItem> = {}): AdminAuditItem {
  return {
    id: 1,
    actorId: 2,
    action: 'user.ban',
    targetType: 'user',
    targetId: 3,
    summary: '封禁用户 alice',
    ip: '127.0.0.1',
    userAgent: 'vitest',
    createdAt: '2026-01-01T00:00:00Z',
    ...overrides,
  }
}

function stats(overrides: Partial<AdminStats> = {}): AdminStats {
  return {
    users: 100,
    activeUsers: 80,
    bannedUsers: 5,
    problems: 42,
    publicProblems: 30,
    contests: 7,
    submissions: 1200,
    todaySubmissions: 55,
    roles: 6,
    activityTrend: [
      { date: '2026-01-01', visits: 12, logins: 8, submissions: 40 },
      { date: '2026-01-02', visits: 15, logins: 9, submissions: 42 },
      { date: '2026-01-03', visits: 18, logins: 11, submissions: 48 },
      { date: '2026-01-04', visits: 14, logins: 10, submissions: 45 },
      { date: '2026-01-05', visits: 20, logins: 13, submissions: 52 },
      { date: '2026-01-06', visits: 22, logins: 15, submissions: 60 },
      { date: '2026-01-07', visits: 25, logins: 17, submissions: 66 },
    ],
    topIps: [
      { ip: '114.114.114.114', province: '江苏省', visits: 18 },
      { ip: '223.5.5.5', province: '浙江省', visits: 12 },
    ],
    topProvinces: [
      { province: '江苏省', visits: 18, ipCount: 1 },
      { province: '浙江省', visits: 12, ipCount: 1 },
    ],
    recentAudit: [],
    ...overrides,
  }
}

async function mountPage() {
  const router = createRouter({ history: createMemoryHistory(), routes })
  await router.push('/admin')
  await router.isReady()
  const wrapper = mount(AdminDashboardView, {
    global: {
      plugins: [router, PrimeVue],
      stubs: { AdminSystemStatus: true },
    },
  })
  await flushPromises()
  return wrapper
}

beforeEach(() => {
  auth.can.mockReset()
  auth.can.mockImplementation(() => false)
  auth.canAny.mockReset()
  auth.canAny.mockReturnValue(false)
  vi.mocked(getAdminStats).mockReset()
})

describe('AdminDashboardView', () => {
  it('loads stats and recent audit when both permissions are present', async () => {
    auth.can.mockImplementation((code) =>
      [PERM.admin.dashboard.view, PERM.admin.audit.view].some((p) => p === code),
    )
    vi.mocked(getAdminStats).mockResolvedValue(stats({ recentAudit: [audit()] }))
    const wrapper = await mountPage()

    expect(getAdminStats).toHaveBeenCalledTimes(1)
    expect(wrapper.text()).toContain('用户')
    expect(wrapper.text()).toContain('100')
    expect(wrapper.text()).toContain('活跃 80')
    expect(wrapper.text()).toContain('封禁 5')
    expect(wrapper.text()).toContain('题目')
    expect(wrapper.text()).toContain('42')
    expect(wrapper.text()).toContain('公开 30')
    expect(wrapper.text()).toContain('比赛')
    expect(wrapper.text()).toContain('7')
    expect(wrapper.text()).toContain('提交')
    expect(wrapper.text()).toContain('1200')
    expect(wrapper.text()).toContain('今日 55')
    expect(wrapper.text()).toContain('角色')
    expect(wrapper.text()).toContain('6')
    expect(wrapper.text()).toContain('最近审计')
    expect(wrapper.text()).toContain('封禁用户 alice')
    expect(wrapper.find('[data-test="admin-activity"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('近 7 天平台活动')
    expect(wrapper.text()).toContain('访问 IP')
    expect(wrapper.text()).toContain('今日')
    expect(wrapper.find('[data-test="admin-visitor-top"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('访问 IP Top')
    expect(wrapper.text()).toContain('IP 归属省 Top')
    expect(wrapper.text()).toContain('114.114.114.114')
    expect(wrapper.text()).toContain('江苏省')
    expect(wrapper.find('admin-system-status-stub').exists()).toBe(true)
    const html = wrapper.html()
    expect(html.indexOf('data-test="admin-activity"')).toBeLessThan(
      html.indexOf('data-test="admin-visitor-top"'),
    )
    expect(html.indexOf('data-test="admin-visitor-top"')).toBeLessThan(
      html.indexOf('admin-system-status-stub'),
    )
  })

  it('without dashboard permission shows quick links and does not call stats', async () => {
    auth.can.mockImplementation(() => false)
    auth.canAny.mockReturnValue(true)
    const wrapper = await mountPage()

    expect(getAdminStats).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('管理后台')
    expect(wrapper.text()).toContain('游戏化管理')
    expect(wrapper.text()).toContain('题库管理')
    expect(wrapper.text()).toContain('比赛管理')
    expect(wrapper.find('a[href="/admin/gamification"]').exists()).toBe(true)
    expect(wrapper.find('a[href="/problems"]').exists()).toBe(true)
    expect(wrapper.find('a[href="/contests"]').exists()).toBe(true)
    expect(wrapper.find('admin-system-status-stub').exists()).toBe(false)
  })

  it('hides recent audit without the audit permission', async () => {
    auth.can.mockImplementation((code) => code === PERM.admin.dashboard.view)
    vi.mocked(getAdminStats).mockResolvedValue(stats({ recentAudit: [audit()] }))
    const wrapper = await mountPage()

    expect(getAdminStats).toHaveBeenCalledTimes(1)
    expect(wrapper.text()).toContain('用户')
    expect(wrapper.text()).not.toContain('最近审计')
    expect(wrapper.text()).not.toContain('封禁用户 alice')
  })

  it('shows the users quick link only with user.read', async () => {
    auth.can.mockImplementation((code) => code === PERM.user.read)
    auth.canAny.mockReturnValue(false)
    const wrapper = await mountPage()

    expect(getAdminStats).not.toHaveBeenCalled()
    expect(wrapper.find('a[href="/admin/users"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('用户管理')
    expect(wrapper.text()).not.toContain('游戏化管理')
  })

  it('shows the roles quick link only with role.read', async () => {
    auth.can.mockImplementation((code) => code === PERM.role.read)
    auth.canAny.mockReturnValue(false)
    const wrapper = await mountPage()

    expect(getAdminStats).not.toHaveBeenCalled()
    expect(wrapper.find('a[href="/admin/roles"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('角色权限')
    expect(wrapper.text()).not.toContain('用户管理')
  })

  it('shows the audit quick link only with admin.audit.view', async () => {
    auth.can.mockImplementation((code) => code === PERM.admin.audit.view)
    auth.canAny.mockReturnValue(false)
    const wrapper = await mountPage()

    expect(getAdminStats).not.toHaveBeenCalled()
    expect(wrapper.find('a[href="/admin/audit"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('审计日志')
  })

  it('shows the management entry row to dashboard viewers', async () => {
    auth.can.mockImplementation((code) =>
      [PERM.admin.dashboard.view, PERM.user.read, PERM.role.read].some((p) => p === code),
    )
    auth.canAny.mockReturnValue(false)
    vi.mocked(getAdminStats).mockResolvedValue(stats())
    const wrapper = await mountPage()

    expect(getAdminStats).toHaveBeenCalledTimes(1)
    expect(wrapper.text()).toContain('管理快捷入口')
    expect(wrapper.find('a[href="/admin/users"]').exists()).toBe(true)
    expect(wrapper.find('a[href="/admin/roles"]').exists()).toBe(true)
  })

  it('renders content shortcuts for dashboard viewers too', async () => {
    auth.can.mockImplementation((code) => code === PERM.admin.dashboard.view)
    auth.canAny.mockReturnValue(true)
    vi.mocked(getAdminStats).mockResolvedValue(stats())
    const wrapper = await mountPage()

    expect(getAdminStats).toHaveBeenCalledTimes(1)
    expect(wrapper.text()).toContain('游戏化管理')
    expect(wrapper.text()).toContain('题库管理')
    expect(wrapper.text()).toContain('比赛管理')
    expect(wrapper.find('a[href="/admin/gamification"]').exists()).toBe(true)
    expect(wrapper.find('a[href="/problems"]').exists()).toBe(true)
    expect(wrapper.find('a[href="/contests"]').exists()).toBe(true)
  })

  it('does not show 暂无可用入口 while management shortcuts exist', async () => {
    auth.can.mockImplementation((code) => code === PERM.user.read)
    auth.canAny.mockReturnValue(false)
    const wrapper = await mountPage()

    expect(wrapper.text()).toContain('用户管理')
    expect(wrapper.text()).not.toContain('暂无可用入口')
  })

  it('shows 暂无可用入口 when neither management nor content shortcuts exist', async () => {
    auth.can.mockImplementation((code) => code === PERM.system.settings.manage)
    auth.canAny.mockReturnValue(false)
    const wrapper = await mountPage()

    expect(wrapper.text()).toContain('暂无可用入口')
    expect(wrapper.text()).not.toContain('用户管理')
    expect(wrapper.text()).not.toContain('游戏化管理')
  })
})
