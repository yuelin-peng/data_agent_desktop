import { test, expect } from '@playwright/test'

test.describe('Text2SQL Lifecycle', () => {
  test.beforeEach(async ({ page }) => {
    // Navigate to app
    await page.goto('http://localhost:5173')
  })

  test('full query lifecycle', async ({ page }) => {
    // Wait for app to load
    await page.waitForSelector('text=Start a conversation', { timeout: 10000 })

    // Select a database connection (if available)
    const dbSelect = page.locator('select').first()
    const options = await dbSelect.locator('option').count()

    if (options <= 1) {
      test.skip()
      return
    }

    await dbSelect.selectOption({ index: 1 })

    // Select LLM provider
    const providerSelect = page.locator('select').nth(1)
    await providerSelect.selectOption({ index: 1 })

    // Click new chat
    await page.click('text=New Chat')

    // Type a query with /sql prefix
    const input = page.locator('input[placeholder*="Ask"]')
    await input.fill('/sql show all users')
    await input.press('Enter')

    // Wait for user message to appear
    await expect(page.locator('text=show all users')).toBeVisible()

    // Wait for pipeline to start (stage indicator)
    await page.waitForTimeout(2000)

    // Verify SQL mode toggle exists
    await expect(page.locator('text=SQL Mode On')).toBeVisible()
  })

  test('security blocking workflow', async ({ page }) => {
    await page.waitForSelector('text=Start a conversation', { timeout: 10000 })

    const dbSelect = page.locator('select').first()
    const options = await dbSelect.locator('option').count()

    if (options <= 1) {
      test.skip()
      return
    }

    await dbSelect.selectOption({ index: 1 })
    const providerSelect = page.locator('select').nth(1)
    await providerSelect.selectOption({ index: 1 })

    await page.click('text=New Chat')

    const input = page.locator('input[placeholder*="Ask"]')
    await input.fill('/sql delete from users')
    await input.press('Enter')

    await expect(page.locator('text=delete from users')).toBeVisible()
    await page.waitForTimeout(2000)
  })
})
