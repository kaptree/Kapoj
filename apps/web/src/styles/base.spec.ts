import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'

const baseCss = readFileSync('src/styles/base.css', 'utf8')

describe('global CSS utilities', () => {
  it('ships a visually-hidden utility for components with scoped styles', () => {
    expect(baseCss).toMatch(
      /\.visually-hidden\s*\{[^}]*position:\s*absolute;[^}]*clip:\s*rect\(0,\s*0,\s*0,\s*0\);/s,
    )
  })
})
