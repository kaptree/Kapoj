<script setup lang="ts">
import { computed, ref } from 'vue'
import Button from 'primevue/button'
import InputText from 'primevue/inputtext'

import type { ProblemTagCount } from '@/api/problems'
import AppSurface from '@/components/ui/AppSurface.vue'
import { MAX_TAG_FILTERS } from '@/utils/problemQuery'

const props = defineProps<{
  tags: ProblemTagCount[]
  selected: string[]
  loading?: boolean
}>()

const emit = defineEmits<{
  'update:selected': [value: string[]]
}>()

const PREVIEW_LIMIT = 30

const keyword = ref('')
const expanded = ref(false)
const open = ref(false)

const searching = computed(() => keyword.value.trim() !== '')

const matches = computed(() => {
  const q = keyword.value.trim().toLowerCase()
  return props.tags.filter((t) => !q || t.tag.toLowerCase().includes(q))
})

const visible = computed(() =>
  expanded.value || searching.value ? matches.value : matches.value.slice(0, PREVIEW_LIMIT),
)

const hiddenCount = computed(() => matches.value.length - visible.value.length)
const atLimit = computed(() => props.selected.length >= MAX_TAG_FILTERS)

function toggle(tag: string) {
  if (props.selected.includes(tag)) {
    emit(
      'update:selected',
      props.selected.filter((t) => t !== tag),
    )
    return
  }
  if (atLimit.value) return
  emit('update:selected', [...props.selected, tag])
}

function clear() {
  emit('update:selected', [])
}
</script>

<template>
  <AppSurface as="aside" padding="none" class="tag-facet" :class="{ 'is-open': open }">
    <header class="tag-facet__head">
      <div class="tag-facet__title">
        <span>标签</span>
        <span v-if="selected.length" class="tag-facet__count" data-test="tag-facet-count">
          已选 {{ selected.length }}
        </span>
      </div>
      <div class="tag-facet__head-actions">
        <Button
          v-if="selected.length"
          type="button"
          label="清空"
          text
          size="small"
          severity="secondary"
          data-test="tag-facet-clear"
          @click="clear"
        />
        <Button
          type="button"
          class="tag-facet__toggle"
          :label="open ? '收起' : '展开'"
          :aria-expanded="open"
          text
          size="small"
          severity="secondary"
          @click="open = !open"
        />
      </div>
    </header>

    <div class="tag-facet__body">
      <InputText
        v-model="keyword"
        class="tag-facet__search"
        fluid
        size="small"
        placeholder="搜索标签"
        aria-label="搜索标签"
        data-test="tag-facet-search"
      />

      <div v-if="selected.length" class="tag-facet__selected" data-test="tag-facet-selected">
        <button
          v-for="t in selected"
          :key="t"
          type="button"
          class="tag-facet__chip"
          :aria-label="`取消标签 ${t}`"
          @click="toggle(t)"
        >
          {{ t }}
          <span aria-hidden="true">×</span>
        </button>
      </div>

      <p v-if="loading && tags.length === 0" class="tag-facet__hint">正在加载标签…</p>
      <p v-else-if="!tags.length" class="tag-facet__hint">暂无标签</p>
      <p v-else-if="!matches.length" class="tag-facet__hint">没有匹配的标签</p>

      <ul v-else class="tag-facet__list" role="list">
        <li v-for="item in visible" :key="item.tag">
          <button
            type="button"
            class="tag-facet__option"
            :class="{ 'is-active': selected.includes(item.tag) }"
            :aria-pressed="selected.includes(item.tag)"
            :disabled="!selected.includes(item.tag) && atLimit"
            :data-test="`tag-option-${item.tag}`"
            @click="toggle(item.tag)"
          >
            <span class="tag-facet__box" aria-hidden="true">
              <i v-if="selected.includes(item.tag)" class="pi pi-check" />
            </span>
            <span class="tag-facet__name">{{ item.tag }}</span>
            <span class="tag-facet__num">{{ item.count }}</span>
          </button>
        </li>
      </ul>

      <Button
        v-if="!searching && hiddenCount > 0"
        type="button"
        class="tag-facet__more"
        :label="`展开更多（${hiddenCount}）`"
        text
        size="small"
        severity="secondary"
        @click="expanded = true"
      />
    </div>
  </AppSurface>
