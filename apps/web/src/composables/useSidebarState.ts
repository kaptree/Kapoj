import { ref } from 'vue'

export type SidebarMode = 'expanded' | 'collapsed' | 'hidden'

export interface SidebarStorage {
  getItem(key: string): string | null
  setItem(key: string, value: string): void
}

const STORAGE_KEY = 'kapoj.sidebar.mode'
const MODES: readonly SidebarMode[] = ['expanded', 'collapsed', 'hidden']

function defaultStorage(): SidebarStorage | null {
  try {
    return typeof localStorage === 'undefined' ? null : localStorage
  } catch {
    return null
  }
}

function readMode(storage: SidebarStorage | null): SidebarMode {
  if (!storage) return 'expanded'
  try {
    const value = storage.getItem(STORAGE_KEY)
    return MODES.includes(value as SidebarMode) ? (value as SidebarMode) : 'expanded'
  } catch {
    return 'expanded'
  }
}

/**
 * Shared desktop sidebar preference. Storage failures degrade to an
 * in-memory preference for the current session.
 */
export function useSidebarState(storage: SidebarStorage | null = defaultStorage()) {
  const mode = ref<SidebarMode>(readMode(storage))

  function setMode(next: SidebarMode) {
    mode.value = next
    if (!storage) return
    try {
      storage.setItem(STORAGE_KEY, next)
    } catch {
      // Ignore quota/privacy-mode failures; the current session still works.
    }
  }

  function collapse() {
    setMode('collapsed')
  }

  function expand() {
    setMode('expanded')
  }

  function hide() {
    setMode('hidden')
  }

  function toggleCollapsed() {
    setMode(mode.value === 'expanded' ? 'collapsed' : 'expanded')
  }

  return { mode, collapse, expand, hide, toggleCollapsed }
}
