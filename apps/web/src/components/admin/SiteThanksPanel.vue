<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import Button from 'primevue/button'
import Message from 'primevue/message'
import Textarea from 'primevue/textarea'
import { useConfirm } from 'primevue/useconfirm'
import { useToast } from 'primevue/usetoast'

import { ApiError } from '@/api/http'
import {
  deleteAdminSiteThanksQR,
  updateAdminSiteThanks,
  uploadAdminSiteThanksQR,
} from '@/api/site'
import type { SiteAdminView, SiteThanksView } from '@/api/types'

const ACCEPT_IMAGES = 'image/png,image/jpeg,image/webp,image/gif'
const ACCEPT_TYPES = ['image/png', 'image/jpeg', 'image/webp', 'image/gif']
const QR_MAX_BYTES = 2 * 1024 * 1024
const MAX_MESSAGE = 300
const MAX_DONORS = 200
const MAX_DONOR_NAME = 30

const props = defineProps<{ thanks: SiteThanksView }>()
const emit = defineEmits<{ updated: [view: SiteAdminView] }>()

const toast = useToast()
const confirm = useConfirm()

const message = ref(props.thanks.message)
const donorsText = ref(props.thanks.donors.join('\n'))
const qrUrl = ref(props.thanks.qrUrl)
const error = ref('')
const saving = ref(false)
const uploading = ref(false)
const removing = ref(false)
const qrInput = ref<HTMLInputElement | null>(null)

watch(
  () => props.thanks,
  (value) => {
    message.value = value.message
    donorsText.value = value.donors.join('\n')
    qrUrl.value = value.qrUrl
  },
  { deep: true },
)

const donorCount = computed(() => parseDonors(donorsText.value).length)

function parseDonors(text: string): string[] {
  const seen = new Set<string>()
  const out: string[] = []
  for (const line of text.split(/\r?\n/)) {
    const name = line.trim()
    if (!name || seen.has(name)) continue
    seen.add(name)
    out.push(name)
  }
  return out
}

function validate(): boolean {
  const text = message.value.trim()
  if ([...text].length > MAX_MESSAGE) {
    error.value = `感谢文案不能超过 ${MAX_MESSAGE} 个字符`
    return false
  }
  const donors = parseDonors(donorsText.value)
  if (donors.length > MAX_DONORS) {
    error.value = `感谢名单最多 ${MAX_DONORS} 人`
    return false
  }
  const tooLong = donors.find((name) => [...name].length > MAX_DONOR_NAME)
  if (tooLong) {
    error.value = `感谢人员名称不能超过 ${MAX_DONOR_NAME} 个字符：${tooLong}`
    return false
  }
  error.value = ''
  return true
}

async function save() {
  if (!validate()) return
  saving.value = true
  try {
    const next = await updateAdminSiteThanks({
      message: message.value.trim(),
      donors: parseDonors(donorsText.value),
    })
    emit('updated', next)
    toast.add({ severity: 'success', summary: '感谢页已保存', life: 3000 })
  } catch (e) {
    toast.add({
      severity: 'error',
      summary: '保存失败',
      detail: e instanceof ApiError ? e.message : '保存感谢页失败，请稍后再试',
      life: 4000,
    })
  } finally {
    saving.value = false
  }
}

function validateUpload(file: File): boolean {
  if (!ACCEPT_TYPES.includes(file.type)) {
    toast.add({
      severity: 'warn',
      summary: '图片格式不支持',
      detail: '二维码仅支持 PNG / JPEG / WebP / GIF',
      life: 4000,
    })
    return false
  }
  if (file.size > QR_MAX_BYTES) {
    toast.add({
      severity: 'warn',
      summary: '图片过大',
      detail: '二维码不能超过 2 MiB',
      life: 4000,
    })
    return false
  }
  return true
}

async function onQRChange(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file || !validateUpload(file)) return

  uploading.value = true
  try {
    const next = await uploadAdminSiteThanksQR(file)
    qrUrl.value = next.thanks.qrUrl
    emit('updated', next)
    toast.add({ severity: 'success', summary: '二维码已上传', life: 3000 })
  } catch (e) {
    toast.add({
      severity: 'error',
      summary: '上传失败',
      detail: e instanceof ApiError ? e.message : '上传二维码失败，请稍后再试',
      life: 4000,
    })
  } finally {
    uploading.value = false
  }
}

async function removeQR() {
  removing.value = true
  try {
    const next = await deleteAdminSiteThanksQR()
    qrUrl.value = ''
    emit('updated', next)
    toast.add({ severity: 'success', summary: '二维码已移除', life: 3000 })
  } catch (e) {
    toast.add({
      severity: 'error',
      summary: '移除失败',
      detail: e instanceof ApiError ? e.message : '移除二维码失败，请稍后再试',
      life: 4000,
    })
  } finally {
    removing.value = false
  }
}

function confirmRemoveQR() {
  confirm.require({
    header: '移除捐赠二维码',
    message: '移除后感谢页将不再显示二维码，确定继续吗？',
    icon: 'pi pi-exclamation-triangle',
    acceptLabel: '移除',
    rejectLabel: '取消',
    acceptProps: { severity: 'danger' },
    rejectProps: { severity: 'secondary', outlined: true },
    accept: () => void removeQR(),
  })
}
</script>

