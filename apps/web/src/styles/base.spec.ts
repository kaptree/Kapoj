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

describe('component state feedback', () => {
  it('gives buttons a subtle press feedback that is disabled-aware', () => {
    expect(baseCss).toMatch(
      /\.p-button:active:not\(:disabled\)\s*\{[^}]*transform:\s*translateY\(1px\);/s,
    )
  })

  it('uses the theme shadow token for card elevation so light mode is not heavy', () => {
    const preset = readFileSync('src/theme/preset.ts', 'utf8')
    expect(preset).toMatch(/card:\s*\{\s*root:\s*\{[^}]*shadow:\s*'var\(--kapoj-shadow-sm\)'/s)
  })
})

describe('reduced motion', () => {
  it('neutralises transitions and animations on every element, overriding runtime PrimeVue rules', () => {
    expect(baseCss).toMatch(
      /@media \(prefers-reduced-motion: reduce\)\s*\{\s*\*,\s*\*::before,\s*\*::after\s*\{[^}]*animation-duration:\s*0\.01ms\s*!important;[^}]*transition-duration:\s*0\.01ms\s*!important;/s,
    )
  })

  it('cancels the button press shift under reduced motion, after the press rule so it wins', () => {
    const press = baseCss.indexOf('.p-button:active:not(:disabled)')
    const media = baseCss.indexOf('@media (prefers-reduced-motion: reduce)')
    expect(press).toBeGreaterThan(-1)
    expect(media).toBeGreaterThan(press)
    expect(baseCss).toMatch(
      /@media \(prefers-reduced-motion: reduce\)\s*\{[^@]*transform:\s*none\s*!important;/s,
    )
  })
})
