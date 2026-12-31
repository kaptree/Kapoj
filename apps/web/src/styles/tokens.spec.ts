/// <reference types="node" />
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

// `?raw` imports of CSS are stubbed to an empty string by Vitest's default
// CSS handling, so read the stylesheet directly to assert on its source text.
const tokens = readFileSync(resolve(process.cwd(), 'src/styles/tokens.css'), 'utf8')

const required = [
  '--kapoj-kapo:',
  '--kapoj-kapo-strong:',
  '--kapoj-kapo-text:',
  '--kapoj-kapo-soft:',
  '--kapoj-silver:',
  '--kapoj-silver-strong:',
  '--kapoj-ink:',
  '--kapoj-manga-line:',
  '--kapoj-manga-dot:',
  '--kapoj-sticker-shadow:',
]

describe('companion tokens', () => {
  it('defines every companion token in both themes', () => {
    for (const token of required) {
      expect(tokens.split(token).length - 1).toBeGreaterThanOrEqual(2)
    }
  })
})

describe('visual upgrade tokens', () => {
  it('defines the visual-upgrade tokens in both themes', () => {
    const upgradeRequired = [
      '--kapoj-radius-xl:',
      '--kapoj-shadow-xs:',
      '--kapoj-shadow-lg:',
      '--kapoj-aura-primary:',
      '--kapoj-aura-kapo:',
      '--kapoj-grid-dot:',
    ]
    for (const token of upgradeRequired) {
      expect(tokens.split(token).length - 1).toBeGreaterThanOrEqual(2)
    }
  })
})

describe('indigo primary tokens', () => {
  it('uses the indigo primary in dark and light themes without the old teal', () => {
    expect(tokens).toContain('--kapoj-primary: #5b8cff;')
    expect(tokens).toContain('--kapoj-primary: #2563eb;')
    expect(tokens).not.toContain('#35cfe0')
    expect(tokens).not.toContain('#0797a6')
  })
})
