<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import Button from 'primevue/button'
import Select from 'primevue/select'
import Textarea from 'primevue/textarea'
import { useToast } from 'primevue/usetoast'

import { ApiError } from '@/api/http'
import AppErrorState from '@/components/ui/AppErrorState.vue'
import AppLoadingState from '@/components/ui/AppLoadingState.vue'
import AppPageHeader from '@/components/ui/AppPageHeader.vue'
import AppSurface from '@/components/ui/AppSurface.vue'
import { usePreferencesStore } from '@/stores/preferences'
import type { ThemeMode } from '@/theme/theme'
import {
  CODE_TEMPLATE_LANGUAGES,
  customCodeTemplates,
  DEFAULT_CODE_TEMPLATES,
  MAX_CODE_TEMPLATE_BYTES,
  templateByteLength,
  validateCodeTemplates,
} from '@/utils/codeTemplates'
import { languageLabel, type CodeSubmissionLanguage } from '@/utils/submission'

const pref = usePreferencesStore()
const toast = useToast()

const THEME_OPTIONS: { value: ThemeMode; label: string; description: string; icon: string }[] = [
  { value: 'light', label: '亮色模式', description: '浅色背景，适合白天使用', icon: 'pi pi-sun' },
  { value: 'dark', label: '暗色模式', description: '深色背景，适合夜间使用', icon: 'pi pi-moon' },
]
const languageOptions = CODE_TEMPLATE_LANGUAGES.map((value) => ({
  value,
  label: languageLabel(value),
}))

const activeLanguage = ref<CodeSubmissionLanguage>('cpp')
const formTheme = ref<ThemeMode>('dark')
const formDefaultLanguage = ref<CodeSubmissionLanguage>('cpp')
const formTemplates = ref<Record<CodeSubmissionLanguage, string>>({ ...DEFAULT_CODE_TEMPLATES })
const activeTemplate = computed({
  get: () => formTemplates.value[activeLanguage.value],
  set: (value: string) => {
    formTemplates.value[activeLanguage.value] = value
  },
})

const saving = computed(() => pref.saving)
const loading = computed(() => pref.loading)
const loaded = computed(() => pref.loaded)
const loadError = computed(() => pref.error)
const activeBytes = computed(() => templateByteLength(activeTemplate.value))
const activeLabel = computed(() => languageLabel(activeLanguage.value))

function syncForm() {
  formTheme.value = pref.theme
  formDefaultLanguage.value = pref.defaultLanguage
  formTemplates.value = { ...pref.templates }
}

onMounted(async () => {
  await pref.load()
  if (pref.loaded) syncForm()
})

watch(
  () => pref.loaded,
  (isLoaded) => {
    if (isLoaded) syncForm()
  },
)

function selectTheme(mode: ThemeMode) {
  formTheme.value = mode
  pref.previewTheme(mode)
}

function retryLoad() {
  void pref.load()
}

function restoreDefaultTemplate() {
  formTemplates.value[activeLanguage.value] = DEFAULT_CODE_TEMPLATES[activeLanguage.value]
}

async function save() {
  const templateError = validateCodeTemplates(formTemplates.value)
  if (templateError) {
    toast.add({ severity: 'error', summary: '模板校验失败', detail: templateError, life: 4000 })
    return
  }
  try {
    await pref.save({
      theme: formTheme.value,
      defaultLanguage: formDefaultLanguage.value,
      codeTemplates: customCodeTemplates(formTemplates.value),
    })
    toast.add({ severity: 'success', summary: '偏好设置已保存', life: 3000 })
  } catch (e) {
    toast.add({
      severity: 'error',
      summary: '保存失败',
      detail: e instanceof ApiError ? e.message : '保存偏好设置失败，请稍后再试',
      life: 4000,
    })
  }
}
</script>

