import { flushPromises, mount } from '@vue/test-utils'
import AutoComplete from 'primevue/autocomplete'
import PrimeVue from 'primevue/config'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { listProblems } from '@/api/problems'
import type { Page, ProblemListItem } from '@/api/types'
import ProblemSearchInput from './ProblemSearchInput.vue'

vi.mock('@/api/problems', () => ({
  listProblems: vi.fn(),
}))

function problem(overrides: Partial<ProblemListItem> = {}): ProblemListItem {
  return {
    id: 1,
    title: '两数之和',
    slug: 'two-sum',
    type: 'traditional',
    tags: [],
    difficulty: 2,
    timeLimitMs: 1000,
    memoryLimitMb: 256,
    submitCount: 10,
    acceptCount: 5,
    isPublic: true,
    source: '',
    createdAt: '2026-01-01T00:00:00Z',
    ...overrides,
  }
}

function page(items: ProblemListItem[]): Page<ProblemListItem> {
  return { total: items.length, items }
}

function mountInput(modelValue: number | null = null) {
  return mount(ProblemSearchInput, {
    props: { modelValue },
    global: { plugins: [PrimeVue] },
    attachTo: document.body,
  })
}

beforeEach(() => {
  vi.mocked(listProblems).mockReset()
  vi.mocked(listProblems).mockResolvedValue(page([]))
})

afterEach(() => {
  vi.useRealTimers()
  document.body.innerHTML = ''
})

describe('ProblemSearchInput', () => {
  it('searches titles and renders title with problem id', async () => {
    vi.useFakeTimers()
    vi.mocked(listProblems).mockResolvedValue(page([problem({ id: 3, title: '两数之和' })]))
    const wrapper = mountInput()

    await wrapper.find('input').setValue('两数')
    vi.advanceTimersByTime(250)
    await flushPromises()

    expect(listProblems).toHaveBeenCalledWith({ keyword: '两数', scope: 'public', pageSize: 8 })
    expect(document.body.textContent).toContain('两数之和')
    expect(document.body.textContent).toContain('#3')
    wrapper.unmount()
  })

  it('emits the selected id and clears it when the text is edited', async () => {
    const wrapper = mountInput()

    wrapper
      .findComponent(AutoComplete)
      .vm.$emit('update:modelValue', problem({ id: 3, title: '两数之和' }))
    await flushPromises()
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([3])

    wrapper.findComponent(AutoComplete).vm.$emit('update:modelValue', '两数之和（改）')
    await flushPromises()
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([null])
    wrapper.unmount()
  })

  it('treats pure numeric input as a problem id without searching', async () => {
    const wrapper = mountInput()

    wrapper.findComponent(AutoComplete).vm.$emit('update:modelValue', '42')
    await flushPromises()

    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([42])
    expect(listProblems).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('shows #id for an external model value', async () => {
    const wrapper = mountInput(7)
    await flushPromises()

    expect((wrapper.find('input').element as HTMLInputElement).value).toBe('#7')
    wrapper.unmount()
  })

  it('accepts #id syntax as a numeric problem id', async () => {
    const wrapper = mountInput(3)
    await flushPromises()

    wrapper.findComponent(AutoComplete).vm.$emit('update:modelValue', '#34')
    await flushPromises()

    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([34])
    wrapper.unmount()
  })

  it('ignores stale responses', async () => {
    vi.useFakeTimers()
    let resolveFirst!: (value: Page<ProblemListItem>) => void
    let resolveSecond!: (value: Page<ProblemListItem>) => void
    vi.mocked(listProblems)
      .mockReturnValueOnce(
        new Promise<Page<ProblemListItem>>((resolve) => {
          resolveFirst = resolve
        }),
      )
      .mockReturnValueOnce(
        new Promise<Page<ProblemListItem>>((resolve) => {
          resolveSecond = resolve
        }),
      )
    const wrapper = mountInput()
    const input = wrapper.find('input')

    await input.setValue('旧')
    vi.advanceTimersByTime(250)
    await flushPromises()
    await input.setValue('新')
    vi.advanceTimersByTime(250)
    await flushPromises()

    resolveSecond(page([problem({ id: 2, title: '新结果' })]))
    await flushPromises()
    resolveFirst(page([problem({ id: 1, title: '旧结果' })]))
    await flushPromises()

    expect(wrapper.findComponent(AutoComplete).props('suggestions')).toEqual([
      problem({ id: 2, title: '新结果' }),
    ])
    wrapper.unmount()
  })
})
