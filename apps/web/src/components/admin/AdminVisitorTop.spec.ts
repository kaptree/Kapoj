import { mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import { describe, expect, it } from 'vitest'

import type { AdminStats } from '@/api/types'
import AdminVisitorTop from './AdminVisitorTop.vue'

const ips: AdminStats['topIps'] = [
  { ip: '114.114.114.114', province: '江苏省', visits: 18 },
  { ip: '8.8.8.8', province: '海外/其他', visits: 9 },
]
const provinces: AdminStats['topProvinces'] = [
  { province: '江苏省', visits: 18, ipCount: 1 },
  { province: '浙江省', visits: 12, ipCount: 2 },
]

describe('AdminVisitorTop', () => {
  it('renders the IP top and province top cards with real rows', () => {
    const wrapper = mount(AdminVisitorTop, {
      props: { ips, provinces },
      global: { plugins: [PrimeVue] },
    })

    expect(wrapper.find('[data-test="admin-top-ips"]').text()).toContain('访问 IP Top')
    expect(wrapper.find('[data-test="admin-top-ips"]').text()).toContain('114.114.114.114')
    expect(wrapper.find('[data-test="admin-top-ips"]').text()).toContain('江苏省')
    expect(wrapper.find('[data-test="admin-top-ips"]').text()).toContain('18')
    expect(wrapper.find('[data-test="admin-top-ips"]').text()).toContain('海外/其他')
    expect(wrapper.findAll('[data-test="admin-top-ips"] .visitor-item')).toHaveLength(2)

    expect(wrapper.find('[data-test="admin-top-provinces"]').text()).toContain('IP 归属省 Top')
    expect(wrapper.find('[data-test="admin-top-provinces"]').text()).toContain('浙江省')
    expect(wrapper.find('[data-test="admin-top-provinces"]').text()).toContain('2 个 IP')
    expect(wrapper.find('[data-test="admin-top-provinces"]').text()).toContain('12')
    wrapper.unmount()
  })

  it('shows compact empty states when there is no visitor data', () => {
    const wrapper = mount(AdminVisitorTop, {
      props: { ips: [], provinces: [] },
      global: { plugins: [PrimeVue] },
    })

    expect(wrapper.findAll('.visitor-empty')).toHaveLength(2)
    expect(wrapper.text()).toContain('暂无访问 IP 数据')
    expect(wrapper.text()).toContain('暂无归属省数据')
    wrapper.unmount()
  })
})
