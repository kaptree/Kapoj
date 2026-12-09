import { expect, test, type Page } from '@playwright/test'

const adminUser = process.env.E2E_ADMIN_USER ?? 'm2badmin'
const adminPassword = process.env.E2E_ADMIN_PASSWORD ?? 'correct-horse'
const solverUser = process.env.E2E_SOLVER_USER ?? 'm2bsolver1'
const solverPassword = process.env.E2E_SOLVER_PASSWORD ?? 'correct-horse'

async function login(page: Page, account: string, password: string) {
  await page.goto('/login')
  await page.getByLabel('用户名或邮箱').fill(account)
  await page.getByLabel('密码').fill(password)
  await page.getByRole('button', { name: '登录' }).click()
  await expect(page).toHaveURL('/')
}

test.describe('platform layout', () => {
  test.use({ viewport: { width: 1440, height: 900 } })

  test('admin sidebar footer does not paint over navigation items', async ({ page }) => {
    await login(page, adminUser, adminPassword)
    await page.goto('/admin/users')
    await expect(page.getByRole('heading', { name: '用户管理' })).toBeVisible()

    const layout = await page.evaluate(() => {
      const nav = document.querySelector('#app-sidebar-nav') as HTMLElement
      const footer = document.querySelector('.app-sidebar__footer') as HTMLElement
      const footerRect = footer.getBoundingClientRect()

      const footerHitsNav = document
        .elementsFromPoint(
          footerRect.left + footerRect.width / 2,
          footerRect.top + footerRect.height / 2,
        )
        .some((el) => el.closest('.admin-nav__item') !== null)

      nav.scrollTop = nav.scrollHeight
      const navRect = nav.getBoundingClientRect()
      const lastLink = [...document.querySelectorAll('.admin-nav__item')].pop() as HTMLElement
      const lastRect = lastLink.getBoundingClientRect()
      const lastHits = document
        .elementsFromPoint(lastRect.left + lastRect.width / 2, lastRect.top + lastRect.height / 2)
        .some((el) => el.closest('.admin-nav__item') === lastLink)

      return {
        footerHitsNav,
        footerTop: footerRect.top,
        footerBottom: footerRect.bottom,
        viewportHeight: window.innerHeight,
        navOverflowY: getComputedStyle(nav).overflowY,
        lastVisible: lastRect.top >= navRect.top - 1 && lastRect.bottom <= navRect.bottom + 1,
        lastHits,
      }
    })

    expect(layout.footerHitsNav).toBe(false)
    expect(layout.navOverflowY).toBe('auto')
    expect(layout.footerTop).toBeGreaterThan(0)
    expect(layout.footerBottom).toBeLessThanOrEqual(layout.viewportHeight)
    expect(layout.lastVisible).toBe(true)
    expect(layout.lastHits).toBe(true)
  })

  test('companion note uses an informational accent, not the danger color', async ({ page }) => {
    await login(page, solverUser, solverPassword)
    await page.goto('/problems')
    const note = page.locator('.companion-note').first()
    await expect(note).toBeVisible()

    const colors = await note.evaluate((el) => {
      const probe = document.createElement('div')
      probe.style.borderLeftColor = 'var(--kapoj-kapo)'
      probe.style.borderLeftWidth = '3px'
      document.body.append(probe)
      const danger = getComputedStyle(probe).borderLeftColor
      const border = getComputedStyle(el).borderLeftColor
      probe.remove()
      return { border, danger }
    })

    expect(colors.border).not.toBe(colors.danger)
  })

  test('difficulty labels keep the same band format on list and detail pages', async ({ page }) => {
    await login(page, solverUser, solverPassword)

    const format = /^(\d+ · (入门|普及|提高|省选|NOI)|未知)$/

    await page.goto('/problems')
    const listTags = page.locator('.app-difficulty-tag')
    await expect(listTags.first()).toBeVisible()
    for (const text of (await listTags.allInnerTexts()).slice(0, 10)) {
      expect(text.trim()).toMatch(format)
    }

    await page.goto('/problems/1')
    const detail = page.locator('.app-difficulty-tag').first()
    await expect(detail).toBeVisible()
    expect((await detail.innerText()).trim()).toMatch(format)
  })

  test('companion dock only captures pointer events on its own controls', async ({ page }) => {
    await login(page, solverUser, solverPassword)
    await page.goto('/submissions')
    const dock = page.locator('.companion-dock')
    await expect(dock).toBeVisible()

    const events = await dock.evaluate((el) => {
      const character = el.querySelector('.companion-dock__character') as HTMLElement
      return {
        dock: getComputedStyle(el).pointerEvents,
        character: getComputedStyle(character).pointerEvents,
      }
    })

    expect(events.dock).toBe('none')
    expect(events.character).toBe('auto')
  })

  test('companion dock can be dragged and remembers its position', async ({ page }) => {
    await login(page, solverUser, solverPassword)
    await page.goto('/submissions')
    const dock = page.locator('.companion-dock')
    await expect(dock).toBeVisible()
    const before = await dock.boundingBox()
    const handle = await page.locator('.companion-dock__character').boundingBox()
    if (!before || !handle) throw new Error('companion dock not measurable')

    const startX = handle.x + handle.width / 2
    const startY = handle.y + handle.height / 2
    await page.mouse.move(startX, startY)
    await page.mouse.down()
    await page.mouse.move(startX - 160, startY - 120, { steps: 8 })
    await page.mouse.up()

    const after = await dock.boundingBox()
    if (!after) throw new Error('companion dock missing after drag')
    expect(after.x).toBeLessThan(before.x - 100)
    expect(after.y).toBeLessThan(before.y - 80)

    await page.reload()
    await expect(page.locator('.companion-dock')).toBeVisible()
    const restored = await page.locator('.companion-dock').boundingBox()
    if (!restored) throw new Error('companion dock missing after reload')
    expect(Math.abs(restored.x - after.x)).toBeLessThan(3)
    expect(Math.abs(restored.y - after.y)).toBeLessThan(3)

    await page.locator('.companion-dock__character').focus()
    await page.keyboard.press('ArrowLeft')
    const afterKey = await page.locator('.companion-dock').boundingBox()
    if (!afterKey) throw new Error('companion dock missing after keyboard move')
    expect(afterKey.x).toBeLessThanOrEqual(restored.x - 8)
  })

  test('leaderboard full rankings start collapsed and expand from a card', async ({ page }) => {
    await login(page, solverUser, solverPassword)
    await page.goto('/leaderboard')

    const body = page.locator('#full-rankings-body')
    const toggle = page.locator('[data-test="toggle-full-rankings"]')
    await expect(toggle).toHaveAttribute('aria-expanded', 'false')
    await expect(body).toBeHidden()

    await page.locator('[data-board="wealth"]').click()
    await expect(body).toBeVisible()
    await expect(toggle).toHaveAttribute('aria-expanded', 'true')

    await toggle.click()
    await expect(body).toBeHidden()
  })

  test('sparse card grids fill their row without a large trailing gap', async ({ page }) => {
    const trailingGap = (selector: string, item: string) =>
      page.evaluate(
        ({ selector, item }) => {
          const grid = document.querySelector(selector) as HTMLElement
          const cards = [...grid.querySelectorAll(item)] as HTMLElement[]
          if (!cards.length) return -1
          const gridRect = grid.getBoundingClientRect()
          const lastRect = cards[cards.length - 1].getBoundingClientRect()
          return Math.round(gridRect.right - lastRect.right)
        },
        { selector, item },
      )

    await login(page, adminUser, adminPassword)

    await page.goto('/learning-paths')
    await expect(page.locator('.path-grid .path-card').first()).toBeVisible()
    expect(await trailingGap('.path-grid', '.path-card')).toBeLessThan(48)

    await page.goto('/admin')
    await expect(
      page.locator('.admin-dashboard__grid .admin-dashboard__card').first(),
    ).toBeVisible()
    expect(await trailingGap('.admin-dashboard__grid', '.admin-dashboard__card')).toBeLessThan(48)
  })

  test('problem tag chips meet the minimum target height', async ({ page }) => {
    await login(page, solverUser, solverPassword)
    await page.goto('/problems')
    const chip = page.locator('.tag-chip').first()
    await expect(chip).toBeVisible()
    const box = await chip.boundingBox()
    expect(box?.height ?? 0).toBeGreaterThanOrEqual(28)
  })
})

test.describe('mobile layout', () => {
  test.use({ viewport: { width: 375, height: 812 }, isMobile: true })

  test('problem list renders cards instead of a squeezed table', async ({ page }) => {
    await login(page, solverUser, solverPassword)
    await page.goto('/problems')

    await expect(page.locator('.problem-card').first()).toBeVisible()
    await expect(page.locator('table.problem-table')).toHaveCount(0)

    await expect(page.locator('.problem-card .tag-chip').first()).toBeVisible()

    await expect(page.getByLabel('按标签筛选')).toBeHidden()
    await page.getByRole('button', { name: '更多筛选' }).click()
    await expect(page.getByLabel('按标签筛选')).toBeVisible()

    await page.goto('/submissions')
    await expect(page.locator('.submission-card').first()).toBeVisible()
    await expect(page.locator('table.submissions-table')).toHaveCount(0)

    await expect(page.getByLabel('比赛 ID')).toBeHidden()
    await page.getByRole('button', { name: '更多筛选' }).click()
    await expect(page.getByLabel('比赛 ID')).toBeVisible()
  })
})