<template>
  <div class="preferences-page">
    <AppPageHeader
      eyebrow="ACCOUNT // PREFERENCES"
      title="偏好设置"
      description="选择主题、默认编程语言，并为每种语言保存初始代码模板；偏好会同步到你的账号。"
    >
      <template #actions>
        <Button
          label="保存偏好"
          icon="pi pi-check"
          :loading="saving"
          data-test="save-preferences-top"
          @click="save"
        />
      </template>
    </AppPageHeader>

    <AppSurface v-if="loading && !loaded" padding="lg">
      <AppLoadingState label="正在加载偏好设置" />
    </AppSurface>

    <AppSurface v-else-if="loadError && !loaded" padding="lg">
      <AppErrorState :description="loadError" @retry="retryLoad" />
    </AppSurface>

    <template v-else>
      <AppSurface padding="lg" class="pref-section">
        <div class="pref-section__head">
          <h2>外观</h2>
          <p>选择站点主题，切换后立即生效。</p>
        </div>
        <div class="theme-options" role="radiogroup" aria-label="主题模式">
          <button
            v-for="option in THEME_OPTIONS"
            :key="option.value"
            type="button"
            class="theme-option"
            :class="{ 'is-selected': formTheme === option.value }"
            role="radio"
            :aria-checked="formTheme === option.value"
            :data-test="`theme-${option.value}`"
            @click="selectTheme(option.value)"
          >
            <i :class="option.icon" aria-hidden="true" />
            <span class="theme-option__copy">
              <strong>{{ option.label }}</strong>
              <small>{{ option.description }}</small>
            </span>
          </button>
        </div>
      </AppSurface>

      <AppSurface padding="lg" class="pref-section">
        <div class="pref-section__head">
          <h2>代码偏好</h2>
          <p>打开提交代码页和在线编写页时默认选中的编程语言。</p>
        </div>
        <div class="pref-field">
          <label for="pref-default-language">默认编程语言</label>
          <Select
            v-model="formDefaultLanguage"
            input-id="pref-default-language"
            :options="languageOptions"
            option-label="label"
            option-value="value"
            data-test="default-language"
          />
        </div>
      </AppSurface>

      <AppSurface padding="lg" class="pref-section">
        <div class="pref-section__head">
          <h2>代码模板</h2>
          <p>仅在浏览器没有保存过对应语言草稿时作为初始代码，已有草稿不会被覆盖。</p>
        </div>
        <div class="template-tabs" role="tablist" aria-label="代码模板语言">
          <button
            v-for="lang in CODE_TEMPLATE_LANGUAGES"
            :key="lang"
            type="button"
            class="template-tab"
            :class="{ 'is-active': activeLanguage === lang }"
            role="tab"
            :aria-selected="activeLanguage === lang"
            :data-test="`template-tab-${lang}`"
            @click="activeLanguage = lang"
          >
            {{ languageLabel(lang) }}
          </button>
        </div>
        <Textarea
          v-model="activeTemplate"
          class="template-editor"
          :aria-label="`${activeLabel} 代码模板`"
          rows="12"
          spellcheck="false"
          data-test="template-editor"
        />
        <div class="template-meta">
          <span :class="{ 'is-over': activeBytes > MAX_CODE_TEMPLATE_BYTES }">
            {{ activeLabel }} · {{ activeBytes }} / {{ MAX_CODE_TEMPLATE_BYTES }} 字节
          </span>
          <Button
            type="button"
            label="恢复默认模板"
            size="small"
            severity="secondary"
            text
            data-test="reset-template"
            @click="restoreDefaultTemplate"
          />
        </div>
      </AppSurface>

      <div class="preferences-actions">
        <Button
          label="保存偏好"
          icon="pi pi-check"
          :loading="saving"
          data-test="save-preferences"
          @click="save"
        />
      </div>
    </template>
  </div>
</template>

<style scoped>
.preferences-page {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-4);
  max-width: 920px;
}

.pref-section {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-4);
}

.pref-section__head h2 {
  margin: 0;
  color: var(--kapoj-text);
  font-size: 1rem;
  font-weight: 650;
}

.pref-section__head p {
  margin: var(--kapoj-space-1) 0 0;
  color: var(--kapoj-text-muted);
  font-size: 12px;
}

.theme-options {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--kapoj-space-3);
}

.theme-option {
  display: flex;
  align-items: center;
  gap: var(--kapoj-space-3);
  padding: var(--kapoj-space-3) var(--kapoj-space-4);
  color: var(--kapoj-text-secondary);
  text-align: left;
  cursor: pointer;
  background: var(--kapoj-bg-elevated);
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-md);
  transition:
    border-color var(--kapoj-transition),
    background-color var(--kapoj-transition);
}

.theme-option:hover {
  border-color: var(--kapoj-border-strong);
}

.theme-option.is-selected {
  color: var(--kapoj-text);
  background: var(--kapoj-primary-soft);
  border-color: color-mix(in srgb, var(--kapoj-primary) 50%, var(--kapoj-border));
}

.theme-option > i {
  font-size: 1.1rem;
  color: var(--kapoj-primary);
}

.theme-option__copy {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.theme-option__copy strong {
  font-size: 0.9rem;
}

.theme-option__copy small {
  color: var(--kapoj-text-muted);
  font-size: 12px;
}

.pref-field {
  display: flex;
  flex-direction: column;
  gap: var(--kapoj-space-2);
  max-width: 280px;
}

.pref-field label {
  color: var(--kapoj-text-secondary);
  font-size: 12px;
  font-weight: 600;
}

.template-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: var(--kapoj-space-1);
}

.template-tab {
  padding: 6px 12px;
  color: var(--kapoj-text-secondary);
  font-size: 13px;
  cursor: pointer;
  background: transparent;
  border: 1px solid var(--kapoj-border);
  border-radius: var(--kapoj-radius-sm);
}

.template-tab:hover {
  border-color: var(--kapoj-border-strong);
}

.template-tab.is-active {
  color: var(--kapoj-primary);
  background: var(--kapoj-primary-soft);
  border-color: color-mix(in srgb, var(--kapoj-primary) 40%, var(--kapoj-border));
}

.template-editor {
  width: 100%;
  font-family: var(--kapoj-font-mono);
  font-size: 13px;
  line-height: 1.6;
}

.template-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: var(--kapoj-space-2);
  color: var(--kapoj-text-muted);
  font-size: 12px;
}

.template-meta .is-over {
  color: var(--kapoj-danger);
}

.preferences-actions {
  display: flex;
  justify-content: flex-end;
}

@media (max-width: 640px) {
  .theme-options {
    grid-template-columns: minmax(0, 1fr);
  }

  .pref-field {
    max-width: none;
  }

  .preferences-actions :deep(.p-button) {
    width: 100%;
  }
}
</style>
