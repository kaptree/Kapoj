import { defineStore } from 'pinia'
import { ref } from 'vue'

import * as preferencesApi from '@/api/preferences'
import type { UserPreferences, UserPreferencesInput } from '@/api/types'
import { useAuthStore } from '@/stores/auth'
import { useTheme, type ThemeMode } from '@/theme/theme'
import {
  customCodeTemplates,
  DEFAULT_CODE_TEMPLATES,
  isCodeSubmissionLanguage,
  mergeCodeTemplates,
} from '@/utils/codeTemplates'
import type { CodeSubmissionLanguage } from '@/utils/submission'

export const usePreferencesStore = defineStore('preferences', () => {
  const auth = useAuthStore()
  const themeApi = useTheme()
  const theme = ref<ThemeMode>(themeApi.theme.value)
  const defaultLanguage = ref<CodeSubmissionLanguage>('cpp')
  const templates = ref<Record<CodeSubmissionLanguage, string>>({ ...DEFAULT_CODE_TEMPLATES })
  const loaded = ref(false)
  const loading = ref(false)
  const saving = ref(false)
  const error = ref('')
  let loadTask: Promise<void> | null = null

  function resetCodePreferences() {
    defaultLanguage.value = 'cpp'
    templates.value = { ...DEFAULT_CODE_TEMPLATES }
    loaded.value = false
    error.value = ''
  }

  function reset() {
    resetCodePreferences()
    loadTask = null
  }

  function apply(view: UserPreferences) {
    theme.value = view.theme === 'light' ? 'light' : 'dark'
    themeApi.setTheme(theme.value)
    defaultLanguage.value = isCodeSubmissionLanguage(view.defaultLanguage)
      ? view.defaultLanguage
      : 'cpp'
    templates.value = mergeCodeTemplates(view.codeTemplates)
    loaded.value = true
  }

  function currentInput(themeOverride?: ThemeMode): UserPreferencesInput {
    return {
      theme: themeOverride ?? theme.value,
      defaultLanguage: defaultLanguage.value,
      codeTemplates: customCodeTemplates(templates.value),
    }
  }

  async function doLoad() {
    loading.value = true
    error.value = ''
    try {
      const data = await preferencesApi.getPreferences()
      if (!auth.isLoggedIn) {
        resetCodePreferences()
        return
      }
      apply(data)
    } catch (e) {
      error.value = e instanceof Error ? e.message : '加载偏好设置失败，请稍后再试'
    } finally {
      loading.value = false
    }
  }

  function load(): Promise<void> {
    if (!auth.isLoggedIn) {
      resetCodePreferences()
      return Promise.resolve()
    }
    if (loadTask) return loadTask
    loadTask = doLoad().finally(() => {
      loadTask = null
    })
    return loadTask
  }

  async function save(input: UserPreferencesInput): Promise<UserPreferences> {
    saving.value = true
    error.value = ''
    try {
      const data = await preferencesApi.updatePreferences(input)
      apply(data)
      return data
    } catch (e) {
      error.value = e instanceof Error ? e.message : '保存偏好设置失败，请稍后再试'
      throw e
    } finally {
      saving.value = false
    }
  }

  /** Applies a theme locally without touching the server (preference form preview). */
  function previewTheme(mode: ThemeMode) {
    theme.value = mode
    themeApi.setTheme(mode)
  }

  /** Applies a theme immediately; logged-in users sync the choice to the account. */
  function setTheme(mode: ThemeMode) {
    previewTheme(mode)
    if (!auth.isLoggedIn) return
    void preferencesApi.updatePreferences(currentInput(mode)).catch(() => undefined)
  }

  function toggleTheme() {
    setTheme(theme.value === 'dark' ? 'light' : 'dark')
  }

  function templateFor(language: CodeSubmissionLanguage): string {
    return templates.value[language] || DEFAULT_CODE_TEMPLATES[language]
  }

  return {
    theme,
    defaultLanguage,
    templates,
    loaded,
    loading,
    saving,
    error,
    load,
    save,
    previewTheme,
    setTheme,
    toggleTheme,
    templateFor,
    reset,
  }
})
