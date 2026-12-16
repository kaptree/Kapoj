import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import ContestStatusTag from './ContestStatusTag.vue'

describe('ContestStatusTag', () => {
  it.each([
    ['upcoming', '即将开始'],
    ['running', '进行中'],
    ['ended', '已结束'],
  ] as const)('renders %s with the normalized label', (status, label) => {
    const wrapper = mount(ContestStatusTag, { props: { status } })
    expect(wrapper.text()).toBe(label)
    expect(wrapper.classes()).toContain(`contest-status-tag--${status}`)
    wrapper.unmount()
  })
})