</template>

<style scoped>
.tag-facet {
  position: sticky;
  top: calc(var(--kapoj-header-height) + var(--kapoj-space-4));
  display: flex;
  flex-direction: column;
  max-height: calc(100vh - var(--kapoj-header-height) - var(--kapoj-space-5) * 2);
  overflow: hidden;
}

.tag-facet__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--kapoj-space-2);
  padding: var(--kapoj-space-3) var(--kapoj-space-4);
  border-bottom: 1px solid var(--kapoj-border);
}

.tag-facet__title {
  display: flex;
  align-items: center;
  gap: var(--kapoj-space-2);
  font-size: 14px;
  font-weight: 700;
  color: var(--kapoj-text);
}

.tag-facet__count {
  font-family: var(--kapoj-font-mono);
  font-size: 11px;
  font-weight: 500;
  color: var(--kapoj-primary);
}

.tag-facet__head-actions {
  display: flex;
  align-items: center;
  gap: var(--kapoj-space-1);
}

.tag-facet__toggle {
  display: none;
}

.tag-facet__body {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-3);
  padding: var(--kapoj-space-3) var(--kapoj-space-4) var(--kapoj-space-4);
  min-height: 0;
  overflow-y: auto;
}

.tag-facet__selected {
  display: flex;
  flex-wrap: wrap;
  gap: var(--kapoj-space-1);
}

.tag-facet__chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 26px;
  padding: 2px 10px;
  font: inherit;
  font-size: 12px;
  font-weight: 600;
  color: var(--kapoj-primary);
  background: color-mix(in srgb, var(--kapoj-primary) 12%, transparent);
  border: 1px solid color-mix(in srgb, var(--kapoj-primary) 40%, transparent);
  border-radius: 99px;
  cursor: pointer;
}

.tag-facet__list {
  display: flex;
  flex-direction: column;
  gap: 2px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.tag-facet__option {
  display: grid;
  grid-template-columns: 16px minmax(0, 1fr) auto;
  align-items: center;
  gap: var(--kapoj-space-2);
  width: 100%;
  min-height: 32px;
  padding: 4px var(--kapoj-space-2);
  font: inherit;
  font-size: 13px;
  text-align: left;
  color: var(--kapoj-text-secondary);
  background: transparent;
  border: 0;
  border-radius: var(--kapoj-radius-sm);
  cursor: pointer;
}

.tag-facet__option:hover:not(:disabled) {
  background: var(--kapoj-surface-hover, color-mix(in srgb, var(--kapoj-text) 5%, transparent));
}

.tag-facet__option:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.tag-facet__option.is-active {
  color: var(--kapoj-text);
  font-weight: 600;
}

.tag-facet__box {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 16px;
  height: 16px;
  font-size: 10px;
  color: #fff;
  border: 1px solid var(--kapoj-border-strong);
  border-radius: 4px;
}

.tag-facet__option.is-active .tag-facet__box {
  background: var(--kapoj-primary);
  border-color: var(--kapoj-primary);
}

.tag-facet__name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.tag-facet__num {
  font-family: var(--kapoj-font-mono);
  font-size: 11px;
  color: var(--kapoj-text-muted);
}

.tag-facet__hint {
  margin: 0;
  font-size: 13px;
  color: var(--kapoj-text-muted);
}

.tag-facet__more {
  align-self: flex-start;
}

@media (max-width: 960px) {
  .tag-facet {
    position: static;
    max-height: none;
  }

  .tag-facet__toggle {
    display: inline-flex;
  }

  .tag-facet__body {
    display: none;
  }

  .tag-facet.is-open .tag-facet__body {
    display: flex;
  }
}
</style>
