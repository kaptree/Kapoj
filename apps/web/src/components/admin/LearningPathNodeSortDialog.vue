<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import Button from 'primevue/button'
import Dialog from 'primevue/dialog'
import Message from 'primevue/message'

import { ApiError } from '@/api/http'
import { getLearningTree, updateLearningNode } from '@/api/learning'
import type { LearningNodeInput, LearningPathNodeItem } from '@/api/types'
import AppLoadingState from '@/components/ui/AppLoadingState.vue'

const props = defineProps<{
  visible: boolean
  pathId: number | null
  title: string
}>()

const emit = defineEmits<{
  'update:visible': [value: boolean]
  saved: []
}>()

const dialogVisible = computed({
  get: () => props.visible,
  set: (value: boolean) => emit('update:visible', value),
})

interface FlatNode {
  node: LearningPathNodeItem
  depth: number
}

const loading = ref(false)
const savingId = ref<number | null>(null)
const error = ref('')
const flat = ref<FlatNode[]>([])

function flatten(nodes: LearningPathNodeItem[], depth = 0): FlatNode[] {
  return nodes.flatMap((node) => [{ node, depth }, ...flatten(node.children, depth + 1)])
}

async function load() {
  if (!props.pathId) {
    flat.value = []
    return
  }
  loading.value = true
  error.value = ''
  try {
    const tree = await getLearningTree(props.pathId)
    flat.value = flatten(tree.nodes)
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '加载节点失败，请稍后再试'
  } finally {
    loading.value = false
  }
}

watch(
  () => props.visible,
  (visible) => {
    if (visible) void load()
  },
  { immediate: true },
)

function siblings(node: LearningPathNodeItem): LearningPathNodeItem[] {
  return flat.value.filter((item) => item.node.parentId === node.parentId).map((item) => item.node)
}

function canMove(node: LearningPathNodeItem, delta: -1 | 1): boolean {
  const list = siblings(node)
  const index = list.findIndex((item) => item.id === node.id)
  return index + delta >= 0 && index + delta < list.length
}

function toInput(node: LearningPathNodeItem, sortOrder: number): LearningNodeInput {
  return {
    title: node.title,
    descriptionMd: node.descriptionMd,
    parentId: node.parentId,
    problemIds: [...node.problemIds],
    sortOrder,
    requiredCount: node.requiredCount,
  }
}

async function move(node: LearningPathNodeItem, delta: -1 | 1) {
  if (!props.pathId) return
  const list = siblings(node)
  const index = list.findIndex((item) => item.id === node.id)
  const target = index + delta
  if (index < 0 || target < 0 || target >= list.length) return

  const reordered = [...list]
  ;[reordered[index], reordered[target]] = [reordered[target]!, reordered[index]!]
  const updates = reordered
    .map((item, order) => ({ item, order: order + 1 }))
    .filter(({ item, order }) => item.sortOrder !== order)

  savingId.value = node.id
  error.value = ''
  try {
    for (const update of updates) {
      await updateLearningNode(props.pathId, update.item.id, toInput(update.item, update.order))
    }
    emit('saved')
    await load()
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '节点排序失败，请稍后再试'
  } finally {
    savingId.value = null
  }
}
</script>

<template>
  <Dialog
    v-model:visible="dialogVisible"
    :header="`节点排序 · ${title}`"
    modal
    :draggable="false"
    :style="{ width: 'min(94vw, 620px)' }"
  >
    <div class="node-sort">
      <Message v-if="error" severity="error" :closable="false">{{ error }}</Message>
      <AppLoadingState v-if="loading" label="正在加载节点" />
      <p v-else-if="flat.length === 0" class="node-sort__empty">这条路线还没有节点。</p>

      <ul v-else class="node-sort__list">
        <li
          v-for="item in flat"
          :key="item.node.id"
          class="node-sort__item"
          :style="{ paddingLeft: `${item.depth * 20 + 10}px` }"
        >
          <span class="node-sort__title">{{ item.node.title }}</span>
          <span class="node-sort__order">#{{ item.node.sortOrder }}</span>
          <span class="node-sort__actions">
            <Button
              label="上移"
              text
              size="small"
              :disabled="!canMove(item.node, -1) || savingId !== null"
              @click="move(item.node, -1)"
            />
            <Button
              label="下移"
              text
              size="small"
              :disabled="!canMove(item.node, 1) || savingId !== null"
              @click="move(item.node, 1)"
            />
          </span>
        </li>
      </ul>
    </div>

    <template #footer>
      <Button label="关闭" severity="secondary" text @click="dialogVisible = false" />
    </template>
  </Dialog>
</template>

<style scoped>
.node-sort {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-2);
  min-width: 0;
}

.node-sort__empty {
  margin: 0;
  color: var(--kapoj-text-muted);
  font-size: 12px;
}

.node-sort__list {
  display: flex;
  flex-direction: column;
  gap: 2px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.node-sort__item {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--kapoj-space-2);
  padding: 8px 10px;
  background: var(--kapoj-surface-raised);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-sm);
}

.node-sort__title {
  flex: 1;
  min-width: 0;
  color: var(--kapoj-text);
  font-size: 13px;
  overflow-wrap: anywhere;
}

.node-sort__order {
  color: var(--kapoj-text-muted);
  font-family: var(--kapoj-font-mono);
  font-size: 10px;
}

.node-sort__actions {
  display: inline-flex;
  gap: 2px;
}
</style>
