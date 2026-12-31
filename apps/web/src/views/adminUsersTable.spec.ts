import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'

const source = readFileSync('src/views/AdminUsersView.vue', 'utf8')

describe('admin users table layout', () => {
  it('keeps body cells on one line so rows do not grow tall when content wraps', () => {
    expect(source).toMatch(
      /\.admin-users__table :deep\(\.p-datatable-tbody > tr > td\)\s*\{[^}]*white-space:\s*nowrap;/s,
    )
  })

  it('keeps row action buttons on one line so the actions cell does not stack them', () => {
    expect(source).toMatch(/\.row-actions\s*\{[^}]*flex-wrap:\s*nowrap;/s)
  })
})
