<script setup lang="ts">
import { ref, watch } from 'vue'
import Button from 'primevue/button'
import InputText from 'primevue/inputtext'
import Message from 'primevue/message'
import { useToast } from 'primevue/usetoast'

import { ApiError } from '@/api/http'
import { updateAdminSiteVersion } from '@/api/site'
import type { SiteAdminView } from '@/api/types'

const props = defineProps<{ version: string }>()
const emit = defineEmits<{ updated: [view: SiteAdminView] }>()

const toast = useToast()
const versionForm = ref(props.version)
const saving = ref(false)
const error = ref('')

watch(
  () => props.version,
  (value) => {
    versionForm.value = value
  },
)

/** Canonicalize V1.09 / v1.9 to V1.9; return null for anything else. */
function normalizeVersion(raw: string): string | null {
  const match = /^[Vv](\d{1,3})\.(\d{1,3})$/.exec(raw.trim())
  if (!match) return null
  return `V${Number(match[1])}.${Number(match[2])}`
}

function bump(kind: 'minor' | 'major') {
  const normalized = normalizeVersion(versionForm.value)
  if (!normalized) {
    error.value = '系统版本格式必须为 V主版本.次版本，例如 V1.0'
    return
  }
  const match = /^V(\d{1,3})\.(\d{1,3})$/.exec(normalized)
  if (!match) return
  const major = Number(match[1])
  const minor = Number(match[2])
  const candidate = kind === 'minor' ? `V${major}.${minor + 1}` : `V${major + 1}.0`
  if (!/^V\d{1,3}\.\d{1,3}$/.test(candidate)) {
    error.value = '系统版本格式必须为 V主版本.次版本，且每段最多 3 位数字'
    return
  }
  versionForm.value = candidate
  error.value = ''
}

async function save() {
  const normalized = normalizeVersion(versionForm.value)
  if (!normalized) {
    error.value = '系统版本格式必须为 V主版本.次版本，例如 V1.0'
    return
  }
  error.value = ''
  saving.value = true
  try {
    const next = await updateAdminSiteVersion({ version: normalized })
    versionForm.value = next.version
    emit('updated', next)
    toast.add({ severity: 'success', summary: '系统版本已保存', life: 3000 })
  } catch (e) {
    toast.add({
      severity: 'error',
      summary: '保存失败',
      detail: e instanceof ApiError ? e.message : '保存系统版本失败，请稍后再试',
      life: 4000,
    })
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <section class="version-panel" aria-labelledby="version-panel-title">
    <div class="version-panel__head">
      <div>
        <p class="version-panel__kicker">SYSTEM VERSION</p>
        <h2 id="version-panel-title" class="version-panel__title">系统版本</h2>
      </div>
      <span class="version-panel__current">{{ version }}</span>
    </div>

    <Message severity="info" :closable="false">
      小版本更新使用「+0.1」，大版本更新使用「+1.0」；保存后页脚、侧栏与首页状态卡会同步更新。
    </Message>

    <form class="version-panel__form" data-test="version-form" @submit.prevent="save">
      <label class="version-panel__label" for="site-version">版本号</label>
      <div class="version-panel__row">
        <InputText
          id="site-version"
          v-model="versionForm"
          data-test="version-input"
          maxlength="20"
          placeholder="V1.0"
          fluid
        />
        <Button
          type="button"
          label="+0.1"
          severity="secondary"
          outlined
          data-test="version-bump-minor"
          @click="bump('minor')"
        />
        <Button
          type="button"
          label="+1.0"
          severity="secondary"
          outlined
          data-test="version-bump-major"
          @click="bump('major')"
        />
        <Button type="submit" label="保存版本" icon="pi pi-check" :loading="saving" />
      </div>
      <p v-if="error" class="version-panel__error" data-test="version-error" role="alert">
        {{ error }}
      </p>
      <p v-else class="version-panel__hint">
        格式示例：V1.0、V1.12、V2.0；留空或非法格式不会保存。
      </p>
    </form>
  </section>
</template>

<style scoped>
.version-panel {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-3);
  padding: var(--kapoj-space-4);
  margin-bottom: var(--kapoj-space-5);
  background:
    linear-gradient(135deg, rgb(53 207 224 / 6%), transparent 55%), var(--kapoj-surface-raised);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-lg);
}

.version-panel__head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--kapoj-space-3);
}

.version-panel__kicker {
  margin: 0;
  color: var(--kapoj-primary);
  font-family: var(--kapoj-font-mono);
  font-size: 10px;
  letter-spacing: 0.16em;
}

.version-panel__title {
  margin: 2px 0 0;
  color: var(--kapoj-text);
  font-size: 1.05rem;
}

.version-panel__current {
  padding: 3px 10px;
  color: var(--kapoj-primary);
  font-family: var(--kapoj-font-mono);
  font-size: 12px;
  background: var(--kapoj-primary-soft);
  border: 1px solid color-mix(in srgb, var(--kapoj-brand) 24%, transparent);
  border-radius: 999px;
}

.version-panel__form {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-2);
}

.version-panel__label {
  color: var(--kapoj-text-secondary);
  font-size: 12px;
  font-weight: 600;
}

.version-panel__row {
  display: flex;
  flex-wrap: wrap;
  gap: var(--kapoj-space-2);
  align-items: center;
}

.version-panel__row :deep(.p-inputtext) {
  width: min(220px, 100%);
  font-family: var(--kapoj-font-mono);
}

.version-panel__error {
  margin: 0;
  color: var(--kapoj-danger);
  font-size: 12px;
}

.version-panel__hint {
  margin: 0;
  color: var(--kapoj-text-muted);
  font-size: 11px;
}

@media (max-width: 640px) {
  .version-panel__head {
    flex-direction: column;
  }

  .version-panel__row :deep(.p-inputtext) {
    width: 100%;
  }
}
</style>
