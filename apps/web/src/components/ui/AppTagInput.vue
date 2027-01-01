<script setup lang="ts">
import { computed, ref } from 'vue'

const props = withDefaults(
  defineProps<{
    modelValue: string[]
    max?: number
    inputId?: string
    placeholder?: string
  }>(),
  {
    max: 10,
    inputId: undefined,
    placeholder: '',
  },
)

const emit = defineEmits<{
  'update:modelValue': [value: string[]]
}>()

const draft = ref('')
const canAdd = computed(() => props.modelValue.length < props.max)

function commitDraft() {
  const tag = draft.value.trim()
  draft.value = ''
  if (!tag || !canAdd.value || props.modelValue.includes(tag)) return
  emit('update:modelValue', [...props.modelValue, tag])
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Enter' || event.key === ',') {
    event.preventDefault()
    commitDraft()
    return
  }
  if (event.key === 'Backspace' && draft.value === '' && props.modelValue.length > 0) {
    emit('update:modelValue', props.modelValue.slice(0, -1))
  }
}

function removeAt(index: number) {
  emit(
    'update:modelValue',
    props.modelValue.filter((_, i) => i !== index),
  )
}
</script>

<template>
  <div class="app-tag-input" :class="{ 'is-full': !canAdd }">
    <span v-for="(tag, index) in modelValue" :key="tag" class="app-tag-input__chip">
      <span class="app-tag-input__text">{{ tag }}</span>
      <button
        type="button"
        class="app-tag-input__remove"
        :aria-label="`删除标签 ${tag}`"
        @click="removeAt(index)"
      >
        <i class="pi pi-times" aria-hidden="true" />
      </button>
    </span>
    <input
      :id="inputId"
      v-model="draft"
      class="app-tag-input__input"
      type="text"
      :placeholder="canAdd ? placeholder : `最多 ${max} 个`"
      :disabled="!canAdd"
      @keydown="onKeydown"
      @blur="commitDraft"
    />
  </div>
</template>

<style scoped>
.app-tag-input {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--kapoj-space-1) var(--kapoj-space-2);
  min-height: 40px;
  padding: 4px var(--kapoj-space-2);
  background: var(--kapoj-surface);
  border: 1px solid var(--kapoj-border-strong);
  border-radius: var(--kapoj-radius-md);
  transition: border-color var(--kapoj-transition);
}

.app-tag-input:focus-within {
  border-color: var(--kapoj-primary);
  box-shadow: 0 0 0 2px var(--kapoj-primary-soft);
}

.app-tag-input__chip {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  max-width: 100%;
  padding: 2px 4px 2px 8px;
  color: var(--kapoj-primary-strong);
  font-size: 12px;
  background: var(--kapoj-primary-soft);
  border-radius: var(--kapoj-radius-xs);
}

.app-tag-input__text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.app-tag-input__remove {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  padding: 0;
  color: inherit;
  background: transparent;
  border: 0;
  border-radius: 50%;
  cursor: pointer;
  font-size: 10px;
}

.app-tag-input__remove .pi {
  font-size: 9px;
}

.app-tag-input__remove:hover {
  background: color-mix(in srgb, var(--kapoj-primary) 18%, transparent);
}

.app-tag-input__input {
  flex: 1 1 140px;
  min-width: 120px;
  height: 30px;
  padding: 0 var(--kapoj-space-1);
  color: var(--kapoj-text);
  font: inherit;
  background: transparent;
  border: 0;
  outline: none;
}

.app-tag-input__input::placeholder {
  color: var(--kapoj-text-muted);
}

.app-tag-input__input:disabled {
  cursor: not-allowed;
}
</style>
