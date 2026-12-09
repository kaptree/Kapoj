import { expect, test } from '@playwright/test'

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
})
