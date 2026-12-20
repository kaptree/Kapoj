export const MAX_CODE_BYTES = 65536
export const MAX_STDIN_BYTES = 65536

export const EDITOR_FONT_SIZES = [12, 13, 14, 15, 16, 18, 20, 22, 24] as const

export type EditorTheme = 'dark' | 'light'

export interface EditorSettings {
  fontSize: number
  theme: EditorTheme
  autoSave: boolean
}

export const DEFAULT_EDITOR_SETTINGS: EditorSettings = {
  fontSize: 14,
  theme: 'dark',
  autoSave: true,
}

function ownerScope(userId?: number | null): string {
  return userId != null && Number.isInteger(userId) && userId > 0 ? `u:${userId}` : ''
}

/**
 * Keeps the historical practice/contest key when no user id is available
 * (standalone tests and pre-login boot) and adds a user segment for real
 * sessions so drafts never leak between accounts on the same browser.
 */
export function codeDraftKey(
  scope: string,
  problemId: number,
  language: string,
  userId?: number | null,
): string {
  const owner = ownerScope(userId)
  const base = `kapoj:code:${owner ? `${owner}:` : ''}${scope}:${problemId}:${language}`
  return base
}

export function editorSettingsKey(userId?: number | null): string {
  const owner = ownerScope(userId)
  return `kapoj:editor:settings:${owner || 'guest'}`
}

export function loadEditorSettings(userId?: number | null): EditorSettings {
  try {
    const raw = localStorage.getItem(editorSettingsKey(userId))
    if (!raw) return { ...DEFAULT_EDITOR_SETTINGS }
    const parsed = JSON.parse(raw) as Partial<EditorSettings>
    return {
      fontSize:
        typeof parsed.fontSize === 'number' && Number.isFinite(parsed.fontSize)
          ? Math.min(Math.max(Math.round(parsed.fontSize), 12), 24)
          : DEFAULT_EDITOR_SETTINGS.fontSize,
      theme: parsed.theme === 'light' ? 'light' : 'dark',
      autoSave: parsed.autoSave !== false,
    }
  } catch {
    return { ...DEFAULT_EDITOR_SETTINGS }
  }
}

export function saveEditorSettings(settings: EditorSettings, userId?: number | null): void {
  try {
    localStorage.setItem(editorSettingsKey(userId), JSON.stringify(settings))
  } catch {
    // Private browsing or a full quota must not block editing.
  }
}
