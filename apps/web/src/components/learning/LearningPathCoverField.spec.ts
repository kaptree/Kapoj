import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import PrimeVue from 'primevue/config'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { deleteLearningPathCover, uploadLearningPathCover } from '@/api/learning'
import type { LearningPathItem } from '@/api/types'
import LearningPathCoverField from './LearningPathCoverField.vue'

vi.mock('@/api/learning', () => ({
  uploadLearningPathCover: vi.fn(),
  deleteLearningPathCover: vi.fn(),
}))

function path(overrides: Partial<LearningPathItem> = {}): LearningPathItem {
  return {
    id: 3,
    title: '路线',
    descriptionMd: '',
    coverUrl: 'https://example.com/old.png',
    coverImageUrl: '',
    coverUploaded: false,
    isOfficial: false,
    isPublic: true,
    isActive: true,
    author: { id: 1, username: 'a', nickname: 'A' },
    nodeCount: 1,
    myCompletedCount: 0,
    sortOrder: 0,
    priceCoins: 0,
    purchased: false,
    participantCount: 0,
    recommendCount: 0,
    recommendedByMe: false,
    canEdit: true,
    canEditSort: false,
    createdAt: '2026-01-01T00:00:00Z',
    updatedAt: '2026-01-01T00:00:00Z',
    ...overrides,
  }
}

function mountField(props: Record<string, unknown> = {}) {
  const pinia = createPinia()
  setActivePinia(pinia)
  return mount(LearningPathCoverField, {
    props: {
      modelValue: '',
      mode: 'url',
      pathId: 3,
      imageUrl: '',
      uploaded: false,
      ...props,
    },
    global: { plugins: [PrimeVue, pinia] },
  })
}

beforeEach(() => {
  vi.mocked(uploadLearningPathCover).mockReset()
  vi.mocked(deleteLearningPathCover).mockReset()
})

describe('LearningPathCoverField', () => {
  it('edits an external cover URL', async () => {
    const wrapper = mountField({ modelValue: 'https://example.com/a.png' })
    expect(wrapper.find('.path-cover').exists()).toBe(true)
    expect(wrapper.find('.path-cover').attributes('value')).toBe('https://example.com/a.png')
    expect(wrapper.find('[data-test="cover-choose-upload"]').exists()).toBe(true)

    await wrapper.find('[data-test="cover-mode-upload"]').trigger('click')
    expect(wrapper.find('input[data-test="cover-file"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('uploads and removes an uploaded cover', async () => {
    vi.mocked(uploadLearningPathCover).mockResolvedValue(
      path({
        coverImageUrl: '/api/learning-paths/3/cover?v=2',
        coverUploaded: true,
      }),
    )
    const wrapper = mountField()
    await wrapper.find('[data-test="cover-mode-upload"]').trigger('click')

    const file = new File(['x'], 'cover.png', { type: 'image/png' })
    const input = wrapper.find('input[data-test="cover-file"]')
    Object.defineProperty(input.element, 'files', { configurable: true, value: [file] })
    await input.trigger('change')
    await flushPromises()

    expect(uploadLearningPathCover).toHaveBeenCalledWith(3, file)
    expect(wrapper.emitted('updated')?.[0]?.[0]).toMatchObject({ coverUploaded: true })

    vi.mocked(deleteLearningPathCover).mockResolvedValue(path())
    await wrapper.setProps({ uploaded: true, imageUrl: '/api/learning-paths/3/cover?v=2' })
    await wrapper.find('[data-test="cover-remove"]').trigger('click')
    await flushPromises()
    expect(deleteLearningPathCover).toHaveBeenCalledWith(3)
    wrapper.unmount()
  })

  it('blocks uploads before the path is saved', async () => {
    const wrapper = mountField({ pathId: null })
    await wrapper.find('[data-test="cover-mode-upload"]').trigger('click')
    expect(wrapper.find('input[data-test="cover-file"]').attributes('disabled')).toBeDefined()
    expect(wrapper.text()).toContain('先保存路线，再上传封面')
    wrapper.unmount()
  })
})
