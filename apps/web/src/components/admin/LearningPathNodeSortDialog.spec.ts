import { flushPromises, mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { getLearningTree, updateLearningNode } from '@/api/learning'
import type { LearningPathItem, LearningPathNodeItem } from '@/api/types'
import LearningPathNodeSortDialog from './LearningPathNodeSortDialog.vue'

vi.mock('@/api/learning', () => ({
  getLearningTree: vi.fn(),
  updateLearningNode: vi.fn(),
}))

function path(): LearningPathItem {
  return {
    id: 3,
    title: '排序路线',
    descriptionMd: '',
    coverUrl: '',
    coverImageUrl: '',
    coverUploaded: false,
    isOfficial: true,
    isPublic: true,
    isActive: true,
    author: { id: 1, username: 'admin', nickname: '管理员' },
    nodeCount: 2,
    myCompletedCount: 0,
    sortOrder: 0,
    priceCoins: 0,
    purchased: false,
    participantCount: 0,
    recommendCount: 0,
    recommendedByMe: false,
    canEdit: true,
    canEditSort: true,
    createdAt: '2026-01-01T00:00:00Z',
    updatedAt: '2026-01-01T00:00:00Z',
  }
}

function node(id: number, title: string, sortOrder: number): LearningPathNodeItem {
  return {
    id,
    parentId: null,
    title,
    descriptionMd: '',
    problemIds: [1],
    problems: [],
    sortOrder,
    requiredCount: 1,
    solvedCount: 0,
    status: 'active',
    children: [],
  }
}

function mountDialog() {
  return mount(LearningPathNodeSortDialog, {
    props: { visible: true, pathId: 3, title: '排序路线' },
    global: { plugins: [PrimeVue] },
    attachTo: document.body,
  })
}

beforeEach(() => {
  document.body.innerHTML = ''
  vi.mocked(getLearningTree).mockReset()
  vi.mocked(updateLearningNode).mockReset()
  vi.mocked(getLearningTree).mockResolvedValue({
    path: path(),
    nodes: [node(1, '节点甲', 1), node(2, '节点乙', 2)],
  })
  vi.mocked(updateLearningNode).mockResolvedValue(node(1, '节点甲', 1))
})

describe('LearningPathNodeSortDialog', () => {
  it('loads the tree and swaps sibling order', async () => {
    const wrapper = mountDialog()
    await flushPromises()

    expect(getLearningTree).toHaveBeenCalledWith(3)
    const rows = document.querySelectorAll('.node-sort__item')
    expect(rows).toHaveLength(2)

    const up = Array.from(rows[1]!.querySelectorAll('button')).find(
      (item) => item.textContent?.trim() === '上移',
    )!
    up.click()
    await flushPromises()

    expect(updateLearningNode).toHaveBeenCalledTimes(2)
    expect(vi.mocked(updateLearningNode).mock.calls[0]![1]).toBe(2)
    expect(vi.mocked(updateLearningNode).mock.calls[0]![2]).toMatchObject({ sortOrder: 1 })
    expect(vi.mocked(updateLearningNode).mock.calls[1]![1]).toBe(1)
    expect(vi.mocked(updateLearningNode).mock.calls[1]![2]).toMatchObject({ sortOrder: 2 })
    wrapper.unmount()
  })

  it('shows a message when the path has no nodes', async () => {
    vi.mocked(getLearningTree).mockResolvedValue({ path: path(), nodes: [] })
    const wrapper = mountDialog()
    await flushPromises()
    expect(document.body.textContent).toContain('还没有节点')
    wrapper.unmount()
  })
})
