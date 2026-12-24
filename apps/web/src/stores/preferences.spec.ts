import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { getPreferences, updatePreferences } from '@/api/preferences'
import { setThemeMode, THEME_STORAGE_KEY } from '@/theme/theme'
import { DEFAULT_CODE_TEMPLATES } from '@/utils/codeTemplates'
import { usePreferencesStore } from './preferences'

const auth = vi.hoisted(() => ({ isLoggedIn: true }))

vi.mock('@/stores/auth', () => ({ useAuthStore: () => auth }))
vi.mock('@/api/preferences', () => ({
  getPreferences: vi.fn(),
  updatePreferences: vi.fn(),
}))

function serverPrefs(overrides: Record<string, unknown> = {}) {
  return {
    theme: 'light' as const,
    defaultLanguage: 'python3' as const,
    codeTemplates: { python3: 'print("hi")\n' },
    ...overrides,
  }
}

beforeEach(() => {
  localStorage.clear()
  setThemeMode('dark')
  setActivePinia(createPinia())
  auth.isLoggedIn = true
  vi.mocked(getPreferences).mockReset()
  vi.mocked(updatePreferences).mockReset()
  vi.mocked(getPreferences).mockResolvedValue(serverPrefs())
  vi.mocked(updatePreferences).mockImplementation(async (input) => ({
    theme: input.theme,
    defaultLanguage: input.defaultLanguage,
    codeTemplates: input.codeTemplates ?? {},
  }))
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('usePreferencesStore', () => {
  it('loads server preferences, applies theme and merges templates', async () => {
    const store = usePreferencesStore()

    await store.load()

    expect(getPreferences).toHaveBeenCalledTimes(1)
    expect(store.theme).toBe('light')
    expect(store.defaultLanguage).toBe('python3')
    expect(store.templateFor('python3')).toBe('print("hi")\n')
    expect(store.templateFor('cpp')).toBe(DEFAULT_CODE_TEMPLATES.cpp)
    expect(localStorage.getItem(THEME_STORAGE_KEY)).toBe('light')
    expect(store.loaded).toBe(true)
  })

  it('saves custom templates without sending defaults', async () => {
    const store = usePreferencesStore()
    await store.load()

    await store.save({
      theme: 'dark',
      defaultLanguage: 'go',
      codeTemplates: { go: 'package main\n', c: DEFAULT_CODE_TEMPLATES.c },
    })

    expect(updatePreferences).toHaveBeenCalledWith({
      theme: 'dark',
      defaultLanguage: 'go',
      codeTemplates: { go: 'package main\n', c: DEFAULT_CODE_TEMPLATES.c },
    })
    expect(store.theme).toBe('dark')
    expect(store.defaultLanguage).toBe('go')
    expect(store.templateFor('go')).toBe('package main\n')
  })

  it('syncs theme changes to the account when logged in, but not for guests', async () => {
    const store = usePreferencesStore()
    await store.load()
    vi.mocked(updatePreferences).mockClear()

    store.setTheme('dark')

    expect(store.theme).toBe('dark')
    expect(localStorage.getItem(THEME_STORAGE_KEY)).toBe('dark')
    expect(updatePreferences).toHaveBeenCalledWith(
      expect.objectContaining({
        theme: 'dark',
        defaultLanguage: 'python3',
        codeTemplates: { python3: 'print("hi")\n' },
      }),
    )

    auth.isLoggedIn = false
    vi.mocked(updatePreferences).mockClear()
    store.toggleTheme()
    expect(store.theme).toBe('light')
    expect(updatePreferences).not.toHaveBeenCalled()
  })

  it('does not request preferences for guests and resets on reset()', async () => {
    auth.isLoggedIn = false
    const store = usePreferencesStore()
    await store.load()
    expect(getPreferences).not.toHaveBeenCalled()

    auth.isLoggedIn = true
    await store.load()
    expect(store.defaultLanguage).toBe('python3')
    store.reset()
    expect(store.defaultLanguage).toBe('cpp')
    expect(store.templateFor('python3')).toBe(DEFAULT_CODE_TEMPLATES.python3)
    expect(store.loaded).toBe(false)
  })
})
