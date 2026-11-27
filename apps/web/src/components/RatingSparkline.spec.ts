import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import RatingSparkline from './RatingSparkline.vue'

describe('RatingSparkline', () => {
  it('renders a chronological accessible polyline', () => {
    const wrapper = mount(RatingSparkline, {
      props: { values: [1400, 1600], label: '测试曲线' },
    })

    const svg = wrapper.find('svg.rating-chart')
    expect(svg.exists()).toBe(true)
    expect(svg.attributes('viewBox')).toBe('0 0 320 80')
    expect(svg.attributes('role')).toBe('img')
    expect(svg.attributes('aria-label')).toBe('测试曲线')
    expect(wrapper.find('title').text()).toBe('测试曲线')

    const points = wrapper.find('polyline').attributes('points')!.trim().split(/\s+/)
    expect(points).toHaveLength(2)
    expect(Number(points[0]!.split(',')[0])).toBeLessThan(Number(points[1]!.split(',')[0]))
    expect(Number(points[0]!.split(',')[1])).toBeGreaterThan(Number(points[1]!.split(',')[1]))
    expect(wrapper.findAll('circle')).toHaveLength(2)
  })

  it('does not render for fewer than two values', () => {
    const wrapper = mount(RatingSparkline, {
      props: { values: [1500], label: '测试曲线' },
    })

    expect(wrapper.find('svg').exists()).toBe(false)
  })

  it('handles equal ratings without NaN', () => {
    const wrapper = mount(RatingSparkline, {
      props: { values: [1500, 1500], label: '测试曲线' },
    })

    const points = wrapper.find('polyline').attributes('points')
    expect(points).not.toContain('NaN')
    expect(points).toBe('10.00,40.00 310.00,40.00')
  })
})
