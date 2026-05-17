import { test, expect } from '@playwright/test'

test.describe('Onboarding Flow', () => {
  test('app launches with bright theme', async ({ page }) => {
    await page.goto('/')
    const body = await page.locator('body').evaluate(el => getComputedStyle(el).backgroundColor)
    expect(body).toBe('rgb(255, 255, 255)')
  })

  test('sidebar navigation works', async ({ page }) => {
    await page.goto('/')
    await expect(page.locator('text=Chat')).toBeVisible()
    await expect(page.locator('text=Dashboards')).toBeVisible()
    await expect(page.locator('text=Settings')).toBeVisible()
    await expect(page.locator('text=MCP')).toBeVisible()
  })

  test('can navigate to dashboard and create one', async ({ page }) => {
    await page.goto('/')
    await page.click('text=Dashboards')
    await page.click('text=Create Dashboard')
    await page.fill('input[placeholder="Executive Sales Review"]', 'Test Dashboard')
    await page.click('text=Create')
    await expect(page.locator('text=Test Dashboard')).toBeVisible()
  })
})
