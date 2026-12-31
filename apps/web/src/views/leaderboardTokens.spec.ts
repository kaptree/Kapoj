import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'

const source = readFileSync('src/views/LeaderboardView.vue', 'utf8')

describe('leaderboard board accents', () => {
  it('reads every board accent from theme tokens instead of fixed hex values', () => {
    expect(source).not.toMatch(/accent:\s*'#/)
    expect(source).toContain("accent: 'var(--kapoj-primary)'")
  })
})
