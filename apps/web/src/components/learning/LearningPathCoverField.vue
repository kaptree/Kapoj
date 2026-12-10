<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import Button from 'primevue/button'
import InputText from 'primevue/inputtext'

import { ApiError } from '@/api/http'
import { deleteLearningPathCover, uploadLearningPathCover } from '@/api/learning'
import type { LearningPathItem } from '@/api/types'
import { useSiteStore } from '@/stores/site'

const ACCEPT_IMAGES = 'image/png,image/jpeg,image/webp,image/gif'
const ACCEPT_TYPES = ['image/png', 'image/jpeg', 'image/webp', 'image/gif']

const externalUrl = defineModel<string>({ required: true })
const mode = defineModel<'url' | 'upload'>('mode', { default: 'url' })

const props = defineProps<{
  pathId: number | null
  imageUrl: string
  uploaded: boolean
}>()

const emit = defineEmits<{ updated: [item: LearningPathItem] }>()

const site = useSiteStore()
const maxBytes = computed(() => site.coverMaxBytes)
const maxLabel = computed(() => `${Math.round(maxBytes.value / (1024 * 1024))} MiB`)
const fileInput = ref<HTMLInputElement | null>(null)
const uploading = ref(false)
const removing = ref(false)
const error = ref('')

watch(
  () => props.uploaded,
  (uploaded) => {
    if (uploaded) mode.value = 'upload'
  },
)

function validateFile(file: File): string | null {
  if (!ACCEPT_TYPES.includes(file.type)) return '封面仅支持 PNG / JPEG / WebP / GIF'
  if (file.size > maxBytes.value) return `封面不能超过 ${maxLabel.value}`
  return null
}

async function onFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file || !props.pathId) return
  const invalid = validateFile(file)
  if (invalid) {
    error.value = invalid
    return
  }
  error.value = ''
  uploading.value = true
  try {
    const item = await uploadLearningPathCover(props.pathId, file)
    mode.value = 'upload'
    emit('updated', item)
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '上传封面失败，请稍后再试'
  } finally {
    uploading.value = false
  }
}

async function chooseUpload() {
  mode.value = 'upload'
  await nextTick()
  fileInput.value?.click()
}

async function removeCover() {
  if (!props.pathId) return
  error.value = ''
  removing.value = true
  try {
    const item = await deleteLearningPathCover(props.pathId)
    emit('updated', item)
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '移除封面失败，请稍后再试'
  } finally {
    removing.value = false
  }
}
</script>

<template>
  <div class="cover-field">
    <div class="cover-field__modes" data-test="cover-mode">
      <button
        type="button"
        class="cover-field__mode"
        :class="{ 'is-active': mode === 'url' }"
        data-test="cover-mode-url"
        @click="mode = 'url'"
      >
        外链
      </button>
      <button
        type="button"
        class="cover-field__mode"
        :class="{ 'is-active': mode === 'upload' }"
        data-test="cover-mode-upload"
        @click="mode = 'upload'"
      >
        上传
      </button>
    </div>

    <div v-if="mode === 'url'" class="cover-field__url">
      <InputText
        v-model="externalUrl"
        class="path-cover"
        maxlength="512"
        fluid
        placeholder="http(s) 封面地址（可选）"
      />
      <img v-if="externalUrl" :src="externalUrl" alt="封面预览" class="cover-field__preview" />
      <div class="cover-field__url-actions">
        <Button
          type="button"
          label="上传封面图片"
          icon="pi pi-upload"
          size="small"
          outlined
          :disabled="!pathId"
          data-test="cover-choose-upload"
          @click="chooseUpload"
        />
        <span v-if="!pathId" class="cover-field__hint">先保存路线，再上传封面。</span>
        <span v-else class="cover-field__hint"
          >也可以直接上传图片作为封面，最大 {{ maxLabel }}。</span
        >
      </div>
    </div>

    <div v-else class="cover-field__upload">
      <div class="cover-field__preview-box">
        <img
          v-if="imageUrl"
          :src="imageUrl"
          alt="上传封面预览"
          class="cover-field__preview"
          data-test="cover-preview"
        />
        <span v-else class="cover-field__empty">
          <i class="pi pi-image" aria-hidden="true" />
          未上传封面
        </span>
      </div>
      <div class="cover-field__actions">
        <input
          ref="fileInput"
          data-test="cover-file"
          type="file"
          class="visually-hidden"
          :accept="ACCEPT_IMAGES"
          :disabled="!pathId"
          @change="onFileChange"
        />
        <Button
          type="button"
          label="上传封面"
          icon="pi pi-upload"
          size="small"
          :loading="uploading"
          :disabled="!pathId"
          @click="fileInput?.click()"
        />
        <Button
          v-if="uploaded"
          type="button"
          label="移除封面"
          icon="pi pi-trash"
          severity="danger"
          size="small"
          outlined
          :loading="removing"
          data-test="cover-remove"
          @click="removeCover"
        />
      </div>
      <p v-if="!pathId" class="cover-field__hint">先保存路线，再上传封面。</p>
      <p v-else class="cover-field__hint">支持 PNG / JPEG / WebP / GIF，不超过 {{ maxLabel }}。</p>
    </div>

    <p v-if="error" class="cover-field__error" role="alert">{{ error }}</p>
  </div>
</template>

<style scoped>
.cover-field {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-2);
}

.cover-field__modes {
  display: inline-flex;
  gap: 2px;
  width: fit-content;
  padding: 2px;
  background: var(--kapoj-bg-elevated);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-sm);
}

.cover-field__mode {
  padding: 5px 12px;
  color: var(--kapoj-text-muted);
  font-size: 12px;
  background: transparent;
  border: 0;
  border-radius: var(--kapoj-radius-xs);
  cursor: pointer;
}

.cover-field__mode.is-active {
  color: var(--kapoj-primary);
  background: var(--kapoj-primary-soft);
}

.cover-field__url,
.cover-field__upload {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-2);
}

.cover-field__url-actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--kapoj-space-2);
  align-items: center;
}

.cover-field__preview-box {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 140px;
  height: 140px;
  overflow: hidden;
  background: var(--kapoj-bg-elevated);
  border: 1px dashed var(--kapoj-border-strong);
  border-radius: 10px;
}

.cover-field__preview {
  display: block;
  width: 140px;
  height: 140px;
  object-fit: cover;
  border-radius: 8px;
}

.cover-field__empty {
  display: inline-flex;
  flex-direction: column;
  gap: 4px;
  align-items: center;
  color: var(--kapoj-text-muted);
  font-size: 11px;
}

.cover-field__empty i {
  font-size: 1.4rem;
}

.cover-field__actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--kapoj-space-2);
}

.cover-field__hint,
.cover-field__error {
  margin: 0;
  font-size: 11px;
}

.cover-field__hint {
  color: var(--kapoj-text-muted);
}

.cover-field__error {
  color: var(--kapoj-danger);
}
</style>
