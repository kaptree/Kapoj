import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import AppTagInput from './AppTagInput.vue'

function mountInput(modelValue: string[] = [], max = 10) {
  return mount(AppTagInput, {
    props: { modelValue, max, inputId: 'tags', placeholder: '输入后回车添加' },
  })
}

describe('AppTagInput', () => {
  it('adds a trimmed tag on Enter', async () => {
    const wrapper = mountInput()
    const input = wrapper.find('input')
    await input.setValue('  graph  ')
    await input.trigger('keydown', { key: 'Enter' })
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([['graph']])
  })

  it('adds a tag on comma', async () => {
    const wrapper = mountInput(['math'])
    const input = wrapper.find('input')
    await input.setValue('dp')
    await input.trigger('keydown', { key: ',' })
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([['math', 'dp']])
  })

  it('ignores empty and duplicate tags', async () => {
    const wrapper = mountInput(['math'])
    const input = wrapper.find('input')
    await input.setValue('   ')
    await input.trigger('keydown', { key: 'Enter' })
    await input.setValue('math')
    await input.trigger('keydown', { key: 'Enter' })
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
  })

  it('stops adding once the cap is reached', async () => {
    const wrapper = mountInput(['a', 'b'], 2)
    const input = wrapper.find('input')
    await input.setValue('c')
    await input.trigger('keydown', { key: 'Enter' })
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
    expect(input.attributes('disabled')).toBeDefined()
  })

  it('adds the pending text on blur', async () => {
    const wrapper = mountInput()
    const input = wrapper.find('input')
    await input.setValue('tree')
    await input.trigger('blur')
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([['tree']])
  })

  it('removes the last tag on Backspace when the input is empty', async () => {
    const wrapper = mountInput(['a', 'b'])
    await wrapper.find('input').trigger('keydown', { key: 'Backspace' })
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([['a']])
  })

  it('removes a tag through its remove button', async () => {
    const wrapper = mountInput(['a', 'b', 'c'])
    await wrapper.find('[aria-label="删除标签 b"]').trigger('click')
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([['a', 'c']])
  })
})
