import { expect, test, type Page } from '@playwright/test'

const adminUser = process.env.E2E_ADMIN_USER ?? 'm2badmin'
const adminPassword = process.env.E2E_ADMIN_PASSWORD ?? 'correct-horse'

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
        .elementsFromPoint(footerRect.left + footerRect.width / 2, footerRect.top + footerRect.height / 2)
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
})
