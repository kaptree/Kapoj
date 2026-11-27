<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import AutoComplete from 'primevue/autocomplete'
import type { AutoCompleteCompleteEvent } from 'primevue/autocomplete'

import { listProblems } from '@/api/problems'
import type { ProblemListItem } from '@/api/types'

const props = defineProps<{ modelValue: number | null }>()
const emit = defineEmits<{ 'update:modelValue': [value: number | null] }>()

const PAGE_SIZE = 8

const model = ref<ProblemListItem | string | null>(null)
const suggestions = ref<ProblemListItem[]>([])
let latest = 0
let internalEmit = false
let externalSync = false

function idOf(value: ProblemListItem | string | null): number | null {
  if (value && typeof value === 'object') return value.id
  if (typeof value !== 'string') return null
  const text = value.trim().replace(/^#/, '')
  return /^\d+$/.test(text) ? Number(text) : null
}

function emitModel(value: number | null) {
  internalEmit = true
  emit('update:modelValue', value)
  void nextTick(() => {
    internalEmit = false
  })
}

watch(model, (value) => {
  if (externalSync) return
  emitModel(idOf(value))
})

watch(
  () => props.modelValue,
  (id) => {
    if (internalEmit || externalSync) return
    if (id == null) {
      if (model.value === '' || model.value == null) return
      externalSync = true
      model.value = ''
      void nextTick(() => {
        externalSync = false
      })
      return
    }
    if (typeof model.value === 'object' && model.value?.id === id) return
    if (typeof model.value === 'string') {
      const text = model.value.trim()
      if (text === `#${id}` || text === String(id)) return
    }
    externalSync = true
    model.value = `#${id}`
    void nextTick(() => {
      externalSync = false
    })
  },
  { immediate: true },
)

async function onComplete(event: AutoCompleteCompleteEvent) {
  const keyword = event.query.trim()
  const seq = ++latest
  if (!keyword || /^\d+$/.test(keyword.replace(/^#/, ''))) {
    suggestions.value = []
    return
  }
  try {
    const page = await listProblems({ keyword, scope: 'public', pageSize: PAGE_SIZE })
    if (seq === latest) suggestions.value = page.items
  } catch {
    if (seq === latest) suggestions.value = []
  }
}

function onClear() {
  latest += 1
  suggestions.value = []
}
</script>

<template>
  <AutoComplete
    v-model="model"
    :suggestions="suggestions"
    option-label="title"
    input-id="filter-problem"
    placeholder="标题或 ID"
    show-clear
    :delay="250"
    :min-length="1"
    empty-search-message="没有找到题目"
    fluid
    @complete="onComplete"
    @clear="onClear"
  >
    <template #option="{ option }">
      <span class="problem-option">
        <span class="problem-option__title">{{ option.title }}</span>
        <span class="problem-option__id mono">#{{ option.id }}</span>
      </span>
    </template>
  </AutoComplete>
</template>

<style scoped>
.problem-option {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: var(--kapoj-space-3);
  width: 100%;
  min-width: 0;
}

.problem-option__title {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.problem-option__id {
  flex: none;
  color: var(--kapoj-text-muted);
  font-size: 0.75rem;
}
</style>
