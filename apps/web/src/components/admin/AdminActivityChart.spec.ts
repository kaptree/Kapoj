import { mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import { describe, expect, it } from 'vitest'

import type { AdminStats } from '@/api/types'
import AdminActivityChart from './AdminActivityChart.vue'

const days: AdminStats['activityTrend'] = [
  { date: '2026-01-01', visits: 12, logins: 8, submissions: 40 },
  { date: '2026-01-02', visits: 15, logins: 9, submissions: 42 },
  { date: '2026-01-03', visits: 18, logins: 11, submissions: 48 },
  { date: '2026-01-04', visits: 14, logins: 10, submissions: 45 },
  { date: '2026-01-05', visits: 20, logins: 13, submissions: 52 },
  { date: '2026-01-06', visits: 22, logins: 15, submissions: 60 },
  { date: '2026-01-07', visits: 25, logins: 17, submissions: 66 },
]

describe('AdminActivityChart', () => {
  it('renders one colored curve per activity metric and today values', () => {
    const wrapper = mount(AdminActivityChart, {
      props: { days },
      global: { plugins: [PrimeVue] },
    })

    expect(wrapper.text()).toContain('近 7 天平台活动')
    expect(wrapper.text()).toContain('访问 IP')
    expect(wrapper.text()).toContain('提交')
    expect(wrapper.text()).toContain('登录')
    expect(wrapper.findAll('.admin-activity__line')).toHaveLength(3)
    expect(wrapper.find('.admin-activity__line--visits').attributes('d')).toContain('M ')
    expect(wrapper.find('.admin-activity__line--submissions').attributes('d')).toContain('C ')
    expect(wrapper.find('.admin-activity__line--logins').attributes('d')).toContain('C ')
    expect(wrapper.findAll('.admin-activity__dot')).toHaveLength(21)
    expect(wrapper.find('.admin-activity__legend').text()).toContain('25')
    expect(wrapper.find('.admin-activity__legend').text()).toContain('66')
    expect(wrapper.find('.admin-activity__legend').text()).toContain('17')
    expect(wrapper.text()).toContain('01-07')
    wrapper.unmount()
  })

  it('shows a friendly empty state when there is no trend data', () => {
    const wrapper = mount(AdminActivityChart, {
      props: { days: [] },
      global: { plugins: [PrimeVue] },
    })

    expect(wrapper.text()).toContain('暂无活动数据')
    expect(wrapper.find('.admin-activity__svg').exists()).toBe(false)
    wrapper.unmount()
  })
})
