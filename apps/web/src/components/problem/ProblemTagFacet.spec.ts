import { mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import { describe, expect, it } from 'vitest'

import ProblemTagFacet from './ProblemTagFacet.vue'

const tags = [
  { tag: 'dp', count: 12 },
  { tag: 'graph', count: 8 },
  { tag: 'math', count: 3 },
]

function mountFacet(selected: string[] = [], items = tags) {
  return mount(ProblemTagFacet, {
    props: { tags: items, selected },
    global: { plugins: [PrimeVue] },
  })
}

describe('ProblemTagFacet', () => {
  it('lists tags with counts and marks the selected ones', () => {
    const wrapper = mountFacet(['graph'])
    const options = wrapper.findAll('.tag-facet__option')
    expect(options.map((o) => o.text())).toEqual(['dp12', 'graph8', 'math3'])
    expect(wrapper.find('[data-test="tag-option-graph"]').attributes('aria-pressed')).toBe('true')
    expect(wrapper.find('[data-test="tag-option-dp"]').attributes('aria-pressed')).toBe('false')
  })

  it('adds a tag when an unselected option is clicked', async () => {
    const wrapper = mountFacet(['graph'])
    await wrapper.find('[data-test="tag-option-dp"]').trigger('click')
    expect(wrapper.emitted('update:selected')?.at(-1)).toEqual([['graph', 'dp']])
  })

  it('removes a tag when a selected option is clicked', async () => {
    const wrapper = mountFacet(['graph', 'dp'])
    await wrapper.find('[data-test="tag-option-graph"]').trigger('click')
    expect(wrapper.emitted('update:selected')?.at(-1)).toEqual([['dp']])
  })

  it('clears every selected tag', async () => {
    const wrapper = mountFacet(['graph', 'dp'])
    await wrapper.find('[data-test="tag-facet-clear"]').trigger('click')
    expect(wrapper.emitted('update:selected')?.at(-1)).toEqual([[]])
  })

  it('filters by the search text', async () => {
    const wrapper = mountFacet()
    await wrapper.find('[data-test="tag-facet-search"]').setValue('GRA')
    expect(wrapper.findAll('.tag-facet__option').map((o) => o.text())).toEqual(['graph8'])
  })

  it('stops adding tags at the limit', async () => {
    const many = Array.from({ length: 10 }, (_, i) => `t${i}`)
    const wrapper = mountFacet(many, [...tags, { tag: 'extra', count: 1 }])
    await wrapper.find('[data-test="tag-option-extra"]').trigger('click')
    expect(wrapper.emitted('update:selected')).toBeUndefined()
  })

  it('shows a preview and expands the rest', async () => {
    const long = Array.from({ length: 35 }, (_, i) => ({ tag: `tag${i}`, count: 1 }))
    const wrapper = mountFacet([], long)
    expect(wrapper.findAll('.tag-facet__option')).toHaveLength(30)
    await wrapper.find('.tag-facet__more').trigger('click')
    expect(wrapper.findAll('.tag-facet__option')).toHaveLength(35)
  })
})
