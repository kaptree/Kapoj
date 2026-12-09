import { expect, test, type APIRequestContext } from '@playwright/test'

const apiURL = process.env.E2E_API_URL ?? 'http://127.0.0.1:18080'
const adminUser = process.env.E2E_ADMIN_USER ?? 'm2badmin'
const adminPassword = process.env.E2E_ADMIN_PASSWORD ?? 'correct-horse'

async function adminToken(request: APIRequestContext): Promise<string> {
  const response = await request.post(`${apiURL}/api/auth/login`, {
    data: { account: adminUser, password: adminPassword },
  })
  expect(response.ok()).toBe(true)
  const body = await response.json()
  return body.data.accessToken as string
}

test.describe('public pages', () => {
  test('footer links and about page work on mobile', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 })
    await page.goto('/')
    await expect(page.locator('[data-test="footer-version"]')).toContainText('V1.0')

    await page.locator('[data-test="footer-link-about"]').click()
    await expect(page.locator('[data-test="about-title"]')).toContainText('关于平台')

    const overflow = await page.evaluate(
      () => document.documentElement.scrollWidth > window.innerWidth,
    )
    expect(overflow).toBe(false)
  })

  test('thanks page renders donors or an empty state', async ({ page }) => {
    await page.goto('/thanks')
    await expect(page.locator('[data-test="thanks-title"]')).toContainText('感谢')
    await expect(
      page.locator('[data-test="thanks-rain"]').or(page.getByText('名单正在整理中')),
    ).toBeVisible()
  })

  test('long editable footer and donor content stay contained', async ({ page, request }) => {
    const token = await adminToken(request)
    const siteResponse = await request.get(`${apiURL}/api/site`)
    expect(siteResponse.ok()).toBe(true)
    const site = await siteResponse.json()
    const auth = { Authorization: `Bearer ${token}` }

    const footerResponse = await request.put(`${apiURL}/api/admin/site/footer`, {
      headers: auth,
      data: {
        ...site.data.footer,
        icpNumber: 'I'.repeat(100),
        policeNumber: 'P'.repeat(100),
        copyright: 'C'.repeat(200),
        text: 'L'.repeat(1000),
        startedAt: site.data.startedAt,
      },
    })
    expect(footerResponse.ok()).toBe(true)

    const thanksResponse = await request.put(`${apiURL}/api/admin/site/thanks`, {
      headers: auth,
      data: { message: '感谢大家', donors: ['Alice', 'Bob'] },
    })
    expect(thanksResponse.ok()).toBe(true)

    await page.setViewportSize({ width: 375, height: 844 })
    await page.goto('/thanks')
    await expect(page.locator('[data-test="thanks-donor-list"]')).toHaveCSS('position', 'absolute')
    await expect(page.locator('[data-test="thanks-donor-list"]')).toHaveCSS('width', '1px')

    const overflow = await page.evaluate(
      () => document.documentElement.scrollWidth > window.innerWidth,
    )
    expect(overflow).toBe(false)
  })
})
