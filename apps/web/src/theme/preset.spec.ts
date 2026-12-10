import { describe, expect, it } from 'vitest'
import { KapojPreset } from './preset'

// The merged preset types every component section as optional, so the spec
// reads them through a permissive record with chained optional access.
type ComponentTokens = Record<string, { root?: { borderRadius?: string } } | undefined>

const components = (KapojPreset.components ?? {}) as ComponentTokens

describe('KapojPreset', () => {
  it('extends the component tokens', () => {
    expect(components.button?.root?.borderRadius).toBe('8px')
    for (const key of [
      'datatable',
      'dialog',
      'inputtext',
      'select',
      'textarea',
      'tag',
      'tabs',
      'paginator',
      'drawer',
      'tooltip',
      'message',
      'toast',
      'menu',
      'avatar',
    ]) {
      expect(components[key]).toBeDefined()
    }
    expect(components.dialog?.root?.borderRadius).toBe('14px')
    expect(components.inputtext?.root?.borderRadius).toBe('8px')
    expect(components.tag?.root?.borderRadius).toBe('6px')
  })
})
