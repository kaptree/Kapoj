import { mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import Paginator from 'primevue/paginator'
import { describe, expect, it } from 'vitest'

import AppPaginator from './AppPaginator.vue'

function mountPaginator(props: Record<string, unknown> = {}) {
  return mount(AppPaginator, {
    props: { first: 0, rows: 20, totalRecords: 45, ...props },
    global: { plugins: [PrimeVue] },
  })
}

describe('AppPaginator', () => {
  it('shows the total page count and a jump input', () => {
    const wrapper = mountPaginator()

    expect(wrapper.text()).toContain('第 1/3 页')
    expect(wrapper.text()).toContain('共 45 条')
    expect(wrapper.find('.p-paginator-jtp-input').exists()).toBe(true)
    expect(wrapper.find('.p-paginator-first').exists()).toBe(true)
    expect(wrapper.find('.p-paginator-last').exists()).toBe(true)
  })

  it('forwards the PrimeVue page event', () => {
    const wrapper = mountPaginator()

    wrapper.findComponent(Paginator).vm.$emit('page', { page: 1, first: 20, rows: 20 })

    expect(wrapper.emitted('page')).toEqual([[{ page: 1, first: 20, rows: 20 }]])
  })

  it('updates the reported current page from first and rows', () => {
    const wrapper = mountPaginator({ first: 40 })

    expect(wrapper.text()).toContain('第 3/3 页')
  })
})
