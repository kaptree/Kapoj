import { beforeEach, describe, expect, it } from 'vitest'

import {
  codeDraftKey,
  editorSettingsKey,
  loadEditorSettings,
  saveEditorSettings,
} from './workspace'

describe('workspace storage keys', () => {
  beforeEach(() => localStorage.clear())

  it('keeps the legacy key without a user and isolates drafts by user otherwise', () => {
    expect(codeDraftKey('practice', 3, 'cpp')).toBe('kapoj:code:practice:3:cpp')
    expect(codeDraftKey('practice', 3, 'cpp', 0)).toBe('kapoj:code:practice:3:cpp')
    expect(codeDraftKey('practice', 3, 'cpp', 7)).toBe('kapoj:code:u:7:practice:3:cpp')
    expect(codeDraftKey('contest:5', 3, 'python3', 7)).toBe('kapoj:code:u:7:contest:5:3:python3')
    expect(codeDraftKey('practice', 3, 'cpp', 8)).not.toBe(codeDraftKey('practice', 3, 'cpp', 7))
  })

  it('round-trips editor settings and clamps invalid values', () => {
    expect(loadEditorSettings(7)).toEqual({ fontSize: 14, theme: 'dark', autoSave: true })
    saveEditorSettings({ fontSize: 18, theme: 'light', autoSave: false }, 7)
    expect(localStorage.getItem(editorSettingsKey(7))).not.toBeNull()
    expect(loadEditorSettings(7)).toEqual({ fontSize: 18, theme: 'light', autoSave: false })

    localStorage.setItem(editorSettingsKey(7), JSON.stringify({ fontSize: 99, theme: 'blue' }))
    expect(loadEditorSettings(7)).toEqual({ fontSize: 24, theme: 'dark', autoSave: true })
  })
})
