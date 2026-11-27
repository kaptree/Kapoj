import { describe, expect, it, vi } from 'vitest'

import { useSidebarState } from './useSidebarState'

describe('useSidebarState', () => {
  it('reads and persists the mode', () => {
    const storage = {
      getItem: vi.fn(() => 'collapsed'),
      setItem: vi.fn(),
    }
    const { mode, expand, hide } = useSidebarState(storage)

    expect(mode.value).toBe('collapsed')
    expand()
    expect(mode.value).toBe('expanded')
    expect(storage.setItem).toHaveBeenLastCalledWith('kapoj.sidebar.mode', 'expanded')
    hide()
    expect(mode.value).toBe('hidden')
    expect(storage.setItem).toHaveBeenLastCalledWith('kapoj.sidebar.mode', 'hidden')
  })

  it('falls back to expanded for invalid or throwing storage', () => {
    const storage = {
      getItem: () => 'bogus',
      setItem: () => {
        throw new Error('quota')
      },
    }
    const { mode, collapse } = useSidebarState(storage)

    expect(mode.value).toBe('expanded')
    expect(() => collapse()).not.toThrow()
    expect(mode.value).toBe('collapsed')
  })

  it('falls back to memory when the global localStorage getter throws', () => {
    const original = Object.getOwnPropertyDescriptor(window, 'localStorage')
    Object.defineProperty(window, 'localStorage', {
      configurable: true,
      get() {
        throw new Error('blocked')
      },
    })
    try {
      const { mode, collapse } = useSidebarState()
      expect(mode.value).toBe('expanded')
      expect(() => collapse()).not.toThrow()
      expect(mode.value).toBe('collapsed')
    } finally {
      if (original) Object.defineProperty(window, 'localStorage', original)
      else Reflect.deleteProperty(window, 'localStorage')
    }
  })

  it('works in memory when no storage is available', () => {
    const { mode, collapse } = useSidebarState(null)

    expect(mode.value).toBe('expanded')
    collapse()
    expect(mode.value).toBe('collapsed')
  })

  it('toggles between expanded and collapsed and restores from hidden', () => {
    const storage = {
      getItem: () => null,
      setItem: vi.fn(),
    }
    const { mode, toggleCollapsed, hide } = useSidebarState(storage)

    toggleCollapsed()
    expect(mode.value).toBe('collapsed')
    toggleCollapsed()
    expect(mode.value).toBe('expanded')
    hide()
    toggleCollapsed()
    expect(mode.value).toBe('expanded')
  })
})