<template>
  <section class="thanks-panel" aria-labelledby="thanks-panel-title">
    <div class="thanks-panel__head">
      <div>
        <p class="thanks-panel__kicker">THANKS PAGE</p>
        <h2 id="thanks-panel-title" class="thanks-panel__title">感谢页</h2>
      </div>
      <span class="thanks-panel__count">{{ donorCount }} / {{ MAX_DONORS }} 人</span>
    </div>

    <Message severity="info" :closable="false">
      感谢名单会在公开感谢页以代码雨形式展示；二维码用于捐赠支持。清空全部内容并保存，将恢复默认内容。
    </Message>

    <form class="thanks-panel__form" data-test="thanks-form" @submit.prevent="save">
      <div class="thanks-panel__field">
        <label for="thanks-message">感谢文案</label>
        <Textarea
          id="thanks-message"
          v-model="message"
          data-test="thanks-message"
          rows="3"
          :maxlength="MAX_MESSAGE"
          auto-resize
          fluid
          placeholder="写一句想对支持者说的话"
        />
        <span class="thanks-panel__hint">{{ [...message].length }}/{{ MAX_MESSAGE }}</span>
      </div>

      <div class="thanks-panel__field">
        <label for="thanks-donors">感谢名单</label>
        <Textarea
          id="thanks-donors"
          v-model="donorsText"
          data-test="thanks-donors"
          rows="8"
          fluid
          placeholder="一行一个名字&#10;Alice&#10;Bob"
        />
        <span class="thanks-panel__hint">
          一行一个名字，自动去空行与重复；最多 {{ MAX_DONORS }} 人，每人不超过
          {{ MAX_DONOR_NAME }} 个字符。
        </span>
      </div>

      <p v-if="error" class="thanks-panel__error" data-test="thanks-error" role="alert">
        {{ error }}
      </p>

      <div class="thanks-panel__actions">
        <Button
          type="submit"
          label="保存感谢页"
          icon="pi pi-check"
          :loading="saving"
          data-test="thanks-save"
        />
      </div>
    </form>

    <div class="thanks-panel__qr">
      <div class="thanks-panel__qr-copy">
        <h3>捐赠二维码</h3>
        <p>支持 PNG / JPEG / WebP / GIF，不超过 2 MiB；建议使用正方形图片。</p>
      </div>

      <div class="thanks-panel__qr-preview">
        <img
          v-if="qrUrl"
          :src="qrUrl"
          alt="捐赠二维码预览"
          data-test="thanks-qr-preview"
        />
        <span v-else class="thanks-panel__qr-empty">
          <i class="pi pi-qrcode" aria-hidden="true" />
          未上传二维码
        </span>
      </div>

      <div class="thanks-panel__qr-actions">
        <input
          ref="qrInput"
          data-test="thanks-qr-file"
          type="file"
          class="visually-hidden"
          :accept="ACCEPT_IMAGES"
          @change="onQRChange"
        />
        <Button
          type="button"
          label="上传二维码"
          icon="pi pi-upload"
          :loading="uploading"
          @click="qrInput?.click()"
        />
        <Button
          v-if="qrUrl"
          type="button"
          label="移除二维码"
          icon="pi pi-trash"
          severity="danger"
          outlined
          :loading="removing"
          data-test="thanks-qr-remove"
          @click="confirmRemoveQR"
        />
      </div>
    </div>
  </section>
</template>

<style scoped>
.thanks-panel {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-4);
}

.thanks-panel__head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--kapoj-space-3);
}

.thanks-panel__kicker {
  margin: 0;
  color: var(--kapoj-primary);
  font-family: var(--kapoj-font-mono);
  font-size: 10px;
  letter-spacing: 0.16em;
}

.thanks-panel__title {
  margin: 2px 0 0;
  color: var(--kapoj-text);
  font-size: 1.05rem;
}

.thanks-panel__count {
  padding: 3px 10px;
  color: var(--kapoj-text-secondary);
  font-family: var(--kapoj-font-mono);
  font-size: 11px;
  background: var(--kapoj-surface-raised);
  border: 1px solid var(--kapoj-border);
  border-radius: 999px;
}

.thanks-panel__form {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-4);
}

.thanks-panel__field {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.thanks-panel__field label {
  color: var(--kapoj-text-secondary);
  font-size: 12px;
  font-weight: 600;
}

.thanks-panel__hint {
  color: var(--kapoj-text-muted);
  font-size: 11px;
}

.thanks-panel__error {
  margin: 0;
  color: var(--kapoj-danger);
  font-size: 12px;
}

.thanks-panel__actions {
  display: flex;
  justify-content: flex-end;
}

.thanks-panel__qr {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: var(--kapoj-space-3) var(--kapoj-space-5);
  align-items: center;
  padding: var(--kapoj-space-4);
  background: var(--kapoj-surface-raised);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-lg);
}

.thanks-panel__qr-copy h3 {
  margin: 0 0 4px;
  color: var(--kapoj-text);
  font-size: 0.95rem;
}

.thanks-panel__qr-copy p {
  margin: 0;
  color: var(--kapoj-text-muted);
  font-size: 11px;
}

.thanks-panel__qr-preview {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 132px;
  height: 132px;
  overflow: hidden;
  background: var(--kapoj-surface);
  border: 1px dashed var(--kapoj-border-strong);
  border-radius: var(--kapoj-radius-md);
}

.thanks-panel__qr-preview img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.thanks-panel__qr-empty {
  display: inline-flex;
  flex-direction: column;
  gap: 6px;
  align-items: center;
  color: var(--kapoj-text-muted);
  font-size: 11px;
}

.thanks-panel__qr-empty i {
  font-size: 1.4rem;
}

.thanks-panel__qr-actions {
  display: flex;
  flex-wrap: wrap;
  grid-column: 1 / -1;
  gap: var(--kapoj-space-2);
}

@media (max-width: 640px) {
  .thanks-panel__head {
    flex-direction: column;
  }

  .thanks-panel__qr {
    grid-template-columns: 1fr;
  }

  .thanks-panel__qr-preview {
    width: 100%;
    height: 180px;
  }
}
</style>
