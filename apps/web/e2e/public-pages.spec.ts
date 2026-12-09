import { expect, test } from '@playwright/test'

test.describe('public pages', () => {
  test('footer shows status, four items and legal meta on mobile', async ({ page }) => {
    await page.setViewportSize({ width: 375, height: 844 })
    await page.goto('/')

    await expect(page.locator('[data-test="footer-status"]')).toContainText('运行中')
    await expect(page.locator('[data-test="footer-legal"]')).toBeVisible()
    await expect(page.locator('[data-test="footer-version"]')).toContainText('V1.0')
    await expect(page.locator('[data-test="footer-links"] > *')).toHaveCount(4)
    await expect(page.locator('[data-test="footer-link-thanks"]')).toHaveAttribute(
      'href',
      '/thanks',
    )
    await expect(page.locator('[data-test="footer-link-about"]')).toHaveAttribute('href', '/about')
    await expect(page.locator('[data-test="footer-github"]')).toHaveAttribute(
      'href',
      'https://github.com/kaptree/Kapoj',
    )

    const overflow = await page.evaluate(
      () => document.documentElement.scrollWidth > window.innerWidth,
    )
    expect(overflow).toBe(false)

    await page.locator('[data-test="footer-link-about"]').click()
    await expect(page.locator('[data-test="about-title"]')).toContainText('关于平台')
  })

  test('thanks page renders donors or an empty state', async ({ page }) => {
    await page.goto('/thanks')
    await expect(page.locator('[data-test="thanks-title"]')).toContainText('感谢')
    await expect(
      page.locator('[data-test="thanks-rain"]').or(page.getByText('名单正在整理中')),
    ).toBeVisible()
  })
})
