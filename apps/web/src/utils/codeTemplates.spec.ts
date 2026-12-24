import { describe, expect, it } from 'vitest'

import {
  customCodeTemplates,
  DEFAULT_CODE_TEMPLATES,
  MAX_CODE_TEMPLATE_BYTES,
  mergeCodeTemplates,
  validateCodeTemplates,
} from './codeTemplates'

describe('codeTemplates', () => {
  it('keeps only non-default custom templates', () => {
    const custom = customCodeTemplates({
      ...DEFAULT_CODE_TEMPLATES,
      python3: 'print(1)\n',
      java: '',
      go: DEFAULT_CODE_TEMPLATES.go,
    })
    expect(custom).toEqual({ python3: 'print(1)\n' })
  })

  it('merges server templates over defaults and ignores unknown keys', () => {
    const merged = mergeCodeTemplates({ python3: 'print(2)\n', ruby: 'puts 1', go: '' })
    expect(merged.python3).toBe('print(2)\n')
    expect(merged.go).toBe(DEFAULT_CODE_TEMPLATES.go)
    expect(merged).not.toHaveProperty('ruby')
  })

  it('validates per-template and total byte limits', () => {
    expect(validateCodeTemplates(DEFAULT_CODE_TEMPLATES)).toBe('')
    const tooLong = { ...DEFAULT_CODE_TEMPLATES, cpp: 'a'.repeat(MAX_CODE_TEMPLATE_BYTES + 1) }
    expect(validateCodeTemplates(tooLong)).toContain('16 KiB')
    const tooMuch = {
      c: 'a'.repeat(MAX_CODE_TEMPLATE_BYTES),
      cpp: 'b'.repeat(MAX_CODE_TEMPLATE_BYTES),
      python3: 'c'.repeat(MAX_CODE_TEMPLATE_BYTES),
      java: 'd'.repeat(MAX_CODE_TEMPLATE_BYTES),
      go: 'e'.repeat(MAX_CODE_TEMPLATE_BYTES),
    }
    expect(validateCodeTemplates(tooMuch)).toContain('64 KiB')
  })
})
