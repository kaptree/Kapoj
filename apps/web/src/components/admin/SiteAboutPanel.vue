<script setup lang="ts">
import { ref, watch } from 'vue'
import Button from 'primevue/button'
import Message from 'primevue/message'
import { useToast } from 'primevue/usetoast'

import { ApiError } from '@/api/http'
import { updateAdminSiteAbout } from '@/api/site'
import type { SiteAboutContent, SiteAdminView } from '@/api/types'
import MarkdownEditor from '@/components/MarkdownEditor.vue'
import { useTheme } from '@/theme/theme'

const SECTIONS = [
  { key: 'about', label: '关于平台' },
  { key: 'contact', label: '联系我们' },
  { key: 'privacy', label: '隐私政策' },
  { key: 'terms', label: '服务条款' },
  { key: 'help', label: '帮助文档' },
] as const

const MAX_SECTION = 20000

const props = defineProps<{ about: SiteAboutContent }>()
const emit = defineEmits<{ updated: [view: SiteAdminView] }>()

const toast = useToast()
const { isDark } = useTheme()

const form = ref<SiteAboutContent>({ ...props.about })
const error = ref('')
const saving = ref(false)

watch(
  () => props.about,
  (value) => {
    form.value = { ...value }
  },
  { deep: true },
)

function validate(): boolean {
  for (const section of SECTIONS) {
    if ([...form.value[section.key]].length > MAX_SECTION) {
      error.value = `${section.label}不能超过 ${MAX_SECTION} 个字符`
      return false
    }
  }
  error.value = ''
  return true
}

async function save() {
  if (!validate()) return
  saving.value = true
  try {
    const next = await updateAdminSiteAbout({ ...form.value })
    form.value = { ...next.about }
    emit('updated', next)
    toast.add({ severity: 'success', summary: '关于平台已保存', life: 3000 })
  } catch (e) {
    toast.add({
      severity: 'error',
      summary: '保存失败',
      detail: e instanceof ApiError ? e.message : '保存关于平台失败，请稍后再试',
      life: 4000,
    })
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <section class="about-panel" aria-labelledby="about-panel-title">
    <div class="about-panel__head">
      <div>
        <p class="about-panel__kicker">ABOUT PAGE</p>
        <h2 id="about-panel-title" class="about-panel__title">关于平台</h2>
      </div>
      <span class="about-panel__badge">MARKDOWN</span>
    </div>

    <Message severity="info" :closable="false">
      内容支持 Markdown，公开页会自动过滤危险 HTML；清空全部内容并保存，将恢复默认内容。
    </Message>

    <form class="about-panel__form" data-test="about-form" @submit.prevent="save">
      <details
        v-for="(section, index) in SECTIONS"
        :key="section.key"
        class="about-panel__section"
        :open="index === 0"
      >
        <summary>
          <span>{{ section.label }}</span>
          <span class="about-panel__len"
            >{{ [...form[section.key]].length }}/{{ MAX_SECTION }}</span
          >
        </summary>
        <MarkdownEditor
          v-model="form[section.key]"
          :data-test="`about-editor-${section.key}`"
          :theme="isDark ? 'dark' : 'light'"
          height="280px"
        />
      </details>

      <p v-if="error" class="about-panel__error" data-test="about-error" role="alert">
        {{ error }}
      </p>

      <div class="about-panel__actions">
        <Button
          type="submit"
          label="保存关于平台"
          icon="pi pi-check"
          :loading="saving"
          data-test="about-save"
        />
      </div>
    </form>
  </section>
</template>

<style scoped>
.about-panel {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-4);
}

.about-panel__head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--kapoj-space-3);
}

.about-panel__kicker {
  margin: 0;
  color: var(--kapoj-primary);
  font-family: var(--kapoj-font-mono);
  font-size: 10px;
  letter-spacing: 0.16em;
}

.about-panel__title {
  margin: 2px 0 0;
  color: var(--kapoj-text);
  font-size: 1.05rem;
}

.about-panel__badge {
  padding: 3px 10px;
  color: var(--kapoj-primary);
  font-family: var(--kapoj-font-mono);
  font-size: 10px;
  letter-spacing: 0.08em;
  background: var(--kapoj-primary-soft);
  border: 1px solid color-mix(in srgb, var(--kapoj-brand) 22%, transparent);
  border-radius: 999px;
}

.about-panel__form {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-3);
}

.about-panel__section {
  overflow: hidden;
  background: var(--kapoj-surface-raised);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-md);
}

.about-panel__section summary {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--kapoj-space-3);
  padding: var(--kapoj-space-3) var(--kapoj-space-4);
  color: var(--kapoj-text);
  font-weight: 600;
  cursor: pointer;
  list-style: none;
}

.about-panel__section summary::-webkit-details-marker {
  display: none;
}

.about-panel__section summary::before {
  margin-right: 8px;
  color: var(--kapoj-primary);
  content: '▸';
  transition: transform var(--kapoj-transition);
}

.about-panel__section[open] summary::before {
  transform: rotate(90deg);
}

.about-panel__section summary > span:first-child {
  flex: 1;
}

.about-panel__len {
  color: var(--kapoj-text-muted);
  font-family: var(--kapoj-font-mono);
  font-size: 10px;
  font-weight: 400;
}

.about-panel__section :deep(.md-editor) {
  border-top: 1px solid var(--kapoj-border);
  border-radius: 0;
}

.about-panel__error {
  margin: 0;
  color: var(--kapoj-danger);
  font-size: 12px;
}

.about-panel__actions {
  display: flex;
  justify-content: flex-end;
}

@media (max-width: 640px) {
  .about-panel__head {
    flex-direction: column;
  }
}
</style>
